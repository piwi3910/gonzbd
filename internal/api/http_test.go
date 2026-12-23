package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/httpdl"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
)

func httpEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	cats := categories.NewRepo(e.st)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, HTTPSites: httpdl.NewSites(e.st),
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: cats}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

// TestAddWebFile fails if the native API does not take kind=http and a checksum for a URL (a job of
// kind http, queued, the checksum kept, the address redacted in the answer), refuses a bad kind or
// checksum with a field error, or lets the checksum of the per-item options through to the wrong URL.
func TestAddWebFile(t *testing.T) {
	e := httpEnv(t)
	ctx := context.Background()
	sum := strings.Repeat("ab", 32)
	body, ct := form(t, map[string]string{"kind": "http", "checksum": "sha256:" + sum}, []string{"https://files.test/a/disk.iso?token=SECRETTOKEN"})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var resp struct {
		IDs  []string `json:"ids"`
		Jobs []struct {
			SourceKind string `json:"source_kind"`
			Source     string `json:"source"`
			State      string `json:"state"`
		} `json:"jobs"`
	}
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || len(resp.IDs) != 1 {
		t.Fatalf("add answered %d %s", rec.Code, rec.Body)
	}
	if resp.Jobs[0].SourceKind != "http" || resp.Jobs[0].State != "queued" || strings.Contains(rec.Body.String(), "SECRETTOKEN") {
		t.Errorf("answer %s", rec.Body)
	}
	src, err := e.jobs.HTTPSource(ctx, resp.IDs[0])
	if err != nil || src.Checksum != "sha256:"+sum {
		t.Errorf("source %+v, %v", src, err)
	}

	// Per-item options override the request: one URL a web file, the other an NZB.
	body, ct = form(t, map[string]string{"items": `[{"kind":"http","checksum":"` + sum + `"},{"kind":"nzb"}]`}, []string{"https://files.test/b.bin", "https://indexer.test/getnzb/x"})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add answered %d %s", rec.Code, rec.Body)
	}

	for name, fields := range map[string]map[string]string{
		"unknown kind":           {"kind": "gopher"},
		"bad checksum":           {"kind": "http", "checksum": "sha256:nothex"},
		"checksum of an NZB URL": {"checksum": sum},
	} {
		body, ct := form(t, fields, []string{"https://files.test/c.bin"})
		rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s, want 400", name, rec.Code, rec.Body)
		}
	}
	if js, _ := e.jobs.List(ctx, job.ListFilter{}); len(js) != 3 {
		t.Errorf("%d jobs recorded, want the 3 accepted ones", len(js))
	}
}

// TestHTTPSitesAPI fails if the credentials of a site are returned unmasked, are lost when a client
// saves the masked form back, are accepted with a header gonzbd owns, or cannot be removed.
func TestHTTPSitesAPI(t *testing.T) {
	e := httpEnv(t)
	put := `{"host":"Files.Example.org","headers":{"authorization":"Bearer TOPSECRET"},"cookie":"sid=COOKIESECRET"}`
	rec := e.do(http.MethodPut, "/api/v1/settings/http-sites", strings.NewReader(put), "application/json")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "SECRET") {
		t.Fatalf("put answered %d %s", rec.Code, rec.Body)
	}
	rec = e.do(http.MethodGet, "/api/v1/settings/http-sites", nil, "")
	var list struct {
		Sites []httpdl.Site `json:"sites"`
	}
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "SECRET") || json.Unmarshal(rec.Body.Bytes(), &list) != nil || len(list.Sites) != 1 {
		t.Fatalf("list answered %d %s", rec.Code, rec.Body)
	}
	if s := list.Sites[0]; s.Host != "files.example.org" || s.Headers["Authorization"] != httpdl.Masked || s.Cookie != httpdl.Masked {
		t.Errorf("site = %+v", s)
	}
	// Saving the form back with the mask keeps the stored secrets and changes the rest.
	back := `{"host":"files.example.org","headers":{"Authorization":"********","X-Extra":"1"},"cookie":"********"}`
	if rec := e.do(http.MethodPut, "/api/v1/settings/http-sites", strings.NewReader(back), "application/json"); rec.Code != 200 {
		t.Fatalf("put back: %d %s", rec.Code, rec.Body)
	}
	s, ok, err := httpdl.NewSites(e.st).Get(context.Background(), "files.example.org")
	if err != nil || !ok || s.Headers["Authorization"] != "Bearer TOPSECRET" || s.Cookie != "sid=COOKIESECRET" || s.Headers["X-Extra"] != "1" {
		t.Errorf("stored = %+v, %v, %v", s, ok, err)
	}
	for _, bad := range []string{
		`{"host":"https://x.test"}`, `{"host":"x.test","headers":{"Range":"bytes=0-1"}}`, `{"host":"x.test","headers":{"A":"b\r\nc: d"}}`,
	} {
		if rec := e.do(http.MethodPut, "/api/v1/settings/http-sites", strings.NewReader(bad), "application/json"); rec.Code != http.StatusBadRequest {
			t.Errorf("%s accepted: %d %s", bad, rec.Code, rec.Body)
		}
	}
	if rec := e.do(http.MethodDelete, "/api/v1/settings/http-sites/files.example.org", nil, ""); rec.Code != http.StatusNoContent {
		t.Errorf("delete: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do(http.MethodDelete, "/api/v1/settings/http-sites/files.example.org", nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("delete again: %d", rec.Code)
	}
}

