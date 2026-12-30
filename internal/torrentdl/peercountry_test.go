package torrentdl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/netip"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/geo"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// fakeGeo places an address by its first octet: 1 is BE, 2 is DE, 3 is US, anything else is unknown.
func fakeGeo(a netip.Addr) string {
	if !a.Is4() {
		return geo.Unknown
	}
	switch a.As4()[0] {
	case 1:
		return "BE"
	case 2:
		return "de" // lower case on purpose: the result is always upper case
	case 3:
		return "US"
	}
	return geo.Unknown
}

// TestPeerCountryAggregation fails if the live peers are not folded into per-country counts with their
// summed rates, most peers first.
func TestPeerCountryAggregation(t *testing.T) {
	samples := []peerSample{
		{addr: "1.1.1.1:6881", up: 100, down: 1000},
		{addr: "1.2.3.4:51413", up: 50, down: 500},
		{addr: "2.2.2.2:6881", up: 10, down: 20},
		{addr: "3.3.3.3:1", up: 1, down: 2},
		{addr: "3.9.9.9:2", up: 1, down: 2},
		{addr: "3.8.8.8:3", up: 1, down: 2},
		{addr: "9.9.9.9:6881", up: 7, down: 9},
	}
	got := tallyPeers(samples, fakeGeo)
	want := []PeerCountry{
		{Country: "US", Peers: 3, UpBps: 3, DownBps: 6},
		{Country: "BE", Peers: 2, UpBps: 150, DownBps: 1500},
		{Country: "", Peers: 1, UpBps: 7, DownBps: 9},
		{Country: "DE", Peers: 1, UpBps: 10, DownBps: 20},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

// TestPeerAddressesNotStored fails if the result, a log line or the downloader keeps or reveals a peer's
// address: only the country and three numbers leave the pass.
func TestPeerAddressesNotStored(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)

	got := tallyPeers([]peerSample{{addr: "1.2.3.4:51413", up: 1, down: 2}, {addr: "[2001:db8::7]:6881", up: 1, down: 2}}, fakeGeo)
	raw, _ := json.Marshal(got)
	for _, s := range []string{"1.2.3.4", "51413", "2001:db8", "6881"} {
		if strings.Contains(string(raw), s) || strings.Contains(logs.String(), s) {
			t.Errorf("%q leaked into the result or a log: %s %s", s, raw, logs.String())
		}
	}
	// The type itself has no room for an address: a string (the country) and numbers only.
	typ := reflect.TypeOf(PeerCountry{})
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Name != "Country" && f.Type.Kind() != reflect.Int && f.Type.Kind() != reflect.Int64 {
			t.Errorf("PeerCountry.%s is a %s: it could hold a peer", f.Name, f.Type)
		}
	}
	// The downloader keeps nothing between passes: it has no field that mentions peers or countries.
	dt := reflect.TypeOf(Downloader{})
	for i := 0; i < dt.NumField(); i++ {
		if n := strings.ToLower(dt.Field(i).Name); strings.Contains(n, "country") || strings.Contains(n, "geo") {
			t.Errorf("Downloader.%s keeps peer data between passes", dt.Field(i).Name)
		}
	}
}

// TestPeerCountryBounded fails if the result can grow with the number of peers or addresses rather than
// with the number of countries: a lookup answer that is not a country code counts as unknown.
func TestPeerCountryBounded(t *testing.T) {
	var samples []peerSample
	for i := 0; i < 5000; i++ {
		samples = append(samples, peerSample{addr: fmt.Sprintf("10.%d.%d.%d:6881", i>>16&255, i>>8&255, i&255)})
	}
	junk := func(a netip.Addr) string { // a lookup that answers something different for every address
		b := a.As4()
		return fmt.Sprintf("zz-%d-%d-%d", b[1], b[2], b[3])
	}
	got := tallyPeers(samples, junk)
	if len(got) != 1 || got[0].Country != geo.Unknown || got[0].Peers != 5000 {
		t.Fatalf("junk answers made %d entries: %+v", len(got), got)
	}
	valid := func(a netip.Addr) string { // at most 26*26 distinct codes
		b := a.As4()
		return string([]byte{'A' + b[2]%26, 'A' + b[3]%26})
	}
	if n := len(tallyPeers(samples, valid)); n > 26*26 {
		t.Fatalf("%d entries for at most %d codes", n, 26*26)
	}
	if got := tallyPeers([]peerSample{{addr: "not an address"}, {addr: "10.0.0.1:1"}}, nil); len(got) != 1 || got[0].Peers != 2 || got[0].Country != geo.Unknown {
		t.Fatalf("bad address or no lookup: %+v", got)
	}
}

