// Package nntp is a minimal NNTP client for fetching article bodies.
package nntp

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/piwi3910/gonzbd/internal/dl"
)

// ErrArticleNotFound is returned (wrapped) for the replies that say an article
// is not there: 430 and 423, 451 (a takedown: some providers answer "451 0
// <id>" for an article they removed) and 411. SABnzbd treats the same four as
// "article missing" (sabnzbd/newswrapper.py: `status_code in (411, 423, 430,
// 451)`).
var ErrArticleNotFound = errors.New("nntp: article not found")

// Config describes one server to connect to.
type Config struct {
	Host string
	Port int
	TLS  bool
	// InsecureSkipVerify disables certificate validation. Off by default.
	InsecureSkipVerify bool
	// RootCAs overrides the system roots when validating the server.
	RootCAs            *x509.CertPool
	Username, Password string
	// DialTimeout bounds connecting, the TLS handshake, greeting and
	// authentication. IOTimeout bounds each command round trip. Zero means
	// no limit beyond the context.
	DialTimeout, IOTimeout time.Duration
	// OnTLS, when set, receives the connection state once the TLS handshake
	// succeeded (version and peer certificates), for connection tests.
	OnTLS func(tls.ConnectionState)
	// IPVersion restricts the address family: 4 or 6; 0 means either.
	IPVersion int
	// Proxy is a SOCKS5 proxy address (socks5://[user:password@]host:port);
	// "" connects directly. TLS runs end to end through it and the server
	// certificate is checked against Host, not the proxy.
	Proxy string
	// OnConnect, when set, is told how the connection was made.
	OnConnect func(ConnInfo)
	// Control, when set, is the dialer's Control hook for the socket gonzbd
	// opens (to the server, or to the proxy), for DSCP marking (GONZBD-258).
	// Nil uses the hook set with SetDefaultControl.
	Control func(network, address string, c syscall.RawConn) error
}

var defaultControl atomic.Pointer[func(network, address string, c syscall.RawConn) error]

// SetDefaultControl sets the Control hook of every connection whose Config
// has none, so each NNTP connection is marked wherever it is made from. It
// is read at each dial, so a change applies to new connections.
func SetDefaultControl(fn func(network, address string, c syscall.RawConn) error) {
	if fn == nil {
		defaultControl.Store(nil)
		return
	}
	defaultControl.Store(&fn)
}

func (c Config) control() func(network, address string, c syscall.RawConn) error {
	if c.Control != nil {
		return c.Control
	}
	if f := defaultControl.Load(); f != nil {
		return *f
	}
	return nil
}

// Error is a negative or unexpected reply from the server.
type Error struct {
	Code int
	Msg  string
	// Auth is set when the reply came while authenticating.
	Auth bool
	// Cmd and ID name the request the reply answered ("BODY", the message id
	// without brackets) when it was an article request; empty otherwise.
	Cmd, ID string
}

// isCmd500 reports whether e is a 500 reply to an article request: the server
// answered a complete status line, so the connection is still in step, and a
// repeat of the request often works (some providers answer 500 for a random
// request).
func (e *Error) isCmd500() bool {
	return e.Code == 500 && (e.Cmd == "BODY" || e.Cmd == "ARTICLE")
}

func (e *Error) Error() string { return fmt.Sprintf("nntp: %d %s", e.Code, e.Msg) }

// Unwrap maps "no such article" replies to ErrArticleNotFound.
func (e *Error) Unwrap() error {
	if IsNotFoundCode(e.Code) {
		return ErrArticleNotFound
	}
	return nil
}

// IsNotFoundCode reports whether an NNTP reply code means the server does not
// have the article: 430 and 423 (no such article), 451 (removed, a takedown)
// and 411. None of them is transient, and none says the server is unwell.
func IsNotFoundCode(code int) bool {
	return code == 430 || code == 423 || code == 451 || code == 411
}

// IsRemoved reports whether err is a 451 reply, an article the provider
// removed (a takedown), for diagnostics; it is a kind of ErrArticleNotFound.
func IsRemoved(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == 451
}

// IsAuthError reports whether err means the credentials were missing or
// rejected: 480, 481, 482, or 502 while authenticating.
func IsAuthError(err error) bool {
	var e *Error
	if !errors.As(err, &e) {
		return false
	}
	return e.Code == 480 || e.Code == 481 || e.Code == 482 || (e.Code == 502 && e.Auth)
}

