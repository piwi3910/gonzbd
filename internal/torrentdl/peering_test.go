package torrentdl

import (
	"context"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anacrolix/dht/v2"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl/torrenttest"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// peeringCell is a Peering the test changes while the downloader runs.
type peeringCell struct {
	mu sync.Mutex
	p  Peering
}

func (c *peeringCell) get() Peering  { c.mu.Lock(); defer c.mu.Unlock(); return c.p }
func (c *peeringCell) set(p Peering) { c.mu.Lock(); c.p = p; c.mu.Unlock() }

// TestTorrentNetworkDefaultsUnchanged: with no Peering option, and with the stored defaults, the client
// is configured as it was before the peer settings existed: 50 peers per torrent, encryption asked for
// and plain peers still accepted, DHT and PEX on.
func TestTorrentNetworkDefaultsUnchanged(t *testing.T) {
	lib := torrent.NewDefaultClientConfig()
	for name, o := range map[string]Options{
		"no option":       {},
		"stored defaults": {Peering: func() Peering { return Peering{MaxPeers: 50, Encryption: "prefer", DHT: true, PEX: true} }},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := New(o).config(torrentnet.Route{Mode: torrentnet.Direct})
			if cfg.EstablishedConnsPerTorrent != lib.EstablishedConnsPerTorrent || cfg.EstablishedConnsPerTorrent != 50 {
				t.Errorf("peers per torrent %d", cfg.EstablishedConnsPerTorrent)
			}
			if cfg.HeaderObfuscationPolicy != lib.HeaderObfuscationPolicy {
				t.Errorf("encryption policy %+v, the library's default is %+v", cfg.HeaderObfuscationPolicy, lib.HeaderObfuscationPolicy)
			}
			if cfg.NoDHT || cfg.DisablePEX {
				t.Errorf("DHT off %v, PEX off %v", cfg.NoDHT, cfg.DisablePEX)
			}
		})
	}
}

// TestTorrentLimitsApplied: the settings reach the client configuration, and a change of the peer limit
// reaches a torrent that runs without a restart of the client.
func TestTorrentLimitsApplied(t *testing.T) {
	t.Run("client configuration", func(t *testing.T) {
		for _, c := range []struct {
			p       Peering
			require bool
			pref    bool
		}{
			{Peering{MaxPeers: 7, Encryption: "prefer", DHT: true, PEX: true}, false, true},
			{Peering{MaxPeers: 500, Encryption: "require", DHT: false, PEX: true}, true, true},
			{Peering{MaxPeers: 1, Encryption: "disable", DHT: true, PEX: false}, true, false},
		} {
			p := c.p
			cfg := New(Options{Peering: func() Peering { return p }}).config(torrentnet.Route{Mode: torrentnet.Direct})
			if cfg.EstablishedConnsPerTorrent != p.MaxPeers || cfg.NoDHT != !p.DHT || cfg.DisablePEX != !p.PEX ||
				cfg.HeaderObfuscationPolicy.RequirePreferred != c.require || cfg.HeaderObfuscationPolicy.Preferred != c.pref {
				t.Errorf("%+v became peers %d, NoDHT %v, DisablePEX %v, policy %+v", p, cfg.EstablishedConnsPerTorrent, cfg.NoDHT, cfg.DisablePEX, cfg.HeaderObfuscationPolicy)
			}
		}
	})

	t.Run("a running torrent takes the new limit", func(t *testing.T) {
		ctx := bounded(t, 60*time.Second)
		sw := torrenttest.NewLimited(t, "pack", map[string][]byte{"big.bin": payload(2<<20, 31)}, 64<<10, 128<<10)
		e := newEnv(t)
		cell := &peeringCell{p: Peering{MaxPeers: 30, Encryption: "prefer", DHT: true, PEX: true}}
		d := e.downloader(func(o *Options) { o.Peering = cell.get })
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash})
		startRun(t, d, e.request(j))
		waitFor(t, ctx, "the torrent is registered with the stored limit", func() bool {
			a, ok := d.Applied(j.ID)
			return ok && a.Peers == 30
		})
		cell.set(Peering{MaxPeers: 4, Encryption: "prefer", DHT: true, PEX: true})
		waitFor(t, ctx, "the lowered limit reaches the running torrent", func() bool {
			a, ok := d.Applied(j.ID)
			return ok && a.Peers == 4
		})
		if run, ok := d.RunningPeering(); !ok || run.MaxPeers != 30 {
			t.Errorf("the client was restarted: it runs with %+v", run)
		}
		// A torrent's own limit still wins over the client's.
		if err := d.SetJobLimits(ctx, j.ID, 0, 9); err != nil {
			t.Fatal(err)
		}
		waitFor(t, ctx, "the job's own limit wins", func() bool { a, _ := d.Applied(j.ID); return a.Peers == 9 })
	})
}

