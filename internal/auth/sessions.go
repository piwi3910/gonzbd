package auth

import (
	"database/sql"
	"net/http"

	"github.com/piwi3910/gonzbd/internal/owner"
)

// The signed-in user's own sessions: where they are signed in, and a way to
// sign any of them out. Revoking deletes the row, so that browser's next
// request is refused.

type sessionItem struct {
	ID         string `json:"id"`
	Device     string `json:"device"`
	IP         string `json:"ip"`
	CreatedAt  string `json:"createdAt"`
	LastSeenAt string `json:"lastSeenAt"`
	Current    bool   `json:"current"`
	Remember   bool   `json:"remember"`
}

func (s *Service) sessionsRoutes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET /api/v1/sessions", http.HandlerFunc(s.listSessions))
	mux.Handle("DELETE /api/v1/sessions/{id}", http.HandlerFunc(s.revokeSession))
}

// SessionValid reports whether the request still carries a live session. Long
// lived responses (the event stream) re-run it so that revoking a session, a
// password reset or deleting the user ends them. Like any request it slides
// the idle expiry.
func (s *Service) SessionValid(r *http.Request) bool {
	if secret, inHeader := bearer(r); secret != "" && s.credentialValid(r, secret, inHeader) {
		return true // a token or key stream (GONZBD-214)
	}
	sess, ok := s.lookupSession(r)
	// A stream the account's role changed under ends too, so that the stream reconnects with the
	// view of the new role: a user made admin sees more, an admin made user must stop seeing it
	// (GONZBD-241).
	return ok && actorOf(sess.user) == owner.From(r.Context())
}

func (s *Service) listSessions(w http.ResponseWriter, r *http.Request) {
	sess, ok := r.Context().Value(ctxKey{}).(sessionInfo)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	rows, err := s.st.Read().QueryContext(r.Context(),
		`SELECT session_id, device, ip, created_at, last_seen, remember FROM auth_sessions
		 WHERE user_id = ? AND expires_at > ? ORDER BY last_seen DESC LIMIT 200`,
		sess.user.ID, s.now().UTC().Format(timeFormat))
	if err != nil {
		s.fail(w, err)
		return
	}
	defer func() { _ = rows.Close() }()
	out := []sessionItem{}
	for rows.Next() {
		var it sessionItem
		var rem int
		if err := rows.Scan(&it.ID, &it.Device, &it.IP, &it.CreatedAt, &it.LastSeenAt, &rem); err != nil {
			s.fail(w, err)
			return
		}
		it.Remember, it.Current = rem == 1, it.ID == sess.sessionID
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func (s *Service) revokeSession(w http.ResponseWriter, r *http.Request) {
	sess, ok := r.Context().Value(ctxKey{}).(sessionInfo)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var n int64
	err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		res, err := tx.ExecContext(r.Context(), `DELETE FROM auth_sessions WHERE session_id = ? AND user_id = ?`, r.PathValue("id"), sess.user.ID)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		return nil
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	if n == 0 {
		writeError(w, http.StatusNotFound, "no such session")
		return
	}
	if r.PathValue("id") == sess.sessionID {
		http.SetCookie(w, s.cookie(r, "", -1))
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
