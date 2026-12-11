package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/intake"
)

type submitResponse struct {
	IDs  []string `json:"ids"`
	Jobs []jobDTO `json:"jobs"`
}

// optInt parses an optional integer form field.
func optInt(r *http.Request, field string) (*int, error) {
	v := r.FormValue(field)
	if v == "" {
		return nil, nil //nolint:nilnil // absent is a valid answer
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// submitJobs accepts NZB uploads (field "nzb") and NZB URLs (field "url").
// Everything goes through intake.Service: the whole request is validated
// before any job is stored, and the response is written only after the jobs
// are durably recorded.
func (a *API) submitJobs(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, a.maxBody)
	if err := r.ParseMultipartForm(8 << 20); err != nil { //nolint:gosec // body is capped by MaxBytesReader above
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeErr(w, http.StatusRequestEntityTooLarge, "upload too large", "limit is "+strconv.FormatInt(a.maxBody, 10)+" bytes")
			return
		}
		writeErr(w, http.StatusBadRequest, "expected a multipart/form-data upload", err.Error())
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	headers := r.MultipartForm.File["nzb"]
	urls := r.MultipartForm.Value["url"]
	if len(headers) == 0 && len(urls) == 0 {
		writeErr(w, http.StatusBadRequest, "no NZB uploaded", `send one or more files in the "nzb" form field, or URLs in "url"`)
		return
	}
	priority, err := optInt(r, "priority")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid priority", "priority must be an integer")
		return
	}
	pp, err := optInt(r, "post_process")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid post_process", "post_process must be an integer from 0 to 3")
		return
	}
	allowDup := false
	if v := r.FormValue("allow_duplicate"); v != "" {
		if allowDup, err = strconv.ParseBool(v); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid allow_duplicate", "use true or false")
			return
		}
	}
	// An explicit name applies to a request of one item only.
	name := ""
	if len(headers)+len(urls) == 1 {
		name = r.FormValue("name")
	}
	base := intake.Submission{
		Name: name, Category: r.FormValue("category"), Password: r.FormValue("password"),
		Priority: priority, PostProcess: pp, AllowDuplicate: allowDup,
	}
	var subs []intake.Submission
	for _, fh := range headers {
		f, err := fh.Open()
		if err != nil {
			writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
			return
		}
		raw, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
			return
		}
		sub := base
		sub.NZB, sub.Filename = raw, fh.Filename
		subs = append(subs, sub)
	}
	for _, u := range urls {
		sub := base
		sub.URL = u
		subs = append(subs, sub)
	}

	jobs, err := a.intake.SubmitBatch(r.Context(), subs)
	if err != nil {
		var dup *intake.ErrDuplicate
		var in *intake.InputError
		switch {
		case errors.Is(err, intake.ErrShuttingDown):
			w.Header().Set("Retry-After", "30")
			writeErr(w, http.StatusServiceUnavailable, "shutting down", "gonzbd is stopping and accepts no new jobs")
		case errors.As(err, &dup):
			writeJSON(w, http.StatusConflict, errorBody{Error: "duplicate NZB", Detail: dup.Error(), ExistingID: dup.ExistingID})
		case errors.As(err, &in):
			writeErr(w, http.StatusBadRequest, in.Title, in.Detail)
		default:
			a.fail(w, err)
		}
		return
	}
	resp := submitResponse{IDs: make([]string, len(jobs)), Jobs: toDTOs(jobs)}
	for i, j := range jobs {
		resp.IDs[i] = j.ID
		if a.bus != nil {
			a.bus.Publish("jobs", j.ID, toDTO(j))
		}
	}
	writeJSON(w, http.StatusCreated, resp)
}
