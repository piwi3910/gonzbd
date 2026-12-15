package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// Credentials other than a session cookie on /api/v1 (GONZBD-214, GONZBD-ADR-18): a personal
// API token ("Authorization: Bearer gzt_..."), or a per-app API key sent as "Authorization:
// Bearer <key>" or "X-Api-Key: <key>". Never in the query string, which ends up in logs and
// proxies. They skip the CSRF check: it protects cookies, which a script does not send.

// APIKeyHeader carries a per-app key.
const APIKeyHeader = "X-Api-Key" //nolint:gosec // header name, not a credential

// Credential says which token or key a request used. It is what the audit log records.
type Credential struct {
	Kind   string // "token" or "key"
	ID     string // the token id; the client key id; "" for the two SABnzbd keys
	Name   string // what the owner called it
	Prefix string // the first characters of the secret, safe to show
	Scope  string // the token's scope, or the key's scope
}

// Describe is the credential as the audit log words it: `token "ci" (gzt_Ab3d)`.
func (c Credential) Describe() string {
	kind := "API key"
	if c.Kind == "token" {
		kind = "token"
	}
	return kind + ` "` + c.Name + `" (` + c.Prefix + `)`
}

// APICall describes a state-changing call made with a token or key, for the audit log. Denied
// is set when the credential was refused for lack of permission or because of the rate limit.
type APICall struct {
	User       string // the token's user; "" for a key
	Credential Credential
	Method     string
	Path       string
	Status     int
	IP         string
	Denied     bool
}

type principalKey struct{}

type principal struct {
	cred    Credential
	user    User // only for a token
	hasUser bool
	level   Level // the effective level of a token
	// byPlugin marks a plugin's key (GONZBD-197): it has a level, no user, and reaches only
	// the job and queue calls (see pluginMay).
	byPlugin bool
	// keyOwner is the user a client key belongs to (GONZBD-241), nil for a global key.
	keyOwner *User
}

// actor is who the request acts for: the user of a token, the owner of a key a user owns, and
// the system for a global key and a plugin's key (their jobs belong to no person).
func (p principal) actor() owner.Actor {
	switch {
	case p.hasUser:
		return actorOf(p.user)
	case p.keyOwner != nil:
		return actorOf(*p.keyOwner)
	}
	return owner.Actor{ID: owner.System}
}

// CredentialFromContext returns the token or key the middleware authenticated the request with.
func CredentialFromContext(ctx context.Context) (Credential, bool) {
	p, ok := ctx.Value(principalKey{}).(principal)
	return p.cred, ok
}

// bearer extracts the secret a request offers besides a cookie, and whether it came in the
// Authorization header (a token is accepted only there).
func bearer(r *http.Request) (secret string, inAuthHeader bool) {
	if h := r.Header.Get("Authorization"); len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		if s := strings.TrimSpace(h[7:]); s != "" {
			return s, true
		}
	}
	return strings.TrimSpace(r.Header.Get(APIKeyHeader)), false
}

var (
	errUnknownCredential = errors.New("unknown credential")
	errTokenExpired      = errors.New("the token has expired")
)

// identify resolves the secret into a principal. A token starts with TokenPrefix and is looked
// up by its hash; anything else is tried as a per-app key.
func (s *Service) identify(r *http.Request, secret string, inAuthHeader bool) (principal, error) {
	ctx := r.Context()
	if strings.HasPrefix(secret, PluginKeyPrefix) {
		return s.pluginPrincipal(ctx, secret, inAuthHeader)
	}
	if strings.HasPrefix(secret, TokenPrefix) {
		if !inAuthHeader {
			return principal{}, errUnknownCredential
		}
		return s.tokenPrincipal(ctx, secret)
	}
	if s.keys == nil {
		return principal{}, errUnknownCredential
	}
	p, err := s.keys.Identify(ctx, secret)
	if err != nil {
		return principal{}, err
	}
	if p.Scope == apikeys.ScopeNone {
		return principal{}, errUnknownCredential
	}
	var keyOwner *User
	if p.OwnerID != 0 {
		u, ok := s.userRole(ctx, p.OwnerID)
		if !ok {
			return principal{}, errUnknownCredential
		}
		u.ID = p.OwnerID
		keyOwner = &u
	}
	cred := Credential{Kind: "key", ID: p.KeyID, Scope: string(p.Scope), Prefix: keyPrefix(secret)}
	switch {
	case p.KeyID != "":
		k, err := s.keys.GetClient(ctx, p.KeyID)
		if err != nil {
			return principal{}, errUnknownCredential
		}
		cred.Name, cred.Prefix = k.Name, k.Prefix
	case p.Scope == apikeys.ScopeNZB:
		cred.Name = "NZB key"
	default:
		cred.Name = "Full API key"
	}
	return principal{cred: cred, keyOwner: keyOwner}, nil
}

