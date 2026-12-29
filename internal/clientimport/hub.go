package clientimport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Engine is one client's import flow as the HTTP layer drives it. Errors it
// returns that are a Problem answer with its status and text; any other
// error is a 500 that says only "internal error" and is logged.
type Engine interface {
	// MaxFile is the largest accepted file in bytes (a client's settings
	// file is a few KiB; the cap keeps an upload in memory harmless).
	MaxFile() int64
	// Preview parses file and returns what importing it would do, with a
	// token Apply needs. Nothing in the configuration changes.
	Preview(ctx context.Context, file []byte) (any, error)
	// Apply imports what the previewed token and the choices select.
	Apply(ctx context.Context, body json.RawMessage) (any, error)
	// Cancel discards a preview.
	Cancel(ctx context.Context, token string) error
	// Rollback restores the configuration saved before the latest import; an
	// empty id means that one.
	Rollback(ctx context.Context, id string) (any, error)
	// Last describes the latest applied import: {"last": ..., "rollback_available": ...}.
	Last(ctx context.Context) (any, error)
}

var clientID = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)

// Hub routes /api/v1/import/{client}/... to the registered engines.
type Hub struct {
	logger  *slog.Logger
	mu      sync.RWMutex
	engines map[string]Engine
}

// NewHub returns an empty Hub.
func NewHub(logger *slog.Logger) *Hub {
	if logger == nil {
		logger = slog.Default()
	}
	return &Hub{logger: logger, engines: map[string]Engine{}}
}

// Register makes id importable. The id is lower case and is the path
// segment; "clients" is reserved. It panics on a bad or repeated id, which is
// a programming error found at start-up.
func (h *Hub) Register(id string, e Engine) {
	if !clientID.MatchString(id) || id == "clients" {
		panic("clientimport: bad client id " + id)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, dup := h.engines[id]; dup {
		panic("clientimport: client registered twice: " + id)
	}
	h.engines[id] = e
}

// Clients lists the registered client ids.
func (h *Hub) Clients() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]string, 0, len(h.engines))
	for id := range h.engines {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func (h *Hub) engine(id string) (Engine, string, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	e, ok := h.engines[id]
	return e, id, ok
}

type handler func(w http.ResponseWriter, r *http.Request, client string)

func (h *Hub) handlers() map[string]handler {
	return map[string]handler{
		"POST preview":  h.handlePreview,
		"POST apply":    h.handleApply,
		"POST cancel":   h.handleCancel,
		"POST rollback": h.handleRollback,
		"GET ":          h.handleLast,
	}
}

func route(method, prefix, op string) string {
	if op == "" {
		return method + " " + prefix
	}
	return method + " " + prefix + "/" + op
}

// Routes registers the import API for every client: /api/v1/import/{client}/...
// and the list of clients. The caller applies authentication, which includes
// CSRF protection for the POST routes. A call that names no registered client
// answers 404.
func (h *Hub) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET /api/v1/import/clients", http.HandlerFunc(h.handleClients))
	for k, fn := range h.handlers() {
		method, op, _ := strings.Cut(k, " ")
		mux.Handle(route(method, "/api/v1/import/{client}", op), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fn(w, r, r.PathValue("client"))
		}))
	}
}

// RoutesFor registers the same calls for one client under its own fixed path,
// /api/v1/import/<id>/..., for a client whose API is documented on its own
// (SABnzbd). They answer what the generic routes answer for that client.
func (h *Hub) RoutesFor(mux interface {
	Handle(pattern string, h http.Handler)
}, id string) {
	for k, fn := range h.handlers() {
		method, op, _ := strings.Cut(k, " ")
		mux.Handle(route(method, "/api/v1/import/"+id, op), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fn(w, r, id)
		}))
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// plainErrors reports whether the engine's errors answer as {"error": text}
// alone: an engine whose API predates the codes keeps its answers as they were.
func plainErrors(e Engine) bool {
	p, ok := e.(interface{ PlainErrors() bool })
	return ok && p.PlainErrors()
}

func writeErr(w http.ResponseWriter, p *Problem, plain bool) {
	body := map[string]any{"error": p.Msg}
	if p.Code != "" && !plain {
		body["code"] = p.Code
		if len(p.Params) > 0 {
			body["params"] = p.Params
		}
	}
	writeJSON(w, p.Status, body)
}

