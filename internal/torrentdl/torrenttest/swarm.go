// Package torrenttest is an in-process swarm for tests of the torrent downloader and the engine: a
// tracker, a seeder on localhost and the torrent that names them. Nothing leaves the machine and no
// DHT runs.
package torrenttest

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
	tt     *torrent.Torrent
	ann    *announces
}

// announces records when the tracker was asked for peers and what it answered.
type announces struct {
	mu    sync.Mutex
	start time.Time
	log   []string
}

func (a *announces) add(from string, peers int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.log = append(a.log, "+"+time.Since(a.start).Round(time.Millisecond).String()+" "+from+" peers="+strconv.Itoa(peers))
}

// Diag says what the swarm saw of its leechers: every announce to its tracker, with the time since the
// swarm was ready and how many peers it answered, and what its seeder holds. A test that waits for a
// download prints it when the wait gives up, to tell a client that never found the seeder from one that
// found it and could not move data.
func (s *Swarm) Diag() string {
	s.ann.mu.Lock()
	log := append([]string(nil), s.ann.log...)
	s.ann.mu.Unlock()
	st := s.tt.Stats()
	return "tracker announces " + strconv.Itoa(len(log)) + " " + strings.Join(log, "; ") +
		"; seeder: active peers " + strconv.Itoa(st.ActivePeers) + ", total " + strconv.Itoa(st.TotalPeers) +
		", half-open " + strconv.Itoa(st.HalfOpenPeers) + ", uploaded " + strconv.FormatInt(st.BytesWrittenData.Int64(), 10) +
		", listening on port " + strconv.Itoa(s.seeder.LocalPort())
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
	return NewWith(t, name, files, pieceLen, Options{UpBytes: upBytes})
}

// Options shape a swarm.
type Options struct {
	// UpBytes limits the seeder's upload in bytes per second; 0 is no limit.
	UpBytes int64
	// Private marks the torrent private (BEP 27).
	Private bool
	// Seeder adjusts the seeder's client configuration before it starts (its encryption policy, say).
	Seeder func(*torrent.ClientConfig)
}

// NewWith is NewLimited with the options.
func NewWith(t *testing.T, name string, files map[string][]byte, pieceLen int64, o Options) *Swarm {
	t.Helper()
	upBytes := o.UpBytes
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
	ann := &announces{start: time.Now()}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		ann.add(r.URL.Query().Get("event")+" from "+r.RemoteAddr, len(peers))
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
	if o.Private {
		info.Private = g.PtrTo(true)
	}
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
	if o.Seeder != nil {
		o.Seeder(cfg)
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
	ann.mu.Lock()
	ann.start = time.Now()
	ann.mu.Unlock()
	if _, err := metainfo.Load(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	return &Swarm{Torrent: raw, InfoHash: ih.HexString(), Magnet: "magnet:?xt=urn:btih:" + ih.HexString() + "&dn=" + name + "&tr=" + srv.URL + "/announce", seeder: cl, tt: tt, ann: ann}
}

// Stop shuts the seeder down: the swarm has no peer any more.
func (s *Swarm) Stop() { s.seeder.Close() }

// Leecher is a client that downloads a torrent from the peers it is given, to test what a peer sees of
// the client under test (what it uploads, how fast).
type Leecher struct {
	cl *torrent.Client
	t  *torrent.Torrent
}

// NewLeecher starts a client that downloads the torrent in raw from the peer at addr ("host:port"). It
// stops with the test.
func NewLeecher(t *testing.T, raw []byte, addr string) *Leecher {
	t.Helper()
	cfg := torrent.NewDefaultClientConfig()
	cfg.NoDHT, cfg.NoDefaultPortForwarding, cfg.DisableIPv6, cfg.DisableWebseeds = true, true, true, true
	cfg.NoUpload = true
	cfg.ListenPort = 0
	cfg.ListenHost = func(string) string { return "127.0.0.1" }
	cfg.DataDir = t.TempDir()
	cfg.DefaultStorage = storage.NewFileOpts(storage.NewFileClientOpts{ClientBaseDir: cfg.DataDir, PieceCompletion: storage.NewMapPieceCompletion(), UsePartFiles: g.Some(false), DisableMmap: true})
	cl, err := torrent.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cl.Close() })
	mi, err := metainfo.Load(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	mi.Announce, mi.AnnounceList = "", nil // the only peer is the one it is given, not the swarm's seeder
	tt, err := cl.AddTorrent(mi)
	if err != nil {
		t.Fatal(err)
	}
	tt.AddPeers([]torrent.PeerInfo{{Addr: peerAddr(addr), Trusted: true}})
	tt.DownloadAll()
	return &Leecher{cl: cl, t: tt}
}

// Have is the bytes of the torrent the leecher has verified.
func (l *Leecher) Have() int64 { return l.t.BytesCompleted() }

// Wait blocks until the leecher has every byte, or the timeout passes; it reports which.
func (l *Leecher) Wait(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for l.t.BytesMissing() > 0 {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

// Read returns the content of the file at rel (slash-separated, below the torrent's name) once the
// leecher has it.
func (l *Leecher) Read(t *testing.T, rel string) []byte {
	t.Helper()
	for _, f := range l.t.Files() {
		if filepath.ToSlash(f.DisplayPath()) == rel || filepath.ToSlash(f.Path()) == rel {
			r := f.NewReader()
			defer func() { _ = r.Close() }()
			b := make([]byte, f.Length())
			if _, err := io.ReadFull(r, b); err != nil {
				t.Fatal(err)
			}
			return b
		}
	}
	t.Fatalf("the torrent has no file %q", rel)
	return nil
}

func peerAddr(addr string) netip.AddrPort {
	ap, err := netip.ParseAddrPort(addr)
	if err != nil {
		panic(err)
	}
	return ap
}