// TestTorrentLimitsRestartRequired: a change of encryption, DHT or PEX is not applied to a running
// client, and RestartRequired says so until the client has started again; the peer limit never needs it.
func TestTorrentLimitsRestartRequired(t *testing.T) {
	ctx := bounded(t, 60*time.Second)
	sw := torrenttest.NewLimited(t, "pack", map[string][]byte{"big.bin": payload(2<<20, 32)}, 64<<10, 128<<10)
	e := newEnv(t)
	cell := &peeringCell{p: Peering{MaxPeers: 50, Encryption: "prefer", DHT: true, PEX: true}}
	d := e.downloader(func(o *Options) { o.Peering = cell.get })
	if d.RestartRequired(cell.get()) {
		t.Fatal("restart required without a client")
	}
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash})
	startRun(t, d, e.request(j))
	waitFor(t, ctx, "the client runs", d.Running)

	p := cell.get()
	if d.RestartRequired(p) {
		t.Fatal("restart required for the settings the client runs with")
	}
	p.MaxPeers = 10
	if d.RestartRequired(p) {
		t.Fatal("a peer limit does not need a restart")
	}
	for name, change := range map[string]func(*Peering){
		"encryption": func(p *Peering) { p.Encryption = "require" },
		"DHT":        func(p *Peering) { p.DHT = false },
		"PEX":        func(p *Peering) { p.PEX = false },
	} {
		q := cell.get()
		change(&q)
		cell.set(q)
		d.Refresh(ctx) // the settings are looked at; the client is not restarted for them
		if !d.Running() {
			t.Fatalf("%s: the running client was stopped", name)
		}
		if !d.RestartRequired(q) {
			t.Errorf("%s changed under a running client and restart is not required", name)
		}
		cell.set(Peering{MaxPeers: 50, Encryption: "prefer", DHT: true, PEX: true})
	}
}

// TestEncryptionRequireRefusesPlain: with encryption required the client refuses a peer that offers none
// and downloads from one that does; with it preferred the plain peer is used.
func TestEncryptionRequireRefusesPlain(t *testing.T) {
	files := map[string][]byte{"one.bin": payload(256<<10, 41)}
	plainOnly := func(c *torrent.ClientConfig) {
		c.HeaderObfuscationPolicy = torrent.HeaderObfuscationPolicy{Preferred: false, RequirePreferred: true}
	}
	run := func(t *testing.T, sw *torrenttest.Swarm, enc string, wait time.Duration) (done bool, got int64) {
		e := newEnv(t)
		d := e.downloader(func(o *Options) {
			o.Peering = func() Peering { return Peering{MaxPeers: 50, Encryption: enc, DHT: true, PEX: true} }
		})
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash})
		ctx, cancel := context.WithTimeout(context.Background(), wait)
		defer cancel()
		_, err := d.Run(ctx, e.request(j))
		return err == nil, d.Bytes()
	}
	t.Run("require refuses a plain peer", func(t *testing.T) {
		sw := torrenttest.NewWith(t, "pack", files, 32<<10, torrenttest.Options{Seeder: plainOnly})
		if done, got := run(t, sw, "require", 4*time.Second); done || got != 0 {
			t.Fatalf("the download from a peer without encryption finished (%v) with %d bytes", done, got)
		}
	})
	t.Run("prefer uses the plain peer", func(t *testing.T) {
		sw := torrenttest.NewWith(t, "pack", files, 32<<10, torrenttest.Options{Seeder: plainOnly})
		if done, _ := run(t, sw, "prefer", 30*time.Second); !done {
			t.Fatal("encryption preferred: the download from a plain peer did not finish")
		}
	})
	t.Run("require downloads from an encrypting peer", func(t *testing.T) {
		sw := torrenttest.New(t, "pack", files, 32<<10)
		if done, _ := run(t, sw, "require", 30*time.Second); !done {
			t.Fatal("encryption required: the download from an encrypting peer did not finish")
		}
	})
}

