package api

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/crossretry"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/stats"
	"github.com/piwi3910/gonzo/internal/storage"
)

func (a *API) historyRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/history/summary", a.historySummary)
	h("GET /api/v1/history/export.csv", a.historyExport)
	h("DELETE /api/v1/history", a.historyDelete)
}

// historyOutcomes are the values of the outcome filter. "repaired" is the
// completed jobs that needed PAR2 repair.
var historyOutcomes = []string{"completed", "failed", "cancelled", "repaired"}

type missingDTO struct {
	Server  string  `json:"server"`
	Missing int     `json:"missing"`
	Total   int     `json:"total"`
	Percent float64 `json:"percent"`
}

type failureDTO struct {
	// Stage is fetch, download, verify, repair, extract or publish.
	Stage  string `json:"stage"`
	Reason string `json:"reason"`
	// Code is a stable machine code: articles_missing, repair_insufficient,
	// password_required, no_space, fetch_failed, verify_failed, extract_failed,
	// publish_failed, interrupted or failed.
	Code string `json:"code"`
	// Detail is the precise reason: a stable code from the closed set in
	// docs/troubleshooting.md, its parameters and the English text.
	Detail          *reasonDTO   `json:"detail,omitempty"`
	ShortBlocks     int          `json:"short_blocks"`
	MissingByServer []missingDTO `json:"missing_by_server"`
}

type historyJobDTO struct {
	jobDTO
	Outcome            string      `json:"outcome"`
	DownloadSeconds    int64       `json:"download_seconds"`
	PostprocessSeconds int64       `json:"postprocess_seconds"`
	OutputPath         string      `json:"output_path"`
	Failure            *failureDTO `json:"failure"`
	ReportedTo         string      `json:"reported_to"`
	// Route is the route a torrent took and why (GONZBD-293); absent when there was no route decision.
	Route *routeDTO `json:"route,omitempty"`
	// Cost is what the job's bytes cost on servers with a block price; null
	// when none it used has one (GONZBD-152).
	Cost     *float64 `json:"cost"`
	Currency string   `json:"currency,omitempty"`
	// DownloadedBytes is how much of the job's data had arrived, never more
	// than Bytes: for a failed job when it stopped (from the segments recorded
	// as written, scaled by file size), for any other what its servers
	// delivered; 0 when that was not recorded. Kept lists the
	// files the failed job left in its incomplete folder, absent when there
	// are none (GONZBD-158).
	DownloadedBytes int64    `json:"downloaded_bytes"`
	Kept            *keptDTO `json:"kept,omitempty"`
	// Duplicate says the job duplicated another one (GONZBD-181); null when
	// it did not.
	Duplicate *duplicateDTO `json:"duplicate"`
	// Archived says the job is in the history archive; MarkedCompleted that the
	// user marked this failed job completed by hand (GONZBD-189).
	Archived        bool `json:"archived"`
	MarkedCompleted bool `json:"marked_completed"`
	// NotImported says the job's output folder is still in place after the configured time and
	// no app picked it up (GONZBD-261); false for every other job.
	NotImported bool `json:"not_imported"`
	// UploadedBytes and Ratio are what a torrent uploaded and its ratio when it stopped seeding
	// (GONZBD-323). Absent for other kinds, for a torrent that is still seeding or never seeded,
	// and for a seed that ended without them.
	UploadedBytes *int64   `json:"uploaded_bytes,omitempty"`
	Ratio         *float64 `json:"ratio,omitempty"`

	// Facts are the row's secondary line as data (GONZBD-310): codes with params, per protocol; an empty
	// array when the row has none.
	Facts []factDTO `json:"facts"`

	// RetryOf and RetriedAs link the job to the failed job it replaces and to the jobs added in place
	// of it (GONZBD-320); null and empty for a job outside a retry chain.
	RetryOf   *crossretry.Link  `json:"retry_of"`
	RetriedAs []crossretry.Link `json:"retried_as"`
}

