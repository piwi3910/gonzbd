package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/backup"
)

type destJSON struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Location string `json:"location"`
	Secrets  struct {
		Password  string `json:"password"`
		SecretKey string `json:"secret_key"`
	} `json:"secrets"`
	Last struct {
		Status string `json:"status"`
		File   string `json:"file"`
	} `json:"last"`
}

func destEnv(t *testing.T) (*env, *backup.Service, string) {
	t.Helper()
	e, inc, comp := newPanesEnv(t, nil)
	dir := filepath.Join(t.TempDir(), "backups")
	svc, err := backup.NewService(backup.ServiceOptions{
		Store: e.st, Dir: dir, DefaultDir: dir, TempDir: t.TempDir(),
		Protected: func() []string { return []string{inc, comp} },
	})
	if err != nil {
		t.Fatal(err)
	}
	dests := backup.NewDestinations(e.st)
	e.api.backups = svc
	e.api.destinations = dests
	e.api.uploader = backup.NewUploader(backup.UploaderOptions{Service: svc, Dests: dests})
	return e, svc, dir
}

// TestDestinationAPI: destinations are created, changed and removed through
// the API; a credential is never returned (a set one shows as the mask) and
// sending the mask back keeps the stored value; a folder destination may not
// be the local backup folder or hold downloads; SFTP needs its host key
// pinned first.
func TestDestinationAPI(t *testing.T) {
	const secret = "FAKE-API-S3-SECRET-KEY-0001" //nolint:gosec // obviously fake
	ctx := context.Background()
	e, _, localDir := destEnv(t)

	create := `{"name":"Cloud","kind":"s3","enabled":true,"keep_count":7,
		"config":{"endpoint":"s3.example.invalid","bucket":"bk","path_style":true,"access_key":"AKIAFAKE","path":"gonzbd"},
		"secrets":{"secret_key":"` + secret + `"}}`
	rec := e.do("POST", "/api/v1/backup-destinations", strings.NewReader(create), "application/json")
	if rec.Code != 201 || strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("create = %d: %s", rec.Code, rec.Body)
	}
	var made destJSON
	e.json(t, "GET", "/api/v1/backup-destinations", "", 200, nil)
	rec = e.do("GET", "/api/v1/backup-destinations", nil, "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), secret) || !strings.Contains(rec.Body.String(), backup.MaskedSecret) {
		t.Fatalf("list must mask the secret: %d %s", rec.Code, rec.Body)
	}
	var list struct {
		Destinations []destJSON `json:"destinations"`
	}
	e.json(t, "GET", "/api/v1/backup-destinations", "", 200, &list)
	if len(list.Destinations) != 1 {
		t.Fatalf("list = %+v", list)
	}
	made = list.Destinations[0]
	if made.Secrets.SecretKey != backup.MaskedSecret || made.Location != "s3://bk/gonzbd" {
		t.Errorf("dto = %+v", made)
	}

	// The mask sent back keeps the stored secret; a new value replaces it.
	upd := func(sk string) string {
		return `{"name":"Cloud","kind":"s3","enabled":true,"config":{"endpoint":"s3.example.invalid","bucket":"bk","path_style":true,"access_key":"AKIAFAKE"},"secrets":{"secret_key":"` + sk + `"}}`
	}
	e.json(t, "PUT", "/api/v1/backup-destinations/"+made.ID, upd(backup.MaskedSecret), 200, nil)
	if d, _ := e.api.destinations.Get(ctx, made.ID); d.Secrets.SecretKey != secret {
		t.Errorf("the mask replaced the stored secret: %q", d.Secrets.SecretKey)
	}
	e.json(t, "PUT", "/api/v1/backup-destinations/"+made.ID, upd("FAKE-NEW-SECRET"), 200, nil)
	if d, _ := e.api.destinations.Get(ctx, made.ID); d.Secrets.SecretKey != "FAKE-NEW-SECRET" {
		t.Errorf("a new secret was not stored: %q", d.Secrets.SecretKey)
	}
	e.json(t, "PUT", "/api/v1/backup-destinations/nope", upd("x"), 404, nil)

	// Refused settings come back as field errors.
	for name, c := range map[string]struct{ body, field string }{
		"folder is the backup folder": {`{"name":"L","kind":"folder","config":{"path":"` + localDir + `"}}`, "path"},
		"folder inside it":            {`{"name":"L","kind":"folder","config":{"path":"` + filepath.Join(localDir, "sub") + `"}}`, "path"},
		"relative folder":             {`{"name":"L","kind":"folder","config":{"path":"x/y"}}`, "path"},
		"no name":                     {`{"name":" ","kind":"folder","config":{"path":"/mnt/nas"}}`, "name"},
		"sftp without pinned key":     {`{"name":"S","kind":"sftp","config":{"host":"h","username":"u"},"secrets":{"password":"p"}}`, "host_key"},
		"smb without share":           {`{"name":"M","kind":"smb","config":{"host":"h","username":"u"}}`, "share"},
		"webdav with credentials":     {`{"name":"W","kind":"webdav","config":{"url":"https://u:p@h/x"}}`, "url"},
		"unknown kind":                {`{"name":"Q","kind":"nfs","config":{}}`, "kind"},
	} {
		var eb struct {
			Field string `json:"field"`
		}
		e.json(t, "POST", "/api/v1/backup-destinations", c.body, 400, &eb)
		if eb.Field != c.field {
			t.Errorf("%s: field = %q, want %q", name, eb.Field, c.field)
		}
	}

	e.json(t, "DELETE", "/api/v1/backup-destinations/"+made.ID, "", 200, nil)
	e.json(t, "DELETE", "/api/v1/backup-destinations/"+made.ID, "", 404, nil)
}

