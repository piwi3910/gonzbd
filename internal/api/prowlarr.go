package api

// The Prowlarr integration (GONZBD-245): the saved connection is an integration
// of kind "prowlarr" (see integration_apps.go); these are the sync and what it
// leaves behind. The indexers a sync owns show up in /api/v1/indexers as managed.

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/indexers"
	"github.com/piwi3910/gonzbd/internal/integrations"
)

func (a *API) prowlarrRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/integrations/{id}/sync", a.prowlarrSyncState)
	h("POST /api/v1/integrations/{id}/sync", a.prowlarrSyncNow)
}

// managedLock refuses a change to what Prowlarr owns of a synced indexer: its
// name, address and key follow Prowlarr, only its categories, limits and switch
// are the user's.
func managedLock(stored, next indexers.Indexer) *indexers.FieldError {
	switch {
	case strings.TrimSpace(next.URL) != strings.TrimSpace(stored.URL):
		return &indexers.FieldError{Field: "url", Detail: "The address follows Prowlarr; change it there."}
	case next.APIKey != stored.APIKey:
		return &indexers.FieldError{Field: "api_key", Detail: "The key is Prowlarr's; change it there."}
	case strings.TrimSpace(next.Name) != stored.Name:
		return &indexers.FieldError{Field: "name", Detail: "The name follows Prowlarr; change it there."}
	case typeOrNewznab(next.Type) != typeOrNewznab(stored.Type):
		return &indexers.FieldError{Field: "type", Detail: "The type follows the protocol of the indexer in Prowlarr."}
	}
	return nil
}

// syncStateOut is the answer of the sync routes.
type syncStateOut struct {
	indexers.SyncState
	// Mode is the integration's mode, "sync" or "search".
	Mode string `json:"mode"`
	// Result is what the sync run by this request did; absent for a read.
	Result *indexers.SyncResult `json:"result,omitempty"`
}

// ProwlarrConfigs lists the saved Prowlarr integrations for the indexer
// service; cmd/gonzbd hands it over in the service options.
func ProwlarrConfigs(repo *integrations.Repo) func(ctx context.Context) ([]indexers.ProwlarrConfig, error) {
	return func(ctx context.Context) ([]indexers.ProwlarrConfig, error) {
		all, err := repo.List(ctx)
		if err != nil {
			return nil, err
		}
		var out []indexers.ProwlarrConfig
		for _, i := range all {
			if i.Kind != integrations.KindProwlarr {
				continue
			}
			mode := i.Fields[integrations.ProwlarrMode]
			if mode != indexers.ModeSearch {
				mode = indexers.ModeSync
			}
			out = append(out, indexers.ProwlarrConfig{ID: i.ID, Name: i.Name, URL: i.Fields["url"], APIKey: i.Fields["api_key"],
				Mode: mode, Every: integrations.ProwlarrEvery(i.Fields), Enabled: i.Enabled})
		}
		return out, nil
	}
}

// RecordProwlarrSync is the service's OnProwlarrSync: the integration shows
// the outcome of its last sync, and the history keeps a run for a sync you asked
// for, one that failed and one that changed something.
func RecordProwlarrSync(repo *integrations.Repo, publish func(topic, key string, data any)) func(context.Context, indexers.ProwlarrConfig, indexers.SyncResult, error, bool) {
	return func(ctx context.Context, c indexers.ProwlarrConfig, res indexers.SyncResult, err error, scheduled bool) {
		at := time.Now()
		status, errText := integrations.StatusOK, ""
		if err != nil {
			status, errText = integrations.StatusFailed, err.Error()
		}
		_ = repo.SetResult(ctx, c.ID, at, status, 0, errText)
		changed := res.Added+res.Updated+res.Disabled > 0
		if !scheduled || err != nil || changed {
			run := integrations.Run{IntegrationID: c.ID, IntegrationName: c.Name, Kind: integrations.KindProwlarr, Trigger: "sync", Action: "sync",
				At: at, Attempt: 1, Status: status, Error: errText, Target: "GET /api/v1/indexer"}
			if err == nil {
				run.Reason = syncSummary(res)
			}
			_, _ = repo.AddRun(ctx, run)
		}
		if publish != nil {
			publish("integrations", c.ID, map[string]string{"id": c.ID})
		}
	}
}

