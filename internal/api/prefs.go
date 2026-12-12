package api

// Preferences, search and the first-run setup state (GONZBD-140).

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/jobview"
	"github.com/piwi3910/gonzbd/internal/prefs"
	"github.com/piwi3910/gonzbd/internal/search"
)

func (a *API) prefsRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/me/preferences", a.getPrefs)
	h("PUT /api/v1/me/preferences", a.putPrefs)
	h("GET /api/v1/search", a.search)
	a.setupRoutes(h)
}

// prefsUser is the key the preferences of the request's user are stored
// under. Until accounts exist beyond the single admin it is the empty key,
// the global row; the owner of the API wires Options.PrefsUser to the
// session's user id or name when they do (GONZBD-138).
func (a *API) prefsUser(r *http.Request) string {
	if a.prefsKey == nil {
		return ""
	}
	return a.prefsKey(r)
}

func (a *API) getPrefs(w http.ResponseWriter, r *http.Request) {
	if a.prefs == nil {
		writeErr(w, http.StatusNotImplemented, "preferences are not available", "")
		return
	}
	p, err := a.prefs.Get(r.Context(), a.prefsUser(r))
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, p)
}

// putPrefs applies the fields present in the body and answers with the whole
// document, so a client that saves one switch keeps the rest.
func (a *API) putPrefs(w http.ResponseWriter, r *http.Request) {
	if a.prefs == nil {
		writeErr(w, http.StatusNotImplemented, "preferences are not available", "")
		return
	}
	var body prefs.Patch
	if !decodeBody(w, r, &body) {
		return
	}
	p, err := a.prefs.Update(r.Context(), a.prefsUser(r), body)
	var ve *prefs.ValidationError
	if errors.As(err, &ve) {
		writeFieldErr(w, "invalid "+ve.Field, ve.Msg, ve.Field)
		return
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// search serves GET /api/v1/search?q=&limit=.
func (a *API) search(w http.ResponseWriter, r *http.Request) {
	if a.srch == nil {
		writeErr(w, http.StatusNotImplemented, "search is not available", "")
		return
	}
	limit := search.DefaultLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > search.MaxLimit {
			writeFieldErr(w, "invalid limit", "limit must be 1.."+strconv.Itoa(search.MaxLimit), "limit")
			return
		}
		limit = n
	}
	q, _ := search.Normalize(r.URL.Query().Get("q"))
	res, err := a.srch.Query(r.Context(), q, limit)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Q       string          `json:"q"`
		Results []search.Result `json:"results"`
	}{q, res})
}

// serverRefs adapts the server manager to what search needs.
func serverRefs(src jobview.Servers) func() []search.ServerRef {
	if src == nil {
		return nil
	}
	return func() []search.ServerRef {
		snaps := src.Snapshots()
		out := make([]search.ServerRef, len(snaps))
		for i, s := range snaps {
			out[i] = search.ServerRef{ID: s.ID, Name: s.Name, Enabled: s.Enabled, Fallback: s.Fallback}
		}
		return out
	}
}
