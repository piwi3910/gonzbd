package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/logring"
	"github.com/piwi3910/gonzbd/internal/notify"
)

// activityRoutes registers the activity log, the live log tail and the
// notification channels (GONZBD-135).
func (a *API) activityRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/activity", a.getActivity)
	h("POST /api/v1/activity/read", a.postActivityRead)
	h("GET /api/v1/logs", a.getLogs)
	h("POST /api/v1/logs/subscribe", a.postLogsSubscribe)
	h("PUT /api/v1/logs/level", a.putLogLevel)
	h("GET /api/v1/notifications/channels", a.getChannels)
	h("PUT /api/v1/notifications/channels", a.putChannels)
	h("POST /api/v1/notifications/channels/{id}/test", a.testChannel)
}

// note records what the signed-in user did, for the activity log. It never
// fails the request.
func (a *API) note(r *http.Request, typ, source, level, title, detail string) {
	if a.act == nil {
		return
	}
	who, from := actor(r)
	a.act.Note(r.Context(), activity.Event{
		Type: typ, Source: source, Level: level, Title: title, Actor: who,
		Detail: strings.TrimSpace(detail + " (" + from + ")"),
	})
}

// noteStatus records the pause and limit changes a PUT /api/v1/status made.
func (a *API) noteStatus(r *http.Request, downloads, post *bool, limit *int64, pauseUntil, limitUntil *time.Time) {
	if a.act == nil {
		return
	}
	until := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return "; holds until " + t.Local().Format("15:04")
	}
	switch {
	case pauseUntil != nil:
		a.note(r, "status.paused", activity.SourceScheduler, activity.LevelInfo, "Downloads paused", "Set manually"+until(pauseUntil))
	case downloads != nil && *downloads:
		a.note(r, "status.paused", activity.SourceScheduler, activity.LevelInfo, "Downloads paused", "Set manually")
	case downloads != nil:
		a.note(r, "status.resumed", activity.SourceScheduler, activity.LevelInfo, "Downloads resumed", "Set manually")
	}
	if post != nil {
		title := "Post-processing resumed"
		if *post {
			title = "Post-processing paused"
		}
		a.note(r, "status.postprocessing", activity.SourceScheduler, activity.LevelInfo, title, "Set manually")
	}
	if limit != nil {
		title := "Speed limit removed"
		if *limit > 0 {
			title = "Manual speed limit " + activity.FormatBytes(*limit) + "/s"
		}
		a.note(r, "status.limit", activity.SourceScheduler, activity.LevelInfo, title, "Set manually"+until(limitUntil))
	}
}

// noteStorage records a storage monitor event: intake paused or resumed on a
// volume, or the forecast starting or ceasing to cross the floor.
func (a *API) noteStorage(ev storageEvent) {
	if a.act == nil {
		return
	}
	vol := strings.Join(ev.Roles, " and ")
	if vol == "" {
		vol = ev.Volume
	}
	free := activity.FormatBytes(ev.FreeBytes) + " free"
	e := activity.Event{Source: activity.SourceStorage, TargetType: "volume", TargetID: ev.Volume}
	switch ev.Kind {
	case "intake_paused":
		e.Type, e.Level, e.Title = "storage.intake_paused", activity.LevelWarn, "Intake paused: "+vol+" is low on space"
		e.Detail = free + "; intake resumes above " + activity.FormatBytes(ev.PauseThresholdBytes) + "."
	case "intake_resumed":
		e.Type, e.Level, e.Title = "storage.intake_resumed", activity.LevelSuccess, "Intake resumed on "+vol
		e.Detail = free + "."
	case "forecast_crossing":
		e.Type, e.Level, e.Title = "storage.forecast_crossing", activity.LevelWarn, vol+" will run low on space"
		e.Detail = free + "; the queue is forecast to cross the floor of " + activity.FormatBytes(ev.PauseThresholdBytes) + "."
		if ev.CrossesAt != nil {
			e.Detail += " Expected around " + ev.CrossesAt.Local().Format("15:04") + "."
		}
	case "forecast_cleared":
		e.Type, e.Level, e.Title = "storage.forecast_cleared", activity.LevelInfo, vol+" no longer forecast to run low"
		e.Detail = free + "."
	default:
		return
	}
	a.act.Note(context.Background(), e)
}

