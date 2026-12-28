// Package auth is UI authentication for Gonzo: a single admin user, cookie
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

	"github.com/piwi3910/gonzo/internal/apikeys"
	"github.com/piwi3910/gonzo/internal/httpserver"
	"github.com/piwi3910/gonzo/internal/owner"
	"github.com/piwi3910/gonzo/internal/store"
)

const (
	// CookieName is the session cookie.
	CookieName = "gonzo_session"
	// CSRFHeader carries the per-session CSRF token on state-changing requests.
	CSRFHeader = "X-CSRF-Token"

	apiPrefix              = "/api/v1/"
	minPasswordLen         = 8
	maxPasswordLen         = 1024
	defaultTTL             = 24 * time.Hour // idle timeout of a session without "keep me signed in"
	rememberTTL            = 30 * 24 * time.Hour
	touchInterval          = time.Minute
	maxBodyBytes           = 16 << 10
	timeFormat             = time.RFC3339Nano
	pathSession            = "/api/v1/auth/session"
	pathSetup              = "/api/v1/auth/setup"
	pathLogin              = "/api/v1/auth/login"
	pathLogout             = "/api/v1/auth/logout"
	pathPasskeyLoginBegin  = "/api/v1/auth/passkeys/login/begin"  //nolint:gosec // URL path, not a credential
	pathPasskeyLoginFinish = "/api/v1/auth/passkeys/login/finish" //nolint:gosec // URL path, not a credential
	pathPassword           = "/api/v1/auth/password"              //nolint:gosec // URL path, not a credential
	dummyHashPW            = "gonzo-dummy-password"               //nolint:gosec // fixed input for a throwaway timing-equalisation hash
	sessionTokenLen        = 32
)

// Options configure a Service.
type Options struct {
	SessionTTL     time.Duration // idle timeout, default 24 hours, sliding
	RememberTTL    time.Duration // idle timeout with "keep me signed in", default 30 days
	PublicURL      string        // scheme://host[:port] users reach Gonzo at; the WebAuthn relying party
	SecureCookie   bool          // set Secure on cookies (true behind TLS)
	TrustedOrigins []string      // extra allowed Origin values (reverse proxies); same-origin is always allowed
	BasePath       string        // optional URL prefix the app is served under, e.g. "/gonzo"
	Now            func() time.Time
	Logger         *slog.Logger
	// OnSignIn, when set, is told about every sign-in attempt (the activity
	// log records it): who, from which address and browser, and whether it
	// worked. It must not block and never receives the password.
	OnSignIn func(SignIn)
	// OnPasskey, when set, is told when a user adds or removes a passkey. It
	// must not block.
	OnPasskey func(PasskeyChange)
	// OnIdleTimeout, when set, is told when an admin changes the idle
	// timeout. It must not block.
	OnIdleTimeout func(IdleTimeoutChange)

	// Keys, when set, lets the per-app API keys (the SABnzbd keys and the client keys) call
	// /api/v1 within their scope (GONZBD-214).
	Keys *apikeys.Repo
	// RatePerSecond and RateBurst limit each token or key on /api/v1 with a token bucket:
	// DefaultRate and DefaultBurst when zero.
	RatePerSecond float64
	RateBurst     int
	// OnAPICall, when set, is told about every state-changing call made with a token or key,
	// and about refused ones (the activity log records them with the credential). It must not
	// block and never receives the secret.
	OnAPICall func(APICall)
	// OnToken, when set, is told when a personal token is made or revoked. It must not block.
	OnToken func(TokenChange)
	// PluginKeys, when set, lets a plugin's key (GONZBD-197) call the part of the API its
	// capabilities allow; see PluginKeyResolver.
	PluginKeys PluginKeyResolver
}

