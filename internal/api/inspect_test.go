package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

type inspectResp struct {
	Items []struct {
		Index    int    `json:"index"`
		Source   string `json:"source"`
		Status   string `json:"status"`
		Kind     string `json:"kind"`
		Name     string `json:"name"`
		URL      string `json:"url"`
		Size     *int64 `json:"size"`
		InfoHash string `json:"info_hash"`
		Metadata string `json:"metadata"`
		Files    []struct {
			Index    int    `json:"index"`
			Path     string `json:"path"`
			Size     int64  `json:"size"`
			Unwanted bool   `json:"unwanted"`
		} `json:"files"`
		Matches []struct {
			By  string `json:"by"`
			Job struct {
				ID string `json:"id"`
			} `json:"job"`
		} `json:"matches"`
		DuplicateOf *int `json:"duplicate_of"`
		Reason      *struct {
			Code   string            `json:"code"`
			Params map[string]string `json:"params"`
		} `json:"reason"`
	} `json:"items"`
	MaxItems int  `json:"max_items"`
	Complete bool `json:"complete"`
}

// inspectEnv is an API whose intake may fetch loopback links (the test servers) and has a torrent
// downloader that answers from f; complete is the download folder.
func inspectEnv(t *testing.T, f *fakeLookup, complete string) *env {
	t.Helper()
	e := newEnv(t, 0)
	f.TorrentControl = torrentdl.New(torrentdl.Options{Jobs: e.jobs, StateDir: t.TempDir()})
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Torrent: f,
		Intake: intake.New(intake.Options{
			Jobs: e.jobs, Categories: categories.NewRepo(e.st), Torrents: true, CompleteDir: complete,
			AllowPrivate: func(context.Context) bool { return true },
		}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

func (e *env) inspect(t *testing.T, fields map[string]string, urls []string, want int, files ...[2]string) inspectResp {
	t.Helper()
	b, ct := form(t, fields, urls, files...)
	var out inspectResp
	rec := e.do(http.MethodPost, "/api/v1/jobs/inspect", b, ct)
	if rec.Code != want {
		t.Fatalf("POST /jobs/inspect = %d, want %d: %s", rec.Code, want, rec.Body)
	}
	if want == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode %q: %v", rec.Body, err)
		}
	}
	return out
}

const inspectMagnet = "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Some.Release"

func rowCount(t *testing.T, e *env, table string) int {
	t.Helper()
	var n int
	if err := e.st.Read().QueryRowContext(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestInspectMixedList: an NZB file, a .torrent file, a magnet link, a link to an NZB, a link to a web
// file and pasted text each get their kind, name, size, file list and duplicate answer. Fails if an
// item has the wrong kind, a torrent has no file list, a size is invented for a magnet link whose
// metadata was not asked for, or a job that was added before is not named as a duplicate.
func TestInspectMixedList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/get.nzb":
			w.Header().Set("Content-Type", "application/x-nzb")
			_, _ = w.Write([]byte(sampleNZB))
		case "/movie.mkv":
			w.Header().Set("Content-Type", "video/x-matroska")
			w.Header().Set("Content-Length", "123456")
			_, _ = w.Write([]byte("x"))
		}
	}))
	defer srv.Close()
	f := &fakeLookup{}
	e := inspectEnv(t, f, t.TempDir())

	// A job added before: the NZB of the file, which the file then duplicates.
	b, ct := form(t, nil, nil, [2]string{"first.nzb", sampleNZB})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", b, ct); rec.Code != http.StatusCreated {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}

	out := e.inspect(t, map[string]string{"text": "# a comment\n" + inspectMagnet + "\n"},
		[]string{srv.URL + "/get.nzb", srv.URL + "/movie.mkv"}, http.StatusOK,
		[2]string{"first.nzb", sampleNZB}, [2]string{"Rel.torrent", string(releaseTorrent(t))})
	if len(out.Items) != 5 || !out.Complete || out.MaxItems != maxInspectItems {
		t.Fatalf("answer: %+v", out)
	}
	nzbFile, tor, nzbLink, web := out.Items[0], out.Items[1], out.Items[2], out.Items[3]
	if nzbFile.Source != "file" || nzbFile.Kind != "nzb" || nzbFile.Status != "ok" || nzbFile.Size == nil || *nzbFile.Size == 0 {
		t.Errorf("NZB file: %+v", nzbFile)
	}
	if len(nzbFile.Matches) != 1 || nzbFile.Matches[0].By != "hash" {
		t.Errorf("NZB file is not named as the duplicate of the job added: %+v", nzbFile.Matches)
	}
	if tor.Kind != "torrent" || tor.Status != "ok" || tor.Size == nil || *tor.Size != 200 || len(tor.Files) != 3 || tor.InfoHash == "" {
		t.Errorf("torrent file: %+v", tor)
	}
	if nzbLink.Source != "link" || nzbLink.Kind != "nzb" || nzbLink.Status != "ok" || nzbLink.Size == nil {
		t.Errorf("NZB link: %+v", nzbLink)
	}
	if len(nzbLink.Matches) != 1 || nzbLink.Matches[0].By != "hash" || nzbLink.DuplicateOf == nil || *nzbLink.DuplicateOf != 0 {
		t.Errorf("NZB link should duplicate the job and the first file: %+v", nzbLink)
	}
	if web.Kind != "http" || web.Status != "ok" || web.Name != "movie.mkv" || web.Size == nil || *web.Size != 123456 {
		t.Errorf("web file: %+v", web)
	}
	// The pasted text comes last: its magnet link is the fifth item, after the files and the links.
	mg := out.Items[4]
	if mg.Source != "text" || mg.Kind != "torrent" || mg.Status != "ok" || mg.Size != nil || mg.Metadata != "not_requested" ||
		mg.InfoHash != "0123456789abcdef0123456789abcdef01234567" || mg.Name != "Some.Release" {
		t.Errorf("magnet: %+v", mg)
	}
	if f.lookups() != 0 {
		t.Errorf("the swarm was asked for a magnet link whose metadata nobody asked for: %d lookups", f.lookups())
	}

	// With fetch_metadata the swarm is asked and the answer has the size and the files.
	f.set(torrentdl.Preview{Summary: torrentmeta.Summary{InfoHash: "0123456789abcdef0123456789abcdef01234567", Name: "Some.Release", Total: 77,
		Files: []torrentmeta.File{{Index: 0, Path: "a.mkv", Size: 77}}}}, nil)
	out = e.inspect(t, map[string]string{"fetch_metadata": "true"}, []string{inspectMagnet}, http.StatusOK)
	if mg := out.Items[0]; mg.Status != "ok" || mg.Metadata != "fetched" || mg.Size == nil || *mg.Size != 77 || len(mg.Files) != 1 {
		t.Errorf("magnet with metadata: %+v", mg)
	}
}

