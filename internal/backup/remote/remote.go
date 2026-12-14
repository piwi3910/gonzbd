// Package remote copies backup archives to places other than the local
// backup folder (GONZBD-213): a folder (a local disk, or an NFS or SMB share
// the operator mounted), SFTP, FTP and FTPS, SMB 2/3, S3-compatible object
// storage and WebDAV.
//
// Each destination is a Backend: write a file under a temporary name and
// rename it where the protocol allows, list, read and delete files in one
// directory (or one key prefix). The package knows nothing about backups:
// which files are gonzbd's own is decided by the caller.
//
// HTTP based destinations (S3, WebDAV) go through the outbound proxy given in
// Env. SFTP, FTP and SMB connect directly; their protocols are not carried by
// an HTTP proxy.
package remote

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// Kinds of destination.
const (
	KindFolder = "folder"
	KindSFTP   = "sftp"
	KindFTP    = "ftp"
	KindSMB    = "smb"
	KindS3     = "s3"
	KindWebDAV = "webdav"
)

// Kinds lists every kind, in the order Settings shows them.
var Kinds = []string{KindFolder, KindSFTP, KindFTP, KindSMB, KindS3, KindWebDAV}

// FTP transport security.
const (
	TLSNone     = "none"
	TLSExplicit = "explicit" // AUTH TLS on the control connection (FTPES)
	TLSImplicit = "implicit" // TLS from the first byte, usually port 990
)

// Config is what a destination needs besides its credentials. Which fields
// apply depends on the kind; none of them is a secret.
type Config struct {
	// Path is the folder (KindFolder, an absolute path), the remote directory
	// (SFTP, FTP, SMB) or the key prefix (S3). Empty means the root.
	Path     string `json:"path,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`

	// HostKey is the pinned SSH host key as its SHA-256 fingerprint
	// ("SHA256:..."), SFTP only.
	HostKey string `json:"host_key,omitempty"`

	// TLS is none, explicit or implicit (FTP). CertPin is the SHA-256
	// fingerprint (hex) of the one server certificate to trust instead of the
	// system roots; SkipVerify turns verification off (for a lab, never a
	// default). FTP and WebDAV over https use them.
	TLS        string `json:"tls,omitempty"`
	CertPin    string `json:"cert_pin,omitempty"`
	SkipVerify bool   `json:"skip_verify,omitempty"`

	// Share and Domain are the SMB share name and the NTLM domain.
	Share  string `json:"share,omitempty"`
	Domain string `json:"domain,omitempty"`

	// S3: Endpoint is a host or URL (empty means AWS), Region and Bucket
	// name the target, PathStyle addresses the bucket in the path instead of
	// the host name (MinIO and most self-hosted stores want it).
	Endpoint  string `json:"endpoint,omitempty"`
	Region    string `json:"region,omitempty"`
	Bucket    string `json:"bucket,omitempty"`
	PathStyle bool   `json:"path_style,omitempty"`
	AccessKey string `json:"access_key,omitempty"`

	// URL is the WebDAV collection to keep backups in.
	URL string `json:"url,omitempty"`
}

// Secrets are the credentials of a destination.
type Secrets struct {
	// Password is the account password (SFTP, FTP, SMB, WebDAV).
	Password string `json:"password,omitempty"`
	// PrivateKey is a PEM private key (SFTP) and KeyPassphrase decrypts it.
	PrivateKey    string `json:"private_key,omitempty"`
	KeyPassphrase string `json:"key_passphrase,omitempty"`
	// SecretKey is the S3 secret access key.
	SecretKey string `json:"secret_key,omitempty"`
}

