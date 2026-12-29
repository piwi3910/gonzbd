package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/seeding"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// fakeSeeding is the seeding manager as the API sees it. Every field is read by the API's goroutines
// while a test changes it, so both go through the lock.
type fakeSeeding struct {
	mu      sync.Mutex
	keeps   bool
	policy  seeding.Policy
	live    map[string]seeding.Live
	stopped []string
	removed []bool
}

func (f *fakeSeeding) Keeps(context.Context, job.Job) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.keeps
}

func (f *fakeSeeding) Policy(context.Context, job.Job) seeding.Policy {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.policy
}

func (f *fakeSeeding) Stop(_ context.Context, id string, remove bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped, f.removed = append(f.stopped, id), append(f.removed, remove)
	return nil
}

func (f *fakeSeeding) Live(id string) (seeding.Live, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l, ok := f.live[id]
	return l, ok
}

func (f *fakeSeeding) setKeeps(on bool) {
	f.mu.Lock()
	f.keeps = on
	f.mu.Unlock()
}

// torrentJob records a torrent job; state is left as the repository makes it.
func (se *storageEnv) torrentJob(t *testing.T, name string, bytes int64) job.Job {
	t.Helper()
	src := job.TorrentSource{Input: job.TorrentFile, Torrent: []byte("d4:infod4:name1:xee"), InfoHash: name}
	js, err := se.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: name, Bytes: bytes, Kind: job.KindTorrent, Torrent: &src}})
	if err != nil {
		t.Fatal(err)
	}
	return js[0]
}

// TestSeedingCountsInStorage fails if the storage view leaves out what seeding torrents hold (per
// volume and in all), counts the data of a torrent twice because its output is a hard link to the same
// bytes, or if the forecast of the queue still hands back the downloaded files of a torrent that will
// seed, or of one that will not.
func TestSeedingCountsInStorage(t *testing.T) {
	se := newStorageEnv(t, 0)
	fake := &fakeSeeding{keeps: true, live: map[string]seeding.Live{}, policy: seeding.Policy{Enabled: true, Ratio: 2}}
	se.api.seeding = fake
	ctx := context.Background()

	// A finished torrent that seeds: its own files are in the incomplete folder and the output is a
	// hard link to each of them in the complete folder.
	done := se.torrentJob(t, "done", 8000)
	own := filepath.Join(se.inc, done.ID)
	if err := os.MkdirAll(own, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(own, "a.bin"), make([]byte, 8000), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(se.comp, "done"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(own, "a.bin"), filepath.Join(se.comp, "done", "a.bin")); err != nil {
		t.Fatal(err)
	}
	if err := se.jobs.StartSeed(ctx, done.ID, own, 8000); err != nil {
		t.Fatal(err)
	}
	// And one that stopped: its bytes are not seeding.
	gone := se.torrentJob(t, "gone", 5000)
	if err := se.jobs.StartSeed(ctx, gone.ID, filepath.Join(se.inc, gone.ID), 5000); err != nil {
		t.Fatal(err)
	}
	if err := se.jobs.EndSeed(ctx, gone.ID, 0, job.SeedReasonUser); err != nil {
		t.Fatal(err)
	}

	var got struct {
		Volumes []struct {
			ID           string `json:"id"`
			SeedingBytes int64  `json:"seeding_bytes"`
		} `json:"volumes"`
		Seeding struct {
			Jobs  int   `json:"jobs"`
			Bytes int64 `json:"bytes"`
		} `json:"seeding"`
	}
	se.json(t, http.MethodGet, "/api/v1/storage", "", http.StatusOK, &got)
	if got.Seeding.Jobs != 1 || got.Seeding.Bytes != 8000 {
		t.Errorf("seeding in all: %+v, want one job of 8000 bytes", got.Seeding)
	}
	var sum int64
	for _, v := range got.Volumes {
		sum += v.SeedingBytes
	}
	// The three folders of the test share one filesystem: 8000 bytes, once, although the output holds a
	// second name for the same data.
	if sum != 8000 {
		t.Errorf("the volumes hold %d seeding bytes (%+v), want 8000 counted once", sum, got.Volumes)
	}
	if st := ino(t, filepath.Join(se.comp, "done", "a.bin")); st != ino(t, filepath.Join(own, "a.bin")) {
		t.Fatal("the fixture's output is not a hard link")
	}

	// The queue: a torrent that will seed keeps its downloaded files; one that will not, and a Usenet
	// job, give them back after the publish.
	seeds := se.torrentJob(t, "queued-seeds", 3000)
	nzb := se.queued(t, "usenet", 3000)
	fj, _, err := se.api.stor.queue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	flags := map[string]bool{}
	for _, j := range fj {
		flags[j.ID] = j.Seeds
	}
	if !flags[seeds.ID] || flags[nzb.ID] {
		t.Errorf("forecast jobs %v: want the torrent to seed and the Usenet job not to (%s, %s)", flags, seeds.ID, nzb.ID)
	}
	fake.setKeeps(false)
	fj, _, err = se.api.stor.queue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range fj {
		if j.Seeds {
			t.Errorf("job %s is forecast to seed while seeding is off", j.ID)
		}
	}
}

// TestSeedingEndpoints fails if the seeding list and the job's seeding state leave out the upload,
// the ratio or the limits that apply, or stopping asks the manager for anything but what the user
// chose.
func TestSeedingEndpoints(t *testing.T) {
	se := newStorageEnv(t, 0)
	fake := &fakeSeeding{keeps: true, live: map[string]seeding.Live{}, policy: seeding.Policy{Enabled: true, Ratio: 2, Minutes: 60}}
	se.api.seeding = fake
	ctx := context.Background()
	j := se.torrentJob(t, "x", 1000)
	if err := se.jobs.StartSeed(ctx, j.ID, filepath.Join(se.inc, j.ID), 1000); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.live[j.ID] = seeding.Live{Uploaded: 1500, Size: 1000, Peers: 3}
	fake.mu.Unlock()

	var list struct {
		Total int `json:"total"`
		Jobs  []struct {
			ID      string      `json:"id"`
			Seeding *seedingDTO `json:"seeding"`
		} `json:"jobs"`
	}
	se.json(t, http.MethodGet, "/api/v1/seeding", "", http.StatusOK, &list)
	if list.Total != 1 || list.Jobs[0].ID != j.ID {
		t.Fatalf("the list: %+v", list)
	}
	s := list.Jobs[0].Seeding
	if s.State != job.SeedSeeding || s.UploadedBytes != 1500 || s.Ratio != 1.5 || s.Peers != 3 || s.RatioLimit != 2 || s.MinutesLimit != 60 {
		t.Errorf("seeding of the job: %+v", s)
	}
	var det struct {
		Detail struct {
			Torrent struct {
				Seeding *seedingDTO `json:"seeding"`
			} `json:"torrent"`
		} `json:"detail"`
	}
	se.json(t, http.MethodGet, "/api/v1/jobs/"+j.ID, "", http.StatusOK, &det)
	if det.Detail.Torrent.Seeding == nil || det.Detail.Torrent.Seeding.UploadedBytes != 1500 {
		t.Errorf("the job's detail: %+v", det.Detail.Torrent.Seeding)
	}
	se.json(t, http.MethodPost, "/api/v1/jobs/"+j.ID+"/seeding/stop?remove_files=false", "", http.StatusOK, nil)
	se.json(t, http.MethodPost, "/api/v1/jobs/"+j.ID+"/seeding/stop", "", http.StatusOK, nil)
	se.json(t, http.MethodPost, "/api/v1/jobs/"+j.ID+"/seeding/stop?remove_files=maybe", "", http.StatusBadRequest, nil)
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.stopped) != 2 || fake.removed[0] || !fake.removed[1] {
		t.Errorf("stops %v removing %v: the files are removed unless remove_files=false", fake.stopped, fake.removed)
	}
}