func toHistoryDTO(j job.Job, d job.HistoryDetail) historyJobDTO {
	out := historyJobDTO{
		jobDTO: toDTO(j), Outcome: string(j.State), DownloadSeconds: d.DownloadSeconds,
		PostprocessSeconds: d.PostprocessSeconds, OutputPath: d.OutputPath, ReportedTo: d.ReportedTo,
		DownloadedBytes: min(d.DownloadedBytes, max(j.Bytes, 0)),
		Archived:        j.Archived, MarkedCompleted: j.MarkedCompleted, NotImported: d.NotImported,
	}
	out.Route = toRouteDTO(d.Route)
	if j.Kind == job.KindTorrent {
		out.UploadedBytes, out.Ratio = d.Uploaded, d.Ratio
	}
	if d.Repaired {
		out.Outcome = "repaired"
	}
	if f := d.Failure; f != nil {
		fd := &failureDTO{Stage: f.Stage, Reason: f.Reason, Code: f.Code, Detail: toReasonDTO(f.Precise), ShortBlocks: f.ShortBlocks, MissingByServer: []missingDTO{}}
		for _, m := range f.MissingByServer {
			p := 0.0
			if m.Total > 0 {
				p = float64(m.Missing) / float64(m.Total) * 100
			}
			fd.MissingByServer = append(fd.MissingByServer, missingDTO{Server: m.Server, Missing: m.Missing, Total: m.Total, Percent: p})
		}
		out.Failure = fd
	}
	return out
}