// ---- GET /api/v1/activity ----

func (a *API) getActivity(w http.ResponseWriter, r *http.Request) {
	if a.act == nil {
		writeErr(w, http.StatusNotImplemented, "the activity log is not available", "")
		return
	}
	q := r.URL.Query()
	f := activity.Filter{Type: q.Get("type"), Source: q.Get("source"), Level: q.Get("level"), Q: strings.TrimSpace(q.Get("q"))}
	switch q.Get("unread") {
	case "", "0", "false":
	case "1", "true":
		f.Unread = true
	default:
		writeErr(w, http.StatusBadRequest, "invalid unread", "unread must be 1 or 0")
		return
	}
	if f.Level != "" && f.Level != activity.LevelInfo && f.Level != activity.LevelSuccess && f.Level != activity.LevelWarn && f.Level != activity.LevelError {
		writeErr(w, http.StatusBadRequest, "invalid level", "level must be info, success, warn or error")
		return
	}
	if len(f.Q) > 200 {
		writeErr(w, http.StatusBadRequest, "invalid q", "the search is too long")
		return
	}
	before, err := activity.ParseCursor(q.Get("cursor"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid cursor", "use the next_cursor of the previous page")
		return
	}
	f.Before = before
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > activity.MaxLimit {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1.."+strconv.Itoa(activity.MaxLimit))
			return
		}
		f.Limit = n
	}
	pg, err := a.act.List(r.Context(), f)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pg)
}

// ---- POST /api/v1/activity/read ----

type readBody struct {
	IDs []int64 `json:"ids"`
	// UpTo marks every entry up to and including this cursor (an entry id).
	UpTo string `json:"up_to"`
	// All marks everything read, up to the newest entry at the time.
	All bool `json:"all"`
}

func (a *API) postActivityRead(w http.ResponseWriter, r *http.Request) {
	if a.act == nil {
		writeErr(w, http.StatusNotImplemented, "the activity log is not available", "")
		return
	}
	var body readBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<18))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if len(body.IDs) == 0 && body.UpTo == "" && !body.All {
		writeErr(w, http.StatusBadRequest, "nothing to mark", `send "ids", "up_to" or "all"`)
		return
	}
	if len(body.IDs) > 1000 {
		writeErr(w, http.StatusBadRequest, "too many ids", "at most 1000 ids per request")
		return
	}
	upTo, err := activity.ParseCursor(body.UpTo)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid up_to", "use an entry id or a cursor")
		return
	}
	if body.All {
		if upTo, err = a.act.LatestID(r.Context()); err != nil {
			a.fail(w, err)
			return
		}
	}
	changed, unread, err := a.act.MarkRead(r.Context(), body.IDs, upTo)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Marked int `json:"marked"`
		Unread int `json:"unread"`
	}{changed, unread})
}

// ---- logs ----

type logLevelDTO struct {
	// Level is the level in force now; Base the configured one.
	Level string `json:"level"`
	Base  string `json:"base"`
	// Until is set while a raised level is held; it reverts then.
	Until *time.Time `json:"until,omitempty"`
}

func (a *API) logLevel() logLevelDTO {
	lv := a.logs.Level()
	d := logLevelDTO{Level: strings.ToLower(lv.Level().String()), Base: strings.ToLower(lv.Base().String())}
	if _, until, ok := lv.Override(); ok {
		d.Until = &until
	}
	return d
}

func parseLogLevel(s string) (slog.Level, bool) {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug, true
	case "info":
		return slog.LevelInfo, true
	case "warn":
		return slog.LevelWarn, true
	case "error":
		return slog.LevelError, true
	}
	return 0, false
}

