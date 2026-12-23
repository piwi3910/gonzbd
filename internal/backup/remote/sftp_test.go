package remote

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"net"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/backup/remote/remotetest"
	"golang.org/x/crypto/ssh"
)

func sftpCfg(s *remotetest.SFTPServer, dir string) Config {
	host, port, _ := net.SplitHostPort(s.Addr)
	var p int
	for _, c := range port {
		p = p*10 + int(c-'0')
	}
	return Config{Host: host, Port: p, Username: "gonzbd", Path: dir, HostKey: s.Fingerprint}
}

func TestSFTPDestination(t *testing.T) {
	srv := remotetest.StartSFTP(t, "pw", nil)
	dir := t.TempDir() + "/remote/backups" // the directory is created on first use
	ctx := context.Background()

	b, err := Open(ctx, KindSFTP, sftpCfg(srv, dir), Secrets{Password: "pw"}, Env{})
	if err != nil {
		t.Fatal(err)
	}
	exercise(t, b)
	_ = b.Close()

	// Not pinned yet: refused, except in the test, which reports the key.
	c := sftpCfg(srv, dir)
	c.HostKey = ""
	if _, err := Open(ctx, KindSFTP, c, Secrets{Password: "pw"}, Env{}); err == nil || !strings.Contains(err.Error(), "not pinned") {
		t.Errorf("an unpinned host key: %v", err)
	}
	var seen string
	b, err = Open(ctx, KindSFTP, c, Secrets{Password: "pw"}, Env{AcceptUnpinned: true, Observed: func(k, fp string) {
		if k == ObservedHostKey {
			seen = fp
		}
	}})
	if err != nil {
		t.Fatalf("test connection without a pin: %v", err)
	}
	_ = b.Close()
	if seen != srv.Fingerprint || !strings.HasPrefix(seen, "SHA256:") {
		t.Errorf("observed host key %q, want %q", seen, srv.Fingerprint)
	}

	// A pinned key that differs (a changed or intercepted server).
	c.HostKey = "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if _, err := Open(ctx, KindSFTP, c, Secrets{Password: "pw"}, Env{}); err == nil || !strings.Contains(err.Error(), "not the pinned one") {
		t.Errorf("a wrong host key: %v", err)
	}
	// The fingerprint also pins without its prefix.
	c.HostKey = strings.TrimPrefix(srv.Fingerprint, "SHA256:")
	b, err = Open(ctx, KindSFTP, c, Secrets{Password: "pw"}, Env{})
	if err != nil {
		t.Errorf("pin without prefix: %v", err)
	} else {
		_ = b.Close()
	}

	if _, err := Open(ctx, KindSFTP, sftpCfg(srv, dir), Secrets{Password: "wrong"}, Env{}); err == nil {
		t.Error("a wrong password was accepted")
	}
}

func TestSFTPPrivateKey(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	sshPub, _ := ssh.NewPublicKey(pub)
	srv := remotetest.StartSFTP(t, "", sshPub)
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	pemKey := string(pem.EncodeToMemory(block))
	b, err := Open(context.Background(), KindSFTP, sftpCfg(srv, t.TempDir()), Secrets{PrivateKey: pemKey}, Env{})
	if err != nil {
		t.Fatalf("key authentication: %v", err)
	}
	defer func() { _ = b.Close() }()
	exercise(t, b)

	enc, err := ssh.MarshalPrivateKeyWithPassphrase(priv, "", []byte("kp"))
	if err != nil {
		t.Fatal(err)
	}
	encPEM := string(pem.EncodeToMemory(enc))
	if _, err := Open(context.Background(), KindSFTP, sftpCfg(srv, t.TempDir()), Secrets{PrivateKey: encPEM}, Env{}); err == nil || !strings.Contains(err.Error(), "passphrase") {
		t.Errorf("an encrypted key without its passphrase: %v", err)
	}
	b2, err := Open(context.Background(), KindSFTP, sftpCfg(srv, t.TempDir()), Secrets{PrivateKey: encPEM, KeyPassphrase: "kp"}, Env{})
	if err != nil {
		t.Fatalf("encrypted key: %v", err)
	}
	_ = b2.Close()
}
