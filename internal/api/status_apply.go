package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// ApplyStatus makes the change PUT /api/v1/status would make for body, a JSON
// object of the same fields, for a caller inside the process (the MQTT
// integration). The change goes through the handler itself, so the checks, the
// activity entry, the timer and the live event are the same; the entry names
// "mqtt" as where it came from. A refusal comes back as an error carrying the
// handler's own words.
func (a *API) ApplyStatus(ctx context.Context, body map[string]any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPut, "/api/v1/status", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	r.RemoteAddr = "mqtt"
	r.Header.Set("Content-Type", "application/json")
	rec := &statusRecorder{header: http.Header{}, status: http.StatusOK}
	a.putStatus(rec, r)
	if rec.status < 400 {
		return nil
	}
	var eb errorBody
	if json.Unmarshal(rec.body.Bytes(), &eb) == nil && eb.Error != "" {
		return errors.New(strings.TrimSpace(eb.Error + ": " + eb.Detail))
	}
	return errors.New("the change was refused")
}

// statusRecorder is a ResponseWriter that keeps the answer.
type statusRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (s *statusRecorder) Header() http.Header         { return s.header }
func (s *statusRecorder) WriteHeader(code int)        { s.status = code }
func (s *statusRecorder) Write(b []byte) (int, error) { return s.body.Write(b) }
