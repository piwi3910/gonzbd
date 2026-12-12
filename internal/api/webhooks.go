package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/notify"
)

// webhookRoutes registers the webhooks (GONZBD-139): outgoing HTTP calls on
// events, their secrets and their delivery log.
func (a *API) webhookRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/webhooks", a.listWebhooks)
	h("POST /api/v1/webhooks", a.createWebhook)
	h("GET /api/v1/webhooks/secrets", a.listWebhookSecrets)
	h("PUT /api/v1/webhooks/secrets/{name}", a.putWebhookSecret)
	h("DELETE /api/v1/webhooks/secrets/{name}", a.deleteWebhookSecret)
	h("POST /api/v1/webhooks/preview", a.previewWebhook)
	h("GET /api/v1/webhooks/{id}", a.getWebhook)
	h("PUT /api/v1/webhooks/{id}", a.updateWebhook)
	h("DELETE /api/v1/webhooks/{id}", a.deleteWebhook)
	h("POST /api/v1/webhooks/{id}/test", a.testWebhook)
	h("GET /api/v1/webhooks/{id}/deliveries", a.webhookDeliveries)
}

func (a *API) hooksUnavailable(w http.ResponseWriter) bool {
	if a.hooks == nil {
		writeErr(w, http.StatusNotImplemented, "webhooks are not available", "")
		return true
	}
	return false
}

// webhookIn is the body of a create or update. Omitted fields take their
// defaults; "enabled" defaults to true.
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

func (in webhookIn) webhook(id string) notify.Webhook {
	w := notify.Webhook{ID: id, Name: in.Name, URL: in.URL, Method: in.Method, Headers: in.Headers, Events: in.Events,
		Categories: in.Categories, PayloadTemplate: in.PayloadTemplate, SigningSecret: in.SigningSecret, Enabled: true}
	if in.Enabled != nil {
		w.Enabled = *in.Enabled
	}
	return w
}

type webhookList struct {
	Webhooks []notify.Webhook `json:"webhooks"`
	// Events lists the event keys a webhook can subscribe to.
	Events []string `json:"events"`
}

func (a *API) listWebhooks(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	hooks, err := a.hooks.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	for i := range hooks {
		hooks[i] = hooks[i].Masked()
	}
	writeJSON(w, http.StatusOK, webhookList{Webhooks: hooks, Events: notify.WebhookEvents})
}

func (a *API) getWebhook(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	h, ok, err := a.hooks.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "webhook not found", "")
		return
	}
	writeJSON(w, http.StatusOK, h.Masked())
}

func (a *API) createWebhook(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	var in webhookIn
	if !decodeBody(w, r, &in) {
		return
	}
	h := in.webhook(notify.NewID())
	if h.SigningSecret == notify.MaskedSecret {
		writeFieldErr(w, "invalid secret", "a new webhook cannot keep a stored secret", "signing_secret")
		return
	}
	a.saveWebhook(w, r, h, true)
}

func (a *API) updateWebhook(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	stored, ok, err := a.hooks.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "webhook not found", "")
		return
	}
	var in webhookIn
	if !decodeBody(w, r, &in) {
		return
	}
	h := in.webhook(stored.ID)
	h.KeepSecrets(stored)
	a.saveWebhook(w, r, h, false)
}

func (a *API) saveWebhook(w http.ResponseWriter, r *http.Request, h notify.Webhook, isNew bool) {
	if ve := h.Validate(); ve != nil {
		writeFieldErr(w, "invalid webhook", ve.Detail, ve.Field)
		return
	}
	ve, err := a.hooks.Save(r.Context(), h, isNew)
	switch {
	case ve != nil:
		writeFieldErr(w, "invalid webhook", ve.Detail, ve.Field)
		return
	case errors.Is(err, notify.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many webhooks", "at most "+strconv.Itoa(notify.MaxWebhooks)+" webhooks")
		return
	case err != nil:
		a.fail(w, err)
		return
	}
	title, code := "Webhook "+h.Name+" changed", http.StatusOK
	if isNew {
		title, code = "Webhook "+h.Name+" added", http.StatusCreated
	}
	a.note(r, "settings.webhooks", activity.SourceSettings, activity.LevelInfo, title, "")
	saved, _, err := a.hooks.Get(r.Context(), h.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, code, saved.Masked())
}

func (a *API) deleteWebhook(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	h, ok, err := a.hooks.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "webhook not found", "")
		return
	}
	if _, err := a.hooks.Delete(r.Context(), h.ID); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.webhooks", activity.SourceSettings, activity.LevelInfo, "Webhook "+h.Name+" deleted", "")
	w.WriteHeader(http.StatusNoContent)
}

