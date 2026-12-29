package auth

import (
	"net/http"
	"testing"

	"github.com/piwi3910/gonzo/internal/owner"
)

// TestUserMayAllowlist fails when the user role (GONZBD-ADR-20) may make a call that belongs to the
// admin (settings, servers, accounts, plugins, backups, integrations, secrets), or may not make one
// it needs to add and manage its own downloads.
func TestUserMayAllowlist(t *testing.T) {
	const j = "/api/v1/jobs/nzo_abc"
	for _, c := range []struct {
		method, path string
		want         bool
	}{
		// What a user does with downloads.
		{"POST", "/api/v1/jobs", true}, {"POST", "/api/v1/jobs/links", true}, {"POST", "/api/v1/jobs/bulk", true},
		{"POST", "/api/v1/jobs/check-duplicates", true}, {"POST", "/api/v1/jobs/check-health", true}, {"POST", "/api/v1/jobs/inspect", true},
		{"GET", "/api/v1/queue", true}, {"GET", "/api/v1/queue/summary", true}, {"GET", "/api/v1/history", true},
		{"DELETE", "/api/v1/history", true}, {"GET", "/api/v1/history/export.csv", true}, {"GET", "/api/v1/categories", true},
		{"GET", j, true}, {"PATCH", j, true}, {"GET", j + "/files", true}, {"GET", j + "/logs", true}, {"GET", j + "/stream", true},
		{"POST", j + "/pause", true}, {"POST", j + "/resume", true}, {"POST", j + "/cancel", true}, {"POST", j + "/retry", true},
		{"GET", "/api/v1/events", true}, {"GET", "/api/v1/search", true}, {"GET", "/api/v1/status", true}, {"GET", "/api/v1/stats/summary", true},
		// Their own account.
		{"PUT", "/api/v1/me/preferences", true}, {"POST", "/api/v1/me/tokens", true}, {"DELETE", "/api/v1/me/tokens/abc", true},
		{"POST", "/api/v1/auth/password", true}, {"DELETE", "/api/v1/sessions/abc", true}, {"POST", "/api/v1/push/subscriptions", true},
		// What it never does.
		{"GET", j + "/password/reveal", false}, {"DELETE", j, false}, {"PUT", j, false}, {"POST", j + "/unknown", false},
		{"PUT", "/api/v1/status", false}, {"PUT", "/api/v1/queue/order", false}, {"POST", "/api/v1/queue/import-folder", false},
		{"GET", "/api/v1/users", false}, {"POST", "/api/v1/users", false}, {"GET", "/api/v1/tokens", false},
		{"GET", "/api/v1/apikeys", false}, {"GET", "/api/v1/apikeys/main/reveal", false}, {"GET", "/api/v1/servers", false},
		{"PUT", "/api/v1/servers/s1", false}, {"GET", "/api/v1/settings/general", false}, {"PUT", "/api/v1/settings/general", false},
		{"GET", "/api/v1/plugins", false}, {"POST", "/api/v1/plugins/p/bridge", false}, {"GET", "/api/v1/backups", false},
		{"POST", "/api/v1/backups", false}, {"GET", "/api/v1/integrations", false}, {"GET", "/api/v1/webhooks", false},
		{"GET", "/api/v1/notifications/channels", false}, {"GET", "/api/v1/activity", false}, {"GET", "/api/v1/logs", false},
		{"GET", "/api/v1/storage", false}, {"GET", "/api/v1/fs/dirs", false}, {"GET", "/api/v1/stats/providers", false},
		{"GET", "/api/v1/stats/cost", false}, {"GET", "/api/v1/stats/volume", false}, {"GET", "/api/v1/metrics", false},
		{"GET", "/api/v1/remote-sources", false}, {"POST", "/api/v1/remote-sources/test", false}, {"PUT", "/api/v1/remote-sources/rs_1", false},
		{"GET", "/api/v1/indexers", false}, {"POST", "/api/v1/indexers/results/x/add", false}, {"GET", "/api/v1/rss/feeds", false},
		{"PUT", "/api/v1/categories/tv", false}, {"DELETE", "/api/v1/categories/tv", false}, {"GET", "/api/v1/categories/tv", false},
		{"POST", "/api/v1/import/sabnzbd/apply", false}, {"POST", "/api/v1/stats/reset", false}, {"GET", "/api/v1/diagnostics/bundle", false},
		{"PUT", "/api/v1/history/retention", false}, {"GET", "/api/v1/push/settings", false}, {"POST", "/api/v1/watch/scan", false},
	} {
		if got := userMay(c.method, c.path); got != c.want {
			t.Errorf("userMay(%s %s) = %v, want %v", c.method, c.path, got, c.want)
		}
	}
}

// TestRolesAndLevels fails when a role gets a level it should not: a user writes jobs but is not an
// admin, a viewer reads, and the scope of a user's token never exceeds its role.
func TestRolesAndLevels(t *testing.T) {
	for role, want := range map[Role]Level{RoleAdmin: LevelAdmin, RoleUser: LevelWrite, RoleViewer: LevelRead} {
		if got := roleLevel(role); got != want {
			t.Errorf("roleLevel(%s) = %v, want %v", role, got, want)
		}
	}
	if !validRole(RoleUser) || validRole("owner") {
		t.Error("validRole does not list admin, user and viewer exactly")
	}
	if a := actorOf(User{ID: 7, Role: RoleUser}); a != (owner.Actor{ID: 7, Scoped: true}) {
		t.Errorf("a user's actor = %+v, want scoped to itself", a)
	}
	for _, r := range []Role{RoleAdmin, RoleViewer} {
		if a := actorOf(User{ID: 7, Role: r}); a.Scoped || a.ID != 7 {
			t.Errorf("a %s's actor = %+v, want unscoped (it sees every job)", r, a)
		}
	}
	// A user's write token reaches no more than the user does.
	p := principal{hasUser: true, user: User{ID: 3, Role: RoleUser}, level: LevelWrite}
	if !p.allows(http.MethodPost, "/api/v1/jobs") || p.allows(http.MethodGet, "/api/v1/servers") || p.allows(http.MethodPut, "/api/v1/settings/general") {
		t.Error("a user's write token does not stop where the user role stops")
	}
	// A key a viewer owns reads and never writes; a key a user owns stops where the user does.
	keyed := func(role Role, scope string) principal {
		u := User{ID: 3, Role: role}
		return principal{cred: Credential{Kind: "key", Scope: scope}, keyOwner: &u}
	}
	if k := keyed(RoleViewer, "add_only"); k.allows(http.MethodPost, "/api/v1/jobs") || !k.allows(http.MethodGet, "/api/v1/queue") {
		t.Error("a key owned by a viewer must read and never write")
	}
	if k := keyed(RoleUser, "read_only"); !k.allows(http.MethodGet, "/api/v1/queue") || k.allows(http.MethodGet, "/api/v1/servers") {
		t.Error("a key owned by a user must read the queue and nothing of the servers")
	}
}
