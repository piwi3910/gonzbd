package remote

import (
	"context"
	"errors"
	"fmt"
	"github.com/piwi3910/gonzo/internal/netdns"
	"io"
	"io/fs"
	"net"
	"os"
	"strings"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// HostKeyChanged is the error text when a pinned host key does not match.
const hostKeyChanged = "the server's SSH host key is not the pinned one (it presented %s, expected %s): either the server was reinstalled or someone is intercepting the connection; test the connection again and pin the new key only if you expect the change"

type sftpAPI struct {
	c   *sftp.Client
	ssh *ssh.Client
}

func (s sftpAPI) MkdirAll(p string, _ os.FileMode) error { return s.c.MkdirAll(p) }
func (s sftpAPI) Create(p string) (io.WriteCloser, error) {
	return s.c.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
}
func (s sftpAPI) Open(p string) (io.ReadCloser, error) { return s.c.Open(p) }
func (s sftpAPI) Rename(a, b string) error {
	if err := s.c.PosixRename(a, b); err == nil {
		return nil
	}
	return s.c.Rename(a, b)
}
func (s sftpAPI) Remove(p string) error                   { return s.c.Remove(p) }
func (s sftpAPI) ReadDir(p string) ([]fs.FileInfo, error) { return s.c.ReadDir(p) }
func (s sftpAPI) Close() error {
	err := s.c.Close()
	_ = s.ssh.Close()
	return err
}

// FingerprintOf formats an SSH public key as "SHA256:...".
func fingerprintOf(k ssh.PublicKey) string { return ssh.FingerprintSHA256(k) }

func normalizeHostKey(s string) string {
	s = strings.TrimSpace(s)
	if s != "" && !strings.HasPrefix(s, "SHA256:") {
		s = "SHA256:" + s
	}
	return s
}

func openSFTP(ctx context.Context, c Config, s Secrets, env Env) (Backend, error) {
	sf, cl, err := dialSFTP(ctx, c, s, env)
	if err != nil {
		return nil, err
	}
	dir := cleanDir(c.Path)
	if dir == "" {
		dir = "."
	}
	return &fsBackend{api: sftpAPI{c: sf, ssh: cl}, dir: dir}, nil
}

// dialSFTP connects, checks the pinned host key and starts the SFTP subsystem.
func dialSFTP(ctx context.Context, c Config, s Secrets, env Env) (*sftp.Client, *ssh.Client, error) {
	pin := normalizeHostKey(c.HostKey)
	if pin == "" && !env.AcceptUnpinned {
		return nil, nil, bad("host_key", "the server's host key is not pinned yet: test the connection and keep the key it shows")
	}
	var auth []ssh.AuthMethod
	if s.PrivateKey != "" {
		var signer ssh.Signer
		var err error
		if s.KeyPassphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(s.PrivateKey), []byte(s.KeyPassphrase))
		} else {
			signer, err = ssh.ParsePrivateKey([]byte(s.PrivateKey))
		}
		if err != nil {
			var pm *ssh.PassphraseMissingError
			if errors.As(err, &pm) {
				return nil, nil, bad("key_passphrase", "the private key is encrypted: enter its passphrase")
			}
			return nil, nil, bad("private_key", "the private key cannot be read: "+err.Error())
		}
		auth = append(auth, ssh.PublicKeys(signer))
	}
	if s.Password != "" {
		auth = append(auth, ssh.Password(s.Password))
	}
	cfg := &ssh.ClientConfig{
		User: c.Username,
		Auth: auth,
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			fp := fingerprintOf(key)
			env.observe(ObservedHostKey, fp)
			if pin == "" {
				return nil // AcceptUnpinned: the test reports the key
			}
			if fp != pin {
				return fmt.Errorf(hostKeyChanged, fp, pin)
			}
			return nil
		},
		Timeout: env.timeout(),
	}
	addr := hostPort(c.Host, c.Port, 22)
	d := net.Dialer{Timeout: env.timeout()}
	conn, err := netdns.Dial(&d)(ctx, "tcp", addr)
	if err != nil {
		return nil, nil, err
	}
	_ = conn.SetDeadline(deadlineFrom(ctx, env))
	sc, chans, reqs, err := ssh.NewClientConn(conn, addr, cfg)
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	_ = conn.SetDeadline(zeroTime)
	cl := ssh.NewClient(sc, chans, reqs)
	sf, err := sftp.NewClient(cl)
	if err != nil {
		_ = cl.Close()
		return nil, nil, fmt.Errorf("starting the SFTP subsystem: %w", err)
	}
	return sf, cl, nil
}
