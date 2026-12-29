package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
)

// The user role and the ownership filter (GONZBD-241, GONZBD-ADR-20), end to end through
// `gonzod serve`: the middleware, the job store, the event stream, the SABnzbd API and the
// native API's per-app keys.

const (
	ownMainKey = "fake-main-key-for-ownership-0001"
	ownAlice   = "alice"
	ownBob     = "bob"
	ownPW      = "correct horse battery"
)

type ownFixture struct {
	r                  *running
	admin, alice, bob  *client
	aliceID, bobID     int64
	adminJob, aliceJob string
	bobJob, systemJob  string
	bobName, aliceName string
	patterns           []string
	app                *app
}

func newUserSession(t *testing.T, base, user string) *client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: base, hc: &http.Client{Jar: jar, Timeout: 15 * time.Second}}
	if code := c.json("POST", "/api/v1/auth/login", map[string]string{"username": user, "password": ownPW}, nil); code != http.StatusOK {
		t.Fatalf("login %s = %d", user, code)
	}
	c.refreshCSRF()
	return c
}

// submitAs adds a paused job (nothing downloads: there is no server) and returns its id; fields
// are extra form fields. It returns the status too, for a refusal.
func submitAs(t *testing.T, c *client, name string, seed int64, fields map[string]string) (string, int) {
	t.Helper()
	rel := nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{Name: name, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000}}, ArticleSize: 50_000})
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", name+".nzb")
	_, _ = fw.Write(rel.NZB)
	_ = w.WriteField("start_paused", "true")
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	_ = w.Close()
	var sub struct {
		IDs []string `json:"ids"`
	}
	code := c.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, &sub)
	if code == http.StatusCreated && len(sub.IDs) == 1 {
		return sub.IDs[0], code
	}
	return "", code
}

func newOwnFixture(t *testing.T, extraEnv ...string) *ownFixture {
	t.Helper()
	f := &ownFixture{bobName: "BobSecretRelease", aliceName: "AliceRelease"}
	startedHook = func(a *app) { f.patterns, f.app = a.srv.Patterns(), a }
	t.Cleanup(func() { startedHook = nil })
	f.r = startServe(t, append([]string{"GONZO_API_KEY=" + ownMainKey}, extraEnv...)...)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(f.r.addr, "ready") == http.StatusOK })
	base := "http://" + f.r.addr
	jar, _ := cookiejar.New(nil)
	f.admin = &client{t: t, base: base, hc: &http.Client{Jar: jar, Timeout: 15 * time.Second}}
	if code := f.admin.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": ownPW}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	f.admin.refreshCSRF()
	for _, u := range []struct {
		name string
		cats []string
		id   *int64
	}{{ownAlice, []string{"*", "tv"}, &f.aliceID}, {ownBob, []string{"*"}, &f.bobID}} {
		var created struct {
			ID   int64    `json:"id"`
			Role string   `json:"role"`
			Cats []string `json:"allowedCategories"`
		}
		code := f.admin.json("POST", "/api/v1/users", map[string]any{"username": u.name, "password": ownPW, "role": "user", "allowedCategories": u.cats}, &created)
		if code != http.StatusCreated || created.Role != "user" || !slices.Equal(created.Cats, u.cats) {
			t.Fatalf("create user %s = %d %+v", u.name, code, created)
		}
		*u.id = created.ID
	}
	f.alice, f.bob = newUserSession(t, base, ownAlice), newUserSession(t, base, ownBob)
	var code int
	if f.aliceJob, code = submitAs(t, f.alice, f.aliceName, 11, nil); code != http.StatusCreated {
		t.Fatalf("alice submit = %d", code)
	}
	if f.bobJob, code = submitAs(t, f.bob, f.bobName, 12, nil); code != http.StatusCreated {
		t.Fatalf("bob submit = %d", code)
	}
	if f.adminJob, code = submitAs(t, f.admin, "AdminRelease", 13, nil); code != http.StatusCreated {
		t.Fatalf("admin submit = %d", code)
	}
	// An app using the global key adds a job: it belongs to the system.
	rel := nntptest.GenerateRelease(14, nntptest.ReleaseSpec{Name: "SystemRelease", Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000}}, ArticleSize: 50_000})
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("name", "SystemRelease.nzb")
	_, _ = fw.Write(rel.NZB)
	_ = w.WriteField("mode", "addfile")
	_ = w.WriteField("apikey", ownMainKey)
	_ = w.WriteField("output", "json")
	_ = w.WriteField("priority", "-2") // paused
	_ = w.Close()
	resp, err := http.Post("http://"+f.r.addr+"/sabnzbd/api", w.FormDataContentType(), &mp) //nolint:noctx // test
	if err != nil {
		t.Fatal(err)
	}
	add := decodeSab(t, resp)
	ids, _ := add["nzo_ids"].([]any)
	if add["status"] != true || len(ids) != 1 {
		t.Fatalf("SAB add with the global key = %v", add)
	}
	f.systemJob = strings.TrimPrefix(ids[0].(string), "SABnzbd_")
	return f
}

