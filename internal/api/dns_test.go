package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/schedule"
	"github.com/piwi3910/gonzo/internal/update"
)

// TestNetworkSettingsDNSServers covers GONZBD-343: PUT /settings/network accepts dns_servers with
// validation, GET returns them, and a saved list is in force at once.
// Fails if: a hostname, a bad port or a fifth server is accepted, a refused save changes the stored
// list, the list is not normalized, or the set in use does not follow the saved list.
func TestNetworkSettingsDNSServers(t *testing.T) {
	e := newEnv(t, 0)
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(e.st), Apply: e.ctl, Settings: e.set})
	var set netdns.Set
	var p outbound.Proxy
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Schedule: sched, OutboundProxy: &p, DNS: &set,
		Updates: update.New(update.Options{Settings: e.set, Version: "1.2.0"})})
	e.api.Routes(e.mux)

	var n networkDTO
	e.json(t, "GET", "/api/v1/settings/network", "", 200, &n)
	if n.DNSServers == nil || len(n.DNSServers) != 0 {
		t.Fatalf("default dns_servers = %#v, want an empty list", n.DNSServers)
	}
	e.json(t, "PUT", "/api/v1/settings/network", `{"dns_servers":[" 1.1.1.1 ","9.9.9.9:5353","[2606:4700:4700::1111]:53","1.1.1.1:53"]}`, 200, &n)
	if got := strings.Join(n.DNSServers, ","); got != "1.1.1.1,9.9.9.9:5353,2606:4700:4700::1111" {
		t.Fatalf("saved list = %s", got)
	}
	if got := strings.Join(set.Servers(), ","); got != "1.1.1.1:53,9.9.9.9:5353,[2606:4700:4700::1111]:53" {
		t.Fatalf("the set in use = %s, want it to follow the save at once", got)
	}
	if len(n.DNSStatus) != 3 {
		t.Errorf("dns_status = %+v, want one entry per server", n.DNSStatus)
	}
	for _, body := range []string{
		`{"dns_servers":["dns.example.com"]}`,
		`{"dns_servers":["1.1.1.1:0"]}`,
		`{"dns_servers":["1.1.1.1","2.2.2.2","3.3.3.3","4.4.4.4","5.5.5.5"]}`,
	} {
		var bad struct{ Field string }
		e.json(t, "PUT", "/api/v1/settings/network", body, 400, &bad)
		if bad.Field != "dns_servers" {
			t.Errorf("%s: field = %q", body, bad.Field)
		}
	}
	e.json(t, "GET", "/api/v1/settings/network", "", 200, &n)
	if len(n.DNSServers) != 3 || len(set.Servers()) != 3 {
		t.Errorf("a refused save changed the list: %v", n.DNSServers)
	}
	// Other network fields leave the list alone; an empty list means the system resolver.
	e.json(t, "PUT", "/api/v1/settings/network", `{"news_proxy":""}`, 200, &n)
	if len(n.DNSServers) != 3 {
		t.Errorf("an unrelated save cleared the list: %v", n.DNSServers)
	}
	e.json(t, "PUT", "/api/v1/settings/network", `{"dns_servers":[]}`, 200, &n)
	if len(n.DNSServers) != 0 || len(set.Servers()) != 0 {
		t.Errorf("an empty list left %v / %v", n.DNSServers, set.Servers())
	}
}

// TestNetworkSettingsIPv6Mode covers GONZBD-344: PUT /settings/network accepts ipv6 as enabled
// (default), prefer_ipv4 or disabled, GET returns it, and a saved mode is in force at once.
// Fails if: another value is accepted, a refused save changes the mode, an unrelated save resets it,
// or the set in use does not follow the saved mode.
func TestNetworkSettingsIPv6Mode(t *testing.T) {
	e := newEnv(t, 0)
	sched := schedule.New(schedule.Options{Repo: schedule.NewRepo(e.st), Apply: e.ctl, Settings: e.set})
	var set netdns.Set
	var p outbound.Proxy
	e.mux = http.NewServeMux()
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Store: e.st, Schedule: sched, OutboundProxy: &p, DNS: &set,
		Updates: update.New(update.Options{Settings: e.set, Version: "1.2.0"})})
	e.api.Routes(e.mux)

	var n networkDTO
	e.json(t, "GET", "/api/v1/settings/network", "", 200, &n)
	if n.IPv6 != "enabled" || set.IPv6() != netdns.IPv6Enabled {
		t.Fatalf("default ipv6 = %q / %q, want enabled", n.IPv6, set.IPv6())
	}
	for _, mode := range []string{"prefer_ipv4", "disabled", "enabled"} {
		e.json(t, "PUT", "/api/v1/settings/network", `{"ipv6":"`+mode+`"}`, 200, &n)
		if n.IPv6 != mode || string(set.IPv6()) != mode {
			t.Fatalf("saved %s: answer %q, in force %q", mode, n.IPv6, set.IPv6())
		}
	}
	e.json(t, "PUT", "/api/v1/settings/network", `{"ipv6":"disabled"}`, 200, &n)
	for _, body := range []string{`{"ipv6":"off"}`, `{"ipv6":"IPv4"}`, `{"ipv6":"true"}`} {
		var bad struct{ Field string }
		e.json(t, "PUT", "/api/v1/settings/network", body, 400, &bad)
		if bad.Field != "ipv6" {
			t.Errorf("%s: field = %q", body, bad.Field)
		}
	}
	e.json(t, "GET", "/api/v1/settings/network", "", 200, &n)
	if n.IPv6 != "disabled" || set.IPv6() != netdns.IPv6Disabled {
		t.Errorf("a refused save changed the mode: %q / %q", n.IPv6, set.IPv6())
	}
	e.json(t, "PUT", "/api/v1/settings/network", `{"news_proxy":""}`, 200, &n)
	if n.IPv6 != "disabled" {
		t.Errorf("an unrelated save reset the mode: %q", n.IPv6)
	}
}
