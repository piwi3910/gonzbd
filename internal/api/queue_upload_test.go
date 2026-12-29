package api

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/seeding"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// uploadEnv is a queue env with a torrent client and a seeding manager that report fixed numbers.
type uploadEnv struct {
	*queueEnv
	tor  *fakeTorrent
	seed *fakeSeeding
}

func newUploadEnv(t *testing.T) *uploadEnv {
	t.Helper()
	q := newQueueEnv(t)
	u := &uploadEnv{queueEnv: q,
		tor:  &fakeTorrent{live: &torrentdl.LiveStats{UpRate: 2200, Uploaded: 300, Downloaded: 1000}},
		seed: &fakeSeeding{live: map[string]seeding.Live{}, policy: seeding.Policy{Enabled: true, Ratio: 2, Minutes: 90}}}
	q.api.torrent, q.api.seeding = u.tor, u.seed
	return u
}

func (u *uploadEnv) torrent(t *testing.T, name string, bytes int64) job.Job {
	t.Helper()
	src := job.TorrentSource{Input: job.TorrentFile, Torrent: []byte("d4:infod4:name1:xee"), InfoHash: name}
	js, err := u.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: name, Bytes: bytes, Kind: job.KindTorrent, Torrent: &src}})
	if err != nil {
		t.Fatal(err)
	}
	return js[0]
}