// fail answers err: a Problem with its status, anything else as a logged 500
// that reveals nothing.
func (h *Hub) fail(w http.ResponseWriter, e Engine, client string, err error) {
	if p, ok := asProblem(err); ok {
		writeErr(w, p, plainErrors(e))
		return
	}
	h.logger.Error("settings import failed", "client", client, "err", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
}

func (h *Hub) unknown(w http.ResponseWriter) { writeErr(w, ErrUnknownClient, false) }

func (h *Hub) handleClients(w http.ResponseWriter, _ *http.Request) {
	type entry struct {
		ID string `json:"id"`
	}
	out := []entry{}
	for _, id := range h.Clients() {
		out = append(out, entry{ID: id})
	}
	writeJSON(w, http.StatusOK, map[string]any{"clients": out})
}

// uploadSlack is room for the multipart framing around the file.
const uploadSlack = 64 << 10

// ReadUpload streams the "file" part of a multipart request into memory,
// at most max bytes of file plus the multipart framing; nothing is written
// to disk.
func ReadUpload(w http.ResponseWriter, r *http.Request, max int64) ([]byte, error) {
	limit := fmt.Sprintf("%d MiB", max>>20)
	if max < 1<<20 {
		limit = fmt.Sprintf("%d KiB", max>>10)
	}
	bad := func(code, msg string) error {
		return NewProblem(http.StatusBadRequest, code, msg, map[string]any{"limit": limit})
	}
	r.Body = http.MaxBytesReader(w, r.Body, max+uploadSlack)
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/form-data" {
		return nil, bad("import.upload_format", "send the file as multipart/form-data in the field \"file\"")
	}
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, bad("import.upload_invalid", "the upload is not valid multipart/form-data")
	}
	tooBig := func() error {
		return bad("import.upload_unreadable", "the upload could not be read (is it larger than "+limit+"?)")
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, bad("import.upload_no_file", "the upload has no \"file\" field")
		}
		if err != nil {
			return nil, tooBig()
		}
		if part.FormName() != "file" {
			_ = part.Close()
			continue
		}
		data, err := io.ReadAll(part)
		if err != nil {
			return nil, tooBig()
		}
		return data, nil
	}
}

// MultiFile is implemented by an engine whose settings are in more than one
// file (a client's configuration and its categories): every "file" part of the
// upload is read and the parts are joined with a newline, within MaxFile in
// all.
type MultiFile interface {
	MultiFile() bool
}

// ReadUploads is ReadUpload for every "file" part of the request; the total
// is at most max bytes.
func ReadUploads(w http.ResponseWriter, r *http.Request, max int64) ([]byte, error) {
	limit := fmt.Sprintf("%d MiB", max>>20)
	if max < 1<<20 {
		limit = fmt.Sprintf("%d KiB", max>>10)
	}
	bad := func(code, msg string) error {
		return NewProblem(http.StatusBadRequest, code, msg, map[string]any{"limit": limit})
	}
	r.Body = http.MaxBytesReader(w, r.Body, max+uploadSlack)
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/form-data" {
		return nil, bad("import.upload_format", "send the file as multipart/form-data in the field \"file\"")
	}
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, bad("import.upload_invalid", "the upload is not valid multipart/form-data")
	}
	tooBig := func() error {
		return bad("import.upload_unreadable", "the upload could not be read (is it larger than "+limit+"?)")
	}
	var all []byte
	n := 0
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, tooBig()
		}
		if part.FormName() != "file" {
			_ = part.Close()
			continue
		}
		data, err := io.ReadAll(io.LimitReader(part, max+1-int64(len(all))))
		if err != nil || int64(len(all)+len(data)) > max {
			return nil, tooBig()
		}
		if n > 0 {
			all = append(all, '\n')
		}
		all = append(all, data...)
		n++
	}
	if n == 0 {
		return nil, bad("import.upload_no_file", "the upload has no \"file\" field")
	}
	return all, nil
}

func (h *Hub) handlePreview(w http.ResponseWriter, r *http.Request, client string) {
	e, id, ok := h.engine(client)
	if !ok {
		h.unknown(w)
		return
	}
	read := ReadUpload
	if m, ok := e.(MultiFile); ok && m.MultiFile() {
		read = ReadUploads
	}
	data, err := read(w, r, e.MaxFile())
	if err != nil {
		h.fail(w, e, id, err)
		return
	}
	pv, err := e.Preview(r.Context(), data)
	if err != nil {
		h.fail(w, e, id, err)
		return
	}
	writeJSON(w, http.StatusOK, pv)
}

func decodeBody(w http.ResponseWriter, r *http.Request, e Engine, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		writeErr(w, NewProblem(http.StatusBadRequest, "import.bad_json", "the request body is not valid JSON", nil), plainErrors(e))
		return false
	}
	return true
}

func (h *Hub) handleApply(w http.ResponseWriter, r *http.Request, client string) {
	e, id, ok := h.engine(client)
	if !ok {
		h.unknown(w)
		return
	}
	var body json.RawMessage
	if !decodeBody(w, r, e, &body) {
		return
	}
	res, err := e.Apply(r.Context(), body)
	if err != nil {
		h.fail(w, e, id, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Hub) handleCancel(w http.ResponseWriter, r *http.Request, client string) {
	e, id, ok := h.engine(client)
	if !ok {
		h.unknown(w)
		return
	}
	var b struct {
		Token string `json:"token"`
	}
	if !decodeBody(w, r, e, &b) {
		return
	}
	if err := e.Cancel(r.Context(), b.Token); err != nil {
		h.fail(w, e, id, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"cancelled": true})
}

func (h *Hub) handleRollback(w http.ResponseWriter, r *http.Request, client string) {
	e, id, ok := h.engine(client)
	if !ok {
		h.unknown(w)
		return
	}
	var b struct {
		ID string `json:"id"`
	}
	if r.ContentLength != 0 && !decodeBody(w, r, e, &b) {
		return
	}
	res, err := e.Rollback(r.Context(), b.ID)
	if err != nil {
		h.fail(w, e, id, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Hub) handleLast(w http.ResponseWriter, r *http.Request, client string) {
	e, id, ok := h.engine(client)
	if !ok {
		h.unknown(w)
		return
	}
	res, err := e.Last(r.Context())
	if err != nil {
		h.fail(w, e, id, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
