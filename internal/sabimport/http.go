package sabimport

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

// maxUpload bounds an uploaded sabnzbd.ini; real files are a few KiB.
const maxUpload = maxIniSize + 64<<10

// Routes registers the import API. The caller applies authentication, which
// includes CSRF protection for the POST routes.
func (im *Importer) Routes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("POST /api/v1/import/sabnzbd/preview", http.HandlerFunc(im.handlePreview))
	mux.Handle("POST /api/v1/import/sabnzbd/apply", http.HandlerFunc(im.handleApply))
	mux.Handle("POST /api/v1/import/sabnzbd/cancel", http.HandlerFunc(im.handleCancel))
	mux.Handle("POST /api/v1/import/sabnzbd/rollback", http.HandlerFunc(im.handleRollback))
	mux.Handle("GET /api/v1/import/sabnzbd", http.HandlerFunc(im.handleLast))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (im *Importer) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUnknownToken), errors.Is(err, ErrNoImport):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrBadChoice):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotLatest), errors.Is(err, ErrAlreadyRolledBack), errors.Is(err, ErrNoSnapshot):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, ErrNotSabIni):
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
	default:
		im.o.Logger.Error("sabnzbd import failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
	}
}

// readUpload streams the "file" part of a multipart request into memory;
// nothing is written to disk.
func readUpload(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/form-data" {
		return nil, errors.New("send the file as multipart/form-data in the field \"file\"")
	}
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, errors.New("the upload is not valid multipart/form-data")
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("the upload has no \"file\" field")
		}
		if err != nil {
			return nil, errors.New("the upload could not be read (is it larger than 2 MiB?)")
		}
		if part.FormName() != "file" {
			_ = part.Close()
			continue
		}
		data, err := io.ReadAll(part)
		if err != nil {
			return nil, errors.New("the upload could not be read (is it larger than 2 MiB?)")
		}
		return data, nil
	}
}

func (im *Importer) handlePreview(w http.ResponseWriter, r *http.Request) {
	data, err := readUpload(w, r)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	_, pv, err := im.Preview(r.Context(), data)
	if err != nil {
		im.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pv)
}

type applyBody struct {
	Token string `json:"token"`
	Choices
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "the request body is not valid JSON")
		return false
	}
	return true
}

func (im *Importer) handleApply(w http.ResponseWriter, r *http.Request) {
	var b applyBody
	if !decodeBody(w, r, &b) {
		return
	}
	res, err := im.Apply(r.Context(), b.Token, b.Choices)
	if err != nil {
		im.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (im *Importer) handleCancel(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Token string `json:"token"`
	}
	if !decodeBody(w, r, &b) {
		return
	}
	if !im.Cancel(b.Token) {
		im.fail(w, ErrUnknownToken)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"cancelled": true})
}

func (im *Importer) handleRollback(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ID string `json:"id"`
	}
	if r.ContentLength != 0 && !decodeBody(w, r, &b) {
		return
	}
	res, err := im.Rollback(r.Context(), b.ID)
	if err != nil {
		im.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (im *Importer) handleLast(w http.ResponseWriter, r *http.Request) {
	rec, err := im.Last(r.Context())
	if err != nil {
		im.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"last": rec, "rollback_available": rec != nil && rec.RollbackAvailable})
}
