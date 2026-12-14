package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/piwi3910/gonzbd/internal/notify"
)

// notifLogRoutes registers the notification log (GONZBD-207): every event that
// fired and every delivery of it, for channels, webhooks and web push.
func (a *API) notifLogRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/notifications/log", a.getNotifLog)
	h("GET /api/v1/notifications/log/retention", a.getNotifRetention)
	h("PUT /api/v1/notifications/log/retention", a.putNotifRetention)
	h("POST /api/v1/notifications/log/deliveries/{id}/resend", a.resendDelivery)
	h("GET /api/v1/webhooks/history", a.webhookHistory)
}

func (a *API) logUnavailable(w http.ResponseWriter) bool {
	if a.nlog == nil {
		writeErr(w, http.StatusNotImplemented, "the notification log is not available", "")
		return true
	}
	return false
}

// logFilter reads the filter and paging parameters of a log request.
func logFilter(w http.ResponseWriter, r *http.Request) (notify.LogFilter, bool) {
	q := r.URL.Query()
	f := notify.LogFilter{Event: q.Get("event"), Target: q.Get("target"), Kind: q.Get("kind"), Result: q.Get("result")}
	switch f.Kind {
	case "", notify.TargetChannel, notify.TargetWebhook, notify.TargetPush:
	default:
		writeErr(w, http.StatusBadRequest, "invalid kind", "kind must be channel, webhook or push")
		return f, false
	}
	switch f.Result {
	case "", notify.StatusOK, notify.StatusFailed, notify.StatusRetrying, notify.StatusSkipped:
	default:
		writeErr(w, http.StatusBadRequest, "invalid result", "result must be ok, failed, retrying or skipped")
		return f, false
	}
	for _, p := range []struct {
		name string
		dst  *int64
	}{{"before", &f.Before}} {
		if v := q.Get(p.name); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 0 {
				writeErr(w, http.StatusBadRequest, "invalid "+p.name, p.name+" must be a log id")
				return f, false
			}
			*p.dst = n
		}
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 200 {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1..200")
			return f, false
		}
		f.Limit = n
	}
	return f, true
}

type logTarget struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Name   string `json:"name"`
	Method string `json:"method"`
}

// logTargets lists where deliveries can go now, for the filter menus.
func (a *API) logTargets(r *http.Request, kinds ...string) []logTarget {
	out := []logTarget{}
	for _, k := range kinds {
		switch k {
		case notify.TargetChannel:
			if a.notifRepo != nil {
				cs, _ := a.notifRepo.List(r.Context())
				for _, c := range cs {
					out = append(out, logTarget{notify.TargetChannel, c.ID, c.Name, c.Kind})
				}
			}
		case notify.TargetWebhook:
			if a.hooks != nil {
				ws, _ := a.hooks.List(r.Context())
				for _, w := range ws {
					out = append(out, logTarget{notify.TargetWebhook, w.ID, w.Name, "webhook"})
				}
			}
		case notify.TargetPush:
			out = append(out, logTarget{notify.TargetPush, "", "Web push", "push"})
		}
	}
	return out
}

func (a *API) getNotifLog(w http.ResponseWriter, r *http.Request) {
	if a.logUnavailable(w) {
		return
	}
	f, ok := logFilter(w, r)
	if !ok {
		return
	}
	evs, next, err := a.nlog.Events(r.Context(), f)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Events    []notify.LogEvent `json:"events"`
		Next      int64             `json:"next,omitempty"`
		EventKeys []string          `json:"event_keys"`
		Targets   []logTarget       `json:"targets"`
		Retention notify.Retention  `json:"retention"`
	}{evs, next, append(append([]string{}, notify.WebhookEvents...), "test"),
		a.logTargets(r, notify.TargetChannel, notify.TargetWebhook, notify.TargetPush), a.nlog.Retention(r.Context())})
}

func (a *API) webhookHistory(w http.ResponseWriter, r *http.Request) {
	if a.logUnavailable(w) {
		return
	}
	f, ok := logFilter(w, r)
	if !ok {
		return
	}
	f.Kind = notify.TargetWebhook
	f.Target = r.URL.Query().Get("webhook")
	ds, next, err := a.nlog.Deliveries(r.Context(), f)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Deliveries []notify.Delivery `json:"deliveries"`
		Next       int64             `json:"next,omitempty"`
		EventKeys  []string          `json:"event_keys"`
		Webhooks   []logTarget       `json:"webhooks"`
	}{ds, next, append(append([]string{}, notify.WebhookEvents...), "test"), a.logTargets(r, notify.TargetWebhook)})
}

func (a *API) getNotifRetention(w http.ResponseWriter, r *http.Request) {
	if a.logUnavailable(w) {
		return
	}
	writeJSON(w, http.StatusOK, a.nlog.Retention(r.Context()))
}

func (a *API) putNotifRetention(w http.ResponseWriter, r *http.Request) {
	if a.logUnavailable(w) {
		return
	}
	var in notify.Retention
	if !decodeBody(w, r, &in) {
		return
	}
	if err := a.nlog.SetRetention(r.Context(), in); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid retention", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a.nlog.Retention(r.Context()))
}

// resendDelivery queues a failed delivery again as a new attempt.
func (a *API) resendDelivery(w http.ResponseWriter, r *http.Request) {
	if a.logUnavailable(w) {
		return
	}
	if a.disp == nil {
		writeErr(w, http.StatusNotImplemented, "notifications are not available", "")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeErr(w, http.StatusBadRequest, "invalid delivery id", "")
		return
	}
	found, err := a.disp.Resend(r.Context(), id)
	switch {
	case errors.Is(err, notify.ErrNotResendable):
		writeErr(w, http.StatusConflict, "only a failed delivery can be sent again", "")
	case err != nil:
		a.fail(w, err)
	case !found:
		writeErr(w, http.StatusNotFound, "the delivery, its event or its destination no longer exists", "")
	default:
		writeJSON(w, http.StatusAccepted, struct {
			OK bool `json:"ok"`
		}{true})
	}
}
