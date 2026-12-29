package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

func peerEnv(t *testing.T, peers []torrentdl.PeerCountry) (*env, *fakeTorrent) {
	t.Helper()
	fake := &fakeTorrent{seq: map[string]bool{}, peers: peers}
	return torrentEnv(t, fake), fake
}

// TestPeerCountriesEndpoint fails if GET /api/v1/torrents/peers/countries does not answer the countries
// with the peers and rates in bytes per second, most peers first, with the attribution of the data, and
// nothing that could be a peer's address.
func TestPeerCountriesEndpoint(t *testing.T) {
	e, _ := peerEnv(t, []torrentdl.PeerCountry{
		{Country: "US", Peers: 5, UpBps: 100, DownBps: 2000},
		{Country: "BE", Peers: 2, UpBps: 1, DownBps: 2},
		{Country: "", Peers: 1},
	})
	rec := e.get("/api/v1/torrents/peers/countries")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var got struct {
		Countries []struct {
			Country string `json:"country"`
			Peers   int    `json:"peers"`
			UpBps   int64  `json:"up_bps"`
			DownBps int64  `json:"down_bps"`
		} `json:"countries"`
		Attribution struct {
			Source, Licence string
			SourceURL       string `json:"source_url"`
		} `json:"attribution"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Countries) != 3 || got.Countries[0].Country != "US" || got.Countries[0].Peers != 5 ||
		got.Countries[0].UpBps != 100 || got.Countries[0].DownBps != 2000 || got.Countries[1].Country != "BE" {
		t.Fatalf("countries %+v", got.Countries)
	}
	if got.Attribution.Source != "DB-IP" || got.Attribution.Licence != "CC BY 4.0" || got.Attribution.SourceURL == "" {
		t.Errorf("attribution %+v", got.Attribution)
	}
	var raw map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &raw)
	for _, c := range raw["countries"].([]any) {
		if len(c.(map[string]any)) != 4 {
			t.Errorf("a country entry has more than country, peers and the two rates: %v", c)
		}
	}

	// Nothing running is an empty list, not null and not an error.
	e2, _ := peerEnv(t, nil)
	rec = e2.get("/api/v1/torrents/peers/countries")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"countries":[]`) {
		t.Errorf("idle: %d %s", rec.Code, rec.Body)
	}
}

// TestPeerCountriesScopeAndBound fails if the endpoint needs more or less than the read scope, is open to
// a user account, or can answer more entries than there are countries.
func TestPeerCountriesScopeAndBound(t *testing.T) {
	const path = "/api/v1/torrents/peers/countries"
	if s := auth.RequiredScope("GET", path); s != "read" {
		t.Errorf("the scope is %q, want read", s)
	}
	if auth.UserMay("GET", path) {
		t.Error("a user account (which sees its own jobs only) may read the peers of every torrent")
	}
	var many []torrentdl.PeerCountry
	for i := 0; i < 2000; i++ {
		many = append(many, torrentdl.PeerCountry{Country: fmt.Sprintf("%c%c", 'A'+i/26%26, 'A'+i%26), Peers: 2000 - i})
	}
	e, _ := peerEnv(t, many)
	var got peerCountriesDTO
	e.json(t, "GET", path, "", 200, &got)
	if len(got.Countries) != maxPeerCountries || got.Countries[0].Peers != 2000 {
		t.Errorf("%d entries, want %d, the most peers first", len(got.Countries), maxPeerCountries)
	}
	if maxPeerCountries < 249+1 {
		t.Errorf("the bound %d cannot hold every country and unknown", maxPeerCountries)
	}
}

// sseBatches reads the batches of an event stream.
func sseBatches(t *testing.T, url string) (<-chan events.Batch, func()) {
	t.Helper()
	resp, err := http.Get(url) //nolint:gosec,noctx // a test server of our own
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan events.Batch, 32)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 1<<20), 1<<20)
		event := ""
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "event: "):
				event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: ") && event == "batch":
				var b events.Batch
				if json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &b) == nil {
					got <- b
				}
			}
		}
	}()
	return got, func() { _ = resp.Body.Close() }
}

// TestPeerCountriesSSEBatched fails if the stream carries the peers other than as one item of one topic
// per batch, sends them while nobody listens, or sends a count that did not change.
func TestPeerCountriesSSEBatched(t *testing.T) {
	bus := events.NewBus(50 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go bus.Run(ctx)
	fake := &fakeTorrent{seq: map[string]bool{}, peers: []torrentdl.PeerCountry{{Country: "BE", Peers: 3}}}
	a := New(Options{Jobs: job.NewRepo(nil), Bus: bus, Torrent: fake})
	var last peerCountriesDTO

	// Nobody listens: nothing is counted or published.
	seq := bus.Seq()
	for i := 0; i < 5; i++ {
		if a.publishPeerCountries(&last) {
			t.Fatal("published while nobody is subscribed")
		}
	}
	time.Sleep(150 * time.Millisecond)
	if bus.Seq() != seq {
		t.Fatalf("a batch was flushed while nobody is subscribed")
	}

	srv := httptest.NewServer(bus.Handler())
	defer srv.Close()
	got, closeStream := sseBatches(t, srv.URL)
	defer closeStream()
	deadline := time.Now().Add(5 * time.Second)
	for bus.Stats().Clients == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the client did not connect")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Many changes within one flush window are one item, the latest.
	for i := 1; i <= 20; i++ {
		fake.peers = []torrentdl.PeerCountry{{Country: "BE", Peers: i}}
		if !a.publishPeerCountries(&last) {
			t.Fatalf("change %d was not published", i)
		}
	}
	if a.publishPeerCountries(&last) {
		t.Error("an unchanged count was published again")
	}
	items, final := 0, 0
	timeout := time.After(5 * time.Second)
	for final != 20 {
		select {
		case b := <-got:
			if len(b.Items) != 1 || b.Items[0].Topic != peerCountriesTopic || b.Items[0].Key != "global" {
				t.Fatalf("a batch holds %+v, want one peer countries item", b.Items)
			}
			items++
			raw, _ := json.Marshal(b.Items[0].Data)
			var d peerCountriesDTO
			if err := json.Unmarshal(raw, &d); err != nil || len(d.Countries) != 1 || d.Attribution.Source != "DB-IP" {
				t.Fatalf("data %s: %v", raw, err)
			}
			final = d.Countries[0].Peers
		case <-timeout:
			t.Fatalf("the last count never arrived (saw %d)", final)
		}
	}
	if items > 5 {
		t.Errorf("20 changes became %d items", items)
	}
}