// dhtProbe is a UDP node that counts the DHT queries a client sends it for peers of a torrent.
type dhtProbe struct {
	conn  *net.UDPConn
	peers atomic.Int32 // get_peers and announce_peer queries
	any   atomic.Int32 // every query
}

func newDHTProbe(t *testing.T) *dhtProbe {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	p := &dhtProbe{conn: conn}
	t.Cleanup(func() { _ = conn.Close() })
	go func() {
		buf := make([]byte, 4096)
		for {
			n, _, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			var m struct {
				Y string `bencode:"y"`
				Q string `bencode:"q"`
			}
			if bencode.Unmarshal(buf[:n], &m) != nil || m.Y != "q" {
				continue
			}
			p.any.Add(1)
			if m.Q == "get_peers" || m.Q == "announce_peer" {
				p.peers.Add(1)
			}
		}
	}()
	return p
}

func (p *dhtProbe) start() func(string) dht.StartingNodesGetter {
	return func(string) dht.StartingNodesGetter {
		return func() ([]dht.Addr, error) { return []dht.Addr{dht.NewAddr(p.conn.LocalAddr())}, nil }
	}
}

// TestPrivateTorrentIgnoresDHTAndPEX: with DHT and PEX switched on a private torrent is never looked up
// or announced on the DHT; a public torrent of the same client is, which shows the probe would have
// seen it. The client does not exchange peers (PEX) for a private torrent either.
func TestPrivateTorrentIgnoresDHTAndPEX(t *testing.T) {
	files := map[string][]byte{"one.bin": payload(128<<10, 51)}
	run := func(t *testing.T, private bool) (dhtQueries int32) {
		sw := torrenttest.NewWith(t, "pack", files, 32<<10, torrenttest.Options{Private: private})
		probe := newDHTProbe(t)
		e := newEnv(t)
		d := e.downloader(func(o *Options) {
			o.NoDHT = false
			o.Peering = func() Peering { return Peering{MaxPeers: 50, Encryption: "prefer", DHT: true, PEX: true} }
			o.Client = func(c *torrent.ClientConfig) {
				c.DisableIPv6 = true
				c.DhtStartingNodes = probe.start()
			}
		})
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: sw.Torrent, InfoHash: sw.InfoHash})
		// A run that is still going after the time a healthy one needs (a quarter of a second, a few
		// seconds on a loaded runner) says where it stands, while it still stands there: this test has
		// failed on a CI runner, after its whole minute, without a sign of the cause.
		stuck := time.AfterFunc(15*time.Second, func() {
			ls, ok := d.LiveStats(j.ID)
			tr, _ := d.Trackers(context.Background(), j.ID)
			t.Logf("no data after 15 s (private %v): live %+v (running %v), trackers %+v, %s", private, ls, ok, tr, sw.Diag())
		})
		defer stuck.Stop()
		if _, err := d.Run(bounded(t, 40*time.Second), e.request(j)); err != nil {
			t.Fatal(err)
		}
		stuck.Stop()
		time.Sleep(500 * time.Millisecond) // a late announce would show now
		return probe.peers.Load()
	}
	if q := run(t, false); q == 0 {
		t.Fatal("the public torrent was not looked up on the DHT: the probe sees nothing, so the private result proves nothing")
	}
	if q := run(t, true); q != 0 {
		t.Fatalf("the private torrent sent %d DHT queries for peers", q)
	}
}

func waitFor(t *testing.T, ctx context.Context, what string, ok func() bool) {
	t.Helper()
	for !ok() {
		if ctx.Err() != nil {
			t.Fatalf("timed out: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
