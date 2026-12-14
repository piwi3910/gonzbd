package sabimport

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// TestImportDisableArchive: SABnzbd's misc switch disable_archive (off by
// default) maps to gonzbd's history_keep_deleted, its inverse.
// Fails if a set switch does not turn keeping deleted jobs off and show in the
// preview, if a file without it changes the setting, if disable_archive = 0
// does not turn it on again, or if a rollback leaves the imported value.
func TestImportDisableArchive(t *testing.T) {
	ctx := context.Background()
	ini := func(v string) []byte {
		out := "[misc]\n"
		if v != "" {
			out += "disable_archive = " + v + "\n"
		}
		return []byte(out + "[servers]\n")
	}
	keep := func(t *testing.T, set *settings.Store) bool {
		t.Helper()
		v, err := set.HistoryKeepDeleted(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	st, dir := openStore(t)
	set := settings.New(st)
	im := newImporter(t, st, dir, nil)

	// No switch in the file: nothing is planned and the default stays.
	token, pv, err := im.Preview(ctx, ini(""))
	if err != nil {
		t.Fatal(err)
	}
	if pv.HistoryArchive != nil {
		t.Fatalf("planned without the key: %+v", pv.HistoryArchive)
	}
	if _, err := im.Apply(ctx, token, Choices{}); err != nil {
		t.Fatal(err)
	}
	if !keep(t, set) {
		t.Fatal("a file without disable_archive turned keeping deleted jobs off")
	}

	// disable_archive = 1: deleted jobs are no longer kept.
	token, pv, err = im.Preview(ctx, ini("1"))
	if err != nil {
		t.Fatal(err)
	}
	if pv.HistoryArchive == nil || pv.HistoryArchive.KeepDeleted || !pv.HistoryArchive.Current {
		t.Fatalf("preview = %+v", pv.HistoryArchive)
	}
	it, ok := itemOf(pv, AreaOther, "", "disable_archive")
	if !ok || it.Status != StatusChanged || it.Target != "history_keep_deleted" {
		t.Fatalf("preview item = %+v (%v)", it, ok)
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	if res.HistoryArchive == nil || keep(t, set) {
		t.Fatalf("applied = %+v, keep = %v", res.HistoryArchive, keep(t, set))
	}
	if _, err := im.Rollback(ctx, res.ImportID); err != nil {
		t.Fatal(err)
	}
	if !keep(t, set) {
		t.Fatal("a rollback left keeping deleted jobs off")
	}

	// disable_archive = 0 is the default: same as here, nothing to change.
	_, pv, err = im.Preview(ctx, ini("0"))
	if err != nil {
		t.Fatal(err)
	}
	if pv.HistoryArchive == nil || !pv.HistoryArchive.KeepDeleted {
		t.Fatalf("preview of 0 = %+v", pv.HistoryArchive)
	}
	if it, ok := itemOf(pv, AreaOther, "", "disable_archive"); !ok || it.Status != StatusSupported {
		t.Fatalf("item of 0 = %+v (%v)", it, ok)
	}
}
