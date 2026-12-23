package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/audit"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/rss"
)

// rssRoutes registers the RSS feeds (GONZBD-190): feeds, their ordered rules,
// a preview, fetch now and the history of taken items. The address of a feed is
// a secret: every answer shows it redacted, and only the reveal route, which
// viewers may not call, returns it.
func (a *API) rssRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/rss/feeds", a.rssListFeeds)
	h("POST /api/v1/rss/feeds", a.rssCreateFeed)
	h("POST /api/v1/rss/fetch", a.rssFetchAll)
	h("POST /api/v1/rss/preview", a.rssPreview)
	h("GET /api/v1/rss/history", a.rssHistory)
	h("GET /api/v1/rss/feeds/{id}", a.rssGetFeed)
	h("PUT /api/v1/rss/feeds/{id}", a.rssUpdateFeed)
	h("DELETE /api/v1/rss/feeds/{id}", a.rssDeleteFeed)
	h("GET /api/v1/rss/feeds/{id}/url/reveal", a.rssRevealURL)
	h("POST /api/v1/rss/feeds/{id}/fetch", a.rssFetchFeed)
	h("GET /api/v1/rss/feeds/{id}/rules", a.rssListRules)
	h("POST /api/v1/rss/feeds/{id}/rules", a.rssAddRule)
	h("PUT /api/v1/rss/feeds/{id}/rules/order", a.rssReorderRules)
	h("PUT /api/v1/rss/feeds/{id}/rules/{rid}", a.rssUpdateRule)
	h("DELETE /api/v1/rss/feeds/{id}/rules/{rid}", a.rssDeleteRule)
}

type rssFeedDTO struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	URL             string    `json:"url"` // redacted
	IntervalMinutes int       `json:"interval_minutes"`
	Category        string    `json:"category"`
	Priority        *int      `json:"priority"`
	Enabled         bool      `json:"enabled"`
	TakeBacklog     bool      `json:"take_backlog"`
	Torrent         bool      `json:"torrent"` // the feed takes torrents (magnet links and .torrent items)
	Rules           int       `json:"rules"`
	LastFetchAt     time.Time `json:"last_fetch_at,omitzero"`
	LastStatus      string    `json:"last_status"` // ok, error or "" before the first fetch
	LastError       string    `json:"last_error,omitempty"`
	LastItems       int       `json:"last_items"`
	LastTaken       int       `json:"last_taken"`
	Failures        int       `json:"failures"`
}

func feedDTO(f rss.Feed, rules int) rssFeedDTO {
	return rssFeedDTO{ID: f.ID, Name: f.Name, URL: intake.RedactURL(f.URL), IntervalMinutes: f.IntervalMinutes, Category: f.Category,
		Priority: f.Priority, Enabled: f.Enabled, TakeBacklog: f.TakeBacklog, Torrent: f.Torrent, Rules: rules, LastFetchAt: f.LastFetchAt,
		LastStatus: f.LastStatus, LastError: intake.RedactText(f.LastError), LastItems: f.LastItems, LastTaken: f.LastTaken, Failures: f.FailCount}
}

type rssFeedIn struct {
	Name            string `json:"name"`
	URL             string `json:"url"`
	IntervalMinutes int    `json:"interval_minutes"`
	Category        string `json:"category"`
	Priority        *int   `json:"priority"`
	Enabled         *bool  `json:"enabled"`
	TakeBacklog     *bool  `json:"take_backlog"`
	Torrent         *bool  `json:"torrent"` // absent keeps the setting; a new feed takes no torrents
}

func (a *API) rssUnavailable(w http.ResponseWriter) bool {
	if a.rss == nil {
		writeErr(w, http.StatusNotImplemented, "RSS feeds are not available", "")
		return true
	}
	return false
}

// rssFail maps a repository error.
func (a *API) rssFail(w http.ResponseWriter, err error) {
	var fe *rss.FieldError
	switch {
	case errors.As(err, &fe):
		writeFieldErr(w, "invalid RSS setting", fe.Detail, fe.Field)
	case errors.Is(err, rss.ErrNotFound):
		writeErr(w, http.StatusNotFound, "not found", "")
	case errors.Is(err, rss.ErrTooMany):
		writeErr(w, http.StatusConflict, "too many feeds", "A feed list holds at most 50 feeds.")
	default:
		a.fail(w, err)
	}
}

