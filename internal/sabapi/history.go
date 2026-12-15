package sabapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/storage"
)

type historySlot struct {
	ActionLine   string `json:"action_line"`
	ShowDetails  string `json:"show_details"`
	Script       string `json:"script"`
	Completed    int64  `json:"completed"`
	TimeAdded    int64  `json:"time_added"`
	FailMessage  string `json:"fail_message"`
	URL          string `json:"url"`
	Bytes        int64  `json:"bytes"`
	PP           string `json:"pp"`
	Retry        int    `json:"retry"`
	Category     string `json:"category"`
	NzbName      string `json:"nzb_name"`
	DownloadTime int64  `json:"download_time"`
	Storage      string `json:"storage"`
	Status       string `json:"status"`
	PostprocTime int64  `json:"postproc_time"`
	Name         string `json:"name"`
	Size         string `json:"size"`
	Path         string `json:"path"`
	Archive      bool   `json:"archive"`
	NzoID        string `json:"nzo_id"`
}

func (a *API) history(w http.ResponseWriter, r *http.Request) {
	switch strings.ToLower(r.FormValue("name")) {
	case "":
		a.historyList(w, r)
	case "delete":
		a.historyDelete(w, r)
	case "mark_as_completed":
		a.historyMarkCompleted(w, r)
	default:
		writeErr(w, "not implemented")
	}
}

func (a *API) historyList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	paused, err := a.globalPaused(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	in, err := a.integration(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	pg, err := a.historyPage(ctx, r, in)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, reply{"history": reply{
		"paused": paused, "noofslots": pg.total, "ppslots": 0,
		"day_size": pg.size, "week_size": pg.size,
		"month_size": pg.size, "total_size": pg.size,
		"last_history_update": 0, "version": a.o.Version,
		"slots": pg.slots,
	}})
}

// historyPage is the part of a history answer that only changes when a job
// does: the slots, already encoded, and the totals.
type historyPage struct {
	total int
	size  string
	slots json.RawMessage
}

// versioned is implemented by a History that can name a fingerprint of the
// finished jobs: it changes whenever a job is added, removed or moves to
// another state. StoreHistory does; without it nothing is cached.
type versioned interface {
	Version(ctx context.Context) (string, error)
}

// pageCache keeps the encoded history pages built for one fingerprint. A
// poller asking the same question every 100 ms then costs one cheap
// fingerprint query instead of a scan of every finished job.
type pageCache struct {
	mu      sync.Mutex
	version string
	pages   map[string]historyPage
}

const maxCachedPages = 16

func (a *API) historyPage(ctx context.Context, r *http.Request, in settings.Integration) (historyPage, error) {
	v, ok := a.o.History.(versioned)
	if _, limited := ownOnly(ctx); !ok || limited {
		// A key limited to its own jobs gets its own page; the cache is shared.
		return a.buildHistoryPage(ctx, r, in)
	}
	ver, err := v.Version(ctx) // read before the page, so a racing change only makes the entry stale-early
	if err != nil {
		return historyPage{}, err
	}
	key := strings.Join([]string{
		r.FormValue("start"), r.FormValue("limit"), r.FormValue("failed_only"),
		r.FormValue("category"), r.FormValue("search"), fingerprint(in), r.FormValue("archive"),
	}, "\x00")
	a.pages.mu.Lock()
	if a.pages.version == ver {
		if pg, hit := a.pages.pages[key]; hit {
			a.pages.mu.Unlock()
			return pg, nil
		}
	}
	a.pages.mu.Unlock()
	pg, err := a.buildHistoryPage(ctx, r, in)
	if err != nil {
		return pg, err
	}
	a.pages.mu.Lock()
	if a.pages.version != ver || a.pages.pages == nil || len(a.pages.pages) >= maxCachedPages {
		a.pages.version, a.pages.pages = ver, map[string]historyPage{}
	}
	a.pages.pages[key] = pg
	a.pages.mu.Unlock()
	return pg, nil
}

