package backup

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Handler serves POST /api/v1/backup: the archive as a download. The route
// needs a session and CSRF token (the auth middleware enforces both for
// POST). Only one backup runs at a time.
type Handler struct {
	Store      *store.Store
	AppVersion string
	TempDir    string
	Logger     *slog.Logger
	// Key is the instance backup key the secrets are sealed with.
	Key []byte

	mu sync.Mutex
}

// Routes registers the backup route.
func (h *Handler) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	mux.Handle("POST /api/v1/backup", http.HandlerFunc(h.serve))
}

// serve answers the download. The archive holds the secrets sealed with the
// instance backup key; the body may be {"passphrase": "..."} to seal them with
// that passphrase instead. The passphrase is used for this request only.
func (h *Handler) serve(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Passphrase string `json:"passphrase"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
			return
		}
	}
	if body.Passphrase != "" && len(body.Passphrase) < MinPassphrase {
		http.Error(w, `{"error":"the passphrase is too short"}`, http.StatusBadRequest)
		return
	}
	if !h.mu.TryLock() {
		http.Error(w, `{"error":"a backup is already running"}`, http.StatusConflict)
		return
	}
	defer h.mu.Unlock()
	now := time.Now().UTC()
	name := "gonzbd-backup-" + now.Format("20060102T150405Z") + ".tar.gz"
	// Build the archive in a temp file first: an error then still produces
	// an honest status code instead of a truncated 200 download.
	tmp, err := tempFile(h.TempDir)
	if err != nil {
		h.fail(w, err)
		return
	}
	defer tmp.cleanup()
	m, err := Write(r.Context(), h.Store, tmp.f, Options{AppVersion: h.AppVersion, TempDir: h.TempDir, Now: func() time.Time { return now }, Key: h.Key, Passphrase: body.Passphrase})
	if err != nil {
		h.fail(w, err)
		return
	}
	if _, err := tmp.f.Seek(0, 0); err != nil {
		h.fail(w, err)
		return
	}
	if h.Logger != nil {
		h.Logger.Info("backup created", "schema_version", m.SchemaVersion, "db_bytes", m.DBBytes)
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, name))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Gonzbd-Backup-Contains-Secrets", "false")
	w.Header().Set("X-Gonzbd-Backup-Secrets", string(m.SecretsState()))
	http.ServeContent(w, r, name, now, tmp.f)
}

func (h *Handler) fail(w http.ResponseWriter, err error) {
	if h.Logger != nil {
		h.Logger.Error("backup failed", "err", err)
	}
	http.Error(w, `{"error":"backup failed"}`, http.StatusInternalServerError)
}
