package api

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/auth"
	"github.com/piwi3910/gonzbd/internal/notify"
)

// pushRoutes registers Web Push (GONZBD-139): the VAPID public key, the
// subscribed devices and the push settings with quiet hours.
func (a *API) pushRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/push/vapid-key", a.getVAPIDKey)
	h("GET /api/v1/push/subscriptions", a.listPushSubs)
	h("POST /api/v1/push/subscriptions", a.addPushSub)
	h("DELETE /api/v1/push/subscriptions/{id}", a.deletePushSub)
	h("GET /api/v1/push/settings", a.getPushSettings)
	h("PUT /api/v1/push/settings", a.putPushSettings)
	h("POST /api/v1/push/test", a.testPush)
}

func (a *API) pushUnavailable(w http.ResponseWriter) bool {
	if a.push == nil {
		writeErr(w, http.StatusNotImplemented, "push notifications are not available", "")
		return true
	}
	return false
}

// getVAPIDKey returns the application server key a browser subscribes with;
// the key pair is made on first use.
func (a *API) getVAPIDKey(w http.ResponseWriter, r *http.Request) {
	if a.pushUnavailable(w) {
		return
	}
	k, err := a.push.Keys(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		PublicKey string `json:"public_key"`
	}{k.Public()})
}

type pushSubDTO struct {
	// ID is the first 16 hex characters of the SHA-256 of the endpoint.
	ID     string `json:"id"`
	Device string `json:"device"`
	// EndpointHost names the push service; the endpoint itself is a
	// capability URL and is never returned.
	EndpointHost string    `json:"endpoint_host"`
	CreatedAt    time.Time `json:"created_at"`
	LastAt       time.Time `json:"last_at,omitzero"`
	LastOK       bool      `json:"last_ok"`
	LastError    string    `json:"last_error,omitempty"`
}

func toPushSubDTO(p notify.PushSub) pushSubDTO {
	host := ""
	if u, err := url.Parse(p.Endpoint); err == nil {
		host = u.Host
	}
	return pushSubDTO{ID: p.ID, Device: p.Device, EndpointHost: host, CreatedAt: p.CreatedAt, LastAt: p.LastAt, LastOK: p.LastOK, LastError: p.LastError}
}

func (a *API) listPushSubs(w http.ResponseWriter, r *http.Request) {
	if a.pushUnavailable(w) {
		return
	}
	subs, err := a.push.Subs(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]pushSubDTO, len(subs))
	for i, p := range subs {
		out[i] = toPushSubDTO(p)
	}
	writeJSON(w, http.StatusOK, struct {
		Subscriptions []pushSubDTO `json:"subscriptions"`
	}{out})
}

// addPushSub stores the subscription of a browser (PushSubscription.toJSON
// plus a device name). Subscribing again from the same browser replaces it.
func (a *API) addPushSub(w http.ResponseWriter, r *http.Request) {
	if a.pushUnavailable(w) {
		return
	}
	var in struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
		Device string `json:"device"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	sub := notify.PushSub{Endpoint: in.Endpoint, P256dh: in.Keys.P256dh, Auth: in.Keys.Auth, Device: in.Device}
	if u, ok := auth.FromContext(r.Context()); ok {
		sub.UserID = u.ID // GONZBD-239: the buttons of its notifications act as this user
	}
	if ve := sub.Validate(); ve != nil {
		writeFieldErr(w, "invalid subscription", ve.Detail, ve.Field)
		return
	}
	if err := a.push.Upsert(r.Context(), sub); errors.Is(err, notify.ErrTooMany) {
		writeErr(w, http.StatusConflict, "too many devices", "at most "+strconv.Itoa(notify.MaxPushSubscriptions)+" devices; remove one first")
		return
	} else if err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.push", activity.SourceSettings, activity.LevelInfo, "Push enabled on "+sub.Device, "")
	saved, ok, err := a.push.Sub(r.Context(), sub.ID)
	if err != nil || !ok {
		a.fail(w, errors.Join(err, errors.New("the subscription vanished")))
		return
	}
	writeJSON(w, http.StatusCreated, toPushSubDTO(saved))
}

func (a *API) deletePushSub(w http.ResponseWriter, r *http.Request) {
	if a.pushUnavailable(w) {
		return
	}
	p, ok, err := a.push.Sub(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	if !ok {
		writeErr(w, http.StatusNotFound, "subscription not found", "")
		return
	}
	if _, err := a.push.DeleteSub(r.Context(), p.ID); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.push", activity.SourceSettings, activity.LevelInfo, "Push removed from "+p.Device, "")
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) getPushSettings(w http.ResponseWriter, r *http.Request) {
	if a.pushUnavailable(w) {
		return
	}
	s, err := a.push.Settings(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pushSettingsOut{PushSettings: s, AllEvents: notify.Events})
}

type pushSettingsOut struct {
	notify.PushSettings
	// AllEvents lists the events push can be sent for.
	AllEvents []string `json:"all_events"`
}

// putPushSettings changes the push settings; fields not sent keep their value.
func (a *API) putPushSettings(w http.ResponseWriter, r *http.Request) {
	if a.pushUnavailable(w) {
		return
	}
	s, err := a.push.Settings(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	if !decodeBody(w, r, &s) {
		return
	}
	if ve := s.Validate(); ve != nil {
		writeFieldErr(w, "invalid push settings", ve.Detail, ve.Field)
		return
	}
	if err := a.push.SetSettings(r.Context(), s); err != nil {
		a.fail(w, err)
		return
	}
	a.note(r, "settings.push", activity.SourceSettings, activity.LevelInfo, "Push settings changed", "")
	writeJSON(w, http.StatusOK, pushSettingsOut{PushSettings: s, AllEvents: notify.Events})
}

// testPush sends a test push to every subscribed device.
func (a *API) testPush(w http.ResponseWriter, r *http.Request) {
	if a.pushUnavailable(w) {
		return
	}
	if a.disp == nil {
		writeErr(w, http.StatusNotImplemented, "push notifications are not available", "")
		return
	}
	sent, failed, err := a.disp.TestPush(r.Context())
	switch {
	case errors.Is(err, notify.ErrPushOff):
		writeErr(w, http.StatusConflict, "no device is subscribed", "enable push on a device first")
	case err != nil:
		a.fail(w, err)
	default:
		writeJSON(w, http.StatusOK, struct {
			Sent   int `json:"sent"`
			Failed int `json:"failed"`
		}{sent, failed})
	}
}
