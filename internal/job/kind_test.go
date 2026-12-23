package job

import (
	"context"
	"testing"
)

// TestJobSourceKinds fails if a job of any source kind is stored without its kind, is lost by the
// queue, history, detail, category or duplicate lookups that the Usenet jobs go through, or if a
// job without a kind stops being an NZB job.
func TestJobSourceKinds(t *testing.T) {
	ctx := context.Background()
	r, _ := newRepo(t)

	if got := []Kind{KindNZB, KindHTTP, KindRemote, KindDebrid, KindTorrent}; len(AllKinds) != len(got) {
		t.Fatalf("AllKinds = %v, want the five kinds %v", AllKinds, got)
	}
	ids := map[Kind]string{}
	for i, k := range AllKinds {
		j, err := r.Create(ctx, NewJob{Name: "job-" + string(k), Category: "tv", Kind: k, Bytes: int64(100 + i), NZBHash: "hash-" + string(k)})
		if err != nil {
			t.Fatalf("create %s: %v", k, err)
		}
		if j.Kind != k {
			t.Errorf("Create(%s) returned kind %q", k, j.Kind)
		}
		ids[k] = j.ID
	}
	plain, err := r.Create(ctx, NewJob{Name: "no kind given"})
	if err != nil {
		t.Fatal(err)
	}
	if plain.Kind != KindNZB {
		t.Errorf("a job created without a kind has kind %q, want nzb", plain.Kind)
	}
	if _, err := r.Create(ctx, NewJob{Name: "bad", Kind: "ftp-ish"}); err == nil {
		t.Error("a job with an unknown kind was recorded")
	}

	for _, k := range AllKinds {
		id := ids[k]
		got, err := r.Get(ctx, id)
		if err != nil || got.Kind != k {
			t.Errorf("Get(%s) = kind %q, %v", k, got.Kind, err)
		}
		// Queue, then history: the state machine does not depend on the kind.
		for _, to := range []State{Queued, Downloading, Finalizing, Completed} {
			if err := r.Transition(ctx, id, to, ""); err != nil {
				t.Fatalf("%s -> %s: %v", k, to, err)
			}
		}
		done, err := r.List(ctx, ListFilter{States: []State{Completed}, NewestFirst: true, Kinds: []Kind{k}})
		if err != nil || len(done) != 1 || done[0].ID != id || done[0].Kind != k {
			t.Errorf("history of kind %s = %+v, %v", k, done, err)
		}
		hit, ok, err := r.FindDuplicate(ctx, "hash-"+string(k), "", 0, "")
		if err != nil || !ok || hit.ID != id || hit.Kind != k {
			t.Errorf("duplicate of kind %s: %+v %v %v", k, hit, ok, err)
		}
	}
	// Every job in the category, whatever its kind; the kind filter narrows it.
	if n, err := r.Count(ctx, ListFilter{Category: "tv"}); err != nil || n != len(AllKinds) {
		t.Errorf("category count = %d, %v; want %d", n, err, len(AllKinds))
	}
	if n, err := r.Count(ctx, ListFilter{Kinds: []Kind{KindNZB}}); err != nil || n != 2 {
		t.Errorf("nzb count = %d, %v; want 2 (the NZB job and the one without a kind)", n, err)
	}
	if n, err := r.Count(ctx, ListFilter{Kinds: []Kind{KindTorrent, KindDebrid}}); err != nil || n != 2 {
		t.Errorf("torrent+debrid count = %d, %v; want 2", n, err)
	}
	// A batch records the kind too.
	jobs, err := r.SubmitBatch(ctx, []NewJob{{Name: "b1", Kind: KindHTTP}, {Name: "b2"}})
	if err != nil || jobs[0].Kind != KindHTTP || jobs[1].Kind != KindNZB {
		t.Errorf("SubmitBatch kinds = %+v, %v", jobs, err)
	}
}

func TestParseKind(t *testing.T) {
	for _, k := range AllKinds {
		if got, ok := ParseKind(string(k)); !ok || got != k {
			t.Errorf("ParseKind(%q) = %q, %v", k, got, ok)
		}
	}
	if _, ok := ParseKind("ftp"); ok {
		t.Error("ParseKind accepted ftp")
	}
	if !KindNZB.Usenet() || KindTorrent.Usenet() {
		t.Error("only nzb is Usenet")
	}
}
