package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
)

// maxSubmitItems bounds the files and URLs of one submit or duplicate check
// (the Add download dialog takes up to 100 files at once).
const maxSubmitItems = 100

// maxNameLen bounds a job name given by the caller.
const maxNameLen = 200

type submitResponse struct {
	IDs  []string `json:"ids"`
	Jobs []jobDTO `json:"jobs"`
	// Items has one entry per submitted file or URL, in request order (files
	// first, then URLs).
	Items []submitItem `json:"items"`
}

// submitItem is the outcome for one file or URL.
type submitItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	// CategoryGuess is the category the release looks like (see
	// intake.GuessCategory); empty when none fits. It is advice: the job got
	// Category.
	CategoryGuess string `json:"category_guess"`
	// Refused is set for an NZB of an uploaded archive that was not added
	// because it duplicates a job (or another NZB of the archive) and the
	// duplicate action is refuse; the item then has no id and Reason says why.
	Refused    bool   `json:"refused,omitempty"`
	Reason     string `json:"reason,omitempty"`
	ExistingID string `json:"existing_id,omitempty"`
}

// itemOptions is the per-file entry of the "items" field. Absent fields fall
// back to the request-wide form fields.
type itemOptions struct {
	Name           *string `json:"name"`
	Category       *string `json:"category"`
	Priority       *int    `json:"priority"`
	PostProcess    *int    `json:"post_process"`
	Password       *string `json:"password"`
	ForceDuplicate *bool   `json:"force_duplicate"`
	// OutputDir is a folder under the complete folder for this file, the same
	// value PATCH /jobs/{id} takes; it replaces the category's folder.
	OutputDir *string `json:"output_dir"`
	// Kind and Checksum apply to a URL (GONZBD-224): kind is "auto", "nzb" or "http", and the checksum
	// of a web file is verified before the download goes on.
	Kind     *string `json:"kind"`
	Checksum *string `json:"checksum"`
	// Debrid is the id of the debrid account (GONZBD-227) that fetches this file or link: a torrent,
	// a magnet link, a .torrent file or a link to a file hoster.
	Debrid *string `json:"debrid"`
	// Files, for a torrent (GONZBD-228), are the indexes of the files to download; Sequential
	// downloads its pieces in order.
	Files      *[]int `json:"files"`
	Sequential *bool  `json:"sequential"`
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

// optBool parses an optional boolean form field, accepting any of names.
func optBool(r *http.Request, names ...string) (bool, string, error) {
	for _, n := range names {
		if v := r.FormValue(n); v != "" {
			b, err := strconv.ParseBool(v)
			return b, n, err
		}
	}
	return false, "", nil
}

// startPausedDefault is the instance default for a native API add whose request leaves start_paused
// out (GONZBD-313). A read that fails counts as off: an add must not fail for a setting.
func (a *API) startPausedDefault(ctx context.Context) bool {
	if a.settings == nil {
		return false
	}
	v, err := a.settings.StartPausedDefault(ctx)
	return err == nil && v
}

// validName rejects job names that are too long or hold control characters.
func validName(n string) bool {
	if len(n) > maxNameLen || !utf8.ValidString(n) {
		return false
	}
	return !strings.ContainsFunc(n, unicode.IsControl)
}

// validCategory applies the rules a stored category name follows.
func validCategory(c string) bool {
	return len(c) <= 100 && utf8.ValidString(c) && !strings.ContainsAny(c, "/\\\x00") && !strings.ContainsFunc(c, unicode.IsControl)
}

// readUploads reads the "nzb" parts of a parsed form.
func readUploads(headers []*multipart.FileHeader) (raws [][]byte, err error) {
	for _, fh := range headers {
		f, err := fh.Open()
		if err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		raws = append(raws, raw)
	}
	return raws, nil
}

// parseMultipart reads the request's multipart form, answering the standard
// refusals itself; ok is false when it did.
func (a *API) parseMultipart(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, a.maxBody)
	if err := r.ParseMultipartForm(8 << 20); err != nil { //nolint:gosec // body is capped by MaxBytesReader above
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeErr(w, http.StatusRequestEntityTooLarge, "upload too large", "limit is "+strconv.FormatInt(a.maxBody, 10)+" bytes")
			return false
		}
		writeErr(w, http.StatusBadRequest, "expected a multipart/form-data upload", err.Error())
		return false
	}
	return true
}

// parseItems decodes the optional "items" field: a JSON array with the
// options of the i-th file, then URL. It may be shorter than the request.
func parseItems(r *http.Request, total int) ([]itemOptions, string) {
	raw := r.FormValue("items")
	if raw == "" {
		return nil, ""
	}
	var items []itemOptions
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&items); err != nil {
		return nil, err.Error()
	}
	if len(items) > total {
		return nil, "more entries than files and URLs"
	}
	return items, ""
}

// guessName is the release name to guess a category from: the uploaded file's
// name when there is one, so a rename does not hide what the release is.
func guessName(sub intake.Submission, jobName string) string {
	if sub.Filename != "" {
		return intake.NameFromFilename(sub.Filename)
	}
	return jobName
}

