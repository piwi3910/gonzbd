package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/passwordsrc"
)

// passwordSourceRoutes registers the archive password list sources
// (GONZBD-235). The subscribed passwords are secrets like the hand-kept list:
// no answer holds a password, a source's address is shown without its query
// string and its header value masked, and every route is for administrators.
func (a *API) passwordSourceRoutes(h func(string, http.HandlerFunc)) {
	const base = "/api/v1/settings/postprocess/password-sources"
	h("GET "+base, a.passwordSourcesList)
	h("POST "+base, a.passwordSourcesCreate)
	h("POST "+base+"/refresh", a.passwordSourcesRefreshAll)
	h("PUT "+base+"/options", a.passwordSourcesOptions)
	h("PUT "+base+"/{id}", a.passwordSourcesUpdate)
	h("DELETE "+base+"/{id}", a.passwordSourcesDelete)
	h("POST "+base+"/{id}/refresh", a.passwordSourcesRefresh)
}

type passwordSourceDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	// URL is the address without its query string (shown as ?REDACTED).
	URL  string `json:"url"`
	Path string `json:"path"`
	// HeaderName is the request header; HeaderValue is masked, or empty when
	// there is none.
	HeaderName  string `json:"header_name"`
	HeaderValue string `json:"header_value"`
	Interval    string `json:"interval"`
	Enabled     bool   `json:"enabled"`
	// Count is how many passwords the last good copy holds.
	Count       int       `json:"count"`
	FetchedAt   time.Time `json:"fetched_at,omitzero"`
	AttemptedAt time.Time `json:"attempted_at,omitzero"`
	LastError   string    `json:"last_error,omitempty"`
}

func toPasswordSourceDTO(s passwordsrc.Source) passwordSourceDTO {
	d := passwordSourceDTO{ID: s.ID, Name: s.Name, Kind: s.Kind, Path: s.Path, HeaderName: s.HeaderName, Interval: s.Interval,
		Enabled: s.Enabled, Count: s.Count, FetchedAt: s.FetchedAt, AttemptedAt: s.AttemptedAt, LastError: s.LastError}
	if s.URL != "" {
		d.URL = passwordsrc.SafeURL(s.URL)
	}
	if s.HeaderValue != "" {
		d.HeaderValue = passwordsrc.MaskedHeader
	}
	return d
}

type passwordSourceIn struct {
	Name        string  `json:"name"`
	Kind        string  `json:"kind"`
	URL         string  `json:"url"` // the address as shown keeps the stored one
	Path        string  `json:"path"`
	HeaderName  string  `json:"header_name"`
	HeaderValue *string `json:"header_value"` // absent or masked keeps the stored value
	Interval    string  `json:"interval"`
	Enabled     *bool   `json:"enabled"`
}

func (in passwordSourceIn) apply(base passwordsrc.Source) passwordsrc.Source {
	base.Name, base.Kind, base.Interval = strings.TrimSpace(in.Name), strings.TrimSpace(in.Kind), strings.TrimSpace(in.Interval)
	base.Path, base.HeaderName = strings.TrimSpace(in.Path), strings.TrimSpace(in.HeaderName)
	if u := strings.TrimSpace(in.URL); u != "" && (base.URL == "" || u != passwordsrc.SafeURL(base.URL)) {
		base.URL = u
	} else if u == "" {
		base.URL = ""
	}
	if in.HeaderValue != nil && *in.HeaderValue != passwordsrc.MaskedHeader {
		base.HeaderValue = strings.TrimSpace(*in.HeaderValue)
	}
	if base.HeaderName == "" {
		base.HeaderValue = ""
	}
	if base.Kind == passwordsrc.KindFile {
		base.URL, base.HeaderName, base.HeaderValue = "", "", ""
	} else {
		base.Path = ""
	}
	if in.Enabled != nil {
		base.Enabled = *in.Enabled
	}
	return base
}

func (a *API) passwordSourcesUnavailable(w http.ResponseWriter) bool {
	if a.passwords == nil || a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "password list sources are not available", "")
		return true
	}
	return false
}

func (a *API) passwordSourcesFail(w http.ResponseWriter, err error) {
	var fe *passwordsrc.FieldError
	switch {
	case errors.As(err, &fe):
		writeFieldErr(w, "invalid password list source", fe.Detail, fe.Field)
	case errors.Is(err, passwordsrc.ErrNotFound):
		writeErr(w, http.StatusNotFound, "not found", "")
	case errors.Is(err, passwordsrc.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many sources", "There can be at most 20 password list sources.")
	default:
		a.fail(w, err)
	}
}

// passwordSourcesView is the answer of the list: the sources with the switch
// and the limits that apply.
type passwordSourcesView struct {
	Sources []passwordSourceDTO `json:"sources"`
	// RetryEncrypted is the switch that retries jobs that failed for want of a
	// password after a refresh added passwords.
	RetryEncrypted bool `json:"retry_encrypted"`
	// ConfigDir is the folder a file source must be inside.
	ConfigDir  string `json:"config_dir"`
	MaxEntries int    `json:"max_entries"`
	MaxBytes   int    `json:"max_bytes"`
}

func (a *API) passwordSourcesView(ctx context.Context) (passwordSourcesView, error) {
	list, err := a.passwords.Repo().List(ctx)
	if err != nil {
		return passwordSourcesView{}, err
	}
	v := passwordSourcesView{Sources: make([]passwordSourceDTO, len(list)), RetryEncrypted: a.passwords.RetryEncrypted(ctx),
		ConfigDir: a.passwords.ConfigDir(), MaxEntries: passwordsrc.MaxEntries, MaxBytes: passwordsrc.MaxBytes}
	for i, s := range list {
		v.Sources[i] = toPasswordSourceDTO(s)
	}
	return v, nil
}

func (a *API) passwordSourcesList(w http.ResponseWriter, r *http.Request) {
	if a.passwordSourcesUnavailable(w) {
		return
	}
	v, err := a.passwordSourcesView(r.Context())
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, v)
}

