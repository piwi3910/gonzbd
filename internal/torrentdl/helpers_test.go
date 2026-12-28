package torrentdl

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"sync"
	"testing"
	"time"

	g "github.com/anacrolix/generics"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
	pp "github.com/anacrolix/torrent/peer_protocol"
	"github.com/anacrolix/torrent/storage"
	"golang.org/x/time/rate"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/store"
)

// content is a torrent's files: name -> data.
type content map[string][]byte

func payload(n int, seed int64) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(b) //nolint:gosec // test data
	return b
}

// writeTree writes a folder torrent's files below parent/name and returns the metainfo (announce is
// the tracker, "" for none).
func writeTree(t *testing.T, parent, name string, files content, pieceLen int64, announce string) (raw []byte, ih metainfo.Hash) {
	t.Helper()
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
	return buildMeta(t, root, pieceLen, announce)
}

func buildMeta(t *testing.T, root string, pieceLen int64, announce string) ([]byte, metainfo.Hash) {
	t.Helper()
	info := metainfo.Info{PieceLength: pieceLen}
	if err := info.BuildFromFilePath(root); err != nil {
		t.Fatal(err)
	}
	ib, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	mi := metainfo.MetaInfo{InfoBytes: ib, Announce: announce}
	raw, err := bencode.Marshal(mi)
	if err != nil {
		t.Fatal(err)
	}
	return raw, mi.HashInfoBytes()
}

// tracker is an in-process HTTP tracker that answers every announce with the peers it was given.
type tracker struct {
	*httptest.Server
	mu      sync.Mutex
	peers   []string
	remotes []string // the addresses the announces came from
}

func newTracker(t *testing.T) *tracker {
	t.Helper()
	tr := &tracker{}
	tr.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tr.mu.Lock()
		defer tr.mu.Unlock()
		tr.remotes = append(tr.remotes, r.RemoteAddr)
		var compact []byte
		for _, p := range tr.peers {
			host, port, _ := net.SplitHostPort(p)
			n, _ := strconv.Atoi(port)
			ip := net.ParseIP(host).To4()
			compact = append(compact, ip...)
			compact = binary.BigEndian.AppendUint16(compact, uint16(n&0xffff))
		}
		b, _ := bencode.Marshal(map[string]any{"interval": 60, "min interval": 1, "complete": 1, "incomplete": 0, "peers": compact})
		_, _ = w.Write(b)
	}))
	t.Cleanup(tr.Close)
	return tr
}

func (tr *tracker) announceURL() string { return tr.URL + "/announce" }

// announces is how many announces the tracker has answered.
func (tr *tracker) announces() int {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return len(tr.remotes)
}

// waitUntil polls cond every 10 ms until it holds or ctx ends, which fails the test with what it waited for.
func waitUntil(t *testing.T, ctx context.Context, what string, cond func() bool) {
	t.Helper()
	for !cond() {
		select {
		case <-ctx.Done():
			t.Fatalf("gave up waiting for %s", what)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func (tr *tracker) setPeers(p ...string) {
	tr.mu.Lock()
	tr.peers = p
	tr.mu.Unlock()
}

// seeder is a second client that seeds content from a folder on localhost.
type seeder struct {
	cl *torrent.Client
	t  *torrent.Torrent
}

type seedOpts struct {
	upLimit    int64 // bytes per second, 0 = none
	completion storage.PieceCompletion
	// requests, when set, receives the piece of every request a peer sends the seeder.
	requests *requestLog
	// onPeer, when set, receives the remote address of every peer connection the seeder takes.
	onPeer func(addr string)
	// readDelay holds back the seeder's handling of every message a peer sends it, so that
	// requests sent before a peer went away are still being served after it has.
	readDelay time.Duration
	// transport limits the seeder to one transport: "tcp" or "utp"; empty takes both.
	transport string
	// quiet keeps the seeder from announcing itself to the torrent's trackers.
	quiet bool
}

// requestLog records the pieces a peer asked a seeder for, in the order the requests arrived.
type requestLog struct {
	mu     sync.Mutex
	pieces []int
}

func (l *requestLog) add(p int) {
	l.mu.Lock()
	l.pieces = append(l.pieces, p)
	l.mu.Unlock()
}

// snapshot returns a copy of the pieces requested so far.
func (l *requestLog) snapshot() []int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]int(nil), l.pieces...)
}

