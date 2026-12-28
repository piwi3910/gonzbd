package qbitapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

// Settings keys of the API (GONZBD-231).
const (
	// KeyEnabled switches the API on. It is on by default, as the SABnzbd API is.
	KeyEnabled = "qbit.enabled"
	// keyOldUsername and keyOldPassword were the API's own sign-in (GONZBD-231). It is gone: the API
	// signs in with the API keys (GONZBD-290), and RemoveOldSignIn deletes what an upgrade finds.
	keyOldUsername = "qbit.username"
	keyOldPassword = "qbit.password_hash" //nolint:gosec // the key of a setting, not a credential
)

// KV is the part of the settings store Access needs.
type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

// Remover is the part of the settings store RemoveOldSignIn needs.
type Remover interface {
	// Delete removes the keys and returns how many of them were stored.
	Delete(ctx context.Context, keys ...string) (int, error)
}

// RemoveOldSignIn deletes the separate user name and password the API had before it signed in with the
// API keys. It reports whether it found one, so the caller says so once: a second run finds nothing.
func RemoveOldSignIn(ctx context.Context, r Remover) (bool, error) {
	n, err := r.Delete(ctx, keyOldUsername, keyOldPassword)
	return n > 0, err
}

// Access holds the API's switch, read at start and changed from Settings without a restart. The API
// signs in with the API keys; it has no credentials of its own.
type Access struct {
	kv   KV
	path string

	mu      sync.RWMutex
	enabled bool
}

// NewAccess loads the stored settings. path is the base URL the API is served below, shown to the
// user.
func NewAccess(ctx context.Context, kv KV, path string) (*Access, error) {
	a := &Access{kv: kv, path: path, enabled: true}
	if v, ok, err := kv.Get(ctx, KeyEnabled); err != nil {
		return nil, err
	} else if ok {
		a.enabled = v == "true"
	}
	return a, nil
}

// Enabled reports whether the API answers.
func (a *Access) Enabled() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.enabled
}

// View is what GET /api/v1/settings/qbittorrent returns.
type View struct {
	Enabled bool `json:"enabled"`
	// Path is the base URL the API is served below: the "URL base" a client is given, empty for none.
	Path string `json:"path"`
	// Version and WebAPIVersion are what the API reports as the qBittorrent version.
	Version       string `json:"version"`
	WebAPIVersion string `json:"webapi_version"`
}

// View returns the settings.
func (a *Access) View() View {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return View{Enabled: a.enabled, Path: a.path, Version: AppVersion, WebAPIVersion: WebAPIVersion}
}

// update is the body of PUT /api/v1/settings/qbittorrent. A field that is absent stays as it is.
type update struct {
	Enabled *bool `json:"enabled"`
}

// Apply stores u and returns the settings now in force.
func (a *Access) Apply(ctx context.Context, u update) (View, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if u.Enabled != nil {
		if err := a.kv.Set(ctx, KeyEnabled, strconv.FormatBool(*u.Enabled)); err != nil {
			return View{}, err
		}
		a.enabled = *u.Enabled
	}
	return View{Enabled: a.enabled, Path: a.path, Version: AppVersion, WebAPIVersion: WebAPIVersion}, nil
}

// Routes registers the settings of the API on the native API's mux. The caller's middleware
// authenticates them like the rest of /api/v1 (a viewer may not read them; changing needs an admin).
//
//	GET /api/v1/settings/qbittorrent   the View
//	PUT /api/v1/settings/qbittorrent   {"enabled": true}
func (a *Access) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	mux.Handle("GET /api/v1/settings/qbittorrent", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeSettings(w, http.StatusOK, a.View())
	}))
	mux.Handle("PUT /api/v1/settings/qbittorrent", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in update
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeSettings(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body", "detail": `send {"enabled": true}`})
			return
		}
		v, err := a.Apply(r.Context(), in)
		if err != nil {
			writeSettings(w, http.StatusInternalServerError, map[string]string{"error": "could not save the qBittorrent API settings"})
			return
		}
		writeSettings(w, http.StatusOK, v)
	}))
}

func writeSettings(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
