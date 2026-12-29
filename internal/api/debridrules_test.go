package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/settings"
)

func debridRulesEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	fake := debridtest.New(t, debrid.RealDebrid)
	acc := debrid.NewAccounts(e.st)
	mgr := debrid.NewManager(debrid.Options{
		Accounts: acc,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL:  func(debrid.Service) string { return fake.BaseURL() },
	})
	rules := debrid.NewRules(settings.New(e.st))
	cats := categories.NewRepo(e.st)
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set, Debrid: mgr, DebridRules: rules,
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: cats, DebridAccounts: acc, DebridPicker: mgr, DebridRules: rules}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

// TestDebridRulesSettings (GONZBD-294): /settings/debrid-rules reads and replaces the ordered rule list,
// refuses a rule that names an unknown account, a bad kind or a bad step, keeps the order it was given,
// and /settings/debrid-rules/test says which rule a sample matches, for the saved rules or a draft.
func TestDebridRulesSettings(t *testing.T) {
	e := debridRulesEnv(t)
	acct := e.createAccount(t, "main")
	var got debridRulesDTO
	e.json(t, http.MethodGet, "/api/v1/settings/debrid-rules", "", http.StatusOK, &got)
	if len(got.Rules) != 0 || len(got.Kinds) != 3 || len(got.Steps) != 4 || got.UncachedMaxWait != 0 {
		t.Errorf("before: %+v", got)
	}
	for _, bad := range []string{
		`{"rules":[{"name":"x","enabled":true,"accounts":["deb_nope"]}]}`,
		`{"rules":[{"name":"x","enabled":true,"match":{"kinds":["nzb"]}}]}`,
		`{"rules":[{"name":"x","enabled":true,"routes":["sometimes"]}]}`,
		`{"rules":[{"name":"","enabled":true}]}`,
		`{"rules":[{"name":"x","enabled":true,"match":{"min_size":9,"max_size":3}}]}`,
		`{"rules":[],"uncached_max_wait":-1}`,
		`{"rules":[],"nope":1}`,
	} {
		e.json(t, http.MethodPut, "/api/v1/settings/debrid-rules", bad, http.StatusBadRequest, nil)
	}
	body := `{"uncached_max_wait":900,"rules":[
	  {"name":"Big packs","enabled":true,"only_when_cached":true,"accounts":["` + acct + `"],"match":{"categories":["tv"],"min_size":10737418240,"kinds":["magnet","torrent_file"]}},
	  {"name":"Everything else","enabled":true,"direct":true}]}`
	e.json(t, http.MethodPut, "/api/v1/settings/debrid-rules", body, http.StatusOK, &got)
	if len(got.Rules) != 2 || got.Rules[0].Name != "Big packs" || got.Rules[1].Name != "Everything else" || got.Rules[0].ID == "" || got.Rules[0].ID == got.Rules[1].ID || got.UncachedMaxWait != 900 {
		t.Fatalf("after: %+v", got)
	}
	first := got.Rules[0].ID
	var again debridRulesDTO
	e.json(t, http.MethodGet, "/api/v1/settings/debrid-rules", "", http.StatusOK, &again)
	if len(again.Rules) != 2 || again.Rules[0].ID != first || again.Rules[0].Match.MinSize != 10<<30 || !again.Rules[0].OnlyWhenCached || len(again.Rules[0].Accounts) != 1 {
		t.Errorf("read back: %+v", again)
	}

	var res ruleTestDTO
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-rules/test", `{"sample":{"category":"tv","size":20000000000,"kind":"magnet"}}`, http.StatusOK, &res)
	if res.Source != "rule" || res.Rule == nil || res.Rule.Name != "Big packs" || res.Position != 0 || len(res.Accounts) != 1 || res.Accounts[0] != acct {
		t.Errorf("sample 1: %+v", res)
	}
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-rules/test", `{"sample":{"category":"tv","size":5,"kind":"magnet"}}`, http.StatusOK, &res)
	if res.Rule == nil || res.Rule.Name != "Everything else" || res.Position != 1 || !res.Direct || len(res.Outcomes) != 1 || res.Outcomes[0].Route != "torrent" {
		t.Errorf("sample 2: %+v", res)
	}
	// A draft of the rules is tested without being saved.
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-rules/test", `{"sample":{"category":"tv","kind":"magnet"},"rules":{"rules":[{"name":"draft","enabled":true,"match":{"categories":["tv"]},"direct":true}]}}`, http.StatusOK, &res)
	if res.Rule == nil || res.Rule.Name != "draft" {
		t.Errorf("a draft: %+v", res)
	}
	e.json(t, http.MethodGet, "/api/v1/settings/debrid-rules", "", http.StatusOK, &again)
	if len(again.Rules) != 2 {
		t.Errorf("testing a draft changed the saved rules: %+v", again)
	}
	e.json(t, http.MethodPost, "/api/v1/settings/debrid-rules/test", `{"sample":{"kind":"zip"}}`, http.StatusBadRequest, nil)
	e.json(t, http.MethodPut, "/api/v1/settings/debrid-rules", `{"rules":[]}`, http.StatusOK, &got)
	if len(got.Rules) != 0 || got.Rules == nil {
		t.Errorf("cleared: %+v", got)
	}
}
