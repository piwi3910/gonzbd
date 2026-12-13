package auth

import "net/http"

// Reauthenticate checks the signed-in user's current password, and the
// two-factor code too when they have two-factor codes on, before an action
// that reveals something secret (the backup key, GONZBD-161). A wrong answer
// counts against the account like a wrong sign-in does. It writes the refusal
// (403, or 429 when the account is blocked) and returns false when the user
// is not re-authenticated or there is no signed-in user.
func (s *Service) Reauthenticate(w http.ResponseWriter, r *http.Request, password, code string) bool {
	u, ok := FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusForbidden, "sign in again to do this")
		return false
	}
	return s.reauth(w, r, u, password, code, true)
}