type historyListResponse struct {
	Total  int             `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
	Jobs   []historyJobDTO `json:"jobs"`
	// Owners are the owners of the jobs in the whole queue and history, for the owner filter
	// (GONZBD-241). Empty for an account of the user role.
	Owners []ownerDTO `json:"owners"`
	// Kinds are the protocols the filter by protocol offers (GONZBD-275).
	Kinds []job.Kind `json:"kinds"`
}

// parseHistoryFilter reads the filter shared by the list, summary and export:
// q, category, outcome (or its older name state), code, from, to and archived. It writes the
// 400 itself and returns false on a bad value.
func parseHistoryFilter(w http.ResponseWriter, q url.Values) (job.HistoryFilter, bool) {
	f := job.HistoryFilter{ListFilter: job.ListFilter{Search: q.Get("q"), Category: q.Get("category")}}
	var okOwner bool
	if f.Owner, okOwner = parseOwner(w, q); !okOwner {
		return f, false
	}
	v := q.Get("outcome")
	if v == "" {
		v = q.Get("state")
	}
	if !applyOutcomes(w, &f, strings.Split(v, ",")) {
		return f, false
	}
	if f.Kinds, okOwner = parseKinds(w, q); !okOwner {
		return f, false
	}
	var ok bool
	if f.Archived, ok = parseArchived(w, q); !ok {
		return f, false
	}
	switch v := q.Get("not_imported"); v {
	case "", "false":
	case "true":
		f.Unimported = true
	default:
		writeErr(w, http.StatusBadRequest, "invalid not_imported", "not_imported must be true or false")
		return f, false
	}
	if c := job.FailureCode(strings.TrimSpace(q.Get("code"))); c != "" {
		if !c.Valid() {
			codes := make([]string, len(job.FailureCodes))
			for i, k := range job.FailureCodes {
				codes[i] = string(k)
			}
			writeErr(w, http.StatusBadRequest, "invalid code", "code must be one of "+strings.Join(codes, ", "))
			return f, false
		}
		f.Code = c
	}
	for _, p := range []struct {
		name  string
		upper bool
		dst   *time.Time
	}{{"from", false, &f.From}, {"to", true, &f.To}} {
		if v := q.Get(p.name); v != "" {
			t, ok := parseBound(v, p.upper)
			if !ok {
				writeErr(w, http.StatusBadRequest, "invalid "+p.name, p.name+" must be an RFC 3339 time or a YYYY-MM-DD date")
				return f, false
			}
			*p.dst = t
		}
	}
	return f, true
}

func applyOutcomes(w http.ResponseWriter, f *job.HistoryFilter, outs []string) bool {
	var states []job.State
	repaired, completed := false, false
	for _, o := range outs {
		switch o = strings.TrimSpace(o); o {
		case "":
		case "completed":
			completed = true
			states = append(states, job.Completed)
		case "repaired":
			repaired = true
			states = append(states, job.Completed)
		case "failed", "cancelled":
			states = append(states, job.State(o))
		default:
			writeErr(w, http.StatusBadRequest, "invalid outcome", "outcome must be a comma separated list of "+strings.Join(historyOutcomes, ", "))
			return false
		}
	}
	slices.Sort(states)
	f.States = slices.Compact(states)
	// "repaired" alone narrows completed; next to "completed" it is redundant.
	f.Repaired = repaired && !completed
	if f.Repaired && len(f.States) > 1 {
		// repaired plus failed/cancelled cannot be one SQL filter; keep it simple.
		writeErr(w, http.StatusBadRequest, "invalid outcome", "repaired cannot be combined with failed or cancelled; use completed")
		return false
	}
	return true
}

// history lists terminal jobs; the archive is left out unless archived is true
// or all. Query: q (name substring), outcome
// (completed, failed, cancelled or repaired, comma separated; state is the
// older name), category, from and to (the finish time, RFC 3339 or
// YYYY-MM-DD), sort (finished, name, size or outcome; a leading "-" is
// descending; default -finished), limit and offset.
func (a *API) history(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f, ok := parseHistoryFilter(w, q)
	if !ok {
		return
	}
	if f.Sort = q.Get("sort"); f.Sort != "" && !slices.Contains(job.HistorySorts, f.Sort) {
		writeErr(w, http.StatusBadRequest, "invalid sort", "sort must be one of "+strings.Join(job.HistorySorts, ", "))
		return
	}
	if f.Limit, f.Offset, ok = paging(w, r); !ok {
		return
	}
	js, total, err := a.jobs.ListHistory(r.Context(), f)
	if err != nil {
		a.fail(w, err)
		return
	}
	rows, err := a.historyRows(r.Context(), js, true)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, historyListResponse{Total: total, Limit: f.Limit, Offset: f.Offset, Jobs: rows, Owners: a.ownerChoices(r.Context()), Kinds: a.protocolChoices(r.Context())})
}

// historyRows adds the detail fields to a page of jobs in a fixed number of
// queries, not one per row; with facts it adds the row facts too (the list does, the export does not).
func (a *API) historyRows(ctx context.Context, js []job.Job, facts bool) ([]historyJobDTO, error) {
	states := make(map[string]job.State, len(js))
	for _, j := range js {
		states[j.ID] = j.State
	}
	det, err := a.jobs.HistoryDetails(ctx, states)
	if err != nil {
		return nil, err
	}
	var costs map[string]stats.JobCost
	if a.stats != nil && len(js) > 0 {
		ids := make([]string, len(js))
		for i, j := range js {
			ids[i] = j.ID
		}
		if costs, err = a.stats.JobCosts(ctx, ids); err != nil {
			return nil, err
		}
	}
	rows := make([]historyJobDTO, len(js))
	allIDs := make([]string, len(js))
	for i, j := range js {
		allIDs[i] = j.ID
	}
	dups := a.duplicatesOf(ctx, allIDs)
	names := a.ownerNames(ctx)
	var links map[string]crossretry.Links
	if a.crossRetry != nil && len(allIDs) > 0 {
		if links, err = a.crossRetry.LinksFor(ctx, allIDs); err != nil {
			return nil, err
		}
	}
	for i, j := range js {
		rows[i] = toHistoryDTO(j, det[j.ID])
		rows[i].RetryOf, rows[i].RetriedAs = links[j.ID].Of, links[j.ID].As
		if rows[i].RetriedAs == nil {
			rows[i].RetriedAs = []crossretry.Link{}
		}
		rows[i].Owner = names[j.OwnerID]
		if j.MarkedCompleted && rows[i].OutputPath == "" {
			// Marked by hand without a published output: the job folder, as it is.
			rows[i].OutputPath = a.jobFolder(j.ID)
		}
		if d, ok := dups[j.ID]; ok {
			rows[i].Duplicate = toDuplicateDTO(d)
		}
		if c, ok := costs[j.ID]; ok {
			rows[i].Cost, rows[i].Currency = c.Cost, c.Currency
		}
	}
	a.fillKept(ctx, js, rows)
	if facts {
		a.fillHistoryFacts(ctx, js, rows, det)
	}
	return rows, nil
}

// ---- summary ----

type countsDTO struct {
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Cancelled int `json:"cancelled"`
}

type dailyDTO struct {
	Day       string `json:"day"`
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"`
}

