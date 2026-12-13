package metrics

import (
	"encoding/json"
	"errors"
	"net/http"
)

// Routes registers the settings of the Prometheus endpoint and the Grafana
// dashboard download. The caller's middleware authenticates them like the rest
// of the native API (viewers may read; changing needs an admin).
//
//	GET /api/v1/settings/metrics   the AccessSettings
//	PUT /api/v1/settings/metrics   change them; omitted fields keep their value
//	GET /api/v1/metrics/dashboard  the Grafana dashboard JSON, as a download
func (a *Access) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}, dashboard []byte,
) {
	mux.Handle("GET /api/v1/settings/metrics", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, a.Settings())
	}))
	mux.Handle("PUT /api/v1/settings/metrics", http.HandlerFunc(a.put))
	mux.Handle("GET /api/v1/metrics/dashboard", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", `attachment; filename="gonzbd-grafana-dashboard.json"`)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(dashboard)
	}))
}

func (a *Access) put(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Enabled        *bool   `json:"enabled"`
		TrustedNetwork *bool   `json:"trusted_network"`
		GrafanaURL     *string `json:"grafana_url"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	s := a.Settings()
	if in.Enabled != nil {
		s.Enabled = *in.Enabled
	}
	if in.TrustedNetwork != nil {
		s.TrustedNetwork = *in.TrustedNetwork
	}
	if in.GrafanaURL != nil {
		s.GrafanaURL = *in.GrafanaURL
	}
	out, err := a.Update(r.Context(), s)
	switch {
	case errors.Is(err, ErrGrafanaURL):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid Grafana address", "detail": err.Error(), "field": "grafana_url"})
	case err != nil:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save the metrics settings"})
	default:
		writeJSON(w, http.StatusOK, out)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