// TestSeedingTotalsCoverDownloadingTorrents fails if the dashboard totals of the torrents count only the
// ones that seed: a torrent that still downloads has peers and uploads too, and its data counts in the
// share ratio.
func TestSeedingTotalsCoverDownloadingTorrents(t *testing.T) {
	se := newStorageEnv(t, 0)
	fake := &fakeSeeding{keeps: true, live: map[string]seeding.Live{}, policy: seeding.Policy{Enabled: true}}
	se.api.seeding = fake
	se.api.torrent = &fakeTorrent{active: []torrentdl.Active{
		{ID: "d1", Peers: 4, Uploaded: 100, Downloaded: 1000},
		{ID: "d2", Peers: 6, Uploaded: 300, Downloaded: 1000},
	}}
	type totals struct {
		Torrents      int      `json:"torrents"`
		Seeding       int      `json:"seeding"`
		Peers         int      `json:"peers"`
		UploadedBytes int64    `json:"uploaded_bytes"`
		SizeBytes     int64    `json:"size_bytes"`
		Ratio         *float64 `json:"ratio"`
	}
	var list struct {
		Totals totals `json:"totals"`
	}
	se.json(t, http.MethodGet, "/api/v1/seeding", "", http.StatusOK, &list)
	got := list.Totals
	if got.Torrents != 2 || got.Seeding != 0 || got.Peers != 10 || got.UploadedBytes != 400 || got.SizeBytes != 2000 || got.Ratio == nil || *got.Ratio != 0.2 {
		t.Fatalf("two downloading torrents: %+v", got)
	}

	// One more seeds: it adds to the same totals, and is not counted twice if the client lists it too.
	ctx := context.Background()
	j := se.torrentJob(t, "s", 1000)
	if err := se.jobs.StartSeed(ctx, j.ID, filepath.Join(se.inc, j.ID), 1000); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	fake.live[j.ID] = seeding.Live{Uploaded: 600, Size: 1000, Peers: 2}
	fake.mu.Unlock()
	se.api.torrent = &fakeTorrent{active: []torrentdl.Active{
		{ID: "d1", Peers: 4, Uploaded: 100, Downloaded: 1000},
		{ID: j.ID, Peers: 2, Uploaded: 600},
	}}
	se.json(t, http.MethodGet, "/api/v1/seeding", "", http.StatusOK, &list)
	got = list.Totals
	if got.Torrents != 2 || got.Seeding != 1 || got.Peers != 6 || got.UploadedBytes != 700 || got.SizeBytes != 2000 {
		t.Fatalf("one seeding, one downloading: %+v", got)
	}
}

func ino(t *testing.T, p string) uint64 {
	t.Helper()
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return statIno(fi)
}
