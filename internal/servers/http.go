package servers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/piwi3910/gonzo/internal/outbound"
)

// maskedPassword is what the API shows for a stored password.
const maskedPassword = "********"

// costJSON is the API form of Cost: the amount is in the currency's major
// unit, per is "block" (once for the whole quota) or "month".
type costJSON struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Per      string  `json:"per"`
}

// endpointJSON is the API form of an Endpoint. A write without an id names a
// new endpoint, or the stored one with the same address.
type endpointJSON struct {
	ID    string `json:"id,omitempty"`
	Host  string `json:"host"`
	Port  int    `json:"port"`
	TLS   bool   `json:"tls"`
	Label string `json:"label"`
}

type serverJSON struct {
	ID            string `json:"id,omitempty"`
	Name          string `json:"name"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	TLS           bool   `json:"tls"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	MaxConns      int    `json:"max_conns"`
	PipelineDepth int    `json:"pipeline_depth"`
	Priority      int    `json:"priority"`
	Role          string `json:"role"`
	Enabled       bool   `json:"enabled"`
	RetentionDays int    `json:"retention_days"`
	// SkipPastRetention: never ask this server for an article older than retention_days.
	SkipPastRetention bool `json:"skip_past_retention"`
	// Required pauses downloads while the server is unreachable; Optional skips
	// it for a back-off period after repeated connection failures.
	Required bool `json:"required"`
	Optional bool `json:"optional"`
	// ProviderGroup names the provider: entries sharing it are not asked for an
	// article one of them reported missing.
	ProviderGroup string `json:"provider_group"`
	// IPVersion is "auto", "ipv4" or "ipv6": the address family used to reach the server.
	IPVersion string `json:"ip_version"`
	// Proxy is this server's own SOCKS5 proxy, socks5://[user:password@]host:port,
	// with the password masked; "" uses the global news server proxy.
	Proxy string `json:"proxy"`
	// AccountID is the shared provider account the entry belongs to; Account
	// and AccountMaxConns echo that account's name and allowance. A write
	// without account_id that names an account finds or creates it.
	AccountID       string    `json:"account_id"`
	Account         string    `json:"account"`
	AccountMaxConns int       `json:"account_max_conns"`
	QuotaBytes      int64     `json:"quota_bytes"`
	QuotaPeriod     string    `json:"quota_period"`
	QuotaResetDay   int       `json:"quota_reset_day"`
	Cost            *costJSON `json:"cost"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	// Endpoints are the addresses of the server in order of preference; host,
	// port and tls above mirror the first. A write without endpoints keeps the
	// stored ones. EndpointMode is "failover" or "balance"; EndpointTuning
	// lets the adaptive tuner reorder the endpoints; EndpointDistinctSpools
	// says the endpoints hold different articles. A write that leaves the last
	// two out keeps their stored values.
	Endpoints              []endpointJSON `json:"endpoints"`
	EndpointMode           string         `json:"endpoint_mode"`
	EndpointTuning         *bool          `json:"endpoint_tuning"`
	EndpointDistinctSpools *bool          `json:"endpoint_distinct_spools"`
}

// toJSON never carries the real password.
func toJSON(s Server) serverJSON {
	pw := ""
	if s.Password != "" {
		pw = maskedPassword
	}
	j := serverJSON{
		ID: s.ID, Name: s.Name, Host: s.Host, Port: s.Port, TLS: s.TLS, Username: s.Username, Password: pw,
		MaxConns: s.MaxConns, PipelineDepth: s.PipelineDepth, Priority: s.Priority, Role: s.Role, Enabled: s.Enabled,
		RetentionDays: s.RetentionDays, SkipPastRetention: s.SkipPastRetention, Required: s.Required, Optional: s.Optional, ProviderGroup: s.ProviderGroup, IPVersion: s.IPVersion, Proxy: outbound.Masked(s.Proxy), AccountID: s.AccountID, Account: s.Account, AccountMaxConns: s.AccountMaxConns,
		QuotaBytes: s.QuotaBytes, QuotaPeriod: s.QuotaPeriod, QuotaResetDay: s.QuotaResetDay,
		CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
	if s.Cost != nil {
		j.Cost = &costJSON{Amount: s.Cost.Amount, Currency: s.Cost.Currency, Per: s.Cost.Per}
	}
	j.Endpoints = make([]endpointJSON, 0, len(s.Endpoints))
	for _, e := range s.Endpoints {
		j.Endpoints = append(j.Endpoints, endpointJSON(e))
	}
	if len(j.Endpoints) == 0 && s.Host != "" {
		j.Endpoints = append(j.Endpoints, endpointJSON{Host: s.Host, Port: s.Port, TLS: s.TLS})
	}
	on, distinct := s.TuneEndpoints(), s.DistinctSpools()
	j.EndpointMode, j.EndpointTuning, j.EndpointDistinctSpools = s.Mode(), &on, &distinct
	return j
}

// fromJSON treats the mask as "keep the stored password".
func (j serverJSON) server() Server {
	pw := j.Password
	if pw == maskedPassword {
		pw = ""
	}
	s := Server{ID: j.ID, Name: j.Name, Host: j.Host, Port: j.Port, TLS: j.TLS, Username: j.Username,
		Password: pw, MaxConns: j.MaxConns, PipelineDepth: j.PipelineDepth, Priority: j.Priority,
		Role: j.Role, Enabled: j.Enabled, RetentionDays: j.RetentionDays, SkipPastRetention: j.SkipPastRetention, Required: j.Required, Optional: j.Optional, ProviderGroup: j.ProviderGroup, IPVersion: j.IPVersion, Proxy: j.Proxy, AccountID: j.AccountID, Account: j.Account,
		AccountMaxConns: j.AccountMaxConns, QuotaBytes: j.QuotaBytes, QuotaPeriod: j.QuotaPeriod,
		QuotaResetDay: j.QuotaResetDay}
	if j.Cost != nil {
		s.Cost = &Cost{Amount: j.Cost.Amount, Currency: j.Cost.Currency, Per: j.Cost.Per}
	}
	for _, e := range j.Endpoints {
		s.Endpoints = append(s.Endpoints, Endpoint(e))
	}
	s.EndpointMode, s.EndpointTuning, s.EndpointDistinctSpools = j.EndpointMode, j.EndpointTuning, j.EndpointDistinctSpools
	return s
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
	h("GET /api/v1/servers/{id}/endpoints/tuning", m.handleEndpointTuning)
	h("POST /api/v1/servers/{id}/endpoints/tuning/undo", m.handleUndoEndpointTuning)
	h("GET /api/v1/servers/{id}/tuning", m.handleTuning)
	h("PUT /api/v1/servers/{id}/tuning", m.handleSetTuning)
	h("POST /api/v1/servers/{id}/tuning/undo", m.handleUndoTuning)
	h("GET /api/v1/servers/{id}/quota/forecast", m.handleForecast)
	h("GET /api/v1/accounts", m.handleAccounts)
	h("POST /api/v1/accounts", m.handleAccountCreate)
	h("GET /api/v1/accounts/{id}", m.handleAccountGet)
	h("PUT /api/v1/accounts/{id}", m.handleAccountUpdate)
	h("DELETE /api/v1/accounts/{id}", m.handleAccountDelete)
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
	if err == nil && m.tuner != nil {
		m.tuner.ServerEdited(context.WithoutCancel(r.Context()), s.ID) // ends a pin that Undo set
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
			s.Proxy = outbound.KeepPassword(s.Proxy, cur.Proxy)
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
	s.EffectiveProxy = m.effectiveProxy(s)
	res := TestEndpoints(ctx, s)
	if m.o.OnTest != nil {
		m.o.OnTest(s, res)
	}
	writeJSON(w, http.StatusOK, res)
}

func (m *Manager) handleStats(w http.ResponseWriter, r *http.Request) {
	st, ok := m.Stats(r.PathValue("id"))
	if !ok {
		writeErr(w, ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// Patch changes the switch and the name of one server and nothing else (GONZBD-305): the same Update and
// Reload as PUT /api/v1/servers/{id}, so a server that is switched off leaves Eligible at once and the
// engine lets its connections go the way the existing toggle does. A nil field is left as it is.
func (m *Manager) Patch(ctx context.Context, id string, enabled *bool, name *string) (Server, error) {
	cur, err := m.repo.Get(ctx, id)
	if err != nil {
		return Server{}, err
	}
	if enabled != nil {
		cur.Enabled = *enabled
	}
	if name != nil {
		cur.Name = *name
	}
	s, err := m.repo.Update(ctx, cur)
	if err == nil {
		err = m.Reload(ctx)
	}
	if err == nil && m.tuner != nil {
		m.tuner.ServerEdited(context.WithoutCancel(ctx), s.ID) // ends a pin that Undo set
	}
	return s, err
}
