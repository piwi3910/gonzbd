package remote

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ftpd is a small in-process FTP server: enough of RFC 959, 2428 (EPSV),
// 3659 (MLSD) and 4217 (AUTH TLS, implicit TLS) for the client.
type ftpd struct {
	root     string
	ln       net.Listener
	tls      *tls.Config
	implicit bool
	cert     *x509.Certificate
}

func selfSigned(t *testing.T) (tls.Certificate, *x509.Certificate) {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(der)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, leaf
}

func startFTP(t *testing.T, root string, withTLS, implicit bool) *ftpd {
	t.Helper()
	s := &ftpd{root: root, implicit: implicit}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if withTLS {
		c, leaf := selfSigned(t)
		s.tls, s.cert = &tls.Config{Certificates: []tls.Certificate{c}, MinVersion: tls.VersionTLS12}, leaf
		if implicit {
			ln = tls.NewListener(ln, s.tls)
		}
	}
	s.ln = ln
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.handle(c)
		}
	}()
	return s
}

func (s *ftpd) port() int { return s.ln.Addr().(*net.TCPAddr).Port }

func (s *ftpd) local(cwd, p string) string {
	if !strings.HasPrefix(p, "/") {
		p = path.Join(cwd, p)
	}
	return filepath.Join(s.root, filepath.FromSlash(path.Clean("/"+p)))
}

