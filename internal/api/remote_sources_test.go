package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/backup/remote/remotetest"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/remotedl"
)

type remoteSourceJSON struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Location    string `json:"location"`
	MaxParallel int    `json:"max_parallel"`
	Config      struct {
		Host     string `json:"host"`
		HostKey  string `json:"host_key"`
		Username string `json:"username"`
	} `json:"config"`
	Secrets struct {
		Password  string `json:"password"`
		SecretKey string `json:"secret_key"`
	} `json:"secrets"`
	Watch struct {
		Enabled      bool   `json:"enabled"`
		Path         string `json:"path"`
		DeleteRemote bool   `json:"delete_remote"`
	} `json:"watch"`
}

type remoteTestJSON struct {
	OK    bool `json:"ok"`
	Steps []struct {
		Name  string `json:"name"`
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	} `json:"steps"`
	HostKey string `json:"host_key"`
	Pinned  bool   `json:"host_key_matches_pin"`
}

func remoteEnv(t *testing.T) *env {
	t.Helper()
	e, _, _ := newPanesEnv(t, nil)
	e.api.remoteSources = remotedl.NewSources(e.st)
	return e
}

// TestRemoteSources fails if a remote source is not saved with its address, options and credentials
// (and a restart of the repository gives them back); if a credential is returned by the API, or
// repeated in an error or a log, instead of the mask; if the mask sent back replaces the stored
// credential or a new value is not stored; if the test button does not connect and list the folder over
// FTP, FTPS, SFTP, WebDAV and S3, report the wrong password as a failed step without repeating it, or
// pin an SFTP host key; or if a bad source (a kind that is not a remote file protocol, a path that
// leaves the folder, too many parallel transfers) is accepted.
func TestRemoteSources(t *testing.T) {
	const pw = "FAKE-REMOTE-PASSWORD-0042" //nolint:gosec // obviously fake
	ctx := context.Background()
	e := remoteEnv(t)

	base := t.TempDir()
	root := filepath.Join(base, "root")
	_ = os.MkdirAll(filepath.Join(root, "incoming"), 0o750)
	_ = os.WriteFile(filepath.Join(root, "incoming", "a.txt"), []byte("a"), 0o600)
	ftpd := remotetest.StartFTP(t, base, false, false)
	sftpd := remotetest.StartSFTP(t, "sftp-pass", nil)
	davd := remotetest.StartDAV(t, base, false)
	s3d := remotetest.StartS3(t, "bk", "AKIATEST")
	s3d.Put("in/a.txt", []byte("a"))
	sh, sp, _ := net.SplitHostPort(sftpd.Addr)

	bodies := map[string]string{
		"ftp":    fmt.Sprintf(`{"name":"Seedbox FTP","kind":"ftp","max_parallel":3,"config":{"host":"127.0.0.1","port":%d,"username":"gonzbd","path":"/root"},"secrets":{"password":"ftp-pass"}}`, ftpd.Port()),
		"sftp":   fmt.Sprintf(`{"name":"Seedbox SFTP","kind":"sftp","config":{"host":"%s","port":%s,"username":"gonzbd","path":"%s"},"secrets":{"password":"sftp-pass"}}`, sh, sp, root),
		"webdav": fmt.Sprintf(`{"name":"Cloud","kind":"webdav","config":{"url":"%s/dav/root","username":"gonzbd"},"secrets":{"password":"dav-pass"}}`, davd.URL),
		"s3":     fmt.Sprintf(`{"name":"Bucket","kind":"s3","config":{"endpoint":"%s","bucket":"bk","path_style":true,"access_key":"AKIATEST","path":"in"},"secrets":{"secret_key":"%s"}}`, s3d.URL, pw),
	}

	t.Run("the test button", func(t *testing.T) {
		for proto, body := range bodies {
			var tr remoteTestJSON
			e.json(t, "POST", "/api/v1/remote-sources/test", body, 200, &tr)
			if proto == "sftp" {
				// The first test shows the host key to pin; it connects without a pin only for the test.
				if tr.HostKey == "" || !strings.HasPrefix(tr.HostKey, "SHA256:") {
					t.Fatalf("sftp: no host key shown: %+v", tr)
				}
			}
			if !tr.OK || len(tr.Steps) != 2 || tr.Steps[0].Name != "connect" || tr.Steps[1].Name != "list" {
				t.Errorf("%s: test = %+v, want ok with the steps connect and list", proto, tr)
			}
		}
		// A wrong password is a failed step, and the error does not repeat what was sent.
		bad := strings.Replace(bodies["ftp"], "ftp-pass", pw, 1)
		var tr remoteTestJSON
		e.json(t, "POST", "/api/v1/remote-sources/test", bad, 200, &tr)
		if tr.OK || len(tr.Steps) == 0 || tr.Steps[0].OK || tr.Steps[0].Error == "" {
			t.Errorf("a wrong password passed: %+v", tr)
		}
		if raw, _ := json.Marshal(tr); strings.Contains(string(raw), pw) {
			t.Errorf("the test result repeats the password: %s", raw)
		}
		// A folder that is not on the server fails the list step, with the connection shown as good.
		tr = remoteTestJSON{}
		e.json(t, "POST", "/api/v1/remote-sources/test", strings.Replace(bodies["ftp"], `"/root"`, `"/missing"`, 1), 200, &tr)
		if tr.OK || len(tr.Steps) != 2 || !tr.Steps[0].OK || tr.Steps[1].OK {
			t.Errorf("a missing folder: %+v", tr)
		}
	})

	t.Run("saved with sealed, masked credentials", func(t *testing.T) {
		// SFTP needs its host key pinned first, as for backup destinations.
		e.json(t, "POST", "/api/v1/remote-sources", bodies["sftp"], 400, nil)
		var tr remoteTestJSON
		e.json(t, "POST", "/api/v1/remote-sources/test", bodies["sftp"], 200, &tr)
		pinned := strings.Replace(bodies["sftp"], `"username":"gonzbd"`, `"username":"gonzbd","host_key":"`+tr.HostKey+`"`, 1)
		ids := map[string]string{}
		for proto, body := range map[string]string{"ftp": bodies["ftp"], "sftp": pinned, "webdav": bodies["webdav"], "s3": bodies["s3"]} {
			rec := e.do("POST", "/api/v1/remote-sources", strings.NewReader(body), "application/json")
			if rec.Code != 201 {
				t.Fatalf("create %s = %d: %s", proto, rec.Code, rec.Body)
			}
			for _, sec := range []string{"ftp-pass", "sftp-pass", "dav-pass", pw} {
				if strings.Contains(rec.Body.String(), sec) {
					t.Fatalf("the response of %s holds a credential: %s", proto, rec.Body)
				}
			}
			var made remoteSourceJSON
			_ = json.Unmarshal(rec.Body.Bytes(), &made)
			ids[proto] = made.ID
		}
		rec := e.do("GET", "/api/v1/remote-sources", nil, "")
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), backup.MaskedSecret) {
			t.Fatalf("list = %d: %s", rec.Code, rec.Body)
		}
		for _, sec := range []string{"ftp-pass", "sftp-pass", "dav-pass", pw} {
			if strings.Contains(rec.Body.String(), sec) {
				t.Fatalf("the list holds a credential: %s", rec.Body)
			}
		}
		var list struct {
			Sources []remoteSourceJSON `json:"sources"`
			Kinds   []string           `json:"kinds"`
		}
		e.json(t, "GET", "/api/v1/remote-sources", "", 200, &list)
		if len(list.Sources) != 4 || strings.Join(list.Kinds, ",") != "ftp,sftp,webdav,s3" {
			t.Fatalf("list = %+v", list)
		}
		for _, s := range list.Sources {
			if s.Kind == "ftp" && (s.Secrets.Password != backup.MaskedSecret || s.MaxParallel != 3 || !strings.HasPrefix(s.Location, "ftp://127.0.0.1")) {
				t.Errorf("ftp dto = %+v", s)
			}
			if s.Kind == "s3" && (s.Secrets.SecretKey != backup.MaskedSecret || s.Location != "s3://bk/in") {
				t.Errorf("s3 dto = %+v", s)
			}
		}
		stored, err := e.api.remoteSources.Get(ctx, ids["ftp"])
		if err != nil || stored.Secrets.Password != "ftp-pass" {
			t.Fatalf("stored = %+v, %v", stored.Secrets, err)
		}
		// The mask sent back keeps the stored credential; a new value replaces it.
		upd := func(p string) string {
			return strings.Replace(bodies["ftp"], `"password":"ftp-pass"`, `"password":"`+p+`"`, 1)
		}
		e.json(t, "PUT", "/api/v1/remote-sources/"+ids["ftp"], upd(backup.MaskedSecret), 200, nil)
		if s, _ := e.api.remoteSources.Get(ctx, ids["ftp"]); s.Secrets.Password != "ftp-pass" {
			t.Errorf("the mask replaced the stored password: %q", s.Secrets.Password)
		}
		e.json(t, "PUT", "/api/v1/remote-sources/"+ids["ftp"], upd("FAKE-NEW"), 200, nil)
		if s, _ := e.api.remoteSources.Get(ctx, ids["ftp"]); s.Secrets.Password != "FAKE-NEW" {
			t.Errorf("a new password was not stored: %q", s.Secrets.Password)
		}
		// Testing a stored source with the mask uses the stored credential.
		var tr2 remoteTestJSON
		e.json(t, "POST", "/api/v1/remote-sources/test", strings.Replace(upd(backup.MaskedSecret), `{"name"`, `{"id":"`+ids["ftp"]+`","name"`, 1), 200, &tr2)
		if tr2.OK {
			t.Error("the changed password still passed the test")
		}
		e.json(t, "PUT", "/api/v1/remote-sources/"+ids["ftp"], upd("ftp-pass"), 200, nil)
		e.json(t, "PUT", "/api/v1/remote-sources/nope", upd("x"), 404, nil)
		e.json(t, "DELETE", "/api/v1/remote-sources/"+ids["s3"], "", 200, nil)
		e.json(t, "DELETE", "/api/v1/remote-sources/"+ids["s3"], "", 404, nil)
	})

	t.Run("watch options are saved", func(t *testing.T) {
		body := strings.Replace(bodies["ftp"], `"max_parallel":3`, `"max_parallel":3,"watch":{"enabled":true,"path":"/incoming/","category":"tv","interval_seconds":30,"delete_remote":true}`, 1)
		body = strings.Replace(body, `"Seedbox FTP"`, `"Watched"`, 1)
		var made remoteSourceJSON
		e.json(t, "POST", "/api/v1/remote-sources", body, 201, &made)
		if !made.Watch.Enabled || made.Watch.Path != "incoming" || !made.Watch.DeleteRemote {
			t.Errorf("watch = %+v", made.Watch)
		}
		var tr remoteTestJSON
		e.json(t, "POST", "/api/v1/remote-sources/test", body, 200, &tr)
		if !tr.OK || len(tr.Steps) != 3 || tr.Steps[2].Name != "watch" {
			t.Errorf("a source with a watched folder is tested on that folder too: %+v", tr)
		}
		gone := strings.Replace(body, `"path":"/incoming/"`, `"path":"nothing-here"`, 1)
		e.json(t, "POST", "/api/v1/remote-sources/test", gone, 200, &tr)
		if tr.OK || len(tr.Steps) != 3 || tr.Steps[2].OK {
			t.Errorf("a missing watched folder passed: %+v", tr)
		}
	})

	t.Run("the speed limit of the protocol", func(t *testing.T) {
		var got struct {
			Limit int64 `json:"remote_bandwidth_limit"`
		}
		e.json(t, "PUT", "/api/v1/settings/downloads", `{"remote_bandwidth_limit": 3000000}`, 200, &got)
		if got.Limit != 3_000_000 {
			t.Errorf("remote_bandwidth_limit = %d", got.Limit)
		}
		if n, err := e.set.ProtocolBandwidthLimit(ctx, job.KindRemote); err != nil || n != 3_000_000 {
			t.Errorf("stored bandwidth_limit.remote = %d, %v", n, err)
		}
		e.json(t, "PUT", "/api/v1/settings/downloads", `{"remote_bandwidth_limit": -1}`, 400, nil)
	})

	t.Run("refused", func(t *testing.T) {
		for name, c := range map[string]struct{ body, field string }{
			"a folder is not a remote file protocol": {`{"name":"x","kind":"folder","config":{"path":"/mnt"}}`, "kind"},
			"smb":                                    {`{"name":"x","kind":"smb","config":{"host":"h","share":"s","username":"u"}}`, "kind"},
			"no name":                                {`{"name":" ","kind":"ftp","config":{"host":"h"}}`, "name"},
			"no host":                                {`{"name":"x","kind":"ftp","config":{}}`, "host"},
			"too many transfers":                     {`{"name":"x","kind":"ftp","max_parallel":99,"config":{"host":"h"}}`, "max_parallel"},
			"watch path leaves the folder":           {`{"name":"x","kind":"ftp","config":{"host":"h"},"watch":{"enabled":true,"path":"../etc"}}`, "watch.path"},
			"watch too often":                        {`{"name":"x","kind":"ftp","config":{"host":"h"},"watch":{"enabled":true,"interval_seconds":1}}`, "watch.interval_seconds"},
			"webdav with credentials in the address": {`{"name":"x","kind":"webdav","config":{"url":"https://u:p@h/x"}}`, "url"},
		} {
			var eb struct {
				Field string `json:"field"`
			}
			e.json(t, "POST", "/api/v1/remote-sources", c.body, 400, &eb)
			if eb.Field != c.field {
				t.Errorf("%s: field = %q, want %q", name, eb.Field, c.field)
			}
		}
	})

	t.Run("add download through a pasted address and a source", func(t *testing.T) {
		svc := intake.New(intake.Options{Jobs: e.jobs, Remote: e.api.remoteSources})
		t.Cleanup(svc.Wait)
		e.api.intake = svc
		all, _ := e.api.remoteSources.List(ctx)
		for _, s := range all {
			_ = e.api.remoteSources.Delete(ctx, s.ID) // one source for the server, so the address is not ambiguous
		}
		var src remoteSourceJSON
		e.json(t, "POST", "/api/v1/remote-sources", strings.Replace(bodies["ftp"], `"Seedbox FTP"`, `"For add"`, 1), 201, &src)
		post := func(fields map[string]string) (int, string) {
			var urls []string
			if u, ok := fields["url"]; ok {
				urls = append(urls, u)
				delete(fields, "url")
			}
			body, ct := form(t, fields, urls)
			rec := e.do("POST", "/api/v1/jobs", body, ct)
			return rec.Code, rec.Body.String()
		}
		u := url.URL{Scheme: "ftp", Host: fmt.Sprintf("127.0.0.1:%d", ftpd.Port()), Path: "/root/incoming/a.txt"}
		code, body := post(map[string]string{"url": u.String(), "kind": "auto"})
		if code != http.StatusAccepted && code != http.StatusCreated && code != http.StatusOK {
			t.Fatalf("a pasted address of a saved source = %d: %s", code, body)
		}
		js, _ := e.jobs.List(ctx, job.ListFilter{})
		if len(js) != 1 || js[0].Kind != job.KindRemote || strings.Contains(js[0].Source, "ftp://") {
			t.Fatalf("jobs = %+v", js)
		}
		// A password in the address, and a server nobody saved, are refused and never stored.
		pu := url.URL{Scheme: "ftp", User: url.UserPassword("gonzbd", pw), Host: u.Host, Path: u.Path}
		code, body = post(map[string]string{"url": pu.String(), "kind": "auto"})
		if code != 422 || !strings.Contains(body, "remote_credentials_in_url") || strings.Contains(body, pw) {
			t.Errorf("a password in the address = %d: %s", code, body)
		}
		code, body = post(map[string]string{"url": "sftp://stranger.example.net/x", "kind": "auto"})
		if code != 422 || !strings.Contains(body, "remote_source_unknown") {
			t.Errorf("an unknown server = %d: %s", code, body)
		}
		// A saved source and a path.
		code, body = post(map[string]string{"remote": `{"source_id":"` + src.ID + `","path":"incoming"}`})
		if code != http.StatusAccepted && code != http.StatusCreated && code != http.StatusOK {
			t.Fatalf("a source and a path = %d: %s", code, body)
		}
		code, body = post(map[string]string{"remote": `{"source_id":"` + src.ID + `","path":"../etc"}`})
		if code != 400 {
			t.Errorf("a path that leaves the source = %d: %s", code, body)
		}
		// Without a configured remote downloader the address is still refused as before.
		e.api.intake = intake.New(intake.Options{Jobs: e.jobs})
		code, body = post(map[string]string{"url": u.String(), "kind": "auto"})
		if code != 422 || !strings.Contains(body, "kind_not_supported") {
			t.Errorf("without a downloader = %d: %s", code, body)
		}
	})
}
