package remote

import (
	"context"
	"github.com/piwi3910/gonzo/internal/netdns"
	"io"
	"io/fs"
	"net"
	"os"
	"strings"
	"time"

	smb2 "github.com/cloudsoda/go-smb2"
)

// smbAPI adapts a mounted SMB share to fileAPI. Paths are slash paths here
// and backslash paths on the wire.
type smbAPI struct {
	sess  *smb2.Session
	share *smb2.Share
	conn  net.Conn
}

func smbPath(p string) string {
	p = strings.TrimPrefix(p, "/")
	if p == "" {
		return "."
	}
	return strings.ReplaceAll(p, "/", `\`)
}

func (s smbAPI) MkdirAll(p string, perm os.FileMode) error { return s.share.MkdirAll(smbPath(p), perm) }
func (s smbAPI) Create(p string) (io.WriteCloser, error)   { return s.share.Create(smbPath(p)) }
func (s smbAPI) Open(p string) (io.ReadCloser, error)      { return s.share.Open(smbPath(p)) }
func (s smbAPI) Rename(a, b string) error                  { return s.share.Rename(smbPath(a), smbPath(b)) }
func (s smbAPI) Remove(p string) error                     { return s.share.Remove(smbPath(p)) }
func (s smbAPI) ReadDir(p string) ([]fs.FileInfo, error)   { return s.share.ReadDir(smbPath(p)) }
func (s smbAPI) Close() error {
	_ = s.share.Umount()
	err := s.sess.Logoff()
	_ = s.conn.Close()
	return err
}

// smbMount connects and mounts the share. It is a variable so the tests can
// stand in a fake share: no SMB server runs in-process in pure Go.
var smbMount = func(ctx context.Context, c Config, s Secrets, env Env) (fileAPI, error) {
	d := net.Dialer{Timeout: env.timeout()}
	conn, err := netdns.Dial(&d)(ctx, "tcp", hostPort(c.Host, c.Port, 445))
	if err != nil {
		return nil, err
	}
	dial := &smb2.Dialer{Initiator: &smb2.NTLMInitiator{User: c.Username, Password: s.Password, Domain: c.Domain}}
	sess, err := dial.DialConn(ctx, conn, hostPort(c.Host, c.Port, 445))
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	share, err := sess.Mount(c.Share)
	if err != nil {
		_ = sess.Logoff()
		_ = conn.Close()
		return nil, err
	}
	return smbAPI{sess: sess, share: share.WithContext(ctx), conn: conn}, nil
}

func openSMB(ctx context.Context, c Config, s Secrets, env Env) (Backend, error) {
	api, err := smbMount(ctx, c, s, env)
	if err != nil {
		return nil, err
	}
	return &fsBackend{api: api, dir: strings.TrimPrefix(cleanDir(c.Path), "/")}, nil
}

var zeroTime time.Time

func deadlineFrom(ctx context.Context, env Env) time.Time {
	d := time.Now().Add(env.timeout())
	if cd, ok := ctx.Deadline(); ok && cd.Before(d) {
		d = cd
	}
	return d
}
