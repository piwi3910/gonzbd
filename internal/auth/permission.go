package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzo/internal/apikeys"
)

// What a token or key may do on the native API (GONZBD-214, GONZBD-ADR-18). A request made with
// a credential has an effective level, and the level decides which calls pass:
//
//	stream the stream endpoints of a job (its media files over range requests, the list of them
//	       and the signed links to them), and nothing else (GONZBD-205).
//	read   every read except the ones that expose or manage secrets (the same reads a viewer
//	       has: no user list, API keys, tokens of others, backups, config import, job passwords).
//	write  read, plus operating the downloader: add and control jobs, pause and resume,
//	       clear history, reorder the queue, scan the watched folder, trigger RSS fetches.
//	admin  everything an admin does, except what needs the person at a browser (below).
//
// A personal token has a scope; its effective level is the lower of the scope and the level of
// its user's role (admin: admin, viewer: read), looked up on every request, so demoting a user
// demotes the tokens. A per-app key maps from its scope (see keyLevel).

// Level is the permission of a credential.
type Level int

// Levels, lowest first.
const (
	LevelNone Level = iota
	LevelStream
	LevelRead
	LevelWrite
	LevelAdmin
)

// Scope names, as stored and sent for personal tokens.
const (
	ScopeStream = "stream"
	ScopeRead   = "read"
	ScopeWrite  = "write"
	ScopeAdmin  = "admin"
)

func (l Level) String() string {
	switch l {
	case LevelStream:
		return ScopeStream
	case LevelRead:
		return ScopeRead
	case LevelWrite:
		return ScopeWrite
	case LevelAdmin:
		return ScopeAdmin
	}
	return "none"
}

// ParseScope returns the level of a token scope name.
func ParseScope(s string) (Level, bool) {
	switch s {
	case ScopeStream:
		return LevelStream, true
	case ScopeRead:
		return LevelRead, true
	case ScopeWrite:
		return LevelWrite, true
	case ScopeAdmin:
		return LevelAdmin, true
	}
	return LevelNone, false
}

func roleLevel(r Role) Level {
	switch r {
	case RoleAdmin:
		return LevelAdmin
	case RoleUser:
		return LevelWrite
	}
	return LevelRead
}

func minLevel(a, b Level) Level {
	if a < b {
		return a
	}
	return b
}

// sessionOnly reports whether the call needs a signed-in browser session: the sign-in settings
// of a person (password, two-factor codes, passkeys, sessions) and making a token. A token or
// a key cannot do them, whatever its level, so a leaked credential cannot mint a longer-lived
// one or take over the account.
func sessionOnly(method, path string) bool {
	switch {
	case method == http.MethodPost && path == "/api/v1/me/tokens":
		return true
	case path == "/api/v1/sessions", strings.HasPrefix(path, "/api/v1/sessions/"):
		return true
	case strings.HasPrefix(path, "/api/v1/auth/"):
		return method != http.MethodGet || path != pathSession
	}
	return false
}

// RequiredScope is the lowest level of token that may make the call, as the OpenAPI document
// states it in x-required-scope: "none" for the calls that sign in, "session" for those that need
// a signed-in browser session, otherwise "read", "write" or "admin". A test keeps the document
// in step with this.
func RequiredScope(method, path string) string {
	switch {
	case exemptPath(path):
		return "none"
	case sessionOnly(method, path):
		return "session"
	}
	for _, l := range []Level{LevelStream, LevelRead, LevelWrite, LevelAdmin} {
		if levelAllows(l, method, path) {
			return l.String()
		}
	}
	return "session"
}

// KeysMayCall reports whether any per-app key can make the call (the document then lists the
// X-Api-Key scheme for the operation).
func KeysMayCall(method, path string) bool {
	if exemptPath(path) {
		return false
	}
	for _, sc := range []apikeys.Scope{apikeys.ScopeMain, apikeys.ScopeReadOnly, apikeys.ScopeAddOnly, apikeys.ScopeNZB, apikeys.ScopeStream, apikeys.ScopeWidget} {
		if keyAllows(sc, method, path) {
			return true
		}
	}
	return false
}

// exemptPath is a call that needs no credential: it signs in, or says whether to.
func exemptPath(path string) bool {
	return path == pathSession || path == pathSetup || path == pathLogin ||
		path == pathPasskeyLoginBegin || path == pathPasskeyLoginFinish || path == pathTokenLogin ||
		path == pathPushAction
}

