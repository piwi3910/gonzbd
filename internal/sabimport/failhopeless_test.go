package sabimport

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// TestImportFailHopeless: SABnzbd's misc switch fail_hopeless_jobs (on by
// default) maps to gonzbd's setting of the same name.
// Fails if: a file without it changes the setting, a 0 does not turn it off
// and show in the preview, or a rollback leaves the imported value.
func TestImportFailHopeless(t *testing.T) {
	ctx := context.Background()
	ini := func(v string) []byte {
		out := "[misc]\n"
		if v != "" {
			out += "fail_hopeless_jobs = " + v + "\n"
		}
		return []byte(out + "[servers]\n")
	}
	on := func(t *testing.T, set *settings.Store) bool {
		t.Helper()
		v, err := set.FailHopelessJobs(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	st, dir := openStore(t)
	set := settings.New(st)
	im := newImporter(t, st, dir, nil)

	token, pv, err := im.Preview(ctx, ini(""))
	if err != nil {
		t.Fatal(err)
	}
	if pv.FailHopeless != nil {
		t.Fatalf("planned without the key: %+v", pv.FailHopeless)
	}
	if _, err := im.Apply(ctx, token, Choices{}); err != nil {
		t.Fatal(err)
	}
	if !on(t, set) {
		t.Fatal("a file without fail_hopeless_jobs turned the setting off")
	}

	token, pv, err = im.Preview(ctx, ini("0"))
	if err != nil {
		t.Fatal(err)
	}
	if pv.FailHopeless == nil || pv.FailHopeless.Enabled || !pv.FailHopeless.Current {
		t.Fatalf("preview = %+v", pv.FailHopeless)
	}
	it, ok := itemOf(pv, AreaOther, "", "fail_hopeless_jobs")
	if !ok || it.Status != StatusChanged || it.Target != "fail_hopeless_jobs" {
		t.Fatalf("preview item = %+v (%v)", it, ok)
	}
	res, err := im.Apply(ctx, token, Choices{})
	if err != nil {
		t.Fatal(err)
	}
	if res.FailHopeless == nil || on(t, set) {
		t.Fatalf("applied = %+v, on = %v", res.FailHopeless, on(t, set))
	}
	if _, err := im.Rollback(ctx, res.ImportID); err != nil {
		t.Fatal(err)
	}
	if !on(t, set) {
		t.Fatal("a rollback left the setting off")
	}

	_, pv, err = im.Preview(ctx, ini("1"))
	if err != nil {
		t.Fatal(err)
	}
	if it, ok := itemOf(pv, AreaOther, "", "fail_hopeless_jobs"); !ok || it.Status != StatusSupported {
		t.Fatalf("item of 1 = %+v (%v)", it, ok)
	}
}
