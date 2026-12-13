package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Token-only kiosk users (GONZBD-151, GONZBD-ADR-13). A kiosk is a viewer for
// a wall display: it signs in with a token link instead of a password and has
// no password, passkey or two-factor codes.
//
// The token is "<user id>.<secret>" with 192 bits of randomness. It is shown
// once, when the account is created or the token rotated; only its SHA-256 is
// stored. Signing in compares the hashes in constant time. The link carries
// the token in its query string only so a person can open it; the page
// exchanges it for a session with a POST and removes it from the address, and
// the request log masks the "token" parameter.

const (
	signInPassword = "password"
	signInToken    = "token"

	pathTokenLogin = "/api/v1/auth/token" //nolint:gosec // URL path, not a credential
	tokenBytes     = 24
	maxTokenLen    = 128
)

var (
	errTokenOnly    = errors.New("a token-only account is a viewer and has no password or two-factor codes")
	errNotTokenOnly = errors.New("only a token-only account has a sign-in token")
)

func (s *Service) kioskRoutes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("POST /api/v1/users/{id}/token", http.HandlerFunc(s.rotateToken))
	mux.Handle("DELETE /api/v1/users/{id}/token", http.HandlerFunc(s.revokeToken))
	mux.Handle("POST "+pathTokenLogin, http.HandlerFunc(s.handleTokenLogin))
}

// newKioskToken returns a token for user id and the hash that is stored.
func newKioskToken(id int64) (token, hash string, err error) {
	b := make([]byte, tokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	token = strconv.FormatInt(id, 10) + "." + base64.RawURLEncoding.EncodeToString(b)
	return token, hashToken(token), nil
}

// parseToken returns the user id a token names.
func parseToken(tok string) (int64, bool) {
	if len(tok) == 0 || len(tok) > maxTokenLen {
		return 0, false
	}
	idPart, _, ok := strings.Cut(tok, ".")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(idPart, 10, 64)
	return id, err == nil && id > 0
}

func (s *Service) createKiosk(w http.ResponseWriter, r *http.Request, username, email string, role Role, password string) {
	for _, msg := range []string{checkUsername(username), checkEmail(email)} {
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
	}
	if role != RoleViewer {
		writeError(w, http.StatusBadRequest, errTokenOnly.Error())
		return
	}
	if password != "" {
		writeError(w, http.StatusBadRequest, "a token-only account has no password")
		return
	}
	now := s.now().UTC().Format(timeFormat)
	var id int64
	var token string
	err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM users WHERE username = ? COLLATE NOCASE`, username).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return errNameTaken
		}
		res, err := tx.ExecContext(r.Context(),
			`INSERT INTO users(username, email, password_hash, role, created_at, updated_at, token_only, token_set_at) VALUES(?,?,?,?,?,?,1,?)`,
			username, email, "", RoleViewer, now, now, now)
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		tok, hash, err := newKioskToken(id)
		if err != nil {
			return err
		}
		token = tok
		_, err = tx.ExecContext(r.Context(), `UPDATE users SET token_hash = ? WHERE id = ?`, hash, id)
		return err
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	u, err := scanUser(s.st.Read().QueryRowContext(r.Context(), userSelect+` WHERE id = ?`, id))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeToken(w, http.StatusCreated, u, token)
}

// writeToken answers with the account and its token, which is shown only here.
func writeToken(w http.ResponseWriter, code int, u UserInfo, token string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, code, struct {
		UserInfo
		Token      string `json:"token"`
		SignInPath string `json:"signInPath"`
	}{u, token, "/login?token=" + token})
}

// setToken replaces the token of the token-only user id with the one mk
// makes, or clears it when mk is nil, and ends every session of the account.
func (s *Service) setToken(ctx context.Context, id int64, mk func() (string, string, error)) (string, error) {
	var token string
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		var tokenOnly bool
		if err := tx.QueryRowContext(ctx, `SELECT token_only = 1 FROM users WHERE id = ?`, id).Scan(&tokenOnly); err != nil {
			return err
		}
		if !tokenOnly {
			return errNotTokenOnly
		}
		now := s.now().UTC().Format(timeFormat)
		hash, setAt := "", ""
		if mk != nil {
			tok, h, err := mk()
			if err != nil {
				return err
			}
			token, hash, setAt = tok, h, now
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET token_hash = ?, token_set_at = ?, updated_at = ? WHERE id = ?`, hash, setAt, now, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE user_id = ?`, id)
		return err
	})
	return token, err
}

func (s *Service) rotateToken(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "no such user")
		return
	}
	token, err := s.setToken(r.Context(), id, func() (string, string, error) { return newKioskToken(id) })
	if err != nil {
		s.fail(w, err)
		return
	}
	u, err := scanUser(s.st.Read().QueryRowContext(r.Context(), userSelect+` WHERE id = ?`, id))
	if err != nil {
		s.fail(w, err)
		return
	}
	s.limiter.resetAccount(tokenAcct(id))
	writeToken(w, http.StatusOK, u, token)
}

func (s *Service) revokeToken(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "no such user")
		return
	}
	if _, err := s.setToken(r.Context(), id, nil); err != nil {
		s.fail(w, err)
		return
	}
	u, err := scanUser(s.st.Read().QueryRowContext(r.Context(), userSelect+` WHERE id = ?`, id))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func tokenAcct(id int64) string { return fmt.Sprintf("token:%d", id) }

// handleTokenLogin exchanges a kiosk token for a session. The token travels
// in the body, never in an address a browser or a log would keep.
func (s *Service) handleTokenLogin(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(r) {
		writeError(w, http.StatusForbidden, "cross-site request rejected")
		return
	}
	ip := clientIP(r)
	if wait := s.limiter.blockedFor(ip); wait > 0 {
		w.Header().Set("Retry-After", fmt.Sprint(int(wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "too many failed attempts, try again later")
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if !decode(w, r, &req) {
		return
	}
	req.Token = strings.TrimSpace(req.Token)
	id, parsed := parseToken(req.Token)
	if parsed && s.accountBlocked(w, tokenAcct(id)) {
		return
	}
	var u User
	var role, stored string
	var tokenOnly bool
	known := false
	if parsed {
		err := s.st.Read().QueryRowContext(r.Context(),
			`SELECT id, username, role, token_only = 1, token_hash FROM users WHERE id = ?`, id).Scan(&u.ID, &u.Username, &role, &tokenOnly, &stored)
		switch {
		case err == nil:
			known = tokenOnly
		case !errors.Is(err, sql.ErrNoRows):
			s.log.Error("auth: token lookup", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	// Constant-time compare of the hashes; an unknown or revoked account
	// compares against a value nothing can match.
	want := stored
	if !known || want == "" {
		want = strings.Repeat("0", len(hashToken("")))
	}
	match := subtle.ConstantTimeCompare([]byte(hashToken(req.Token)), []byte(want)) == 1
	if !known || stored == "" || !match {
		s.limiter.fail(ip)
		if known {
			s.limiter.failAccount(tokenAcct(id))
		}
		s.signedIn(r, "(sign-in token)", false)
		writeError(w, http.StatusUnauthorized, "that sign-in link is not valid")
		return
	}
	u.Role, u.TokenOnly = RoleViewer, true
	s.limiter.resetAccount(tokenAcct(id))
	s.signedIn(r, u.Username, true)
	// A kiosk stays signed in: it is a display nobody types a password into.
	s.startSession(w, r, u, true)
}