func (a *API) buildHistoryPage(ctx context.Context, r *http.Request, in settings.Integration) (historyPage, error) {
	start, limit := atoi(r.FormValue("start"), 0), atoi(r.FormValue("limit"), 0)
	states := historyStates
	if v := r.FormValue("failed_only"); v == "1" || strings.EqualFold(v, "true") {
		states = []job.State{job.Failed}
	}
	if !in.ReportFailures {
		// Failed jobs stay out of what the clients see, so they do not search
		// for another release (GONZBD-155).
		states = withoutFailed(states)
	}
	if len(states) == 0 {
		return historyPage{size: humanSize(0), slots: json.RawMessage("[]")}, nil
	}
	// The archive is left out unless archive=1 asks for it, and then it is all
	// the page holds (SABnzbd 4.x, GONZBD-189).
	arch := job.ArchiveHide
	if atoi(r.FormValue("archive"), 0) != 0 { // bool(int_conv(kwargs.get("archive")))
		arch = job.ArchiveOnly
	}
	js, total, err := a.listJobsIn(ctx, states, r.FormValue("category"), r.FormValue("search"), true, arch, start, limit)
	if err != nil {
		return historyPage{}, err
	}
	ids := make([]string, len(js))
	for i, j := range js {
		ids[i] = j.ID
	}
	look, err := a.historyLookup(ctx, ids)
	if err != nil {
		return historyPage{}, err
	}
	slots := make([]historySlot, 0, len(js))
	var totalBytes int64
	for _, j := range js {
		s := historySlot{
			ActionLine: "", ShowDetails: "True", Script: "None",
			Completed: j.UpdatedAt.Unix(), TimeAdded: j.CreatedAt.Unix(),
			Bytes: j.Bytes, PP: "D", Category: categoryName(j.Category),
			NzbName: j.Name + ".nzb", Status: HistoryStatus(j.State), Name: j.Name,
			Size: humanSize(j.Bytes), NzoID: nzoID(j.ID),
		}
		totalBytes += j.Bytes
		if j.State == job.Failed {
			s.FailMessage = failMessage(j)
		}
		s.Archive = j.Archived
		if j.State == job.Completed {
			// storage is the published output; empty until a job has one.
			out, err := look.output(ctx, j.ID)
			if err != nil {
				return historyPage{}, err
			}
			if out == "" && j.MarkedCompleted {
				// Marked by hand without a published output: the job folder as it is.
				out = a.jobFolder(j.ID)
			}
			out = settings.MapPath(in.Mappings, out)
			s.Storage, s.Path = out, out
		}
		s.DownloadTime, s.PostprocTime = look.durations(ctx, j.ID)
		slots = append(slots, s)
	}
	enc, err := json.Marshal(slots)
	if err != nil {
		return historyPage{}, err
	}
	return historyPage{total: total, size: humanSize(totalBytes), slots: enc}, nil
}

// batchHistory and batchOutputs are what Jobs and History implement when
// they can answer for many jobs in one query (job.Repo and StoreHistory do).
// Without them the listing falls back to one query per job.
type (
	batchHistory interface {
		HistoryBatch(ctx context.Context, ids []string) (map[string][]job.Transition, error)
	}
	batchOutputs interface {
		OutputPaths(ctx context.Context, ids []string) (map[string]string, error)
	}
)

// lookup holds the per-job details of one history page, fetched in bulk.
type lookup struct {
	a     *API
	trans map[string][]job.Transition // nil: per-job queries
	paths map[string]string           // nil: per-job queries
}

func (a *API) historyLookup(ctx context.Context, ids []string) (lookup, error) {
	l := lookup{a: a}
	if b, ok := a.o.Jobs.(batchHistory); ok {
		t, err := b.HistoryBatch(ctx, ids)
		if err != nil {
			return l, err
		}
		l.trans = t
	}
	if b, ok := a.o.History.(batchOutputs); ok {
		p, err := b.OutputPaths(ctx, ids)
		if err != nil {
			return l, err
		}
		l.paths = p
	}
	return l, nil
}

func (l lookup) output(ctx context.Context, id string) (string, error) {
	if l.paths != nil {
		return l.paths[id], nil
	}
	return l.a.o.History.OutputPath(ctx, id)
}

func (l lookup) durations(ctx context.Context, id string) (download, post int64) {
	if l.trans != nil {
		return sumDurations(l.trans[id])
	}
	hs, err := l.a.o.Jobs.History(ctx, id)
	if err != nil {
		return 0, 0
	}
	return sumDurations(hs)
}

// sumDurations returns the seconds a job spent downloading and in the stages
// after it, from its recorded transitions.
func sumDurations(hs []job.Transition) (download, post int64) {
	for i, h := range hs {
		if i+1 >= len(hs) {
			break
		}
		d := int64(hs[i+1].At.Sub(h.At).Seconds())
		switch h.To {
		case job.Downloading:
			download += d
		case job.Verifying, job.Repairing, job.Extracting, job.Finalizing:
			post += d
		}
	}
	return download, post
}

// keepDeleted reports whether a delete archives (SABnzbd's disable_archive
// off, the default); without the setting it does.
func (a *API) keepDeleted(ctx context.Context) bool {
	s, ok := a.o.Settings.(interface {
		HistoryKeepDeleted(ctx context.Context) (bool, error)
	})
	if !ok {
		return true
	}
	v, err := s.HistoryKeepDeleted(ctx)
	return err != nil || v
}

