package apikeys

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Mask returns key with all but its last four characters hidden
// ("****1234"). A key of four characters or fewer is hidden entirely.
func Mask(key string) string {
	if len(key) <= 4 {
		return "****"
	}
	return "****" + key[len(key)-4:]
}

// KeyInfo is how the API describes a key without revealing it.
type KeyInfo struct {
	Scope       Scope     `json:"scope"`
	Description string    `json:"description"`
	Masked      string    `json:"masked"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var descriptions = map[Scope]string{
	ScopeMain: "May use every API mode (queue, history, config and adding NZBs).",
	ScopeNZB:  "May only add NZBs.",
}

// Handlers serves the key-management API. Guard runs before the reveal
// route and must return false after writing its refusal unless the request
// carries a fresh session and CSRF token.
type Handlers struct {
	Repo   *Repo
	Guard  func(w http.ResponseWriter, r *http.Request) bool
	Logger *slog.Logger
	// OnRegenerate, when set, is told after a key was replaced (the activity
	// log records it); it never receives the key.
	OnRegenerate func(r *http.Request, scope Scope)
}

// Routes registers:
//
//	GET  /api/v1/apikeys                     keys, masked, with scopes
//	POST /api/v1/apikeys/{scope}/regenerate  replace a key with a new random one (masked reply)
//	GET  /api/v1/apikeys/{scope}/reveal      the full key; needs a fresh session and X-CSRF-Token
//
// All of them need a session (the auth middleware enforces it); regenerate
// also needs the CSRF token like any state-changing request.
func (h *Handlers) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	mux.Handle("GET /api/v1/apikeys", http.HandlerFunc(h.list))
	mux.Handle("POST /api/v1/apikeys/{scope}/regenerate", http.HandlerFunc(h.regenerate))
	mux.Handle("GET /api/v1/apikeys/{scope}/reveal", http.HandlerFunc(h.reveal))
}

func (h *Handlers) info(r *http.Request, scope Scope) (KeyInfo, error) {
	key, err := h.Repo.Get(r.Context(), scope)
	if err != nil {
		return KeyInfo{}, err
	}
	at, _ := h.Repo.UpdatedAt(r.Context(), scope)
	return KeyInfo{Scope: scope, Description: descriptions[scope], Masked: Mask(key), UpdatedAt: at}, nil
}

func (h *Handlers) list(w http.ResponseWriter, r *http.Request) {
	out := []KeyInfo{}
	for _, sc := range []Scope{ScopeMain, ScopeNZB} {
		ki, err := h.info(r, sc)
		if err != nil {
			h.fail(w, err)
			return
		}
		out = append(out, ki)
	}
	writeJSON(w, http.StatusOK, map[string]any{"keys": out})
}

func scopeOf(r *http.Request) (Scope, bool) {
	sc := Scope(strings.ToLower(r.PathValue("scope")))
	return sc, sc == ScopeMain || sc == ScopeNZB
}

func (h *Handlers) regenerate(w http.ResponseWriter, r *http.Request) {
	sc, ok := scopeOf(r)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown key scope"})
		return
	}
	if err := h.Repo.Set(r.Context(), sc, Generate()); err != nil {
		h.fail(w, err)
		return
	}
	if h.OnRegenerate != nil {
		h.OnRegenerate(r, sc)
	}
	ki, err := h.info(r, sc)
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ki)
}

func (h *Handlers) reveal(w http.ResponseWriter, r *http.Request) {
	sc, ok := scopeOf(r)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown key scope"})
		return
	}
	if h.Guard != nil && !h.Guard(w, r) {
		return
	}
	key, err := h.Repo.Get(r.Context(), sc)
	if err != nil {
		h.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"scope": sc, "key": key})
}

func (h *Handlers) fail(w http.ResponseWriter, err error) {
	if h.Logger != nil {
		h.Logger.Error("apikeys", "err", err)
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