// accountPath is the part of the API that manages who may sign in and with what. Per-app keys
// never reach it, whatever their scope.
func accountPath(path string) bool {
	for _, p := range []string{"/api/v1/users", "/api/v1/apikeys", "/api/v1/tokens", "/api/v1/me/tokens"} {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// writeMay reports whether a write-level credential may make this state-changing call.
func writeMay(method, path string) bool {
	switch {
	case path == "/api/v1/jobs" || strings.HasPrefix(path, "/api/v1/jobs/"),
		path == "/api/v1/queue" || strings.HasPrefix(path, "/api/v1/queue/"),
		path == "/api/v1/history" || strings.HasPrefix(path, "/api/v1/history/"),
		path == "/api/v1/status", path == "/api/v1/watch/scan", path == "/api/v1/activity/read",
		path == "/api/v1/storage/intake/resume", path == "/api/v1/rss/fetch",
		path == "/api/v1/me/preferences", path == "/api/v1/torrents/preview":
		return true
	case method == http.MethodPost && strings.HasPrefix(path, "/api/v1/indexers/results/"):
		return true // adding a release found by the search (GONZBD-202)
	case method == http.MethodPost && strings.HasPrefix(path, "/api/v1/rss/feeds/") && strings.HasSuffix(path, "/fetch"):
		return true
	}
	return false
}

// levelAllows reports whether a credential of the effective level may make the call.
func levelAllows(l Level, method, path string) bool {
	if l == LevelNone || sessionOnly(method, path) {
		return false
	}
	if l == LevelStream {
		return streamCall(method, path)
	}
	if !stateChanging(method) {
		return l >= LevelAdmin || viewerMay(method, path)
	}
	switch {
	case l >= LevelAdmin:
		return true
	case l == LevelWrite:
		return writeMay(method, path) || bridgeCall(method, path)
	}
	return bridgeCall(method, path)
}

// bridgeCall is a call of a plugin's sandboxed page, through the interface: POST
// /api/v1/plugins/{id}/bridge. Any signed-in account may make it, because the page also reads
// for a viewer; which operation runs is decided by the level of the account (see
// plugins.UIOpWrites): the ones that change something need write.
func bridgeCall(method, path string) bool {
	rest, ok := strings.CutPrefix(path, "/api/v1/plugins/")
	if !ok || method != http.MethodPost {
		return false
	}
	id, ok := strings.CutSuffix(rest, "/bridge")
	return ok && id != "" && !strings.Contains(id, "/")
}

// LevelFromContext is the level of the credential the middleware signed the request in with: a
// session's is its role's (an admin writes, a viewer reads), a token's is its effective level, a
// per-app key's follows its scope. ok is false when the request did not pass the middleware.
func LevelFromContext(ctx context.Context) (Level, bool) {
	if l, ok := ctx.Value(levelKey{}).(Level); ok {
		return l, true
	}
	if sess, ok := ctx.Value(ctxKey{}).(sessionInfo); ok {
		return roleLevel(sess.user.Role), true
	}
	if p, ok := ctx.Value(principalKey{}).(principal); ok {
		if p.hasUser || p.byPlugin {
			return p.level, true
		}
		switch apikeys.Scope(p.cred.Scope) {
		case apikeys.ScopeMain, apikeys.ScopeFull:
			return LevelAdmin, true
		case apikeys.ScopeStream:
			return LevelStream, true
		}
		return LevelRead, true
	}
	return LevelNone, false
}

type levelKey struct{}

// WithLevel returns a context that LevelFromContext answers with the level, for tests of
// handlers that run without the middleware.
func WithLevel(ctx context.Context, l Level) context.Context {
	return context.WithValue(ctx, levelKey{}, l)
}

// addEndpoint is a call that adds jobs: the submission, a list of links and the two checks a client makes first, and the file list of a torrent (GONZBD-250).
func addEndpoint(method, path string) bool {
	return method == http.MethodPost && (path == "/api/v1/jobs" || path == "/api/v1/jobs/check-duplicates" || path == "/api/v1/jobs/check-health" || path == "/api/v1/jobs/links" || path == "/api/v1/jobs/inspect" || path == "/api/v1/torrents/preview")
}

// keyAllows reports whether a per-app key of the scope may make the call. Scopes map like this:
//
//	main, full     admin, but never the account paths (users, API keys, tokens)
//	read_only      read
//	add_only       read, and adding jobs
//	nzb            adding jobs only (the NZB-only key)
//	own_jobs_only  adding jobs only: managing "its own" jobs is a feature of the SABnzbd API
//	metrics        nothing: that key reads /metrics and nothing else
//	stream         the stream endpoints only (streamCall)
//	widget         GET /api/v1/widget and nothing else
func keyAllows(sc apikeys.Scope, method, path string) bool {
	if accountPath(path) {
		return false
	}
	switch sc {
	case apikeys.ScopeMain, apikeys.ScopeFull:
		return levelAllows(LevelAdmin, method, path)
	case apikeys.ScopeReadOnly:
		return !bridgeCall(method, path) && levelAllows(LevelRead, method, path)
	case apikeys.ScopeAddOnly:
		return addEndpoint(method, path) || (!bridgeCall(method, path) && levelAllows(LevelRead, method, path))
	case apikeys.ScopeNZB, apikeys.ScopeOwnJobs:
		return addEndpoint(method, path)
	case apikeys.ScopeStream:
		return streamCall(method, path)
	case apikeys.ScopeWidget:
		return method == http.MethodGet && path == "/api/v1/widget"
	}
	return false
}

const (
	jobsPrefix = "/api/v1/jobs/"
	// StreamFileSuffix ends the path of the endpoint that serves a media file.
	StreamFileSuffix = "/stream/file"
)

// streamCall is a read of the stream endpoints of a job (GONZBD-205): the list of its media
// files (/stream), a file (/stream/file), the signed link to one (/stream-link) and the playlist
// that carries it (/stream-playlist). Nothing else, and never a write.
func streamCall(method, path string) bool {
	if stateChanging(method) {
		return false
	}
	rest, ok := strings.CutPrefix(path, jobsPrefix)
	if !ok {
		return false
	}
	id, tail, ok := strings.Cut(rest, "/")
	if !ok || id == "" {
		return false
	}
	switch tail {
	case "stream", "stream/file", "stream-link", "stream-playlist":
		return true
	}
	return false
}