// Values lists every non-empty secret, for redaction.
func (s Secrets) Values() []string {
	var out []string
	for _, v := range []string{s.Password, s.PrivateKey, s.KeyPassphrase, s.SecretKey} {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

// Env is what a destination takes from the running application.
type Env struct {
	// Proxy is the outbound proxy for HTTP based destinations; nil connects
	// directly (the environment's proxy variables still apply).
	Proxy func(*http.Request) (*url.URL, error)
	// Timeout bounds connecting and each request; zero means 30 seconds.
	Timeout time.Duration
	// AcceptUnpinned lets SFTP connect to a host whose key is not pinned yet
	// (the connection test); the key seen is reported through Observed.
	AcceptUnpinned bool
	// Observed is told what the server presented: the SSH host key
	// fingerprint, or the TLS leaf certificate's SHA-256 (hex).
	Observed func(kind, fingerprint string)
}

func (e Env) timeout() time.Duration {
	if e.Timeout > 0 {
		return e.Timeout
	}
	return 30 * time.Second
}

func (e Env) observe(kind, fp string) {
	if e.Observed != nil {
		e.Observed(kind, fp)
	}
}

// Observed kinds.
const (
	ObservedHostKey = "host_key"
	ObservedCert    = "certificate"
)

// Entry is one file in a destination.
type Entry struct {
	Name    string    `json:"name"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"`
}

// Backend is one open destination. Names are plain file names, never paths.
type Backend interface {
	// Put stores r as name. The file appears under its final name only once
	// it is complete (a temporary name and a rename, or one object PUT).
	Put(ctx context.Context, name string, r io.ReadSeeker) error
	// List returns the regular files of the destination, without temporary
	// ones (names that start with a dot).
	List(ctx context.Context) ([]Entry, error)
	// Open reads name.
	Open(ctx context.Context, name string) (io.ReadCloser, error)
	// Remove deletes name.
	Remove(ctx context.Context, name string) error
	Close() error
}

// TempName is the name a file has while it is being written.
func TempName(name string) string { return "." + name + ".part" }

// Open connects to the destination.
func Open(ctx context.Context, kind string, c Config, s Secrets, env Env) (Backend, error) {
	if err := Validate(kind, c, s); err != nil {
		return nil, err
	}
	switch kind {
	case KindFolder:
		return openFolder(c)
	case KindSFTP:
		return openSFTP(ctx, c, s, env)
	case KindFTP:
		return openFTP(ctx, c, s, env)
	case KindSMB:
		return openSMB(ctx, c, s, env)
	case KindS3:
		return openS3(c, s, env)
	case KindWebDAV:
		return openWebDAV(c, s, env)
	}
	return nil, fmt.Errorf("unknown destination kind %q", kind)
}

// FieldError names the field of a Config that is wrong.
type FieldError struct{ Field, Msg string }

func (e *FieldError) Error() string { return e.Msg }

func bad(field, msg string) error { return &FieldError{Field: field, Msg: msg} }

// Validate checks that c has what kind needs.
func Validate(kind string, c Config, s Secrets) error {
	needHost := func() error {
		if strings.TrimSpace(c.Host) == "" {
			return bad("host", "enter the server's host name or address")
		}
		if strings.ContainsAny(c.Host, "/ @") {
			return bad("host", "enter a host name or address without a scheme or path")
		}
		if c.Port < 0 || c.Port > 65535 {
			return bad("port", "the port must be between 1 and 65535")
		}
		return nil
	}
	switch kind {
	case KindFolder:
		if !path.IsAbs(c.Path) || strings.ContainsRune(c.Path, 0) {
			return bad("path", "use an absolute path, one that starts with /")
		}
	case KindSFTP:
		if err := needHost(); err != nil {
			return err
		}
		if c.Username == "" {
			return bad("username", "enter the user name")
		}
		if s.Password == "" && s.PrivateKey == "" {
			return bad("password", "enter a password or a private key")
		}
	case KindFTP:
		if err := needHost(); err != nil {
			return err
		}
		switch c.TLS {
		case "", TLSNone, TLSExplicit, TLSImplicit:
		default:
			return bad("tls", "choose none, explicit or implicit")
		}
		if c.CertPin != "" {
			if _, err := normalizePin(c.CertPin); err != nil {
				return bad("cert_pin", err.Error())
			}
		}
	case KindSMB:
		if err := needHost(); err != nil {
			return err
		}
		if strings.TrimSpace(c.Share) == "" || strings.ContainsAny(c.Share, `/\`) {
			return bad("share", "enter the share name, without slashes")
		}
		if c.Username == "" {
			return bad("username", "enter the user name")
		}
	case KindS3:
		if c.Bucket == "" || strings.ContainsAny(c.Bucket, "/ ") {
			return bad("bucket", "enter the bucket name")
		}
		if c.AccessKey == "" {
			return bad("access_key", "enter the access key")
		}
		if s.SecretKey == "" {
			return bad("secret_key", "enter the secret key")
		}
		if c.Endpoint != "" {
			if _, err := parseEndpoint(c.Endpoint); err != nil {
				return bad("endpoint", err.Error())
			}
		}
	case KindWebDAV:
		u, err := url.Parse(strings.TrimSpace(c.URL))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return bad("url", "enter the collection address, for example https://dav.example.com/backups")
		}
		if u.User != nil {
			return bad("url", "put the user name and password in their own fields, not in the address")
		}
		if c.CertPin != "" {
			if _, err := normalizePin(c.CertPin); err != nil {
				return bad("cert_pin", err.Error())
			}
		}
	default:
		return bad("kind", "choose one of folder, sftp, ftp, smb, s3 or webdav")
	}
	return nil
}

// Location is a short, secret-free description of where a destination
// writes, for lists and logs.
func Location(kind string, c Config) string {
	switch kind {
	case KindFolder:
		return c.Path
	case KindSFTP:
		return "sftp://" + hostPort(c.Host, c.Port, 22) + cleanDir(c.Path)
	case KindFTP:
		scheme := "ftp://"
		if c.TLS == TLSImplicit {
			scheme = "ftps://"
		}
		return scheme + hostPort(c.Host, c.Port, 0) + cleanDir(c.Path)
	case KindSMB:
		return `\\` + c.Host + `\` + c.Share + strings.ReplaceAll(cleanDir(c.Path), "/", `\`)
	case KindS3:
		return "s3://" + c.Bucket + "/" + strings.Trim(c.Path, "/")
	case KindWebDAV:
		u, err := url.Parse(c.URL)
		if err != nil {
			return ""
		}
		u.User, u.RawQuery, u.Fragment = nil, "", ""
		return u.String()
	}
	return ""
}

func hostPort(host string, port, def int) string {
	if port == 0 {
		port = def
	}
	if port == 0 {
		return host
	}
	return net.JoinHostPort(host, fmt.Sprint(port))
}

// cleanDir returns p as a clean slash path that starts with / ("" for the root).
func cleanDir(p string) string {
	p = path.Clean("/" + strings.TrimSpace(p))
	if p == "/" {
		return ""
	}
	return p
}

// Step is one stage of the connection test.
type Step struct {
	Name  string `json:"name"` // connect, write, read, delete
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// Probe proves b works: it writes a small file, reads it back, compares and
// deletes it. The file name never matches a backup name, so a failed probe
// leaves nothing retention could mistake for a backup.
func Probe(ctx context.Context, b Backend) []Step {
	var tok [6]byte
	_, _ = rand.Read(tok[:])
	name := ".gonzbd-probe-" + hex.EncodeToString(tok[:])
	payload := []byte("gonzbd backup destination test " + hex.EncodeToString(tok[:]))
	steps := []Step{{Name: "connect", OK: true}}
	fail := func(n string, err error) []Step { return append(steps, Step{Name: n, Error: err.Error()}) }
	if err := b.Put(ctx, name, bytes.NewReader(payload)); err != nil {
		return fail("write", err)
	}
	steps = append(steps, Step{Name: "write", OK: true})
	rc, err := b.Open(ctx, name)
	if err == nil {
		var got []byte
		got, err = io.ReadAll(io.LimitReader(rc, 1<<20))
		_ = rc.Close()
		if err == nil && !bytes.Equal(got, payload) {
			err = errors.New("the file read back is not what was written")
		}
	}
	if err != nil {
		_ = b.Remove(ctx, name)
		return fail("read", err)
	}
	steps = append(steps, Step{Name: "read", OK: true})
	if err := b.Remove(ctx, name); err != nil {
		return fail("delete", err)
	}
	return append(steps, Step{Name: "delete", OK: true})
}

// tlsConfig builds the client TLS configuration for FTP and WebDAV: system
// roots by default, one pinned certificate when CertPin is set, nothing with
// SkipVerify. The leaf certificate's fingerprint is reported through env.
func tlsConfig(host string, c Config, env Env) (*tls.Config, error) {
	var pin string
	if c.CertPin != "" {
		p, err := normalizePin(c.CertPin)
		if err != nil {
			return nil, err
		}
		pin = p
	}
	return &tls.Config{
		ServerName:         host,
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true, //nolint:gosec // verified in VerifyConnection below
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("the server presented no certificate")
			}
			leaf := cs.PeerCertificates[0]
			fp := CertFingerprint(leaf)
			env.observe(ObservedCert, fp)
			switch {
			case pin != "":
				if fp != pin {
					return fmt.Errorf("the server's certificate (SHA-256 %s) is not the pinned one", fp)
				}
				return nil
			case c.SkipVerify:
				return nil
			}
			opts := x509.VerifyOptions{DNSName: cs.ServerName, Intermediates: x509.NewCertPool()}
			for _, ic := range cs.PeerCertificates[1:] {
				opts.Intermediates.AddCert(ic)
			}
			if _, err := leaf.Verify(opts); err != nil {
				return fmt.Errorf("the server's certificate is not trusted (SHA-256 %s): %w; pin it to trust this one certificate", fp, err)
			}
			return nil
		},
	}, nil
}
