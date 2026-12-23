package remote

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/backup/remote/remotetest"
)

func ftpConfig(s *remotetest.FTPServer, tlsMode string) Config {
	return Config{Host: "127.0.0.1", Port: s.Port(), Username: "gonzbd", Path: "/gonzbd/backups", TLS: tlsMode}
}

// TestFTPDestination runs the contract over plain FTP, explicit FTPS and
// implicit FTPS, and checks certificate verification, pinning and the option
// to skip it.
func TestFTPDestination(t *testing.T) {
	ctx := context.Background()
	t.Run("plain", func(t *testing.T) {
		root := t.TempDir()
		s := remotetest.StartFTP(t, root, false, false)
		b, err := Open(ctx, KindFTP, ftpConfig(s, TLSNone), Secrets{Password: "ftp-pass"}, Env{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = b.Close() }()
		exercise(t, b)
		if _, err := os.Stat(filepath.Join(root, "gonzbd", "backups", "backup-20261214T100000Z.tar.gz")); err != nil {
			t.Errorf("the file is not in the directory: %v", err)
		}
		if _, err := Open(ctx, KindFTP, ftpConfig(s, TLSNone), Secrets{Password: "wrong"}, Env{}); err == nil {
			t.Error("a wrong password was accepted")
		}
	})
	for _, mode := range []string{TLSExplicit, TLSImplicit} {
		t.Run(mode+" TLS", func(t *testing.T) {
			s := remotetest.StartFTP(t, t.TempDir(), true, mode == TLSImplicit)
			cfg := ftpConfig(s, mode)
			var seen string
			// By default a certificate the system does not trust is refused,
			// and its fingerprint is reported so it can be pinned.
			_, err := Open(ctx, KindFTP, cfg, Secrets{Password: "ftp-pass"}, Env{Observed: func(_, fp string) { seen = fp }})
			if err == nil || !strings.Contains(err.Error(), "not trusted") {
				t.Fatalf("an untrusted certificate: %v", err)
			}
			if seen != CertFingerprint(s.Cert) {
				t.Fatalf("observed %q, want %q", seen, CertFingerprint(s.Cert))
			}
			pinned := cfg
			pinned.CertPin = strings.ToUpper(seen) // case does not matter
			b, err := Open(ctx, KindFTP, pinned, Secrets{Password: "ftp-pass"}, Env{})
			if err != nil {
				t.Fatalf("pinned: %v", err)
			}
			exercise(t, b)
			_ = b.Close()
			pinned.CertPin = strings.Repeat("00", 32)
			if _, err := Open(ctx, KindFTP, pinned, Secrets{Password: "ftp-pass"}, Env{}); err == nil || !strings.Contains(err.Error(), "not the pinned") {
				t.Errorf("another pin: %v", err)
			}
			skip := cfg
			skip.SkipVerify = true
			b, err = Open(ctx, KindFTP, skip, Secrets{Password: "ftp-pass"}, Env{})
			if err != nil {
				t.Fatalf("skip verify: %v", err)
			}
			_ = b.Close()
		})
	}
}