// TestDestinationTestAndRestoreAPI: the connection test writes, reads back
// and deletes a probe; a backup uploaded to a folder destination is listed
// there, and fetched back into the local folder when the local copy is gone.
func TestDestinationTestAndRestoreAPI(t *testing.T) {
	ctx := context.Background()
	e, svc, _ := destEnv(t)
	remoteDir := filepath.Join(t.TempDir(), "nas")
	body := `{"name":"NAS mount","kind":"folder","enabled":true,"keep_count":0,"config":{"path":"` + remoteDir + `"}}`

	var tr struct {
		OK    bool `json:"ok"`
		Steps []struct {
			Name string `json:"name"`
			OK   bool   `json:"ok"`
		} `json:"steps"`
	}
	e.json(t, "POST", "/api/v1/backup-destinations/test", body, 200, &tr)
	if !tr.OK || len(tr.Steps) != 4 || tr.Steps[1].Name != "write" || tr.Steps[2].Name != "read" || tr.Steps[3].Name != "delete" {
		t.Fatalf("test = %+v", tr)
	}
	if es, _ := os.ReadDir(remoteDir); len(es) != 0 {
		t.Errorf("the probe file was left behind: %v", es)
	}
	// A destination that cannot be written reports the failing step.
	e.json(t, "POST", "/api/v1/backup-destinations/test", `{"name":"x","kind":"folder","config":{"path":"/proc/gonzbd-no-such/x"}}`, 200, &tr)
	if tr.OK {
		t.Errorf("an unwritable folder passed the test: %+v", tr)
	}

	var d destJSON
	e.json(t, "POST", "/api/v1/backup-destinations", body, 201, &d)
	e.json(t, "POST", "/api/v1/backup-destinations/"+d.ID+"/upload", "", 409, nil) // no backup yet
	var made backupItem
	e.json(t, "POST", "/api/v1/backups", `{}`, 201, &made)
	e.json(t, "POST", "/api/v1/backup-destinations/"+d.ID+"/upload", `{"name":"`+made.Name+`"}`, 202, nil)
	e.api.uploader.Round(ctx)
	if _, err := os.Stat(filepath.Join(remoteDir, made.Name)); err != nil {
		t.Fatalf("the backup was not uploaded: %v", err)
	}
	var list struct {
		Destinations []destJSON `json:"destinations"`
	}
	e.json(t, "GET", "/api/v1/backup-destinations", "", 200, &list)
	if list.Destinations[0].Last.Status != "ok" || list.Destinations[0].Last.File != made.Name {
		t.Errorf("last result = %+v", list.Destinations[0].Last)
	}

	var rl struct {
		Backups []struct {
			Name  string `json:"name"`
			Local bool   `json:"local"`
		} `json:"backups"`
	}
	e.json(t, "GET", "/api/v1/backup-destinations/"+d.ID+"/backups", "", 200, &rl)
	if len(rl.Backups) != 1 || rl.Backups[0].Name != made.Name || !rl.Backups[0].Local {
		t.Fatalf("remote list = %+v", rl)
	}
	e.json(t, "DELETE", "/api/v1/backups/"+made.Name, "", 200, nil)
	e.json(t, "GET", "/api/v1/backup-destinations/"+d.ID+"/backups", "", 200, &rl)
	if rl.Backups[0].Local {
		t.Error("the list says a deleted backup is still local")
	}
	var fetched backupItem
	e.json(t, "POST", "/api/v1/backup-destinations/"+d.ID+"/backups/"+made.Name+"/fetch", "", 200, &fetched)
	if fetched.Name != made.Name {
		t.Errorf("fetched %+v", fetched)
	}
	if _, err := svc.Path(made.Name); err != nil {
		t.Errorf("the fetched backup is not in the local folder: %v", err)
	}
	// The normal restore flow takes it from here.
	e.json(t, "POST", "/api/v1/backups/"+made.Name+"/restore", `{"dry_run":true}`, 200, nil)
	e.json(t, "POST", "/api/v1/backup-destinations/"+d.ID+"/backups/..%2Fetc%2Fpasswd/fetch", "", 400, nil)
}
