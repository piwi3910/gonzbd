package api

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
	"github.com/piwi3910/gonzbd/internal/queuepolicy"
	"github.com/piwi3910/gonzbd/internal/quota"
)

// Download quotas per user and the fair order between users (GONZBD-242, GONZBD-253).
//
//	GET    /api/v1/quotas                    every account's allowance and use (admin)
//	PUT    /api/v1/quotas/{user_id}          set the allowance, jobs at once and weight (admin)
//	DELETE /api/v1/quotas/{user_id}          remove the allowance, jobs limit and weight (admin)
//	POST   /api/v1/quotas/{user_id}/lift     lift the hold for the rest of the period (admin)
//	DELETE /api/v1/quotas/{user_id}/lift     take the lift back (admin)
//	GET    /api/v1/me/quota                  the signed-in account's own allowance and use
//	GET    /api/v1/stats/users               use per user: an admin sees everyone, a user itself

func (a *API) quotaRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/quotas", a.listQuotas)
	h("PUT /api/v1/quotas/{user_id}", a.putQuota)
	h("DELETE /api/v1/quotas/{user_id}", a.deleteQuota)
	h("POST /api/v1/quotas/{user_id}/lift", a.liftQuota)
	h("DELETE /api/v1/quotas/{user_id}/lift", a.unliftQuota)
	h("GET /api/v1/me/quota", a.myQuota)
	h("GET /api/v1/stats/users", a.userStats)
}

// quotaDTO is one account's allowance and use now.
type quotaDTO struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username,omitempty"`
	Role     string `json:"role,omitempty"`
	// Period is "day", "week" or "month": how often the allowance renews, in the server's
	// time zone (weeks start on Monday).
	Period string `json:"period"`
	// Bytes is the allowance of one period in downloaded bytes; 0 is none.
	Bytes int64 `json:"bytes"`
	// MaxJobs is how many of the account's jobs download at once; 0 is no limit.
	MaxJobs int `json:"max_jobs"`
	// Weight is the account's share of the turns when the queue order is "users" (1 to 100).
	Weight int `json:"weight"`
	// Used is what the current period counted; Remaining is null without an allowance.
	Used      int64  `json:"used"`
	Remaining *int64 `json:"remaining"`
	// PeriodStart and ResetsAt bound the current period.
	PeriodStart time.Time `json:"period_start"`
	ResetsAt    time.Time `json:"resets_at"`
	// Lifted says an admin lifted the hold for the rest of the period; Held says the allowance
	// is used up and holds the account's jobs.
	Lifted bool `json:"lifted"`
	Held   bool `json:"held"`
	// Days is the bytes of each of the last 30 days, in GET /api/v1/me/quota only.
	Days []quota.DayUse `json:"days,omitempty"`
}

func toQuotaDTO(s quota.Status) quotaDTO {
	d := quotaDTO{
		UserID: s.UserID, Period: string(s.Period), Bytes: s.Bytes, MaxJobs: s.MaxJobs, Weight: s.Weight,
		Used: s.Used, PeriodStart: s.Start, ResetsAt: s.ResetsAt, Lifted: s.Lifted, Held: s.Exceeded,
	}
	if s.Limited {
		r := s.Remaining
		d.Remaining = &r
	}
	return d
}

type quotaList struct {
	// Timezone is the server's zone the periods are counted in.
	Timezone string     `json:"timezone"`
	Users    []quotaDTO `json:"users"`
}

