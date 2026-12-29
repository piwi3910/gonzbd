package auth

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"net/http"
)

// RequireSession guards actions that expose secrets over GET, such as
// revealing an API key. It passes for any signed-in session that is still
// valid, as long as the request carries that session's CSRF token in
// X-CSRF-Token (state-changing methods get the CSRF check from Middleware
// anyway); a GET has no CSRF check of its own, so a cross-site page could
// otherwise read the secret. There is no sign-in age limit: a user who is
// signed in can see and copy the keys. Otherwise it writes the refusal and
// returns false.
func (s *Service) RequireSession(w http.ResponseWriter, r *http.Request) bool {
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
	var n int
	err := s.st.Read().QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM auth_sessions WHERE token_hash = ?`, sess.tokenHash).Scan(&n)
	if err != nil || n == 0 {
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			s.log.Error("auth: session lookup", "err", err)
		}
		writeError(w, http.StatusUnauthorized, "authentication required")
		return false
	}
	return true
}