func queueIDs(t *testing.T, c *client, query string) []string {
	t.Helper()
	var q struct {
		Jobs []struct {
			ID      string `json:"id"`
			OwnerID int64  `json:"owner_id"`
			Owner   string `json:"owner"`
		} `json:"jobs"`
	}
	if code := c.do("GET", "/api/v1/queue"+query, "", nil, &q); code != http.StatusOK {
		t.Fatalf("queue%s = %d", query, code)
	}
	var out []string
	for _, j := range q.Jobs {
		out = append(out, j.ID)
	}
	slices.Sort(out)
	return out
}

func sorted(ids ...string) []string { slices.Sort(ids); return ids }

// TestUserSeesOnlyOwnJobs fails when a user can list, read, change or remove a job another owner
// has, on the native API: the queue, the history, a job's page and its pause, cancel, bulk and
// history delete.
func TestUserSeesOnlyOwnJobs(t *testing.T) {
	f := newOwnFixture(t)
	if got, want := queueIDs(t, f.alice, ""), []string{f.aliceJob}; !slices.Equal(got, want) {
		t.Fatalf("alice's queue = %v, want %v", got, want)
	}
	if got, want := queueIDs(t, f.bob, ""), []string{f.bobJob}; !slices.Equal(got, want) {
		t.Fatalf("bob's queue = %v, want %v", got, want)
	}
	// The admin sees everything and the owner of each; the owner filter narrows it.
	if got, want := queueIDs(t, f.admin, ""), sorted(f.aliceJob, f.bobJob, f.adminJob, f.systemJob); !slices.Equal(got, want) {
		t.Fatalf("the admin's queue = %v, want %v", got, want)
	}
	if got, want := queueIDs(t, f.admin, "?owner="+strconv.FormatInt(f.bobID, 10)), []string{f.bobJob}; !slices.Equal(got, want) {
		t.Fatalf("the admin's queue filtered by bob = %v, want %v", got, want)
	}
	if got, want := queueIDs(t, f.admin, "?owner=system"), []string{f.systemJob}; !slices.Equal(got, want) {
		t.Fatalf("the admin's queue filtered by the system = %v, want %v", got, want)
	}
	// A user cannot widen its scope with the owner filter.
	if got, want := queueIDs(t, f.alice, "?owner="+strconv.FormatInt(f.bobID, 10)), []string{f.aliceJob}; !slices.Equal(got, want) {
		t.Fatalf("alice asking for bob's jobs = %v, want her own %v", got, want)
	}
	var detail struct {
		Job struct {
			OwnerID int64  `json:"owner_id"`
			Owner   string `json:"owner"`
		} `json:"job"`
	}
	if code := f.admin.do("GET", "/api/v1/jobs/"+f.bobJob, "", nil, &detail); code != http.StatusOK || detail.Job.OwnerID != f.bobID || detail.Job.Owner != ownBob {
		t.Fatalf("the admin's view of bob's job = %d %+v", code, detail)
	}
	if code := f.alice.do("GET", "/api/v1/jobs/"+f.aliceJob, "", nil, nil); code != http.StatusOK {
		t.Fatalf("alice's own job = %d", code)
	}
	for _, c := range []struct{ method, path string }{
		{"GET", "/jobs/" + f.bobJob}, {"POST", "/jobs/" + f.bobJob + "/pause"}, {"POST", "/jobs/" + f.bobJob + "/resume"},
		{"POST", "/jobs/" + f.bobJob + "/cancel"}, {"PATCH", "/jobs/" + f.bobJob}, {"POST", "/jobs/" + f.bobJob + "/force"},
	} {
		body := io.Reader(nil)
		if c.method == "PATCH" {
			body = strings.NewReader(`{"priority":2}`)
		}
		if code := f.alice.do(c.method, "/api/v1"+c.path, "application/json", body, nil); code != http.StatusNotFound {
			t.Errorf("alice %s %s = %d, want 404", c.method, c.path, code)
		}
	}
	// Bulk: her own succeed, bob's are not found.
	var bulk struct {
		OK, Failed int
		Results    []struct {
			ID     string `json:"id"`
			OK     bool   `json:"ok"`
			Reason string `json:"reason"`
		}
	}
	if code := f.alice.json("POST", "/api/v1/jobs/bulk", map[string]any{"action": "priority", "value": 2, "ids": []string{f.aliceJob, f.bobJob}}, &bulk); code != http.StatusOK || bulk.OK != 1 || bulk.Failed != 1 {
		t.Fatalf("bulk = %d %+v", code, bulk)
	}
	for _, r := range bulk.Results {
		if r.ID == f.bobJob && r.Reason != "not_found" {
			t.Errorf("bob's job in alice's bulk = %+v, want not_found", r)
		}
	}
	var bobDetail struct {
		Job struct {
			Priority int `json:"priority"`
		} `json:"job"`
	}
	f.bob.do("GET", "/api/v1/jobs/"+f.bobJob, "", nil, &bobDetail)
	if bobDetail.Job.Priority != 0 {
		t.Errorf("bob's job priority changed by alice: %d", bobDetail.Job.Priority)
	}
	// Reorder: alice's own job moves among her own; bob's place is unchanged.
	if code := f.alice.json("PATCH", "/api/v1/jobs/"+f.aliceJob, map[string]any{"position": 0}, nil); code != http.StatusOK {
		t.Fatalf("alice moving her own job = %d", code)
	}
	// Cancel her job, then delete the history: only hers goes, and bob's cancelled job stays.
	if code := f.bob.json("POST", "/api/v1/jobs/"+f.bobJob+"/cancel", nil, nil); code != http.StatusOK {
		t.Fatalf("bob cancelling his own job = %d", code)
	}
	if code := f.alice.json("POST", "/api/v1/jobs/"+f.aliceJob+"/cancel", nil, nil); code != http.StatusOK {
		t.Fatalf("alice cancelling her own job = %d", code)
	}
	var hist struct {
		Total int `json:"total"`
		Jobs  []struct {
			ID string `json:"id"`
		} `json:"jobs"`
	}
	if code := f.alice.do("GET", "/api/v1/history", "", nil, &hist); code != http.StatusOK || hist.Total != 1 || hist.Jobs[0].ID != f.aliceJob {
		t.Fatalf("alice's history = %d %+v", code, hist)
	}
	var del struct {
		Deleted int `json:"deleted"`
	}
	if code := f.alice.json("DELETE", "/api/v1/history", map[string]any{"ids": []string{f.aliceJob, f.bobJob}}, &del); code != http.StatusOK || del.Deleted != 1 {
		t.Fatalf("alice's history delete = %d %+v, want only her own job removed", code, del)
	}
	if code := f.alice.json("DELETE", "/api/v1/history", map[string]any{"filter": map[string]any{"outcome": "cancelled"}}, &del); code != http.StatusOK || del.Deleted != 0 {
		t.Fatalf("alice's filtered history delete removed %d (%d): it must not reach bob's job", del.Deleted, code)
	}
	if code := f.admin.do("GET", "/api/v1/jobs/"+f.bobJob, "", nil, nil); code != http.StatusOK {
		t.Fatalf("bob's job after alice's deletes = %d", code)
	}
	// A user changes no setting.
	if code := f.alice.json("PUT", "/api/v1/status", map[string]any{"downloads_paused": true}, nil); code != http.StatusForbidden {
		t.Errorf("alice pausing all downloads = %d, want 403", code)
	}
	if code := f.alice.do("GET", "/api/v1/users", "", nil, nil); code != http.StatusForbidden {
		t.Errorf("alice reading the user list = %d, want 403", code)
	}
}

