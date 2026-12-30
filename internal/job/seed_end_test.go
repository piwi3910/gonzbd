package job

import (
	"context"
	"testing"
)

// TestSeedEndStoresUploadAndRatio fails if a finished seed does not leave its uploaded bytes and ratio
// on the job's own row (what the history reads), if a seed of unknown size gets a ratio, if a second
// end changes them or fires the observer again, or if a job still seeding already carries them.
func TestSeedEndStoresUploadAndRatio(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	var ends []SeedEnd
	r.OnSeedEnd(func(e SeedEnd) { ends = append(ends, e) })
	mk := func(name string, size int64) string {
		src := TorrentSource{Input: TorrentFile, Torrent: []byte("d4:infod4:name1:xee"), InfoHash: name}
		js, err := r.SubmitBatch(ctx, []NewJob{{Name: name, Bytes: 8000, Kind: KindTorrent, Torrent: &src}})
		if err != nil {
			t.Fatal(err)
		}
		if err := r.StartSeed(ctx, js[0].ID, t.TempDir(), size); err != nil {
			t.Fatal(err)
		}
		return js[0].ID
	}
	read := func(id string) (up *int64, ratio *float64) {
		d, err := r.HistoryDetails(ctx, map[string]State{id: Completed})
		if err != nil {
			t.Fatal(err)
		}
		return d[id].Uploaded, d[id].Ratio
	}
	a, b := mk("a", 8000), mk("b", 0)
	if up, ratio := read(a); up != nil || ratio != nil {
		t.Fatalf("a job that still seeds has %v, %v", up, ratio)
	}
	if err := r.EndSeed(ctx, a, 12000, SeedReasonRatio); err != nil {
		t.Fatal(err)
	}
	if up, ratio := read(a); up == nil || *up != 12000 || ratio == nil || *ratio != 1.5 {
		t.Errorf("ended seed: uploaded %v ratio %v, want 12000 and 1.5", up, ratio)
	}
	if err := r.EndSeed(ctx, a, 99999, SeedReasonUser); err != nil { // already ended: nothing changes
		t.Fatal(err)
	}
	if up, _ := read(a); *up != 12000 {
		t.Errorf("a second end changed the upload to %d", *up)
	}
	if err := r.EndSeed(ctx, b, 700, SeedReasonUser); err != nil {
		t.Fatal(err)
	}
	if up, ratio := read(b); up == nil || *up != 700 || ratio != nil {
		t.Errorf("seed of unknown size: uploaded %v ratio %v, want 700 and no ratio", up, ratio)
	}
	if len(ends) != 2 || ends[0].JobID != a || ends[0].Ratio == nil || ends[1].Ratio != nil {
		t.Errorf("observer saw %+v, want one end per seed, the second without a ratio", ends)
	}
}

// TestSeedEndStoresSeedSecondsAndReason fails if a seed that ended does not keep the seconds added
// while it seeded and the reason it ended (ratio, time, user, removed), if seconds are added to a
// seed that already ended, or if the observer is not told both.
func TestSeedEndStoresSeedSecondsAndReason(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)
	var ends []SeedEnd
	r.OnSeedEnd(func(e SeedEnd) { ends = append(ends, e) })
	reasons := []string{SeedReasonRatio, SeedReasonTime, SeedReasonUser, SeedReasonRemoved}
	for i, reason := range reasons {
		src := TorrentSource{Input: TorrentFile, Torrent: []byte("d4:infod4:name1:xee"), InfoHash: reason}
		js, err := r.SubmitBatch(ctx, []NewJob{{Name: reason, Bytes: 8000, Kind: KindTorrent, Torrent: &src}})
		if err != nil {
			t.Fatal(err)
		}
		id := js[0].ID
		if err := r.StartSeed(ctx, id, t.TempDir(), 8000); err != nil {
			t.Fatal(err)
		}
		secs := int64(100 * (i + 1))
		if err := r.AddSeedSeconds(ctx, id, secs-40); err != nil {
			t.Fatal(err)
		}
		if err := r.AddSeedSeconds(ctx, id, 40); err != nil {
			t.Fatal(err)
		}
		if rec, _ := r.Seed(ctx, id); rec.SeedSeconds != secs {
			t.Errorf("%s: seed seconds while seeding = %d, want %d", reason, rec.SeedSeconds, secs)
		}
		if err := r.EndSeed(ctx, id, 10, reason); err != nil {
			t.Fatal(err)
		}
		if err := r.AddSeedSeconds(ctx, id, 999); err != nil { // a seed that ended counts nothing more
			t.Fatal(err)
		}
		rec, err := r.Seed(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if rec.SeedSeconds != secs || rec.Reason != reason || rec.State != SeedDone {
			t.Errorf("%s: ended seed = %+v, want %d seconds and the reason", reason, rec, secs)
		}
		if e := ends[len(ends)-1]; e.Seconds != secs || e.Reason != reason {
			t.Errorf("%s: observer saw %+v", reason, e)
		}
	}
	if len(ends) != len(reasons) {
		t.Errorf("observer saw %d ends, want %d", len(ends), len(reasons))
	}
}
