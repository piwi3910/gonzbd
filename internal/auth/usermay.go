package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzo/internal/owner"
)

// The user role (GONZBD-241, GONZBD-ADR-20). A user adds downloads and manages the jobs it owns:
// it may make the calls below and no others. Everything else (settings, servers, other users,
// plugins, backups, integrations, the activity log, secrets) is refused here, in the one place
// roles are enforced. What a call may show or change of the jobs is decided below this layer, by
// the ownership filter of the job store (package job), which the middleware turns on by putting
// a scoped actor into the context (see actorOf).
//
// userRead lists the reads, by path prefix and suffix; a path ending in "/" is a prefix. The
// job routes are matched by the shape /api/v1/jobs/{id}/{tail}.
var userRead = map[string]bool{
	"/api/v1/queue": true, "/api/v1/queue/summary": true, "/api/v1/seeding": true,
	"/api/v1/history": true, "/api/v1/history/summary": true, "/api/v1/history/export.csv": true,
	"/api/v1/status": true, "/api/v1/widget": true, "/api/v1/events": true, "/api/v1/search": true,
	"/api/v1/categories":    true,
	"/api/v1/stats/summary": true, "/api/v1/stats/categories": true, "/api/v1/stats/failures": true,
	"/api/v1/stats/users":    true, // GONZBD-242: a user's own use
	"/api/v1/me/preferences": true, "/api/v1/me/tokens": true, "/api/v1/me/quota": true,
	"/api/v1/sessions": true, "/api/v1/auth/passkeys": true, "/api/v1/auth/idle-timeout": true,
	"/api/v1/push/vapid-key": true, "/api/v1/push/subscriptions": true,
}

// userJobTails are the calls on one job a user may make, by method and what follows the id.
var userJobTails = map[string]map[string]bool{
	http.MethodGet: {"": true, "files": true, "articles": true, "servers": true, "explain": true, "forecast": true, "logs": true,
		"stream": true, "stream/file": true, "stream-link": true, "stream-playlist": true},
	http.MethodPost:  {"force": true, "pause": true, "resume": true, "cancel": true, "retry": true, "healthcheck": true, "postprocess": true, "seeding/stop": true},
	http.MethodPatch: {"": true, "torrent": true},
}

// userWrite lists the other state-changing calls of a user, apart from its own sign-in settings
// (which viewerMay already allows a viewer).
var userWrite = map[string]bool{
	http.MethodPost + " /api/v1/jobs": true, http.MethodPost + " /api/v1/jobs/check-duplicates": true,
	http.MethodPost + " /api/v1/jobs/check-health": true, http.MethodPost + " /api/v1/jobs/links": true,
	http.MethodPost + " /api/v1/jobs/inspect":       true,
	http.MethodPost + " /api/v1/jobs/bulk":          true,
	http.MethodPost + " /api/v1/torrents/preview":   true,
	http.MethodDelete + " /api/v1/history":          true,
	http.MethodPut + " /api/v1/me/preferences":      true,
	http.MethodPost + " /api/v1/push/subscriptions": true,
}

// userMay reports whether the user role may make the call. Whether a job it names is its own is
// not decided here.
func userMay(method, path string) bool {
	if method == http.MethodGet || method == http.MethodHead {
		if userRead[path] {
			return true
		}
	}
	if rest, ok := strings.CutPrefix(path, jobsPrefix); ok {
		id, tail, _ := strings.Cut(rest, "/")
		if id != "" && id != "check-duplicates" && id != "check-health" && id != "links" && id != "inspect" && id != "bulk" {
			return userJobTails[method][tail]
		}
	}
	if userWrite[method+" "+path] {
		return true
	}
	if method == http.MethodDelete && strings.HasPrefix(path, "/api/v1/push/subscriptions/") {
		return true
	}
	// The sign-in settings of its own account, as a viewer has them.
	if stateChanging(method) {
		return viewerOwnSignIn(method, path)
	}
	return false
}

// ActorFor is who a request acts for when it comes with a key that user userID owns (GONZBD-241):
// the user, limited to its own jobs when its role is the user role. ok is false when the user is
// gone.
func (s *Service) ActorFor(ctx context.Context, userID int64) (owner.Actor, bool) {
	u, ok := s.userRole(ctx, userID)
	if !ok {
		return owner.Actor{}, false
	}
	u.ID = userID
	return actorOf(u), true
}

// UserMay reports whether the user role may make the call: the in-process readers that run
// without the middleware (MCP) ask it before they serve a scoped actor.
func UserMay(method, path string) bool { return userMay(method, path) }

// viewerOwnSignIn is the part of viewerMay that is a person's own account: password, two-factor
// codes, passkeys, sessions and its own tokens.
func viewerOwnSignIn(method, path string) bool {
	switch {
	case method == http.MethodPost && (path == pathLogout || path == pathPassword || strings.HasPrefix(path, "/api/v1/auth/totp/") ||
		path == "/api/v1/auth/passkeys/register/begin" || path == "/api/v1/auth/passkeys/register/finish"):
		return true
	case method == http.MethodDelete && (strings.HasPrefix(path, "/api/v1/auth/passkeys/") || strings.HasPrefix(path, "/api/v1/sessions/")):
		return true
	case method == http.MethodPost && path == "/api/v1/me/tokens",
		method == http.MethodDelete && strings.HasPrefix(path, "/api/v1/me/tokens/"):
		return true
	}
	return false
}

// actorOf is who a request made by a user of the role acts for: a user is limited to the jobs it
// owns; an admin and a viewer see every job (a viewer changes none).
func actorOf(u User) owner.Actor {
	return owner.Actor{ID: u.ID, Scoped: u.Role == RoleUser}
}
