// Package torrenttest is an in-process swarm for tests of the torrent downloader and the engine: a
// tracker, a seeder on localhost and the torrent that names them. Nothing leaves the machine and no
// DHT runs.
package torrenttest

import (
	"bytes"
	"encoding/binary"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	g "github.com/anacrolix/generics"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"golang.org/x/time/rate"
)

// Swarm is a seeder and its tracker for one torrent.
type Swarm struct {
	// Torrent is the .torrent file; its announce address is the swarm's tracker.
	Torrent []byte
	// InfoHash is the lower-case hex info hash.
	InfoHash string
	// Magnet is a magnet link with the tracker, for the same torrent.
	Magnet string
	seeder *torrent.Client
}

// New writes files below a temporary folder named name, builds the torrent, starts the tracker and a
// seeder that holds the data. Everything stops with the test.
func New(t *testing.T, name string, files map[string][]byte, pieceLen int64) *Swarm {
	t.Helper()
	return NewLimited(t, name, files, pieceLen, 0)
}

// NewLimited is New with a seeder that uploads at most upBytes bytes per second (0 is no limit), so a
// download lasts long enough to be stopped half way.
func NewLimited(t *testing.T, name string, files map[string][]byte, pieceLen, upBytes int64) *Swarm {
	t.Helper()
	parent := t.TempDir()
	root := filepath.Join(parent, name)
	for rel, data := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	var peers []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		var compact []byte
		for _, p := range peers {
			host, port, _ := net.SplitHostPort(p)
			n, _ := strconv.Atoi(port)
			compact = append(compact, net.ParseIP(host).To4()...)
			compact = binary.BigEndian.AppendUint16(compact, uint16(n&0xffff))
		}
		b, _ := bencode.Marshal(map[string]any{"interval": 60, "min interval": 1, "complete": 1, "incomplete": 0, "peers": compact})
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)

	info := metainfo.Info{PieceLength: pieceLen}
	if err := info.BuildFromFilePath(root); err != nil {
		t.Fatal(err)
	}
	ib, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	mi := metainfo.MetaInfo{InfoBytes: ib, Announce: srv.URL + "/announce"}
	raw, err := bencode.Marshal(mi)
	if err != nil {
		t.Fatal(err)
	}
	ih := mi.HashInfoBytes()

	cfg := torrent.NewDefaultClientConfig()
	cfg.NoDHT, cfg.NoDefaultPortForwarding, cfg.DisableIPv6, cfg.DisableWebseeds, cfg.Seed = true, true, true, true, true
	cfg.ListenPort = 0
	cfg.ListenHost = func(string) string { return "127.0.0.1" }
	cfg.DataDir = filepath.Join(t.TempDir(), "unused")
	cfg.DefaultStorage = storage.NewFileOpts(storage.NewFileClientOpts{ClientBaseDir: parent, PieceCompletion: storage.NewMapPieceCompletion(), UsePartFiles: g.Some(false), DisableMmap: true})
	if upBytes > 0 {
		cfg.UploadRateLimiter = rate.NewLimiter(rate.Limit(upBytes), int(max(upBytes, 64<<10)))
	}
	cl, err := torrent.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cl.Close() })
	tt, err := cl.AddTorrent(&mi)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for tt.BytesMissing() > 0 {
		if time.Now().After(deadline) {
			t.Fatalf("the seeder did not verify its data: %d bytes missing", tt.BytesMissing())
		}
		time.Sleep(20 * time.Millisecond)
	}
	mu.Lock()
	peers = []string{"127.0.0.1:" + strconv.Itoa(cl.LocalPort())}
	mu.Unlock()
	if _, err := metainfo.Load(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	return &Swarm{Torrent: raw, InfoHash: ih.HexString(), Magnet: "magnet:?xt=urn:btih:" + ih.HexString() + "&dn=" + name + "&tr=" + srv.URL + "/announce", seeder: cl}
}

// Stop shuts the seeder down: the swarm has no peer any more.
func (s *Swarm) Stop() { s.seeder.Close() }
