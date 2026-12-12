// Package auth is UI authentication for gonzbd: a single admin user, cookie
// sessions and CSRF protection for the /api/v1 surface.
//
// Middleware wraps the whole mux. Paths under /api/v1/ need a session, except
// auth/session, auth/setup and auth/login. Everything else (the UI, static
// assets, /healthz/*, and the SABnzbd-compatible /api, which has its own API
// key) passes through untouched. State-changing /api/v1 requests must pass an
// Origin/Referer check and carry the session's X-CSRF-Token header.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/store"
)

const (
	// CookieName is the session cookie.
	CookieName = "gonzbd_session"
	// CSRFHeader carries the per-session CSRF token on state-changing requests.
	CSRFHeader = "X-CSRF-Token"

	apiPrefix       = "/api/v1/"
	minPasswordLen  = 8
	maxPasswordLen  = 1024
	defaultTTL      = 30 * 24 * time.Hour
	touchInterval   = time.Minute
	maxBodyBytes    = 16 << 10
	timeFormat      = time.RFC3339Nano
	pathSession     = "/api/v1/auth/session"
	pathSetup       = "/api/v1/auth/setup"
	pathLogin       = "/api/v1/auth/login"
	pathLogout      = "/api/v1/auth/logout"
	pathPassword    = "/api/v1/auth/password" //nolint:gosec // URL path, not a credential
	dummyHashPW     = "gonzbd-dummy-password" //nolint:gosec // fixed input for a throwaway timing-equalisation hash
	sessionTokenLen = 32
)

// Options configure a Service.
type Options struct {
	SessionTTL     time.Duration // default 30 days, sliding
	SecureCookie   bool          // set Secure on cookies (true behind TLS)
	TrustedOrigins []string      // extra allowed Origin values (reverse proxies); same-origin is always allowed
	BasePath       string        // optional URL prefix the app is served under, e.g. "/gonzbd"
	Now            func() time.Time
	Logger         *slog.Logger
	// OnSignIn, when set, is told about every sign-in attempt (the activity
	// log records it): who, from which address and browser, and whether it
	// worked. It must not block and never receives the password.
	OnSignIn func(SignIn)
}

// SignIn describes one sign-in attempt.
type SignIn struct {
	User    string
	IP      string
	Browser string // e.g. "Firefox on macOS"; "" when unknown
	OK      bool
}

// Service is the auth component.
type Service struct {
	st        *store.Store
	ttl       time.Duration
	secure    bool
	trusted   map[string]bool
	base      string
	now       func() time.Time
	log       *slog.Logger
	onSignIn  func(SignIn)
	limiter   *limiter
	dummyOnce sync.Once
	dummy     string // a valid hash verified when the username is wrong, to equalise timing
}

// dummyHash makes the timing-equalisation hash on first use, so start does not
// pay for (or keep) an argon2 buffer.
func (s *Service) dummyHash() string {
	s.dummyOnce.Do(func() { s.dummy, _ = hashPassword(dummyHashPW) })
	return s.dummy
}

// New builds a Service.
func New(st *store.Store, o Options) *Service {
	s := &Service{st: st, ttl: o.SessionTTL, secure: o.SecureCookie, now: o.Now, log: o.Logger,
		onSignIn: o.OnSignIn, trusted: map[string]bool{}}
	if s.ttl <= 0 {
		s.ttl = defaultTTL
	}
	if s.now == nil {
		s.now = time.Now
	}
	if s.log == nil {
		s.log = slog.Default()
	}
	for _, t := range o.TrustedOrigins {
		s.trusted[strings.TrimRight(strings.ToLower(t), "/")] = true
	}
	if b := strings.Trim(o.BasePath, "/"); b != "" {
		s.base = "/" + b
	}
	s.limiter = newLimiter(s.now)
	return s
}

type sessionInfo struct {
	tokenHash string
	csrf      string
}

type ctxKey struct{}

// Routes registers the auth endpoints.
func (s *Service) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET "+pathSession, http.HandlerFunc(s.handleSession))
	mux.Handle("POST "+pathSetup, http.HandlerFunc(s.handleSetup))
	mux.Handle("POST "+pathLogin, http.HandlerFunc(s.handleLogin))
	mux.Handle("POST "+pathLogout, http.HandlerFunc(s.handleLogout))
	mux.Handle("POST "+pathPassword, http.HandlerFunc(s.handlePassword))
}