func (a *API) rssListFeeds(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	feeds, err := a.rss.Repo().Feeds(r.Context())
	if err != nil {
		a.rssFail(w, err)
		return
	}
	out := make([]rssFeedDTO, len(feeds))
	for i, f := range feeds {
		rules, err := a.rss.Repo().Rules(r.Context(), f.ID)
		if err != nil {
			a.rssFail(w, err)
			return
		}
		out[i] = feedDTO(f, len(rules))
	}
	writeJSON(w, http.StatusOK, struct {
		Feeds []rssFeedDTO `json:"feeds"`
	}{out})
}

func (a *API) rssGetFeed(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	f, err := a.rss.Repo().Feed(r.Context(), r.PathValue("id"))
	if err != nil {
		a.rssFail(w, err)
		return
	}
	rules, err := a.rss.Repo().Rules(r.Context(), f.ID)
	if err != nil {
		a.rssFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, feedDTO(f, len(rules)))
}

// feed builds a feed from a request over base (the stored feed, or a new one).
func (in rssFeedIn) apply(base rss.Feed) rss.Feed {
	base.Name, base.Category, base.Priority = strings.TrimSpace(in.Name), strings.TrimSpace(in.Category), in.Priority
	if in.IntervalMinutes != 0 {
		base.IntervalMinutes = in.IntervalMinutes
	}
	if in.Enabled != nil {
		base.Enabled = *in.Enabled
	}
	if in.TakeBacklog != nil {
		base.TakeBacklog = *in.TakeBacklog
	}
	if in.Torrent != nil {
		base.Torrent = *in.Torrent
	}
	return base
}

func (a *API) rssCreateFeed(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	var in rssFeedIn
	if !decodeBody(w, r, &in) {
		return
	}
	f := in.apply(rss.Feed{IntervalMinutes: rss.DefaultInterval, Enabled: true})
	f.URL = strings.TrimSpace(in.URL)
	if strings.Contains(f.URL, intake.Redacted) {
		writeFieldErr(w, "invalid address", "Enter the real address of the feed, not a redacted one.", "url")
		return
	}
	if ve := f.Validate(); ve != nil {
		writeFieldErr(w, "invalid feed", ve.Detail, ve.Field)
		return
	}
	f, err := a.rss.Repo().CreateFeed(r.Context(), f, time.Now())
	if err != nil {
		a.rssFail(w, err)
		return
	}
	a.rss.Poke(f.ID)
	writeJSON(w, http.StatusCreated, feedDTO(f, 0))
}

func (a *API) rssUpdateFeed(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	stored, err := a.rss.Repo().Feed(r.Context(), r.PathValue("id"))
	if err != nil {
		a.rssFail(w, err)
		return
	}
	var in rssFeedIn
	if !decodeBody(w, r, &in) {
		return
	}
	f := in.apply(stored)
	// Without an address, or with the redacted one the list showed, the stored
	// address stays: the form never holds the real one.
	if u := strings.TrimSpace(in.URL); u != "" && u != intake.RedactURL(stored.URL) {
		if strings.Contains(u, intake.Redacted) {
			writeFieldErr(w, "invalid address", "Enter the real address of the feed, or leave the field as it is to keep the stored one.", "url")
			return
		}
		f.URL = u
	}
	if ve := f.Validate(); ve != nil {
		writeFieldErr(w, "invalid feed", ve.Detail, ve.Field)
		return
	}
	if err := a.rss.Repo().UpdateFeed(r.Context(), f); err != nil {
		a.rssFail(w, err)
		return
	}
	a.rss.Poke(f.ID)
	got, err := a.rss.Repo().Feed(r.Context(), f.ID)
	if err != nil {
		a.rssFail(w, err)
		return
	}
	rules, _ := a.rss.Repo().Rules(r.Context(), f.ID)
	writeJSON(w, http.StatusOK, feedDTO(got, len(rules)))
}

