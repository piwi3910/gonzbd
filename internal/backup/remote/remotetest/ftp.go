// Package remotetest holds in-process FTP, FTPS, SFTP, WebDAV and S3 servers for tests of everything
// that reads or writes remote files. They serve a real directory (or an in-memory bucket), speak
// enough of each protocol for the clients in package remote and need no network.
package remotetest

import (
	"bufio"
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
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// FTPServer is a small in-process FTP server: enough of RFC 959, 2428 (EPSV),
// 3659 (MLSD) and 4217 (AUTH TLS, implicit TLS) for the client.
type FTPServer struct {
	root     string
	ln       net.Listener
	tls      *tls.Config
	implicit bool
	// Cert is the server certificate of an FTPS server.
	Cert *x509.Certificate

	mu      sync.Mutex
	offsets []int64
}

// RetrOffsets lists the REST offset of every RETR the server answered, in order.
func (s *FTPServer) RetrOffsets() []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]int64(nil), s.offsets...)
}

// SelfSigned returns a self-signed certificate for localhost and 127.0.0.1, valid for an hour.
func SelfSigned(t *testing.T) (tls.Certificate, *x509.Certificate) {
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

// StartFTP starts an FTP server on a loopback port that serves root; user gonzbd, password ftp-pass.
func StartFTP(t *testing.T, root string, withTLS, implicit bool) *FTPServer {
	t.Helper()
	s := &FTPServer{root: root, implicit: implicit}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if withTLS {
		c, leaf := SelfSigned(t)
		s.tls, s.Cert = &tls.Config{Certificates: []tls.Certificate{c}, MinVersion: tls.VersionTLS12}, leaf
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

// Port is the port the server listens on.
func (s *FTPServer) Port() int { return s.ln.Addr().(*net.TCPAddr).Port }

func (s *FTPServer) local(cwd, p string) string {
	if !strings.HasPrefix(p, "/") {
		p = path.Join(cwd, p)
	}
	return filepath.Join(s.root, filepath.FromSlash(path.Clean("/"+p)))
}

func (s *FTPServer) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	rd := bufio.NewReader(conn)
	say := func(f string, a ...any) { _, _ = fmt.Fprintf(conn, f+"\r\n", a...) }
	say("220 gonzbd test ftp")
	var (
		authed, dataTLS bool
		cwd             = "/"
		pasv            net.Listener
		rnfr            string
		rest            int64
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
			// Finish the handshake here, like a real server. A transfer that sends nothing (an empty
			// listing, a read at the end of a file) would otherwise close the socket with the client's
			// ClientHello still unread, which the kernel answers with a reset instead of a clean close.
			tc := tls.Server(c, s.tls)
			_ = tc.SetDeadline(time.Now().Add(5 * time.Second))
			if err := tc.Handshake(); err != nil {
				_ = c.Close()
				return nil, err
			}
			_ = tc.SetDeadline(time.Time{})
			c = tc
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
			say("211-features\r\n MLST type*;size*;modify*;\r\n REST STREAM\r\n UTF8\r\n211 end")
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
		case "REST":
			n, err := strconv.ParseInt(arg, 10, 64)
			if err != nil || n < 0 {
				say("501 bad offset")
				continue
			}
			rest = n
			say("350 restarting at %d", n)
		case "SIZE":
			fi, err := os.Stat(s.local(cwd, arg))
			if err != nil || fi.IsDir() {
				say("550 no such file")
				continue
			}
			say("213 %d", fi.Size())
		case "RETR":
			f, err := os.Open(s.local(cwd, arg))
			if err != nil {
				say("550 no such file")
				continue
			}
			if _, err := f.Seek(rest, io.SeekStart); err != nil {
				_ = f.Close()
				say("550 bad offset")
				continue
			}
			s.mu.Lock()
			s.offsets = append(s.offsets, rest)
			s.mu.Unlock()
			rest = 0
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
				if e.Type()&os.ModeSymlink != 0 {
					typ = "OS.unix=symlink"
				}
				_, _ = fmt.Fprintf(dc, "type=%s;size=%d;modify=%s; %s\r\n", typ, fi.Size(), fi.ModTime().UTC().Format("20060102150405"), e.Name())
			}
			_ = dc.Close()
			say("226 done")
		case "LIST":
			dir := s.local(cwd, ".")
			if a := strings.TrimSpace(strings.TrimPrefix(arg, "-a")); a != "" {
				dir = s.local(cwd, a)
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
				mode, name := "-rw-r--r--", e.Name()
				switch {
				case e.IsDir():
					mode = "drwxr-xr-x"
				case e.Type()&os.ModeSymlink != 0:
					mode = "lrwxrwxrwx"
					if to, err := os.Readlink(filepath.Join(dir, e.Name())); err == nil {
						name += " -> " + to
					}
				}
				_, _ = fmt.Fprintf(dc, "%s 1 owner group %d %s %s\r\n", mode, fi.Size(), fi.ModTime().UTC().Format("Jan 02 15:04"), name)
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
