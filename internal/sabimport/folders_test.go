package sabimport

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/storage"
)

func appliedFolder(res ApplyResult, role string) (AppliedItem, bool) {
	for _, it := range res.Folders {
		if it.Name == role {
			return it, true
		}
	}
	return AppliedItem{}, false
}

// Fails if "Map paths" stops applying SABnzbd's download and complete folders
// as gonzbd's incomplete and complete folders, applies one that does not
// exist or nests in the other, moves running jobs, or if a rollback leaves the
// new folders in place.
func TestImportMapsFolders(t *testing.T) {
	st, dir := openStore(t)
	ctx := context.Background()
	folders := storage.NewFolders(storage.Settings{
		IncompleteDir: filepath.Join(dir, "incomplete"), CompleteDir: filepath.Join(dir, "complete"),
	})
	im := newImporter(t, st, dir, func(o *Options) { o.Folders = folders })
	oldInc, oldComp := folders.Incomplete(), folders.Complete()

	newInc, newComp := filepath.Join(dir, "mnt", "incoming"), filepath.Join(dir, "mnt", "done")
	for _, d := range []string{newInc, newComp} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	// A job that is running keeps its files in the old incomplete folder.
	if err := os.MkdirAll(filepath.Join(oldInc, "nzo_running"), 0o750); err != nil {
		t.Fatal(err)
	}

	token, pv, err := im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	var sawInc, sawComp bool
	for _, s := range pv.PathSuggestions {
		sawInc = sawInc || s.Role == RoleIncomplete
		sawComp = sawComp || s.Role == RoleComplete
	}
	if !sawInc || !sawComp {
		t.Fatalf("the preview does not offer to map both folders: %+v", pv.PathSuggestions)
	}
	for _, it := range pv.Items {
		if it.Area == AreaPath && it.Setting == "download_dir" && strings.Contains(it.Reason, "fixed at start-up") {
			t.Fatalf("the preview still says the folders cannot be applied: %q", it.Reason)
		}
	}

	// A mapping to a folder that does not exist is skipped, with the reason;
	// the rest of the import is not held up.
	res, err := im.Apply(ctx, token, Choices{PathMap: []PathMapping{
		{From: "/mnt/old/Downloads/incomplete", To: filepath.Join(dir, "mnt", "missing")},
		{From: "/mnt/old/Downloads/complete", To: oldInc + "/inside"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if it, ok := appliedFolder(res, RoleIncomplete); !ok || it.Action != "skipped" || !strings.Contains(it.Reason, "does not exist") {
		t.Fatalf("a missing folder: %+v", res.Folders)
	}
	if it, ok := appliedFolder(res, RoleComplete); !ok || it.Action != "skipped" {
		t.Fatalf("a nested folder: %+v", res.Folders)
	}
	if folders.Incomplete() != oldInc || folders.Complete() != oldComp {
		t.Fatal("a skipped mapping changed the folders")
	}

	// A good mapping applies, remembers the old folder and is stored.
	token, _, err = im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	res, err = im.Apply(ctx, token, Choices{PathMap: []PathMapping{
		{From: "/mnt/old/Downloads/incomplete", To: newInc},
		{From: "/mnt/old/Downloads/complete", To: newComp},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{RoleIncomplete, RoleComplete} {
		if it, ok := appliedFolder(res, role); !ok || it.Action != "updated" {
			t.Fatalf("%s: %+v", role, res.Folders)
		}
	}
	if folders.Incomplete() != newInc || folders.Complete() != newComp {
		t.Fatalf("folders now %q and %q", folders.Incomplete(), folders.Complete())
	}
	if p, _ := folders.JobDir("nzo_running"); !strings.HasSuffix(p, filepath.Join("incomplete", "nzo_running")) {
		t.Fatalf("a running job's files moved: %s", p)
	}
	if p, _ := folders.JobDir("nzo_new"); !strings.HasSuffix(p, filepath.Join("incoming", "nzo_new")) {
		t.Fatalf("a new job does not use the new folder: %s", p)
	}
	stored, ok, err := storage.Load(ctx, st.Read())
	if err != nil || !ok || stored.IncompleteDir != newInc || stored.CompleteDir != newComp || len(stored.PrevIncomplete) != 1 {
		t.Fatalf("stored %+v %v %v", stored, ok, err)
	}
	var sawChecks bool
	for _, c := range res.PathChecks {
		sawChecks = sawChecks || strings.Contains(c.Role, "running") && (c.Path == newInc || c.Path == newComp) && c.OK
	}
	if !sawChecks {
		t.Fatalf("the new folders were not checked: %+v", res.PathChecks)
	}

	// Rolling the import back puts the folders back.
	if _, err := im.Rollback(ctx, res.ImportID); err != nil {
		t.Fatal(err)
	}
	if folders.Incomplete() != oldInc || folders.Complete() != oldComp {
		t.Fatalf("after the rollback the folders are %q and %q", folders.Incomplete(), folders.Complete())
	}
	if _, ok, _ := storage.Load(ctx, st.Read()); ok {
		t.Fatal("the stored folders survived the rollback")
	}
}