func startSeeder(t *testing.T, parent string, raw []byte, o seedOpts) *seeder {
	t.Helper()
	cfg := torrent.NewDefaultClientConfig()
	cfg.NoDHT = true
	cfg.NoDefaultPortForwarding = true
	cfg.ListenPort = 0
	cfg.ListenHost = func(string) string { return "127.0.0.1" }
	cfg.DisableIPv6 = true
	cfg.Seed = true
	cfg.DisableUTP = o.transport == "tcp"
	cfg.DisableTCP = o.transport == "utp"
	cfg.DisableWebseeds = true
	cfg.DataDir = filepath.Join(t.TempDir(), "unused")
	pc := o.completion
	if pc == nil {
		pc = storage.NewMapPieceCompletion()
	}
	cfg.DefaultStorage = storage.NewFileOpts(storage.NewFileClientOpts{ClientBaseDir: parent, PieceCompletion: pc, UsePartFiles: g.Some(false), DisableMmap: true})
	if o.upLimit > 0 {
		cfg.UploadRateLimiter = rate.NewLimiter(rate.Limit(o.upLimit), int(max(o.upLimit, 64<<10)))
	}
	if o.requests != nil || o.readDelay > 0 {
		cfg.Callbacks.ReadMessage = func(_ *torrent.PeerConn, m *pp.Message) {
			time.Sleep(o.readDelay)
			if m.Type == pp.Request && o.requests != nil {
				o.requests.add(int(m.Index))
			}
		}
	}
	if o.onPeer != nil {
		cfg.Callbacks.PeerConnAdded = append(cfg.Callbacks.PeerConnAdded, func(pc *torrent.PeerConn) { o.onPeer(pc.RemoteAddr.String()) })
	}
	cl, err := torrent.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cl.Close() })
	mi, err := metainfo.Load(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if o.quiet {
		mi.Announce, mi.AnnounceList = "", nil
	}
	tt, err := cl.AddTorrent(mi)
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
	return &seeder{cl: cl, t: tt}
}

func (s *seeder) addr() string { return "127.0.0.1:" + strconv.Itoa(s.cl.LocalPort()) }

// uploaded is the payload bytes the seeder sent.
func (s *seeder) uploaded() int64 {
	st := s.t.Stats()
	return st.BytesWrittenData.Int64()
}

// env is a downloader over a real job repository.
type env struct {
	t     *testing.T
	jobs  *job.Repo
	dir   string // the jobs' folders
	state string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	tmp := t.TempDir()
	st, err := store.Open(context.Background(), filepath.Join(tmp, "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return &env{t: t, jobs: job.NewRepo(st), dir: filepath.Join(tmp, "incomplete"), state: filepath.Join(tmp, "state", "torrent")}
}

// downloader returns a downloader without DHT that listens on localhost.
func (e *env) downloader(tweak func(*Options)) *Downloader {
	o := Options{
		Jobs: e.jobs, StateDir: e.state, NoDHT: true, MetadataTimeout: 20 * time.Second,
		Network: Network{ListenHost: func(string) string { return "127.0.0.1" }},
		Client:  func(c *torrent.ClientConfig) { c.DisableIPv6 = true },
	}
	if tweak != nil {
		tweak(&o)
	}
	d := New(o)
	e.t.Cleanup(d.Close)
	return d
}

// newJob records a torrent job.
func (e *env) newJob(src job.TorrentSource) job.Job {
	e.t.Helper()
	js, err := e.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: "tor", Kind: job.KindTorrent, Torrent: &src}})
	if err != nil {
		e.t.Fatal(err)
	}
	return js[0]
}

func (e *env) request(j job.Job) Request {
	return Request{JobID: j.ID, Name: j.Name, Dir: filepath.Join(e.dir, j.ID), ProgressInterval: 20 * time.Millisecond, CheckpointInterval: 50 * time.Millisecond}
}

func readTree(t *testing.T, dir string, want content) {
	t.Helper()
	for rel, data := range want {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel))) //nolint:gosec // test path
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if !bytes.Equal(got, data) {
			t.Fatalf("%s: content differs (%d bytes, want %d)", rel, len(got), len(data))
		}
	}
}

// bounded returns a context that ends after d, and dumps every goroutine to stderr if the test is still
// running after twice that, so a wait that nothing ends fails the test (and says where it waits) instead of
// holding the package until the test binary's own timeout.
func bounded(t *testing.T, d time.Duration) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), d)
	dump := time.AfterFunc(2*d, func() { _ = pprof.Lookup("goroutine").WriteTo(os.Stderr, 2) })
	t.Cleanup(func() { dump.Stop(); cancel() })
	return ctx
}

func base64Decode(s string) ([]byte, error) { return base64.StdEncoding.DecodeString(s) }
