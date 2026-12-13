package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/servers"
)

type backupSettingsJSON struct {
	NightlyAt      string `json:"nightly_at"`
	KeepDays       int    `json:"keep_days"`
	Folder         string `json:"folder"`
	DefaultFolder  string `json:"default_folder"`
	IncludeSecrets bool   `json:"include_secrets"`
}

// TestBackupFolderSetting: the backup folder and the include-secrets switch
// are stored settings. The folder is validated (absolute, writable, not
// inside the incomplete or complete folder) before it is stored, a refused
// folder changes nothing, an empty value goes back to the default, and a new
// backup lands in the chosen folder. Secrets are off by default and a backup
// with them needs a passphrase that is not stored anywhere.
// Fails if a folder inside the downloads is accepted, a refused folder is
// stored or switched to, the default cannot be restored, secrets are on by
// default, or a secrets backup is made without a passphrase.
func TestBackupFolderSetting(t *testing.T) {
	ctx := context.Background()
	e, inc, comp := newPanesEnv(t, nil)
	def := filepath.Join(t.TempDir(), "backups")
	svc, err := backup.NewService(backup.ServiceOptions{
		Store: e.st, Dir: def, DefaultDir: def, TempDir: t.TempDir(),
		Protected: func() []string { return []string{inc, comp} },
	})
	if err != nil {
		t.Fatal(err)
	}
	e.api.backups = svc

	var b backupSettingsJSON
	e.json(t, "GET", "/api/v1/settings/backup", "", 200, &b)
	if b.Folder != def || b.DefaultFolder != def || b.IncludeSecrets {
		t.Fatalf("defaults: %+v (secrets must be off)", b)
	}

	// Refused folders: field error on "folder", nothing stored, nothing moved.
	for name, dir := range map[string]string{
		"relative":          "backups/here",
		"inside incomplete": filepath.Join(inc, "backups"),
		"inside complete":   filepath.Join(comp, "deep", "backups"),
		"is complete":       comp,
	} {
		var eb struct{ Error, Detail, Field string }
		e.json(t, "PUT", "/api/v1/settings/backup", `{"folder":"`+dir+`"}`, 400, &eb)
		if eb.Field != "folder" || eb.Detail == "" {
			t.Errorf("%s: error body %+v", name, eb)
		}
	}
	if cur, _ := e.set.BackupSchedule(ctx); cur.Folder != "" || svc.Dir() != def {
		t.Fatalf("a refused folder was stored (%q) or used (%s)", cur.Folder, svc.Dir())
	}
	// A file is not a folder.
	file := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/settings/backup", `{"folder":"`+filepath.Join(file, "sub")+`"}`, 400, nil)

	// A good folder is stored, created and used.
	chosen := filepath.Join(t.TempDir(), "elsewhere", "backups")
	e.json(t, "PUT", "/api/v1/settings/backup", `{"folder":"`+chosen+`"}`, 200, &b)
	if b.Folder != chosen || b.DefaultFolder != def {
		t.Fatalf("after setting the folder: %+v", b)
	}
	if cur, _ := e.set.BackupSchedule(ctx); cur.Folder != chosen {
		t.Fatalf("stored folder = %q", cur.Folder)
	}
	var made struct{ Name, Secrets string }
	e.json(t, "POST", "/api/v1/backups", "", 201, &made)
	if _, err := os.Stat(filepath.Join(chosen, made.Name)); err != nil || made.Secrets != "none" {
		t.Fatalf("the backup is not in the chosen folder, or holds secrets: %v %+v", err, made)
	}
	// Other fields of the same PUT leave the folder alone.
	e.json(t, "PUT", "/api/v1/settings/backup", `{"keep_days":7}`, 200, &b)
	if b.Folder != chosen {
		t.Fatalf("an unrelated PUT changed the folder: %+v", b)
	}

	// Include secrets: needs a passphrase, which is used and not kept.
	e.json(t, "PUT", "/api/v1/settings/backup", `{"include_secrets":true}`, 200, &b)
	if !b.IncludeSecrets {
		t.Fatalf("include_secrets not stored: %+v", b)
	}
	var eb struct{ Field string }
	e.json(t, "POST", "/api/v1/backups", "", 400, &eb)
	if eb.Field != "passphrase" {
		t.Fatalf("a secrets backup without a passphrase: %+v", eb)
	}
	e.json(t, "POST", "/api/v1/backups", `{"passphrase":"short"}`, 400, nil)
	if _, err := servers.NewRepo(e.st).Create(ctx, servers.Server{Name: "Alpha", Host: "news.example.invalid", Port: 563, Username: "u", Password: "FAKE-SERVER-PASSWORD-0001", MaxConns: 5, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	e.json(t, "POST", "/api/v1/backups", `{"passphrase":"fake api passphrase"}`, 201, &made)
	if made.Secrets != "encrypted" {
		t.Fatalf("secrets backup: %+v", made)
	}
	// An explicit false overrides the stored switch.
	e.json(t, "POST", "/api/v1/backups", `{"include_secrets":false}`, 201, &made)
	if made.Secrets != "none" {
		t.Fatalf("include_secrets=false: %+v", made)
	}
	// The passphrase is in no setting.
	var n int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM settings WHERE value LIKE '%fake api passphrase%'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the passphrase was stored in settings (%d, %v)", n, err)
	}
	// A wrong passphrase on restore is a field error and changes nothing.
	var list struct{ Backups []backupItem }
	e.json(t, "GET", "/api/v1/backups", "", 200, &list)
	var enc string
	for _, it := range list.Backups {
		if strings.HasPrefix(it.Name, "backup-") {
			if m, err := backup.ReadManifest(filepath.Join(chosen, it.Name)); err == nil && m.Secrets != nil {
				enc = it.Name
			}
		}
	}
	if enc == "" {
		t.Fatal("no encrypted backup listed")
	}
	var wb struct{ Error, Field string }
	e.json(t, "POST", "/api/v1/backups/"+enc+"/restore", `{"dry_run":false,"passphrase":"fake WRONG passphrase"}`, 400, &wb)
	if wb.Field != "passphrase" || !strings.Contains(wb.Error, "passphrase") {
		t.Fatalf("wrong passphrase: %+v", wb)
	}

	// Empty goes back to the default.
	e.json(t, "PUT", "/api/v1/settings/backup", `{"folder":""}`, 200, &b)
	if b.Folder != def {
		t.Fatalf("reset: %+v", b)
	}
}
