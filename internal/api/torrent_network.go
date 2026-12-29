package api

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzo/internal/nntp"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// The network of the torrent client (GONZBD-230, GONZBD-ADR-19): where torrent traffic may go (the
// default route, one network interface such as a VPN, or a SOCKS5 proxy), the listening port, and the
// state of the kill switch. The SOCKS5 address carries credentials, so it is shown masked and a client
// that sends the mask back keeps the stored password; masking is not encryption.

func (a *API) torrentNetworkRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/torrent-network", a.getTorrentNetwork)
	h("PUT /api/v1/settings/torrent-network", a.putTorrentNetwork)
	h("POST /api/v1/settings/torrent-network/check", a.checkTorrentPort)
	h("POST /api/v1/settings/torrent-network/check-external", a.checkTorrentPortExternal)
}

// TorrentNetwork is what the API needs of the torrent downloader to show and apply the network.
type TorrentNetwork interface {
	Status(ctx context.Context) torrentdl.Status
	Refresh(ctx context.Context)
	CheckPort(ctx context.Context) torrentdl.PortCheck
	PathDown() (reason string, down bool)
	ExternalCheck(ctx context.Context, urlTemplate string) torrentdl.ExternalPortCheck
}

type torrentIfaceDTO struct {
	Name      string   `json:"name"`
	Up        bool     `json:"up"`
	Addresses []string `json:"addresses"`
}

type torrentNetStatusDTO struct {
	// State is "direct" (the default route: the address is exposed), "up" or "down" (the kill switch
	// holds the torrents back).
	State string `json:"state"`
	// Reason says why the path is down.
	Reason string `json:"reason,omitempty"`
	// Route describes where traffic leaves from, without credentials.
	Route string `json:"route,omitempty"`
	// Running is whether the torrent client exists now.
	Running bool `json:"running"`
}

type torrentNetworkDTO struct {
	// Mode is "direct", "interface" or "socks5".
	Mode      string `json:"mode"`
	Interface string `json:"interface"`
	// Proxy is the SOCKS5 address with its password masked.
	Proxy string `json:"proxy"`
	// PortMapping is whether UPnP and NAT-PMP may map the port; it applies to the direct mode only.
	PortMapping bool `json:"port_mapping"`
	// Port is the TCP and UDP port the client listens on (torrent_listen_port, the same setting as in
	// the download settings).
	Port int `json:"port"`
	// PortCheckURL is the service of the test from the internet, with {port}; PortCheckHost is its host
	// and PortCheckConfirmed whether the user confirmed that host (nothing is sent before).
	PortCheckURL       string `json:"port_check_url"`
	PortCheckHost      string `json:"port_check_host"`
	PortCheckConfirmed bool   `json:"port_check_confirmed"`
	PortProvisioned    bool   `json:"port_provisioned"`
	// MaxPeersPerTorrent is the most peers one torrent connects to (1 to 500; a torrent's own limit
	// overrides it). It applies to running torrents at once.
	MaxPeersPerTorrent int `json:"max_peers_per_torrent"`
	// Encryption is "prefer", "require" (a peer without encryption is refused) or "disable".
	Encryption string `json:"encryption"`
	// DHT and PEX allow the distributed hash table and peer exchange as sources of peers. A private
	// torrent never uses either, whatever these say.
	DHT bool `json:"dht"`
	PEX bool `json:"pex"`
	// RestartRequired is true while the running client was made with other encryption, DHT or PEX
	// settings than the stored ones; they apply when the client starts next (after the last torrent job
	// has left it).
	RestartRequired bool                `json:"restart_required"`
	Interfaces      []torrentIfaceDTO   `json:"interfaces"`
	Status          torrentNetStatusDTO `json:"status"`
}

var ifaceName = regexp.MustCompile(`^[A-Za-z0-9_.:@+-]{1,64}$`)