type historySummaryDTO struct {
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Cancelled int `json:"cancelled"`
	Total     int `json:"total"`
	// Repaired is how many of the completed jobs needed PAR2 repair.
	Repaired int `json:"repaired"`
	// SuccessRate is completed / (completed + failed), in percent.
	SuccessRate float64 `json:"success_rate"`
	// Median seconds from the start of the download to done, over completed
	// jobs, with the download and post-processing parts.
	MedianDoneSeconds        int64 `json:"median_done_seconds"`
	MedianDownloadSeconds    int64 `json:"median_download_seconds"`
	MedianPostprocessSeconds int64 `json:"median_postprocess_seconds"`
	BytesDelivered           int64 `json:"bytes_delivered"`
	// BytesPerDay is bytes_delivered over the days of from..to; 0 without both.
	BytesPerDay int64 `json:"bytes_per_day"`
	// Previous holds the counts of the equally long period before from; null
	// unless both from and to are given.
	Previous *countsDTO `json:"previous"`
	// Daily has one entry per UTC day with finished jobs, oldest first, at
	// most the newest 90.
	Daily []dailyDTO `json:"daily"`
}

// historySummaryCache keeps recent summaries, valid while the history
// version (see job.Repo.HistoryVersion) is unchanged.
type historySummaryCache struct {
	mu      sync.Mutex
	version string
	m       map[string]historySummaryDTO
}

const maxSummaryEntries = 32

func (c *historySummaryCache) get(version, key string) (historySummaryDTO, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.version != version {
		return historySummaryDTO{}, false
	}
	v, ok := c.m[key]
	return v, ok
}

func (c *historySummaryCache) put(version, key string, v historySummaryDTO) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.version != version || c.m == nil || len(c.m) >= maxSummaryEntries {
		c.version, c.m = version, map[string]historySummaryDTO{}
	}
	c.m[key] = v
}

// historySummary serves GET /api/v1/history/summary?from&to (also q and
// category): the numbers behind the history screen's summary strip.
func (a *API) historySummary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	q.Del("outcome")
	q.Del("state")
	f, ok := parseHistoryFilter(w, q)
	if !ok {
		return
	}
	ctx := r.Context()
	version, err := a.jobs.HistoryVersion(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	ownerKey := "-"
	if f.Owner != nil {
		ownerKey = strconv.FormatInt(*f.Owner, 10)
	}
	key := strings.Join([]string{f.Search, f.Category, f.From.Format(time.RFC3339Nano), f.To.Format(time.RFC3339Nano), strconv.Itoa(int(f.Archived)), ownerKey}, "\x00")
	if v, ok := a.hsum.get(version, key); ok {
		writeJSON(w, http.StatusOK, v)
		return
	}
	s, err := a.jobs.Summary(ctx, f)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := historySummaryDTO{
		Completed: s.Completed, Failed: s.Failed, Cancelled: s.Cancelled, Total: s.Completed + s.Failed + s.Cancelled,
		Repaired: s.Repaired, SuccessRate: s.SuccessRate, MedianDoneSeconds: s.MedianDoneSeconds,
		MedianDownloadSeconds: s.MedianDownloadSeconds, MedianPostprocessSeconds: s.MedianPostprocessSeconds,
		BytesDelivered: s.BytesDelivered, Daily: make([]dailyDTO, len(s.Daily)),
	}
	for i, d := range s.Daily {
		out.Daily[i] = dailyDTO(d)
	}
	if !f.From.IsZero() && !f.To.IsZero() && f.To.After(f.From) {
		span := f.To.Sub(f.From)
		if days := int64(span.Hours() / 24); days > 0 {
			out.BytesPerDay = s.BytesDelivered / days
		}
		pf := f
		pf.From, pf.To = f.From.Add(-span), f.From
		p, err := a.jobs.Summary(ctx, pf)
		if err != nil {
			a.fail(w, err)
			return
		}
		out.Previous = &countsDTO{Completed: p.Completed, Failed: p.Failed, Cancelled: p.Cancelled}
	}
	a.hsum.put(version, key, out)
	writeJSON(w, http.StatusOK, out)
}

