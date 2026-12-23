package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/httpdl"
)

// Credentials per site for web file downloads (GONZBD-224): request headers and a cookie sent to
// one host. The API shows the values masked and keeps the stored one when a client sends the mask
// back; masking is not encryption.

func (a *API) httpSitesRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/http-sites", a.getHTTPSites)
	h("PUT /api/v1/settings/http-sites", a.putHTTPSite)
	h("DELETE /api/v1/settings/http-sites/{host}", a.deleteHTTPSite)
}

type httpSitesResponse struct {
	Sites []httpdl.Site `json:"sites"`
}

func (a *API) getHTTPSites(w http.ResponseWriter, r *http.Request) {
	if a.httpSites == nil {
		writeJSON(w, http.StatusOK, httpSitesResponse{Sites: []httpdl.Site{}})
		return
	}
	sites, err := a.httpSites.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]httpdl.Site, len(sites))
	for i, s := range sites {
		out[i] = s.MaskedView()
	}
	writeJSON(w, http.StatusOK, httpSitesResponse{Sites: out})
}

// putHTTPSite stores the credentials of one site, replacing what it had. A header value or cookie of
// "********" keeps the stored one.
func (a *API) putHTTPSite(w http.ResponseWriter, r *http.Request) {
	if a.httpSites == nil {
		writeErr(w, http.StatusNotImplemented, "web file downloads are not available", "")
		return
	}
	var body httpdl.Site
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	host, err := httpdl.NormalizeHost(body.Host)
	if err != nil {
		writeFieldErr(w, "invalid site", err.Error(), "host")
		return
	}
	body.Host = host
	if stored, ok, err := a.httpSites.Get(r.Context(), host); err != nil {
		a.fail(w, err)
		return
	} else if ok {
		body = body.KeepSecrets(stored)
	}
	if err := a.httpSites.Put(r.Context(), body); err != nil {
		if errors.Is(err, httpdl.ErrBadSite) {
			writeFieldErr(w, "invalid site", err.Error(), "headers")
			return
		}
		a.fail(w, err)
		return
	}
	a.note(r, "settings.http_site", "settings", "info", "Web file site changed", "Credentials for "+host)
	writeJSON(w, http.StatusOK, body.MaskedView())
}

func (a *API) deleteHTTPSite(w http.ResponseWriter, r *http.Request) {
	if a.httpSites == nil {
		writeErr(w, http.StatusNotImplemented, "web file downloads are not available", "")
		return
	}
	host := r.PathValue("host")
	ok, err := a.httpSites.Delete(r.Context(), host)
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "site not found", "")
		return
	}
	a.note(r, "settings.http_site", "settings", "info", "Web file site removed", "Credentials for "+host)
	w.WriteHeader(http.StatusNoContent)
}
