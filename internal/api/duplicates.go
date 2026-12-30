package api

import (
	"context"

	"github.com/piwi3910/gonzo/internal/job"
)

// duplicateDTO says that a job duplicates another one (GONZBD-181): how it was
// recognised, what was done and which job it duplicates.
type duplicateDTO struct {
	// Reason is "hash" (the same NZB), "info_hash" (the same torrent), "url" (the same
	// address), "name" (the same name and size) or "smart" (the same movie, episode or air date).
	Reason string `json:"reason"`
	// Detail is what matched, for display ("Some Show S02E05").
	Detail string `json:"detail,omitempty"`
	// Action is "allow", "pause", "fail" or "backup".
	Action string `json:"action"`
	// Backup is true while the job waits as a backup of the original.
	Backup bool `json:"backup"`
	// OriginalID and OriginalName name the job it duplicates; the job may be
	// gone from the history, the name stays.
	OriginalID   string `json:"original_id"`
	OriginalName string `json:"original_name"`
}

func toDuplicateDTO(d job.Dup) *duplicateDTO {
	return &duplicateDTO{Reason: d.Reason, Detail: d.Detail, Action: d.Action, Backup: d.Backup, OriginalID: d.OriginalID, OriginalName: d.OriginalName}
}

// duplicatesOf reads the duplicate records of the jobs, keyed by job id. A
// read error leaves the records out: they only annotate the jobs.
func (a *API) duplicatesOf(ctx context.Context, ids []string) map[string]job.Dup {
	if len(ids) == 0 {
		return nil
	}
	m, err := a.jobs.Duplicates(ctx, ids)
	if err != nil {
		a.log.Warn("api: reading duplicate records", "err", err)
		return nil
	}
	return m
}

// withDuplicate returns d with its duplicate record, when the job has one, and its facts.
func (a *API) withDuplicate(ctx context.Context, d queueJobDTO) queueJobDTO {
	if r, ok := a.duplicatesOf(ctx, []string{d.ID})[d.ID]; ok {
		d.Duplicate = toDuplicateDTO(r)
	}
	// The single row of the job's detail and of an action's answer carries its facts like a list row.
	rows := []queueJobDTO{d}
	a.fillQueueFacts(ctx, rows)
	d.Facts = rows[0].Facts
	return d
}