// PasskeyChange describes a passkey being added or removed.
type PasskeyChange struct {
	User    string
	Name    string // the name the user gave the passkey
	Added   bool   // false: removed
	IP      string
	Browser string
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
	st         *store.Store
	ttl        time.Duration
	rememberT  time.Duration
	publicURL  string
	chal       *challenges
	secure     bool
	trusted    map[string]bool
	base       string
	now        func() time.Time
	log        *slog.Logger
	onSignIn   func(SignIn)
	onPasskey  func(PasskeyChange)
	onIdle     func(IdleTimeoutChange)
	idle       idleState
	limiter    *limiter
	keys       *apikeys.Repo
	pluginKeys PluginKeyResolver
	limits     *buckets // per token or key (GONZBD-214)
	failures   *buckets // per address, for credentials nobody holds
	onAPICall  func(APICall)
	onToken    func(TokenChange)
	signer     *StreamSigner     // signed stream links (GONZBD-205)
	cats       *owner.Categories // the categories each user may use (GONZBD-241)
	touchMu    sync.Mutex
	touched    map[string]time.Time // last use of each token written to the database
	dummyOnce  sync.Once
	dummy      string // a valid hash verified when the username is wrong, to equalise timing

	pushActionState // the signing secret of push action tokens (GONZBD-239)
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
		onSignIn: o.OnSignIn, onPasskey: o.OnPasskey, onIdle: o.OnIdleTimeout, trusted: map[string]bool{}}
	s.rememberT, s.publicURL = o.RememberTTL, strings.TrimRight(o.PublicURL, "/")
	if s.ttl <= 0 {
		s.ttl = defaultTTL
	}
	if s.rememberT <= 0 {
		s.rememberT = rememberTTL
	}
	if s.now == nil {
		s.now = time.Now
	}
	s.loadIdle()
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
	s.chal = newChallenges(s.now)
	s.keys, s.onAPICall, s.onToken, s.touched = o.Keys, o.OnAPICall, o.OnToken, map[string]time.Time{}
	s.pluginKeys = o.PluginKeys
	s.signer = s.loadStreamSigner()
	s.cats = owner.NewCategories(st)
	rate, burst := o.RatePerSecond, float64(o.RateBurst)
	if rate <= 0 {
		rate = DefaultRate
	}
	if burst < 1 {
		burst = DefaultBurst
	}
	s.limits = newBuckets(s.now, rate, burst)
	s.failures = newBuckets(s.now, failRate, failBurst)
	return s
}

// Role is what a user may do: admins change anything, users add downloads and manage their own
// (GONZBD-241), viewers read.
type Role string

// Roles.
const (
	RoleAdmin  Role = "admin"
	RoleUser   Role = "user"
	RoleViewer Role = "viewer"
)

// User is the signed-in user of a request.
type User struct {
	ID        int64
	Username  string
	Role      Role
	TokenOnly bool // a kiosk account: signs in with a token, has no password, passkey or two-factor codes
}

type sessionInfo struct {
	tokenHash string
	csrf      string
	sessionID string
	remember  bool
	touched   bool // the expiry was slid by this request
	user      User
}

type ctxKey struct{}

// FromContext returns the user the auth middleware signed in for the request.
func FromContext(ctx context.Context) (User, bool) {
	if sess, ok := ctx.Value(ctxKey{}).(sessionInfo); ok {
		return sess.user, true
	}
	// A personal token acts as its user; a per-app key has no user.
	if p, ok := ctx.Value(principalKey{}).(principal); ok && p.hasUser {
		return p.user, true
	}
	return User{}, false
}

// Routes registers the auth endpoints.
func (s *Service) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET "+pathSession, http.HandlerFunc(s.handleSession))
	mux.Handle("POST "+pathSetup, http.HandlerFunc(s.handleSetup))
	mux.Handle("POST "+pathLogin, http.HandlerFunc(s.handleLogin))
	mux.Handle("POST "+pathLogout, http.HandlerFunc(s.handleLogout))
	mux.Handle("POST "+pathPassword, http.HandlerFunc(s.handlePassword))
	s.usersRoutes(mux)
	s.sessionsRoutes(mux)
	s.idleRoutes(mux)
	s.totpRoutes(mux)
	s.passkeyRoutes(mux)
	s.tokensRoutes(mux)
}

