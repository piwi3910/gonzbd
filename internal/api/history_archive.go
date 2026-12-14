package api

import (
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/audit"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/storage"
)

// archivedValues are the values of the archived filter of the history list,
// summary, export and bulk delete (GONZBD-189).
var archivedValues = []string{"false", "true", "all"}

// parseArchived reads the archived filter: "false" (the default) lists the
// jobs in the history, "true" only the archive, "all" both. It writes the 400
// itself and returns false on a bad value.
func parseArchived(w http.ResponseWriter, q url.Values) (job.ArchiveMode, bool) {
	switch strings.ToLower(strings.TrimSpace(q.Get("archived"))) {
	case "", "false", "0":
		return job.ArchiveHide, true
	case "true", "1":
		return job.ArchiveOnly, true
	case "all":
		return job.ArchiveAny, true
	}
	writeErr(w, http.StatusBadRequest, "invalid archived", "archived must be one of "+strings.Join(archivedValues, ", "))
	return job.ArchiveHide, false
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

// auditMarkedCompleted records, for every job a bulk mark_completed changed,
// an audit entry (which the Audit tab mirrors) and one activity entry. A mark
// by hand is not a download completion, so it fires no job.completed.
func (a *API) auditMarkedCompleted(r *http.Request, ids []string) {
	who, from := actor(r)
	for _, id := range ids {
		name := id
		if j, err := a.jobs.Get(r.Context(), id); err == nil {
			name = j.Name
		}
		if a.audit != nil {
			if err := a.audit.Append(r.Context(), audit.Entry{
				Actor: who, Action: "job.mark_completed", TargetType: "job", TargetID: id, Detail: name + " " + from,
			}); err != nil {
				a.log.Error("api: audit entry failed", "err", err)
			}
		}
	}
	if len(ids) > 0 {
		title := strconv.Itoa(len(ids)) + " failed jobs marked completed"
		if len(ids) == 1 {
			title = "A failed job was marked completed"
		}
		a.note(r, "job.marked_completed", "job", "info", title, "Marked by hand; the files were left where they are and no job.completed event was sent.")
	}
}
