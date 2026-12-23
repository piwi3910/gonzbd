package api

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/nntp"
	"github.com/piwi3910/gonzbd/internal/outbound"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
	"github.com/piwi3910/gonzbd/internal/torrentnet"
)

// The network of the torrent client (GONZBD-230, GONZBD-ADR-19): where torrent traffic may go (the
// default route, one network interface such as a VPN, or a SOCKS5 proxy), the listening port, and the
// state of the kill switch. The SOCKS5 address carries credentials, so it is shown masked and a client
// that sends the mask back keeps the stored password; masking is not encryption.

func (a *API) torrentNetworkRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/torrent-network", a.getTorrentNetwork)
	h("PUT /api/v1/settings/torrent-network", a.putTorrentNetwork)
	h("POST /api/v1/settings/torrent-network/check", a.checkTorrentPort)
}

// TorrentNetwork is what the API needs of the torrent downloader to show and apply the network.
type TorrentNetwork interface {
	Status(ctx context.Context) torrentdl.Status
	Refresh(ctx context.Context)
	CheckPort(ctx context.Context) torrentdl.PortCheck
	PathDown() (reason string, down bool)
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
	Port       int                 `json:"port"`
	Interfaces []torrentIfaceDTO   `json:"interfaces"`
	Status     torrentNetStatusDTO `json:"status"`
}

var ifaceName = regexp.MustCompile(`^[A-Za-z0-9_.:@+-]{1,64}$`)

func (a *API) torrentNet() TorrentNetwork {
	n, _ := a.torrent.(TorrentNetwork)
	return n
}

func (a *API) torrentNetworkDTO(ctx context.Context) (torrentNetworkDTO, error) {
	d := torrentNetworkDTO{Mode: "direct", Port: settings.DefaultTorrentListenPort, Interfaces: []torrentIfaceDTO{}, Status: torrentNetStatusDTO{State: "direct"}}
	if a.settings != nil {
		n, err := a.settings.TorrentNet(ctx)
		if err != nil {
			return d, err
		}
		d.Mode, d.Interface, d.Proxy, d.PortMapping = n.Mode, n.Interface, outbound.Masked(n.Proxy), n.PortMapping
		if d.Port, err = a.settings.TorrentListenPort(ctx); err != nil {
			return d, err
		}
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
	if tn := a.torrentNet(); tn != nil {
		tn.Refresh(context.WithoutCancel(ctx)) // a running client is restarted on the new route at once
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
	// InboundSeen is how many peers connected to this client since gonzbd started.
	InboundSeen int64 `json:"inbound_seen"`
	// External is always "not_checked": gonzbd calls no outside service, so whether the port is open from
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