// Middleware enforces authentication, CSRF protection and roles.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, s.base)
		if !strings.HasPrefix(path, apiPrefix) {
			next.ServeHTTP(w, r)
			return
		}
		exempt := exemptPath(path)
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
		// A signed stream link (GONZBD-205) is its own proof for one file of one job.
		if s.serveSignedStream(w, r, next, path) {
			return
		}
		// A token or key (GONZBD-214) is checked instead of a session: no cookie, so no CSRF.
		if secret, inHeader := bearer(r); secret != "" {
			if s.serveCredential(w, r, next, path, secret, inHeader) {
				return
			}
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
		// A kiosk has no sign-in of its own to manage: no password, two-factor
		// codes or passkeys, whatever a handler would allow.
		if sess.user.TokenOnly && manageOwnSignIn(r.Method, path) {
			writeError(w, http.StatusForbidden, "a token-only account has no password, two-factor codes or passkeys")
			return
		}
		// The one place roles are enforced: no handler checks them itself.
		switch {
		case sess.user.Role == RoleAdmin:
		case sess.user.Role == RoleUser:
			if !userMay(r.Method, path) {
				writeError(w, http.StatusForbidden, "this account may add and manage its own downloads only: it cannot change settings, servers, accounts or anything else")
				return
			}
		case !viewerMay(r.Method, path):
			writeError(w, http.StatusForbidden, "this account is read-only: viewers cannot change anything")
			return
		}
		if sess.touched {
			if c, err := r.Cookie(CookieName); err == nil {
				http.SetCookie(w, s.cookie(r, c.Value, s.cookieAge(sess.remember)))
			}
		}
		ctx := context.WithValue(r.Context(), ctxKey{}, sess)
		next.ServeHTTP(w, r.WithContext(owner.With(ctx, actorOf(sess.user))))
	})
}

// viewerMay reports whether a viewer may make this request. Reads are open
// except the ones that expose or manage secrets (the user list, API keys,
// backups, a job's password, config imports, profiles); the only writes are a viewer's own sign-in settings.
func viewerMay(method, path string) bool {
	if !stateChanging(method) {
		switch {
		case path == "/api/v1/users", strings.HasPrefix(path, "/api/v1/users/"),
			path == "/api/v1/apikeys", strings.HasPrefix(path, "/api/v1/apikeys/"), path == "/api/v1/tokens",
			strings.HasPrefix(path, "/api/v1/backup"), path == "/api/v1/remote-sources", strings.HasPrefix(path, "/api/v1/remote-sources/"), // GONZBD-226: the servers and logins of remote downloads
			strings.HasPrefix(path, "/api/v1/import/"), strings.HasPrefix(path, "/api/v1/debug/"), // debug/: profiles are the admin's
			path == "/api/v1/fs/dirs", path == "/api/v1/settings/postprocess/passwords",
			path == "/api/v1/settings/qbittorrent",                                   // GONZBD-231: the switch and address of the qBittorrent-compatible API
			strings.HasPrefix(path, "/api/v1/settings/postprocess/password-sources"), // GONZBD-235: addresses, headers and subscribed passwords
			strings.HasSuffix(path, "/password/reveal"), strings.HasSuffix(path, "/url/reveal"):
			return false
		}
		return true
	}
	switch {
	case method == http.MethodPost && (path == pathLogout || path == pathPassword || strings.HasPrefix(path, "/api/v1/auth/totp/") ||
		path == "/api/v1/auth/passkeys/register/begin" || path == "/api/v1/auth/passkeys/register/finish"):
		return true
	case method == http.MethodDelete && (strings.HasPrefix(path, "/api/v1/auth/passkeys/") || strings.HasPrefix(path, "/api/v1/sessions/")):
		return true
	// The bridge of a plugin's page: a viewer's page may read; the handler refuses it the operations that change something.
	case bridgeCall(method, path):
		return true
	// A viewer's own tokens: the handler allows only read tokens for a viewer.
	case method == http.MethodPost && path == "/api/v1/me/tokens",
		method == http.MethodDelete && strings.HasPrefix(path, "/api/v1/me/tokens/"):
		return true
	}
	return false
}

