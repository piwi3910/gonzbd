package remote

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"net"
	"strings"
	"testing"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// sftpServer is an in-process SSH server with the SFTP subsystem, serving
// the real file system (the test uses an absolute temp directory).
type sftpServer struct {
	addr        string
	fingerprint string
	authorized  ssh.PublicKey
}

func startSFTP(t *testing.T, password string, authorized ssh.PublicKey) *sftpServer {
	t.Helper()
	_, hostPriv, _ := ed25519.GenerateKey(rand.Reader)
	hostSigner, _ := ssh.NewSignerFromKey(hostPriv)
	cfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pw []byte) (*ssh.Permissions, error) {
			if c.User() == "gonzbd" && password != "" && string(pw) == password {
				return nil, nil
			}
			return nil, ssh.ErrNoAuth
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			if authorized != nil && c.User() == "gonzbd" && string(k.Marshal()) == string(authorized.Marshal()) {
				return nil, nil
			}
			return nil, ssh.ErrNoAuth
		},
	}
	cfg.AddHostKey(hostSigner)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				sc, chans, reqs, err := ssh.NewServerConn(nc, cfg)
				if err != nil {
					_ = nc.Close()
					return
				}
				defer func() { _ = sc.Close() }()
				go ssh.DiscardRequests(reqs)
				for nch := range chans {
					if nch.ChannelType() != "session" {
						_ = nch.Reject(ssh.UnknownChannelType, "no")
						continue
					}
					ch, creqs, _ := nch.Accept()
					go func() {
						for rq := range creqs {
							ok := rq.Type == "subsystem" && len(rq.Payload) >= 4 && strings.HasSuffix(string(rq.Payload), "sftp")
							_ = rq.Reply(ok, nil)
							if ok {
								srv, err := sftp.NewServer(ch)
								if err == nil {
									_ = srv.Serve()
									_ = srv.Close()
								}
								return
							}
						}
					}()
				}
			}()
		}
	}()
	return &sftpServer{addr: ln.Addr().String(), fingerprint: ssh.FingerprintSHA256(hostSigner.PublicKey()), authorized: authorized}
}

func (s *sftpServer) cfg(t *testing.T, dir string) Config {
	host, port, _ := net.SplitHostPort(s.addr)
	var p int
	for _, c := range port {
		p = p*10 + int(c-'0')
	}
	return Config{Host: host, Port: p, Username: "gonzbd", Path: dir, HostKey: s.fingerprint}
}

func TestSFTPDestination(t *testing.T) {
	srv := startSFTP(t, "pw", nil)
	dir := t.TempDir() + "/remote/backups" // the directory is created on first use
	ctx := context.Background()

	b, err := Open(ctx, KindSFTP, srv.cfg(t, dir), Secrets{Password: "pw"}, Env{})
	if err != nil {
		t.Fatal(err)
	}
	exercise(t, b)
	_ = b.Close()

	// Not pinned yet: refused, except in the test, which reports the key.
	c := srv.cfg(t, dir)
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
	if seen != srv.fingerprint || !strings.HasPrefix(seen, "SHA256:") {
		t.Errorf("observed host key %q, want %q", seen, srv.fingerprint)
	}

	// A pinned key that differs (a changed or intercepted server).
	c.HostKey = "SHA256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if _, err := Open(ctx, KindSFTP, c, Secrets{Password: "pw"}, Env{}); err == nil || !strings.Contains(err.Error(), "not the pinned one") {
		t.Errorf("a wrong host key: %v", err)
	}
	// The fingerprint also pins without its prefix.
	c.HostKey = strings.TrimPrefix(srv.fingerprint, "SHA256:")
	b, err = Open(ctx, KindSFTP, c, Secrets{Password: "pw"}, Env{})
	if err != nil {
		t.Errorf("pin without prefix: %v", err)
	} else {
		_ = b.Close()
	}

	if _, err := Open(ctx, KindSFTP, srv.cfg(t, dir), Secrets{Password: "wrong"}, Env{}); err == nil {
		t.Error("a wrong password was accepted")
	}
}

func TestSFTPPrivateKey(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	sshPub, _ := ssh.NewPublicKey(pub)
	srv := startSFTP(t, "", sshPub)
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	pemKey := string(pem.EncodeToMemory(block))
	b, err := Open(context.Background(), KindSFTP, srv.cfg(t, t.TempDir()), Secrets{PrivateKey: pemKey}, Env{})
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
	if _, err := Open(context.Background(), KindSFTP, srv.cfg(t, t.TempDir()), Secrets{PrivateKey: encPEM}, Env{}); err == nil || !strings.Contains(err.Error(), "passphrase") {
		t.Errorf("an encrypted key without its passphrase: %v", err)
	}
	b2, err := Open(context.Background(), KindSFTP, srv.cfg(t, t.TempDir()), Secrets{PrivateKey: encPEM, KeyPassphrase: "kp"}, Env{})
	if err != nil {
		t.Fatalf("encrypted key: %v", err)
	}
	_ = b2.Close()
}
