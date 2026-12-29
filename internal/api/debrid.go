package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/job"
)

// Debrid accounts (GONZBD-227): the API token of a debrid service. The API shows the token masked
// and keeps the stored one when a client sends the mask back; masking is not encryption. A test
// calls the service's own "who am I" endpoint with the token.

func (a *API) debridRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/debrid-accounts", a.listDebridAccounts)
	h("POST /api/v1/settings/debrid-accounts", a.createDebridAccount)
	h("POST /api/v1/settings/debrid-accounts/test", a.testDebridAccount)
	h("PUT /api/v1/settings/debrid-accounts/{id}", a.updateDebridAccount)
	h("DELETE /api/v1/settings/debrid-accounts/{id}", a.deleteDebridAccount)
	h("GET /api/v1/notifications/debrid-expiry", a.getDebridExpiry)
	h("PUT /api/v1/notifications/debrid-expiry", a.putDebridExpiry)
	h("GET /api/v1/settings/routing", a.getRouting)
	h("PUT /api/v1/settings/routing", a.putRouting)
	a.debridRulesRoutes(h)
}

type debridAccountDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Service   string `json:"service"`
	Token     string `json:"token"` // always the mask
	Slots     int    `json:"slots"`
	CreatedAt string `json:"created_at"`
	// Health is what is known of the account right now (GONZBD-295); only the list has it.
	Health *debridHealthDTO `json:"health,omitempty"`
}

// debridHealthDTO is an account's health: the token, the premium, the slots, the recent errors and
// the back-off of a rate-limited or failing service.
type debridHealthDTO struct {
	// State: ok, unknown, refused, expired, down, rate_limited or full.
	State string `json:"state"`
	// Token: valid, refused or unknown.
	Token         string                 `json:"token"`
	Username      string                 `json:"username,omitempty"`
	Premium       *bool                  `json:"premium,omitempty"`
	PremiumEndsAt *string                `json:"premium_expires_at,omitempty"`
	PremiumDays   *int                   `json:"premium_days_left,omitempty"`
	SlotsInUse    int                    `json:"slots_in_use"`
	Slots         int                    `json:"slots"`
	BackoffUntil  *string                `json:"backoff_until,omitempty"`
	CheckedAt     *string                `json:"checked_at,omitempty"`
	RecentErrors  []debridHealthErrorDTO `json:"recent_errors"`
	ExpiringSoon  bool                   `json:"premium_expiring"`
}

type debridHealthErrorDTO struct {
	At      string `json:"at"`
	Message string `json:"message"`
}

func toHealthDTO(st debrid.AccountStatus, warnDays int) *debridHealthDTO {
	h := &debridHealthDTO{State: st.State, Token: st.Token, Username: st.Username, SlotsInUse: st.SlotsUsed, Slots: st.Slots, RecentErrors: []debridHealthErrorDTO{}}
	if st.PremiumKnown {
		p := st.Premium
		h.Premium = &p
		if !st.Expires.IsZero() {
			e, d := st.Expires.UTC().Format(time.RFC3339), st.DaysLeft
			h.PremiumEndsAt, h.PremiumDays = &e, &d
			h.ExpiringSoon = time.Until(st.Expires) <= time.Duration(warnDays)*24*time.Hour
		}
	}
	if !st.BackoffUntil.IsZero() {
		b := st.BackoffUntil.UTC().Format(time.RFC3339)
		h.BackoffUntil = &b
	}
	if !st.CheckedAt.IsZero() {
		c := st.CheckedAt.UTC().Format(time.RFC3339)
		h.CheckedAt = &c
	}
	for _, e := range st.Errors {
		h.RecentErrors = append(h.RecentErrors, debridHealthErrorDTO{At: e.At.UTC().Format(time.RFC3339), Message: e.Message})
	}
	return h
}

type debridServiceDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// CacheCheck says Gonzo can ask the service whether a torrent is cached (GONZBD-293); a service
	// without it counts as "unknown" for the category's policy.
	CacheCheck bool `json:"cache_check"`
}

type debridAccountsResponse struct {
	Accounts []debridAccountDTO `json:"accounts"`
	Services []debridServiceDTO `json:"services"`
}

func toDebridDTO(acc debrid.Account) debridAccountDTO {
	return debridAccountDTO{ID: acc.ID, Name: acc.Name, Service: string(acc.Service), Token: debrid.Masked, Slots: acc.Slots, CreatedAt: acc.CreatedAt.UTC().Format(time.RFC3339)}
}

