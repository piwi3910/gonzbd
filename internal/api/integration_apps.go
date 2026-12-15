package api

// The 3rd-party integrations (GONZBD-211): connections to the apps around
// gonzbd, the actions they run on triggers, a test that reads from the app,
// the history of runs and the secrets custom webhook headers refer to.

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/integrations"
	"github.com/piwi3910/gonzbd/internal/notify"
)

func (a *API) integrationAppRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/integrations", a.listIntegrationApps)
	h("POST /api/v1/integrations", a.createIntegrationApp)
	h("POST /api/v1/integrations/test", a.testNewIntegration)
	h("POST /api/v1/integrations/preview", a.previewIntegrationPayload)
	h("GET /api/v1/integrations/runs", a.integrationRuns)
	h("POST /api/v1/integrations/runs/{id}/rerun", a.rerunIntegration)
	h("GET /api/v1/integrations/secrets", a.listIntegrationSecrets)
	h("PUT /api/v1/integrations/secrets/{name}", a.putIntegrationSecret)
	h("DELETE /api/v1/integrations/secrets/{name}", a.deleteIntegrationSecret)
	h("GET /api/v1/integrations/{id}", a.getIntegrationApp)
	h("PUT /api/v1/integrations/{id}", a.updateIntegrationApp)
	h("DELETE /api/v1/integrations/{id}", a.deleteIntegrationApp)
	h("POST /api/v1/integrations/{id}/test", a.testIntegrationApp)
	a.prowlarrRoutes(h) // GONZBD-245
}

func (a *API) integUnavailable(w http.ResponseWriter) bool {
	if a.integ == nil {
		writeErr(w, http.StatusNotImplemented, "integrations are not available", "")
		return true
	}
	return false
}

type triggerInfo struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type integrationList struct {
	Integrations []integrations.Integration `json:"integrations"`
	// Apps is the schema of every kind: its fields, actions and the call each makes.
	Apps     []integrations.AppInfo `json:"apps"`
	Triggers []triggerInfo          `json:"triggers"`
}

func (a *API) listIntegrationApps(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	all, err := a.integ.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	for i := range all {
		all[i] = all[i].Masked()
	}
	ts := make([]triggerInfo, 0, len(integrations.Triggers))
	for _, t := range integrations.Triggers {
		ts = append(ts, triggerInfo{t, integrations.TriggerLabels[t]})
	}
	writeJSON(w, http.StatusOK, integrationList{Integrations: all, Apps: integrations.Schema(), Triggers: ts})
}

func (a *API) getIntegrationApp(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	i, ok, err := a.integ.Get(r.Context(), r.PathValue("id"))
	switch {
	case err != nil:
		a.fail(w, err)
	case !ok:
		writeErr(w, http.StatusNotFound, "integration not found", "")
	default:
		writeJSON(w, http.StatusOK, i.Masked())
	}
}

// integrationIn is the body of a create or update. "enabled" defaults to true.
type integrationIn struct {
	Kind       string               `json:"kind"`
	Name       string               `json:"name"`
	Enabled    *bool                `json:"enabled"`
	Fields     map[string]string    `json:"fields"`
	Custom     *integrations.Custom `json:"custom"`
	Categories []string             `json:"categories"`
	Rules      []integrations.Rule  `json:"rules"`
}

func (in integrationIn) integration(id string) integrations.Integration {
	i := integrations.Integration{ID: id, Kind: in.Kind, Name: in.Name, Enabled: true, Fields: in.Fields, Custom: in.Custom, Categories: in.Categories, Rules: in.Rules}
	if in.Enabled != nil {
		i.Enabled = *in.Enabled
	}
	if i.Fields == nil {
		i.Fields = map[string]string{}
	}
	return i
}

func (a *API) createIntegrationApp(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	var in integrationIn
	if !decodeBody(w, r, &in) {
		return
	}
	i := in.integration(notify.NewID())
	if i.HasMaskedSecret() {
		writeFieldErr(w, "invalid secret", "a new integration cannot keep a stored secret", "fields")
		return
	}
	a.saveIntegration(w, r, i, true)
}

