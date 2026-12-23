package settings

import (
	"context"
	"path/filepath"
	"testing"
)

// TestTorrentNetSettings: the torrent network is direct with no port mapping until set, a stored
// configuration reads back whole, and a damaged mode falls back to direct (never to a path that is not
// there).
func TestTorrentNetSettings(t *testing.T) {
	st := open(t, filepath.Join(t.TempDir(), "s.db"))
	ctx := context.Background()
	n, err := st.TorrentNet(ctx)
	if err != nil || n.Mode != "direct" || n.PortMapping || n.Interface != "" || n.Proxy != "" {
		t.Fatalf("defaults %+v %v", n, err)
	}
	want := TorrentNet{Mode: "socks5", Interface: "wg0", Proxy: "socks5://u:p@h:1080", PortMapping: true}
	if err := st.SetTorrentNet(ctx, want); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.TorrentNet(ctx); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if err := st.Set(ctx, KeyTorrentNetMode, "wormhole"); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.TorrentNet(ctx); got.Mode != "direct" {
		t.Errorf("a damaged mode reads %q", got.Mode)
	}
}
