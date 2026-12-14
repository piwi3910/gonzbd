package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/sorting"
)

// sorterEnv is the API with a store.
func sorterEnv(t *testing.T) *env {
	t.Helper()
	e := addEnv(t)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Intake: e.api.intake})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

type sorterReply struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Position   int      `json:"position"`
	Enabled    bool     `json:"enabled"`
	Categories []string `json:"categories"`
	Types      []string `json:"types"`
	MinSize    int64    `json:"min_size"`
	Format     string   `json:"format"`
	IncludeAPI bool     `json:"include_api"`
}

func TestSorterAPI(t *testing.T) {
	// Fails if a sorter is stored without a valid format, the list is not in the order set, the
	// preview names the wrong sorter or path, or a sorter that opted out sorts an API job.
	e := sorterEnv(t)
	var list struct {
		Sorters []sorterReply `json:"sorters"`
	}
	e.json(t, "GET", "/api/v1/sorters", "", 200, &list)
	if len(list.Sorters) != 0 {
		t.Fatalf("sorting is not off by default: %+v", list.Sorters)
	}
	var tv, movies sorterReply
	e.json(t, "POST", "/api/v1/sorters", `{"name":"TV","categories":["tv"],"types":["tv"],"format":"%sn/Season %s/%sn - S%0sE%0e.%ext"}`, 201, &tv)
	e.json(t, "POST", "/api/v1/sorters", `{"name":"Movies","categories":["movies"],"types":["movie"],"format":"%sn (%y)/%sn (%y).%ext","include_api":true}`, 201, &movies)
	if !tv.Enabled || tv.MinSize != sorting.DefaultMinSize || tv.Position != 0 || movies.Position != 1 || !movies.IncludeAPI || tv.IncludeAPI {
		t.Fatalf("defaults: %+v %+v", tv, movies)
	}
	for _, bad := range []string{`{"name":"","format":"%sn"}`, `{"name":"x","format":""}`, `{"name":"x","format":"/etc/%sn"}`, `{"name":"x","format":"%sn","types":["anime"]}`, `{"name":"x","format":"%sn","min_size":-5}`} {
		e.json(t, "POST", "/api/v1/sorters", bad, 400, nil)
	}

	type preview struct {
		Kind    string `json:"kind"`
		Title   string `json:"title"`
		Matched *struct {
			ID string `json:"id"`
		} `json:"matched"`
		Skipped []struct {
			ID, Reason string
		} `json:"skipped"`
		Path         string `json:"path"`
		RenamesFiles bool   `json:"renames_files"`
	}
	var p preview
	e.json(t, "POST", "/api/v1/sorters/preview", `{"name":"Some.Show.S02E05.720p.HDTV.x264-GRP","category":"tv"}`, 200, &p)
	if p.Kind != "tv" || p.Matched == nil || p.Matched.ID != tv.ID || p.Path != "Some Show/Season 2/Some Show - S02E05.ext" || !p.RenamesFiles {
		t.Errorf("tv preview = %+v", p)
	}
	p = preview{}
	e.json(t, "POST", "/api/v1/sorters/preview", `{"name":"Some.Movie.2020.1080p","category":"tv"}`, 200, &p)
	if p.Matched != nil || p.Path != "" || len(p.Skipped) != 2 || p.Skipped[0].Reason != "type" || p.Skipped[1].Reason != "category" {
		t.Errorf("no match preview = %+v", p)
	}
	p = preview{}
	e.json(t, "POST", "/api/v1/sorters/preview", `{"name":"Some.Show.S02E05.720p","category":"tv","via_api":true}`, 200, &p)
	if p.Matched != nil || len(p.Skipped) == 0 || p.Skipped[0].Reason != "api" {
		t.Errorf("an API job was sorted without the opt-in: %+v", p)
	}
	p = preview{}
	e.json(t, "POST", "/api/v1/sorters/preview", `{"name":"Some.Movie.2020.1080p","category":"movies","via_api":true}`, 200, &p)
	if p.Matched == nil || p.Matched.ID != movies.ID || p.Path != "Some Movie (2020)/Some Movie (2020).ext" {
		t.Errorf("opted-in preview = %+v", p)
	}
	p = preview{}
	e.json(t, "POST", "/api/v1/sorters/preview", `{"name":"Some.Movie.2020.1080p","format":"%title (%y)"}`, 200, &p)
	if p.Matched != nil || p.Path != "Some Movie (2020)/" || p.RenamesFiles {
		t.Errorf("format preview = %+v", p)
	}
	e.json(t, "POST", "/api/v1/sorters/preview", `{"name":""}`, 400, nil)

	// Order, update, delete.
	e.json(t, "PUT", "/api/v1/sorters/order", `{"ids":["`+movies.ID+`"]}`, 200, &list)
	if len(list.Sorters) != 2 || list.Sorters[0].ID != movies.ID || list.Sorters[1].ID != tv.ID {
		t.Errorf("order = %+v", list.Sorters)
	}
	e.json(t, "PUT", "/api/v1/sorters/order", `{"ids":["nope"]}`, 404, nil)
	var upd sorterReply
	e.json(t, "PUT", "/api/v1/sorters/"+tv.ID, `{"enabled":false,"include_api":true}`, 200, &upd)
	if upd.Enabled || !upd.IncludeAPI || upd.Format != tv.Format || upd.Name != "TV" {
		t.Errorf("update = %+v", upd)
	}
	e.json(t, "PUT", "/api/v1/sorters/"+tv.ID, `{"format":""}`, 400, nil)
	e.json(t, "DELETE", "/api/v1/sorters/"+tv.ID, "", 204, nil)
	e.json(t, "GET", "/api/v1/sorters/"+tv.ID, "", 404, nil)
}