// TestEventStreamFiltersByOwner fails when the event stream tells a user about a job it does not
// own, or stops telling it about its own.
func TestEventStreamFiltersByOwner(t *testing.T) {
	f := newOwnFixture(t)
	read := func(c *client, d time.Duration) string {
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, "GET", c.base+"/api/v1/events", nil)
		resp, err := c.hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		var mu sync.Mutex
		var sb strings.Builder
		done := make(chan struct{})
		go func() {
			defer close(done)
			sc := bufio.NewScanner(resp.Body)
			sc.Buffer(make([]byte, 1<<20), 1<<20)
			for sc.Scan() {
				mu.Lock()
				sb.WriteString(sc.Text() + "\n")
				mu.Unlock()
			}
		}()
		time.Sleep(300 * time.Millisecond) // connected
		// bob's and alice's jobs change.
		go func() {
			f.admin.json("PATCH", "/api/v1/jobs/"+f.bobJob, map[string]any{"priority": 1}, nil)
			f.alice.json("PATCH", "/api/v1/jobs/"+f.aliceJob, map[string]any{"priority": 1}, nil)
		}()
		<-ctx.Done()
		<-done
		mu.Lock()
		defer mu.Unlock()
		return sb.String()
	}
	type res struct{ alice, admin string }
	var out res
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); out.alice = read(f.alice, 3*time.Second) }()
	go func() { defer wg.Done(); out.admin = read(f.admin, 3*time.Second) }()
	wg.Wait()
	if !strings.Contains(out.admin, f.bobJob) || !strings.Contains(out.admin, f.aliceJob) {
		t.Fatalf("the admin's stream lacks the changes; the test proves nothing:\n%s", out.admin)
	}
	if !strings.Contains(out.alice, f.aliceJob) {
		t.Errorf("alice's stream does not tell her about her own job:\n%s", out.alice)
	}
	for _, leak := range []string{f.bobJob, f.bobName, f.adminJob, f.systemJob} {
		if strings.Contains(out.alice, leak) {
			t.Errorf("alice's stream carries %q of another owner:\n%s", leak, out.alice)
		}
	}
	for _, topic := range []string{`"topic":"activity"`, `"topic":"log"`, `"topic":"servers"`, `"topic":"metrics"`} {
		if strings.Contains(out.alice, topic) {
			t.Errorf("alice's stream carries the admin's topic %s", topic)
		}
	}
}

