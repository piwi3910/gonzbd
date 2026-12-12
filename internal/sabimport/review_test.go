package sabimport

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/servers"
)

// TestImportPerItemChoices: GONZBD-137. The preview says per item whether it
// is new, a duplicate of something here or a change, why a setting is not
// imported and how to map the old folders; the apply takes a choice per item
// (skip, replace, add a second one) and a path map, makes a backup first, and
// stays configuration only.
// Fails if a status is wrong, an unsupported setting has no reason, an
// action is ignored or applied to the wrong item, the path map is not used,
// a bad choice changes anything, or an import runs without its backup.
func TestImportPerItemChoices(t *testing.T) {
	ctx := context.Background()
	st, dir := openStore(t)
	seed(t, st)
	var backupAt string
	backups := 0
	var backupFails bool
	im := newImporter(t, st, dir, func(o *Options) {
		o.BackupFirst = func(context.Context) (string, error) {
			backups++
			backupAt = dump(t, st)
			if backupFails {
				return "", errors.New("disk full")
			}
			return "pre-import-test.tar.gz", nil
		}
	})
	complete := filepath.Join(dir, "complete")

	token, pv, err := im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	// ---- statuses ----
	srv := map[string]ServerPlan{}
	for _, s := range pv.Servers {
		srv[s.Name] = s
	}
	tls := srv["Primary TLS"]
	if tls.Status != ItemChanges || tls.ExistingName != "Existing primary" || len(tls.Changes) == 0 || !tls.Duplicate {
		t.Errorf("Primary TLS = %+v, want a duplicate of the existing server with changes", tls)
	}
	joined := strings.Join(tls.Changes, "; ")
	if !strings.Contains(joined, "connections 5 to 30") || !strings.Contains(joined, "name Existing primary to Primary TLS") {
		t.Errorf("changes = %q", joined)
	}
	if s := srv["Primary plain"]; s.Status != ItemNew || s.Duplicate || len(s.Changes) != 0 {
		t.Errorf("Primary plain = %+v, want new", s)
	}
	cat := map[string]CategoryPlan{}
	for _, c := range pv.Categories {
		cat[c.Name] = c
	}
	if c := cat["tv"]; c.Status != ItemChanges || c.ExistingName != "tv" || !strings.Contains(strings.Join(c.Changes, ";"), "post-processing Repair only to Repair, extract, delete") {
		t.Errorf("tv = %+v", c)
	}
	if c := cat["movies"]; c.Status != ItemNew {
		t.Errorf("movies = %+v", c)
	}
	for _, k := range pv.APIKeys {
		if k.Status != ItemChanges { // both keys differ from the seeded ones
			t.Errorf("key %s status %q", k.Scope, k.Status)
		}
	}
	// ---- reasons for what is not imported ----
	groups := map[string]UnsupportedGroup{}
	for _, g := range pv.UnsupportedGroups {
		if g.Reason == "" || g.Label == "" {
			t.Errorf("group without a reason: %+v", g)
		}
		groups[g.Label] = g
	}
	for label, minCount := range map[string]int{"Post-processing scripts": 3, "RSS feeds": 1, "Notification services": 1} {
		if g, ok := groups[label]; !ok || g.Count < minCount {
			t.Errorf("group %q = %+v", label, g)
		}
	}
	if _, ok := groups["Queue and history"]; !ok {
		t.Error("the queue and history are never migrated and must be listed")
	}
	for _, it := range pv.Items {
		if it.Status == StatusUnsupported && it.Reason == "" {
			t.Errorf("unsupported item without a reason: %+v", it)
		}
	}
	// ---- path suggestions ----
	sug := map[string]PathSuggestion{}
	for _, s := range pv.PathSuggestions {
		sug[s.Role+":"+s.Name] = s
	}
	if s := sug["complete:"]; s.From != "/mnt/old/Downloads/complete" || s.Suggested != complete {
		t.Errorf("complete suggestion = %+v", s)
	}
	if s := sug["incomplete:"]; s.From != "/mnt/old/Downloads/incomplete" || s.Suggested != filepath.Join(dir, "incomplete") {
		t.Errorf("incomplete suggestion = %+v", s)
	}
	if s := sug["watch:"]; s.From != "/mnt/old/watch" || s.Suggested != "" || s.Reason == "" {
		t.Errorf("watch suggestion = %+v", s)
	}
	if s := sug["category:music"]; s.From != "/mnt/other/music" {
		t.Errorf("music suggestion = %+v", s)
	}

	// ---- choices that are refused change nothing ----
	before := dump(t, st)
	for _, bad := range []Choices{
		{Actions: map[string]string{"server:nope": ActionSkip}},
		{Actions: map[string]string{"category:nope": ActionReplace}},
		{Actions: map[string]string{"server:news.primary.example.com": "merge"}},
		{Actions: map[string]string{"widget:x": ActionSkip}},
		{PathMap: []PathMapping{{From: "", To: "/x"}}},
		{PathMap: []PathMapping{{From: "/mnt/other", To: "relative"}}},
		{PathMap: []PathMapping{{From: "/mnt/other", To: "/downloads/../etc"}}},
		{Actions: map[string]string{"server:" + srvKey(t, pv, "Broken credential"): ActionReplace}}, // cannot be imported
	} {
		if _, err := im.Apply(ctx, token, bad); !errors.Is(err, ErrBadChoice) {
			t.Errorf("Apply(%+v) = %v, want ErrBadChoice", bad, err)
		}
	}
	if dump(t, st) != before || backups != 0 {
		t.Fatalf("a refused choice changed the database or made a backup (%d)", backups)
	}

	// ---- the backup comes first and can stop the import ----
	backupFails = true
	if _, err := im.Apply(ctx, token, Choices{}); err == nil || !strings.Contains(err.Error(), "nothing was imported") {
		t.Fatalf("a failed backup must stop the import: %v", err)
	}
	if dump(t, st) != before {
		t.Fatal("the import went on without its backup")
	}
	backupFails, backups = false, 0

	// ---- apply with choices ----
	choices := Choices{
		Actions: map[string]string{
			"server:" + srvKey(t, pv, "Primary TLS"):  ActionAddSecond,
			"server:" + srvKey(t, pv, "Block backup"): ActionSkip,
			"category:tv":     ActionSkip,
			"category:movies": ActionAddSecond,
			"category:music":  ActionReplace,
		},
		PathMap: []PathMapping{{From: "/mnt/other", To: complete + "/other"}},
	}
	res, err := im.Apply(ctx, token, choices)
	if err != nil {
		t.Fatal(err)
	}
	if backups != 1 || res.Backup != "pre-import-test.tar.gz" || backupAt != before {
		t.Errorf("backup: called %d times, name %q, state at the time equal to before: %v", backups, res.Backup, backupAt == before)
	}
	list, _ := servers.NewRepo(st).List(ctx)
	byName := map[string][]servers.Server{}
	for _, s := range list {
		byName[s.Name] = append(byName[s.Name], s)
	}
	if ex := byName["Existing primary"]; len(ex) != 1 || ex[0].MaxConns != 5 {
		t.Errorf("add_second must leave the existing server alone: %+v", ex)
	}
	if n := byName["Primary TLS"]; len(n) != 1 || n[0].MaxConns != 30 || n[0].Host != "news.primary.example.com" {
		t.Errorf("the second server was not added: %+v", n)
	}
	if _, ok := byName["Block backup"]; ok {
		t.Error("a skipped server was imported")
	}
	if _, ok := byName["Primary plain"]; !ok {
		t.Error("the new server Primary plain follows the default selection and was not imported")
	}
	cr := categories.NewRepo(st)
	if c, _ := cr.Get(ctx, "tv"); c.Dir != "old-tv" || c.PostProcess != categories.PPRepair {
		t.Errorf("a skipped category was changed: %+v", c)
	}
	if c, err := cr.Get(ctx, "movies"); err != nil || c.Dir != "movies" {
		t.Errorf("movies: %+v %v", c, err)
	}
	if c, err := cr.Get(ctx, "music"); err != nil || c.Dir != "other/music" {
		t.Errorf("music folder = %+v, want the path map applied and made relative to the complete folder (%v)", c, err)
	}
	applied := map[string]AppliedItem{}
	for _, a := range res.Categories {
		applied[a.Name] = a
	}
	if a := applied["tv"]; a.Action != "skipped" {
		t.Errorf("tv: %+v", a)
	}
	for _, a := range res.Servers {
		if a.Name == "Primary TLS" && (a.Action != "created" || a.Reason == "") {
			t.Errorf("second server: %+v", a)
		}
	}
	if len(res.PathChecks) == 0 {
		t.Error("the folders were not checked")
	}
	// Still configuration only: no jobs, no history, nothing run.
	var jobs int
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM jobs`).Scan(&jobs); err != nil || jobs != 0 {
		t.Errorf("jobs = %d %v", jobs, err)
	}

	// ---- replace and a second category ----
	token2, _, err := im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	res, err = im.Apply(ctx, token2, Choices{
		Actions: map[string]string{
			"server:" + srvKey(t, pv, "Primary TLS"): ActionReplace,
			"category:tv":                            ActionAddSecond,
		},
		Servers: []string{}, Categories: []string{}, // the actions win over the lists
	})
	if err != nil {
		t.Fatal(err)
	}
	list, _ = servers.NewRepo(st).List(ctx)
	maxConns := map[string]int{}
	for _, s := range list {
		maxConns[s.Name] = s.MaxConns
	}
	// replace overwrote the first server that matches host, port and user.
	if maxConns["Primary TLS"] != 30 {
		t.Errorf("servers = %v", maxConns)
	}
	if c, err := cr.Get(ctx, "tv (2)"); err != nil || c.Dir != "tv" {
		t.Errorf("the second tv category: %+v %v", c, err)
	}
	if c, _ := cr.Get(ctx, "tv"); c.Dir != "old-tv" {
		t.Errorf("tv was changed: %+v", c)
	}
	if backups != 2 {
		t.Errorf("a backup is made before every apply, got %d", backups)
	}
	for _, a := range res.Categories {
		if a.Name == "music" && a.Action != "skipped" {
			t.Errorf("music was not chosen the second time: %+v", a)
		}
	}
	// A second add_second of the same category gets the next free name.
	token3, _, err := im.Preview(ctx, fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := im.Apply(ctx, token3, Choices{Actions: map[string]string{"category:tv": ActionAddSecond}, Servers: []string{}, Categories: []string{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := cr.Get(ctx, "tv (3)"); err != nil {
		t.Errorf("tv (3): %v", err)
	}
}

func srvKey(t *testing.T, pv Preview, name string) string {
	t.Helper()
	for _, s := range pv.Servers {
		if s.Name == name {
			return s.Key
		}
	}
	t.Fatalf("no server %q", name)
	return ""
}