// IsTransient reports whether retrying later, possibly on a new connection,
// can succeed: timeouts, resets, EOF mid-response, and 400, 502 (connection
// limit) and 503 replies, and a 500 reply to BODY or ARTICLE. Cancellation and the not-found replies (430, 451, ...) are not transient.
func IsTransient(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, ErrArticleNotFound) {
		return false
	}
	var e *Error
	if errors.As(err, &e) {
		return e.Code == 400 || e.Code == 503 || (e.Code == 502 && !e.Auth) || e.isCmd500()
	}
	var ne net.Error
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, context.DeadlineExceeded) || errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.EPIPE) || errors.Is(err, net.ErrClosed) || errors.As(err, &ne)
}

// IsCommand500 reports whether err is a 500 reply to an article request, which
// the pool already retried (BODY, then ARTICLE).
func IsCommand500(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.isCmd500()
}

// IsConnectionError reports a failure of the connection itself — dial
// refused or timed out, reset, EOF, I/O timeout — as opposed to any reply of
// the server (which proves it is reachable) or a cancellation.
func IsConnectionError(err error) bool {
	var e *Error
	return err != nil && !errors.As(err, &e) && IsTransient(err)
}

// Conn is one NNTP connection. It is not safe for concurrent use.
type Conn struct {
	nc  net.Conn
	rd  *reader
	cfg Config
	cmd []byte // reused command buffer
	// broken is set when the stream may be out of step (I/O error or
	// cancellation); every later call fails fast.
	broken error
}

// Dial connects, reads the greeting and authenticates if a username is set.
func Dial(ctx context.Context, c Config) (*Conn, error) {
	if c.DialTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.DialTimeout)
		defer cancel()
	}
	nc, info, err := dialTransport(ctx, c)
	if err != nil {
		return nil, err
	}
	if c.OnConnect != nil {
		c.OnConnect(info)
	}
	if c.TLS {
		tc := tls.Client(nc, &tls.Config{
			ServerName:         c.Host,
			RootCAs:            c.RootCAs,
			InsecureSkipVerify: c.InsecureSkipVerify, //nolint:gosec // explicit opt-in per server config
			MinVersion:         tls.VersionTLS12,
		})
		if err := tc.HandshakeContext(ctx); err != nil {
			_ = nc.Close()
			return nil, err
		}
		nc = tc
		if c.OnTLS != nil {
			c.OnTLS(tc.ConnectionState())
		}
	}
	conn := &Conn{nc: nc, rd: newReader(nc), cfg: c, cmd: make([]byte, 0, 256)}
	if err := conn.handshake(ctx); err != nil {
		_ = nc.Close()
		return nil, err
	}
	return conn, nil
}

func (c *Conn) handshake(ctx context.Context) error {
	stop, err := c.arm(ctx, c.cfg.DialTimeout)
	if err != nil {
		return err
	}
	defer stop()
	code, msg, err := c.rd.readStatus()
	if err != nil {
		return c.fail(ctx, err)
	}
	if code != 200 && code != 201 {
		return &Error{Code: code, Msg: msg}
	}
	if c.cfg.Username == "" {
		return nil
	}
	if code, msg, err = c.roundTrip("AUTHINFO USER ", c.cfg.Username); err != nil {
		return c.fail(ctx, err)
	}
	if code == 381 {
		if code, msg, err = c.roundTrip("AUTHINFO PASS ", c.cfg.Password); err != nil {
			return c.fail(ctx, err)
		}
	}
	if code != 281 {
		return &Error{Code: code, Msg: msg, Auth: true}
	}
	return nil
}

