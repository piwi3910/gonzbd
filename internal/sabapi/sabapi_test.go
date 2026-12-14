package sabapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/job"
)

func TestSabAPIAuthAndConfig(t *testing.T) {
	// Fails if version/auth/get_config/get_cats stop matching what Sonarr v4 and
	// Radarr v5 parse, or the NZB key can do anything but add NZBs.
	h := newHarness(t)

	t.Run("version", func(t *testing.T) {
		v := decode[struct{ Version string }](t, h.call(vals("mode", "version")))
		if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(v.Version) {
			t.Fatalf("version %q does not match Sonarr's VersionRegex", v.Version)
		}
		if anon := decode[struct{ Version string }](t, h.call(vals("mode", "version", "apikey", ""))); anon.Version != v.Version {
			t.Fatalf("version without a key = %q", anon.Version)
		}
	})

	t.Run("auth", func(t *testing.T) {
		got := decode[struct{ Auth string }](t, h.call(vals("mode", "auth", "apikey", "")))
		if got.Auth != "apikey" {
			t.Fatalf("auth = %q", got.Auth)
		}
	})

	t.Run("get_config", func(t *testing.T) {
		// SabnzbdConfig: Misc.complete_dir, Categories{Name, Dir, PP string, Priority int}.
		cfg := decode[struct {
			Config struct {
				Misc struct {
					CompleteDir            string   `json:"complete_dir"`
					TvCategories           []string `json:"tv_categories"`
					EnableTVSorting        bool     `json:"enable_tv_sorting"`
					PreCheck               bool     `json:"pre_check"`
					HistoryRetentionOption string   `json:"history_retention_option"`
					HistoryRetentionNumber int      `json:"history_retention_number"`
				} `json:"misc"`
				Categories []struct {
					Name     string `json:"name"`
					Dir      string `json:"dir"`
					PP       string `json:"pp"`
					Script   string `json:"script"`
					Priority int    `json:"priority"`
				} `json:"categories"`
				Servers []any `json:"servers"`
				Sorters []any `json:"sorters"`
			} `json:"config"`
		}](t, h.call(vals("mode", "get_config")))
		c := cfg.Config
		if c.Misc.CompleteDir != h.complete || c.Misc.PreCheck || c.Misc.HistoryRetentionOption != "all" || c.Misc.EnableTVSorting {
			t.Fatalf("misc = %+v", c.Misc)
		}
		names := map[string]string{}
		for _, cat := range c.Categories {
			names[cat.Name] = cat.Dir
			if strings.HasSuffix(cat.Dir, "*") {
				t.Fatalf("category %q dir %q ends in * (Sonarr reads that as job folders off)", cat.Name, cat.Dir)
			}
			if cat.PP == "" {
				t.Fatalf("category %q has no pp", cat.Name)
			}
		}
		if _, ok := names["*"]; !ok || names["tv"] != "tv" || names["movies"] != "movies" {
			t.Fatalf("categories = %v", names)
		}
		if c.Categories[0].Name != "*" || c.Categories[0].Priority != -100 {
			t.Fatalf("default category first with priority -100, got %+v", c.Categories[0])
		}
	})

	t.Run("get_cats", func(t *testing.T) {
		got := decode[struct{ Categories []string }](t, h.call(vals("mode", "get_cats")))
		if strings.Join(got.Categories, ",") != "*,movies,tv" && strings.Join(got.Categories, ",") != "*,tv,movies" {
			t.Fatalf("categories = %v", got.Categories)
		}
	})

	t.Run("fullstatus", func(t *testing.T) {
		got := decode[struct {
			Status struct {
				CompleteDir string `json:"completedir"`
			}
		}](t, h.call(vals("mode", "fullstatus", "skip_dashboard", "1")))
		if got.Status.CompleteDir != h.complete {
			t.Fatalf("completedir = %q", got.Status.CompleteDir)
		}
	})

	t.Run("key errors", func(t *testing.T) {
		for _, mode := range []string{"get_config", "queue", "history", "pause", "fullstatus"} {
			wantError(t, h.call(vals("mode", mode, "apikey", "")), "API Key Required")
			wantError(t, h.call(vals("mode", mode, "apikey", "nope")), "API Key Incorrect")
		}
	})

	t.Run("key in form", func(t *testing.T) {
		resp, err := http.PostForm(h.srv.URL+"/sabnzbd/api", url.Values{"mode": {"get_cats"}, "apikey": {h.main}, "output": {"json"}})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		if got := decode[struct{ Categories []string }](t, readAll(t, resp)); len(got.Categories) == 0 {
			t.Fatal("no categories with the key in the form body")
		}
	})

	t.Run("nzb key refused outside add", func(t *testing.T) {
		j := h.mkJob("keep", "", job.Queued)
		for _, q := range []url.Values{
			vals("mode", "version"), vals("mode", "auth"), vals("mode", "get_config"), vals("mode", "get_cats"),
			vals("mode", "fullstatus"), vals("mode", "queue"), vals("mode", "queue", "name", "delete", "value", "all"),
			vals("mode", "queue", "name", "pause", "value", nzoID(j.ID)), vals("mode", "history"),
			vals("mode", "history", "name", "delete", "archive", "0", "value", "all", "del_files", "1"),
			vals("mode", "pause"), vals("mode", "resume"), vals("mode", "retry", "value", nzoID(j.ID)),
			vals("mode", "switch", "value", nzoID(j.ID), "value2", "0"), vals("mode", "nonsense"),
		} {
			q.Set("apikey", h.nzb)
			wantError(t, h.call(q), "API Key Incorrect")
		}
		if got, _ := h.jobs.Get(context.Background(), j.ID); got.State != job.Queued {
			t.Fatalf("the NZB key changed a job: %s", got.State)
		}
		if p, _ := h.set.DownloadsPaused(context.Background()); p {
			t.Fatal("the NZB key paused downloads")
		}
		// ...and it can add.
		h.fetched["http://x/a.nzb"] = []byte(testNZB)
		add := decode[addResp](t, h.call(vals("mode", "addurl", "name", "http://x/a.nzb", "apikey", h.nzb)))
		if !add.Status || len(add.IDs) != 1 {
			t.Fatalf("NZB key addurl = %+v", add)
		}
		up := decode[addResp](t, h.upload("name", "b.nzb", testNZB, vals("apikey", h.nzb)))
		if !up.Status {
			t.Fatalf("NZB key addfile = %+v", up)
		}
	})

	t.Run("unknown mode", func(t *testing.T) {
		wantError(t, h.call(vals("mode", "nonsense")), "not implemented")
	})
}