// TestUserAllowedCategories fails when a user can add a job, or change one, to a category an admin
// has not allowed it, or when the refusal does not say why.
func TestUserAllowedCategories(t *testing.T) {
	f := newOwnFixture(t)
	// alice may use the default category and "tv".
	if _, code := submitAs(t, f.alice, "AliceTV", 21, map[string]string{"category": "tv"}); code != http.StatusCreated {
		t.Fatalf("alice adding to tv = %d", code)
	}
	var refused struct {
		Error  string `json:"error"`
		Detail string `json:"detail"`
	}
	rel := nntptest.GenerateRelease(22, nntptest.ReleaseSpec{Name: "AliceMovie", Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000}}, ArticleSize: 50_000})
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", "AliceMovie.nzb")
	_, _ = fw.Write(rel.NZB)
	_ = w.WriteField("category", "movies")
	_ = w.Close()
	req, _ := http.NewRequest("POST", f.alice.base+"/api/v1/jobs", &mp)
	req.Header.Set("Origin", f.alice.base)
	req.Header.Set("X-CSRF-Token", f.alice.csrf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := f.alice.hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	_ = json.Unmarshal(b, &refused)
	if resp.StatusCode != http.StatusForbidden || refused.Error != "category not allowed" || !strings.Contains(refused.Detail, "movies") {
		t.Fatalf("alice adding to movies = %d %s, want 403 category not allowed naming movies", resp.StatusCode, b)
	}
	// Changing a job's category is held to the same list, and a folder is the admin's choice.
	if code := f.alice.json("PATCH", "/api/v1/jobs/"+f.aliceJob, map[string]any{"category": "movies"}, nil); code != http.StatusBadRequest && code != http.StatusForbidden {
		t.Errorf("alice moving her job to an unknown category she may not use = %d, want a refusal", code)
	}
	if _, code := submitAs(t, f.alice, "AliceFolder", 23, map[string]string{"output_dir": "elsewhere"}); code != http.StatusForbidden {
		t.Errorf("alice choosing a folder = %d, want 403", code)
	}
	// What she sees of the categories is what she may use.
	var cats struct {
		Categories []struct {
			Name string `json:"name"`
			Dir  string `json:"dir"`
		} `json:"categories"`
	}
	if code := f.admin.json("PUT", "/api/v1/categories/movies", map[string]any{"dir": "Movies"}, nil); code >= 300 {
		t.Fatalf("admin creates the movies category = %d", code)
	}
	if code := f.admin.json("PUT", "/api/v1/categories/tv", map[string]any{"dir": "TV"}, nil); code >= 300 {
		t.Fatalf("admin creates the tv category = %d", code)
	}
	if code := f.alice.do("GET", "/api/v1/categories", "", nil, &cats); code != http.StatusOK {
		t.Fatalf("alice's categories = %d", code)
	}
	var names []string
	for _, c := range cats.Categories {
		names = append(names, c.Name)
		if c.Dir != "" {
			t.Errorf("alice sees the folder %q of category %s", c.Dir, c.Name)
		}
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"*", "tv"}) {
		t.Errorf("alice's categories = %v, want [* tv]", names)
	}
	// The admin changes the list: now only movies.
	if code := f.admin.json("PATCH", "/api/v1/users/"+strconv.FormatInt(f.aliceID, 10), map[string]any{"allowedCategories": []string{"movies"}}, nil); code != http.StatusOK {
		t.Fatalf("admin changing alice's categories = %d", code)
	}
	if _, code := submitAs(t, f.alice, "AliceTV2", 24, map[string]string{"category": "tv"}); code != http.StatusForbidden {
		t.Errorf("alice adding to tv after it was taken away = %d, want 403", code)
	}
	if _, code := submitAs(t, f.alice, "AliceMovie2", 25, map[string]string{"category": "movies"}); code != http.StatusCreated {
		t.Errorf("alice adding to movies = %d, want 201", code)
	}
	if _, code := submitAs(t, f.alice, "AliceDefault", 26, nil); code != http.StatusForbidden {
		t.Errorf("alice adding without a category, the default not allowed = %d, want 403", code)
	}
	// Bulk category change is held to the list too.
	if code := f.alice.json("POST", "/api/v1/jobs/bulk", map[string]any{"action": "category", "value": "tv", "ids": []string{f.aliceJob}}, nil); code != http.StatusForbidden {
		t.Errorf("alice's bulk change to tv = %d, want 403", code)
	}
}

