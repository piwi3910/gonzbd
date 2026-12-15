package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync/atomic"
)

// KeyEnabled is the stored setting that switches the endpoint on. It is off until an admin
// turns it on.
const KeyEnabled = "mcp.enabled"

// KV is the part of the settings store Access needs.
type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

// Access is the runtime switch of the endpoint, read once at start and changed from Settings
// without a restart.
type Access struct {
	kv      KV
	enabled atomic.Bool
	path    string
}

// NewAccess loads the stored switch. path is where the endpoint is served (with the base URL),
// shown to the user.
func NewAccess(ctx context.Context, kv KV, path string) (*Access, error) {
	a := &Access{kv: kv, path: path}
	v, ok, err := kv.Get(ctx, KeyEnabled)
	if err != nil {
		return nil, err
	}
	a.enabled.Store(ok && v == "true")
	return a, nil
}

// Enabled reports whether the endpoint answers.
func (a *Access) Enabled() bool { return a.enabled.Load() }

// Settings is what GET /api/v1/settings/mcp returns.
type Settings struct {
	Enabled bool `json:"enabled"`
	// Path is the endpoint's path on this server, including the base URL; the client
	// configuration is the address of the server plus this path.
	Path string `json:"path"`
	// ProtocolVersions are the MCP revisions the endpoint speaks, newest first.
	ProtocolVersions []string `json:"protocol_versions"`
	// Tools are the tools it offers; every one only reads.
	Tools []string `json:"tools"`
}

// Routes registers the settings of the endpoint. The caller's middleware authenticates them
// like the rest of the native API (a viewer reads; changing needs an admin).
//
//	GET /api/v1/settings/mcp   the Settings
//	PUT /api/v1/settings/mcp   switch it on or off: {"enabled": true}
func (a *Access) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}, h *Handler,
) {
	view := func() Settings {
		return Settings{Enabled: a.Enabled(), Path: a.path, ProtocolVersions: Supported, Tools: h.ToolNames()}
	}
	mux.Handle("GET /api/v1/settings/mcp", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, view())
	}))
	mux.Handle("PUT /api/v1/settings/mcp", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Enabled *bool `json:"enabled"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil || in.Enabled == nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body", "detail": `send {"enabled": true} or {"enabled": false}`})
			return
		}
		if err := a.kv.Set(r.Context(), KeyEnabled, strconv.FormatBool(*in.Enabled)); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save the MCP setting"})
			return
		}
		a.enabled.Store(*in.Enabled)
		writeJSON(w, http.StatusOK, view())
	}))
}
