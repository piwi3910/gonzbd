package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/intake"
)

// Routing rules for debrid (GONZBD-294): an ordered list of rules, each matching on the category, a size
// range, the indexer, a tracker and the kind of download, that picks a debrid account (or none), the
// route list and the wait limit. The first matching rule wins; the category's setting is the fallback.

func (a *API) debridRulesRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/debrid-rules", a.getDebridRules)
	h("PUT /api/v1/settings/debrid-rules", a.putDebridRules)
	h("POST /api/v1/settings/debrid-rules/test", a.testDebridRules)
}

type debridRulesDTO struct {
	Rules []debrid.Rule `json:"rules"`
	// UncachedMaxWait is the default wait, in seconds, at a debrid_uncached step; 0 is no limit.
	UncachedMaxWait int `json:"uncached_max_wait"`
	// Kinds and Steps are the values a rule may use.
	Kinds []string `json:"kinds"`
	Steps []string `json:"steps"`
}

func (a *API) debridRulesStore(w http.ResponseWriter) *debrid.Rules {
	if a.debridRules == nil {
		writeErr(w, http.StatusNotImplemented, "routing rules are not available", "")
		return nil
	}
	return a.debridRules
}

func (a *API) debridRulesBody(rs debrid.RuleSet) debridRulesDTO {
	if rs.Rules == nil {
		rs.Rules = []debrid.Rule{}
	}
	for i := range rs.Rules {
		r := &rs.Rules[i]
		m := &r.Match
		for _, l := range []*[]string{&m.Categories, &m.Indexers, &m.Trackers, &m.Kinds, &r.Accounts, &r.Routes} {
			if *l == nil {
				*l = []string{}
			}
		}
	}
	return debridRulesDTO{Rules: rs.Rules, UncachedMaxWait: rs.UncachedMaxWait, Kinds: debrid.RuleKinds,
		Steps: []string{"debrid_cached", "torrent", "debrid_uncached", "refuse"}}
}

func (a *API) getDebridRules(w http.ResponseWriter, r *http.Request) {
	st := a.debridRulesStore(w)
	if st == nil {
		return
	}
	rs, err := st.Get(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.debridRulesBody(rs))
}

type debridRulesIn struct {
	Rules           []debrid.Rule `json:"rules"`
	UncachedMaxWait int           `json:"uncached_max_wait"`
}

// normaliseRules checks a rule set against the accounts that exist.
func (a *API) normaliseRules(ctx context.Context, in debridRulesIn) (debrid.RuleSet, error) {
	known := map[string]bool{}
	if a.debrid != nil {
		list, err := a.debrid.Accounts().List(ctx)
		if err != nil {
			return debrid.RuleSet{}, err
		}
		for _, acc := range list {
			known[acc.ID] = true
		}
	}
	return debrid.RuleSet{Rules: in.Rules, UncachedMaxWait: in.UncachedMaxWait}.Normalise(func(id string) bool { return known[id] })
}

// putDebridRules replaces the whole list: the order of the list is the order of the rules.
func (a *API) putDebridRules(w http.ResponseWriter, r *http.Request) {
	st := a.debridRulesStore(w)
	if st == nil {
		return
	}
	var body debridRulesIn
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	rs, err := a.normaliseRules(r.Context(), body)
	if errors.Is(err, debrid.ErrInvalidRules) {
		writeErr(w, http.StatusBadRequest, "invalid routing rules", strings.TrimPrefix(err.Error(), debrid.ErrInvalidRules.Error()+": "))
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	if err := st.Put(r.Context(), rs); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.debrid_rules", "settings", "info", "Debrid routing rules changed", "")
	writeJSON(w, http.StatusOK, a.debridRulesBody(rs))
}

type ruleSampleIn struct {
	Category string   `json:"category"`
	Size     int64    `json:"size"`
	Indexer  string   `json:"indexer"`
	Trackers []string `json:"trackers"`
	Kind     string   `json:"kind"`
}

type ruleOutcomeDTO struct {
	Cache      string `json:"cache,omitempty"`
	Route      string `json:"route"`
	ReasonCode string `json:"reason_code"`
	Wait       int    `json:"wait,omitempty"`
}

type ruleTestDTO struct {
	// Source is "rule" (a rule matched), "category" (none did, the category's setting applies) or "none"
	// (no debrid account applies).
	Source string `json:"source"`
	// Rule is the rule that matched and Position its index in the list (-1 when none did).
	Rule     *debrid.Rule `json:"rule"`
	Position int          `json:"position"`
	Category string       `json:"category"`
	Direct   bool         `json:"direct"`
	// Accounts is the group of accounts in priority order; Routes and UnknownRoutes the lists that apply.
	Accounts      []string         `json:"accounts"`
	Routes        []string         `json:"routes"`
	UnknownRoutes []string         `json:"unknown_routes"`
	Outcomes      []ruleOutcomeDTO `json:"outcomes"`
}

// testDebridRules says where a sample download would go, under the saved rules or the draft in the
// request; nothing is fetched, asked or stored.
func (a *API) testDebridRules(w http.ResponseWriter, r *http.Request) {
	if a.intake == nil {
		writeErr(w, http.StatusNotImplemented, "routing rules are not available", "")
		return
	}
	var body struct {
		Sample ruleSampleIn   `json:"sample"`
		Rules  *debridRulesIn `json:"rules"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if k := strings.TrimSpace(body.Sample.Kind); k != "" && k != debrid.RuleKindMagnet && k != debrid.RuleKindTorrentFile && k != debrid.RuleKindHosterLink {
		writeFieldErr(w, "invalid kind", "use torrent_file, magnet or hoster_link", "sample.kind")
		return
	}
	var draft *debrid.RuleSet
	if body.Rules != nil {
		rs, err := a.normaliseRules(r.Context(), *body.Rules)
		if errors.Is(err, debrid.ErrInvalidRules) {
			writeErr(w, http.StatusBadRequest, "invalid routing rules", strings.TrimPrefix(err.Error(), debrid.ErrInvalidRules.Error()+": "))
			return
		}
		if err != nil {
			a.fail(w, err)
			return
		}
		draft = &rs
	}
	res, err := a.intake.TestDebridRules(r.Context(), intake.RuleSample{
		Category: body.Sample.Category, Size: body.Sample.Size, Indexer: body.Sample.Indexer, Trackers: body.Sample.Trackers, Kind: body.Sample.Kind,
	}, draft)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := ruleTestDTO{Source: res.Source, Rule: res.Rule, Position: res.Position, Category: res.Category, Direct: res.Direct,
		Accounts: res.Accounts, Routes: res.Routes, UnknownRoutes: res.UnknownRoutes, Outcomes: []ruleOutcomeDTO{}}
	for _, o := range res.Outcomes {
		out.Outcomes = append(out.Outcomes, ruleOutcomeDTO{Cache: o.Cache, Route: o.Route, ReasonCode: o.Code, Wait: o.Wait})
	}
	writeJSON(w, http.StatusOK, out)
}