// Middleware enforces authentication and CSRF protection.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, s.base)
		if !strings.HasPrefix(path, apiPrefix) {
			next.ServeHTTP(w, r)
			return
		}
		exempt := path == pathSession || path == pathSetup || path == pathLogin
		hasUser, err := s.hasUser(r.Context())
		if err != nil {
			s.log.Error("auth: user lookup", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !hasUser && path != pathSession && path != pathSetup {
			writeError(w, http.StatusForbidden, "setup required")
			return
		}
		if exempt {
			next.ServeHTTP(w, r)
			return
		}
		sess, ok := s.lookupSession(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if stateChanging(r.Method) {
			if !s.sameOrigin(r) {
				writeError(w, http.StatusForbidden, "cross-site request rejected")
				return
			}
			got := r.Header.Get(CSRFHeader)
			if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(sess.csrf)) != 1 {
				writeError(w, http.StatusForbidden, "invalid CSRF token")
				return
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, sess)))
	})
}

func stateChanging(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}

// sameOrigin applies the origin check: Origin, or Referer when Origin is
// absent, must match the request host or a trusted origin. Neither header
// means rejection. The scheme is not compared against the request because
// behind a TLS-terminating proxy it is unknowable here; the host is.
func (s *Service) sameOrigin(r *http.Request) bool {
	raw := r.Header.Get("Origin")
	if raw == "" {
		raw = r.Header.Get("Referer")
	}
	if raw == "" || raw == "null" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	return s.trusted[strings.ToLower(u.Scheme+"://"+u.Host)]
}