func (a *API) debridStore(w http.ResponseWriter) *debrid.Accounts {
	if a.debrid == nil {
		writeErr(w, http.StatusNotImplemented, "debrid services are not available", "")
		return nil
	}
	return a.debrid.Accounts()
}

func (a *API) listDebridAccounts(w http.ResponseWriter, r *http.Request) {
	resp := debridAccountsResponse{Accounts: []debridAccountDTO{}, Services: []debridServiceDTO{}}
	for _, s := range debrid.Services {
		resp.Services = append(resp.Services, debridServiceDTO{ID: string(s), Label: s.Label(), CacheCheck: s.CacheCheck()})
	}
	if a.debrid != nil {
		list, err := a.debrid.Accounts().List(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		status, err := a.debrid.Statuses(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		warnDays := a.debrid.Accounts().WarningDays(r.Context())
		for _, acc := range list {
			dto := toDebridDTO(acc)
			if st, ok := status[acc.ID]; ok {
				dto.Health = toHealthDTO(st, warnDays)
			}
			resp.Accounts = append(resp.Accounts, dto)
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

type debridAccountBody struct {
	Name    string `json:"name"`
	Service string `json:"service"`
	Token   string `json:"token"`
	// Slots is how many jobs may run at the account at once (0: no limit of Gonzo's); a body that
	// leaves it out keeps the stored value of an account and means 0 for a new one.
	Slots *int `json:"slots"`
}

func (a *API) readDebridBody(w http.ResponseWriter, r *http.Request) (debridAccountBody, bool) {
	var body debridAccountBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return body, false
	}
	return body, true
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func (a *API) debridFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, debrid.ErrInvalid):
		writeFieldErr(w, "invalid debrid account", err.Error(), "token")
	case errors.Is(err, debrid.ErrExists):
		writeFieldErr(w, "name already used", "an account of that name exists", "name")
	case errors.Is(err, debrid.ErrAccountNotFound):
		writeErr(w, http.StatusNotFound, "debrid account not found", "")
	default:
		a.fail(w, err)
	}
}

func (a *API) createDebridAccount(w http.ResponseWriter, r *http.Request) {
	store := a.debridStore(w)
	if store == nil {
		return
	}
	body, ok := a.readDebridBody(w, r)
	if !ok {
		return
	}
	acc, err := store.Create(r.Context(), debrid.Account{Name: body.Name, Service: debrid.Service(body.Service), Token: body.Token, Slots: derefInt(body.Slots)})
	if err != nil {
		a.debridFail(w, err)
		return
	}
	a.note(r, "settings.debrid_account", "settings", "info", "Debrid account added", acc.Service.Label()+": "+acc.Name)
	writeJSON(w, http.StatusCreated, toDebridDTO(acc))
}

func (a *API) updateDebridAccount(w http.ResponseWriter, r *http.Request) {
	store := a.debridStore(w)
	if store == nil {
		return
	}
	body, ok := a.readDebridBody(w, r)
	if !ok {
		return
	}
	slots := body.Slots
	if slots == nil {
		old, err := store.Get(r.Context(), r.PathValue("id"))
		if err != nil {
			a.debridFail(w, err)
			return
		}
		slots = &old.Slots
	}
	acc, err := store.Update(r.Context(), r.PathValue("id"), debrid.Account{Name: body.Name, Service: debrid.Service(body.Service), Token: body.Token, Slots: *slots})
	if err != nil {
		a.debridFail(w, err)
		return
	}
	a.probes.forget("debrid:" + acc.ID)
	a.note(r, "settings.debrid_account", "settings", "info", "Debrid account changed", acc.Service.Label()+": "+acc.Name)
	writeJSON(w, http.StatusOK, toDebridDTO(acc))
}

func (a *API) deleteDebridAccount(w http.ResponseWriter, r *http.Request) {
	store := a.debridStore(w)
	if store == nil {
		return
	}
	acc, err := store.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.debridFail(w, err)
		return
	}
	if _, err := store.Delete(r.Context(), acc.ID); err != nil {
		a.fail(w, err)
		return
	}
	a.probes.forget("debrid:" + acc.ID)
	a.note(r, "settings.debrid_account", "settings", "info", "Debrid account removed", acc.Service.Label()+": "+acc.Name)
	w.WriteHeader(http.StatusNoContent)
}

type debridTestBody struct {
	ID      string `json:"id"`
	Service string `json:"service"`
	Token   string `json:"token"`
}

type debridTestResponse struct {
	OK       bool    `json:"ok"`
	Username string  `json:"username,omitempty"`
	Premium  bool    `json:"premium"`
	Expires  *string `json:"expires_at,omitempty"`
	Error    string  `json:"error,omitempty"`
}

// testDebridAccount checks a token: the one of a stored account (id; a token of the mask or none uses
// the stored one) or a service and token from a form that is not saved yet. A refused token or a
// service that is down is an answer with ok false, not an error of this call.
func (a *API) testDebridAccount(w http.ResponseWriter, r *http.Request) {
	store := a.debridStore(w)
	if store == nil {
		return
	}
	var body debridTestBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	acc := debrid.Account{Name: "test", Service: debrid.Service(body.Service), Token: body.Token}
	// The result is remembered for the stored account only when it is the stored token that was tried.
	storedToken := false
	if body.ID != "" {
		stored, err := store.Get(r.Context(), body.ID)
		if err != nil {
			a.debridFail(w, err)
			return
		}
		if acc.Service == "" {
			acc.Service = stored.Service
		}
		if acc.Token == "" || acc.Token == debrid.Masked {
			acc.Token = stored.Token
			storedToken = acc.Service == stored.Service
		}
	}
	acc, err := acc.Check()
	if err != nil {
		a.debridFail(w, err)
		return
	}
	// The stored account's own client reports what the test finds to its health (GONZBD-295).
	var cl debrid.Client
	if storedToken {
		cl, err = a.debrid.Client(r.Context(), body.ID)
	} else {
		cl, err = a.debrid.For(acc)
	}
	if err != nil {
		a.debridFail(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	info, err := cl.Verify(ctx)
	if storedToken && (err == nil || errors.Is(err, debrid.ErrAuth)) {
		// A service that is down says nothing about the token, so only an answer is remembered.
		a.probes.record("debrid:"+body.ID, err == nil)
	}
	if err != nil {
		msg := err.Error()
		if errors.Is(err, debrid.ErrAuth) {
			msg = acc.Service.Label() + " refused the API token"
		}
		writeJSON(w, http.StatusOK, debridTestResponse{Error: msg})
		return
	}
	resp := debridTestResponse{OK: true, Username: info.Username, Premium: info.Premium}
	if !info.Expires.IsZero() {
		e := info.Expires.UTC().Format(time.RFC3339)
		resp.Expires = &e
	}
	writeJSON(w, http.StatusOK, resp)
}

// checkDebridRoute validates the value of a category's debrid_account: empty, "none" or the id of an
// account.
func (a *API) checkDebridRoute(ctx context.Context, id string) error {
	if id == "" || id == categories.DebridNone {
		return nil
	}
	if a.debrid == nil {
		return errors.New("no debrid accounts are available")
	}
	if _, err := a.debrid.Accounts().Get(ctx, id); err != nil {
		return errors.New("no such debrid account")
	}
	return nil
}

// checkTorboxAccount accepts "" (the category picks one) or the id of a TorBox account: only TorBox has
// a Usenet downloader (GONZBD-296).
func (a *API) checkTorboxAccount(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	if a.debrid == nil {
		return errors.New("no debrid accounts are available")
	}
	acc, err := a.debrid.Accounts().Get(ctx, id)
	if err != nil {
		return errors.New("no such debrid account")
	}
	if acc.Service != debrid.TorBox {
		return errors.New("only a TorBox account has a Usenet downloader")
	}
	return nil
}

// routeDTO is the route a torrent took and why (GONZBD-293): the cache check of a debrid service
// and the policy of the category decided it.
type routeDTO struct {
	// Route is "debrid" (the service fetches it) or "torrent" (Gonzo's BitTorrent client does).
	Route string `json:"route"`
	// Cache is what the check said: cached, not_cached or unknown; absent when none was made.
	Cache string `json:"cache,omitempty"`
	// ReasonCode is a stable code: cache_off, chosen, cached, not_cached, no_check, check_failed,
	// no_hash or torrent_unavailable. Reason is the same in English.
	ReasonCode string `json:"reason_code,omitempty"`
	Reason     string `json:"reason,omitempty"`
	// Service is the debrid service's name.
	Service string `json:"service,omitempty"`
	// RuleID and RuleName are the routing rule (GONZBD-294) that picked the route; absent when none did.
	RuleID   string `json:"rule_id,omitempty"`
	RuleName string `json:"rule_name,omitempty"`
}

func toRouteDTO(r *job.Route) *routeDTO {
	if r == nil {
		return nil
	}
	return &routeDTO{Route: r.Route, Cache: r.Cache, ReasonCode: r.Code, Reason: r.Reason, Service: r.Service, RuleID: r.RuleID, RuleName: r.RuleName}
}

// routingDTO is the routing of torrents that go to a debrid account (GONZBD-293): the ordered list of
// routes tried for a torrent, as a global default (the default category's) and per category. Routing
// rules (GONZBD-294) add matching on top of the same lists.
type routingDTO struct {
	// Default is the list a category without its own follows; Routes empty means the built-in
	// [debrid_cached, debrid_uncached]. UnknownRoutes is the list for a torrent the cache check cannot
	// place; empty treats it as not cached.
	Routes        []string `json:"routes"`
	UnknownRoutes []string `json:"unknown_routes"`
	// Categories lists the categories' own lists; an empty list follows the default.
	Categories []routingCategoryDTO `json:"categories"`
	// Steps are the values a list may hold.
	Steps []string `json:"steps"`
}

type routingCategoryDTO struct {
	Name          string   `json:"name"`
	Routes        []string `json:"routes"`
	UnknownRoutes []string `json:"unknown_routes"`
}

func (a *API) routingRepo(w http.ResponseWriter) *categories.Repo {
	if a.intake == nil || a.intake.Categories() == nil {
		writeErr(w, http.StatusNotImplemented, "categories are not available", "")
		return nil
	}
	return a.intake.Categories()
}

func (a *API) getRouting(w http.ResponseWriter, r *http.Request) {
	repo := a.routingRepo(w)
	if repo == nil {
		return
	}
	list, err := repo.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	out := routingDTO{Routes: []string{}, UnknownRoutes: []string{}, Categories: []routingCategoryDTO{}, Steps: []string{"debrid_cached", "torrent", "debrid_uncached", "refuse"}}
	for _, c := range list {
		if c.Name == categories.Default {
			out.Routes, out.UnknownRoutes = nonNil(c.DebridRoutes), nonNil(c.DebridUnknownRoutes)
			continue
		}
		out.Categories = append(out.Categories, routingCategoryDTO{Name: c.Name, Routes: nonNil(c.DebridRoutes), UnknownRoutes: nonNil(c.DebridUnknownRoutes)})
	}
	writeJSON(w, http.StatusOK, out)
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// putRouting replaces the global default lists; a category's own lists are set with PUT
// /api/v1/categories/{name} (debrid_routes, debrid_unknown_routes).
func (a *API) putRouting(w http.ResponseWriter, r *http.Request) {
	repo := a.routingRepo(w)
	if repo == nil {
		return
	}
	var body struct {
		Routes        *[]string `json:"routes"`
		UnknownRoutes *[]string `json:"unknown_routes"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	def, err := repo.Get(r.Context(), categories.Default)
	if err != nil {
		a.fail(w, err)
		return
	}
	if body.Routes != nil {
		def.DebridRoutes = *body.Routes
	}
	if body.UnknownRoutes != nil {
		def.DebridUnknownRoutes = *body.UnknownRoutes
	}
	if !categories.ValidRoutes(def.DebridRoutes) {
		writeFieldErr(w, "invalid routes", "use debrid_cached, torrent, debrid_uncached or refuse, at most 8", "routes")
		return
	}
	if !categories.ValidRoutes(def.DebridUnknownRoutes) {
		writeFieldErr(w, "invalid routes", "use debrid_cached, torrent, debrid_uncached or refuse, at most 8", "unknown_routes")
		return
	}
	if err := repo.Put(r.Context(), def); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.routing", "settings", "info", "Routing of torrents changed", strings.Join(def.DebridRoutes, ", "))
	a.getRouting(w, r)
}

// debridExpiryDTO is when a debrid account's premium raises its warning (GONZBD-328).
type debridExpiryDTO struct {
	// WarningDays is how many days before the end of a premium the warning is raised, once; 1 to 90.
	WarningDays int `json:"warning_days"`
}

func (a *API) getDebridExpiry(w http.ResponseWriter, r *http.Request) {
	st := a.debridStore(w)
	if st == nil {
		return
	}
	writeJSON(w, http.StatusOK, debridExpiryDTO{WarningDays: st.WarningDays(r.Context())})
}

func (a *API) putDebridExpiry(w http.ResponseWriter, r *http.Request) {
	st := a.debridStore(w)
	if st == nil {
		return
	}
	var in debridExpiryDTO
	if !decodeBody(w, r, &in) {
		return
	}
	if err := st.SetWarningDays(r.Context(), in.WarningDays); err != nil {
		writeFieldErr(w, "invalid warning", err.Error(), "warning_days")
		return
	}
	a.note(r, "settings.debrid_expiry", "settings", "info", "Debrid premium warning changed", strconv.Itoa(in.WarningDays)+" days")
	writeJSON(w, http.StatusOK, debridExpiryDTO{WarningDays: in.WarningDays})
}
