package remotedl

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/store"
)

func testSources(t *testing.T) *Sources {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewSources(st)
}

func save(t *testing.T, s *Sources, src Source) Source {
	t.Helper()
	if err := s.Save(context.Background(), &src); err != nil {
		t.Fatal(err)
	}
	return src
}

// TestRemoteURLMatch fails if a pasted ftp, ftps, sftp, webdav, webdavs or s3 address does not map onto
// the saved source of that server (and the path inside it), is matched to a source of another server,
// port, user or folder, keeps a password in it, or lets a path leave the source's folder. An address
// is never stored as given: the job holds the source's id and the path only.
func TestRemoteURLMatch(t *testing.T) {
	s := testSources(t)
	ftp := save(t, s, Source{Name: "Seedbox FTP", Kind: remote.KindFTP, Config: remote.Config{Host: "box.example.net", Username: "me", Path: "/files"}, Secrets: remote.Secrets{Password: "pw"}})
	ftps := save(t, s, Source{Name: "Seedbox FTPS", Kind: remote.KindFTP, Config: remote.Config{Host: "box.example.net", Port: 990, TLS: remote.TLSImplicit, Username: "me"}, Secrets: remote.Secrets{Password: "pw"}})
	sftp := save(t, s, Source{Name: "SFTP", Kind: remote.KindSFTP, Config: remote.Config{Host: "ssh.example.net", Port: 2222, Username: "me", Path: "/data/in", HostKey: "SHA256:abc"}, Secrets: remote.Secrets{Password: "pw"}})
	dav := save(t, s, Source{Name: "Cloud", Kind: remote.KindWebDAV, Config: remote.Config{URL: "https://dav.example.net/remote.php/dav/files/me", Username: "me"}, Secrets: remote.Secrets{Password: "pw"}})
	s3 := save(t, s, Source{Name: "Bucket", Kind: remote.KindS3, Config: remote.Config{Bucket: "media", Path: "incoming", AccessKey: "AK"}, Secrets: remote.Secrets{SecretKey: "sk"}})

	ok := []struct {
		url, id, rel string
	}{
		{"ftp://box.example.net/files/Show/ep1.mkv", ftp.ID, "Show/ep1.mkv"},
		{"ftp://me@box.example.net/files", ftp.ID, ""},
		{"ftp://BOX.example.net:21/files/a%20b.mkv", ftp.ID, "a b.mkv"},
		{"ftps://box.example.net:990/Show", ftps.ID, "Show"},
		{"sftp://ssh.example.net:2222/data/in/Show/", sftp.ID, "Show"},
		{"sftp://me@ssh.example.net:2222/data/in/x.bin", sftp.ID, "x.bin"},
		{"webdavs://dav.example.net/remote.php/dav/files/me/Movies/m.mkv", dav.ID, "Movies/m.mkv"},
		{"s3://media/incoming/season 1/e1.mkv", s3.ID, "season 1/e1.mkv"},
	}
	for _, c := range ok {
		id, rel, err := s.Match(context.Background(), c.url)
		if err != nil || id != c.id || rel != c.rel {
			t.Errorf("Match(%s) = %q, %q, %v; want %q, %q", c.url, id, rel, err, c.id, c.rel)
		}
	}
	bad := []struct{ url, code, mentions string }{
		{"ftp://other.example.net/files/a", CodeSourceUnknown, "Settings"},
		{"ftp://box.example.net:2121/files/a", CodeSourceUnknown, ""},
		{"ftp://stranger@box.example.net/files/a", CodeSourceUnknown, ""},
		{"sftp://ssh.example.net/data/in/a", CodeSourceUnknown, ""}, // the port differs
		{"webdav://dav.example.net/remote.php/dav/files/me/a", CodeSourceUnknown, ""},
		{"s3://elsewhere/incoming/a", CodeSourceUnknown, ""},
		{"ftp://me:hunter2@box.example.net/files/a", CodeCredentialsInURL, "remote source"},
		{"sftp://me:hunter2@ssh.example.net:2222/data/in/a", CodeCredentialsInURL, ""},
		{"ftp://box.example.net/other/a", CodeOutsideSource, "files"},
		{"ftp://box.example.net/files/../etc/passwd", CodeOutsideSource, ""},
		{"s3://media/other/a", CodeOutsideSource, ""},
		{"sftp://ssh.example.net:2222/data/in/%2e%2e/secret", CodeOutsideSource, ""},
		{"ftp://", CodeSourceUnknown, ""},
	}
	for _, c := range bad {
		_, _, err := s.Match(context.Background(), c.url)
		var me *MatchError
		if !errors.As(err, &me) || me.Code != c.code {
			t.Errorf("Match(%s) = %v, want a %s error", c.url, err, c.code)
			continue
		}
		if strings.Contains(me.Error(), "hunter2") {
			t.Errorf("the error for %s repeats the password: %v", c.url, me)
		}
		if c.mentions != "" && !strings.Contains(me.Error(), c.mentions) {
			t.Errorf("the error for %s = %q, want it to mention %q", c.url, me, c.mentions)
		}
	}

	// Two sources for one server are told apart by the folder, the deepest first; the same folder is
	// ambiguous and asks for the source to be named.
	deep := save(t, s, Source{Name: "FTP deeper", Kind: remote.KindFTP, Config: remote.Config{Host: "box.example.net", Username: "me", Path: "/files/Show"}, Secrets: remote.Secrets{Password: "pw"}})
	if id, rel, err := s.Match(context.Background(), "ftp://box.example.net/files/Show/ep1.mkv"); err != nil || id != deep.ID || rel != "ep1.mkv" {
		t.Errorf("deeper source: %q, %q, %v", id, rel, err)
	}
	save(t, s, Source{Name: "FTP twin", Kind: remote.KindFTP, Config: remote.Config{Host: "box.example.net", Username: "me", Path: "/files/Show"}, Secrets: remote.Secrets{Password: "pw"}})
	if _, _, err := s.Match(context.Background(), "ftp://box.example.net/files/Show/ep1.mkv"); err == nil || !strings.Contains(err.Error(), "more than one") {
		t.Errorf("two sources for one folder: %v", err)
	}
}