// TestInspectStoresNothing: inspecting a file, a link and a magnet link (with a metadata lookup)
// leaves the job and history tables and the download folder as they were. Fails if the call records a
// job, a history row or a file.
func TestInspectStoresNothing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/x-nzb")
		_, _ = w.Write([]byte(sampleNZB))
	}))
	defer srv.Close()
	f := &fakeLookup{}
	complete := t.TempDir()
	e := inspectEnv(t, f, complete)
	f.set(torrentdl.Preview{Summary: torrentmeta.Summary{InfoHash: "0123456789abcdef0123456789abcdef01234567", Total: 1}}, nil)
	jobs, hist := rowCount(t, e, "jobs"), rowCount(t, e, "job_history")
	e.inspect(t, map[string]string{"fetch_metadata": "true"}, []string{srv.URL + "/a.nzb", inspectMagnet}, http.StatusOK,
		[2]string{"a.nzb", sampleNZB}, [2]string{"Rel.torrent", string(releaseTorrent(t))})
	if got := rowCount(t, e, "jobs"); got != jobs {
		t.Errorf("jobs: %d, was %d", got, jobs)
	}
	if got := rowCount(t, e, "job_history"); got != hist {
		t.Errorf("history rows: %d, was %d", got, hist)
	}
	if ents, _ := os.ReadDir(complete); len(ents) != 0 {
		t.Errorf("the download folder holds %d entries", len(ents))
	}
	if cands, _ := e.jobs.DuplicateCandidates(context.Background()); len(cands) != 0 {
		t.Errorf("candidates after the call: %d", len(cands))
	}
}

// TestInspectMagnetMetadataPending: a magnet link whose metadata does not arrive within the bound is
// metadata_pending with the fields known without it, not an error. Fails if the call answers an error
// status or a non-200, or drops the name and info hash.
func TestInspectMagnetMetadataPending(t *testing.T) {
	f := &fakeLookup{}
	e := inspectEnv(t, f, t.TempDir())
	f.set(torrentdl.Preview{}, torrentdl.ErrNoMetadata)
	out := e.inspect(t, map[string]string{"fetch_metadata": "true"}, []string{inspectMagnet}, http.StatusOK)
	it := out.Items[0]
	if it.Status != "metadata_pending" || it.Name != "Some.Release" || it.InfoHash == "" || it.Kind != "torrent" || it.Size != nil ||
		it.Reason == nil || it.Reason.Code != "no_metadata" || it.Metadata != "pending" {
		t.Errorf("item: %+v", it)
	}

	// The bound is the wait of the call: a lookup that never answers is cut at it.
	e.api.inspectMetadata = 50 * time.Millisecond
	e.api.torrent = hangLookup{f}
	start := time.Now()
	out = e.inspect(t, map[string]string{"fetch_metadata": "true"}, []string{inspectMagnet}, http.StatusOK)
	if it := out.Items[0]; it.Status != "metadata_pending" || time.Since(start) > 5*time.Second {
		t.Errorf("a lookup that hangs: %+v after %s", it, time.Since(start))
	}
}