// refuseFixedTorrentPort answers 400 (as the base URL does) and returns true when the environment fixes the listening port and
// the request asks for another one; the same port, or none, is fine.
func refuseFixedTorrentPort(w http.ResponseWriter, s *settings.Store, port *int, field string) bool {
	fixed, ok := s.TorrentListenPortFixed()
	if !ok || port == nil || *port == fixed {
		return false
	}
	writeFieldErr(w, "the torrent port is set outside the app", "GONZO_TORRENT_PORT sets it to "+strconv.Itoa(fixed)+"; change it there", field)
	return true
}

func (a *API) torrentNet() TorrentNetwork {
	n, _ := a.torrent.(TorrentNetwork)
	return n
}

func (a *API) torrentNetworkDTO(ctx context.Context) (torrentNetworkDTO, error) {
	d := torrentNetworkDTO{Mode: "direct", Port: settings.DefaultTorrentListenPort, PortCheckURL: settings.DefaultTorrentPortCheckURL, PortCheckHost: torrentdl.PortCheckHost(settings.DefaultTorrentPortCheckURL), MaxPeersPerTorrent: settings.DefaultTorrentMaxPeers, Encryption: settings.DefaultTorrentEncryption, DHT: true, PEX: true, Interfaces: []torrentIfaceDTO{}, Status: torrentNetStatusDTO{State: "direct"}}
	if a.settings != nil {
		n, err := a.settings.TorrentNet(ctx)
		if err != nil {
			return d, err
		}
		d.Mode, d.Interface, d.Proxy, d.PortMapping = n.Mode, n.Interface, outbound.Masked(n.Proxy), n.PortMapping
		if d.Port, err = a.settings.TorrentListenPort(ctx); err != nil {
			return d, err
		}
		if d.PortCheckURL, err = a.settings.TorrentPortCheckURL(ctx); err != nil {
			return d, err
		}
		d.PortCheckHost = torrentdl.PortCheckHost(d.PortCheckURL)
		if c, err := a.settings.TorrentPortCheckConfirmed(ctx); err == nil {
			d.PortCheckConfirmed = d.PortCheckHost != "" && c == d.PortCheckHost
		}
		_, d.PortProvisioned = a.settings.TorrentListenPortFixed()
		pg, err := a.settings.TorrentPeering(ctx)
		if err != nil {
			return d, err
		}
		d.MaxPeersPerTorrent, d.Encryption, d.DHT, d.PEX = pg.MaxPeers, pg.Encryption, pg.DHT, pg.PEX
	}
	list := torrentnet.SystemInterfaces
	if a.torrentIfaces != nil {
		list = a.torrentIfaces
	}
	if ifs, err := list(); err == nil {
		for _, i := range ifs {
			it := torrentIfaceDTO{Name: i.Name, Up: i.Up, Addresses: []string{}}
			for _, ip := range i.Addrs {
				it.Addresses = append(it.Addresses, ip.String())
			}
			d.Interfaces = append(d.Interfaces, it)
		}
	}
	if tn := a.torrentNet(); tn != nil {
		st := tn.Status(ctx)
		d.Status = torrentNetStatusDTO{State: st.State, Reason: st.Reason, Route: st.Route, Running: st.Running}
	}
	if rr, ok := a.torrent.(interface {
		RestartRequired(torrentdl.Peering) bool
	}); ok {
		d.RestartRequired = rr.RestartRequired(torrentdl.Peering{Encryption: d.Encryption, DHT: d.DHT, PEX: d.PEX})
	}
	return d, nil
}

