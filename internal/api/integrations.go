package api

// The API access pane (GONZBD-155): report failures, the path mappings
// and the reset of the statistics.

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// StatsResetter is a part of the application that holds statistics to forget:
// *servers.Manager (the servers' article counters) and *tuning.Tuner (what the
// tuner learned) are two.
type StatsResetter interface {
	Reset(ctx context.Context) error
}

// ResetFunc adapts a function to a StatsResetter.
type ResetFunc func(ctx context.Context) error

// Reset implements StatsResetter.
func (f ResetFunc) Reset(ctx context.Context) error { return f(ctx) }

func (a *API) integrationRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/settings/integrations", a.getIntegrations)
	h("PUT /api/v1/settings/integrations", a.putIntegrations)
	h("POST /api/v1/stats/reset", a.resetStatistics)
}

type integrationsDTO struct {
	// ReportFailures: failed jobs are listed, as Failed, in the history the
	// SABnzbd API returns, so the tool that added them can pick another release.
	ReportFailures bool `json:"report_failures"`
	// PathMappings rewrite the storage and path fields of SABnzbd API
	// responses from gonzbd's prefix to the client's; the longest prefix wins.
	PathMappings []settings.PathMapping `json:"path_mappings"`
	// LocalFolders are extra folders the SABnzbd API call addlocalfile may
	// read NZB files from, besides the watched, incomplete and complete folders.
	LocalFolders []string `json:"local_folders"`
}

func (a *API) getIntegrations(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeJSON(w, http.StatusOK, integrationsDTO{ReportFailures: true, PathMappings: []settings.PathMapping{}, LocalFolders: []string{}})
		return
	}
	in, err := a.settings.Integration(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toIntegrationsDTO(in))
}

func toIntegrationsDTO(in settings.Integration) integrationsDTO {
	ms := in.Mappings
	if ms == nil {
		ms = []settings.PathMapping{}
	}
	lf := in.LocalFolders
	if lf == nil {
		lf = []string{}
	}
	return integrationsDTO{ReportFailures: in.ReportFailures, PathMappings: ms, LocalFolders: lf}
}

// putIntegrations serves PUT /api/v1/settings/integrations. A field left out
// keeps its value. Only administrators may write.
func (a *API) putIntegrations(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ReportFailures *bool                   `json:"report_failures"`
		PathMappings   *[]settings.PathMapping `json:"path_mappings"`
		LocalFolders   *[]string               `json:"local_folders"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if a.settings == nil {
		writeErr(w, http.StatusInternalServerError, "settings unavailable", "")
		return
	}
	ctx := r.Context()
	was, err := a.settings.Integration(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	var mappings []settings.PathMapping
	if body.PathMappings != nil {
		if mappings, err = settings.ValidatePathMappings(*body.PathMappings); err != nil {
			writeFieldErr(w, "invalid path mapping", err.Error(), "path_mappings")
			return
		}
	}
	var folders []string
	if body.LocalFolders != nil {
		if folders, err = settings.ValidateLocalFolders(*body.LocalFolders); err != nil {
			writeFieldErr(w, "invalid local folder", err.Error(), "local_folders")
			return
		}
	}
	if body.ReportFailures != nil {
		if err := a.settings.SetReportFailures(ctx, *body.ReportFailures); err != nil {
			a.fail(w, err)
			return
		}
		if *body.ReportFailures != was.ReportFailures {
			title, detail := "Report failures turned on", "Failed jobs are listed as Failed in the SABnzbd API, so the tool that added them can pick another release"
			if !*body.ReportFailures {
				title, detail = "Report failures turned off", "Failed jobs are left out of the history the SABnzbd API returns"
			}
			a.note(r, "settings.integrations", "settings", "info", title, detail)
		}
	}
	if body.PathMappings != nil {
		if err := a.settings.SetPathMappings(ctx, mappings); err != nil {
			a.fail(w, err)
			return
		}
		a.note(r, "settings.integrations", "settings", "info", "Path mappings changed", mappingsDetail(mappings))
	}
	if body.LocalFolders != nil {
		if err := a.settings.SetLocalFolders(ctx, folders); err != nil {
			a.fail(w, err)
			return
		}
		a.note(r, "settings.integrations", "settings", "info", "Local NZB folders changed", strconv.Itoa(len(folders))+" extra folder(s) addlocalfile may read from")
	}
	now, err := a.settings.Integration(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toIntegrationsDTO(now))
}

func mappingsDetail(ms []settings.PathMapping) string {
	if len(ms) == 0 {
		return "No path is rewritten"
	}
	s := strconv.Itoa(len(ms)) + " mapping"
	if len(ms) != 1 {
		s += "s"
	}
	for i, m := range ms {
		if i == 3 {
			s += fmt.Sprintf("; and %d more", len(ms)-3)
			break
		}
		s += "; " + m.From + " to " + m.To
	}
	return s
}

// resetStatistics serves POST /api/v1/stats/reset ("Forget server statistics"):
// it empties the statistics rollups, sets the servers' article counters to
// zero and makes the tuner forget what it learned. Jobs, history, quota usage,
// manual connection overrides and the server list are not touched. It needs
// {"confirm": true} and an administrator.
func (a *API) resetStatistics(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Confirm bool `json:"confirm"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if !body.Confirm {
		writeFieldErr(w, "confirmation needed", `send {"confirm": true}: resetting cannot be undone`, "confirm")
		return
	}
	if a.stats == nil {
		writeErr(w, http.StatusNotImplemented, "statistics are not available", "")
		return
	}
	ctx := r.Context()
	// The counters first and the rollups last: the next sample then takes its
	// baseline from counters that are already zero.
	for _, x := range a.resetters {
		if err := x.Reset(ctx); err != nil {
			a.fail(w, err)
			return
		}
	}
	if err := a.stats.Reset(ctx); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "stats.reset", "settings", "warn", "Server statistics reset", "Rollups, server counters and tuner learning were cleared")
	writeJSON(w, http.StatusOK, struct {
		Reset bool `json:"reset"`
	}{true})
}
