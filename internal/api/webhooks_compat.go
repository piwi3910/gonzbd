package api

// Deprecated aliases of the webhook endpoints of v0.1.0 (/api/v1/webhooks*),
// kept over the integrations of kind custom so callers of the released API
// keep working. They answer with the v0.1.0 shapes and a Deprecation header,
// and will be removed in a later release; use /api/v1/integrations.

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/integrations"
	"github.com/piwi3910/gonzbd/internal/notify"
)

func (a *API) webhookAliasRoutes(h func(string, http.HandlerFunc)) {
	dep := func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Deprecation", "true")
			w.Header().Set("Link", `</api/v1/integrations>; rel="successor-version"`)
			f(w, r)
		}
	}
	h("GET /api/v1/webhooks/history", dep(a.webhookAliasHistory))
	h("GET /api/v1/webhooks", dep(a.webhookAliasList))
	h("POST /api/v1/webhooks", dep(a.webhookAliasCreate))
	h("GET /api/v1/webhooks/secrets", dep(a.listIntegrationSecrets))
	h("PUT /api/v1/webhooks/secrets/{name}", dep(a.putIntegrationSecret))
	h("DELETE /api/v1/webhooks/secrets/{name}", dep(a.deleteIntegrationSecret))
	h("POST /api/v1/webhooks/preview", dep(a.previewIntegrationPayload))
	h("GET /api/v1/webhooks/{id}", dep(a.webhookAliasGet))
	h("PUT /api/v1/webhooks/{id}", dep(a.webhookAliasUpdate))
	h("DELETE /api/v1/webhooks/{id}", dep(a.webhookAliasDelete))
	h("POST /api/v1/webhooks/{id}/test", dep(a.webhookAliasTest))
	h("GET /api/v1/webhooks/{id}/deliveries", dep(a.webhookAliasDeliveries))
}

// webhookOut is a webhook as v0.1.0 returned it.
type webhookOut struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	URL             string             `json:"url"`
	Method          string             `json:"method"`
	Headers         map[string]string  `json:"headers"`
	Events          []string           `json:"events"`
	Categories      []string           `json:"categories"`
	PayloadTemplate string             `json:"payload_template"`
	SigningSecret   string             `json:"signing_secret,omitempty"`
	Enabled         bool               `json:"enabled"`
	Last            *integrations.Last `json:"last,omitempty"`
}

func webhookFrom(i integrations.Integration) webhookOut {
	i = i.Masked()
	out := webhookOut{ID: i.ID, Name: i.Name, Headers: map[string]string{}, Events: []string{}, Categories: i.Categories,
		Enabled: i.Enabled, Last: i.Last}
	if out.Categories == nil {
		out.Categories = []string{}
	}
	if c := i.Custom; c != nil {
		out.URL, out.Method, out.PayloadTemplate, out.SigningSecret = c.URL, c.Method, c.PayloadTemplate, c.SigningSecret
		if c.Headers != nil {
			out.Headers = c.Headers
		}
	}
	for _, r := range i.Rules {
		out.Events = append(out.Events, r.Trigger)
	}
	return out
}

// webhookIn is the body of a create or update of v0.1.0; "enabled" defaults to true.
type webhookIn struct {
	Name            string            `json:"name"`
	URL             string            `json:"url"`
	Method          string            `json:"method"`
	Headers         map[string]string `json:"headers"`
	Events          []string          `json:"events"`
	Categories      []string          `json:"categories"`
	PayloadTemplate string            `json:"payload_template"`
	SigningSecret   string            `json:"signing_secret"`
	Enabled         *bool             `json:"enabled"`
}

func (in webhookIn) integration(id string) integrations.Integration {
	i := integrations.Integration{ID: id, Kind: integrations.KindCustom, Name: in.Name, Enabled: true, Fields: map[string]string{},
		Categories: in.Categories, Rules: []integrations.Rule{},
		Custom: &integrations.Custom{URL: in.URL, Method: in.Method, Headers: in.Headers, PayloadTemplate: in.PayloadTemplate, SigningSecret: in.SigningSecret}}
	if in.Enabled != nil {
		i.Enabled = *in.Enabled
	}
	for _, e := range in.Events {
		i.Rules = append(i.Rules, integrations.Rule{Trigger: e, Action: "request"})
	}
	return i
}

