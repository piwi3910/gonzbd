package auth

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"net/http"
	"time"
)

// FreshWindow is how recently a session must have been created (signed in)
// to reveal secrets.
const FreshWindow = 10 * time.Minute

// RequireFresh guards actions that expose secrets over GET. It passes only
// when the request has a session that signed in within maxAge and carries
// that session's CSRF token in X-CSRF-Token (state-changing methods get the
// CSRF check from Middleware anyway). Otherwise it writes the refusal and
// returns false: 403 with a message telling the user to sign in again.
func (s *Service) RequireFresh(w http.ResponseWriter, r *http.Request, maxAge time.Duration) bool {
	sess, ok := r.Context().Value(ctxKey{}).(sessionInfo)
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return false
	}
	got := r.Header.Get(CSRFHeader)
	if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(sess.csrf)) != 1 {
		writeError(w, http.StatusForbidden, "invalid CSRF token")
		return false
	}
	var created string
	err := s.st.Read().QueryRowContext(r.Context(),
		`SELECT created_at FROM auth_sessions WHERE token_hash = ?`, sess.tokenHash).Scan(&created)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			s.log.Error("auth: session age", "err", err)
		}
		writeError(w, http.StatusUnauthorized, "authentication required")
		return false
	}
	at, err := time.Parse(timeFormat, created)
	if err != nil || s.now().Sub(at) > maxAge {
		writeError(w, http.StatusForbidden, "recent sign-in required: sign in again to reveal secrets")
		return false
	}
	return true
}