// accounts lists the accounts with their role, by name.
func (a *API) accounts(r *http.Request) ([]quotaDTO, error) {
	if a.store == nil {
		return nil, nil
	}
	rows, err := a.store.Read().QueryContext(r.Context(), `SELECT id, username, role FROM users ORDER BY username COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []quotaDTO
	for rows.Next() {
		var d quotaDTO
		if err := rows.Scan(&d.UserID, &d.Username, &d.Role); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (a *API) quotaOf(id int64) quotaDTO {
	d := toQuotaDTO(a.quota.Status(id))
	d.UserID = id
	return d
}

func (a *API) listQuotas(w http.ResponseWriter, r *http.Request) {
	if a.quota == nil {
		writeErr(w, http.StatusNotImplemented, "download quotas are not available", "")
		return
	}
	accs, err := a.accounts(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := quotaList{Timezone: a.quota.Zone().String(), Users: make([]quotaDTO, 0, len(accs))}
	for _, acc := range accs {
		d := a.quotaOf(acc.UserID)
		d.Username, d.Role = acc.Username, acc.Role
		out.Users = append(out.Users, d)
	}
	writeJSON(w, http.StatusOK, out)
}

// quotaTarget reads {user_id} and checks the account exists.
func (a *API) quotaTarget(w http.ResponseWriter, r *http.Request) (int64, bool) {
	if a.quota == nil {
		writeErr(w, http.StatusNotImplemented, "download quotas are not available", "")
		return 0, false
	}
	id, err := strconv.ParseInt(r.PathValue("user_id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, http.StatusNotFound, "no such user", "")
		return 0, false
	}
	return id, true
}

func (a *API) quotaFail(w http.ResponseWriter, err error) {
	var ve *quota.ValidationError
	switch {
	case errors.As(err, &ve):
		writeFieldErr(w, "invalid quota", ve.Detail, ve.Field)
	case errors.Is(err, quota.ErrNoUser):
		writeErr(w, http.StatusNotFound, "no such user", "")
	case errors.Is(err, quota.ErrNoQuota):
		writeErr(w, http.StatusConflict, "this user has no allowance", "set an allowance first")
	default:
		a.fail(w, err)
	}
}

func (a *API) putQuota(w http.ResponseWriter, r *http.Request) {
	id, ok := a.quotaTarget(w, r)
	if !ok {
		return
	}
	body := struct {
		Period  *string `json:"period"`
		Bytes   *int64  `json:"bytes"`
		MaxJobs *int    `json:"max_jobs"`
		Weight  *int    `json:"weight"`
	}{}
	if !decodeBody(w, r, &body) {
		return
	}
	// Fields left out keep their stored value (the defaults for a user without a limit).
	l := a.quota.Status(id).Limit
	l.UserID = id
	if body.Period != nil {
		l.Period = quota.Period(*body.Period)
	}
	if body.Bytes != nil {
		l.Bytes = *body.Bytes
	}
	if body.MaxJobs != nil {
		l.MaxJobs = *body.MaxJobs
	}
	if body.Weight != nil {
		l.Weight = *body.Weight
	}
	if err := a.quota.Set(r.Context(), l); err != nil {
		a.quotaFail(w, err)
		return
	}
	a.note(r, "settings.quota", "settings", "info", "Download allowance changed", a.quotaDetail(r, id))
	a.publishQuota(r.Context(), id)
	writeJSON(w, http.StatusOK, a.quotaOf(id))
}

func (a *API) deleteQuota(w http.ResponseWriter, r *http.Request) {
	id, ok := a.quotaTarget(w, r)
	if !ok {
		return
	}
	if err := a.quota.Remove(r.Context(), id); err != nil {
		a.quotaFail(w, err)
		return
	}
	a.note(r, "settings.quota", "settings", "info", "Download allowance removed", a.quotaDetail(r, id))
	a.publishQuota(r.Context(), id)
	writeJSON(w, http.StatusOK, a.quotaOf(id))
}

func (a *API) liftQuota(w http.ResponseWriter, r *http.Request)   { a.lift(w, r, true) }
func (a *API) unliftQuota(w http.ResponseWriter, r *http.Request) { a.lift(w, r, false) }

func (a *API) lift(w http.ResponseWriter, r *http.Request, lifted bool) {
	id, ok := a.quotaTarget(w, r)
	if !ok {
		return
	}
	if err := a.quota.Lift(r.Context(), id, lifted); err != nil {
		a.quotaFail(w, err)
		return
	}
	title := "Download allowance hold lifted"
	if !lifted {
		title = "Download allowance hold restored"
	}
	a.note(r, "settings.quota_lift", "settings", "info", title, a.quotaDetail(r, id))
	a.publishQuota(r.Context(), id)
	writeJSON(w, http.StatusOK, a.quotaOf(id))
}

func (a *API) quotaDetail(r *http.Request, id int64) string {
	name := a.ownerNames(r.Context())[id]
	if name == "" {
		name = "user " + strconv.FormatInt(id, 10)
	}
	return name
}

// maxQuotaPublish bounds the job events one allowance change sends.
const maxQuotaPublish = 200

// publishQuota tells the live clients that an allowance changed: the account's queued jobs get a
// job event (only the owner and admins are told, see eventView), so an open queue looks at their
// holds again.
func (a *API) publishQuota(ctx context.Context, id int64) {
	if a.bus == nil {
		return
	}
	a.bus.Publish("queue", "quota", map[string]int64{"user_id": id})
	all := owner.With(ctx, owner.Actor{})
	queued, err := a.jobs.List(all, job.ListFilter{States: []job.State{job.Queued}, Owner: &id})
	if err != nil {
		return
	}
	for i, j := range queued {
		if i >= maxQuotaPublish {
			break
		}
		a.bus.Publish("jobs", j.ID, toDTO(j))
	}
}

// myQuota serves GET /api/v1/me/quota: the allowance and use of the account that asks, with its
// bytes of the last 30 days.
func (a *API) myQuota(w http.ResponseWriter, r *http.Request) {
	if a.quota == nil {
		writeErr(w, http.StatusNotImplemented, "download quotas are not available", "")
		return
	}
	id := owner.From(r.Context()).ID
	d := a.quotaOf(id)
	d.Username = a.ownerNames(r.Context())[id]
	to := a.quota.Today()
	from := dayAdd(to, -29)
	days, err := a.quota.Days(r.Context(), id, from, to)
	if err != nil {
		a.fail(w, err)
		return
	}
	d.Days = days
	writeJSON(w, http.StatusOK, d)
}

func dayAdd(day string, n int) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, n).Format("2006-01-02")
}

// userUse is one owner's use in the range of GET /api/v1/stats/users.
type userUse struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username,omitempty"`
	// Bytes is what was downloaded for the owner's jobs in the range; BytesLimit is the
	// allowance of one period, 0 without one.
	Bytes     int64  `json:"bytes"`
	Period    string `json:"period,omitempty"`
	Allowance int64  `json:"allowance"`
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"`
}

type userStatsResponse struct {
	From  string    `json:"from"`
	To    string    `json:"to"`
	Users []userUse `json:"users"`
}

// userStats serves GET /api/v1/stats/users?from=YYYY-MM-DD&to=YYYY-MM-DD (the last 30 days
// without them). An account of the user role gets its own row only.
func (a *API) userStats(w http.ResponseWriter, r *http.Request) {
	if a.quota == nil || a.store == nil {
		writeErr(w, http.StatusNotImplemented, "download quotas are not available", "")
		return
	}
	q := r.URL.Query()
	to, from := q.Get("to"), q.Get("from")
	if to == "" {
		to = a.quota.Today()
	}
	if from == "" {
		from = dayAdd(to, -29)
	}
	for _, v := range []string{from, to} {
		if _, err := time.Parse("2006-01-02", v); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid date", "use YYYY-MM-DD")
			return
		}
	}
	if from > to {
		writeErr(w, http.StatusBadRequest, "invalid range", "from is after to")
		return
	}
	use, err := a.quota.Use(r.Context(), from, to)
	if err != nil {
		a.fail(w, err)
		return
	}
	// Jobs finished in the range, by owner; a day is a UTC day, as in the history summary.
	type counts struct{ ok, bad int }
	fin := map[int64]counts{}
	rows, err := a.store.Read().QueryContext(r.Context(),
		`SELECT owner_id, COALESCE(SUM(state = 'completed'), 0), COALESCE(SUM(state IN ('failed', 'cancelled')), 0)
		 FROM jobs WHERE state IN ('completed', 'failed', 'cancelled') AND substr(updated_at, 1, 10) >= ? AND substr(updated_at, 1, 10) <= ?
		 GROUP BY owner_id`, from, to)
	if err != nil {
		a.fail(w, err)
		return
	}
	for rows.Next() {
		var id int64
		var c counts
		if err := rows.Scan(&id, &c.ok, &c.bad); err != nil {
			_ = rows.Close()
			a.fail(w, err)
			return
		}
		fin[id] = c
	}
	_ = rows.Close()
	names := a.ownerNames(r.Context())
	ids := map[int64]bool{}
	for id := range use {
		ids[id] = true
	}
	for id := range fin {
		ids[id] = true
	}
	for _, id := range a.quota.Owners() {
		ids[id] = true
	}
	me, scoped := owner.Scope(r.Context())
	out := userStatsResponse{From: from, To: to, Users: []userUse{}}
	for id := range ids {
		if scoped && id != me {
			continue
		}
		s := a.quota.Status(id)
		u := userUse{UserID: id, Username: names[id], Bytes: use[id], Completed: fin[id].ok, Failed: fin[id].bad}
		if s.Limited {
			u.Period, u.Allowance = string(s.Period), s.Bytes
		}
		out.Users = append(out.Users, u)
	}
	if scoped {
		if len(out.Users) == 0 {
			out.Users = append(out.Users, userUse{UserID: me, Username: names[me]})
		}
	}
	sortUserUse(out.Users)
	writeJSON(w, http.StatusOK, out)
}