// TestPeerCountryEmptyWhenIdle fails if a client without torrents, or one whose network path is down,
// reports peers.
func TestPeerCountryEmptyWhenIdle(t *testing.T) {
	e := newEnv(t)
	d := e.downloader(nil)
	if got := d.PeerCountries(fakeGeo); got == nil || len(got) != 0 {
		t.Fatalf("no torrents: %#v", got)
	}
	// With the path down the downloader answers before it looks at a torrent (a leftover one has a nil
	// torrent here, which would panic if it were read).
	fp := newFakePath(torrentnet.Route{Mode: torrentnet.Direct})
	d2 := e.downloader(func(o *Options) { o.Path = fp })
	d2.tors = map[string]*liveTorrent{"x": {id: "x"}}
	fp.setDown("vpn0 is down")
	if _, err := d2.resolve(context.Background()); err == nil {
		t.Fatal("path should be down")
	}
	if got := d2.PeerCountries(fakeGeo); got == nil || len(got) != 0 {
		t.Fatalf("path down: %#v", got)
	}
}

// BenchmarkPeerCountryLookup measures the cost of placing one peer: the aggregation of 1000 peers with a
// stub lookup, and with the real database when GONZO_GEO_DB names one. The cost per peer is the ns/op
// divided by 1000.
func BenchmarkPeerCountryLookup(b *testing.B) {
	samples := make([]peerSample, 1000)
	for i := range samples {
		samples[i] = peerSample{addr: fmt.Sprintf("%d.%d.%d.%d:6881", 1+i%200, i>>8&255, i&255, 7), up: 10, down: 20}
	}
	b.Run("stub", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			tallyPeers(samples, fakeGeo)
		}
	})
	if p := os.Getenv("GONZO_GEO_DB"); p != "" {
		db, err := geo.Open(p)
		if err != nil {
			b.Fatal(err)
		}
		defer func() { _ = db.Close() }()
		b.Run("database", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				tallyPeers(samples, db.Lookup)
			}
		})
	}
}

// TestPeerCountriesLive reads the connections of a real torrent in the client: its one seeder is a
// peer, placed by the lookup the caller gives, and the result carries the country and numbers only.
func TestPeerCountriesLive(t *testing.T) {
	const pl = 16 << 10
	tr := newTracker(t)
	seedDir := t.TempDir()
	raw, ih := writeTree(t, seedDir, "pc", content{"a.bin": payload(64*pl, 71)}, pl, tr.announceURL())
	sd := startSeeder(t, seedDir, raw, seedOpts{upLimit: 256 << 10})
	tr.setPeers(sd.addr())
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	e := newEnv(t)
	d := e.downloader(nil)
	j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString()})
	done := make(chan error, 1)
	go func() { _, err := d.Run(ctx, e.request(j)); done <- err }()
	loopback := func(a netip.Addr) string {
		if a.IsLoopback() {
			return "BE"
		}
		return geo.Unknown
	}
	var got []PeerCountry
	waitUntil(t, ctx, "the seeder as a peer", func() bool {
		got = d.PeerCountries(loopback)
		return len(got) == 1 && got[0].Peers == 1
	})
	if got[0].Country != "BE" {
		t.Fatalf("got %+v", got)
	}
	cancel()
	<-done //nolint:errcheck // the run ends with the cancellation; its error is not the test's business
}
