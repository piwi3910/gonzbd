package notify

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzo/internal/lazyre"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/webpush"
)

// Web Push (GONZBD-139): browsers subscribe with the VAPID public key and the
// dispatcher pushes to them from the main process.

// MaxPushSubscriptions bounds the subscribed devices.
const MaxPushSubscriptions = 20

// PushSettings are the push options. Quiet hours live here until the user
// preferences of GONZBD-140 exist.
type PushSettings struct {
	// Enabled switches every push off without forgetting the devices.
	Enabled bool `json:"enabled"`
	// QuietStart and QuietEnd are "HH:MM"; both empty means no quiet hours.
	// The window may cross midnight. job.failed is pushed anyway.
	QuietStart string `json:"quiet_start"`
	QuietEnd   string `json:"quiet_end"`
	// TZ is the IANA zone the window is read in; empty is the server's.
	TZ string `json:"tz"`
	// Events lists the events that push.
	Events []string `json:"events"`
}

var clock = lazyre.New(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// Validate checks the settings and normalises them.
func (s *PushSettings) Validate() *ValidationError {
	bad := func(field, detail string) *ValidationError { return &ValidationError{Field: field, Detail: detail} }
	if (s.QuietStart == "") != (s.QuietEnd == "") {
		return bad("quiet_start", "set both the start and the end of the quiet hours, or neither")
	}
	for f, v := range map[string]string{"quiet_start": s.QuietStart, "quiet_end": s.QuietEnd} {
		if v != "" && !clock.MatchString(v) {
			return bad(f, "use 24-hour HH:MM")
		}
	}
	if s.TZ != "" {
		if _, err := time.LoadLocation(s.TZ); err != nil || len(s.TZ) > 64 {
			return bad("tz", "unknown time zone")
		}
	}
	for _, e := range s.Events {
		if !slices.Contains(Events, e) {
			return bad("events", "unknown event "+e)
		}
	}
	if s.Events == nil {
		s.Events = []string{}
	}
	s.Events = dedupe(s.Events)
	return nil
}

func minutes(hhmm string) int {
	var h, m int
	_, _ = fmt.Sscanf(hhmm, "%d:%d", &h, &m)
	return h*60 + m
}

// Quiet reports whether now falls inside the quiet hours.
func (s PushSettings) Quiet(now time.Time) bool {
	if s.QuietStart == "" || s.QuietEnd == "" || s.QuietStart == s.QuietEnd {
		return false
	}
	if loc, err := time.LoadLocation(s.TZ); s.TZ != "" && err == nil {
		now = now.In(loc)
	} else {
		now = now.In(time.Local)
	}
	m, from, to := now.Hour()*60+now.Minute(), minutes(s.QuietStart), minutes(s.QuietEnd)
	if from < to {
		return m >= from && m < to
	}
	return m >= from || m < to
}

// PushSub is one subscribed device.
type PushSub struct {
	ID       string
	Endpoint string
	P256dh   string
	Auth     string
	Device   string
	// UserID is the user whose browser subscribed; 0 for a device that subscribed before
	// notification actions (GONZBD-239) existed.
	UserID    int64
	CreatedAt time.Time
	LastAt    time.Time
	LastOK    bool
	LastError string
}

// SubID is the id of the subscription at endpoint: the first 16 hex
// characters of its SHA-256, so a browser can find its own entry.
func SubID(endpoint string) string {
	sum := sha256.Sum256([]byte(endpoint))
	return hex.EncodeToString(sum[:8])
}

// Validate checks a subscription a browser sent.
func (p *PushSub) Validate() *ValidationError {
	bad := func(field, detail string) *ValidationError { return &ValidationError{Field: field, Detail: detail} }
	u, err := url.Parse(p.Endpoint)
	if err != nil || u.Host == "" || u.Scheme != "https" || len(p.Endpoint) > 1024 {
		return bad("endpoint", "must be an https URL of at most 1024 characters")
	}
	if err := (webpush.Subscription{Endpoint: p.Endpoint, P256dh: p.P256dh, Auth: p.Auth}).Validate(); err != nil {
		f := "keys.p256dh"
		if strings.HasPrefix(err.Error(), "auth") {
			f = "keys.auth"
		}
		return bad(f, err.Error())
	}
	p.Device = strings.TrimSpace(p.Device)
	if p.Device == "" {
		p.Device = "Unnamed device"
	}
	if utf8.RuneCountInString(p.Device) > 60 {
		return bad("device", "at most 60 characters")
	}
	p.ID = SubID(p.Endpoint)
	return nil
}

// PushRepo stores the VAPID keys, the push settings and the subscriptions.
type PushRepo struct{ st *store.Store }

// NewPushRepo returns a PushRepo on st.
func NewPushRepo(st *store.Store) *PushRepo { return &PushRepo{st: st} }

// Keys returns the VAPID key pair, making and storing one on first use.
func (r *PushRepo) Keys(ctx context.Context) (*webpush.Keys, error) {
	var priv string
	if err := r.st.Read().QueryRowContext(ctx, `SELECT vapid_private FROM push_settings WHERE id = 1`).Scan(&priv); err != nil {
		return nil, fmt.Errorf("notify: read VAPID key: %w", err)
	}
	if priv != "" {
		return webpush.ParseKeys(priv)
	}
	var keys *webpush.Keys
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		// Another request may have made it between the read and this write.
		if err := tx.QueryRowContext(ctx, `SELECT vapid_private FROM push_settings WHERE id = 1`).Scan(&priv); err != nil {
			return err
		}
		if priv != "" {
			var err error
			keys, err = webpush.ParseKeys(priv)
			return err
		}
		k, err := webpush.GenerateKeys()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE push_settings SET vapid_public = ?, vapid_private = ? WHERE id = 1`, k.Public(), k.Private()); err != nil {
			return err
		}
		keys = k
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("notify: make VAPID key: %w", err)
	}
	return keys, nil
}

// Settings returns the push settings.
func (r *PushRepo) Settings(ctx context.Context) (PushSettings, error) {
	var s PushSettings
	var en int
	var evs string
	err := r.st.Read().QueryRowContext(ctx, `SELECT enabled, quiet_start, quiet_end, tz, events FROM push_settings WHERE id = 1`).
		Scan(&en, &s.QuietStart, &s.QuietEnd, &s.TZ, &evs)
	if err != nil {
		return s, fmt.Errorf("notify: read push settings: %w", err)
	}
	s.Enabled = en != 0
	if json.Unmarshal([]byte(evs), &s.Events) != nil || s.Events == nil {
		s.Events = []string{}
	}
	return s, nil
}

// SetSettings stores the push settings.
func (r *PushRepo) SetSettings(ctx context.Context, s PushSettings) error {
	evs, _ := json.Marshal(s.Events)
	en := 0
	if s.Enabled {
		en = 1
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE push_settings SET enabled = ?, quiet_start = ?, quiet_end = ?, tz = ?, events = ? WHERE id = 1`,
			en, s.QuietStart, s.QuietEnd, s.TZ, string(evs))
		return err
	})
}