// jobFolder is the job's folder in the incomplete directory, "" when it has
// none on disk.
func (a *API) jobFolder(id string) string {
	for _, root := range a.incompleteRoots() {
		if p, err := storage.JobDir(root, id); err == nil {
			if fi, err := os.Stat(p); err == nil && fi.IsDir() {
				return p
			}
		}
	}
	return ""
}

// bulker is what job.Repo offers for changing many jobs at once.
type bulker interface {
	Bulk(ctx context.Context, ids []string, op job.BulkOp) ([]job.BulkResult, error)
}

// historyMarkCompleted serves mode=history&name=mark_as_completed&value=ids:
// failed jobs become completed (SABnzbd 4.x). Jobs in another state are left
// as they are. It changes only the job's state: its files stay where they
// are, and no completion event fires, since nothing finished downloading.
func (a *API) historyMarkCompleted(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	b, can := a.o.Jobs.(bulker)
	if !can {
		writeErr(w, "not implemented")
		return
	}
	var ids []string
	for _, id := range splitIDs(strings.TrimSpace(r.FormValue("value"))) {
		ids = append(ids, jobID(id))
	}
	ids, err := a.ownedIDs(ctx, ids)
	if err != nil {
		a.fail(w, err)
		return
	}
	if len(ids) > 0 {
		if _, err := b.Bulk(ctx, ids, job.BulkOp{Action: job.BulkMarkCompleted}); err != nil {
			a.fail(w, err)
			return
		}
	}
	ok(w)
}

// historyDelete serves mode=history&name=delete. value is a comma separated
// list of ids, "all" (every finished job) or "failed". Without del_files only
// the history rows go. With del_files=1 the job's published output and its
// incomplete directory are deleted first, and only those of this job. As in
// SABnzbd 4.x (GONZBD-189) a delete archives the finished jobs unless
// archive=0 asks for a permanent delete; "all" and "failed" with archive=0
// remove the rows, archived ones too.
func (a *API) historyDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	delFiles := r.FormValue("del_files") == "1"
	// SABnzbd archives on delete unless archive=0 asks for a permanent delete.
	// cfg.disable_archive() makes every delete permanent (api.py:547).
	archive := r.FormValue("archive") != "0" && a.keepDeleted(ctx)
	value := strings.TrimSpace(r.FormValue("value"))
	var ids []string
	switch strings.ToLower(value) {
	case "all", "failed":
		states := []job.State{job.Completed, job.Failed, job.Cancelled}
		if strings.EqualFold(value, "failed") {
			states = []job.State{job.Failed}
		}
		arch := job.ArchiveAny
		if archive {
			arch = job.ArchiveHide // archive_with_status only moves what is not archived yet
		}
		js, _, err := a.listJobsIn(ctx, states, r.FormValue("category"), r.FormValue("search"), true, arch, 0, 0)
		if err != nil {
			a.fail(w, err)
			return
		}
		for _, j := range js {
			ids = append(ids, j.ID)
		}
	default:
		for _, id := range splitIDs(value) {
			ids = append(ids, jobID(id))
		}
	}
	ids, err := a.ownedIDs(ctx, ids)
	if err != nil {
		a.fail(w, err)
		return
	}
	if archive {
		ids, err = a.archiveIDs(ctx, ids, delFiles)
		if err != nil {
			a.fail(w, err)
			return
		}
	}
	for _, id := range ids {
		if err := a.deleteFromHistory(ctx, id, delFiles); err != nil {
			a.fail(w, err)
			return
		}
	}
	ok(w)
}

// archiveIDs moves the finished jobs among ids into the archive, as
// SABnzbd's delete does unless archive=0 (a job already there stays there), and
// returns the ids the delete still has to remove for good: jobs that are still
// post-processing, which SABnzbd always deletes permanently. With del_files
// the archived job's incomplete folder goes, as in SABnzbd. Without the repo's
// bulk change nothing is archived and every job is deleted.
func (a *API) archiveIDs(ctx context.Context, ids []string, delFiles bool) ([]string, error) {
	b, can := a.o.Jobs.(bulker)
	if !can {
		return ids, nil
	}
	var rest, move []string
	for _, id := range ids {
		j, err := a.o.Jobs.Get(ctx, id)
		switch {
		case errors.Is(err, job.ErrNotFound):
		case err != nil:
			return nil, err
		case !terminal(j.State):
			rest = append(rest, id)
		case !j.Archived:
			move = append(move, id)
		}
	}
	if len(move) > 0 {
		if _, err := b.Bulk(ctx, move, job.BulkOp{Action: job.BulkArchive}); err != nil {
			return nil, err
		}
		if delFiles {
			for _, id := range move {
				for _, root := range a.incompleteRoots() {
					if err := storage.RemoveJobDir(root, id); err != nil {
						return nil, fmt.Errorf("remove incomplete files: %w", err)
					}
				}
			}
		}
	}
	return rest, nil
}

