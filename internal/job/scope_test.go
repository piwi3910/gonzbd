package job

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/owner"
	"github.com/piwi3910/gonzo/internal/store"
)

// scopedMethods are the exported methods of Repo that take a context and honour the ownership
// scope of it (GONZBD-241): they filter by owner, or check that the job is visible first.
// exemptMethods are the ones that do not, each with the reason. A method in neither list fails
// TestRepoMethodsDeclareScope, so a new method cannot skip the filter silently.
var scopedMethods = []string{
	"ByArchiveKey", "Bulk", "DebridSource", "Cancel", "Count", "CountFinished", "Create", "CreateFetching", "DeleteHistory",
	"DuplicateCandidates", "DuplicateOf", "Duplicates", "Fail", "FailReason", "FailWith", "FindDuplicate", "Get", "HTTPSource", "RemoteSource",
	"History", "HistoryBatch", "HistoryDetails", "HistoryTargets", "HistoryVersion", "Hold", "HoldOf", "HoldReleased", "List",
	"ListHistory", "Move", "NZB", "NZBReader", "Note", "OutputFiles", "OutputPath", "Owners", "Kinds", "LeftFailed", "Origin", "Pause", "PausedUntil", "QueueOrder",
	"ConvertDebridToTorrent", "QueueTotals", "QueueTotalsByKind", "Resume", "Route", "Seed", "Seeds", "SetPausedUntil", "SetPriority", "SetTorrentSequential", "SetTorrentFiles", "SetTorrentLimits", "SetTorrentTrackers", "TorrentSource", "Summary", "StartTorbox", "SubmitBatch", "TorboxRoute", "Transition", "TransitionLazy", "Update", "WasRetried",
	"RowSources",
}

var exemptMethods = map[string]string{
	"PauseProtocols":          "the switch of a protocol (GONZBD-308) is the system's: it pauses the jobs of every owner",
	"ResumeProtocols":         "see PauseProtocols",
	"PauseProtocolRuns":       "the pause of a protocol (GONZBD-311) is the system's: it pauses the jobs of every owner",
	"ResumeProtocolRuns":      "see PauseProtocolRuns",
	"ArchiveBefore":           "retention, run by the system",
	"ArchiveRefusal":          "keyed by an archive entry's hash, not by a job",
	"CompleteFetch":           "completes the job CreateFetching just made, from the fetch of the same submission",
	"CompleteFetchTo":         "see CompleteFetch",
	"CompleteFetchWith":       "see CompleteFetch",
	"CompleteFetchAsHTTP":     "see CompleteFetch: it turns the job CreateFetching just made into a web file download",
	"StartSeed":               "written by the seeding manager for the torrent job it publishes",
	"EndSeed":                 "see StartSeed",
	"SetSeedUploaded":         "see StartSeed",
	"SetSeedPaused":           "see StartSeed",
	"AddSeedSeconds":          "see StartSeed",
	"IsSeeding":               "read by start-up reconciliation of the system",
	"SetBytes":                "written by the downloader of the job, which knows its size",
	"SetTorrentMeta":          "written by the torrent downloader for the job it runs, once the metadata is known",
	"SetTorrentSelected":      "written by the torrent downloader for the job it runs, when the unwanted-extension rules narrowed its files",
	"DebridCleanups":          "the debrid cleaner of the system deletes the items of finished and cancelled jobs",
	"MarkDebridRemoteDeleted": "see DebridCleanups",
	"SetDebridFileIdx":        "written by the engine for the debrid job it runs",
	"SetDebridFileURL":        "see SetDebridFileIdx",
	"SetDebridFiles":          "see SetDebridFileIdx",
	"SetDebridProgress":       "see SetDebridFileIdx",
	"SetDebridRemote":         "see SetDebridFileIdx",
	"TorboxCleanups":          "the TorBox Usenet cleaner of the system deletes the items of finished and cancelled jobs",
	"MarkTorboxRemoteDeleted": "see TorboxCleanups",
	"SetTorboxFileIdx":        "written by the engine for the NZB job it runs through TorBox",
	"SetTorboxFiles":          "see SetTorboxFileIdx",
	"SetTorboxProgress":       "see SetTorboxFileIdx",
	"SetTorboxRemote":         "see SetTorboxFileIdx",
	"SetDebridAccount":        "see SetDebridFileIdx: the engine moves the job it runs to the next account of its group",
	"DebridSlotsInUse":        "an account's slots count the jobs of every user: the accounts are the admin's and shared",
	"OwnerOf":                 "the ownership lookup itself, for the event stream and push",
	"Prune":                   "retention, run by the system",
	"ReassignCategory":        "renaming a category is an admin call",
	"RecordArchiveRefusals":   "written by intake for the refusals of one upload",
	"RecordClient":            "written by the SABnzbd API for the jobs it just added",
	"RecordMissing":           "written by the engine",
	"ReleaseOwner":            "run when an admin deletes a user",
	"ResumeDue":               "the timer of the system: it unscopes its context",
	"Visible":                 "the visibility check itself",
}

