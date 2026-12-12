package api

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"github.com/piwi3910/gonzbd/internal/settings"
)

// The first-run setup wizard reads GET /api/v1/setup/state to resume at the
// first step not done. Steps that the other screens complete are derived from
// data (an admin exists, a SABnzbd API client was seen, a category exists);
// the ones nothing else leaves a trace of are recorded when the existing
// endpoints succeed: a passed server test and a passed storage check.

const (
	setupServerTested = "setup.server_tested"
	setupCheckedPre   = "setup.checked."
	setupSkipped      = "setup.skipped"
	setupDismissed    = "setup.dismissed"
)

// setupSteps are the steps in wizard order.
var setupSteps = []struct{ id, label string }{
	{"account", "Admin account"},
	{"server", "A server added and tested"},
	{"storage", "Storage folders checked"},
	{"categories", "Categories"},
	{"apps", "Sonarr or Radarr connected"},
}

func (a *API) setupRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/setup/state", a.getSetupState)
	h("PUT /api/v1/setup/state", a.putSetupState)
}

// NoteServerTested records that a connection test passed; the servers
// package calls it through ManagerOptions.OnTest.
func NoteServerTested(ctx context.Context, st *settings.Store, ok bool) {
	if ok && st != nil {
		_ = st.Set(ctx, setupServerTested, "1")
	}
}

// noteStorageChecked records that the incomplete or complete directory of the
// configuration was checked and can be written.
func (a *API) noteStorageChecked(ctx context.Context, resolved string, writable bool) {
	if a.settings == nil || !writable || resolved == "" {
		return
	}
	for role, dir := range map[string]string{"incomplete": a.incompleteDir, "complete": a.completeDir} {
		if dir == "" {
			continue
		}
		abs, err := filepath.Abs(dir)
		if err == nil && filepath.Clean(abs) == filepath.Clean(resolved) {
			_ = a.settings.Set(ctx, setupCheckedPre+role, "1")
		}
	}
}

type setupStepDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Done is true when the step's result exists; Skipped when the user chose
	// to leave it for later.
	Done    bool   `json:"done"`
	Skipped bool   `json:"skipped"`
	Detail  string `json:"detail,omitempty"`
}

type setupStateDTO struct {
	Steps []setupStepDTO `json:"steps"`
	// Current is the first step that is neither done nor skipped; empty when
	// there is none.
	Current string `json:"current"`
	// Complete says every step is done or skipped.
	Complete  bool `json:"complete"`
	Dismissed bool `json:"dismissed"`
	// Show says the wizard belongs on screen: nothing was dismissed or
	// completed and the install has not been used (no job exists yet).
	Show bool `json:"show"`
}

func (a *API) count(ctx context.Context, query string) (n int) {
	if a.store == nil {
		return 0
	}
	_ = a.store.Read().QueryRowContext(ctx, query).Scan(&n)
	return n
}

func (a *API) setupState(ctx context.Context) (setupStateDTO, error) {
	get := func(key string) string {
		if a.settings == nil {
			return ""
		}
		v, _, _ := a.settings.Get(ctx, key)
		return v
	}
	skipped := strings.Split(get(setupSkipped), ",")
	done := map[string]bool{}
	detail := map[string]string{}
	done["account"] = a.count(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`) > 0
	nServers := a.count(ctx, `SELECT COUNT(*) FROM servers`)
	tested := get(setupServerTested) == "1"
	done["server"] = nServers > 0 && tested
	switch {
	case nServers == 0:
		detail["server"] = "No server added yet"
	case !tested:
		detail["server"] = "Added, not tested yet"
	}
	inc, comp := get(setupCheckedPre+"incomplete") == "1", get(setupCheckedPre+"complete") == "1"
	done["storage"] = inc && comp
	if !done["storage"] {
		var left []string
		if !inc {
			left = append(left, "incomplete")
		}
		if !comp {
			left = append(left, "complete")
		}
		detail["storage"] = "Not checked: " + strings.Join(left, ", ")
	}
	done["categories"] = a.count(ctx, `SELECT COUNT(*) FROM categories`) > 0
	if a.clients != nil {
		if cs, err := a.clients.List(ctx); err == nil {
			for _, c := range cs {
				if c.Scope == "main" {
					done["apps"] = true
					detail["apps"] = c.Name
					break
				}
			}
		}
	}
	out := setupStateDTO{Steps: make([]setupStepDTO, 0, len(setupSteps)), Complete: true}
	for _, s := range setupSteps {
		st := setupStepDTO{ID: s.id, Label: s.label, Done: done[s.id], Skipped: !done[s.id] && slices.Contains(skipped, s.id), Detail: detail[s.id]}
		out.Steps = append(out.Steps, st)
		if !st.Done && !st.Skipped {
			out.Complete = false
			if out.Current == "" {
				out.Current = s.id
			}
		}
	}
	out.Dismissed = get(setupDismissed) == "1"
	used := a.count(ctx, `SELECT EXISTS(SELECT 1 FROM jobs)`) > 0
	out.Show = !out.Dismissed && !out.Complete && !used
	return out, nil
}

func (a *API) getSetupState(w http.ResponseWriter, r *http.Request) {
	s, err := a.setupState(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s)
}

// putSetupState dismisses the wizard or sets the steps the user skipped. A
// field left out is unchanged.
func (a *API) putSetupState(w http.ResponseWriter, r *http.Request) {
	if a.settings == nil {
		writeErr(w, http.StatusNotImplemented, "settings are not available", "")
		return
	}
	var body struct {
		Dismissed *bool     `json:"dismissed"`
		Skipped   *[]string `json:"skipped"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	ctx := r.Context()
	if body.Skipped != nil {
		for _, id := range *body.Skipped {
			if !slices.ContainsFunc(setupSteps, func(s struct{ id, label string }) bool { return s.id == id }) {
				writeFieldErr(w, "invalid skipped", "unknown step "+id, "skipped")
				return
			}
		}
		if err := a.settings.Set(ctx, setupSkipped, strings.Join(*body.Skipped, ",")); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.Dismissed != nil {
		v := "0"
		if *body.Dismissed {
			v = "1"
		}
		if err := a.settings.Set(ctx, setupDismissed, v); err != nil {
			a.fail(w, err)
			return
		}
	}
	a.getSetupState(w, r)
}