// arm sets the I/O deadline for the next operation from the context and the
// per-operation timeout, and makes a context cancellation interrupt blocked
// I/O. The returned stop must be called when the operation ends.
func (c *Conn) arm(ctx context.Context, timeout time.Duration) (stop func(), err error) {
	if c.broken != nil {
		return nil, c.broken
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var dl time.Time
	if timeout > 0 {
		dl = time.Now().Add(timeout)
	}
	if d, ok := ctx.Deadline(); ok && (dl.IsZero() || d.Before(dl)) {
		dl = d
	}
	_ = c.nc.SetDeadline(dl)
	unhook := context.AfterFunc(ctx, func() { _ = c.nc.SetDeadline(time.Unix(1, 0)) })
	return func() { unhook() }, nil
}

// fail records an I/O failure: the stream is no longer trustworthy.
func (c *Conn) fail(ctx context.Context, err error) error {
	if cerr := ctx.Err(); cerr != nil && !errors.Is(err, io.EOF) {
		err = cerr
	} else if d, ok := ctx.Deadline(); ok && !time.Now().Before(d) {
		// The socket deadline can fire a moment before the context timer.
		err = context.DeadlineExceeded
	}
	c.broken = err
	return err
}

// send writes one command line. Splitting it from the reply read is what lets
// a pipelining layer queue several commands before reading any reply.
func (c *Conn) send(parts ...string) error {
	c.cmd = c.cmd[:0]
	for _, p := range parts {
		c.cmd = append(c.cmd, p...)
	}
	c.cmd = append(c.cmd, '\r', '\n')
	_, err := c.nc.Write(c.cmd)
	return err
}

func (c *Conn) roundTrip(parts ...string) (int, string, error) {
	if err := c.send(parts...); err != nil {
		return 0, "", err
	}
	return c.rd.readStatus()
}

func validID(id string) error {
	if id == "" || strings.ContainsAny(id, "<> \t\r\n") {
		return fmt.Errorf("nntp: invalid message id %q", id)
	}
	return nil
}

// command runs "VERB <id>" and checks the status against ok.
func (c *Conn) command(ctx context.Context, verb, id string, ok int) (stop func(), err error) {
	if err := validID(id); err != nil {
		return nil, err
	}
	stop, err = c.arm(ctx, c.cfg.IOTimeout)
	if err != nil {
		return nil, err
	}
	code, msg, err := c.roundTrip(verb, " <", id, ">")
	if err != nil {
		stop()
		return nil, c.fail(ctx, err)
	}
	if code != ok {
		stop()
		return nil, &Error{Code: code, Msg: msg, Cmd: verb, ID: id}
	}
	return stop, nil
}

// Body fetches an article body, appends it to dst and returns the result. The
// body is dot-unstuffed, every line ends in CRLF and the terminating ".\r\n"
// is removed. messageID is given without angle brackets.
func (c *Conn) Body(ctx context.Context, messageID string, dst []byte) ([]byte, error) {
	stop, err := c.command(ctx, "BODY", messageID, 222)
	if err != nil {
		return dst, err
	}
	defer stop()
	out, err := c.rd.readBody(dst)
	if err != nil {
		return dst, c.fail(ctx, err)
	}
	return out, nil
}

// BodyStream is Body for a decoder: the raw body goes to d as it is received
// and nothing is buffered here (see dl.StreamFetcher).
func (c *Conn) BodyStream(ctx context.Context, messageID string, d dl.BodyDecoder) error {
	stop, err := c.command(ctx, "BODY", messageID, 222)
	if err != nil {
		return err
	}
	defer stop()
	if _, err := c.rd.readStream(d); err != nil {
		return c.fail(ctx, err)
	}
	return nil
}

// Stat checks that an article exists without transferring it.
func (c *Conn) Stat(ctx context.Context, messageID string) error {
	stop, err := c.command(ctx, "STAT", messageID, 223)
	if err != nil {
		return err
	}
	stop()
	return nil
}

// Date asks the server for its clock (RFC 3977 DATE, reply 111 with
// yyyymmddhhmmss in UTC).
func (c *Conn) Date(ctx context.Context) (time.Time, error) {
	stop, err := c.arm(ctx, c.cfg.IOTimeout)
	if err != nil {
		return time.Time{}, err
	}
	defer stop()
	code, msg, err := c.roundTrip("DATE")
	if err != nil {
		return time.Time{}, c.fail(ctx, err)
	}
	if code != 111 {
		return time.Time{}, &Error{Code: code, Msg: msg}
	}
	t, err := time.ParseInLocation("20060102150405", strings.TrimSpace(msg), time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("nntp: unreadable DATE reply %q", msg)
	}
	return t, nil
}

// Close says goodbye on a healthy connection and closes it.
func (c *Conn) Close() error {
	if c.broken == nil {
		_ = c.nc.SetWriteDeadline(time.Now().Add(time.Second))
		_ = c.send("QUIT")
	}
	return c.nc.Close()
}