func (a *API) getLogs(w http.ResponseWriter, r *http.Request) {
	if a.logs == nil {
		writeErr(w, http.StatusNotImplemented, "the log tail is not available", "")
		return
	}
	q := r.URL.Query()
	lq := logring.Query{Level: slog.LevelDebug, Q: q.Get("q"), Limit: 200}
	if v := q.Get("level"); v != "" {
		lv, ok := parseLogLevel(v)
		if !ok {
			writeErr(w, http.StatusBadRequest, "invalid level", "level must be debug, info, warn or error")
			return
		}
		lq.Level = lv
	}
	if v := q.Get("since"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid since", "since must be an RFC 3339 time")
			return
		}
		lq.Since = t
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1000 {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1..1000")
			return
		}
		lq.Limit = n
	}
	if len(lq.Q) > 200 {
		writeErr(w, http.StatusBadRequest, "invalid q", "the search is too long")
		return
	}
	entries := a.logs.Select(lq)
	if entries == nil {
		entries = []logring.Entry{}
	}
	writeJSON(w, http.StatusOK, struct {
		Entries []logring.Entry `json:"entries"`
		Level   logLevelDTO     `json:"level"`
	}{entries, a.logLevel()})
}

// postLogsSubscribe keeps the "log" topic of the event stream on for another
// lease; the log view calls it while it is open.
func (a *API) postLogsSubscribe(w http.ResponseWriter, _ *http.Request) {
	if a.logs == nil {
		writeErr(w, http.StatusNotImplemented, "the log tail is not available", "")
		return
	}
	a.logs.Subscribe()
	writeJSON(w, http.StatusOK, struct {
		LeaseSeconds int `json:"lease_seconds"`
	}{int(logring.Lease / time.Second)})
}

// maxLogRaise bounds how long a raised level may be held.
const maxLogRaise = 24 * time.Hour