// ---- bulk delete ----

type historyDeleteRequest struct {
	// IDs removes these jobs. Filter removes every job it matches. Exactly one
	// of the two is needed; an empty filter is refused.
	IDs    []string             `json:"ids"`
	Filter *historyDeleteFilter `json:"filter"`
	// DeleteFiles also removes each job's published output and its folder in
	// the incomplete directory, never anything else. Default false.
	DeleteFiles bool `json:"delete_files"`
}

type historyDeleteFilter struct {
	Q        string `json:"q"`
	Outcome  string `json:"outcome"`
	Category string `json:"category"`
	From     string `json:"from"`
	To       string `json:"to"`
	// Archived is false (default), true or all, as in the list (GONZBD-189).
	Archived string `json:"archived"`
	// Kind keeps the jobs of these source kinds, as in the list (GONZBD-275).
	Kind []string `json:"kind"`
}

func (f *historyDeleteFilter) empty() bool {
	return f.Q == "" && f.Outcome == "" && f.Category == "" && f.From == "" && f.To == "" && f.Archived == "" && len(f.Kind) == 0
}

type historyDeleteFailure struct {
	ID    string `json:"id"`
	Error string `json:"error"`
}

type historyDeleteResponse struct {
	Deleted      int                    `json:"deleted"`
	FilesRemoved int                    `json:"files_removed"`
	Failed       []historyDeleteFailure `json:"failed"`
}