// check validates a source, including the file of a file source.
func (a *API) checkPasswordSource(s passwordsrc.Source) *passwordsrc.FieldError {
	if fe := s.Validate(); fe != nil {
		return fe
	}
	if s.Kind == passwordsrc.KindFile {
		if _, err := a.passwords.CheckPath(s.Path); err != nil {
			return &passwordsrc.FieldError{Field: "path", Detail: err.Error()}
		}
	}
	return nil
}

func (a *API) passwordSourcesCreate(w http.ResponseWriter, r *http.Request) {
	if a.passwordSourcesUnavailable(w) {
		return
	}
	var in passwordSourceIn
	if !decodeBody(w, r, &in) {
		return
	}
	if in.HeaderValue != nil && *in.HeaderValue == passwordsrc.MaskedHeader {
		writeFieldErr(w, "invalid header", "Enter the real header value.", "header_value")
		return
	}
	s := in.apply(passwordsrc.Source{Enabled: true, Interval: passwordsrc.IntervalDaily, Kind: passwordsrc.KindURL})
	if fe := a.checkPasswordSource(s); fe != nil {
		writeFieldErr(w, "invalid password list source", fe.Detail, fe.Field)
		return
	}
	s, err := a.passwords.Repo().Create(r.Context(), s, time.Now())
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	a.passwords.Invalidate()
	a.log.Info("password list source added", "source", s.Name, "kind", s.Kind, "actor", "user")
	if s.Enabled { // the first copy, so the list shows what it holds
		if got, err := a.passwords.Refresh(r.Context(), s.ID); err == nil {
			s = got
		}
	}
	writeJSON(w, http.StatusCreated, toPasswordSourceDTO(s))
}

func (a *API) passwordSourcesUpdate(w http.ResponseWriter, r *http.Request) {
	if a.passwordSourcesUnavailable(w) {
		return
	}
	stored, err := a.passwords.Repo().Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	var in passwordSourceIn
	if !decodeBody(w, r, &in) {
		return
	}
	s := in.apply(stored)
	if fe := a.checkPasswordSource(s); fe != nil {
		writeFieldErr(w, "invalid password list source", fe.Detail, fe.Field)
		return
	}
	changed, err := a.passwords.Repo().Update(r.Context(), s)
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	a.passwords.Invalidate()
	a.log.Info("password list source changed", "source", s.Name, "kind", s.Kind, "actor", "user")
	got, err := a.passwords.Repo().Get(r.Context(), s.ID)
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	if changed && got.Enabled {
		if fresh, err := a.passwords.Refresh(r.Context(), got.ID); err == nil {
			got = fresh
		}
	}
	writeJSON(w, http.StatusOK, toPasswordSourceDTO(got))
}

func (a *API) passwordSourcesDelete(w http.ResponseWriter, r *http.Request) {
	if a.passwordSourcesUnavailable(w) {
		return
	}
	if err := a.passwords.Repo().Delete(r.Context(), r.PathValue("id")); err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	a.passwords.Invalidate()
	a.log.Info("password list source removed", "id", r.PathValue("id"), "actor", "user")
	w.WriteHeader(http.StatusNoContent)
}

// passwordSourcesRefresh serves POST .../{id}/refresh: fetch one source now.
// A failed fetch is not an error of the request: it is the source's last_error.
func (a *API) passwordSourcesRefresh(w http.ResponseWriter, r *http.Request) {
	if a.passwordSourcesUnavailable(w) {
		return
	}
	s, err := a.passwords.Refresh(r.Context(), r.PathValue("id"))
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPasswordSourceDTO(s))
}

// passwordSourcesRefreshResult is the answer of a refresh of all sources.
type passwordSourcesRefreshResult struct {
	passwordsrc.Result
	Sources []passwordSourceDTO `json:"sources"`
}

// passwordSourcesRefreshAll serves POST .../refresh: fetch every enabled source now.
func (a *API) passwordSourcesRefreshAll(w http.ResponseWriter, r *http.Request) {
	if a.passwordSourcesUnavailable(w) {
		return
	}
	res, err := a.passwords.RefreshAll(r.Context())
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	v, err := a.passwordSourcesView(r.Context())
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, passwordSourcesRefreshResult{Result: res, Sources: v.Sources})
}

// passwordSourcesOptions serves PUT .../options: the switch that retries jobs
// that failed for want of a password after a refresh added passwords.
func (a *API) passwordSourcesOptions(w http.ResponseWriter, r *http.Request) {
	if a.passwordSourcesUnavailable(w) {
		return
	}
	var in struct {
		RetryEncrypted *bool `json:"retry_encrypted"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.RetryEncrypted != nil {
		if err := a.passwords.SetRetryEncrypted(r.Context(), *in.RetryEncrypted); err != nil {
			a.fail(w, err)
			return
		}
	}
	v, err := a.passwordSourcesView(r.Context())
	if err != nil {
		a.passwordSourcesFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
