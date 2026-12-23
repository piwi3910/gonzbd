package results

import (
	"strings"
	"testing"
)

func TestParseModes(t *testing.T) {
	log := strings.Join([]string{
		`{"msg":"request","path":"/sabnzbd/api","query":"mode=version&apikey=REDACTED","status":200}`,
		`{"msg":"request","path":"/sabnzbd/api","query":"mode=queue&name=delete&value=x","status":200}`,
		`{"msg":"request","path":"/api","query":"mode=history&output=json","status":500}`,
		`{"msg":"request","path":"/api/v1/queue","query":"mode=queue","status":200}`,
		`{"msg":"listening"}`,
		`not json`,
	}, "\n")
	got := ParseModes(log)
	if got["version"].Count != 1 || got["queue:delete"].Count != 1 {
		t.Fatalf("modes = %+v", got)
	}
	if got["history"].Errors != 1 {
		t.Fatalf("history = %+v", got["history"])
	}
	if len(got) != 3 {
		t.Fatalf("UI API must not count: %+v", got)
	}
}

func TestRenderListsEverySupportedMode(t *testing.T) {
	run := Run{
		Date:   "2026-01-02T03:04:05Z",
		Sonarr: &App{Name: "Sonarr", Checks: []Check{{Name: "import", Pass: true}}, Modes: map[string]ModeStat{"version": {Count: 2}}},
		Radarr: &App{Name: "Radarr", Checks: []Check{{Name: "import", Pass: false}}, Modes: map[string]ModeStat{"queue": {Count: 3, Errors: 1}, "fullstatus": {Count: 1}}},
	}
	md := Render(run)
	for _, m := range SupportedModes {
		if !strings.Contains(md, "| `"+m+"` |") {
			t.Errorf("mode %s missing", m)
		}
	}
	for _, want := range []string{
		"| `version` | yes (2) | no | pass |",
		"| `addurl` | no | no | supported, not exercised by this run |",
		"| `queue` | no | yes (3) | fail (1 of 3 requests not 2xx) |",
		"| `fullstatus` | no | yes (1) | pass (used, not in the supported list) |",
		"| import | pass | fail |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
}

func TestRenderEmpty(t *testing.T) {
	md := Render(Run{})
	if !strings.Contains(md, "No integration run") || !strings.Contains(md, "| `get_cats` | no | no |") {
		t.Fatal(md)
	}
}

func TestParseQbitEndpoints(t *testing.T) {
	log := strings.Join([]string{
		`{"msg":"request","method":"POST","path":"/api/v2/auth/login","query":"","status":200}`,
		`{"msg":"request","method":"GET","path":"/gonzbd/api/v2/torrents/info","query":"category=tv-sonarr","status":200}`,
		`{"msg":"request","method":"GET","path":"/api/v2/torrents/info","query":"","status":403}`,
		`{"msg":"request","method":"GET","path":"/api/v1/queue","query":"","status":200}`,
		`{"msg":"request","method":"GET","path":"/api","query":"mode=queue","status":200}`,
		`not json`,
	}, "\n")
	got := ParseQbitEndpoints(log)
	if got["POST /api/v2/auth/login"].Count != 1 {
		t.Fatalf("login: %+v", got)
	}
	if s := got["GET /api/v2/torrents/info"]; s.Count != 2 || s.Errors != 1 {
		t.Fatalf("info with a base path and a 403: %+v", s)
	}
	if len(got) != 2 {
		t.Fatalf("the native and the SABnzbd API must not count: %+v", got)
	}
}