// Subs lists the subscriptions, oldest first.
func (r *PushRepo) Subs(ctx context.Context) ([]PushSub, error) {
	rows, err := r.st.Read().QueryContext(ctx,
		`SELECT id, endpoint, p256dh, auth, device, user_id, created_at, last_at, last_ok, last_error FROM push_subscriptions ORDER BY created_at, rowid`)
	if err != nil {
		return nil, fmt.Errorf("notify: list subscriptions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []PushSub{}
	for rows.Next() {
		var p PushSub
		var created, last string
		var ok int
		if err := rows.Scan(&p.ID, &p.Endpoint, &p.P256dh, &p.Auth, &p.Device, &p.UserID, &created, &last, &ok, &p.LastError); err != nil {
			return nil, err
		}
		p.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
		p.LastAt, _ = time.Parse(time.RFC3339Nano, last)
		p.LastOK = ok != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

// Sub returns one subscription; ok is false when there is none.
func (r *PushRepo) Sub(ctx context.Context, id string) (PushSub, bool, error) {
	all, err := r.Subs(ctx)
	if err != nil {
		return PushSub{}, false, err
	}
	for _, p := range all {
		if p.ID == id {
			return p, true, nil
		}
	}
	return PushSub{}, false, nil
}

// Upsert stores a subscription; subscribing again from the same browser
// replaces its keys and name. It returns ErrTooMany at MaxPushSubscriptions.
func (r *PushRepo) Upsert(ctx context.Context, p PushSub) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		var exists, n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM push_subscriptions WHERE id = ?`, p.ID).Scan(&exists); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM push_subscriptions`).Scan(&n); err != nil {
			return err
		}
		if exists == 0 && n >= MaxPushSubscriptions {
			return ErrTooMany
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO push_subscriptions(id, endpoint, p256dh, auth, device, user_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET endpoint = excluded.endpoint, p256dh = excluded.p256dh, auth = excluded.auth, device = excluded.device, user_id = excluded.user_id`,
			p.ID, p.Endpoint, p.P256dh, p.Auth, p.Device, p.UserID, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
}

// DeleteSub removes a subscription; false means there was none.
func (r *PushRepo) DeleteSub(ctx context.Context, id string) (bool, error) {
	found := false
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE id = ?`, id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		found = n > 0
		return nil
	})
	return found, err
}

// SetSubResult records the outcome of a push to a device.
func (r *PushRepo) SetSubResult(ctx context.Context, id string, ok bool, errText string) error {
	n := 0
	if ok {
		n = 1
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE push_subscriptions SET last_at = ?, last_ok = ?, last_error = ? WHERE id = ?`,
			time.Now().UTC().Format(time.RFC3339Nano), n, errText, id)
		return err
	})
}

// PushMessage is the JSON the service worker receives (the decrypted body).
type PushMessage struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	// URL is a hash route the click opens, relative to the app root.
	URL   string `json:"url"`
	Event string `json:"event"`
	// Tag lets a newer notification replace an older one about the same thing.
	Tag string `json:"tag,omitempty"`
	// Actions are the buttons of the notification (GONZBD-239); none for a device or a user
	// that may not act.
	Actions []PushAction `json:"actions,omitempty"`
}

// PushFor builds the push message of an event.
func PushFor(m Message) PushMessage {
	m = Texted(m)
	p := PushMessage{Title: m.Title, Body: m.Detail, Event: m.Type, URL: "#/activity", Tag: m.Type}
	if m.TargetType == "job" && m.TargetID != "" {
		p.URL = "#/job/" + url.PathEscape(m.TargetID)
		p.Tag = "job-" + m.TargetID
	} else if m.Type == EventJobHeld {
		p.URL, p.Tag = "#/downloads", "job-held" // a summary of several jobs
	}
	return p
}

// newPushClient is the HTTP client for push services, which never redirect.
func newPushClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = netdns.Dial(&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second})
	return &http.Client{
		Transport:     tr,
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// ErrPushOff is returned when there is nothing to push to.
var ErrPushOff = errors.New("notify: no device is subscribed")