func (s *Service) hasUser(ctx context.Context) (bool, error) {
	var n int
	if err := s.st.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM auth_users`).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

func hashToken(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func randomToken() (string, error) {
	b := make([]byte, sessionTokenLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// lookupSession validates the cookie and slides the expiry.
func (s *Service) lookupSession(r *http.Request) (sessionInfo, bool) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return sessionInfo{}, false
	}
	th := hashToken(c.Value)
	var csrf, lastSeen, expires string
	err = s.st.Read().QueryRowContext(r.Context(),
		`SELECT csrf_token, last_seen, expires_at FROM auth_sessions WHERE token_hash = ?`, th).
		Scan(&csrf, &lastSeen, &expires)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			s.log.Error("auth: session lookup", "err", err)
		}
		return sessionInfo{}, false
	}
	now := s.now()
	exp, err := time.Parse(timeFormat, expires)
	if err != nil || !now.Before(exp) {
		return sessionInfo{}, false
	}
	if seen, err := time.Parse(timeFormat, lastSeen); err != nil || now.Sub(seen) >= touchInterval {
		newExp := now.Add(s.ttl).UTC().Format(timeFormat)
		err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
			_, err := tx.ExecContext(r.Context(),
				`UPDATE auth_sessions SET last_seen = ?, expires_at = ? WHERE token_hash = ?`,
				now.UTC().Format(timeFormat), newExp, th)
			return err
		})
		if err != nil {
			s.log.Warn("auth: slide session", "err", err)
		}
	}
	return sessionInfo{tokenHash: th, csrf: csrf}, true
}

// createSession stores a new session and sets the cookie.
func (s *Service) createSession(ctx context.Context, w http.ResponseWriter, r *http.Request) (sessionInfo, error) {
	tok, err := randomToken()
	if err != nil {
		return sessionInfo{}, err
	}
	csrf, err := randomToken()
	if err != nil {
		return sessionInfo{}, err
	}
	now := s.now().UTC()
	sess := sessionInfo{tokenHash: hashToken(tok), csrf: csrf}
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		// Opportunistic cleanup of expired sessions.
		if _, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE expires_at <= ?`, now.Format(timeFormat)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO auth_sessions(token_hash, csrf_token, created_at, last_seen, expires_at) VALUES(?,?,?,?,?)`,
			sess.tokenHash, csrf, now.Format(timeFormat), now.Format(timeFormat), now.Add(s.ttl).Format(timeFormat))
		return err
	})
	if err != nil {
		return sessionInfo{}, err
	}
	http.SetCookie(w, s.cookie(r, tok, int(s.ttl.Seconds())))
	return sess, nil
}

// cookie builds the session cookie. Secure is set when configured, or when
// the request arrived over HTTPS (directly or via a trusted proxy). The
// cookie is scoped to the base path, so it is not sent to other apps on
// the same host.
func (s *Service) cookie(r *http.Request, value string, maxAge int) *http.Cookie {
	path := s.base + "/"
	return &http.Cookie{Name: CookieName, Value: value, Path: path, HttpOnly: true, //nolint:gosec // Secure follows the request: plain HTTP must work behind no TLS
		SameSite: http.SameSiteLaxMode, Secure: s.secure || httpserver.Secure(r), MaxAge: maxAge}
}

type sessionResponse struct {
	Authenticated bool   `json:"authenticated"`
	SetupRequired bool   `json:"setupRequired"`
	Username      string `json:"username"`
	CSRFToken     string `json:"csrfToken"`
}

func (s *Service) username(ctx context.Context) (string, error) {
	var u string
	err := s.st.Read().QueryRowContext(ctx, `SELECT username FROM auth_users WHERE id = 1`).Scan(&u)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return u, err
}

func (s *Service) handleSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, err := s.username(r.Context())
	if err != nil {
		s.log.Error("auth: user lookup", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	resp := sessionResponse{SetupRequired: user == ""}
	if user != "" {
		if sess, ok := s.lookupSession(r); ok {
			resp.Authenticated, resp.Username, resp.CSRFToken = true, user, sess.csrf
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Service) handleSetup(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(r) {
		writeError(w, http.StatusForbidden, "cross-site request rejected")
		return
	}
	var c credentials
	if !decode(w, r, &c) {
		return
	}
	c.Username = strings.TrimSpace(c.Username)
	if c.Username == "" || len(c.Username) > 128 {
		writeError(w, http.StatusBadRequest, "username is required")
		return
	}
	if msg := checkPassword(c.Password); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if has, err := s.hasUser(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	} else if has {
		writeError(w, http.StatusConflict, "setup already completed")
		return
	}
	hash, err := hashPassword(c.Password)
	if err != nil {
		s.log.Error("auth: hash", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	now := s.now().UTC().Format(timeFormat)
	errExists := errors.New("exists")
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM auth_users`).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return errExists
		}
		_, err := tx.ExecContext(r.Context(),
			`INSERT INTO auth_users(id, username, password_hash, created_at, updated_at) VALUES(1,?,?,?,?)`,
			c.Username, hash, now, now)
		return err
	})
	if errors.Is(err, errExists) {
		writeError(w, http.StatusConflict, "setup already completed")
		return
	}
	if err != nil {
		s.log.Error("auth: setup", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	s.startSession(w, r, c.Username)
}

func (s *Service) startSession(w http.ResponseWriter, r *http.Request, user string) {
	sess, err := s.createSession(r.Context(), w, r)
	if err != nil {
		s.log.Error("auth: create session", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, sessionResponse{Authenticated: true, Username: user, CSRFToken: sess.csrf})
}

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(r) {
		writeError(w, http.StatusForbidden, "cross-site request rejected")
		return
	}
	ip := clientIP(r)
	if wait := s.limiter.blockedFor(ip); wait > 0 {
		w.Header().Set("Retry-After", fmt.Sprint(int(wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "too many failed attempts, try again later")
		return
	}
	var c credentials
	if !decode(w, r, &c) {
		return
	}
	var user, hash string
	err := s.st.Read().QueryRowContext(r.Context(), `SELECT username, password_hash FROM auth_users WHERE id = 1`).Scan(&user, &hash)
	known := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.log.Error("auth: login lookup", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !known {
		hash = s.dummyHash()
	}
	ok, _ := verifyPassword(c.Password, hash)
	userOK := subtle.ConstantTimeCompare([]byte(c.Username), []byte(user)) == 1
	if !known || !ok || !userOK {
		s.limiter.fail(ip)
		s.signedIn(r, c.Username, false)
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	s.limiter.reset(ip)
	if needsRehash(hash) {
		s.rehash(r.Context(), c.Password)
	}
	s.signedIn(r, user, true)
	s.startSession(w, r, user)
}

func (s *Service) signedIn(r *http.Request, user string, ok bool) {
	if s.onSignIn != nil {
		s.onSignIn(SignIn{User: user, IP: clientIP(r), Browser: BrowserLabel(r.UserAgent()), OK: ok})
	}
}

// BrowserLabel names the browser and system of a User-Agent for display,
// e.g. "Firefox on macOS"; it returns "" when it recognises neither.
func BrowserLabel(ua string) string {
	br := ""
	for _, b := range []struct{ token, name string }{
		{"Edg/", "Edge"}, {"OPR/", "Opera"}, {"Firefox/", "Firefox"}, {"Chrome/", "Chrome"},
		{"Safari/", "Safari"}, {"curl/", "curl"},
	} {
		if strings.Contains(ua, b.token) {
			br = b.name
			break
		}
	}
	system := ""
	for _, o := range []struct{ token, name string }{
		{"iPhone", "iOS"}, {"iPad", "iPadOS"}, {"Android", "Android"}, {"Mac OS X", "macOS"},
		{"Windows", "Windows"}, {"Linux", "Linux"},
	} {
		if strings.Contains(ua, o.token) {
			system = o.name
			break
		}
	}
	switch {
	case br != "" && system != "":
		return br + " on " + system
	case br != "":
		return br
	}
	return system
}

// rehash stores pw under the current argon2 parameters. A failure is logged
// and ignored: the old hash still verifies.
func (s *Service) rehash(ctx context.Context, pw string) {
	newHash, err := hashPassword(pw)
	if err == nil {
		err = s.st.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE auth_users SET password_hash = ?, updated_at = ? WHERE id = 1`,
				newHash, s.now().UTC().Format(timeFormat))
			return err
		})
	}
	if err != nil {
		s.log.Warn("auth: rehash password", "err", err)
	}
}

func (s *Service) handleLogout(w http.ResponseWriter, r *http.Request) {
	if sess, ok := r.Context().Value(ctxKey{}).(sessionInfo); ok {
		err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
			_, err := tx.ExecContext(r.Context(), `DELETE FROM auth_sessions WHERE token_hash = ?`, sess.tokenHash)
			return err
		})
		if err != nil {
			s.log.Error("auth: logout", "err", err)
		}
	}
	http.SetCookie(w, s.cookie(r, "", -1))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handlePassword(w http.ResponseWriter, r *http.Request) {
	sess, ok := r.Context().Value(ctxKey{}).(sessionInfo)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var req struct {
		Current string `json:"currentPassword"`
		New     string `json:"newPassword"`
	}
	if !decode(w, r, &req) {
		return
	}
	if msg := checkPassword(req.New); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	var hash string
	if err := s.st.Read().QueryRowContext(r.Context(), `SELECT password_hash FROM auth_users WHERE id = 1`).Scan(&hash); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if match, _ := verifyPassword(req.Current, hash); !match {
		writeError(w, http.StatusForbidden, "current password is incorrect")
		return
	}
	newHash, err := hashPassword(req.New)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(r.Context(), `UPDATE auth_users SET password_hash = ?, updated_at = ? WHERE id = 1`,
			newHash, s.now().UTC().Format(timeFormat)); err != nil {
			return err
		}
		// A password change signs out every other session.
		_, err := tx.ExecContext(r.Context(), `DELETE FROM auth_sessions WHERE token_hash <> ?`, sess.tokenHash)
		return err
	})
	if err != nil {
		s.log.Error("auth: change password", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func checkPassword(pw string) string {
	switch {
	case len(pw) < minPasswordLen:
		return fmt.Sprintf("password must be at least %d characters", minPasswordLen)
	case len(pw) > maxPasswordLen:
		return "password is too long"
	}
	return ""
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}

// clientIP is the client address as resolved by the HTTP server: the TCP
// peer, or the forwarded address when the peer is a trusted proxy.
// Forwarded headers from anyone else are ignored: they are client-controlled
// and would defeat the rate limit.
func clientIP(r *http.Request) string { return httpserver.ClientIP(r) }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
