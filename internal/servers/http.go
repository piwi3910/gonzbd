package servers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// maskedPassword is what the API shows for a stored password.
const maskedPassword = "********"

type serverJSON struct {
	ID              string    `json:"id,omitempty"`
	Name            string    `json:"name"`
	Host            string    `json:"host"`
	Port            int       `json:"port"`
	TLS             bool      `json:"tls"`
	Username        string    `json:"username"`
	Password        string    `json:"password"`
	MaxConns        int       `json:"max_conns"`
	PipelineDepth   int       `json:"pipeline_depth"`
	Priority        int       `json:"priority"`
	Role            string    `json:"role"`
	Enabled         bool      `json:"enabled"`
	RetentionDays   int       `json:"retention_days"`
	Account         string    `json:"account"`
	AccountMaxConns int       `json:"account_max_conns"`
	QuotaBytes      int64     `json:"quota_bytes"`
	QuotaPeriod     string    `json:"quota_period"`
	QuotaResetDay   int       `json:"quota_reset_day"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// toJSON never carries the real password.
func toJSON(s Server) serverJSON {
	pw := ""
	if s.Password != "" {
		pw = maskedPassword
	}
	return serverJSON{s.ID, s.Name, s.Host, s.Port, s.TLS, s.Username, pw, s.MaxConns, s.PipelineDepth,
		s.Priority, s.Role, s.Enabled, s.RetentionDays, s.Account, s.AccountMaxConns, s.QuotaBytes,
		s.QuotaPeriod, s.QuotaResetDay, s.CreatedAt, s.UpdatedAt}
}

// fromJSON treats the mask as "keep the stored password".
func (j serverJSON) server() Server {
	pw := j.Password
	if pw == maskedPassword {
		pw = ""
	}
	return Server{ID: j.ID, Name: j.Name, Host: j.Host, Port: j.Port, TLS: j.TLS, Username: j.Username,
		Password: pw, MaxConns: j.MaxConns, PipelineDepth: j.PipelineDepth, Priority: j.Priority,
		Role: j.Role, Enabled: j.Enabled, RetentionDays: j.RetentionDays, Account: j.Account,
		AccountMaxConns: j.AccountMaxConns, QuotaBytes: j.QuotaBytes, QuotaPeriod: j.QuotaPeriod,
		QuotaResetDay: j.QuotaResetDay}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	var ve *ValidationError
	switch {
	case errors.As(err, &ve):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": ve.Msg, "field": ve.Field})
	case errors.Is(err, ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "server not found"})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}

func decode(r *http.Request) (Server, error) {
	var j serverJSON
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&j); err != nil {
		return Server{}, &ValidationError{Field: "body", Msg: "the request body is not valid JSON"}
	}
	return j.server(), nil
}

// Routes registers the server management API. The caller applies
// authentication.
func (m *Manager) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	h := func(pattern string, f http.HandlerFunc) { mux.Handle(pattern, f) }
	h("GET /api/v1/servers", m.handleList)
	h("POST /api/v1/servers", m.handleCreate)
	h("POST /api/v1/servers/test", m.handleTestBody)
	h("GET /api/v1/servers/{id}", m.handleGet)
	h("PUT /api/v1/servers/{id}", m.handleUpdate)
	h("DELETE /api/v1/servers/{id}", m.handleDelete)
	h("POST /api/v1/servers/{id}/test", m.handleTestStored)
	h("GET /api/v1/servers/{id}/stats", m.handleStats)
	h("GET /api/v1/servers/{id}/tuning", m.handleTuning)
	h("PUT /api/v1/servers/{id}/tuning", m.handleSetTuning)
}

func (m *Manager) handleList(w http.ResponseWriter, r *http.Request) {
	list, err := m.repo.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	out := make([]serverJSON, 0, len(list))
	for _, s := range list {
		out = append(out, toJSON(s))
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Manager) handleCreate(w http.ResponseWriter, r *http.Request) {
	s, err := decode(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	s, err = m.repo.Create(r.Context(), s)
	if err == nil {
		err = m.Reload(r.Context())
	}
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toJSON(s))
}

func (m *Manager) handleGet(w http.ResponseWriter, r *http.Request) {
	s, err := m.repo.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toJSON(s))
}

func (m *Manager) handleUpdate(w http.ResponseWriter, r *http.Request) {
	s, err := decode(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	s.ID = r.PathValue("id")
	s, err = m.repo.Update(r.Context(), s)
	if err == nil {
		err = m.Reload(r.Context())
	}
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toJSON(s))
}

func (m *Manager) handleDelete(w http.ResponseWriter, r *http.Request) {
	err := m.repo.Delete(r.Context(), r.PathValue("id"))
	if err == nil {
		err = m.Reload(r.Context())
	}
	if err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *Manager) handleTestBody(w http.ResponseWriter, r *http.Request) {
	s, err := decode(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	if s.ID != "" && s.Password == "" {
		if cur, err := m.repo.Get(r.Context(), s.ID); err == nil {
			s.Password = cur.Password
		}
	}
	m.respondTest(r.Context(), w, s)
}

func (m *Manager) handleTestStored(w http.ResponseWriter, r *http.Request) {
	s, err := m.repo.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	m.respondTest(r.Context(), w, s)
}

func (m *Manager) respondTest(ctx context.Context, w http.ResponseWriter, s Server) {
	if s.Host == "" {
		writeErr(w, &ValidationError{Field: "host", Msg: "the host name is required"})
		return
	}
	writeJSON(w, http.StatusOK, Test(ctx, s))
}

func (m *Manager) handleStats(w http.ResponseWriter, r *http.Request) {
	st, ok := m.Stats(r.PathValue("id"))
	if !ok {
		writeErr(w, ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, st)
}
