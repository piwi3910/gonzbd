package api

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/schedule"
	"github.com/piwi3910/gonzo/internal/update"
)

func instanceEnv(t *testing.T, rt Runtime) (*env, *outbound.Proxy, *schedule.Scheduler) {
	t.Helper()
	e := newEnv(t, 0)
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(e.st), Apply: e.ctl, Settings: e.set})
	var p outbound.Proxy
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Schedule: sched, Runtime: rt, OutboundProxy: &p,
		Updates: update.New(update.Options{Settings: e.set, Version: "1.2.0"})})
	e.api.Routes(e.mux)
	return e, &p, sched
}

// TestGeneralSettings covers GONZBD-154.1 (General and Network).
// Fails if: the instance name, time zone or base URL is not persisted, the
// time zone is a second setting that the scheduler does not use, a bad value
// is stored instead of refused with the field named, a setting that needs a
// restart does not say so, one that the environment set can be overwritten,
// or the trusted proxies and public URL do not round-trip.
func TestGeneralSettings(t *testing.T) {
	e, _, sched := instanceEnv(t, Runtime{Listen: ":8080", BaseURL: "/running", PublicURL: "https://dl.example.com",
		TrustedProxies: []string{"10.0.0.0/8"}, Provisioned: map[string]bool{"public_url": true}})

	var g generalDTO
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if g.InstanceName != "Gonzo" || g.TimeZone == "" || g.BaseURLRunning != "/running" {
		t.Fatalf("defaults = %+v", g)
	}
	if !g.RestartRequired {
		t.Error("nothing stored, running /running: the pane must say a restart is needed")
	}

	e.json(t, "PUT", "/api/v1/settings/general", `{"instance_name":" Basement box ","time_zone":"Europe/Brussels","base_url":"/gonzo"}`, 200, &g)
	if g.InstanceName != "Basement box" || g.TimeZone != "Europe/Brussels" || g.BaseURL != "/gonzo" || !g.RestartRequired {
		t.Fatalf("after save = %+v", g)
	}
	// The zone is the scheduler's own setting.
	st, err := sched.State(t.Context())
	if err != nil || st.Timezone != "Europe/Brussels" {
		t.Fatalf("scheduler zone = %q (%v), want Europe/Brussels", st.Timezone, err)
	}
	var viaSchedule schedule.State
	e.json(t, "PUT", "/api/v1/schedules", `{"timezone":"Asia/Tokyo","rules":[]}`, 200, &viaSchedule)
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if g.TimeZone != "Asia/Tokyo" {
		t.Fatalf("zone after the scheduler changed it = %q, want Asia/Tokyo", g.TimeZone)
	}

	for body, field := range map[string]string{
		`{"time_zone":"Nowhere/City"}`:                        "time_zone",
		`{"base_url":"gonzo"}`:                                "base_url",
		`{"base_url":"/gonzo/"}`:                              "base_url",
		`{"instance_name":"` + strings.Repeat("x", 61) + `"}`: "instance_name",
		`{"instance_name":"a\u0007b"}`:                        "instance_name",
	} {
		var out struct{ Error, Detail, Field string }
		e.json(t, "PUT", "/api/v1/settings/general", body, 400, &out)
		if out.Field != field || out.Detail == "" {
			t.Errorf("%s: got %+v, want field %s", body, out, field)
		}
	}
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if g.TimeZone != "Asia/Tokyo" || g.BaseURL != "/gonzo" {
		t.Errorf("a refused save changed the stored values: %+v", g)
	}

	var n networkDTO
	e.json(t, "GET", "/api/v1/settings/network", "", 200, &n)
	if n.Listen != ":8080" || n.PublicURL != "https://dl.example.com" || len(n.Provisioned) != 1 || n.Provisioned[0] != "public_url" {
		t.Fatalf("network defaults = %+v", n)
	}
	e.json(t, "PUT", "/api/v1/settings/network", `{"public_url":"https://other.example.com"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/network", `{"trusted_proxies":["192.168.1.0/24"," 172.16.0.1 ","192.168.1.0/24",""]}`, 200, &n)
	if strings.Join(n.TrustedProxies, ",") != "192.168.1.0/24,172.16.0.1" || !n.RestartRequired {
		t.Fatalf("trusted proxies = %+v, want the two entries once and a restart note", n)
	}
	var bad struct{ Field string }
	e.json(t, "PUT", "/api/v1/settings/network", `{"trusted_proxies":["not-an-ip"]}`, 400, &bad)
	if bad.Field != "trusted_proxies" {
		t.Errorf("bad proxy field = %q", bad.Field)
	}
	e.json(t, "GET", "/api/v1/settings/network", "", 200, &n)
	if strings.Join(n.TrustedProxies, ",") != "192.168.1.0/24,172.16.0.1" {
		t.Errorf("a refused save changed the stored proxies: %v", n.TrustedProxies)
	}
}

// TestOutboundProxy covers GONZBD-154.1 (the outbound proxy setting).
// Fails if: the proxy is not stored or not handed to the components that use
// it, an address that is not a proxy address is accepted, the password is
// shown by GET, or saving the masked form back loses the password.
func TestOutboundProxy(t *testing.T) {
	e, live, _ := instanceEnv(t, Runtime{})
	var n networkDTO
	e.json(t, "PUT", "/api/v1/settings/network", `{"outbound_proxy":"http://bob:hunter2@proxy.lan:3128"}`, 200, &n)
	if strings.Contains(n.OutboundProxy, "hunter2") || !strings.Contains(n.OutboundProxy, "bob") {
		t.Fatalf("PUT answered %q: the password must be masked", n.OutboundProxy)
	}
	if u := live.URL(); u == nil || u.Host != "proxy.lan:3128" {
		t.Fatalf("live proxy = %v, want proxy.lan:3128", u)
	}
	if pw, _ := live.URL().User.Password(); pw != "hunter2" {
		t.Fatalf("live password = %q", pw)
	}
	e.json(t, "GET", "/api/v1/settings/network", "", 200, &n)
	if strings.Contains(n.OutboundProxy, "hunter2") {
		t.Fatalf("GET shows the password: %q", n.OutboundProxy)
	}
	e.json(t, "PUT", "/api/v1/settings/network", `{"outbound_proxy":"`+n.OutboundProxy+`"}`, 200, &n)
	if pw, _ := live.URL().User.Password(); pw != "hunter2" {
		t.Fatalf("saving the masked form lost the password: %q", pw)
	}
	var bad struct{ Field string }
	for _, v := range []string{"proxy.lan:3128", "ftp://proxy.lan", "http://proxy.lan/path"} {
		e.json(t, "PUT", "/api/v1/settings/network", `{"outbound_proxy":"`+v+`"}`, 400, &bad)
		if bad.Field != "outbound_proxy" {
			t.Errorf("%s: field %q", v, bad.Field)
		}
	}
	if live.URL() == nil {
		t.Error("a refused save removed the proxy")
	}
	e.json(t, "PUT", "/api/v1/settings/network", `{"outbound_proxy":""}`, 200, &n)
	if n.OutboundProxy != "" || live.URL() != nil {
		t.Fatalf("after removal: stored %q, live %v", n.OutboundProxy, live.URL())
	}
}

// TestAboutUpdates covers the About API: build facts, licences and the
// opt-in switch of the update check.
// Fails if: the check is on by default, the switch does not persist, or the
// build facts or licences are missing.
func TestAboutUpdates(t *testing.T) {
	e, _, _ := instanceEnv(t, Runtime{})
	var a aboutDTO
	e.json(t, "GET", "/api/v1/about", "", 200, &a)
	if a.Version == "" || a.GoVersion == "" || len(a.Licences) == 0 {
		t.Fatalf("about = %+v", a)
	}
	if a.Updates.Enabled {
		t.Fatal("the update check is on by default")
	}
	var st update.Status
	e.json(t, "PUT", "/api/v1/settings/updates", `{"enabled":true}`, 200, &st)
	if !st.Enabled {
		t.Fatalf("status = %+v", st)
	}
	e.json(t, "GET", "/api/v1/about", "", 200, &a)
	if !a.Updates.Enabled {
		t.Fatal("the switch did not persist")
	}
	e.json(t, "PUT", "/api/v1/settings/updates", `{}`, 400, nil)
}

// TestAboutListsDBIPAttribution covers GONZBD-332: the DB-IP data is CC BY 4.0
// and its attribution is mandatory wherever the data is used: the About API
// (which the About page renders), the third-party notices the image carries,
// and the docs pages that list the licences.
// Fails if: any of them stops naming DB-IP, the licence or db-ip.com, or the
// About API reports the lookup as available without a database.
func TestAboutListsDBIPAttribution(t *testing.T) {
	e, _, _ := instanceEnv(t, Runtime{})
	var a aboutDTO
	e.json(t, "GET", "/api/v1/about", "", 200, &a)
	if a.Geo.Source != "DB-IP" || a.Geo.Licence != "CC BY 4.0" || a.Geo.SourceURL != "https://db-ip.com" {
		t.Fatalf("geo credit = %+v", a.Geo)
	}
	if a.Geo.Available || a.Geo.Built != "" {
		t.Fatalf("no database loaded, yet geo = %+v", a.Geo)
	}
	listed := false
	for _, l := range a.Licences {
		if strings.Contains(l.Name, "DB-IP") && l.Licence == "CC BY 4.0" && strings.Contains(l.Note, "db-ip.com") {
			listed = true
		}
	}
	if !listed {
		t.Errorf("the licence list does not credit DB-IP: %+v", a.Licences)
	}
	for _, f := range []string{"THIRD_PARTY_NOTICES.md", "docs/container.md", "docs/index.md", "README.md"} {
		b, err := os.ReadFile("../../" + f) //nolint:gosec // a file of this repository
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"DB-IP", "CC BY 4.0", "https://db-ip.com"} {
			if !strings.Contains(string(b), want) {
				t.Errorf("%s does not contain %q", f, want)
			}
		}
	}
}