// testWebhook calls the stored webhook at once with a sample event. The
// answer is the logged attempt; a failing endpoint is not an HTTP error here.
func (a *API) testWebhook(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	if a.disp == nil {
		writeErr(w, http.StatusNotImplemented, "webhooks are not available", "")
		return
	}
	h, ok, err := a.hooks.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "webhook not found", "")
		return
	}
	d, err := a.disp.TestWebhook(r.Context(), h)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		OK bool `json:"ok"`
		notify.Delivery
	}{d.Status == notify.StatusOK, d})
}

func (a *API) webhookDeliveries(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	id := r.PathValue("id")
	if _, ok, err := a.hooks.Get(r.Context(), id); err != nil {
		a.fail(w, err)
		return
	} else if !ok {
		writeErr(w, http.StatusNotFound, "webhook not found", "")
		return
	}
	limit := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > notify.DeliveryLogSize {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1.."+strconv.Itoa(notify.DeliveryLogSize))
			return
		}
		limit = n
	}
	ds, err := a.hooks.Deliveries(r.Context(), id, limit)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Deliveries []notify.Delivery `json:"deliveries"`
	}{ds})
}

// previewWebhook renders the body a webhook would send for a sample event.
func (a *API) previewWebhook(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Event           string `json:"event"`
		PayloadTemplate string `json:"payload_template"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Event == "" {
		in.Event = notify.EventJobCompleted
	}
	probe := notify.Webhook{Name: "preview", URL: "https://example.com", PayloadTemplate: in.PayloadTemplate}
	if ve := probe.Validate(); ve != nil {
		writeFieldErr(w, "invalid payload", ve.Detail, ve.Field)
		return
	}
	known := false
	for _, e := range notify.WebhookEvents {
		known = known || e == in.Event
	}
	if !known {
		writeFieldErr(w, "invalid event", "unknown event "+in.Event, "event")
		return
	}
	m, job := notify.SampleMessage(in.Event, time.Now())
	writeJSON(w, http.StatusOK, struct {
		Payload string `json:"payload"`
	}{string(notify.RenderPayload(probe, m, job))})
}

// ---- secrets ----

func (a *API) listWebhookSecrets(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	s, err := a.hooks.Secrets(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Secrets []notify.Secret `json:"secrets"`
	}{s})
}

// putWebhookSecret stores or replaces a secret. The value is never returned.
func (a *API) putWebhookSecret(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	name := r.PathValue("name")
	if !notify.ValidSecretName(name) {
		writeFieldErr(w, "invalid secret name", "use 1 to 40 letters, digits, dots, dashes or underscores", "name")
		return
	}
	var in struct {
		Value string `json:"value"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Value == "" || len(in.Value) > 4096 {
		writeFieldErr(w, "invalid secret", "a value of 1 to 4096 characters is required", "value")
		return
	}
	switch err := a.hooks.SetSecret(r.Context(), name, in.Value); {
	case errors.Is(err, notify.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many secrets", "at most "+strconv.Itoa(notify.MaxSecrets)+" secrets")
		return
	case err != nil:
		a.fail(w, err)
		return
	}
	a.note(r, "settings.webhooks", activity.SourceSettings, activity.LevelInfo, "Webhook secret "+name+" stored", "")
	secrets, err := a.hooks.Secrets(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	for _, s := range secrets {
		if s.Name == name {
			writeJSON(w, http.StatusOK, s)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) deleteWebhookSecret(w http.ResponseWriter, r *http.Request) {
	if a.hooksUnavailable(w) {
		return
	}
	name := r.PathValue("name")
	switch found, err := a.hooks.DeleteSecret(r.Context(), name); {
	case errors.Is(err, notify.ErrSecretInUse):
		writeErr(w, http.StatusConflict, "the secret is in use", "a webhook header refers to "+name+"; remove the reference first")
	case err != nil:
		a.fail(w, err)
	case !found:
		writeErr(w, http.StatusNotFound, "secret not found", "")
	default:
		a.note(r, "settings.webhooks", activity.SourceSettings, activity.LevelInfo, "Webhook secret "+name+" deleted", "")
		w.WriteHeader(http.StatusNoContent)
	}
}