// customOnly loads the stored webhook id: an integration of another kind is not a webhook.
func (a *API) customOnly(w http.ResponseWriter, r *http.Request) (integrations.Integration, bool) {
	if a.integUnavailable(w) {
		return integrations.Integration{}, false
	}
	i, ok, err := a.integ.Get(r.Context(), r.PathValue("id"))
	switch {
	case err != nil:
		a.fail(w, err)
		return i, false
	case !ok || i.Kind != integrations.KindCustom:
		writeErr(w, http.StatusNotFound, "webhook not found", "")
		return i, false
	}
	return i, true
}

func (a *API) webhookAliasList(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	all, err := a.integ.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	hooks := []webhookOut{}
	for _, i := range all {
		if i.Kind == integrations.KindCustom {
			hooks = append(hooks, webhookFrom(i))
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Webhooks []webhookOut `json:"webhooks"`
		Events   []string     `json:"events"`
	}{hooks, integrations.Triggers})
}

func (a *API) webhookAliasGet(w http.ResponseWriter, r *http.Request) {
	if i, ok := a.customOnly(w, r); ok {
		writeJSON(w, http.StatusOK, webhookFrom(i))
	}
}

func (a *API) webhookAliasCreate(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	var in webhookIn
	if !decodeBody(w, r, &in) {
		return
	}
	i := in.integration(notify.NewID())
	if i.HasMaskedSecret() {
		writeFieldErr(w, "invalid secret", "a new webhook cannot keep a stored secret", "signing_secret")
		return
	}
	a.saveWebhookAlias(w, r, i, true)
}

func (a *API) webhookAliasUpdate(w http.ResponseWriter, r *http.Request) {
	stored, ok := a.customOnly(w, r)
	if !ok {
		return
	}
	var in webhookIn
	if !decodeBody(w, r, &in) {
		return
	}
	i := in.integration(stored.ID)
	i.KeepSecrets(stored)
	a.saveWebhookAlias(w, r, i, false)
}

func (a *API) saveWebhookAlias(w http.ResponseWriter, r *http.Request, i integrations.Integration, isNew bool) {
	if ve := i.Validate(); ve != nil {
		writeFieldErr(w, "invalid webhook", ve.Detail, ve.Field)
		return
	}
	ve, err := a.integ.Save(r.Context(), i, isNew)
	switch {
	case ve != nil:
		writeFieldErr(w, "invalid webhook", ve.Detail, ve.Field)
		return
	case errors.Is(err, integrations.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many webhooks", "at most "+strconv.Itoa(integrations.MaxIntegrations)+" integrations")
		return
	case err != nil:
		a.fail(w, err)
		return
	}
	title, code := "Webhook "+i.Name+" changed", http.StatusOK
	if isNew {
		title, code = "Webhook "+i.Name+" added", http.StatusCreated
	}
	a.note(r, "settings.integrations", activity.SourceSettings, activity.LevelInfo, title, "")
	saved, _, err := a.integ.Get(r.Context(), i.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, code, webhookFrom(saved))
}

func (a *API) webhookAliasDelete(w http.ResponseWriter, r *http.Request) {
	i, ok := a.customOnly(w, r)
	if !ok {
		return
	}
	if _, err := a.integ.Delete(r.Context(), i.ID); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.integrations", activity.SourceSettings, activity.LevelInfo, "Webhook "+i.Name+" deleted", "")
	w.WriteHeader(http.StatusNoContent)
}

// delivery is one attempt as v0.1.0 showed it.
type delivery struct {
	ID           int64     `json:"id"`
	Kind         string    `json:"kind"`
	TargetID     string    `json:"target_id"`
	TargetName   string    `json:"target_name"`
	Method       string    `json:"method"`
	At           time.Time `json:"at"`
	Event        string    `json:"event"`
	Attempt      int       `json:"attempt"`
	Status       string    `json:"status"`
	Reason       string    `json:"reason,omitempty"`
	DurationMS   int64     `json:"duration_ms"`
	HTTPMethod   string    `json:"http_method,omitempty"`
	Target       string    `json:"target,omitempty"`
	Signed       bool      `json:"signed,omitempty"`
	Request      string    `json:"request,omitempty"`
	ResponseCode int       `json:"response_code,omitempty"`
	ResponseBody string    `json:"response_body,omitempty"`
	Error        string    `json:"error,omitempty"`
}

func deliveryFrom(r integrations.Run) delivery {
	return delivery{ID: r.ID, Kind: "webhook", TargetID: r.IntegrationID, TargetName: r.IntegrationName, Method: "webhook", At: r.At,
		Event: r.Trigger, Attempt: r.Attempt, Status: r.Status, Reason: r.Reason, DurationMS: r.DurationMS, HTTPMethod: r.HTTPMethod,
		Target: r.Target, Signed: r.Signed, Request: r.Request, ResponseCode: r.ResponseCode, ResponseBody: r.ResponseBody, Error: r.Error}
}

// webhookAliasTest calls the webhook once with a sample event; the answer is the logged attempt.
func (a *API) webhookAliasTest(w http.ResponseWriter, r *http.Request) {
	i, ok := a.customOnly(w, r)
	if !ok {
		return
	}
	if a.runner == nil {
		writeErr(w, http.StatusNotImplemented, "webhooks are not available", "")
		return
	}
	res, err := a.runner.Test(r.Context(), i)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		OK bool `json:"ok"`
		delivery
	}{res.OK, deliveryFrom(res.Run)})
}

