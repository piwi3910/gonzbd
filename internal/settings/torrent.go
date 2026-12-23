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