// manageOwnSignIn reports whether the request sets up a password, two-factor
// codes or a passkey for the signed-in user.
func manageOwnSignIn(method, path string) bool {
	return method == http.MethodPost && (path == pathPassword || strings.HasPrefix(path, "/api/v1/auth/totp/") ||
		strings.HasPrefix(path, "/api/v1/auth/passkeys/register/"))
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
	if err := s.st.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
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
	sess := sessionInfo{tokenHash: th}
	var lastSeen, expires, role string
	var remember int
	err = s.st.Read().QueryRowContext(r.Context(),
		`SELECT s.csrf_token, s.last_seen, s.expires_at, s.remember, s.session_id, u.id, u.username, u.role, u.token_only = 1
		 FROM auth_sessions s JOIN users u ON u.id = s.user_id WHERE s.token_hash = ?`, th).
		Scan(&sess.csrf, &lastSeen, &expires, &remember, &sess.sessionID, &sess.user.ID, &sess.user.Username, &role, &sess.user.TokenOnly)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			s.log.Error("auth: session lookup", "err", err)
		}
		return sessionInfo{}, false
	}
	sess.user.Role, sess.remember = Role(role), remember == 1
	now := s.now()
	// The limit is last use plus the current idle timeout, so changing the
	// setting reaches sessions that already exist; expires_at is only kept in
	// step for listing and cleanup.
	seen, perr := time.Parse(timeFormat, lastSeen)
	if _, err := time.Parse(timeFormat, expires); err != nil || perr != nil {
		return sessionInfo{}, false
	}
	if d := s.idleFor(sess.remember); d > 0 && !now.Before(seen.Add(d)) {
		return sessionInfo{}, false
	}
	if now.Sub(seen) >= touchInterval {
		stamp := now.UTC().Format(timeFormat)
		err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(r.Context(),
				`UPDATE auth_sessions SET last_seen = ?, expires_at = ? WHERE token_hash = ?`,
				stamp, s.expiryAfter(now, sess.remember).UTC().Format(timeFormat), th); err != nil {
				return err
			}
			_, err := tx.ExecContext(r.Context(), `UPDATE users SET last_seen_at = ? WHERE id = ?`, stamp, sess.user.ID)
			return err
		})
		if err != nil {
			s.log.Warn("auth: slide session", "err", err)
		}
		sess.touched = true
	}
	return sess, true
}

