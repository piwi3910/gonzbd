package sabapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
)

func TestClientInfo(t *testing.T) {
	// Fails if the version of the client is not read from the User-Agent, or
	// a hostile header leaks into the name or version.
	for ua, want := range map[string][2]string{
		"Sonarr/4.0.9.2244 (ubuntu 22.04)": {"Sonarr", "4.0.9.2244"},
		"Radarr/5.14":                      {"Radarr", "5.14"},
		"Lidarr":                           {"Lidarr", ""},
		"curl/8.1.2":                       {"curl", "8.1.2"},
		"Prowlarr/<script>":                {"Prowlarr", ""},
		"":                                 {"", ""},
		"<b>/1":                            {"", ""},
	} {
		if n, v := ClientInfo(ua); n != want[0] || v != want[1] {
			t.Errorf("ClientInfo(%q) = %q, %q, want %q, %q", ua, n, v, want[0], want[1])
		}
	}
}

// TestOnCall: GONZBD-137. Every authorized call tells OnCall who called and
// with which key scope; a call with a wrong or missing key does not.
// Fails if a refused call is recorded as a client, the scope is not the key's,
// or the open modes without a key count.
func TestOnCall(t *testing.T) {
	h := newHarness(t)
	type call struct{ name, version, scope string }
	var mu sync.Mutex
	var calls []call
	keys := apikeys.NewRepo(h.st)
	api := New(Options{
		Keys: keys, Categories: h.cats, Jobs: h.jobs, Control: h.ctl, Settings: h.set,
		Submitter: &BasicSubmitter{Jobs: h.jobs, Categories: h.cats, Fetch: func(context.Context, string) ([]byte, string, error) {
			return nil, "", io.ErrUnexpectedEOF
		}},
		OnCall: func(client, version string, scope apikeys.Scope) {
			mu.Lock()
			calls = append(calls, call{client, version, string(scope)})
			mu.Unlock()
		},
	})
	mux := http.NewServeMux()
	api.Routes(muxAdapter{mux})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	get := func(ua, query string) {
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api?"+query, nil)
		req.Header.Set("User-Agent", ua)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
	}
	get("Sonarr/4.0.9.2244 (ubuntu)", "mode=queue&output=json&apikey="+h.main)
	get("Radarr/5.14", "mode=addurl&name=http://x.invalid/a.nzb&output=json&apikey="+h.nzb)
	get("Intruder/1.0", "mode=queue&output=json&apikey=0000000000000000000000000000dead")
	get("Intruder/1.0", "mode=queue&output=json")
	get("Sonarr/4.0.9.2244", "mode=version&output=json")
	get("Prowlarr/1.2", "mode=queue&output=json&apikey="+h.nzb) // the NZB key may not list the queue
	mu.Lock()
	defer mu.Unlock()
	want := []call{{"Sonarr", "4.0.9.2244", "main"}, {"Radarr", "5.14", "nzb"}}
	if len(calls) != len(want) || calls[0] != want[0] || calls[1] != want[1] {
		t.Fatalf("calls = %+v, want %+v", calls, want)
	}
}

// TestOnCategory: GONZBD-261. An authorized call names the category it works on in cat (add) or
// category (queue, history); OnCategory hears it, and not for a refused call or one naming none.
// Fails if the apps that import finished jobs are not recognised from their calls, or a call with
// a wrong key counts.
func TestOnCategory(t *testing.T) {
	h := newHarness(t)
	var mu sync.Mutex
	var seen []string
	api := New(Options{
		Keys: apikeys.NewRepo(h.st), Categories: h.cats, Jobs: h.jobs, Control: h.ctl, Settings: h.set,
		Submitter: &BasicSubmitter{Jobs: h.jobs, Categories: h.cats, Fetch: func(context.Context, string) ([]byte, string, error) {
			return nil, "", io.ErrUnexpectedEOF
		}},
		OnCategory: func(_ context.Context, c string) {
			mu.Lock()
			seen = append(seen, c)
			mu.Unlock()
		},
	})
	mux := http.NewServeMux()
	api.Routes(muxAdapter{mux})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	get := func(query string) {
		resp, err := http.Get(srv.URL + "/api?" + query) //nolint:gosec,noctx // the test server
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
	}
	get("mode=queue&output=json&category=tv&apikey=" + h.main)
	get("mode=history&output=json&category=movies&apikey=" + h.main)
	get("mode=addurl&name=http://x.invalid/a.nzb&cat=anime&output=json&apikey=" + h.nzb)
	get("mode=queue&output=json&apikey=" + h.main)
	get("mode=queue&output=json&category=intruder&apikey=0000000000000000000000000000dead")
	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 3 || seen[0] != "tv" || seen[1] != "movies" || seen[2] != "anime" {
		t.Fatalf("categories heard = %v", seen)
	}
}
