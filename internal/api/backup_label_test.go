package api

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/backup"
)

func labelEnv(t *testing.T) *env {
	t.Helper()
	e, _, _ := newPanesEnv(t, nil)
	dir := filepath.Join(t.TempDir(), "backups")
	svc, err := backup.NewService(backup.ServiceOptions{Store: e.st, Dir: dir, TempDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	e.api.backups = svc
	return e
}

type labelled struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

// TestBackupLabel covers GONZBD-341.2 (the label is kept).
// Fails if the label is dropped on the way to the archive, is not shown in
// the list, an unlabelled backup gains one, or a labelled backup stops being
// kind manual.
func TestBackupLabel(t *testing.T) {
	e := labelEnv(t)
	var made labelled
	e.json(t, "POST", "/api/v1/backups", `{"label":"before-0_23"}`, 201, &made)
	if made.Label != "before-0_23" || made.Kind != "manual" {
		t.Fatalf("created = %+v, want label before-0_23, kind manual", made)
	}
	var plain labelled
	e.json(t, "POST", "/api/v1/backups", "", 201, &plain)
	if plain.Label != "" || plain.Kind != "manual" {
		t.Fatalf("unlabelled = %+v", plain)
	}
	var list struct {
		Backups []labelled `json:"backups"`
	}
	e.json(t, "GET", "/api/v1/backups", "", 200, &list)
	found := false
	for _, b := range list.Backups {
		if b.Name == made.Name {
			found = b.Label == "before-0_23" && b.Kind == "manual"
		} else if b.Name == plain.Name && b.Label != "" {
			t.Errorf("the unlabelled backup lists label %q", b.Label)
		}
	}
	if !found {
		t.Fatalf("the list does not show the label: %+v", list.Backups)
	}
}

// TestBackupLabelValidated covers GONZBD-341.2 (the limits).
// Fails if a label of 41 characters, with a space, a dot, a slash or a
// non-ASCII letter is accepted, or the error does not name the field.
func TestBackupLabelValidated(t *testing.T) {
	e := labelEnv(t)
	e.json(t, "POST", "/api/v1/backups", `{"label":"`+strings.Repeat("a", 40)+`"}`, 201, nil)
	for _, l := range []string{strings.Repeat("a", 41), "has space", "dot.dot", "../x", "café", "a/b"} {
		w := e.do("POST", "/api/v1/backups", strings.NewReader(`{"label":"`+l+`"}`), "application/json")
		if w.Code != 400 || !strings.Contains(w.Body.String(), `"label"`) {
			t.Errorf("label %q = %d %s, want 400 naming label", l, w.Code, w.Body)
		}
	}
	items, _ := e.api.backups.List()
	if len(items) != 1 {
		t.Errorf("%d backups stored, want only the valid one", len(items))
	}
}