func (a *API) deleteFromHistory(ctx context.Context, id string, delFiles bool) error {
	j, err := a.o.Jobs.Get(ctx, id)
	if errors.Is(err, job.ErrNotFound) {
		return nil // already gone
	}
	if err != nil {
		return err
	}
	if inQueue(j.State) {
		return nil // history delete does not touch queued jobs
	}
	if !terminal(j.State) {
		// Still post-processing (SABnzbd lists these in history): stop it.
		if err := a.cancel(ctx, id, delFiles); err != nil {
			return err
		}
	}
	if delFiles {
		if err := a.removeFiles(ctx, id); err != nil {
			return err
		}
	}
	return a.o.History.Delete(ctx, id)
}

// errUnsafeOutput means a recorded output path is not inside a directory
// gonzbd manages; it is never deleted.
var errUnsafeOutput = errors.New("sabapi: refusing to delete a path outside the completed folders")

// removeFiles deletes the files of one job: its published output (when it is
// inside the completed folder or a category folder) and its incomplete
// directory. Nothing else is touched.
func (a *API) removeFiles(ctx context.Context, id string) error {
	out, err := a.o.History.OutputPath(ctx, id)
	if err != nil {
		return err
	}
	if out != "" {
		if files := a.sharedOutputFiles(ctx, id); len(files) > 0 {
			// A sorted job shares its folder with other jobs (GONZBD-191): only its own files go.
			if !filepath.IsAbs(out) {
				return fmt.Errorf("%w: %s", errUnsafeOutput, out)
			}
			if err := storage.RemoveOutputFiles(a.outputRoots(ctx), out, files); err != nil {
				return err
			}
		} else if err := a.removeOutput(ctx, out); err != nil {
			return err
		}
	}
	for _, root := range a.incompleteRoots() {
		if err := storage.RemoveJobDir(root, id); err != nil {
			return fmt.Errorf("remove incomplete files: %w", err)
		}
	}
	return nil
}

// sharedOutputFiles lists the files a sorted job placed in a folder it shares, nil for any
// other job (see job.Repo.OutputFiles).
func (a *API) sharedOutputFiles(ctx context.Context, id string) []string {
	if h, ok := a.o.History.(interface {
		OutputFiles(ctx context.Context, id string) ([]string, error)
	}); ok {
		files, _ := h.OutputFiles(ctx, id)
		return files
	}
	return nil
}

// outputRoots are the folders published output may lie in: the completed folder and the
// category folders.
func (a *API) outputRoots(ctx context.Context) []string {
	roots := []string{a.complete()}
	if cats, err := a.o.Categories.List(ctx); err == nil {
		for _, c := range cats {
			switch {
			case c.Dir == "":
			case filepath.IsAbs(c.Dir):
				roots = append(roots, c.Dir)
			case a.complete() != "":
				roots = append(roots, filepath.Join(a.complete(), c.Dir))
			}
		}
	}
	return roots
}

func (a *API) removeOutput(ctx context.Context, out string) error {
	roots := a.outputRoots(ctx)
	if !filepath.IsAbs(out) {
		return fmt.Errorf("%w: %s", errUnsafeOutput, out)
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(filepath.Clean(out)))
	if errors.Is(err, os.ErrNotExist) {
		return nil // already gone
	}
	if err != nil {
		return err
	}
	target := filepath.Join(parent, filepath.Base(out))
	inside := false
	for _, root := range roots {
		if root == "" {
			continue
		}
		rr, err := filepath.EvalSymlinks(root)
		if err != nil {
			continue
		}
		if rel, err := filepath.Rel(rr, target); err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			inside = true
			break
		}
	}
	if !inside {
		return fmt.Errorf("%w: %s", errUnsafeOutput, out)
	}
	fi, err := os.Lstat(target)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		// Remove the link itself, never what it points to.
		return os.Remove(target)
	}
	return os.RemoveAll(target)
}

// withoutFailed returns states without job.Failed.
func withoutFailed(states []job.State) []job.State {
	out := make([]job.State, 0, len(states))
	for _, s := range states {
		if s != job.Failed {
			out = append(out, s)
		}
	}
	return out
}

// failMessage is the fail_message of a failed job's history slot: SABnzbd's
// wording for the reason with the stable reason code in brackets, for example
// "Unpacking failed, archive requires a password [unpack.password_missing]"
// (GONZBD-206, docs/troubleshooting.md). The disk-full reasons send SABnzbd's
// exact phrase without a code: Sonarr and Radarr compare that one message for
// equality and show it as a warning instead of a failed download. A job with
// no recorded reason keeps its explanation.
func failMessage(j job.Job) string {
	if j.Reason.Zero() {
		return j.Explanation
	}
	return j.Reason.SabMessage()
}