func sortUserUse(u []userUse) {
	sort.SliceStable(u, func(i, j int) bool {
		if u[i].Bytes != u[j].Bytes {
			return u[i].Bytes > u[j].Bytes
		}
		return u[i].UserID < u[j].UserID
	})
}

// admissionHolder is the optional part of the Controller that says why the engine does not start
// a queued job (the quota's holds, GONZBD-242): the engine implements it.
type admissionHolder interface {
	HeldBy(j job.Job) (engine.Hold, bool)
}

// orderer is the optional part of the Controller that says in which order the engine starts the
// queued jobs and why (GONZBD-253).
type orderer interface {
	StartOrder(ctx context.Context, queued []job.Job) map[string]engine.OrderEntry
}

// orderDTO says where a queued job stands in the order the jobs start in, when the queue order
// is "by user in turn" (GONZBD-253).
type orderDTO struct {
	// Rank is the place from 1 among the queued jobs in the order they start.
	Rank int `json:"rank"`
	// Why is "force" (forced, or the Force priority: first), "turn" (placed by the turns over
	// the users) or "queue" (the queue order).
	Why string `json:"why"`
	// Weight is the owner's priority weight; set when Why is "turn".
	Weight int `json:"weight,omitempty"`
}

// fairOrderOn says the queue order is "by user in turn".
func (a *API) fairOrderOn(r *http.Request) bool {
	if a.queuePolicy == nil {
		return false
	}
	p, err := a.queuePolicy.Get(r.Context())
	return err == nil && p.OwnerOrder == queuepolicy.OrderUsers
}

// fillOrder sets the order of the queued jobs of one page when the queue order is "by user in
// turn". The order is worked out over every queued job, whoever owns it, because the turns are
// shared; the page shows the rank of its own jobs only.
func (a *API) fillOrder(r *http.Request, page []job.Job, out []queueJobDTO) {
	if len(page) == 0 || !a.fairOrderOn(r) {
		return
	}
	oc, ok := a.control.(orderer)
	if !ok {
		return
	}
	queued, err := a.jobs.List(owner.With(r.Context(), owner.Actor{}), job.ListFilter{States: []job.State{job.Queued}})
	if err != nil {
		return
	}
	ranks := oc.StartOrder(r.Context(), queued)
	for i, j := range page {
		if e, ok := ranks[j.ID]; ok {
			out[i].Order = &orderDTO{Rank: e.Rank, Why: e.Why, Weight: e.Weight}
		}
	}
}
