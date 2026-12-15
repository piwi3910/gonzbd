package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestExtensionKeysOwnership fails when the calls the browser extension makes (GONZBD-255) with
// a key do not follow the ownership rules of the user role (GONZBD-241): a per-app key a user
// owns adds jobs the user owns, in the user's allowed categories only, and shows no job of
// another owner on the way; a global NZB-only key adds system jobs.
func TestExtensionKeysOwnership(t *testing.T) {
	f := newOwnFixture(t, "GONZBD_URL_FETCH_ALLOW_PRIVATE=true")
	var key struct {
		Key string `json:"key"`
	}
	if code := f.admin.json("POST", "/api/v1/apikeys", map[string]any{"name": "alice-extension", "scope": "add_only", "ownerId": f.aliceID}, &key); code != http.StatusCreated {
		t.Fatalf("create alice's key = %d", code)
	}
	for _, name := range []string{"tv", "movies"} {
		if code := f.admin.json("PUT", "/api/v1/categories/"+name, map[string]any{"dir": name}, nil); code >= 300 {
			t.Fatalf("create category %s = %d", name, code)
		}
	}
	// The NZB the links point at: one release per link, served by the test.
	mux := http.NewServeMux()
	for i, n := range []string{"ExtOne", "ExtTwo", "ExtThree", "ExtFour"} {
		rel := nntptest.GenerateRelease(int64(40+i), nntptest.ReleaseSpec{Name: n, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000}}, ArticleSize: 50_000})
		mux.HandleFunc("/"+n+".nzb", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/x-nzb")
			_, _ = w.Write(rel.NZB)
		})
	}
	site := httptest.NewServer(mux)
	t.Cleanup(site.Close)

	call := func(apikey, method, path, ct string, body io.Reader) (int, []byte) {
		req, err := http.NewRequest(method, f.admin.base+path, body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+apikey)
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, b
	}
	form := func(fields map[string]string) (string, io.Reader) {
		var mp bytes.Buffer
		w := multipart.NewWriter(&mp)
		for k, v := range fields {
			_ = w.WriteField(k, v)
		}
		_ = w.WriteField("start_paused", "true")
		_ = w.Close()
		return w.FormDataContentType(), &mp
	}
	addOne := func(apikey, name, cat string) (int, []byte) {
		fields := map[string]string{"url": site.URL + "/" + name + ".nzb"}
		if cat != "" {
			fields["category"] = cat
		}
		ct, body := form(fields)
		return call(apikey, "POST", "/api/v1/jobs", ct, body)
	}
	addLinks := func(apikey, name, cat string) (int, []byte) {
		b, _ := json.Marshal(map[string]any{"links": []string{site.URL + "/" + name + ".nzb"}, "category": cat})
		return call(apikey, "POST", "/api/v1/jobs/links", "application/json", bytes.NewReader(b))
	}
	ownerOf := func(id string) (int64, bool) {
		var got struct {
			Job struct {
				OwnerID int64 `json:"owner_id"`
			} `json:"job"`
		}
		code := f.admin.do("GET", "/api/v1/jobs/"+id, "", nil, &got)
		return got.Job.OwnerID, code == http.StatusOK
	}
	idsOf := func(body []byte) []string {
		var got struct {
			IDs []string `json:"ids"`
		}
		_ = json.Unmarshal(body, &got)
		return got.IDs
	}

	// A category alice may not use is refused, for one link and for a list, and adds nothing.
	if code, body := addOne(key.Key, "ExtOne", "movies"); code != http.StatusForbidden {
		t.Errorf("one link in a category alice may not use = %d %s, want 403", code, body)
	}
	// A link list answers per line: the line is refused with the reason and nothing is added.
	if code, body := addLinks(key.Key, "ExtOne", "movies"); code != http.StatusOK || len(idsOf(body)) != 0 || !strings.Contains(string(body), "category not allowed") {
		t.Errorf("a link list in a category alice may not use = %d %s, want the line refused", code, body)
	}
	// Her allowed category: the job is hers.
	code, body := addOne(key.Key, "ExtTwo", "tv")
	if ids := idsOf(body); code != http.StatusCreated || len(ids) != 1 {
		t.Fatalf("alice's key adding one link = %d %s", code, body)
	} else {
		// The job is still fetching its NZB: read the owner off the answer to the submit.
		var got struct {
			Jobs []struct {
				OwnerID int64 `json:"owner_id"`
			} `json:"jobs"`
		}
		_ = json.Unmarshal(body, &got)
		if len(got.Jobs) != 1 || got.Jobs[0].OwnerID != f.aliceID {
			t.Errorf("job added with alice's key = %s, want owner %d", body, f.aliceID)
		}
	}
	code, body = addLinks(key.Key, "ExtThree", "tv")
	if ids := idsOf(body); code >= 300 || len(ids) != 1 {
		t.Fatalf("alice's key adding a link list = %d %s", code, body)
	} else if owner, ok := ownerOf(ids[0]); !ok || owner != f.aliceID {
		t.Errorf("job added through the link list has owner %d, want %d", owner, f.aliceID)
	}

	// The connection test and the category list show nothing of bob's, and only alice's categories.
	ct, mp := form(map[string]string{"url": site.URL + "/ExtFour.nzb"})
	if code, body := call(key.Key, "POST", "/api/v1/jobs/check-duplicates", ct, mp); code != http.StatusOK || strings.Contains(string(body), f.bobJob) || strings.Contains(string(body), f.bobName) {
		t.Errorf("check-duplicates with alice's key = %d %s", code, body)
	}
	if code, body := call(key.Key, "GET", "/api/v1/categories", "", nil); code != http.StatusOK || strings.Contains(string(body), "movies") {
		t.Errorf("categories with alice's key = %d %s, want no movies", code, body)
	}
	// An add-only key reads like its user: her queue, not bob's or the admin's.
	if code, body := call(key.Key, "GET", "/api/v1/queue", "", nil); code != http.StatusOK || strings.Contains(string(body), f.bobJob) || strings.Contains(string(body), f.adminJob) || !strings.Contains(string(body), f.aliceJob) {
		t.Errorf("queue with alice's add-only key = %d %s, want her jobs only", code, body)
	}

	// A global NZB-only key adds a job of the system, in any category.
	var global struct {
		Key string `json:"key"`
	}
	if code := f.admin.do("GET", "/api/v1/apikeys/nzb/reveal", "", nil, &global); code != http.StatusOK || global.Key == "" {
		t.Fatalf("reveal the NZB-only key = %d", code)
	}
	nzbKey := global.Key
	code, body = addOne(nzbKey, "ExtFour", "movies")
	if ids := idsOf(body); code != http.StatusCreated || len(ids) != 1 {
		t.Fatalf("the NZB-only key adding one link = %d %s", code, body)
	} else {
		var got struct {
			Jobs []struct {
				OwnerID int64 `json:"owner_id"`
			} `json:"jobs"`
		}
		_ = json.Unmarshal(body, &got)
		if len(got.Jobs) != 1 || got.Jobs[0].OwnerID != 0 {
			t.Errorf("job added with the NZB-only key = %s, want owner 0 (system)", body)
		}
	}
}
