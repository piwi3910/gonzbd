package api

import (
	"context"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

type fakeTorrentNet struct {
	fakeTorrent
	mu        sync.Mutex
	down      string
	refreshed int
	asked     []string
}

func (f *fakeTorrentNet) Status(context.Context) torrentdl.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down != "" {
		return torrentdl.Status{Mode: "interface", State: "down", Reason: f.down}
	}
	return torrentdl.Status{Mode: "direct", State: "direct", Route: "default route"}
}
func (f *fakeTorrentNet) Refresh(context.Context) { f.mu.Lock(); f.refreshed++; f.mu.Unlock() }
func (f *fakeTorrentNet) CheckPort(context.Context) torrentdl.PortCheck {
	return torrentdl.PortCheck{Port: 51413, Result: "free", External: "not_checked"}
}
func (f *fakeTorrentNet) ExternalCheck(_ context.Context, tmpl string) torrentdl.ExternalPortCheck {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.asked = append(f.asked, tmpl)
	return torrentdl.ExternalPortCheck{Port: 51413, Result: "open", Address: "203.0.113.7", Host: torrentdl.PortCheckHost(tmpl)}
}
func (f *fakeTorrentNet) PathDown() (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.down, f.down != ""
}

// TestTorrentNetworkAPI: the network of the torrent client is read and written with the SOCKS5
// password masked, a form that is not finished is refused, a change reaches the downloader at once, and
// a torrent job shows why it waits while the path is down.
func TestTorrentNetworkAPI(t *testing.T) {
	fake := &fakeTorrentNet{fakeTorrent: fakeTorrent{seq: map[string]bool{}}}
	e := torrentEnv(t, fake)
	e.api.torrentIfaces = func() ([]torrentnet.Iface, error) {
		return []torrentnet.Iface{{Name: "wg0", Up: true, Addrs: []net.IP{net.ParseIP("10.2.0.2")}}}, nil
	}

	var got torrentNetworkDTO
	e.json(t, "GET", "/api/v1/settings/torrent-network", "", 200, &got)
	if got.Mode != "direct" || got.Port != 51413 || got.PortMapping || got.Status.State != "direct" || len(got.Interfaces) != 1 || got.Interfaces[0].Addresses[0] != "10.2.0.2" {
		t.Fatalf("defaults %+v", got)
	}

	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"mode":"interface"}`, 400, nil) // no interface yet
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"mode":"socks5"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"mode":"socks5","proxy":"http://p:1"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"mode":"vpn"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"mode":"interface","interface":"wg 0"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"port":80}`, 400, nil)
	e.json(t, "GET", "/api/v1/settings/torrent-network", "", 200, &got)
	if got.Mode != "direct" {
		t.Fatalf("a refused form changed the mode: %+v", got)
	}

	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"mode":"interface","interface":"wg0","port":50555,"port_mapping":true}`, 200, &got)
	if got.Mode != "interface" || got.Interface != "wg0" || got.Port != 50555 || !got.PortMapping {
		t.Fatalf("interface %+v", got)
	}
	if fake.refreshed != 1 {
		t.Errorf("the downloader was told %d times", fake.refreshed)
	}
	// The same port is the one of the download settings.
	var ds downloadSettingsDTO
	e.json(t, "GET", "/api/v1/settings/downloads", "", 200, &ds)
	if ds.TorrentListenPort != 50555 {
		t.Errorf("download settings port %d", ds.TorrentListenPort)
	}

	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"mode":"socks5","proxy":"socks5://me:hunter2@proxy.lan:1080"}`, 200, &got)
	if strings.Contains(got.Proxy, "hunter2") || !strings.Contains(got.Proxy, "me:") || !strings.Contains(got.Proxy, "proxy.lan:1080") {
		t.Fatalf("the proxy is not masked: %q", got.Proxy)
	}
	// A client that sends the mask back keeps the stored password.
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"proxy":"`+got.Proxy+`"}`, 200, &got)
	n, err := e.set.TorrentNet(context.Background())
	if err != nil || n.Proxy != "socks5://me:hunter2@proxy.lan:1080" || n.Mode != "socks5" {
		t.Fatalf("stored %+v %v", n, err)
	}

	var chk torrentPortCheckDTO
	e.json(t, "POST", "/api/v1/settings/torrent-network/check", "", 200, &chk)
	if chk.Result != "free" || chk.External != "not_checked" {
		t.Errorf("check %+v", chk)
	}

	// A torrent job waits with the reason while the path is down, running or not; other jobs do not.
	ctx := context.Background()
	js, err := e.jobs.SubmitBatch(ctx, []job.NewJob{
		{Name: "tor", Kind: job.KindTorrent, Torrent: &job.TorrentSource{Input: job.TorrentMagnet, Magnet: "magnet:?xt=urn:btih:" + strings.Repeat("a", 40)}},
		{Name: "nzb", NZB: []byte("<nzb/>")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if h := e.api.heldByFor(js[0]); h != nil {
		t.Fatalf("held while the path is up: %+v", h)
	}
	fake.mu.Lock()
	fake.down = "interface wg0 is down"
	fake.mu.Unlock()
	if h := e.api.heldByFor(js[0]); h == nil || h.Kind != "network" || h.Message != "interface wg0 is down" {
		t.Errorf("torrent job hold %+v", h)
	}
	if h := e.api.heldByFor(js[1]); h != nil && h.Kind == "network" {
		t.Errorf("an NZB job is held by the torrent network: %+v", h)
	}
}

// TestTorrentExternalPortCheckAPI: nothing is asked before the service's host is confirmed, the
// confirmation is kept per host, and a service address that is not usable is refused.
func TestTorrentExternalPortCheckAPI(t *testing.T) {
	fake := &fakeTorrentNet{fakeTorrent: fakeTorrent{seq: map[string]bool{}}}
	e := torrentEnv(t, fake)

	var got torrentNetworkDTO
	e.json(t, "GET", "/api/v1/settings/torrent-network", "", 200, &got)
	if got.PortCheckURL != "https://ifconfig.co/port/{port}" || got.PortCheckHost != "ifconfig.co" || got.PortCheckConfirmed {
		t.Fatalf("defaults %+v", got)
	}
	var res torrentPortExternalDTO
	e.json(t, "POST", "/api/v1/settings/torrent-network/check-external", "", 409, nil)
	e.json(t, "POST", "/api/v1/settings/torrent-network/check-external", `{"confirm":false}`, 409, nil)
	if len(fake.asked) != 0 {
		t.Fatalf("the service was asked before the confirmation: %v", fake.asked)
	}
	e.json(t, "POST", "/api/v1/settings/torrent-network/check-external", `{"confirm":true}`, 200, &res)
	if res.Result != "open" || res.Address != "203.0.113.7" || res.Host != "ifconfig.co" || len(fake.asked) != 1 {
		t.Fatalf("confirmed run %+v asked %v", res, fake.asked)
	}
	e.json(t, "POST", "/api/v1/settings/torrent-network/check-external", "", 200, &res) // confirmed: no body needed
	e.json(t, "GET", "/api/v1/settings/torrent-network", "", 200, &got)
	if !got.PortCheckConfirmed {
		t.Error("the confirmation was not kept")
	}

	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"port_check_url":"ftp://x/{port}"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"port_check_url":"https://example.org/check"}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"port_check_url":"https://ports.example.org/t/{port}"}`, 200, &got)
	if got.PortCheckHost != "ports.example.org" || got.PortCheckConfirmed {
		t.Fatalf("another service must be confirmed again: %+v", got)
	}
	n := len(fake.asked)
	e.json(t, "POST", "/api/v1/settings/torrent-network/check-external", "", 409, nil)
	if len(fake.asked) != n {
		t.Error("the new service was asked before its confirmation")
	}
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"port_check_url":""}`, 200, &got)
	if got.PortCheckURL != "https://ifconfig.co/port/{port}" || !got.PortCheckConfirmed {
		t.Fatalf("empty restores the default (confirmed earlier): %+v", got)
	}
}

// TestTorrentPortFromEnv: with GONZO_TORRENT_PORT set the listening port the client reads is that port
// whatever is stored, both settings endpoints say so and refuse another port (naming the variable), and the
// same port or none is accepted.
func TestTorrentPortFromEnv(t *testing.T) {
	e := torrentEnv(t, &fakeTorrentNet{fakeTorrent: fakeTorrent{seq: map[string]bool{}}})
	ctx := context.Background()
	if err := e.set.SetTorrentListenPort(ctx, 52000); err != nil { // an older setting the environment overrides
		t.Fatal(err)
	}
	e.set.FixTorrentListenPort(50000)
	if n, _ := e.set.TorrentListenPort(ctx); n != 50000 { // what the downloader's ListenPort reads
		t.Fatalf("listening port %d, want the environment's 50000", n)
	}
	var got torrentNetworkDTO
	e.json(t, "GET", "/api/v1/settings/torrent-network", "", 200, &got)
	if got.Port != 50000 || !got.PortProvisioned {
		t.Fatalf("GET says port %d provisioned %v", got.Port, got.PortProvisioned)
	}
	var eb errorBody
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"port":50001}`, 400, &eb)
	if eb.Field != "port" || !strings.Contains(eb.Detail, "GONZO_TORRENT_PORT") {
		t.Errorf("refusal %+v does not name the variable", eb)
	}
	e.json(t, "PUT", "/api/v1/settings/downloads", `{"torrent_listen_port":50001}`, 400, &eb)
	if !strings.Contains(eb.Detail, "GONZO_TORRENT_PORT") {
		t.Errorf("downloads refusal %+v does not name the variable", eb)
	}
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"port":50000,"port_mapping":true}`, 200, &got)
	e.json(t, "PUT", "/api/v1/settings/torrent-network", `{"port_mapping":false}`, 200, &got)
	if got.Port != 50000 || !got.PortProvisioned {
		t.Errorf("after the accepted saves: port %d provisioned %v", got.Port, got.PortProvisioned)
	}
	if n, _, _ := e.set.Get(ctx, "torrent_listen_port"); n != "52000" {
		t.Errorf("the stored setting changed to %q", n)
	}
}
