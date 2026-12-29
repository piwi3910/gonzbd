package remote

import (
	"context"
	"fmt"
	"github.com/piwi3910/gonzo/internal/netdns"
	"io"
	"net"
	"net/netip"
	"path"
	"strings"
	"sync"

	"github.com/jlaffaye/ftp"
)

// ftpBackend keeps backups in one directory of an FTP or FTPS server. An
// FTP control connection serves one command at a time, so calls are serial.
type ftpBackend struct {
	mu   sync.Mutex
	conn *ftp.ServerConn
	dir  string // "" is the login directory
}

func openFTP(ctx context.Context, c Config, s Secrets, env Env) (Backend, error) {
	conn, err := dialFTP(ctx, c, s, env, false)
	if err != nil {
		return nil, err
	}
	return &ftpBackend{conn: conn, dir: cleanDir(c.Path)}, nil
}

// dialFTP connects and logs in. noMLSD makes the client list with LIST, which shows symbolic links
// (MLSD has no type the client could tell them by).
func dialFTP(ctx context.Context, c Config, s Secrets, env Env, noMLSD bool) (*ftp.ServerConn, error) {
	opts := []ftp.DialOption{
		ftp.DialWithDisabledMLSD(noMLSD),
		ftp.DialWithContext(ctx),
		// The control mode refuses an IPv6 socket when the IPv6 setting is disabled; the client dials
		// the data connections itself, with this dialer.
		ftp.DialWithDialer(net.Dialer{Timeout: env.timeout(), Control: netdns.Control}),
		ftp.DialWithShutTimeout(env.timeout()),
	}
	if c.TLS == TLSExplicit || c.TLS == TLSImplicit {
		tc, err := tlsConfig(c.Host, c, env)
		if err != nil {
			return nil, err
		}
		if c.TLS == TLSImplicit {
			opts = append(opts, ftp.DialWithTLS(tc))
		} else {
			opts = append(opts, ftp.DialWithExplicitTLS(tc))
		}
	}
	port := c.Port
	if port == 0 {
		port = 21
		if c.TLS == TLSImplicit {
			port = 990
		}
	}
	// The name is looked up here, so that the DNS servers and the IPv6 setting apply: the addresses
	// come back in the order to try them. The client keeps the TLS name from the config.
	addrs := []string{c.Host}
	if _, perr := netip.ParseAddr(c.Host); perr != nil && !strings.EqualFold(c.Host, "localhost") {
		ips, lerr := netdns.LookupNetIP(ctx, "ip", c.Host)
		if lerr != nil {
			return nil, lerr
		}
		addrs = addrs[:0]
		for _, ip := range ips {
			addrs = append(addrs, ip.String())
		}
	}
	var conn *ftp.ServerConn
	var err error
	for _, a := range addrs {
		if conn, err = ftp.Dial(net.JoinHostPort(a, fmt.Sprint(port)), opts...); err == nil || ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		return nil, err
	}
	user, pass := c.Username, s.Password
	if user == "" {
		user, pass = "anonymous", "gonzo@localhost" //nolint:gosec // the conventional anonymous login, not a credential
	}
	if err := conn.Login(user, pass); err != nil {
		_ = conn.Quit()
		return nil, err
	}
	return conn, nil
}

func (f *ftpBackend) full(name string) (string, error) {
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return "", fmt.Errorf("%q is not a file name", name)
	}
	if f.dir == "" {
		return name, nil
	}
	return path.Join(f.dir, name), nil
}

// ensureDir creates every missing level of the directory.
func (f *ftpBackend) ensureDir() error {
	if f.dir == "" {
		return nil
	}
	cur := ""
	for _, seg := range strings.Split(strings.Trim(f.dir, "/"), "/") {
		cur += "/" + seg
		if err := f.conn.ChangeDir(cur); err == nil {
			_ = f.conn.ChangeDir("/")
			continue
		}
		if err := f.conn.MakeDir(cur); err != nil {
			return fmt.Errorf("creating %s: %w", cur, err)
		}
	}
	return nil
}

func (f *ftpBackend) Put(ctx context.Context, name string, r io.ReadSeeker) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	final, err := f.full(name)
	if err != nil {
		return err
	}
	tmp, _ := f.full(TempName(name))
	if err := f.ensureDir(); err != nil {
		return err
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err := f.conn.Stor(tmp, &ctxReader{ctx: ctx, r: r}); err != nil {
		_ = f.conn.Delete(tmp)
		return fmt.Errorf("uploading: %w", err)
	}
	if err := f.conn.Rename(tmp, final); err != nil {
		_ = f.conn.Delete(final)
		if err2 := f.conn.Rename(tmp, final); err2 != nil {
			_ = f.conn.Delete(tmp)
			return fmt.Errorf("renaming the finished file: %w", err2)
		}
	}
	return nil
}

func (f *ftpBackend) List(ctx context.Context) ([]Entry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d := f.dir
	if d == "" {
		d = "."
	} else if err := f.conn.ChangeDir(d); err != nil {
		return nil, nil // not created yet
	} else {
		_ = f.conn.ChangeDir("/")
	}
	es, err := f.conn.List(d)
	if err != nil {
		return nil, err
	}
	var out []Entry
	for _, e := range es {
		if e.Type != ftp.EntryTypeFile || strings.HasPrefix(e.Name, ".") {
			continue
		}
		out = append(out, Entry{Name: e.Name, Size: int64(e.Size), ModTime: e.Time}) //nolint:gosec // a file size
	}
	return out, ctx.Err()
}

func (f *ftpBackend) Open(_ context.Context, name string) (io.ReadCloser, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, err := f.full(name)
	if err != nil {
		return nil, err
	}
	r, err := f.conn.Retr(p)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (f *ftpBackend) Remove(_ context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, err := f.full(name)
	if err != nil {
		return err
	}
	return f.conn.Delete(p)
}

func (f *ftpBackend) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.conn.Quit()
}