func (a *API) getTorrentNetwork(w http.ResponseWriter, r *http.Request) {
	d, err := a.torrentNetworkDTO(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *API) putTorrentNetwork(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	var body struct {
		Mode        *string `json:"mode"`
		Interface   *string `json:"interface"`
		Proxy       *string `json:"proxy"`
		PortMapping *bool   `json:"port_mapping"`
		Port        *int    `json:"port"`
		// MaxPeersPerTorrent (1 to 500), Encryption ("prefer", "require", "disable"), DHT and PEX are the
		// peer settings of the client (GONZBD-346).
		MaxPeersPerTorrent *int    `json:"max_peers_per_torrent"`
		Encryption         *string `json:"encryption"`
		DHT                *bool   `json:"dht"`
		PEX                *bool   `json:"pex"`
		// PortCheckURL is the service of the test from the internet; "" restores the default.
		PortCheckURL *string `json:"port_check_url"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	ctx := r.Context()
	cur, err := a.settings.TorrentNet(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	next := cur
	if body.Mode != nil {
		next.Mode = strings.TrimSpace(*body.Mode)
		if !torrentnet.Mode(next.Mode).Valid() {
			writeFieldErr(w, "invalid mode", `use "direct", "interface" or "socks5"`, "mode")
			return
		}
	}
	if body.Interface != nil {
		next.Interface = strings.TrimSpace(*body.Interface)
		if next.Interface != "" && !ifaceName.MatchString(next.Interface) {
			writeFieldErr(w, "invalid interface", "an interface name has up to 64 letters, digits and . _ : @ + -", "interface")
			return
		}
	}
	if body.Proxy != nil {
		next.Proxy = outbound.KeepPassword(strings.TrimSpace(*body.Proxy), cur.Proxy)
		if _, err := nntp.ParseProxy(next.Proxy); err != nil {
			writeFieldErr(w, "invalid proxy", err.Error(), "proxy")
			return
		}
	}
	if body.PortMapping != nil {
		next.PortMapping = *body.PortMapping
	}
	// A mode needs what it binds to. The path being down is not an error (the kill switch handles it),
	// but a mode with nothing to bind to is a form that is not finished.
	if next.Mode == "interface" && next.Interface == "" {
		writeFieldErr(w, "no interface", "choose the network interface the torrents use", "interface")
		return
	}
	if next.Mode == "socks5" && next.Proxy == "" {
		writeFieldErr(w, "no proxy", "enter the SOCKS5 address, for example socks5://proxy.lan:1080", "proxy")
		return
	}
	if p := body.Port; p != nil && (*p < settings.MinTorrentListenPort || *p > settings.MaxTorrentListenPort) {
		writeFieldErr(w, "invalid port", "use "+strconv.Itoa(settings.MinTorrentListenPort)+" to "+strconv.Itoa(settings.MaxTorrentListenPort), "port")
		return
	}
	if u := body.PortCheckURL; u != nil {
		*u = strings.TrimSpace(*u)
		if *u != "" && torrentdl.PortCheckHost(*u) == "" {
			writeFieldErr(w, "invalid service address", "use an http or https address with a host and {port} where the port goes", "port_check_url")
			return
		}
	}
	peering, err := a.settings.TorrentPeering(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	if p := body.MaxPeersPerTorrent; p != nil {
		if *p < settings.MinTorrentMaxPeers || *p > settings.MaxTorrentMaxPeers {
			writeFieldErr(w, "invalid peer limit", "use "+strconv.Itoa(settings.MinTorrentMaxPeers)+" to "+strconv.Itoa(settings.MaxTorrentMaxPeers)+" peers per torrent", "max_peers_per_torrent")
			return
		}
		peering.MaxPeers = *p
	}
	if e := body.Encryption; e != nil {
		if !settings.ValidTorrentEncryption(*e) {
			writeFieldErr(w, "invalid encryption", `use "prefer", "require" or "disable"`, "encryption")
			return
		}
		peering.Encryption = *e
	}
	if body.DHT != nil {
		peering.DHT = *body.DHT
	}
	if body.PEX != nil {
		peering.PEX = *body.PEX
	}
	if refuseFixedTorrentPort(w, a.settings, body.Port, "port") {
		return
	}
	if err := a.settings.SetTorrentNet(ctx, next); err != nil {
		a.fail(w, err)
		return
	}
	detail := "Torrent traffic: " + next.Mode
	switch next.Mode {
	case "interface":
		detail += " " + next.Interface
	case "socks5":
		detail += " " + outbound.Masked(next.Proxy)
	}
	if p := body.Port; p != nil {
		if err := a.settings.SetTorrentListenPort(ctx, *p); err != nil {
			a.fail(w, err)
			return
		}
		detail += "; port " + strconv.Itoa(*p)
	}
	if body.MaxPeersPerTorrent != nil || body.Encryption != nil || body.DHT != nil || body.PEX != nil {
		if err := a.settings.SetTorrentPeering(ctx, peering); err != nil {
			a.fail(w, err)
			return
		}
		detail += "; peers " + strconv.Itoa(peering.MaxPeers) + ", encryption " + peering.Encryption +
			", DHT " + onOff(peering.DHT) + ", PEX " + onOff(peering.PEX)
	}
	if tn := a.torrentNet(); tn != nil {
		tn.Refresh(context.WithoutCancel(ctx)) // a running client is restarted on the new route at once
	}
	if u := body.PortCheckURL; u != nil {
		if err := a.settings.SetTorrentPortCheckURL(ctx, *u); err != nil {
			a.fail(w, err)
			return
		}
		detail += "; port test service changed"
	}
	a.note(r, "settings.torrent_network", "settings", "info", "Torrent network changed", detail)
	a.getTorrentNetwork(w, r)
}

type torrentPortCheckDTO struct {
	Port int `json:"port"`
	// Result is "listening", "free", "in_use", "no_listener" (SOCKS5 has no listener), "path_down" or
	// "cannot_bind".
	Result    string `json:"result"`
	Listening bool   `json:"listening"`
	// InboundSeen is how many peers connected to this client since Gonzo started.
	InboundSeen int64 `json:"inbound_seen"`
	// External is always "not_checked": Gonzo calls no outside service, so whether the port is open from
	// the internet is not known.
	External string `json:"external"`
}

func (a *API) checkTorrentPort(w http.ResponseWriter, r *http.Request) {
	tn := a.torrentNet()
	if tn == nil {
		writeErr(w, http.StatusNotImplemented, "torrent downloads are not available", "")
		return
	}
	c := tn.CheckPort(r.Context())
	writeJSON(w, http.StatusOK, torrentPortCheckDTO{Port: c.Port, Result: c.Result, Listening: c.Listening, InboundSeen: c.InboundSeen, External: c.External})
}

type torrentPortExternalDTO struct {
	Port int `json:"port"`
	// Result is "open", "closed" or "not_tested".
	Result string `json:"result"`
	// Reason says why it was not tested: "socks5", "path_down", "not_running", "bad_url", "unreached" or
	// "bad_answer"; Detail is a short text for it.
	Reason string `json:"reason,omitempty"`
	Detail string `json:"detail,omitempty"`
	// Address is the public address the service tested.
	Address string `json:"address,omitempty"`
	// Host is the service that was asked.
	Host string `json:"host"`
}

// checkTorrentPortExternal asks an outside service whether the listening port can be reached from the
// internet (GONZBD-287). Nothing leaves before the user confirmed the service's host: the first press
// answers 409 with the host, and a body {"confirm": true} confirms it and runs the test.
func (a *API) checkTorrentPortExternal(w http.ResponseWriter, r *http.Request) {
	tn := a.torrentNet()
	if tn == nil || a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "torrent downloads are not available", "")
		return
	}
	var body struct {
		Confirm bool `json:"confirm"`
	}
	if r.ContentLength != 0 && !decodeBody(w, r, &body) {
		return
	}
	ctx := r.Context()
	tmpl, err := a.settings.TorrentPortCheckURL(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	host := torrentdl.PortCheckHost(tmpl)
	if host != "" {
		confirmed, err := a.settings.TorrentPortCheckConfirmed(ctx)
		if err != nil {
			a.fail(w, err)
			return
		}
		if confirmed != host {
			if !body.Confirm {
				writeErr(w, http.StatusConflict, "confirmation needed", host)
				return
			}
			if err := a.settings.SetTorrentPortCheckConfirmed(ctx, host); err != nil {
				a.fail(w, err)
				return
			}
		}
	}
	c := tn.ExternalCheck(ctx, tmpl)
	a.note(r, "settings.torrent_port_test", "settings", "info", "Torrent port tested from the internet", c.Result)
	writeJSON(w, http.StatusOK, torrentPortExternalDTO{Port: c.Port, Result: c.Result, Reason: c.Reason, Detail: c.Detail, Address: c.Address, Host: c.Host})
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}