func (a *API) webhookAliasDeliveries(w http.ResponseWriter, r *http.Request) {
	i, ok := a.customOnly(w, r)
	if !ok {
		return
	}
	limit := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1..100")
			return
		}
		limit = n
	}
	runs, _, err := a.integ.Runs(r.Context(), integrations.RunFilter{Integration: i.ID, Limit: limit})
	if err != nil {
		a.fail(w, err)
		return
	}
	out := []delivery{}
	for _, run := range runs {
		out = append(out, deliveryFrom(run))
	}
	writeJSON(w, http.StatusOK, struct {
		Deliveries []delivery `json:"deliveries"`
	}{out})
}

// webhookAliasHistory lists the runs of the custom webhooks, newest first.
func (a *API) webhookAliasHistory(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	q := r.URL.Query()
	f := integrations.RunFilter{Integration: q.Get("webhook"), Result: q.Get("result"), Trigger: q.Get("event")}
	switch f.Result {
	case "", integrations.StatusOK, integrations.StatusFailed, integrations.StatusRetrying, integrations.StatusSkipped:
	default:
		writeErr(w, http.StatusBadRequest, "invalid result", "result must be ok, failed, retrying or skipped")
		return
	}
	if v := q.Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			writeErr(w, http.StatusBadRequest, "invalid before", "before must be a log id")
			return
		}
		f.Before = n
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1..200")
			return
		}
		f.Limit = n
	}
	runs, next, err := a.integ.Runs(r.Context(), f)
	if err != nil {
		a.fail(w, err)
		return
	}
	ds := []delivery{}
	for _, run := range runs {
		if run.Kind == integrations.KindCustom {
			ds = append(ds, deliveryFrom(run))
		}
	}
	all, _ := a.integ.List(r.Context())
	targets := []logTarget{}
	for _, i := range all {
		if i.Kind == integrations.KindCustom {
			targets = append(targets, logTarget{notify.TargetWebhook, i.ID, i.Name, "webhook"})
		}
	}
	writeJSON(w, http.StatusOK, struct {
		Deliveries []delivery  `json:"deliveries"`
		Next       int64       `json:"next,omitempty"`
		EventKeys  []string    `json:"event_keys"`
		Webhooks   []logTarget `json:"webhooks"`
	}{ds, next, integrations.Triggers, targets})
}