func (a *API) putLogLevel(w http.ResponseWriter, r *http.Request) {
	if a.logs == nil {
		writeErr(w, http.StatusNotImplemented, "the log tail is not available", "")
		return
	}
	var body struct {
		Level string     `json:"level"`
		Until *time.Time `json:"until"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	lv, ok := parseLogLevel(body.Level)
	if !ok {
		writeFieldErr(w, "invalid level", "level must be debug, info, warn or error", "level")
		return
	}
	// The configured level needs no deadline: asking for it ends a raise.
	if lv == a.logs.Level().Base() {
		a.logs.Level().Clear()
		writeJSON(w, http.StatusOK, a.logLevel())
		return
	}
	now := time.Now()
	if body.Until == nil || !body.Until.After(now) || body.Until.After(now.Add(maxLogRaise)) {
		writeFieldErr(w, "invalid until", "until must be a time in the future, at most 24 hours ahead", "until")
		return
	}
	a.logs.Level().Set(lv, *body.Until)
	a.note(r, "settings.log_level", activity.SourceSettings, activity.LevelInfo,
		"Log level set to "+strings.ToLower(lv.String()), "until "+body.Until.Local().Format("15:04"))
	writeJSON(w, http.StatusOK, a.logLevel())
}

// ---- notification channels ----

type channelDTO struct {
	ID      string         `json:"id"`
	Kind    string         `json:"kind"`
	Name    string         `json:"name"`
	Enabled bool           `json:"enabled"`
	Events  []string       `json:"events"`
	Config  notify.Config  `json:"config"`
	Last    *channelResult `json:"last,omitempty"`
}

type channelResult struct {
	At    time.Time `json:"at"`
	OK    bool      `json:"ok"`
	Error string    `json:"error,omitempty"`
}

func toChannelDTO(c notify.Channel) channelDTO {
	m := c.Masked()
	d := channelDTO{ID: m.ID, Kind: m.Kind, Name: m.Name, Enabled: m.Enabled, Events: m.Events, Config: m.Config}
	if !c.LastAt.IsZero() {
		d.Last = &channelResult{At: c.LastAt, OK: c.LastOK, Error: c.LastError}
	}
	return d
}

type channelList struct {
	Channels []channelDTO `json:"channels"`
	// Events lists the event keys a channel can subscribe to.
	Events []string `json:"events"`
	// Types lists every kind of channel with the schema of its form.
	Types []notify.ProviderInfo `json:"types"`
}

func (a *API) channelList(r *http.Request) (channelList, error) {
	cs, err := a.notifRepo.List(r.Context())
	if err != nil {
		return channelList{}, err
	}
	out := channelList{Channels: make([]channelDTO, len(cs)), Events: notify.WebhookEvents, Types: notify.Providers()}
	for i, c := range cs {
		out.Channels[i] = toChannelDTO(c)
	}
	return out, nil
}

func (a *API) getChannels(w http.ResponseWriter, r *http.Request) {
	if a.notifRepo == nil {
		writeErr(w, http.StatusNotImplemented, "notifications are not available", "")
		return
	}
	l, err := a.channelList(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// maxChannels bounds the configured channels.
const maxChannels = 50

// putChannels replaces the whole list. A secret sent as the mask, or a
// channel sent without changing its secret, keeps the stored value.
func (a *API) putChannels(w http.ResponseWriter, r *http.Request) {
	if a.notifRepo == nil {
		writeErr(w, http.StatusNotImplemented, "notifications are not available", "")
		return
	}
	var body struct {
		Channels []channelDTO `json:"channels"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<18))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if len(body.Channels) > maxChannels {
		writeErr(w, http.StatusBadRequest, "too many channels", "at most "+strconv.Itoa(maxChannels)+" channels")
		return
	}
	stored, err := a.notifRepo.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	byID := map[string]notify.Channel{}
	for _, c := range stored {
		byID[c.ID] = c
	}
	seen := map[string]bool{}
	out := make([]notify.Channel, 0, len(body.Channels))
	for i, d := range body.Channels {
		c := notify.Channel{ID: d.ID, Kind: d.Kind, Name: d.Name, Enabled: d.Enabled, Events: d.Events, Config: d.Config}
		if c.ID == "" {
			c.ID = notify.NewID()
		}
		if seen[c.ID] {
			writeFieldErr(w, "duplicate channel id", c.ID, "channels["+strconv.Itoa(i)+"].id")
			return
		}
		seen[c.ID] = true
		if old, ok := byID[c.ID]; ok {
			c.KeepSecrets(old)
		} else if c.HasMaskedSecret() {
			writeFieldErr(w, "invalid secret", "a new channel cannot keep a stored secret", "channels["+strconv.Itoa(i)+"].config")
			return
		}
		if ve := c.Validate(); ve != nil {
			writeFieldErr(w, "invalid channel", ve.Detail, "channels["+strconv.Itoa(i)+"]."+ve.Field)
			return
		}
		out = append(out, c)
	}
	if err := a.notifRepo.Replace(r.Context(), out); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.notifications", activity.SourceSettings, activity.LevelInfo, "Notification channels changed",
		strconv.Itoa(len(out))+" configured")
	l, err := a.channelList(r)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// testChannel sends a test message through the stored channel at once.
func (a *API) testChannel(w http.ResponseWriter, r *http.Request) {
	if a.notifRepo == nil || a.disp == nil {
		writeErr(w, http.StatusNotImplemented, "notifications are not available", "")
		return
	}
	c, ok, err := a.notifRepo.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "channel not found", "")
		return
	}
	if err := a.disp.Test(r.Context(), c); err != nil {
		writeJSON(w, http.StatusBadGateway, errorBody{Error: "the test notification failed", Detail: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, struct {
		OK bool      `json:"ok"`
		At time.Time `json:"at"`
	}{true, time.Now()})
}