func TestRepoMethodsDeclareScope(t *testing.T) {
	// Fails when Repo gains an exported method taking a context that is neither listed as
	// scoped nor as exempt: its author must decide how it treats another owner's jobs.
	ctxType := reflect.TypeOf((*context.Context)(nil)).Elem()
	typ := reflect.TypeOf(&Repo{})
	var found []string
	for i := range typ.NumMethod() {
		m := typ.Method(i)
		if m.Type.NumIn() > 1 && m.Type.In(1) == ctxType {
			found = append(found, m.Name)
		}
	}
	for _, name := range found {
		_, exempt := exemptMethods[name]
		if !slices.Contains(scopedMethods, name) && !exempt {
			t.Errorf("Repo.%s takes a context but is in neither scopedMethods nor exemptMethods of scope_test.go: does it honour the ownership scope?", name)
		}
	}
	for _, name := range scopedMethods {
		if !slices.Contains(found, name) {
			t.Errorf("scopedMethods lists %s, which is not an exported Repo method taking a context", name)
		}
	}
	for name, why := range exemptMethods {
		if !slices.Contains(found, name) {
			t.Errorf("exemptMethods lists %s (%s), which is not an exported Repo method taking a context", name, why)
		}
	}
}

func scopeRepo(t *testing.T) *Repo {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewRepo(st)
}

func ownedBy(id int64, scoped bool) context.Context {
	return owner.With(context.Background(), owner.Actor{ID: id, Scoped: scoped})
}

func add(t *testing.T, r *Repo, by int64, name string) Job {
	t.Helper()
	js, err := r.SubmitBatch(ownedBy(by, false), []NewJob{{Name: name, Bytes: 100, NZB: []byte("<nzb/>")}})
	if err != nil {
		t.Fatal(err)
	}
	return js[0]
}

func TestUserSeesOnlyOwnJobsInStore(t *testing.T) {
	// Fails when a scoped actor can read, list, count, change or order a job another owner has.
	r := scopeRepo(t)
	a1, a2 := add(t, r, 7, "alpha one"), add(t, r, 7, "alpha two")
	b1 := add(t, r, 8, "beta one")
	sys := add(t, r, owner.System, "system one")
	if a1.OwnerID != 7 || sys.OwnerID != 0 {
		t.Fatalf("owners = %d, %d", a1.OwnerID, sys.OwnerID)
	}
	u := ownedBy(7, true)

	if js, err := r.List(u, ListFilter{}); err != nil || len(js) != 2 {
		t.Fatalf("a scoped list = %d jobs, %v; want its own 2", len(js), err)
	}
	if n, _ := r.Count(u, ListFilter{}); n != 2 {
		t.Fatalf("scoped count = %d, want 2", n)
	}
	// An owner filter of the caller cannot widen the scope.
	other := int64(8)
	if js, _ := r.List(u, ListFilter{Owner: &other}); len(js) != 2 || js[0].OwnerID != 7 {
		t.Fatalf("a scoped actor listed owner 8's jobs: %v", js)
	}
	if js, _ := r.List(context.Background(), ListFilter{}); len(js) != 4 {
		t.Fatalf("an unscoped list = %d jobs, want 4", len(js))
	}
	if js, _ := r.List(context.Background(), ListFilter{Owner: &other}); len(js) != 1 || js[0].ID != b1.ID {
		t.Fatalf("an admin's owner filter = %v", js)
	}
	for name, err := range map[string]error{
		"Get":         second(r.Get(u, b1.ID)),
		"Pause":       r.Pause(u, b1.ID),
		"Cancel":      r.Cancel(u, sys.ID),
		"SetPriority": r.SetPriority(u, b1.ID, 2),
		"Move":        r.Move(u, b1.ID, 0),
		"History":     second(r.History(u, b1.ID)),
		"Update":      r.Update(u, b1.ID, Update{Name: ptr("x")}),
		"NZB":         second(r.NZB(u, b1.ID)),
	} {
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("%s on another owner's job = %v, want ErrNotFound", name, err)
		}
	}
	if err := r.Pause(u, a1.ID); err != nil {
		t.Fatalf("pausing its own job: %v", err)
	}
	if got, _ := r.Get(context.Background(), b1.ID); got.State != Queued || got.Priority != 0 || got.Name != "beta one" {
		t.Fatalf("another owner's job changed: %+v", got)
	}
	res, err := r.Bulk(u, []string{a2.ID, b1.ID}, BulkOp{Action: BulkCancel})
	if err != nil || !res[0].OK || res[1].OK || res[1].Reason != BulkNotFound {
		t.Fatalf("bulk = %+v, %v: want own cancelled and the other not found", res, err)
	}
	if n, err := r.DeleteHistory(u, []string{a2.ID, b1.ID}); err != nil || n != 1 {
		t.Fatalf("a scoped history delete removed %d, %v; want its own 1", n, err)
	}
}