// TestSorterSkipsAPIJobsSubmit: what is recorded on a job decides whether sorting leaves it
// alone: a job added through the GUI's session is not an API job, one added with a token is.
func TestSorterSkipsAPIJobsSubmit(t *testing.T) {
	e := sorterEnv(t)
	authSvc := auth.New(e.st, auth.Options{})
	mux := http.NewServeMux()
	authSvc.Routes(mux)
	mux.Handle("/", e.mux)
	h := authSvc.Middleware(mux)
	do := func(method, path string, body *strings.Reader, ct string, opts ...func(*http.Request)) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, body)
		r.Host, r.RemoteAddr = "gonzbd.test", "192.0.2.1:5555"
		r.Header.Set("Origin", "http://gonzbd.test")
		if ct != "" {
			r.Header.Set("Content-Type", ct)
		}
		for _, o := range opts {
			o(r)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const pw = "correct horse battery"
	w := do("POST", "/api/v1/auth/setup", strings.NewReader(`{"username":"root","password":"`+pw+`"}`), "application/json")
	if w.Code != 200 {
		t.Fatalf("setup = %d %s", w.Code, w.Body)
	}
	var sess struct{ CSRFToken string }
	_ = json.Unmarshal(w.Body.Bytes(), &sess)
	var cookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.CookieName {
			cookie = c
		}
	}
	asSession := func(r *http.Request) { r.AddCookie(cookie); r.Header.Set(auth.CSRFHeader, sess.CSRFToken) }
	w = do("POST", "/api/v1/me/tokens", strings.NewReader(`{"name":"tool","scope":"write"}`), "application/json", asSession)
	if w.Code != http.StatusCreated {
		t.Fatalf("token = %d %s", w.Code, w.Body)
	}
	var tok struct{ Token string }
	_ = json.Unmarshal(w.Body.Bytes(), &tok)

	submit := func(file string, opt func(*http.Request)) {
		t.Helper()
		body, ct := form(t, map[string]string{"category": "tv"}, nil, [2]string{file, nzbWith(file)})
		if w := do("POST", "/api/v1/jobs", strings.NewReader(body.String()), ct, opt); w.Code != http.StatusCreated {
			t.Fatalf("submit %s = %d %s", file, w.Code, w.Body)
		}
	}
	submit("From.The.Gui.S01E01.nzb", asSession)
	submit("From.A.Tool.S01E01.nzb", func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok.Token) })
	jobs, err := e.jobs.List(context.Background(), job.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, j := range jobs {
		got[j.Name] = j.ViaAPI
	}
	if len(got) != 2 || got["From.The.Gui.S01E01"] || !got["From.A.Tool.S01E01"] {
		t.Errorf("via_api by job = %v, want the tool's job only", got)
	}
}