func keyPrefix(s string) string {
	if len(s) > 4 {
		return s[:4]
	}
	return ""
}

// serveCredential authenticates and authorizes a request that carries a credential, rate
// limits it and runs next. handled is false when the secret is none of ours and the request has
// a session cookie: it is then a bearer value a proxy added, and the cookie decides.
func (s *Service) serveCredential(w http.ResponseWriter, r *http.Request, next http.Handler, path, secret string, inAuthHeader bool) (handled bool) {
	ip := clientIP(r)
	p, err := s.identify(r, secret, inAuthHeader)
	if err != nil {
		if !errors.Is(err, errUnknownCredential) && !errors.Is(err, errTokenExpired) {
			s.log.Error("auth: credential lookup", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return true
		}
		if !strings.HasPrefix(secret, TokenPrefix) && !strings.HasPrefix(secret, PluginKeyPrefix) {
			if c, cerr := r.Cookie(CookieName); cerr == nil && c.Value != "" {
				return false
			}
		}
		if ok, wait := s.failures.take(ip); !ok {
			w.Header().Set("Retry-After", retryAfter(wait))
			writeError(w, http.StatusTooManyRequests, "too many requests with an invalid credential")
			return true
		}
		w.Header().Set("WWW-Authenticate", `Bearer realm="gonzbd"`)
		msg := "invalid API token or key"
		if errors.Is(err, errTokenExpired) {
			msg = "the API token has expired"
		}
		writeError(w, http.StatusUnauthorized, msg)
		return true
	}
	limitKey := p.cred.Kind + ":" + p.cred.ID
	if p.cred.ID == "" {
		limitKey += p.cred.Scope
	}
	if ok, wait := s.limits.take(limitKey); !ok {
		w.Header().Set("Retry-After", retryAfter(wait))
		s.audited(r, p, ip, http.StatusTooManyRequests, true)
		writeError(w, http.StatusTooManyRequests, "rate limit exceeded for this credential")
		return true
	}
	if !p.allows(r.Method, path) {
		s.audited(r, p, ip, http.StatusForbidden, true)
		writeError(w, http.StatusForbidden, p.refusal(r.Method, path))
		return true
	}
	s.touchCredential(r, p, ip)
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	ctx := owner.With(context.WithValue(r.Context(), principalKey{}, p), p.actor())
	next.ServeHTTP(rec, r.WithContext(ctx))
	s.audited(r, p, ip, rec.status, false)
	return true
}

func (p principal) allows(method, path string) bool {
	if p.byPlugin {
		return pluginMay(p.level, method, path)
	}
	if p.hasUser {
		return levelAllows(p.level, method, path) && (p.user.Role != RoleUser || userMay(method, path))
	}
	if !keyAllows(apikeys.Scope(p.cred.Scope), method, path) {
		return false
	}
	// A key a user owns reaches what the user may reach, whatever its scope says.
	switch {
	case p.keyOwner == nil, p.keyOwner.Role == RoleAdmin:
		return true
	case p.keyOwner.Role == RoleUser:
		return userMay(method, path)
	}
	return !stateChanging(method) && viewerMay(method, path)
}

// refusal words why a credential may not make a call.
func (p principal) refusal(method, path string) string {
	switch {
	case sessionOnly(method, path):
		return "this call needs a signed-in browser session, not a token or key"
	case p.byPlugin && p.level == LevelRead:
		return "this plugin's key may read jobs only: its manifest declares job.read, not job.write"
	case p.byPlugin:
		return "this plugin's key may read and manage jobs and the queue, nothing else"
	case p.hasUser && p.level == LevelStream:
		return "this token has the stream scope: it may play a job's media files and nothing else"
	case p.hasUser && p.level == LevelRead:
		return "this token is read-only: its scope or its user's role allows reading only"
	case p.hasUser && p.level == LevelWrite:
		return "this token has the write scope, which cannot make this call: it needs an admin token"
	case p.hasUser:
		return "this token may not make this call"
	}
	if p.cred.Scope == string(apikeys.ScopeStream) {
		return "this API key has the stream scope: it may play a job's media files and nothing else"
	}
	return "this API key may not make this call: its scope does not cover it"
}

// audited tells OnAPICall about a state-changing call. Reads are not recorded.
func (s *Service) audited(r *http.Request, p principal, ip string, status int, denied bool) {
	if s.onAPICall == nil || !stateChanging(r.Method) {
		return
	}
	s.onAPICall(APICall{
		User: p.user.Username, Credential: p.cred, Method: r.Method, Path: strings.TrimPrefix(r.URL.Path, s.base),
		Status: status, IP: ip, Denied: denied,
	})
}

// touchCredential records the use of a token or client key, at most once a minute each.
func (s *Service) touchCredential(r *http.Request, p principal, ip string) {
	if p.cred.ID == "" {
		return
	}
	switch p.cred.Kind {
	case "token":
		s.touchToken(r.Context(), p.cred.ID, ip)
	case "key":
		if s.keys != nil {
			s.keys.Touch(r.Context(), p.cred.ID, clientLabel(r))
		}
	}
}

func clientLabel(r *http.Request) string {
	ua := r.UserAgent()
	if len(ua) > 80 {
		ua = ua[:80]
	}
	return strings.Map(func(c rune) rune {
		if c < ' ' || c == 0x7f {
			return -1
		}
		return c
	}, ua)
}

// statusRecorder remembers the status a handler wrote. It forwards flushing and unwraps for
// http.ResponseController, so streaming handlers keep working.
type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (w *statusRecorder) WriteHeader(code int) {
	if !w.written {
		w.status, w.written = code, true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusRecorder) Write(b []byte) (int, error) {
	w.written = true
	return w.ResponseWriter.Write(b)
}

func (w *statusRecorder) Flush() {
	w.written = true
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *statusRecorder) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// credentialValid re-checks a credential without counting a request: the event stream runs it
// now and then so that revoking a token, or demoting or deleting its user, ends the stream.
func (s *Service) credentialValid(r *http.Request, secret string, inAuthHeader bool) bool {
	p, err := s.identify(r, secret, inAuthHeader)
	if err != nil {
		return false
	}
	return p.allows(http.MethodGet, strings.TrimPrefix(r.URL.Path, s.base)) && p.actor() == owner.From(r.Context())
}

// PluginKeyPrefix starts the API key of a plugin (GONZBD-197).
const PluginKeyPrefix = "gzp_"

// PluginKeyResolver looks a plugin's key up. scope is "read" for a plugin that declared
// the job.read capability and "write" for one that declared job.write. ok is false for an
// unknown key, a plugin that is switched off and a plugin with neither capability.
type PluginKeyResolver interface {
	IdentifyPluginKey(ctx context.Context, secret string) (id, name, prefix, scope string, ok bool, err error)
}

func (s *Service) pluginPrincipal(ctx context.Context, secret string, inAuthHeader bool) (principal, error) {
	if !inAuthHeader || s.pluginKeys == nil {
		return principal{}, errUnknownCredential
	}
	id, name, prefix, scope, ok, err := s.pluginKeys.IdentifyPluginKey(ctx, secret)
	if err != nil {
		return principal{}, err
	}
	lvl, valid := ParseScope(scope)
	if !ok || !valid || lvl > LevelWrite {
		return principal{}, errUnknownCredential
	}
	return principal{cred: Credential{Kind: "plugin", ID: id, Name: name, Prefix: prefix, Scope: scope}, level: lvl, byPlugin: true}, nil
}

// pluginMay reports whether a plugin key of the level may make the call. A plugin key reaches
// the jobs, the queue and the history, read-only at the read level, and nothing else: not the
// settings, not other plugins, not accounts, not the retention of the history.
func pluginMay(l Level, method, path string) bool {
	if l > LevelWrite || !levelAllows(l, method, path) {
		return false
	}
	switch {
	case path == "/api/v1/history/retention":
		return false
	case path == "/api/v1/jobs", path == "/api/v1/queue", path == "/api/v1/history",
		strings.HasPrefix(path, "/api/v1/jobs/"), strings.HasPrefix(path, "/api/v1/queue/"), strings.HasPrefix(path, "/api/v1/history/"):
		return true
	}
	return false
}
