package sabapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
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
	default:
		writeErr(w, "not implemented")
	}
}

func (a *API) historyList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start, limit := atoi(r.FormValue("start"), 0), atoi(r.FormValue("limit"), 0)
	states := historyStates
	if v := r.FormValue("failed_only"); v == "1" || strings.EqualFold(v, "true") {
		states = []job.State{job.Failed}
	}
	js, total, err := a.listJobs(ctx, states, r.FormValue("category"), r.FormValue("search"), true, start, limit)
	if err != nil {
		a.fail(w, err)
		return
	}
	paused, err := a.globalPaused(ctx)
	if err != nil {
		a.fail(w, err)
		return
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
			s.FailMessage = j.Explanation
		}
		if j.State == job.Completed {
			// storage is the published output; empty until a job has one.
			out, err := a.o.History.OutputPath(ctx, j.ID)
			if err != nil {
				a.fail(w, err)
				return
			}
			s.Storage, s.Path = out, out
		}
		s.DownloadTime, s.PostprocTime = a.durations(ctx, j.ID)
		slots = append(slots, s)
	}
	writeJSON(w, reply{"history": reply{
		"paused": paused, "noofslots": total, "ppslots": 0,
		"day_size": humanSize(totalBytes), "week_size": humanSize(totalBytes),
		"month_size": humanSize(totalBytes), "total_size": humanSize(totalBytes),
		"last_history_update": 0, "version": a.o.Version,
		"slots": slots,
	}})
}

// durations returns the seconds a job spent downloading and in the stages
// after it, from its recorded transitions.
func (a *API) durations(ctx context.Context, id string) (download, post int64) {
	hs, err := a.o.Jobs.History(ctx, id)
	if err != nil {
		return 0, 0
	}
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

// historyDelete serves mode=history&name=delete. value is a comma separated
// list of ids, "all" (every finished job) or "failed". Without del_files only
// the history rows go. With del_files=1 the job's published output and its
// incomplete directory are deleted first, and only those of this job. There
// is no archive: archive=1 removes the rows as well.
func (a *API) historyDelete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	delFiles := r.FormValue("del_files") == "1"
	value := strings.TrimSpace(r.FormValue("value"))
	var ids []string
	switch strings.ToLower(value) {
	case "all", "failed":
		states := []job.State{job.Completed, job.Failed, job.Cancelled}
		if strings.EqualFold(value, "failed") {
			states = []job.State{job.Failed}
		}
		js, _, err := a.listJobs(ctx, states, r.FormValue("category"), r.FormValue("search"), true, 0, 0)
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
	for _, id := range ids {
		if err := a.deleteFromHistory(ctx, id, delFiles); err != nil {
			a.fail(w, err)
			return
		}
	}
	ok(w)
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
		if err := a.removeOutput(ctx, out); err != nil {
			return err
		}
	}
	if a.o.IncompleteDir != "" {
		if err := storage.RemoveJobDir(a.o.IncompleteDir, id); err != nil {
			return fmt.Errorf("remove incomplete files: %w", err)
		}
	}
	return nil
}

func (a *API) removeOutput(ctx context.Context, out string) error {
	roots := []string{a.o.CompleteDir}
	if cats, err := a.o.Categories.List(ctx); err == nil {
		for _, c := range cats {
			switch {
			case c.Dir == "":
			case filepath.IsAbs(c.Dir):
				roots = append(roots, c.Dir)
			case a.o.CompleteDir != "":
				roots = append(roots, filepath.Join(a.o.CompleteDir, c.Dir))
			}
		}
	}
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