// submitJobs accepts NZB uploads (field "nzb") and NZB URLs (field "url").
// Everything goes through intake.Service: the whole request is validated
// before any job is stored, and the response is written only after the jobs
// are durably recorded.
//
// Options come from request-wide form fields (category, priority,
// post_process, password, name for a request of one item, allow_duplicate or
// its alias force_duplicate, start_paused) and, per file, from the optional
// "items" JSON array, which overrides them.
func (a *API) submitJobs(w http.ResponseWriter, r *http.Request) {
	if !a.parseMultipart(w, r) {
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	headers := r.MultipartForm.File["nzb"]
	urls := r.MultipartForm.Value["url"]
	// A file or folder of a saved remote source (GONZBD-226): {"source_id": "...", "path": "..."}.
	remotes := r.MultipartForm.Value["remote"]
	if len(headers) == 0 && len(urls) == 0 && len(remotes) == 0 {
		writeErr(w, http.StatusBadRequest, "no NZB uploaded", `send one or more files in the "nzb" form field, or URLs in "url"`)
		return
	}
	total := len(headers) + len(urls) + len(remotes)
	if total > maxSubmitItems {
		writeErr(w, http.StatusBadRequest, "too many NZBs", "a request takes at most "+strconv.Itoa(maxSubmitItems)+" files and URLs")
		return
	}
	priority, err := optInt(r, "priority")
	if err != nil {
		writeFieldErr(w, "invalid priority", "priority must be an integer from -1 to 2", "priority")
		return
	}
	pp, err := optInt(r, "post_process")
	if err != nil {
		writeFieldErr(w, "invalid post_process", "post_process must be an integer from 0 to 3", "post_process")
		return
	}
	allowDup, field, err := optBool(r, "allow_duplicate", "force_duplicate")
	if err != nil {
		writeFieldErr(w, "invalid "+field, "use true or false", field)
		return
	}
	startPaused, _, err := optBool(r, "start_paused")
	if err != nil {
		writeFieldErr(w, "invalid start_paused", "use true or false", "start_paused")
		return
	}
	if r.FormValue("start_paused") == "" {
		startPaused = a.startPausedDefault(r.Context())
	}
	items, bad := parseItems(r, total)
	if bad != "" {
		writeFieldErr(w, "invalid items", bad, "items")
		return
	}
	// An explicit request-wide name applies to a request of one item only.
	name := ""
	if total == 1 {
		name = r.FormValue("name")
	}
	// GONZBD-228: for a torrent, the files to download (a JSON array of indexes) and whether to download
	// in order.
	var torrentFiles []int
	if v := strings.TrimSpace(r.FormValue("files")); v != "" {
		if err := json.Unmarshal([]byte(v), &torrentFiles); err != nil || torrentFiles == nil {
			writeFieldErr(w, "invalid files", `files is a JSON array of file indexes, for example [0,2]`, "files")
			return
		}
	}
	sequential, _, err := optBool(r, "sequential")
	if err != nil {
		writeFieldErr(w, "invalid sequential", "use true or false", "sequential")
		return
	}
	debridAccount := r.FormValue("debrid") // GONZBD-227: the account every file and link of the request goes to
	base := intake.Submission{
		Debrid: debridAccount, Files: torrentFiles, Sequential: sequential,
		Name: name, Category: r.FormValue("category"), Password: r.FormValue("password"),
		Priority: priority, PostProcess: pp, AllowDuplicate: allowDup, StartPaused: startPaused,
		ViaAPI: viaAPIKey(r), // GONZBD-191: a key or token is another tool; a signed-in session is the GUI
	}
	// A URL is an NZB to fetch unless the request says otherwise: "auto" lets the server's answer
	// decide, "http" downloads a web file. The checksum is for a web file (GONZBD-224).
	urlKind := r.FormValue("kind")
	urlChecksum := r.FormValue("checksum")
	if v := r.FormValue("output_dir"); v != "" {
		base.OutputDir = &v
	}
	subs := make([]intake.Submission, 0, total)
	raws, err := readUploads(headers)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
		return
	}
	for i, raw := range raws {
		sub := base
		sub.NZB, sub.Filename = raw, headers[i].Filename
		// An upload that is a Metalink (GONZBD-225) is accepted here; for any other file this changes
		// nothing, and the SABnzbd API never sets it.
		sub.Kind = intake.KindAuto
		subs = append(subs, sub)
	}
	for _, u := range urls {
		sub := base
		sub.URL = u
		sub.Kind, sub.Checksum = urlKind, urlChecksum
		if urlKind == "" && intake.DetectKind(sub) == job.KindTorrent {
			sub.Kind = intake.SubmitTorrent // a magnet link or .torrent address sent here is meant as a torrent (GONZBD-228)
		}
		subs = append(subs, sub)
	}
	for _, raw := range remotes {
		var ref struct {
			SourceID string `json:"source_id"`
			Path     string `json:"path"`
		}
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&ref); err != nil || ref.SourceID == "" {
			writeFieldErr(w, "invalid remote", `a remote download is {"source_id": "...", "path": "..."}`, "remote")
			return
		}
		sub := base
		sub.Kind = intake.SubmitRemote
		sub.Remote = &intake.RemoteRef{SourceID: ref.SourceID, Path: ref.Path}
		subs = append(subs, sub)
	}
	for i, it := range items {
		sub := &subs[i]
		if it.Name != nil {
			sub.Name = *it.Name
		}
		if it.Category != nil {
			sub.Category = *it.Category
		}
		if it.Priority != nil {
			sub.Priority = it.Priority
		}
		if it.PostProcess != nil {
			sub.PostProcess = it.PostProcess
		}
		if it.Password != nil {
			sub.Password = *it.Password
		}
		if it.ForceDuplicate != nil {
			sub.AllowDuplicate = *it.ForceDuplicate
		}
		if it.OutputDir != nil {
			sub.OutputDir = it.OutputDir
		}
		if it.Kind != nil {
			sub.Kind = *it.Kind
		}
		if it.Checksum != nil {
			sub.Checksum = *it.Checksum
		}
		if it.Debrid != nil {
			sub.Debrid = *it.Debrid
		}
		if it.Files != nil {
			sub.Files = *it.Files
		}
		if it.Sequential != nil {
			sub.Sequential = *it.Sequential
		}
	}
	for _, sub := range subs {
		if !validName(sub.Name) {
			writeFieldErr(w, "invalid name", "a name is at most "+strconv.Itoa(maxNameLen)+" characters and has no control characters", "name")
			return
		}
		if c := strings.TrimSpace(sub.Category); !validCategory(c) {
			writeFieldErr(w, "invalid category", "a category name is at most 100 characters and has no slashes or control characters", "category")
			return
		}
		if sub.OutputDir != nil {
			// The same check as PATCH /jobs/{id}; the resolved value is what
			// the job stores (intake resolves it again, to the same result).
			dir, err := a.intake.CategoryDir(*sub.OutputDir)
			if err != nil {
				fieldErr(w, "output_dir", "invalid output_dir", err.Error())
				return
			}
			sub.OutputDir = &dir
		}
		if sub.Priority != nil && (*sub.Priority < -1 || *sub.Priority > 2) {
			writeFieldErr(w, "invalid priority", "priority must be an integer from -1 (low) to 2 (force)", "priority")
			return
		}
	}

	failSubmit := func(err error) {
		var dup *intake.ErrDuplicate
		var in *intake.InputError
		switch {
		case errors.Is(err, intake.ErrShuttingDown):
			w.Header().Set("Retry-After", "30")
			writeErr(w, http.StatusServiceUnavailable, "shutting down", "Gonzo is stopping and accepts no new jobs")
		case errors.As(err, &dup):
			writeJSON(w, http.StatusConflict, errorBody{Error: dup.Title(), Detail: dup.Error(), ExistingID: dup.ExistingID, By: dup.By, Reason: "duplicate"})
		case errors.As(err, &in) && in.Code != "":
			writeJSON(w, http.StatusUnprocessableEntity, errorBody{Error: in.Title, Detail: in.Detail, Reason: in.Code, Params: in.Params})
		case errors.As(err, &in) && in.Forbidden:
			writeErr(w, http.StatusForbidden, in.Title, in.Detail)
		case errors.As(err, &in):
			writeErr(w, http.StatusBadRequest, in.Title, in.Detail)
		default:
			a.fail(w, err)
		}
	}
	// An archive of several NZBs (GONZBD-186) is one submission per NZB from here on.
	subs, err = a.intake.ExpandArchives(r.Context(), subs)
	if err != nil {
		failSubmit(err)
		return
	}
	res, err := a.intake.SubmitReport(r.Context(), subs)
	if err != nil {
		failSubmit(err)
		return
	}
	subs = res.Subs
	refused := map[int]intake.Refusal{}
	for _, f := range res.Refused {
		refused[f.Index] = f
	}
	resp := submitResponse{IDs: []string{}, Jobs: []jobDTO{}, Items: make([]submitItem, len(res.Jobs))}
	for i, j := range res.Jobs {
		if f, ok := refused[i]; ok {
			// An NZB of an archive that duplicates a job is skipped; the others are added.
			resp.Items[i] = submitItem{Name: f.Name, Refused: true, Reason: f.Reason, ExistingID: f.ExistingID}
			continue
		}
		resp.IDs = append(resp.IDs, j.ID)
		resp.Jobs = append(resp.Jobs, toDTO(j))
		resp.Items[i] = submitItem{ID: j.ID, Name: j.Name, Category: j.Category, CategoryGuess: a.intake.GuessFor(r.Context(), guessName(subs[i], j.Name), nil)}
		if a.bus != nil {
			a.bus.Publish("jobs", j.ID, a.jobEvent(j))
		}
	}
	writeJSON(w, http.StatusCreated, resp)
}

// viaAPIKey reports whether the request was authenticated with a per-app key
// or a personal token instead of a signed-in session: another tool added it.
func viaAPIKey(r *http.Request) bool {
	_, ok := auth.CredentialFromContext(r.Context())
	return ok
}