func (a *API) rssDeleteFeed(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	if err := a.rss.Repo().DeleteFeed(r.Context(), r.PathValue("id")); err != nil {
		a.rssFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// rssRevealURL returns the real address of a feed. It is audited first, like a
// job's password, and viewers are refused by the auth middleware.
func (a *API) rssRevealURL(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	f, err := a.rss.Repo().Feed(r.Context(), r.PathValue("id"))
	if err != nil {
		a.rssFail(w, err)
		return
	}
	who, detail := actor(r)
	if a.audit != nil {
		if err := a.audit.Append(r.Context(), audit.Entry{Actor: who, Action: "rss.url.reveal", TargetType: "rss_feed", TargetID: f.ID, Detail: detail}); err != nil {
			a.fail(w, err)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, struct {
		FeedID string `json:"feed_id"`
		URL    string `json:"url"`
	}{f.ID, f.URL})
}

type rssFetchDTO struct {
	rss.Summary
	Feed rssFeedDTO `json:"feed"`
}

func (a *API) rssFetchFeed(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	sum, err := a.rss.Fetch(r.Context(), r.PathValue("id"))
	if err != nil {
		a.rssFail(w, err)
		return
	}
	f, err := a.rss.Repo().Feed(r.Context(), r.PathValue("id"))
	if err != nil {
		a.rssFail(w, err)
		return
	}
	rules, _ := a.rss.Repo().Rules(r.Context(), f.ID)
	sum.Error = intake.RedactText(sum.Error)
	writeJSON(w, http.StatusOK, rssFetchDTO{Summary: sum, Feed: feedDTO(f, len(rules))})
}

// rssFetchAll makes every enabled feed due now. It answers at once; the
// poller fetches them in turn.
func (a *API) rssFetchAll(w http.ResponseWriter, _ *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	a.rss.FetchAll()
	writeJSON(w, http.StatusAccepted, struct {
		Started bool `json:"started"`
	}{true})
}

// ---- rules ----

func (a *API) rssFeedID(w http.ResponseWriter, r *http.Request) (string, bool) {
	if a.rssUnavailable(w) {
		return "", false
	}
	f, err := a.rss.Repo().Feed(r.Context(), r.PathValue("id"))
	if err != nil {
		a.rssFail(w, err)
		return "", false
	}
	return f.ID, true
}

func (a *API) rssListRules(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rssFeedID(w, r)
	if !ok {
		return
	}
	rules, err := a.rss.Repo().Rules(r.Context(), id)
	if err != nil {
		a.rssFail(w, err)
		return
	}
	if rules == nil {
		rules = []rss.Rule{}
	}
	writeJSON(w, http.StatusOK, struct {
		Rules []rss.Rule `json:"rules"`
	}{rules})
}

func (a *API) rssAddRule(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rssFeedID(w, r)
	if !ok {
		return
	}
	var in rss.Rule
	if !decodeBody(w, r, &in) {
		return
	}
	in.FeedID = id
	if ve := in.Validate(); ve != nil {
		writeFieldErr(w, "invalid rule", ve.Detail, ve.Field)
		return
	}
	out, err := a.rss.Repo().AddRule(r.Context(), in, nil)
	if err != nil {
		a.rssFail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (a *API) rssUpdateRule(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rssFeedID(w, r)
	if !ok {
		return
	}
	var in rss.Rule
	if !decodeBody(w, r, &in) {
		return
	}
	in.FeedID, in.ID = id, r.PathValue("rid")
	if ve := in.Validate(); ve != nil {
		writeFieldErr(w, "invalid rule", ve.Detail, ve.Field)
		return
	}
	if err := a.rss.Repo().UpdateRule(r.Context(), in); err != nil {
		a.rssFail(w, err)
		return
	}
	out, err := a.rss.Repo().Rule(r.Context(), id, in.ID)
	if err != nil {
		a.rssFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *API) rssDeleteRule(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rssFeedID(w, r)
	if !ok {
		return
	}
	if err := a.rss.Repo().DeleteRule(r.Context(), id, r.PathValue("rid")); err != nil {
		a.rssFail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) rssReorderRules(w http.ResponseWriter, r *http.Request) {
	id, ok := a.rssFeedID(w, r)
	if !ok {
		return
	}
	var in struct {
		IDs []string `json:"ids"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if err := a.rss.Repo().ReorderRules(r.Context(), id, in.IDs); err != nil {
		a.rssFail(w, err)
		return
	}
	a.rssListRules(w, r)
}

// ---- preview and history ----

type rssPreviewIn struct {
	// FeedID names a saved feed: its address is used when URL is empty or
	// redacted, its rules when Rules is absent, and its memory marks the items
	// it has handled.
	FeedID string      `json:"feed_id"`
	URL    string      `json:"url"`
	Rules  *[]rss.Rule `json:"rules"`
	// Torrent says the feed takes torrents; absent, the saved feed's setting (a feed that is not saved takes none).
	Torrent *bool `json:"torrent"`
}

func (a *API) rssPreview(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	var in rssPreviewIn
	if !decodeBody(w, r, &in) {
		return
	}
	url, rules, torrent := strings.TrimSpace(in.URL), []rss.Rule(nil), false
	if in.FeedID != "" {
		f, err := a.rss.Repo().Feed(r.Context(), in.FeedID)
		if err != nil {
			a.rssFail(w, err)
			return
		}
		if url == "" || url == intake.RedactURL(f.URL) {
			url = f.URL
		}
		torrent = f.Torrent
		if in.Rules == nil {
			if rules, err = a.rss.Repo().Rules(r.Context(), f.ID); err != nil {
				a.rssFail(w, err)
				return
			}
		}
	}
	if in.Rules != nil {
		rules = *in.Rules
	}
	if in.Torrent != nil {
		torrent = *in.Torrent
	}
	if err := rss.CheckURL(url); err != nil {
		writeFieldErr(w, "invalid address", err.Error(), "url")
		return
	}
	if strings.Contains(url, intake.Redacted) {
		writeFieldErr(w, "invalid address", "Enter the real address of the feed.", "url")
		return
	}
	res, err := a.rss.Preview(r.Context(), url, rules, in.FeedID, torrent)
	var fe *rss.FieldError
	switch {
	case errors.As(err, &fe):
		writeFieldErr(w, "invalid rule", fe.Detail, "rules")
	case err != nil:
		writeErr(w, http.StatusBadGateway, "the feed could not be read", intake.RedactText(strings.ReplaceAll(err.Error(), url, intake.RedactURL(url))))
	default:
		writeJSON(w, http.StatusOK, res)
	}
}

type rssHistoryItem struct {
	FeedID   string    `json:"feed_id"`
	FeedName string    `json:"feed_name"`
	Title    string    `json:"title"`
	State    string    `json:"state"` // taken or failed
	JobID    string    `json:"job_id,omitempty"`
	Rule     int       `json:"rule,omitempty"`
	Detail   string    `json:"detail,omitempty"`
	At       time.Time `json:"at"`
}

func (a *API) rssHistory(w http.ResponseWriter, r *http.Request) {
	if a.rssUnavailable(w) {
		return
	}
	limit := 100
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 500 {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1..500")
			return
		}
		limit = n
	}
	rows, err := a.rss.Repo().History(r.Context(), r.URL.Query().Get("feed"), limit)
	if err != nil {
		a.rssFail(w, err)
		return
	}
	feeds, err := a.rss.Repo().Feeds(r.Context())
	if err != nil {
		a.rssFail(w, err)
		return
	}
	names := map[string]string{}
	for _, f := range feeds {
		names[f.ID] = f.Name
	}
	out := make([]rssHistoryItem, len(rows))
	for i, s := range rows {
		out[i] = rssHistoryItem{FeedID: s.FeedID, FeedName: names[s.FeedID], Title: s.Title, State: s.State, JobID: s.JobID, Rule: s.Rule, Detail: s.Detail, At: s.At}
	}
	writeJSON(w, http.StatusOK, struct {
		Items []rssHistoryItem `json:"items"`
	}{out})
}