func (a *API) updateIntegrationApp(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	stored, ok, err := a.integ.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "integration not found", "")
		return
	}
	var in integrationIn
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Kind == "" {
		in.Kind = stored.Kind
	}
	i := in.integration(stored.ID)
	i.KeepSecrets(stored)
	a.saveIntegration(w, r, i, false)
}

func (a *API) saveIntegration(w http.ResponseWriter, r *http.Request, i integrations.Integration, isNew bool) {
	if ve := i.Validate(); ve != nil {
		writeFieldErr(w, "invalid integration", ve.Detail, ve.Field)
		return
	}
	ve, err := a.integ.Save(r.Context(), i, isNew)
	switch {
	case ve != nil:
		writeFieldErr(w, "invalid integration", ve.Detail, ve.Field)
		return
	case errors.Is(err, integrations.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many integrations", "at most "+strconv.Itoa(integrations.MaxIntegrations)+" integrations")
		return
	case err != nil:
		a.fail(w, err)
		return
	}
	title, code := "Integration "+i.Name+" changed", http.StatusOK
	if isNew {
		title, code = "Integration "+i.Name+" added", http.StatusCreated
	}
	a.note(r, "settings.integrations", activity.SourceSettings, activity.LevelInfo, title, "")
	saved, _, err := a.integ.Get(r.Context(), i.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	a.prowlarrSaved(saved) // GONZBD-245
	writeJSON(w, code, saved.Masked())
}

func (a *API) deleteIntegrationApp(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	i, ok, err := a.integ.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "integration not found", "")
		return
	}
	if _, err := a.integ.Delete(r.Context(), i.ID); err != nil {
		a.fail(w, err)
		return
	}
	a.prowlarrDeleted(r.Context(), i) // GONZBD-245
	a.note(r, "settings.integrations", activity.SourceSettings, activity.LevelInfo, "Integration "+i.Name+" deleted", "")
	w.WriteHeader(http.StatusNoContent)
}

func writeTest(w http.ResponseWriter, a *API, res integrations.TestResult, err error) {
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// testIntegrationApp checks a stored integration. The answer is the logged
// run; a failing app is not an HTTP error here.
func (a *API) testIntegrationApp(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	if a.runner == nil {
		writeErr(w, http.StatusNotImplemented, "integrations are not available", "")
		return
	}
	i, ok, err := a.integ.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "integration not found", "")
		return
	}
	res, err := a.runner.Test(r.Context(), i)
	writeTest(w, a, res, err)
}