func TestSabAPIWithoutSession(t *testing.T) {
	// Fails if the SABnzbd endpoints need a session or CSRF token, stop honouring
	// the base URL, or answer without a key while /api/v1 still demands a session.
	h := newHarness(t)
	srv := httpserver.New(httpserver.Options{BaseURL: "/gonzbd"})
	authSvc := auth.New(h.st, auth.Options{BasePath: "/gonzbd"})
	authSvc.Routes(srv)
	New(Options{
		Keys: keysOf(h), Categories: h.cats, Jobs: h.jobs, Control: h.ctl, Settings: h.set,
		History: StoreHistory{St: h.st}, Submitter: &BasicSubmitter{Jobs: h.jobs, Categories: h.cats},
		CompleteDir: h.complete,
	}).Routes(srv)
	srv.SetMiddleware(authSvc.Middleware)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// An account exists, so /api/v1 demands a session.
	setup, _ := http.NewRequest(http.MethodPost, ts.URL+"/gonzbd/api/v1/auth/setup",
		strings.NewReader(`{"username":"admin","password":"correct horse battery staple"}`))
	setup.Header.Set("Origin", ts.URL)
	setup.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(setup)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode/100 != 2 {
		t.Fatalf("setup: %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	resp, err = http.Get(ts.URL + "/gonzbd/api/v1/queue")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("native API without a session: %d, want 401", resp.StatusCode)
	}

	for _, p := range []string{"/gonzbd/api", "/gonzbd/sabnzbd/api"} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			q := "?output=json&mode=get_cats&apikey="
			req, _ := http.NewRequest(method, ts.URL+p+q+h.main, nil) // no cookie, no CSRF header
			r, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			got := decode[struct{ Categories []string }](t, readAll(t, r))
			if r.StatusCode != 200 || len(got.Categories) == 0 {
				t.Fatalf("%s %s: %d %v", method, p, r.StatusCode, got)
			}
			req, _ = http.NewRequest(method, ts.URL+p+"?output=json&mode=get_cats", nil)
			r, err = http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			if r.StatusCode != 200 {
				t.Fatalf("a key-less request answers HTTP %d, SABnzbd answers 200", r.StatusCode)
			}
			wantError(t, readAll(t, r), "API Key Required")
		}
	}
}