func (s *ftpd) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	rd := bufio.NewReader(conn)
	say := func(f string, a ...any) { _, _ = fmt.Fprintf(conn, f+"\r\n", a...) }
	say("220 gonzbd test ftp")
	var (
		authed, dataTLS bool
		cwd             = "/"
		pasv            net.Listener
		rnfr            string
	)
	defer func() {
		if pasv != nil {
			_ = pasv.Close()
		}
	}()
	data := func() (net.Conn, error) {
		if pasv == nil {
			return nil, io.EOF
		}
		_ = pasv.(*net.TCPListener).SetDeadline(time.Now().Add(5 * time.Second))
		c, err := pasv.Accept()
		_ = pasv.Close()
		pasv = nil
		if err != nil {
			return nil, err
		}
		if dataTLS {
			c = tls.Server(c, s.tls)
		}
		return c, nil
	}
	for {
		line, err := rd.ReadString('\n')
		if err != nil {
			return
		}
		cmd, arg, _ := strings.Cut(strings.TrimRight(line, "\r\n"), " ")
		cmd = strings.ToUpper(cmd)
		if cmd != "PASS" && cmd != "USER" && !authed && cmd != "AUTH" && cmd != "FEAT" && cmd != "PBSZ" && cmd != "PROT" && cmd != "OPTS" && cmd != "QUIT" {
			say("530 log in first")
			continue
		}
		switch cmd {
		case "AUTH":
			if s.tls == nil || s.implicit {
				say("502 no TLS")
				continue
			}
			say("234 go ahead")
			tc := tls.Server(conn, s.tls)
			if err := tc.Handshake(); err != nil {
				return
			}
			conn, rd = tc, bufio.NewReader(tc)
		case "PBSZ":
			say("200 ok")
		case "PROT":
			dataTLS = strings.EqualFold(arg, "P")
			say("200 ok")
		case "USER":
			say("331 password please")
		case "PASS":
			if arg == "ftp-pass" {
				authed = true
				say("230 welcome")
			} else {
				say("530 login incorrect")
			}
		case "FEAT":
			say("211-features\r\n MLST type*;size*;modify*;\r\n UTF8\r\n211 end")
		case "OPTS", "TYPE", "MODE", "STRU":
			say("200 ok")
		case "SYST":
			say("215 UNIX Type: L8")
		case "PWD":
			say(`257 "%s"`, cwd)
		case "CWD":
			if fi, err := os.Stat(s.local(cwd, arg)); err == nil && fi.IsDir() {
				cwd = path.Clean("/" + path.Join(cwd, arg))
				if strings.HasPrefix(arg, "/") {
					cwd = path.Clean(arg)
				}
				say("250 ok")
			} else {
				say("550 no such directory")
			}
		case "MKD":
			if err := os.Mkdir(s.local(cwd, arg), 0o750); err != nil {
				say("550 %v", err)
			} else {
				say(`257 "%s" created`, arg)
			}
		case "EPSV", "PASV":
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				say("425 no data port")
				continue
			}
			pasv = l
			p := l.Addr().(*net.TCPAddr).Port
			if cmd == "EPSV" {
				say("229 Entering Extended Passive Mode (|||%d|)", p)
			} else {
				say("227 Entering Passive Mode (127,0,0,1,%d,%d)", p/256, p%256)
			}
		case "STOR":
			f, err := os.Create(s.local(cwd, arg))
			if err != nil {
				say("550 %v", err)
				continue
			}
			say("150 send it")
			dc, err := data()
			if err != nil {
				_ = f.Close()
				say("425 no data connection")
				continue
			}
			_, err = io.Copy(f, dc)
			_ = f.Close()
			_ = dc.Close()
			if err != nil {
				say("426 transfer failed")
			} else {
				say("226 done")
			}
		case "RETR":
			f, err := os.Open(s.local(cwd, arg))
			if err != nil {
				say("550 no such file")
				continue
			}
			say("150 here it comes")
			dc, err := data()
			if err != nil {
				_ = f.Close()
				say("425 no data connection")
				continue
			}
			_, _ = io.Copy(dc, f)
			_ = f.Close()
			_ = dc.Close()
			say("226 done")
		case "MLSD":
			dir := s.local(cwd, arg)
			if arg == "" || arg == "." {
				dir = s.local(cwd, ".")
			}
			ents, err := os.ReadDir(dir)
			if err != nil {
				say("550 no such directory")
				continue
			}
			say("150 listing")
			dc, err := data()
			if err != nil {
				say("425 no data connection")
				continue
			}
			for _, e := range ents {
				fi, _ := e.Info()
				typ := "file"
				if e.IsDir() {
					typ = "dir"
				}
				_, _ = fmt.Fprintf(dc, "type=%s;size=%d;modify=%s; %s\r\n", typ, fi.Size(), fi.ModTime().UTC().Format("20060102150405"), e.Name())
			}
			_ = dc.Close()
			say("226 done")
		case "DELE":
			if err := os.Remove(s.local(cwd, arg)); err != nil {
				say("550 %v", err)
			} else {
				say("250 deleted")
			}
		case "RNFR":
			rnfr = s.local(cwd, arg)
			say("350 ready")
		case "RNTO":
			// Like many servers, refuse to rename over an existing file.
			if _, err := os.Stat(s.local(cwd, arg)); err == nil {
				say("550 file exists")
			} else if err := os.Rename(rnfr, s.local(cwd, arg)); err != nil {
				say("550 %v", err)
			} else {
				say("250 renamed")
			}
		case "QUIT":
			say("221 bye")
			return
		default:
			say("502 not implemented")
		}
	}
}

func ftpConfig(s *ftpd, tlsMode string) Config {
	return Config{Host: "127.0.0.1", Port: s.port(), Username: "gonzbd", Path: "/gonzbd/backups", TLS: tlsMode}
}

// TestFTPDestination runs the contract over plain FTP, explicit FTPS and
// implicit FTPS, and checks certificate verification, pinning and the option
// to skip it.
func TestFTPDestination(t *testing.T) {
	ctx := context.Background()
	t.Run("plain", func(t *testing.T) {
		root := t.TempDir()
		s := startFTP(t, root, false, false)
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
			s := startFTP(t, t.TempDir(), true, mode == TLSImplicit)
			cfg := ftpConfig(s, mode)
			var seen string
			// By default a certificate the system does not trust is refused,
			// and its fingerprint is reported so it can be pinned.
			_, err := Open(ctx, KindFTP, cfg, Secrets{Password: "ftp-pass"}, Env{Observed: func(_, fp string) { seen = fp }})
			if err == nil || !strings.Contains(err.Error(), "not trusted") {
				t.Fatalf("an untrusted certificate: %v", err)
			}
			if seen != CertFingerprint(s.cert) {
				t.Fatalf("observed %q, want %q", seen, CertFingerprint(s.cert))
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