// TestUserOwnedAppKey fails when a per-app key a user owns does not give the user its jobs, lets
// the user see another's through the native API or the SABnzbd API, or when a global key stops
// seeing everything.
func TestUserOwnedAppKey(t *testing.T) {
	f := newOwnFixture(t)
	var key struct {
		Key     string `json:"key"`
		OwnerID int64  `json:"ownerId"`
		Owner   string `json:"owner"`
	}
	if code := f.admin.json("POST", "/api/v1/apikeys", map[string]any{"name": "alice-sonarr", "scope": "own_jobs_only", "ownerId": f.aliceID}, &key); code != http.StatusCreated || key.OwnerID != f.aliceID || key.Owner != ownAlice {
		t.Fatalf("create alice's key = %d %+v", code, key)
	}
	var readKey struct {
		Key string `json:"key"`
	}
	if code := f.admin.json("POST", "/api/v1/apikeys", map[string]any{"name": "alice-read", "scope": "read_only", "ownerId": f.aliceID}, &readKey); code != http.StatusCreated {
		t.Fatalf("create alice's read key = %d", code)
	}
	// A scope the user may not have, and a user that does not exist, are refused.
	if code := f.admin.json("POST", "/api/v1/apikeys", map[string]any{"name": "alice-full", "scope": "full", "ownerId": f.aliceID}, nil); code != http.StatusBadRequest {
		t.Errorf("a full key for a user = %d, want 400", code)
	}
	if code := f.admin.json("POST", "/api/v1/apikeys", map[string]any{"name": "ghost", "scope": "add_only", "ownerId": 9999}, nil); code != http.StatusBadRequest {
		t.Errorf("a key for a user that does not exist = %d, want 400", code)
	}

	sab := func(apikey string, q url.Values) map[string]any {
		q.Set("apikey", apikey)
		q.Set("output", "json")
		return sabGet(t, f.r.addr, q)
	}
	slotNames := func(m map[string]any, key string) []string {
		box, _ := m[key].(map[string]any)
		slots, _ := box["slots"].([]any)
		var out []string
		for _, s := range slots {
			out = append(out, s.(map[string]any)["nzo_id"].(string))
		}
		slices.Sort(out)
		return out
	}
	nzo := func(ids ...string) []string {
		out := make([]string, len(ids))
		for i, id := range ids {
			out[i] = "SABnzbd_" + id
		}
		slices.Sort(out)
		return out
	}
	// A global key sees every job.
	if got, want := slotNames(sab(ownMainKey, url.Values{"mode": {"queue"}}), "queue"), nzo(f.aliceJob, f.bobJob, f.adminJob, f.systemJob); !slices.Equal(got, want) {
		t.Fatalf("the global key's queue = %v, want %v", got, want)
	}
	// Alice's read key sees her jobs only, whoever added them. Her app key (own_jobs_only) sees
	// the jobs it added, which are hers too, and cannot touch bob's.
	if got, want := slotNames(sab(readKey.Key, url.Values{"mode": {"queue"}}), "queue"), nzo(f.aliceJob); !slices.Equal(got, want) {
		t.Fatalf("alice's read key's queue = %v, want %v", got, want)
	}
	if got := slotNames(sab(key.Key, url.Values{"mode": {"queue"}}), "queue"); len(got) != 0 {
		t.Fatalf("alice's app key's queue = %v, want the jobs the key added: none yet", got)
	}
	if m := sab(key.Key, url.Values{"mode": {"queue"}, "name": {"delete"}, "value": {"SABnzbd_" + f.bobJob}}); m["status"] == nil {
		t.Logf("delete answered %v", m)
	}
	if code := f.admin.do("GET", "/api/v1/jobs/"+f.bobJob, "", nil, nil); code != http.StatusOK {
		t.Fatalf("bob's job after alice's key tried to delete it = %d", code)
	}
	var bobState struct {
		Job struct {
			State string `json:"state"`
		} `json:"job"`
	}
	f.admin.do("GET", "/api/v1/jobs/"+f.bobJob, "", nil, &bobState)
	if bobState.Job.State == "cancelled" {
		t.Fatalf("alice's key cancelled bob's job")
	}
	for _, mode := range []string{"get_config", "fullstatus", "server_stats", "pause", "resume", "addlocalfile"} {
		if m := sab(key.Key, url.Values{"mode": {mode}}); m["status"] != false {
			t.Errorf("alice's key may use mode %s: %v", mode, m)
		}
	}
	// Adding with the key: the job is alice's; the category list holds.
	rel := nntptest.GenerateRelease(31, nntptest.ReleaseSpec{Name: "ViaKey", Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000}}, ArticleSize: 50_000})
	add := func(apikey, cat string) map[string]any {
		var mp bytes.Buffer
		w := multipart.NewWriter(&mp)
		fw, _ := w.CreateFormFile("name", "ViaKey.nzb")
		_, _ = fw.Write(rel.NZB)
		_ = w.WriteField("mode", "addfile")
		_ = w.WriteField("apikey", apikey)
		_ = w.WriteField("output", "json")
		_ = w.WriteField("priority", "-2")
		if cat != "" {
			_ = w.WriteField("cat", cat)
		}
		_ = w.Close()
		resp, err := http.Post("http://"+f.r.addr+"/sabnzbd/api", w.FormDataContentType(), &mp) //nolint:noctx // test
		if err != nil {
			t.Fatal(err)
		}
		return decodeSab(t, resp)
	}
	if m := add(key.Key, "movies"); m["status"] != false || !strings.Contains(strings.ToLower(m["error"].(string)), "category not allowed") {
		t.Errorf("alice's key adding to a category she may not use = %v, want the reason", m)
	}
	m := add(key.Key, "tv")
	ids, _ := m["nzo_ids"].([]any)
	if m["status"] != true || len(ids) != 1 {
		t.Fatalf("alice's key adding to tv = %v", m)
	}
	viaKey := strings.TrimPrefix(ids[0].(string), "SABnzbd_")
	var added struct {
		Job struct {
			OwnerID int64  `json:"owner_id"`
			Owner   string `json:"owner"`
		} `json:"job"`
	}
	if code := f.admin.do("GET", "/api/v1/jobs/"+viaKey, "", nil, &added); code != http.StatusOK || added.Job.OwnerID != f.aliceID || added.Job.Owner != ownAlice {
		t.Fatalf("the job alice's key added: %d %+v, want owner alice", code, added)
	}
	// The global key's job is the system's.
	var sysJob struct {
		Job struct {
			OwnerID int64 `json:"owner_id"`
		} `json:"job"`
	}
	f.admin.do("GET", "/api/v1/jobs/"+f.systemJob, "", nil, &sysJob)
	if sysJob.Job.OwnerID != 0 {
		t.Errorf("a job added with a global key has owner %d, want 0 (system)", sysJob.Job.OwnerID)
	}
	// The native API with the key: hers only.
	nativeGet := func(path string) (int, string) {
		req, _ := http.NewRequest("GET", f.admin.base+path, nil)
		req.Header.Set("X-Api-Key", readKey.Key)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		return resp.StatusCode, string(b)
	}
	if code, body := nativeGet("/api/v1/queue"); code != http.StatusOK || strings.Contains(body, f.bobJob) || !strings.Contains(body, viaKey) {
		t.Errorf("the native queue with alice's key = %d %s", code, body)
	}
	if code, _ := nativeGet("/api/v1/jobs/" + f.bobJob); code != http.StatusNotFound {
		t.Errorf("bob's job with alice's key = %d, want 404", code)
	}
	if code, _ := nativeGet("/api/v1/servers"); code != http.StatusForbidden {
		t.Errorf("servers with alice's key = %d, want 403", code)
	}
	// A key goes with its user.
	if code := f.admin.do("DELETE", "/api/v1/users/"+strconv.FormatInt(f.aliceID, 10), "", nil, nil); code != http.StatusOK {
		t.Fatalf("deleting alice = %d", code)
	}
	if m := sab(key.Key, url.Values{"mode": {"queue"}}); m["status"] != false {
		t.Errorf("alice's key works after she was deleted: %v", m)
	}
	var after struct {
		Job struct {
			OwnerID int64 `json:"owner_id"`
		} `json:"job"`
	}
	if code := f.admin.do("GET", "/api/v1/jobs/"+viaKey, "", nil, &after); code != http.StatusOK || after.Job.OwnerID != 0 {
		t.Errorf("alice's job after she was deleted: %d owner %d, want it kept, with the system", code, after.Job.OwnerID)
	}
}