// historyDelete serves DELETE /api/v1/history. Rows whose files could not be
// removed stay, so the request can be repeated; they are listed in failed.
func (a *API) historyDelete(w http.ResponseWriter, r *http.Request) {
	var body historyDeleteRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	var f job.HistoryFilter
	ids := make([]string, 0, len(body.IDs))
	for _, id := range body.IDs {
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	switch {
	case len(ids) > 0 && body.Filter != nil, len(ids) == 0 && body.Filter == nil:
		writeErr(w, http.StatusBadRequest, "invalid request", "send either ids or a filter")
		return
	case len(ids) > 0:
	default:
		fl := body.Filter
		if fl.empty() {
			writeErr(w, http.StatusBadRequest, "invalid filter", "a filter needs at least one field; to remove everything list the outcomes")
			return
		}
		var ok bool
		f, ok = parseHistoryFilter(w, url.Values{"q": {fl.Q}, "outcome": {fl.Outcome}, "category": {fl.Category}, "from": {fl.From}, "to": {fl.To}, "archived": {fl.Archived}, "kind": fl.Kind})
		if !ok {
			return
		}
	}
	ctx := r.Context()
	targets, err := a.jobs.HistoryTargets(ctx, f, ids)
	if err != nil {
		a.fail(w, err)
		return
	}
	resp := historyDeleteResponse{Failed: []historyDeleteFailure{}}
	remove := make([]string, 0, len(targets))
	var roots []string
	if body.DeleteFiles {
		roots = a.outputRoots(ctx)
	}
	for _, t := range targets {
		if body.DeleteFiles {
			n, err := a.removeJobFiles(roots, t)
			if err != nil {
				a.log.Warn("api: removing a history job's files", "job", t.ID, "err", err)
				resp.Failed = append(resp.Failed, historyDeleteFailure{ID: t.ID, Error: err.Error()})
				continue
			}
			resp.FilesRemoved += n
		}
		remove = append(remove, t.ID)
	}
	if resp.Deleted, err = a.jobs.DeleteHistory(ctx, remove); err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// outputRoots are the directories published output may be removed from: the
// completed folder and every category folder.
func (a *API) outputRoots(ctx context.Context) []string {
	roots := []string{a.complete()}
	if cats := a.intake.Categories(); cats != nil {
		if list, err := cats.List(ctx); err == nil {
			for _, c := range list {
				switch {
				case c.Dir == "":
				case filepath.IsAbs(c.Dir):
					roots = append(roots, c.Dir)
				case a.complete() != "":
					roots = append(roots, filepath.Join(a.complete(), c.Dir))
				}
			}
		}
	}
	return roots
}

// removeJobFiles deletes what the job owns: its published output (inside a
// root) and its incomplete folder. It returns how many of the two existed
// and went.
func (a *API) removeJobFiles(roots []string, t job.HistoryTarget) (int, error) {
	n := 0
	if t.OutputPath != "" {
		if a.complete() == "" {
			return 0, errors.New("no completed folder is configured, so published output is not removed")
		}
		if _, err := os.Lstat(t.OutputPath); err == nil {
			n++
		}
		if len(t.OutputFiles) > 0 {
			// A sorted job shares its folder with other jobs (GONZBD-191): only its own files go.
			if err := storage.RemoveOutputFiles(roots, t.OutputPath, t.OutputFiles); err != nil {
				return 0, err
			}
		} else if err := storage.RemoveOutput(roots, t.OutputPath); err != nil {
			return 0, err
		}
	}
	for _, root := range a.incompleteRoots() {
		if p, err := storage.JobDir(root, t.ID); err == nil {
			if _, err := os.Lstat(p); err == nil {
				n++
			}
		}
		if err := storage.RemoveJobDir(root, t.ID); err != nil {
			return 0, err
		}
	}
	return n, nil
}

// ---- export ----

// csvCell makes a value safe for spreadsheets: a cell that starts with a
// character a spreadsheet reads as a formula gets a leading quote.
func csvCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

const exportPage = 500

// historyExport streams GET /api/v1/history/export.csv with the filters of
// the list (q, outcome, category, from, to, sort), every match, one page at a
// time so memory stays bounded.
func (a *API) historyExport(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f, ok := parseHistoryFilter(w, q)
	if !ok {
		return
	}
	if f.Sort = q.Get("sort"); f.Sort != "" && !slices.Contains(job.HistorySorts, f.Sort) {
		writeErr(w, http.StatusBadRequest, "invalid sort", "sort must be one of "+strings.Join(job.HistorySorts, ", "))
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="gonzo-history.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "name", "category", "outcome", "size_bytes", "finished_at", "download_seconds",
		"postprocess_seconds", "output_path", "failure_stage", "failure_code", "failure_reason", "reported_to"})
	flush := func() {
		cw.Flush()
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
	}
	ctx := r.Context()
	for f.Offset = 0; ; f.Offset += exportPage {
		f.Limit = exportPage
		js, _, err := a.jobs.ListHistory(ctx, f)
		if err != nil {
			a.log.Error("api: history export", "err", err)
			return // the status is already sent; a short file is the signal
		}
		rows, err := a.historyRows(ctx, js, false)
		if err != nil {
			a.log.Error("api: history export", "err", err)
			return
		}
		for _, h := range rows {
			rec := []string{h.ID, h.Name, h.Category, h.Outcome, strconv.FormatInt(h.Bytes, 10),
				h.UpdatedAt.UTC().Format(time.RFC3339), strconv.FormatInt(h.DownloadSeconds, 10),
				strconv.FormatInt(h.PostprocessSeconds, 10), h.OutputPath, "", "", "", h.ReportedTo}
			if h.Failure != nil {
				rec[9], rec[10], rec[11] = h.Failure.Stage, h.Failure.Code, h.Failure.Reason
			}
			for i := range rec {
				rec[i] = csvCell(rec[i])
			}
			_ = cw.Write(rec)
		}
		flush()
		if len(js) < exportPage || ctx.Err() != nil {
			return
		}
	}
}