// createSession stores a new session for the user and sets the cookie.
func (s *Service) createSession(ctx context.Context, w http.ResponseWriter, r *http.Request, u User, remember bool) (sessionInfo, error) {
	tok, err := randomToken()
	if err != nil {
		return sessionInfo{}, err
	}
	csrf, err := randomToken()
	if err != nil {
		return sessionInfo{}, err
	}
	idb := make([]byte, 9)
	if _, err := rand.Read(idb); err != nil {
		return sessionInfo{}, err
	}
	rem := 0
	if remember {
		rem = 1
	}
	now := s.now().UTC()
	sess := sessionInfo{tokenHash: hashToken(tok), csrf: csrf, sessionID: hex.EncodeToString(idb), remember: remember, user: u}
	device := BrowserLabel(r.UserAgent())
	if device == "" {
		device = "Unknown browser"
	}
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		// Opportunistic cleanup of expired sessions.
		if _, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE expires_at <= ?`, now.Format(timeFormat)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO auth_sessions(token_hash, csrf_token, created_at, last_seen, expires_at, session_id, user_id, device, ip, remember)
			 VALUES(?,?,?,?,?,?,?,?,?,?)`,
			sess.tokenHash, csrf, now.Format(timeFormat), now.Format(timeFormat), s.expiryAfter(now, remember).Format(timeFormat),
			sess.sessionID, u.ID, device, clientIP(r), rem); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE users SET last_seen_at = ?, last_signin_at = ? WHERE id = ?`, now.Format(timeFormat), now.Format(timeFormat), u.ID)
		return err
	})
	if err != nil {
		return sessionInfo{}, err
	}
	http.SetCookie(w, s.cookie(r, tok, s.cookieAge(remember)))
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
	Authenticated     bool   `json:"authenticated"`
	SetupRequired     bool   `json:"setupRequired"`
	Username          string `json:"username"`
	CSRFToken         string `json:"csrfToken"`
	Role              Role   `json:"role"`
	UserID            int64  `json:"userId"`
	TOTP              bool   `json:"totp"`
	Passkeys          int    `json:"passkeys"`
	PasskeysAvailable bool   `json:"passkeysAvailable"`
	PasswordChangedAt string `json:"passwordChangedAt"`
	TokenOnly         bool   `json:"tokenOnly"`
}

// response describes the signed-in user of sess.
func (s *Service) response(r *http.Request, sess sessionInfo) sessionResponse {
	resp := sessionResponse{Authenticated: true, Username: sess.user.Username, CSRFToken: sess.csrf,
		Role: sess.user.Role, UserID: sess.user.ID, TokenOnly: sess.user.TokenOnly}
	var totp string
	err := s.st.Read().QueryRowContext(r.Context(),
		`SELECT totp_secret, password_changed_at, (SELECT COUNT(*) FROM passkeys WHERE user_id = users.id) FROM users WHERE id = ?`,
		sess.user.ID).Scan(&totp, &resp.PasswordChangedAt, &resp.Passkeys)
	if err != nil {
		s.log.Error("auth: user details", "err", err)
	}
	resp.TOTP = totp != ""
	_, _, resp.PasskeysAvailable = s.relyingParty(r)
	return resp
}

func (s *Service) handleSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	has, err := s.hasUser(r.Context())
	if err != nil {
		s.log.Error("auth: user lookup", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	resp := sessionResponse{SetupRequired: !has}
	if has {
		if sess, ok := s.lookupSession(r); ok {
			resp = s.response(r, sess)
		} else {
			_, _, resp.PasskeysAvailable = s.relyingParty(r)
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

type credentials struct {
	Username     string `json:"username"`
	Password     string `json:"password"`
	TOTP         string `json:"totp"`
	RecoveryCode string `json:"recoveryCode"`
	Remember     bool   `json:"remember"`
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
	if msg := checkUsername(c.Username); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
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
	var id int64
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return errExists
		}
		res, err := tx.ExecContext(r.Context(),
			`INSERT INTO users(username, password_hash, role, created_at, updated_at, password_changed_at) VALUES(?,?,?,?,?,?)`,
			c.Username, hash, RoleAdmin, now, now, now)
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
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
	s.startSession(w, r, User{ID: id, Username: c.Username, Role: RoleAdmin}, c.Remember)
}

func (s *Service) startSession(w http.ResponseWriter, r *http.Request, u User, remember bool) {
	sess, err := s.createSession(r.Context(), w, r, u, remember)
	if err != nil {
		s.log.Error("auth: create session", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.response(r, sess))
}

// loginRow is a user as the sign-in checks need it.
type loginRow struct {
	User
	hash     string
	totp     string
	lastStep int64
	recovery string
}

// accountBlocked answers 429 when sign-ins to the named account are blocked.
func (s *Service) accountBlocked(w http.ResponseWriter, name string) bool {
	wait := s.limiter.accountBlockedFor(name)
	if wait <= 0 {
		return false
	}
	w.Header().Set("Retry-After", fmt.Sprint(int(wait.Seconds())+1))
	writeError(w, http.StatusTooManyRequests, "too many failed attempts, try again later")
	return true
}

// reauth checks the signed-in user's current password, and the two-factor
// code too when withCode is set and the user has two-factor codes on, before
// an action that adds or removes a way to sign in. A wrong answer counts
// against the account like a wrong sign-in does, so a stolen session cannot be
// used to guess the password. It writes the refusal and returns false when the
// user is not re-authenticated.
func (s *Service) reauth(w http.ResponseWriter, r *http.Request, u User, password, code string, withCode bool) bool {
	if s.accountBlocked(w, u.Username) {
		return false
	}
	var hash, totp string
	if err := s.st.Read().QueryRowContext(r.Context(), `SELECT password_hash, totp_secret FROM users WHERE id = ?`, u.ID).Scan(&hash, &totp); err != nil {
		s.fail(w, err)
		return false
	}
	ok, _ := verifyPassword(password, hash)
	msg := "current password is incorrect"
	if ok && withCode && totp != "" {
		// Not recorded as used: only sign-in burns a step.
		_, ok = verifyTOTP(totp, code, s.now(), 0)
		msg = "two-factor code is incorrect"
	}
	if !ok {
		s.limiter.failAccount(u.Username)
		writeError(w, http.StatusForbidden, msg)
		return false
	}
	s.limiter.resetAccount(u.Username)
	return true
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
	// The account has its own limit: guessing spread over addresses, or
	// behind a proxy that shows one, still runs into it. It answers the same
	// for names that do not exist.
	if s.accountBlocked(w, c.Username) {
		return
	}
	var u loginRow
	var role string
	err := s.st.Read().QueryRowContext(r.Context(),
		`SELECT id, username, password_hash, role, totp_secret, totp_last_step, recovery_codes, token_only = 1 FROM users WHERE username = ? COLLATE NOCASE`,
		strings.TrimSpace(c.Username)).Scan(&u.ID, &u.Username, &u.hash, &role, &u.totp, &u.lastStep, &u.recovery, &u.TokenOnly)
	// A token-only account has no password: it answers like an unknown name.
	known := err == nil && !u.TokenOnly
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		s.log.Error("auth: login lookup", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	u.Role = Role(role)
	hash := u.hash
	if !known {
		hash = s.dummyHash()
	}
	ok, _ := verifyPassword(c.Password, hash)
	if !known || !ok {
		s.limiter.fail(ip)
		s.limiter.failAccount(c.Username)
		s.signedIn(r, c.Username, false)
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if u.totp != "" {
		if c.TOTP == "" && c.RecoveryCode == "" {
			// The password was right: ask for the second factor. This is not
			// a failure, so it neither counts against nor clears the limiter.
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "two-factor code required", "totpRequired": true})
			return
		}
		if !s.secondFactor(r.Context(), u, c) {
			// A wrong code counts against the account even though the password was right.
			s.limiter.fail(ip)
			s.limiter.failAccount(u.Username)
			s.signedIn(r, u.Username, false)
			writeError(w, http.StatusUnauthorized, "invalid two-factor code")
			return
		}
	}
	// A success clears only this account's failures: the address counter is
	// not cleared, or signing in to one's own account would buy more guesses
	// at another.
	s.limiter.resetAccount(u.Username)
	if needsRehash(u.hash) {
		s.rehash(r.Context(), u.ID, c.Password)
	}
	s.signedIn(r, u.Username, true)
	s.startSession(w, r, u.User, c.Remember)
}

// secondFactor checks a TOTP code or a recovery code and records its use, so
// neither can be replayed.
func (s *Service) secondFactor(ctx context.Context, u loginRow, c credentials) bool {
	if c.TOTP != "" {
		step, ok := verifyTOTP(u.totp, c.TOTP, s.now(), u.lastStep)
		if !ok {
			return false
		}
		// Only one request may win a step: the update succeeds if it is still unused.
		var won bool
		err := s.st.Tx(ctx, func(tx *sql.Tx) error {
			res, err := tx.ExecContext(ctx, `UPDATE users SET totp_last_step = ? WHERE id = ? AND totp_last_step < ?`, step, u.ID, step)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			won = n == 1
			return nil
		})
		if err != nil {
			s.log.Error("auth: record totp step", "err", err)
		}
		return err == nil && won
	}
	return s.useRecoveryCode(ctx, u, c.RecoveryCode)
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
func (s *Service) rehash(ctx context.Context, userID int64, pw string) {
	newHash, err := hashPassword(pw)
	if err == nil {
		err = s.st.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, newHash, userID)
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
	if !s.reauth(w, r, sess.user, req.Current, "", false) {
		return
	}
	newHash, err := hashPassword(req.New)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	now := s.now().UTC().Format(timeFormat)
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(r.Context(), `UPDATE users SET password_hash = ?, updated_at = ?, password_changed_at = ? WHERE id = ?`,
			newHash, now, now, sess.user.ID); err != nil {
			return err
		}
		// A password change signs out every other session of the user.
		_, err := tx.ExecContext(r.Context(), `DELETE FROM auth_sessions WHERE user_id = ? AND token_hash <> ?`, sess.user.ID, sess.tokenHash)
		return err
	})
	if err != nil {
		s.log.Error("auth: change password", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func checkUsername(u string) string {
	if u == "" || len(u) > 128 {
		return "username is required"
	}
	for _, c := range u {
		if c < ' ' || c == 0x7f {
			return "username must not contain control characters"
		}
	}
	return ""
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
