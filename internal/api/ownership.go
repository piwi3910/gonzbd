package api

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/piwi3910/gonzbd/internal/events"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
)

// Who owns what (GONZBD-241, GONZBD-ADR-20). The ownership filter itself is in the job store
// (package job): a request whose context carries a scoped actor sees only the jobs that actor
// owns. This file holds the parts of it that belong to the API:
//
//   - ownedJob, which puts the same check in front of every route of one job, so that a job of
//     another owner answers 404 on every sub-route (servers, articles, logs, files, stream links)
//     without each handler having to remember it;
//   - the owner filter an admin gives the queue and the history (?owner=);
//   - the names of owners the lists show;
//   - the view of the event stream, which tells a scoped actor about its own jobs only.
//
// TestNoOwnershipLeak enumerates every registered route so that a route added later has to be
// classified.

// ownedJob wraps the handler of a route that has the job id in its path.
func (a *API) ownedJob(f http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, scoped := owner.Scope(r.Context()); scoped {
			if id := r.PathValue("id"); id != "" && !a.jobs.Visible(r.Context(), id) {
				writeErr(w, http.StatusNotFound, "job not found", "")
				return
			}
		}
		f(w, r)
	}
}

// isJobRoute says the pattern is a route of one job: /api/v1/jobs/{id} and below it.
func isJobRoute(pattern string) bool {
	_, p, ok := strings.Cut(pattern, " ")
	if !ok {
		p = pattern
	}
	return strings.HasPrefix(p, "/api/v1/jobs/{id}")
}

// parseOwner reads the owner filter of a list: "system" for the jobs no person added, or the id of
// a user. It writes the 400 itself and returns false on a bad value. Absent is nil.
func parseOwner(w http.ResponseWriter, q url.Values) (*int64, bool) {
	v := strings.TrimSpace(q.Get("owner"))
	switch v {
	case "":
		return nil, true
	case "system":
		id := owner.System
		return &id, true
	}
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil || id < 0 {
		writeErr(w, http.StatusBadRequest, "invalid owner", `owner must be a user id, or "system" for the jobs no person added`)
		return nil, false
	}
	return &id, true
}

// ownerNames maps a user id to the username, for the lists an admin reads. System is absent.
func (a *API) ownerNames(ctx context.Context) map[int64]string {
	out := map[int64]string{}
	if a.store == nil {
		return out
	}
	rows, err := a.store.Read().QueryContext(ctx, `SELECT id, username FROM users`)
	if err != nil {
		return out
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var name string
		if rows.Scan(&id, &name) == nil {
			out[id] = name
		}
	}
	return out
}

// ownerDTO is one choice of the owner filter.
type ownerDTO struct {
	// ID is the user's id; 0 is the system.
	ID int64 `json:"id"`
	// Name is the username; empty for the system.
	Name string `json:"name"`
}

// ownerChoices are the owners of the jobs the request may see, for the filter of an admin or
// viewer. A scoped actor gets none: it has nobody to choose between.
func (a *API) ownerChoices(ctx context.Context) []ownerDTO {
	out := []ownerDTO{}
	if _, scoped := owner.Scope(ctx); scoped {
		return out
	}
	ids, err := a.jobs.Owners(ctx)
	if err != nil {
		return out
	}
	names := a.ownerNames(ctx)
	for _, id := range ids {
		out = append(out, ownerDTO{ID: id, Name: names[id]})
	}
	return out
}

// ownerCache remembers who owns a job for the event stream's views: an owner never changes, so an
// entry is good until the job is gone. It is bounded by dropping everything when it grows large.
type ownerCache struct {
	mu sync.Mutex
	m  map[string]int64
}

const maxOwnerCache = 20000

func (c *ownerCache) of(ctx context.Context, jobs *job.Repo, id string) (int64, bool) {
	c.mu.Lock()
	o, ok := c.m[id]
	c.mu.Unlock()
	if ok {
		return o, true
	}
	o, ok = jobs.OwnerOf(ctx, id)
	if !ok {
		return 0, false
	}
	c.mu.Lock()
	if c.m == nil || len(c.m) >= maxOwnerCache {
		c.m = map[string]int64{}
	}
	c.m[id] = o
	c.mu.Unlock()
	return o, true
}

// eventTopics are what a scoped actor may be told on the event stream. Everything else (the log,
// the activity feed, servers, storage, metrics, the schedule, notifications, integrations) is the
// admin's and never reaches a user.
//
//	jobs, job       one job's state and progress: only the jobs the actor owns
//	queue.summary   the queue's numbers: computed again for the actor's own jobs
//	status          the pause switch and the speed limit, which every account sees
var eventTopics = map[string]bool{"jobs": true, "job": true, "queue.summary": true, "status": true}

// eventView is the view of a stream opened by r: nil (no limits) unless the request acts for a
// scoped actor.
func (a *API) eventView(r *http.Request) events.View {
	actor := owner.From(r.Context())
	if !actor.Scoped {
		return nil
	}
	ctx := owner.With(context.Background(), actor)
	return func(it events.Item) (events.Item, bool) {
		switch it.Topic {
		case "jobs", "job":
			if o, ok := a.owners.of(ctx, a.jobs, it.Key); ok && o == actor.ID {
				return it, true
			}
			return it, false
		case "queue.summary":
			s, err := a.qs.Summary(ctx)
			if err != nil {
				return it, false
			}
			return events.Item{Topic: it.Topic, Key: it.Key, Data: s}, true
		}
		return it, eventTopics[it.Topic]
	}
}