// hangLookup answers no metadata until its context ends.
type hangLookup struct{ *fakeLookup }

func (hangLookup) Metadata(ctx context.Context, _ string) (torrentdl.Preview, error) {
	<-ctx.Done()
	return torrentdl.Preview{}, ctx.Err()
}

// TestInspectReasonCodesMatchAdd: an item that POST /jobs refuses is answered with the same reason
// code and params. Fails if a torrent on an installation without a torrent downloader is accepted by
// the inspection, or the code or the kind param differs from the 422 of POST /jobs.
func TestInspectReasonCodesMatchAdd(t *testing.T) {
	e := newEnv(t, 0) // no torrent downloader: a magnet link is kind_not_supported
	b, ct := form(t, nil, []string{inspectMagnet})
	rec := e.do(http.MethodPost, "/api/v1/jobs", b, ct)
	var add struct {
		Reason string            `json:"reason"`
		Params map[string]string `json:"params"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &add)
	if rec.Code != http.StatusUnprocessableEntity || add.Reason != "kind_not_supported" || add.Params["kind"] != "torrent" {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	out := e.inspect(t, nil, []string{inspectMagnet}, http.StatusOK, [2]string{"Rel.torrent", string(releaseTorrent(t))})
	for _, it := range out.Items {
		if it.Status != "refused" || it.Kind != "torrent" || it.Reason == nil || it.Reason.Code != add.Reason || it.Reason.Params["kind"] != add.Params["kind"] {
			t.Errorf("inspect: %+v reason %+v, add answered %+v", it, it.Reason, add)
		}
	}
	// A remote address with no remote downloader is refused the same way.
	out = e.inspect(t, nil, []string{"sftp://host/file"}, http.StatusOK)
	if it := out.Items[0]; it.Status != "refused" || it.Reason == nil || it.Reason.Code != "kind_not_supported" || it.Reason.Params["kind"] != "remote" || it.Kind != "remote" {
		t.Errorf("remote: %+v %+v", it, it.Reason)
	}
	// An NZB that is no NZB is refused without a code of its own, as POST /jobs answers 400.
	out = e.inspect(t, nil, nil, http.StatusOK, [2]string{"bad.nzb", "this is not an NZB"})
	if it := out.Items[0]; it.Status != "refused" || it.Reason == nil || it.Reason.Code != "invalid" {
		t.Errorf("bad NZB: %+v %+v", it, it.Reason)
	}
}

// TestInspect200LinksBounded: a list of 200 links is answered within the deadline, never fetches more
// than the fetch slots at once, and returns the links not reached in time as pending. Fails if the
// call outlives its deadline by much, runs more fetches at once than the slots allow, or leaves an
// unreached link out of the answer.
func TestInspect200LinksBounded(t *testing.T) {
	var running, peak atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := running.Add(1)
		defer running.Add(-1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(60 * time.Millisecond)
		w.Header().Set("Content-Type", "application/x-nzb")
		_, _ = w.Write([]byte(sampleNZB))
	}))
	defer srv.Close()
	e := inspectEnv(t, &fakeLookup{}, t.TempDir())
	e.api.inspectDeadline = 500 * time.Millisecond
	urls := make([]string, maxInspectItems)
	for i := range urls {
		urls[i] = srv.URL + "/n" + strconv.Itoa(i) + ".nzb"
	}
	start := time.Now()
	out := e.inspect(t, nil, urls, http.StatusOK)
	if el := time.Since(start); el > 3*time.Second {
		t.Errorf("answered after %s", el)
	}
	if len(out.Items) != maxInspectItems || out.Complete {
		t.Fatalf("items %d complete %v", len(out.Items), out.Complete)
	}
	var ok, pending int
	for _, it := range out.Items {
		switch it.Status {
		case "ok":
			ok++
		case "pending":
			pending++
		default:
			t.Errorf("item %d: %s %+v", it.Index, it.Status, it.Reason)
		}
	}
	if ok == 0 || pending == 0 {
		t.Errorf("ok %d, pending %d: want some of each", ok, pending)
	}
	if p := peak.Load(); p > 4 {
		t.Errorf("%d fetches at once, the slots are 4", p)
	}
}

// TestInspectTooManyItems: more than the item cap is refused with the code too_many_items and the cap
// as a param, before anything is fetched.
func TestInspectTooManyItems(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	e := inspectEnv(t, &fakeLookup{}, t.TempDir())
	urls := make([]string, maxInspectItems+1)
	for i := range urls {
		urls[i] = srv.URL + "/n" + strconv.Itoa(i)
	}
	for name, do := range map[string]func() *httptest.ResponseRecorder{
		"form": func() *httptest.ResponseRecorder {
			b, ct := form(t, nil, urls)
			return e.do(http.MethodPost, "/api/v1/jobs/inspect", b, ct)
		},
		"json text": func() *httptest.ResponseRecorder {
			return e.do(http.MethodPost, "/api/v1/jobs/inspect", strings.NewReader(`{"text": `+strconv.Quote(strings.Join(urls, "\n"))+`}`), "application/json")
		},
	} {
		rec := do()
		var body struct {
			Reason string            `json:"reason"`
			Params map[string]string `json:"params"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != http.StatusBadRequest || body.Reason != "too_many_items" || body.Params["max"] != strconv.Itoa(maxInspectItems) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("%d links were fetched", hits.Load())
	}
}