// testNewIntegration checks the settings of the form before they are saved.
// A secret sent masked is read from the stored integration named by "id".
func (a *API) testNewIntegration(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	if a.runner == nil {
		writeErr(w, http.StatusNotImplemented, "integrations are not available", "")
		return
	}
	var in struct {
		integrationIn
		ID string `json:"id"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	i := in.integration(in.ID)
	if in.ID != "" {
		stored, ok, err := a.integ.Get(r.Context(), in.ID)
		if err != nil {
			a.fail(w, err)
			return
		}
		if ok {
			i.KeepSecrets(stored)
		}
	}
	if i.HasMaskedSecret() {
		writeFieldErr(w, "invalid secret", "a new integration cannot keep a stored secret", "fields")
		return
	}
	if ve := i.Validate(); ve != nil {
		writeFieldErr(w, "invalid integration", ve.Detail, ve.Field)
		return
	}
	if ve := a.integ.CheckRefs(r.Context(), i); ve != nil {
		writeFieldErr(w, "invalid integration", ve.Detail, ve.Field)
		return
	}
	res, err := a.runner.Test(r.Context(), i)
	writeTest(w, a, res, err)
}

// integrationRuns serves the history of runs, newest first.
func (a *API) integrationRuns(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	q := r.URL.Query()
	f := integrations.RunFilter{Integration: q.Get("integration"), Result: q.Get("result"), Trigger: q.Get("trigger")}
	switch f.Result {
	case "", integrations.StatusOK, integrations.StatusFailed, integrations.StatusRetrying, integrations.StatusSkipped:
	default:
		writeErr(w, http.StatusBadRequest, "invalid result", "result must be ok, failed, retrying or skipped")
		return
	}
	if v := q.Get("before"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			writeErr(w, http.StatusBadRequest, "invalid before", "before must be a run id")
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
	all, _ := a.integ.List(r.Context())
	targets := make([]map[string]string, 0, len(all))
	for _, i := range all {
		targets = append(targets, map[string]string{"id": i.ID, "name": i.Name, "kind": i.Kind})
	}
	writeJSON(w, http.StatusOK, struct {
		Runs         []integrations.Run  `json:"runs"`
		Next         int64               `json:"next,omitempty"`
		Integrations []map[string]string `json:"integrations"`
	}{runs, next, targets})
}

// rerunIntegration queues a failed or skipped run again as a new attempt.
func (a *API) rerunIntegration(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	if a.runner == nil {
		writeErr(w, http.StatusNotImplemented, "integrations are not available", "")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeErr(w, http.StatusBadRequest, "invalid run id", "")
		return
	}
	found, err := a.runner.Rerun(r.Context(), id)
	switch {
	case errors.Is(err, integrations.ErrNotRerunnable):
		writeErr(w, http.StatusConflict, "only a failed or skipped run can be run again", "")
	case err != nil:
		a.fail(w, err)
	case !found:
		writeErr(w, http.StatusNotFound, "the run or its integration no longer exists", "")
	default:
		writeJSON(w, http.StatusAccepted, struct {
			OK bool `json:"ok"`
		}{true})
	}
}

// previewIntegrationPayload renders the body a custom webhook would send for a sample event.
func (a *API) previewIntegrationPayload(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Event           string `json:"event"`
		PayloadTemplate string `json:"payload_template"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Event == "" {
		in.Event = integrations.JobCompleted
	}
	probe := notify.Webhook{Name: "preview", URL: "https://example.com", PayloadTemplate: in.PayloadTemplate}
	if ve := probe.Validate(); ve != nil {
		writeFieldErr(w, "invalid payload", ve.Detail, ve.Field)
		return
	}
	known := false
	for _, e := range integrations.Triggers {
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

// ---- secrets of custom webhook headers ----

func (a *API) listIntegrationSecrets(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	s, err := a.integ.Secrets(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Secrets []notify.Secret `json:"secrets"`
	}{s})
}

// putIntegrationSecret stores or replaces a secret. The value is never returned.
func (a *API) putIntegrationSecret(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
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
	switch err := a.integ.SetSecret(r.Context(), name, in.Value); {
	case errors.Is(err, integrations.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many secrets", "at most "+strconv.Itoa(notify.MaxSecrets)+" secrets")
		return
	case err != nil:
		a.fail(w, err)
		return
	}
	a.note(r, "settings.integrations", activity.SourceSettings, activity.LevelInfo, "Integration secret "+name+" stored", "")
	secrets, err := a.integ.Secrets(r.Context())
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

func (a *API) deleteIntegrationSecret(w http.ResponseWriter, r *http.Request) {
	if a.integUnavailable(w) {
		return
	}
	name := r.PathValue("name")
	switch found, err := a.integ.DeleteSecret(r.Context(), name); {
	case errors.Is(err, integrations.ErrSecretInUse):
		writeErr(w, http.StatusConflict, "the secret is in use", "a webhook header refers to "+name+"; remove the reference first")
	case err != nil:
		a.fail(w, err)
	case !found:
		writeErr(w, http.StatusNotFound, "secret not found", "")
	default:
		a.note(r, "settings.integrations", activity.SourceSettings, activity.LevelInfo, "Integration secret "+name+" deleted", "")
		w.WriteHeader(http.StatusNoContent)
	}
}