func second[T any](_ T, err error) error { return err }

func ptr[T any](v T) *T { return &v }

func TestScopedReorderLeavesOthersInPlace(t *testing.T) {
	// Fails when a scoped actor's move changes the place of another owner's job or jumps ahead of it.
	r := scopeRepo(t)
	ids := map[string]string{}
	var order []string
	for _, spec := range []struct {
		name string
		by   int64
	}{{"b1", 8}, {"a1", 7}, {"b2", 8}, {"a2", 7}, {"a3", 7}, {"b3", 8}} {
		j := add(t, r, spec.by, spec.name)
		ids[spec.name] = j.ID
		order = append(order, spec.name)
	}
	u := ownedBy(7, true)
	names := func() []string {
		q, err := r.QueueOrder(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, id := range q {
			for n, v := range ids {
				if v == id {
					out = append(out, n)
				}
			}
		}
		return out
	}
	if got := names(); !slices.Equal(got, order) {
		t.Fatalf("queue = %v", got)
	}
	own, _ := r.QueueOrder(u)
	if len(own) != 3 {
		t.Fatalf("a scoped queue order has %d jobs, want 3", len(own))
	}
	if err := r.Move(u, ids["a3"], 0); err != nil {
		t.Fatal(err)
	}
	// a3 takes the place of a1, the first of its own; the b jobs keep their places.
	if got, want := strings.Join(names(), " "), "b1 a3 b2 a1 a2 b3"; got != want {
		t.Fatalf("after Move: %s, want %s", got, want)
	}
	if _, err := r.Bulk(u, []string{ids["a1"]}, BulkOp{Action: BulkMoveTop}); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(names(), " "), "b1 a1 b2 a3 a2 b3"; got != want {
		t.Fatalf("after bulk move to top: %s, want %s", got, want)
	}
}

func TestKindsHonourTheScope(t *testing.T) {
	// Fails when the protocols a user is offered include a kind only another owner's jobs have
	// (GONZBD-275), or when the kinds of every owner are not listed in the order of AllKinds.
	r := scopeRepo(t)
	if _, err := r.Create(ownedBy(7, false), NewJob{Name: "mine", Bytes: 1, Kind: KindHTTP}); err != nil {
		t.Fatal(err)
	}
	for _, k := range []Kind{KindTorrent, KindNZB} {
		if _, err := r.Create(ownedBy(8, false), NewJob{Name: "theirs " + string(k), Bytes: 1, Kind: k}); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := r.Kinds(ownedBy(7, true)); err != nil || len(got) != 1 || got[0] != KindHTTP {
		t.Errorf("a scoped actor's kinds = %v, %v; want [http]", got, err)
	}
	if got, _ := r.Kinds(context.Background()); len(got) != 3 || got[0] != KindNZB || got[1] != KindHTTP || got[2] != KindTorrent {
		t.Errorf("every kind = %v, want [nzb http torrent]", got)
	}
}