// ownershipClass says what each route is as far as the ownership filter goes. A route of one job
// (/api/v1/jobs/{id}...) needs no entry: it is checked as such. Any other /api/v1 route must be
// matched by a rule here, so that a route added later is decided by whoever adds it.
//
//	list     answers with jobs (or figures made of them): a user must get its own only
//	admin    not the user role's: the middleware refuses it
//	account  a person's own sign-in, preferences and devices: no job data
//	public   needs no sign-in
type routeRule struct {
	kind  string
	match func(method, path string) bool
}

func hasPrefix(p ...string) func(string, string) bool {
	return func(_, path string) bool {
		for _, x := range p {
			if path == x || strings.HasPrefix(path, x+"/") {
				return true
			}
		}
		return false
	}
}

func exactly(pairs ...string) func(string, string) bool {
	return func(method, path string) bool { return slices.Contains(pairs, method+" "+path) }
}

var routeRules = []routeRule{
	{"public", exactly("GET /api/v1/auth/session", "POST /api/v1/auth/setup", "POST /api/v1/auth/login", "POST /api/v1/auth/token",
		"POST /api/v1/auth/passkeys/login/begin", "POST /api/v1/auth/passkeys/login/finish", "POST /api/v1/push/actions")},
	{"list", exactly("GET /api/v1/queue", "GET /api/v1/queue/summary", "GET /api/v1/history", "GET /api/v1/history/summary",
		"GET /api/v1/history/export.csv", "GET /api/v1/search", "GET /api/v1/widget", "GET /api/v1/events", "GET /api/v1/status",
		"GET /api/v1/categories", "GET /api/v1/stats/summary", "GET /api/v1/stats/categories", "GET /api/v1/stats/failures",
		"GET /api/v1/stats/users", // GONZBD-242: figures per user, a user gets its own row
		"GET /api/v1/seeding",     // GONZBD-229: the seeding torrents of the jobs the caller may see
		"POST /api/v1/jobs", "POST /api/v1/jobs/bulk", "POST /api/v1/jobs/check-duplicates", "POST /api/v1/jobs/check-health",
		"POST /api/v1/jobs/links", "POST /api/v1/jobs/inspect", "DELETE /api/v1/history", // GONZBD-314: stores nothing
		"POST /api/v1/torrents/preview", // GONZBD-250: lists a torrent's files; no job is made or read
	)},
	{"account", func(method, path string) bool {
		return hasPrefix("/api/v1/auth", "/api/v1/me", "/api/v1/sessions", "/api/v1/push/subscriptions", "/api/v1/push/vapid-key")(method, path)
	}},
	{"admin", hasPrefix(
		"/api/v1/about", "/api/v1/accounts", "/api/v1/activity", "/api/v1/apikeys", "/api/v1/backup", "/api/v1/backup-destinations",
		"/api/v1/backups", "/api/v1/categories", "/api/v1/dashboard", "/api/v1/debug", "/api/v1/diagnostics", "/api/v1/fs", "/api/v1/health", "/api/v1/history",
		"/api/v1/import", "/api/v1/indexers", "/api/v1/integrations", "/api/v1/line-speed", "/api/v1/logs", "/api/v1/metrics",
		"/api/v1/notifications", "/api/v1/plugin-catalogue", "/api/v1/plugin-installs", "/api/v1/plugin-trust-keys", "/api/v1/plugins", "/api/v1/protocols",
		"/api/v1/push", "/api/v1/queue", "/api/v1/quotas", "/api/v1/remote-sources", "/api/v1/rss", "/api/v1/schedule", "/api/v1/schedules", "/api/v1/servers", "/api/v1/settings",
		"/api/v1/setup", "/api/v1/sorters", "/api/v1/sources", "/api/v1/speedtests", "/api/v1/stats", "/api/v1/status", "/api/v1/storage",
		"/api/v1/tokens", "/api/v1/torrents/peers", "/api/v1/users", "/api/v1/watch", "/api/v1/webhooks", "/api/v1/jobs", "/api/v1/activity")},
}

