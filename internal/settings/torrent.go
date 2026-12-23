package settings

import (
	"context"
	"fmt"
	"strconv"
)

// KeyTorrentListenPort is the setting for the TCP and UDP port the torrent client listens on while a
// torrent job runs (GONZBD-228).
const KeyTorrentListenPort = "torrent_listen_port"

// Listening port of the torrent client.
const (
	MinTorrentListenPort     = 1024
	MaxTorrentListenPort     = 65535
	DefaultTorrentListenPort = 51413
)

// TorrentListenPort returns the port the torrent client listens on.
func (st *Store) TorrentListenPort(ctx context.Context) (int, error) {
	n, err := st.getInt(ctx, KeyTorrentListenPort, DefaultTorrentListenPort)
	if n < MinTorrentListenPort || n > MaxTorrentListenPort {
		n = DefaultTorrentListenPort // a damaged value keeps the default
	}
	return n, err
}

// SetTorrentListenPort stores the listening port.
func (st *Store) SetTorrentListenPort(ctx context.Context, n int) error {
	if n < MinTorrentListenPort || n > MaxTorrentListenPort {
		return fmt.Errorf("settings: listening port %d is outside %d to %d", n, MinTorrentListenPort, MaxTorrentListenPort)
	}
	return st.Set(ctx, KeyTorrentListenPort, strconv.Itoa(n))
}

// The network the torrent client uses (GONZBD-230, GONZBD-ADR-19). The default is no path at all
// (direct): torrent traffic then leaves from the default route and shows this machine's address.
const (
	// KeyTorrentNetMode is "direct", "interface" or "socks5".
	KeyTorrentNetMode = "torrent_net_mode"
	// KeyTorrentNetInterface is the interface of mode interface.
	KeyTorrentNetInterface = "torrent_net_interface"
	// KeyTorrentNetProxy is the SOCKS5 address of mode socks5, socks5://[user:password@]host:port. The
	// credentials make it a secret: the API shows it masked and a backup carries it sealed.
	KeyTorrentNetProxy = "torrent_net_proxy"
	// KeyTorrentPortMapping is "true" when UPnP and NAT-PMP may map the listening port (direct only).
	KeyTorrentPortMapping = "torrent_port_mapping"
)

// TorrentNet is the stored network configuration of the torrent client.
type TorrentNet struct {
	Mode        string
	Interface   string
	Proxy       string
	PortMapping bool
}

// TorrentNet returns the network configuration; a damaged mode reads as direct.
func (st *Store) TorrentNet(ctx context.Context) (TorrentNet, error) {
	var n TorrentNet
	var err error
	if n.Mode, err = st.String(ctx, KeyTorrentNetMode, "direct"); err != nil {
		return n, err
	}
	if n.Mode != "direct" && n.Mode != "interface" && n.Mode != "socks5" {
		n.Mode = "direct"
	}
	if n.Interface, err = st.String(ctx, KeyTorrentNetInterface, ""); err != nil {
		return n, err
	}
	if n.Proxy, err = st.String(ctx, KeyTorrentNetProxy, ""); err != nil {
		return n, err
	}
	n.PortMapping, err = st.getBool(ctx, KeyTorrentPortMapping)
	return n, err
}

// SetTorrentNet stores the network configuration.
func (st *Store) SetTorrentNet(ctx context.Context, n TorrentNet) error {
	for k, v := range map[string]string{
		KeyTorrentNetMode: n.Mode, KeyTorrentNetInterface: n.Interface, KeyTorrentNetProxy: n.Proxy,
		KeyTorrentPortMapping: strconv.FormatBool(n.PortMapping),
	} {
		if err := st.Set(ctx, k, v); err != nil {
			return err
		}
	}
	return nil
}