func syncSummary(r indexers.SyncResult) string {
	parts := []string{plural(r.Added, "added"), plural(r.Updated, "updated"), plural(r.Disabled, "switched off"), plural(r.Unchanged, "unchanged")}
	if r.SkippedManual > 0 {
		parts = append(parts, plural(r.SkippedManual, "left to the indexer you added"))
	}
	return strings.Join(parts, ", ")
}

func plural(n int, what string) string {
	return strconv.Itoa(n) + " " + what
}

// prowlarrIntegration finds the saved Prowlarr integration of the request.
func (a *API) prowlarrIntegration(w http.ResponseWriter, r *http.Request) (indexers.ProwlarrConfig, bool) {
	if a.integUnavailable(w) || a.indexersUnavailable(w) {
		return indexers.ProwlarrConfig{}, false
	}
	c, err := a.indexers.ProwlarrByID(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, indexers.ErrNoProwlarr):
		writeErr(w, http.StatusNotFound, "Prowlarr integration not found", "")
	case err != nil:
		a.fail(w, err)
	default:
		return c, true
	}
	return indexers.ProwlarrConfig{}, false
}

// prowlarrSyncState serves GET /api/v1/integrations/{id}/sync: the last sync.
func (a *API) prowlarrSyncState(w http.ResponseWriter, r *http.Request) {
	c, ok := a.prowlarrIntegration(w, r)
	if !ok {
		return
	}
	st, err := a.indexers.Repo().SyncState(r.Context(), c.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, syncStateOut{SyncState: st, Mode: c.Mode})
}

// prowlarrSyncNow serves POST /api/v1/integrations/{id}/sync: it runs a sync
// now and answers with what it did. A Prowlarr that cannot be read is an answer
// with ok false and its message, not an HTTP error; the indexers stay as they were.
func (a *API) prowlarrSyncNow(w http.ResponseWriter, r *http.Request) {
	c, ok := a.prowlarrIntegration(w, r)
	if !ok {
		return
	}
	if c.Mode != indexers.ModeSync {
		writeErr(w, http.StatusConflict, "not in the sync mode", "This Prowlarr integration searches through Prowlarr; switch its mode to Sync indexers to sync.")
		return
	}
	res, err := a.indexers.SyncNow(r.Context(), c, false)
	st, serr := a.indexers.Repo().SyncState(r.Context(), c.ID)
	if serr != nil {
		a.fail(w, serr)
		return
	}
	if err == nil {
		a.note(r, "settings.integrations", activity.SourceSettings, activity.LevelInfo, "Prowlarr synced: "+syncSummary(res), "")
	}
	writeJSON(w, http.StatusOK, syncStateOut{SyncState: st, Mode: c.Mode, Result: &res})
}

// prowlarrSaved runs after a Prowlarr integration was saved: a sync starts in the
// background so the form does not wait for Prowlarr.
func (a *API) prowlarrSaved(i integrations.Integration) {
	if a.indexers == nil || i.Kind != integrations.KindProwlarr || !i.Enabled || i.Fields[integrations.ProwlarrMode] == indexers.ModeSearch {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if c, err := a.indexers.ProwlarrByID(ctx, i.ID); err == nil && c.Mode == indexers.ModeSync {
			_, _ = a.indexers.SyncNow(ctx, c, false)
		}
	}()
}

// prowlarrDeleted runs after a Prowlarr integration was deleted: the indexers it
// owned become the user's own.
func (a *API) prowlarrDeleted(ctx context.Context, i integrations.Integration) {
	if a.indexers == nil || i.Kind != integrations.KindProwlarr {
		return
	}
	_, _ = a.indexers.Repo().ReleaseManaged(ctx, i.ID)
}
