package apikeys

import (
	"encoding/json"
	"errors"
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
// carries a signed-in session and its CSRF token.
type Handlers struct {
	Repo   *Repo
	Guard  func(w http.ResponseWriter, r *http.Request) bool
	Logger *slog.Logger
	// OnRegenerate, when set, is told after a key was replaced (the activity
	// log records it); it never receives the key.
	OnRegenerate func(r *http.Request, scope Scope)
	// OnClient, when set, is told after a client key was created, rotated,
	// revoked or changed (action "created", "rotated", "revoked" or
	// "updated"); it never receives the key.
	OnClient func(r *http.Request, action string, k ClientKey)
}

// Routes registers:
//
//	GET  /api/v1/apikeys                     keys, masked, with scopes
//	POST /api/v1/apikeys/{scope}/regenerate  replace a key with a new random one (masked reply)
//	GET  /api/v1/apikeys/{scope}/reveal      the full key; needs a signed-in session and X-CSRF-Token
//	POST /api/v1/apikeys                     create a client key (the key is in the reply, once)
//	POST /api/v1/apikeys/{id}/rotate         replace a client key's secret (the new key is in the reply, once)
//	POST /api/v1/apikeys/{id}/revoke         end a client key
//	PATCH /api/v1/apikeys/{id}               rename or switch a client key on or off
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
	mux.Handle("POST /api/v1/apikeys", http.HandlerFunc(h.create))
	mux.Handle("POST /api/v1/apikeys/{id}/rotate", http.HandlerFunc(h.rotate))
	mux.Handle("POST /api/v1/apikeys/{id}/revoke", http.HandlerFunc(h.revoke))
	mux.Handle("PATCH /api/v1/apikeys/{id}", http.HandlerFunc(h.patch))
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
	clients, err := h.Repo.ListClients(r.Context())
	if err != nil {
		h.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"keys": out, "clients": clients})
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

// clientReply is a client key with its secret, for the one reply that shows it.
type clientReply struct {
	ClientKey
	Key string `json:"key"`
}

func (h *Handlers) clientErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNoKey):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such key"})
	case errors.Is(err, ErrNameInUse):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "another key already has that name"})
	case errors.Is(err, ErrBadName), errors.Is(err, ErrBadScope), errors.Is(err, ErrBadOwner):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": strings.TrimPrefix(err.Error(), "apikeys: ")})
	default:
		h.fail(w, err)
	}
}

func (h *Handlers) told(r *http.Request, action string, k ClientKey) {
	if h.OnClient != nil {
		h.OnClient(r, action, k)
	}
}

func (h *Handlers) create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name  string `json:"name"`
		Scope Scope  `json:"scope"`
		// OwnerID gives the key to a user (GONZBD-241): the jobs it adds are that user's, and it
		// sees and changes only those. Absent or 0 is a global key.
		OwnerID int64 `json:"ownerId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	k, key, err := h.Repo.CreateClientFor(r.Context(), req.Name, req.Scope, req.OwnerID)
	if err != nil {
		h.clientErr(w, err)
		return
	}
	h.told(r, "created", k)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, clientReply{k, key})
}

func (h *Handlers) rotate(w http.ResponseWriter, r *http.Request) {
	k, key, err := h.Repo.RotateClient(r.Context(), r.PathValue("id"))
	if err != nil {
		h.clientErr(w, err)
		return
	}
	h.told(r, "rotated", k)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, clientReply{k, key})
}

func (h *Handlers) revoke(w http.ResponseWriter, r *http.Request) {
	k, err := h.Repo.GetClient(r.Context(), r.PathValue("id"))
	if err == nil {
		err = h.Repo.RevokeClient(r.Context(), k.ID)
	}
	if err != nil {
		h.clientErr(w, err)
		return
	}
	h.told(r, "revoked", k)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handlers) patch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    *string `json:"name"`
		Enabled *bool   `json:"enabled"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	k, err := h.Repo.UpdateClient(r.Context(), r.PathValue("id"), req.Name, req.Enabled)
	if err != nil {
		h.clientErr(w, err)
		return
	}
	h.told(r, "updated", k)
	writeJSON(w, http.StatusOK, k)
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