// seeds publishes the torrent (it is completed, and its seeding record says it uploaded 4000 of 8000).
func (u *uploadEnv) seeds(t *testing.T, name string) job.Job {
	t.Helper()
	j := u.torrent(t, name, 8000)
	ctx := context.Background()
	for _, to := range []job.State{job.Downloading, job.Verifying, job.Finalizing, job.Completed} {
		if err := u.jobs.Transition(ctx, j.ID, to, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := u.jobs.StartSeed(ctx, j.ID, t.TempDir(), 8000); err != nil {
		t.Fatal(err)
	}
	if err := u.jobs.SetSeedUploaded(ctx, j.ID, 4000); err != nil {
		t.Fatal(err)
	}
	return j
}

func rawRows(t *testing.T, u *uploadEnv, target string) (total int, rows map[string]map[string]any, order []string) {
	t.Helper()
	var body struct {
		Total int              `json:"total"`
		Jobs  []map[string]any `json:"jobs"`
	}
	u.json(t, "GET", target, "", 200, &body)
	rows = map[string]map[string]any{}
	for _, r := range body.Jobs {
		id := r["id"].(string)
		rows[id] = r
		order = append(order, id)
	}
	return body.Total, rows, order
}

// TestQueueRowTorrentUploadFields fails if a torrent row lacks upload_speed, uploaded_bytes, ratio,
// ratio_limit or minutes_limit, takes the limits from anywhere but the rule that applies (the category's,
// else the global one, as the seeding manager resolves it), or takes the ratio of a torrent that still
// downloads over its own size instead of over what it downloaded.
func TestQueueRowTorrentUploadFields(t *testing.T) {
	u := newUploadEnv(t)
	dl := u.torrent(t, "downloading", 1000)
	u.setState(t, dl.ID, job.Downloading, "")

	_, rows, _ := rawRows(t, u, "/api/v1/queue")
	r := rows[dl.ID]
	if r["upload_speed"] != float64(2200) || r["uploaded_bytes"] != float64(300) || r["ratio"] != 0.3 ||
		r["ratio_limit"] != float64(2) || r["minutes_limit"] != float64(90) {
		t.Errorf("downloading torrent row: %v", r)
	}

	// A torrent that seeds: its record and the live numbers of the manager say how much it uploaded.
	sd := u.seeds(t, "seeding")
	u.seed.mu.Lock()
	u.seed.live[sd.ID] = seeding.Live{Uploaded: 6000, Size: 8000}
	u.seed.policy = seeding.Policy{Enabled: true, Ratio: 1.5}
	u.seed.mu.Unlock()
	_, rows, _ = rawRows(t, u, "/api/v1/queue?include=seeding")
	r = rows[sd.ID]
	if r["state"] != "seeding" || r["uploaded_bytes"] != float64(6000) || r["ratio"] != 0.75 ||
		r["ratio_limit"] != 1.5 || r["minutes_limit"] != float64(0) || r["upload_speed"] != float64(2200) {
		t.Errorf("seeding torrent row: %v", r)
	}
}

// TestQueueRowNonTorrentOmitsUploadFields fails if a Usenet row carries any of the upload fields.
func TestQueueRowNonTorrentOmitsUploadFields(t *testing.T) {
	u := newUploadEnv(t)
	js := u.submit(t, 1, 1000)
	_, rows, _ := rawRows(t, u, "/api/v1/queue")
	for _, k := range []string{"upload_speed", "uploaded_bytes", "ratio", "ratio_limit", "minutes_limit"} {
		if v, ok := rows[js[0].ID][k]; ok {
			t.Errorf("a Usenet row has %s = %v", k, v)
		}
	}
}

// TestQueueIncludeSeeding fails if ?include=seeding leaves out a seeding torrent, lists one that stopped,
// breaks paging across the end of the queue, ignores the filters, or accepts another value.
func TestQueueIncludeSeeding(t *testing.T) {
	u := newUploadEnv(t)
	nzb := u.submit(t, 2, 1000)
	sd := u.seeds(t, "seeding")
	gone := u.seeds(t, "stopped")
	if err := u.jobs.EndSeed(context.Background(), gone.ID, 100, job.SeedReasonUser); err != nil {
		t.Fatal(err)
	}

	total, rows, order := rawRows(t, u, "/api/v1/queue?include=seeding")
	if total != 3 || len(order) != 3 || order[2] != sd.ID {
		t.Fatalf("total %d, order %v: want the two queued jobs and then the seeding torrent %s", total, order, sd.ID)
	}
	if r := rows[sd.ID]; r["state"] != "seeding" || r["progress"] != float64(1) || r["bytes_done"] != float64(8000) {
		t.Errorf("seeding row: %v", r)
	}
	if _, ok := rows[gone.ID]; ok {
		t.Error("a torrent that stopped seeding is a row")
	}
	// The page that runs past the end of the queue continues with the seeding rows.
	_, _, order = rawRows(t, u, "/api/v1/queue?include=seeding&limit=2&offset=1")
	if len(order) != 2 || order[0] != nzb[1].ID || order[1] != sd.ID {
		t.Errorf("page 1..2 = %v, want the last queued job and the seeding one", order)
	}
	_, _, order = rawRows(t, u, "/api/v1/queue?include=seeding&limit=2&offset=2")
	if len(order) != 1 || order[0] != sd.ID {
		t.Errorf("page 2.. = %v, want only the seeding one", order)
	}
	// A state filter naming seeding alone gives the seeding rows alone; the other filters apply.
	total, _, order = rawRows(t, u, "/api/v1/queue?include=seeding&state=seeding")
	if total != 1 || len(order) != 1 || order[0] != sd.ID {
		t.Errorf("state=seeding: total %d, %v", total, order)
	}
	if _, _, order = rawRows(t, u, "/api/v1/queue?include=seeding&kind=nzb"); len(order) != 2 {
		t.Errorf("kind=nzb: %v, want the two Usenet jobs", order)
	}
	if _, _, order = rawRows(t, u, "/api/v1/queue?include=seeding&q=nothing-like-it"); len(order) != 0 {
		t.Errorf("q: %v", order)
	}
	// Sorted, the seeding rows take part.
	if _, _, order = rawRows(t, u, "/api/v1/queue?include=seeding&sort=-progress"); len(order) != 3 || order[0] != sd.ID {
		t.Errorf("sort=-progress: %v", order)
	}
	// Without include, state=seeding is not a queue state.
	if rec := u.do("GET", "/api/v1/queue?state=seeding", nil, ""); rec.Code != 400 {
		t.Errorf("state=seeding without include: %d, want 400", rec.Code)
	}
	if rec := u.do("GET", "/api/v1/queue?include=history", nil, ""); rec.Code != 400 {
		t.Errorf("include=history: %d, want 400", rec.Code)
	}
}

// TestQueueDefaultUnchangedBySeeding fails if a seeding torrent changes the answer of GET /api/v1/queue
// without the parameter: the rows, the total or the positions.
func TestQueueDefaultUnchangedBySeeding(t *testing.T) {
	u := newUploadEnv(t)
	u.submit(t, 2, 1000)
	// The rows and the total; "kinds" lists the protocols with a job and changes with any torrent job.
	var before, after struct {
		Total int             `json:"total"`
		Jobs  json.RawMessage `json:"jobs"`
	}
	u.json(t, "GET", "/api/v1/queue", "", 200, &before)
	sd := u.seeds(t, "seeding")
	u.json(t, "GET", "/api/v1/queue", "", 200, &after)
	if before.Total != after.Total || string(before.Jobs) != string(after.Jobs) {
		t.Errorf("the queue changed with a seeding torrent:\n%v %s\n%v %s", before.Total, before.Jobs, after.Total, after.Jobs)
	}
	if strings.Contains(string(after.Jobs), sd.ID) {
		t.Error("the seeding torrent is a row without include=seeding")
	}
}

// TestSSEJobTopicCarriesUploadFields fails if the "job" events of a torrent job (what the engine
// publishes, and the seeding checks) or the "jobs" events lack the upload fields, or those of a Usenet
// job have them.
func TestSSEJobTopicCarriesUploadFields(t *testing.T) {
	u := newUploadEnv(t)
	dl := u.torrent(t, "downloading", 1000)
	u.setState(t, dl.ID, job.Downloading, "")
	nzb := u.submit(t, 1, 1000)[0]
	u.setState(t, nzb.ID, job.Downloading, "")

	pub := u.qs.Tee(u.bus)
	pub.Publish("job", dl.ID, engine.Progress{JobID: dl.ID, BytesDone: 10, BytesTotal: 1000, Stage: "download"})
	pub.Publish("job", nzb.ID, engine.Progress{JobID: nzb.ID, BytesDone: 10, BytesTotal: 1000, Stage: "download"})
	fields := func(it events.Item) map[string]any {
		b, err := json.Marshal(it.Data)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	for _, it := range u.bus.topic("job") {
		m := fields(it)
		if it.Key == dl.ID {
			if m["upload_speed"] != float64(2200) || m["uploaded_bytes"] != float64(300) || m["ratio"] != 0.3 || m["ratio_limit"] != float64(2) || m["minutes_limit"] != float64(90) {
				t.Errorf("job event of the torrent: %v", m)
			}
			if m["bytes_done"] != float64(10) {
				t.Errorf("the progress of the torrent was lost: %v", m)
			}
		} else if _, ok := m["upload_speed"]; ok {
			t.Errorf("job event of the Usenet job has upload fields: %v", m)
		}
	}
	// The "jobs" topic: the job with its upload numbers.
	m := fields(events.Item{Data: u.api.jobEvent(mustGet(t, u, dl.ID))})
	if m["upload_speed"] != float64(2200) || m["id"] != dl.ID {
		t.Errorf("jobs event of the torrent: %v", m)
	}
	if m := fields(events.Item{Data: u.api.jobEvent(mustGet(t, u, nzb.ID))}); m["ratio"] != nil {
		t.Errorf("jobs event of the Usenet job: %v", m)
	}
}

func mustGet(t *testing.T, u *uploadEnv, id string) job.Job {
	t.Helper()
	j, err := u.jobs.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// TestSSEBatchingUnchanged fails if the upload numbers make the stream carry one event per publication
// instead of the latest per job in one batch, or a new topic.
func TestSSEBatchingUnchanged(t *testing.T) {
	u := newUploadEnv(t)
	dl := u.torrent(t, "downloading", 1000)
	u.setState(t, dl.ID, job.Downloading, "")

	bus := events.NewBus(100 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go bus.Run(ctx)
	srv := httptest.NewServer(bus.Handler())
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	got := make(chan events.Batch, 16)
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
	time.Sleep(200 * time.Millisecond) // the stream is open

	// Each publication reads the job from the database, so under load 500 of them can take longer than
	// one flush interval and the stream legitimately splits them over a few batches. What must hold:
	// per batch at most one item of the job, nothing but topic "job", the values never go back, the last
	// one delivered is the final one, and the items are bounded by the flush windows that passed, not by
	// the number of publications.
	const interval = 100 * time.Millisecond
	pub := u.qs.Tee(bus)
	start := time.Now()
	for i := range 500 {
		pub.Publish("job", dl.ID, engine.Progress{JobID: dl.ID, BytesDone: int64(i), BytesTotal: 1000, Stage: "download"})
	}
	took := time.Since(start)
	items, last := 0, float64(-1)
	deadline := time.After(5 * time.Second)
	for last != 499 {
		select {
		case b := <-got:
			if len(b.Items) != 1 || b.Items[0].Topic != "job" || b.Items[0].Key != dl.ID {
				t.Fatalf("a batch holds %+v, want one job item of the torrent", b.Items)
			}
			items++
			m := b.Items[0].Data.(map[string]any)
			if m["upload_speed"] != float64(2200) || m["uploaded_bytes"] != float64(300) {
				t.Errorf("the batch holds %v, want the upload numbers", m)
			}
			if v := m["bytes_done"].(float64); v < last {
				t.Errorf("bytes_done went back from %v to %v", last, v)
			} else {
				last = v
			}
		case <-deadline:
			t.Fatalf("the final update never arrived (last seen %v)", last)
		}
	}
	if limit := int(took/interval) + 3; items > limit {
		t.Errorf("500 publications over %v became %d items, want at most %d (one per flush window)", took, items, limit)
	}
}

// TestHistoryRowUploadFields fails if a torrent that finished seeding lacks uploaded_bytes or ratio in
// the history, if one that still seeds or a seed of unknown size shows a value it does not have, or if
// a Usenet row carries either field.
func TestHistoryRowUploadFields(t *testing.T) {
	u := newUploadEnv(t)
	ctx := context.Background()
	done := u.seeds(t, "done")
	if err := u.jobs.EndSeed(ctx, done.ID, 12000, job.SeedReasonRatio); err != nil {
		t.Fatal(err)
	}
	live := u.seeds(t, "live")
	nosize := u.torrent(t, "nosize", 8000)
	for _, to := range []job.State{job.Downloading, job.Verifying, job.Finalizing, job.Completed} {
		if err := u.jobs.Transition(ctx, nosize.ID, to, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := u.jobs.StartSeed(ctx, nosize.ID, t.TempDir(), 0); err != nil {
		t.Fatal(err)
	}
	if err := u.jobs.EndSeed(ctx, nosize.ID, 50, job.SeedReasonUser); err != nil {
		t.Fatal(err)
	}
	nzb := u.submit(t, 1, 1000)
	for _, to := range []job.State{job.Downloading, job.Finalizing, job.Completed} {
		if err := u.jobs.Transition(ctx, nzb[0].ID, to, ""); err != nil {
			t.Fatal(err)
		}
	}

	_, rows, _ := rawRows(t, u, "/api/v1/history")
	if r := rows[done.ID]; r["uploaded_bytes"] != float64(12000) || r["ratio"] != 1.5 {
		t.Errorf("finished seed: %v", r)
	}
	if r := rows[nosize.ID]; r["uploaded_bytes"] != float64(50) || r["ratio"] != nil {
		t.Errorf("seed of unknown size: uploaded_bytes %v ratio %v", r["uploaded_bytes"], r["ratio"])
	}
	for _, id := range []string{live.ID, nzb[0].ID} {
		for _, k := range []string{"uploaded_bytes", "ratio"} {
			if v, ok := rows[id][k]; ok {
				t.Errorf("row %s has %s = %v, want it omitted", id, k, v)
			}
		}
	}
}