func classify(method, path string) string {
	for _, r := range routeRules {
		if r.match(method, path) {
			return r.kind
		}
	}
	return ""
}

// TestNoOwnershipLeak fails when a route of the native API can show or change a job of another
// owner, or when a route exists that nobody decided about. It starts the real server, lists every
// route it registered (as TestOpenAPIMatchesRoutes does) and probes each one as a user while
// another user's job exists:
//
//   - every route of one job answers 404 for a job that is not the user's;
//   - every route that lists jobs answers without a trace of another owner's job, while the admin
//     sees it (so the probe cannot pass for lack of data);
//   - every other route is the admin's and answers 403.
//
// A /api/v1 route no rule above matches fails the test: add it to routeRules with the kind it is.
func TestNoOwnershipLeak(t *testing.T) {
	f := newOwnFixture(t)
	if len(f.patterns) < 100 {
		t.Fatalf("only %d routes captured", len(f.patterns))
	}
	secrets := []string{f.bobJob, f.bobName, "bob's"}
	sub := func(path string) string {
		out := path
		for strings.Contains(out, "{") {
			i, j := strings.Index(out, "{"), strings.Index(out, "}")
			name := out[i+1 : j]
			v := "x"
			if name == "id" && strings.HasPrefix(path, "/api/v1/jobs/{id}") {
				v = f.bobJob
			}
			out = out[:i] + v + out[j+1:]
		}
		return out
	}
	probe := func(c *client, method, path string) (int, string) {
		var body io.Reader
		ct := ""
		if method != "GET" && method != "HEAD" {
			body, ct = strings.NewReader("{}"), "application/json"
		}
		req, err := http.NewRequest(method, c.base+path, body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", c.base)
		req.Header.Set("X-CSRF-Token", c.csrf)
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		resp, err := c.hc.Do(req.WithContext(ctx))
		if err != nil {
			return 0, ""
		}
		defer func() { _ = resp.Body.Close() }()
		var sb strings.Builder
		_, _ = io.Copy(&sb, io.LimitReader(resp.Body, 1<<20)) // a stream ends with the timeout
		return resp.StatusCode, sb.String()
	}
	kinds := map[string]int{}
	for _, pat := range f.patterns {
		method, path, ok := strings.Cut(pat, " ")
		if !ok || !strings.HasPrefix(path, "/api/v1/") {
			continue // the SABnzbd API, MCP, metrics and the UI have their own tests
		}
		kind := classify(method, path)
		if strings.HasPrefix(path, "/api/v1/jobs/{id}") {
			kind = "job"
		}
		if kind == "" {
			t.Errorf("route %q is in no rule of routeRules (ownership_test.go): decide whether it is a list, the admin's, the user's own account or public", pat)
			continue
		}
		kinds[kind]++
		if kind == "account" || kind == "public" {
			continue // a person's own sign-in: probing it would sign alice out
		}
		url := sub(path)
		code, body := probe(f.alice, method, url)
		switch kind {
		case "job":
			if code != http.StatusNotFound && code != http.StatusForbidden {
				t.Errorf("%s as alice on bob's job = %d, want 404 (or 403 when her role may not make the call)\n%s", pat, code, body)
			}
			for _, s := range secrets {
				if strings.Contains(body, s) {
					t.Errorf("%s as alice on bob's job leaks %q: %s", pat, s, body)
				}
			}
		case "list":
			if code >= 500 {
				t.Errorf("%s as alice = %d", pat, code)
			}
			for _, s := range secrets {
				if strings.Contains(body, s) {
					t.Errorf("%s as alice shows another owner's job (%q): %s", pat, s, body)
				}
			}
		case "admin":
			if code != http.StatusForbidden {
				t.Errorf("%s as alice = %d, want 403: it is not the user role's", pat, code)
			}
		}
	}
	for _, want := range []string{"job", "list", "admin", "account", "public"} {
		if kinds[want] == 0 {
			t.Errorf("no route of kind %s was found: the rules do not match the routes", want)
		}
	}
	// The probe is only worth something if the admin does see what alice must not.
	for _, path := range []string{"/api/v1/queue", "/api/v1/search?q=Bob", "/api/v1/history?outcome=failed,completed,cancelled"} {
		_, body := probe(f.admin, "GET", path)
		if path != "/api/v1/history?outcome=failed,completed,cancelled" && !strings.Contains(body, f.bobJob) {
			t.Errorf("the admin's %s does not show bob's job: %s", path, body)
		}
	}
	// Alice's search for bob's job finds nothing.
	if _, body := probe(f.alice, "GET", "/api/v1/search?q=Bob"); strings.Contains(body, f.bobJob) {
		t.Errorf("alice's search found bob's job: %s", body)
	}
	t.Logf("probed %v", kinds)
}

// TestKioskStaysViewer fails when a token-only (kiosk) account can be made anything but a viewer
// (GONZBD-ADR-13, kept by GONZBD-ADR-20).
func TestKioskStaysViewer(t *testing.T) {
	f := newOwnFixture(t)
	for _, role := range []string{"user", "admin"} {
		if code := f.admin.json("POST", "/api/v1/users", map[string]any{"username": "kiosk-" + role, "role": role, "signIn": "token"}, nil); code != http.StatusBadRequest {
			t.Errorf("a token-only %s = %d, want 400", role, code)
		}
	}
	var made struct {
		ID int64 `json:"id"`
	}
	if code := f.admin.json("POST", "/api/v1/users", map[string]any{"username": "kiosk-v", "role": "viewer", "signIn": "token"}, &made); code != http.StatusCreated {
		t.Fatalf("a token-only viewer = %d", code)
	}
	if code := f.admin.json("PATCH", "/api/v1/users/"+strconv.FormatInt(made.ID, 10), map[string]any{"role": "user"}, nil); code != http.StatusConflict {
		t.Errorf("making a kiosk a user = %d, want 409", code)
	}
}

// TestServerEndpointRoutesFollowTheServerRoutes fails when the routes of a server's endpoints
// (GONZBD-247: their tuning decisions and the undo) are reachable by a role that may not use the
// server routes they belong with: the user role gets 403 on every one (a server is the admin's,
// ADR-20), and a viewer may read them exactly where it may read the tuning of a server and never
// undo.
func TestServerEndpointRoutesFollowTheServerRoutes(t *testing.T) {
	f := newOwnFixture(t)
	for _, pat := range []string{"GET /api/v1/servers/{id}/endpoints/tuning", "POST /api/v1/servers/{id}/endpoints/tuning/undo",
		"GET /api/v1/servers/{id}/hours", "PUT /api/v1/servers/{id}/hours", "POST /api/v1/servers/{id}/hours/undo", "POST /api/v1/servers/{id}/hours/schedule-rule"} {
		if !slices.Contains(f.patterns, pat) {
			t.Fatalf("route %q is not registered", pat)
		}
	}
	if code := f.admin.json("POST", "/api/v1/users", map[string]any{"username": "vera", "password": ownPW, "role": "viewer"}, nil); code != http.StatusCreated {
		t.Fatalf("create the viewer = %d", code)
	}
	viewer := newUserSession(t, f.admin.base, "vera")
	calls := []struct{ method, path string }{
		{"GET", "/api/v1/servers"},
		{"GET", "/api/v1/servers/x/tuning"},
		{"GET", "/api/v1/servers/x/endpoints/tuning"},
		{"POST", "/api/v1/servers/x/endpoints/tuning/undo"},
		// GONZBD-243: the provider hours are server routes like the rest.
		{"GET", "/api/v1/servers/x/hours"},
		{"PUT", "/api/v1/servers/x/hours"},
		{"POST", "/api/v1/servers/x/hours/undo"},
		{"POST", "/api/v1/servers/x/hours/schedule-rule"},
	}
	for _, c := range calls {
		if code := f.alice.json(c.method, c.path, map[string]any{}, nil); code != http.StatusForbidden {
			t.Errorf("%s %s as a user = %d, want 403", c.method, c.path, code)
		}
	}
	read := viewer.json("GET", "/api/v1/servers/x/tuning", nil, nil)
	if got := viewer.json("GET", "/api/v1/servers/x/endpoints/tuning", nil, nil); (got == http.StatusForbidden) != (read == http.StatusForbidden) {
		t.Errorf("a viewer reading the endpoint tuning = %d, but the server tuning = %d: they must agree", got, read)
	}
	if got := viewer.json("POST", "/api/v1/servers/x/endpoints/tuning/undo", map[string]any{}, nil); got != http.StatusForbidden {
		t.Errorf("a viewer undoing endpoint tuning = %d, want 403", got)
	}
	if got := viewer.json("GET", "/api/v1/servers/x/hours", nil, nil); (got == http.StatusForbidden) != (read == http.StatusForbidden) {
		t.Errorf("a viewer reading the provider hours = %d, but the server tuning = %d: they must agree", got, read)
	}
	for _, c := range []struct{ method, path string }{
		{"PUT", "/api/v1/servers/x/hours"}, {"POST", "/api/v1/servers/x/hours/undo"}, {"POST", "/api/v1/servers/x/hours/schedule-rule"},
	} {
		if got := viewer.json(c.method, c.path, map[string]any{}, nil); got != http.StatusForbidden {
			t.Errorf("a viewer making %s %s = %d, want 403", c.method, c.path, got)
		}
	}
}