// TestInspectLinkGuards: a link to a loopback address is refused by the address policy like the fetch
// of a URL submission, a redirect to one is too, and a body over the NZB limit is refused. Fails if
// the inspection reaches a private address while url_fetch_allow_private is off, follows a redirect
// there, or reads an oversized NZB.
func TestInspectLinkGuards(t *testing.T) {
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/x-nzb")
		_, _ = w.Write([]byte(sampleNZB))
	}))
	defer target.Close()
	e := newEnv(t, 0)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set,
		Intake: intake.New(intake.Options{Jobs: e.jobs, MaxNZBBytes: 1024}), // loopback is not allowed
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	out := e.inspect(t, nil, []string{target.URL + "/a.nzb", "ftp2://x", "file:///etc/passwd"}, http.StatusOK)
	for i, it := range out.Items {
		if it.Status == "ok" {
			t.Errorf("item %d reached: %+v", i, it)
		}
	}
	if it := out.Items[0]; it.Status != "error" || it.Reason == nil || it.Reason.Code != "fetch_failed" {
		t.Errorf("loopback link: %+v %+v", it, it.Reason)
	}
	if hits.Load() != 0 {
		t.Errorf("the private address was reached %d times", hits.Load())
	}

	// With the policy open, a redirect is followed only up to the limit and an oversized body is refused.
	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/loop" {
			http.Redirect(w, r, "/loop", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/x-nzb")
		_, _ = w.Write([]byte(strings.Repeat("<!-- -->", 400) + sampleNZB))
	}))
	defer big.Close()
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set,
		Intake: intake.New(intake.Options{Jobs: e.jobs, MaxNZBBytes: 1024, AllowPrivate: func(context.Context) bool { return true }}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	out = e.inspect(t, nil, []string{big.URL + "/big.nzb", big.URL + "/loop"}, http.StatusOK)
	if it := out.Items[0]; it.Status != "refused" {
		t.Errorf("oversized NZB: %+v %+v", it, it.Reason)
	}
	if it := out.Items[1]; it.Status != "error" || it.Reason == nil || !strings.Contains(it.Reason.Code, "fetch") {
		t.Errorf("redirect loop: %+v %+v", it, it.Reason)
	}
}

// TestInspectJSONAndPastedNZB: the call also takes JSON, and pasted text that is an NZB document is one
// NZB item, not a list of links. Fails if the JSON body is refused or the pasted NZB is read as links.
func TestInspectJSONAndPastedNZB(t *testing.T) {
	e := inspectEnv(t, &fakeLookup{}, t.TempDir())
	body := `{"links": ["` + inspectMagnet + `"], "text": ` + strconv.Quote(sampleNZB) + `}`
	rec := e.do(http.MethodPost, "/api/v1/jobs/inspect", strings.NewReader(body), "application/json")
	var out inspectResp
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK || len(out.Items) != 2 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if out.Items[0].Kind != "torrent" || out.Items[1].Kind != "nzb" || out.Items[1].Source != "text" || out.Items[1].Status != "ok" {
		t.Errorf("items: %+v", out.Items)
	}
	if rec := e.do(http.MethodPost, "/api/v1/jobs/inspect", strings.NewReader(`{"text": " \n"}`), "application/json"); rec.Code != http.StatusBadRequest {
		t.Errorf("nothing to inspect: %d %s", rec.Code, rec.Body)
	}
}
