package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// fakeTorrent answers the order and the progress from memory; the rest of the settings of a torrent
// (trackers, priorities, limits) is the real downloader's, which only records them for a job that does
// not run (torrentEnv sets it).
type fakeTorrent struct {
	TorrentControl
	seq  map[string]bool
	done map[int]int64
	live *torrentdl.LiveStats
	// active is what the client holds, for the dashboard totals.
	active []torrentdl.Active
	// peers is what the client counts by country.
	peers []torrentdl.PeerCountry
}

func (f *fakeTorrent) PeerCountries(func(netip.Addr) string) []torrentdl.PeerCountry { return f.peers }

func (f *fakeTorrent) Active() []torrentdl.Active { return f.active }

func (f *fakeTorrent) SetSequential(id string, on bool)  { f.seq[id] = on }
func (f *fakeTorrent) FileProgress(string) map[int]int64 { return f.done }
func (f *fakeTorrent) LiveStats(string) (torrentdl.LiveStats, bool) {
	if f.live == nil {
		return torrentdl.LiveStats{}, false
	}
	return *f.live, true
}

func torrentEnv(t *testing.T, ctl TorrentControl) *env {
	t.Helper()
	e := newEnv(t, 0)
	if f, ok := ctl.(*fakeTorrent); ok {
		f.TorrentControl = torrentdl.New(torrentdl.Options{Jobs: e.jobs, StateDir: t.TempDir()})
	}
	cats := categories.NewRepo(e.st)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Torrent: ctl,
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: cats, Torrents: true}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

func torrentBytes(t *testing.T) string {
	t.Helper()
	info := metainfo.Info{Name: "Show", PieceLength: 16384, Pieces: make([]byte, 20*8), Files: []metainfo.FileInfo{
		{Length: 100, Path: []string{"a.mkv"}}, {Length: 40, Path: []string{"b.nfo"}},
	}}
	ib, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	b, err := bencode.Marshal(metainfo.MetaInfo{InfoBytes: ib})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestTorrentAPI: a magnet link and a .torrent file sent to the native API become torrent jobs with the
// file selection and download order given, the detail lists the files with their progress, and the order
// can be changed while the job runs.
func TestTorrentAPI(t *testing.T) {
	fake := &fakeTorrent{seq: map[string]bool{}, done: map[int]int64{0: 60}}
	e := torrentEnv(t, fake)
	ctx := context.Background()
	body, ct := form(t, map[string]string{"files": "[0]", "sequential": "true"}, nil, [2]string{"Show.torrent", torrentBytes(t)})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var resp addResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 1 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	id := resp.Items[0].ID
	j, _ := e.jobs.Get(ctx, id)
	if j.Kind != job.KindTorrent || j.Bytes != 100 {
		t.Fatalf("job %+v", j)
	}
	var detail struct {
		Detail struct {
			Torrent *torrentDTO `json:"torrent"`
		} `json:"detail"`
	}
	e.json(t, http.MethodGet, "/api/v1/jobs/"+id, "", http.StatusOK, &detail)
	tor := detail.Detail.Torrent
	if tor == nil || !tor.Sequential || len(tor.Files) != 2 || !tor.Files[0].Selected || tor.Files[1].Selected || tor.Files[0].Done != 60 || tor.Files[1].Path != "b.nfo" {
		t.Fatalf("detail %+v", tor)
	}
	e.json(t, http.MethodPatch, "/api/v1/jobs/"+id+"/torrent", `{"sequential":false}`, http.StatusOK, &tor)
	if fake.seq[id] || tor.Sequential {
		t.Fatalf("the order was not changed: %v %+v", fake.seq, tor)
	}
	src, _ := e.jobs.TorrentSource(ctx, id)
	if src.Sequential {
		t.Fatal("the order was not stored")
	}
	e.json(t, http.MethodPatch, "/api/v1/jobs/"+id+"/torrent", `{}`, http.StatusBadRequest, nil)

	// A magnet link in url needs no kind; a selection that names no file is refused.
	body, ct = form(t, nil, []string{"magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Mag"})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), "Mag") {
		t.Fatalf("magnet: %d %s", rec.Code, rec.Body)
	}
	body, ct = form(t, map[string]string{"files": "[5]"}, nil, [2]string{"Other.torrent", strings.Replace(torrentBytes(t), "Show", "Shaw", 1)})
	if rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusBadRequest {
		t.Fatalf("a selection of a missing file: %d %s", rec.Code, rec.Body)
	}
	// Not a torrent job: no order to change.
	body, ct = form(t, nil, nil, [2]string{"plain.nzb", nzbWith("z")})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	e.json(t, http.MethodPatch, "/api/v1/jobs/"+resp.Items[0].ID+"/torrent", `{"sequential":true}`, http.StatusConflict, nil)

	// The settings of the torrent downloads.
	var ds downloadSettingsDTO
	e.json(t, http.MethodPut, "/api/v1/settings/downloads", `{"torrent_listen_port":50000}`, http.StatusOK, &ds)
	if ds.TorrentListenPort != 50000 {
		t.Fatalf("settings %+v", ds)
	}
	e.json(t, http.MethodPut, "/api/v1/settings/downloads", `{"torrent_listen_port":80}`, http.StatusBadRequest, nil)
}

// TestTorrentLiveFields: the detail of a torrent that is in the client carries its live numbers (peers,
// seeds, rates, ratio, availability, piece map), and none of them without the client.
func TestTorrentLiveFields(t *testing.T) {
	fake := &fakeTorrent{seq: map[string]bool{}, done: map[int]int64{}}
	e := torrentEnv(t, fake)
	body, ct := form(t, nil, nil, [2]string{"Show.torrent", torrentBytes(t)})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var resp addResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 1 {
		t.Fatalf("%d %v %s", rec.Code, err, rec.Body)
	}
	id := resp.Items[0].ID
	type detail struct {
		Detail struct {
			Torrent *torrentDTO `json:"torrent"`
		} `json:"detail"`
	}
	var d detail
	e.json(t, http.MethodGet, "/api/v1/jobs/"+id, "", http.StatusOK, &d)
	if d.Detail.Torrent == nil || d.Detail.Torrent.Live != nil {
		t.Fatalf("a torrent outside the client has live numbers: %+v", d.Detail.Torrent)
	}
	fake.live = &torrentdl.LiveStats{Peers: 12, Seeds: 3, DownRate: 2048, UpRate: 512, Downloaded: 4000, Uploaded: 2000,
		Availability: 2.5, Pieces: 8, PiecesDone: 2, Map: []int{100, 100, 0, -1}}
	d = detail{}
	e.json(t, http.MethodGet, "/api/v1/jobs/"+id, "", http.StatusOK, &d)
	l := d.Detail.Torrent.Live
	if l == nil || l.Peers != 12 || l.Seeds != 3 || l.DownloadRate != 2048 || l.UploadRate != 512 || l.Ratio != 0.5 ||
		l.Availability != 2.5 || l.Pieces != 8 || l.PiecesDone != 2 || len(l.PieceMap) != 4 || l.PieceMap[3] != -1 {
		t.Fatalf("live %+v", l)
	}
}