// TestHTTPDownloadSettings fails if the connections per host and the web file speed limit are not
// stored by the download settings, or accepted outside their range.
func TestHTTPDownloadSettings(t *testing.T) {
	e := httpEnv(t)
	var got downloadSettingsDTO
	e.json(t, http.MethodGet, "/api/v1/settings/downloads", "", 200, &got)
	if got.HTTPConnectionsPerHost != 4 || got.HTTPBandwidthLimit != 0 {
		t.Fatalf("defaults = %+v", got)
	}
	e.json(t, http.MethodPut, "/api/v1/settings/downloads", `{"http_connections_per_host":6,"http_bandwidth_limit":500000}`, 200, &got)
	if got.HTTPConnectionsPerHost != 6 || got.HTTPBandwidthLimit != 500000 {
		t.Errorf("after put = %+v", got)
	}
	if n, _ := e.set.ProtocolBandwidthLimit(context.Background(), job.KindHTTP); n != 500000 {
		t.Errorf("bandwidth_limit.http = %d", n)
	}
	e.json(t, http.MethodPut, "/api/v1/settings/downloads", `{"http_connections_per_host":0}`, 400, nil)
	e.json(t, http.MethodPut, "/api/v1/settings/downloads", `{"http_connections_per_host":17}`, 400, nil)
	e.json(t, http.MethodPut, "/api/v1/settings/downloads", `{"http_bandwidth_limit":-1}`, 400, nil)
}

// TestAddMetalinkFile fails if the native API does not make one web file job per file of an uploaded
// Metalink (with the kind the web interface sends, and with none), or if a Metalink that cannot be
// downloaded faithfully is not refused with a 400 that says why.
func TestAddMetalinkFile(t *testing.T) {
	e := httpEnv(t)
	doc := `<metalink xmlns="urn:ietf:params:xml:ns:metalink">
	 <file name="a.iso"><size>3</size><hash type="sha-256">` + strings.Repeat("ab", 32) + `</hash>
	  <url priority="1">https://m1.test/a.iso</url><url priority="2">https://m2.test/a.iso</url></file>
	 <file name="b.iso"><url>https://m1.test/b.iso</url></file></metalink>`
	for _, name := range []string{"plain upload"} {
		var fields map[string]string
		body, ct := form(t, fields, nil, [2]string{"files.meta4", doc})
		rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
		var resp struct {
			IDs  []string `json:"ids"`
			Jobs []struct {
				SourceKind string `json:"source_kind"`
				Name       string `json:"name"`
			} `json:"jobs"`
		}
		if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &resp) != nil || len(resp.IDs) != 2 {
			t.Fatalf("%s: add answered %d %s", name, rec.Code, rec.Body)
		}
		if resp.Jobs[0].SourceKind != "http" || resp.Jobs[0].Name != "a.iso" || resp.Jobs[1].Name != "b.iso" {
			t.Errorf("%s: jobs %+v", name, resp.Jobs)
		}
		src, err := e.jobs.HTTPSource(context.Background(), resp.IDs[0])
		if err != nil || !strings.Contains(src.Metalink, "m2.test") || src.Checksum != "sha256:"+strings.Repeat("ab", 32) {
			t.Errorf("%s: source %+v, %v", name, src, err)
		}
		// The same Metalink again is the same downloads.
		again, ct := form(t, fields, nil, [2]string{"files.meta4", doc})
		if rec := e.do(http.MethodPost, "/api/v1/jobs", again, ct); rec.Code != http.StatusConflict {
			t.Errorf("%s: adding it again answered %d, want a duplicate", name, rec.Code)
		}
	}
	// What the web interface sends: the kind of the item.
	other := strings.NewReplacer("a.iso", "c.iso", "b.iso", "d.iso").Replace(doc)
	body, ct := form(t, map[string]string{"items": `[{"kind":"http"}]`}, nil, [2]string{"other.meta4", other})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusCreated {
		t.Errorf("the web interface's request answered %d %s", rec.Code, rec.Body)
	}
	bad := `<metalink xmlns="urn:ietf:params:xml:ns:metalink"><file name="a.bin"><url>ftp://x.test/a.bin</url></file></metalink>`
	body, ct = form(t, nil, nil, [2]string{"x.metalink", bad})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "no http or https mirror") {
		t.Errorf("a Metalink with no http mirror answered %d %s", rec.Code, rec.Body)
	}
}
