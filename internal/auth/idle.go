package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

// The idle timeout an admin sets (GONZBD-147): how long a session may sit
// unused before its next request is refused. It is one stored setting for the
// whole instance and applies to existing and new sessions at their next
// request, because a session's expiry is last use plus the current limit, not
// a date fixed at sign-in.
//
// "Keep me signed in" keeps its own limit (thirty days idle). The setting's
// longest finite value is also thirty days, so the two only differ for the
// shorter values; with "never" a remembered session never times out either.
// Sign-out, password reset, revoking a session and deleting a user remove the
// session row and so end sessions whatever the setting is.

const (
	settingIdleKey = "auth.idle_timeout"
	idleNever      = "never"
	// maxCookieAge caps the cookie lifetime: browsers clamp it to about 400
	// days anyway. The cookie is renewed whenever the session slides.
	maxCookieAge = 400 * 24 * time.Hour
	// neverExpiry is the stored expires_at horizon of a session that does
	// not time out; lookups ignore expires_at, it only serves listing and cleanup.
	neverExpiry = 100 * 365 * 24 * time.Hour
)

// idleValues maps the API value to its duration; 0 is "never".
var idleValues = map[string]time.Duration{
	"1d": 24 * time.Hour, "7d": 7 * 24 * time.Hour, "30d": 30 * 24 * time.Hour, idleNever: 0,
}

// IdleTimeoutChange describes an admin changing the idle timeout.
type IdleTimeoutChange struct {
	User     string
	From, To string
	IP       string
	Browser  string
}

// idleState holds the setting by its API name; "" means never set (the
// service's SessionTTL applies).
type idleState struct{ name atomic.Value }

func (i *idleState) get() string {
	v, _ := i.name.Load().(string)
	return v
}

// idleName is the API value of the current setting.
func (s *Service) idleName() string {
	if n := s.idle.get(); n != "" {
		return n
	}
	return "1d"
}

// loadIdle reads the stored setting once at start.
func (s *Service) loadIdle() {
	if s.st == nil {
		return
	}
	var v string
	if err := s.st.Read().QueryRow(`SELECT value FROM settings WHERE key = ?`, settingIdleKey).Scan(&v); err != nil {
		return
	}
	if _, ok := idleValues[v]; ok {
		s.idle.name.Store(v)
	}
}

// idleFor is the idle limit of a session; 0 means it never times out.
func (s *Service) idleFor(remember bool) time.Duration {
	n := s.idle.get()
	if n == idleNever {
		return 0
	}
	if remember {
		return s.rememberT
	}
	if n != "" {
		return idleValues[n]
	}
	return s.ttl
}

// expiryAfter is the stored expires_at for a session last used at t.
func (s *Service) expiryAfter(t time.Time, remember bool) time.Time {
	if d := s.idleFor(remember); d > 0 {
		return t.Add(d)
	}
	return t.Add(neverExpiry)
}

// cookieAge is the cookie max-age in seconds for a session.
func (s *Service) cookieAge(remember bool) int {
	d := s.idleFor(remember)
	if d <= 0 || d > maxCookieAge {
		d = maxCookieAge
	}
	return int(d.Seconds())
}

func (s *Service) idleRoutes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET /api/v1/auth/idle-timeout", http.HandlerFunc(s.getIdle))
	mux.Handle("PUT /api/v1/auth/idle-timeout", http.HandlerFunc(s.putIdle))
}

func (s *Service) getIdle(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"idleTimeout": s.idleName()})
}

// putIdle stores the setting. The middleware has already refused viewers.
func (s *Service) putIdle(w http.ResponseWriter, r *http.Request) {
	sess, ok := r.Context().Value(ctxKey{}).(sessionInfo)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var in struct {
		IdleTimeout string `json:"idleTimeout"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if _, ok := idleValues[in.IdleTimeout]; !ok {
		writeError(w, http.StatusBadRequest, `idleTimeout must be "1d", "7d", "30d" or "never"`)
		return
	}
	from, prev := s.idleName(), s.idle.get()
	// Apply first so the rewritten expiries use the new limit; a failed write
	// puts the old value back.
	s.idle.name.Store(in.IdleTimeout)
	err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(r.Context(),
			`INSERT INTO settings(key, value, updated_at) VALUES(?,?,?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			settingIdleKey, in.IdleTimeout, s.now().UTC().Format(timeFormat)); err != nil {
			return err
		}
		return s.rewriteExpiries(r, tx)
	})
	if err != nil {
		s.idle.name.Store(prev)
		s.fail(w, err)
		return
	}
	if s.onIdle != nil && from != in.IdleTimeout {
		s.onIdle(IdleTimeoutChange{User: sess.user.Username, From: from, To: in.IdleTimeout, IP: clientIP(r), Browser: BrowserLabel(r.UserAgent())})
	}
	writeJSON(w, http.StatusOK, map[string]string{"idleTimeout": in.IdleTimeout})
}

// rewriteExpiries recomputes every session's stored expiry from its last use
// under the current limit, so listing and cleanup agree with the new setting.
func (s *Service) rewriteExpiries(r *http.Request, tx *sql.Tx) error {
	rows, err := tx.QueryContext(r.Context(), `SELECT token_hash, last_seen, remember FROM auth_sessions`)
	if err != nil {
		return err
	}
	type upd struct{ th, exp string }
	var ups []upd
	for rows.Next() {
		var th, ls string
		var rem int
		if err := rows.Scan(&th, &ls, &rem); err != nil {
			_ = rows.Close()
			return err
		}
		seen, err := time.Parse(timeFormat, ls)
		if err != nil {
			continue
		}
		ups = append(ups, upd{th, s.expiryAfter(seen, rem == 1).UTC().Format(timeFormat)})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	for _, u := range ups {
		if _, err := tx.ExecContext(r.Context(), `UPDATE auth_sessions SET expires_at = ? WHERE token_hash = ?`, u.exp, u.th); err != nil {
			return err
		}
	}
	return nil
}
