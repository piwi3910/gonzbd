package remotetest

import (
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"strings"
	"testing"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// SFTPServer is an in-process SSH server with the SFTP subsystem, serving
// the real file system (the test uses an absolute temp directory).
type SFTPServer struct {
	// Addr is the host:port the server listens on and Fingerprint its host key as "SHA256:...".
	Addr        string
	Fingerprint string
	authorized  ssh.PublicKey
}

// StartSFTP starts an SFTP server for user gonzbd, with a password or an authorised public key; it serves
// the real file system, so tests use absolute directories.
func StartSFTP(t *testing.T, password string, authorized ssh.PublicKey) *SFTPServer {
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
	return &SFTPServer{Addr: ln.Addr().String(), Fingerprint: ssh.FingerprintSHA256(hostSigner.PublicKey()), authorized: authorized}
}
