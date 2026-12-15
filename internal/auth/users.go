package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/owner"
)

// The user list and its management. The routes carry no role check of their
// own: Middleware lets only admins past a read of /api/v1/users and refuses
// every write to a viewer.

// UserInfo is how the API describes a user. It never carries a secret.
type UserInfo struct {
	ID         int64   `json:"id"`
	Username   string  `json:"username"`
	Email      string  `json:"email"`
	Role       Role    `json:"role"`
	TOTP       bool    `json:"totp"`
	Passkeys   int     `json:"passkeys"`
	CreatedAt  string  `json:"createdAt"`
	LastSeenAt *string `json:"lastSeenAt"`
	// TokenOnly marks a kiosk account: a viewer that signs in with a token
	// link and has no password, passkey or two-factor codes. HasToken is
	// false once its token was revoked. LastSignInAt is the last sign-in.
	TokenOnly    bool    `json:"tokenOnly"`
	HasToken     bool    `json:"hasToken"`
	LastSignInAt *string `json:"lastSignInAt"`
	// AllowedCategories are the categories a user of the user role may add jobs to (GONZBD-241),
	// "*" being the default category; empty for the other roles.
	AllowedCategories []string `json:"allowedCategories"`
}

var (
	errLastAdmin = errors.New("there must be at least one admin")
	errNoUser    = errors.New("no such user")
	errNameTaken = errors.New("that username is taken")
)

const userSelect = `SELECT id, username, email, role, totp_secret <> '', (SELECT COUNT(*) FROM passkeys WHERE user_id = users.id),
	created_at, last_seen_at, token_only = 1, token_hash <> '', last_signin_at FROM users`

type rowScanner interface{ Scan(dest ...any) error }

func scanUser(row rowScanner) (UserInfo, error) {
	var u UserInfo
	var role, seen, signedIn string
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &role, &u.TOTP, &u.Passkeys, &u.CreatedAt, &seen,
		&u.TokenOnly, &u.HasToken, &signedIn); err != nil {
		return u, err
	}
	if signedIn != "" {
		u.LastSignInAt = &signedIn
	}
	u.Role = Role(role)
	u.AllowedCategories = []string{}
	if seen != "" {
		u.LastSeenAt = &seen
	}
	return u, nil
}

// withCategories fills in the allowed categories of the user role.
func (s *Service) withCategories(ctx context.Context, u *UserInfo) error {
	if u.Role != RoleUser {
		return nil
	}
	cats, err := s.cats.Allowed(ctx, u.ID)
	u.AllowedCategories = cats
	return err
}

func (s *Service) usersRoutes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET /api/v1/users", http.HandlerFunc(s.listUsers))
	mux.Handle("POST /api/v1/users", http.HandlerFunc(s.createUser))
	mux.Handle("PATCH /api/v1/users/{id}", http.HandlerFunc(s.updateUser))
	mux.Handle("DELETE /api/v1/users/{id}", http.HandlerFunc(s.deleteUser))
	s.kioskRoutes(mux)
}

func (s *Service) listUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := s.st.Read().QueryContext(r.Context(), userSelect+` ORDER BY id`)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer func() { _ = rows.Close() }()
	out := []UserInfo{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			s.fail(w, err)
			return
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		s.fail(w, err)
		return
	}
	all, err := s.cats.AllowedAll(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	for i := range out {
		if out[i].Role == RoleUser && all[out[i].ID] != nil {
			out[i].AllowedCategories = all[out[i].ID]
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": out})
}

func (s *Service) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errLastAdmin), errors.Is(err, errNameTaken), errors.Is(err, errTokenOnly), errors.Is(err, errNotTokenOnly):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, errNoUser), errors.Is(err, sql.ErrNoRows):
		writeError(w, http.StatusNotFound, "no such user")
	default:
		s.log.Error("auth: users", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func validRole(r Role) bool { return r == RoleAdmin || r == RoleUser || r == RoleViewer }

const errRole = "role must be admin, user or viewer"

// checkCategories trims and checks the allowed categories of a request.
func checkCategories(in []string) ([]string, string) {
	if len(in) > 200 {
		return nil, "at most 200 allowed categories"
	}
	out := make([]string, 0, len(in))
	for _, c := range in {
		c = strings.TrimSpace(c)
		if len(c) > 100 || strings.ContainsAny(c, "/\\\x00") || strings.ContainsFunc(c, func(r rune) bool { return r < ' ' || r == 0x7f }) {
			return nil, "an allowed category is a category name: at most 100 characters, no slashes or control characters"
		}
		out = append(out, c)
	}
	return out, ""
}

func checkEmail(e string) string {
	if len(e) > 254 || strings.ContainsAny(e, "\r\n\t") {
		return "email is not valid"
	}
	return ""
}

func (s *Service) createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     Role   `json:"role"`
		// SignIn is "password" (the default) or "token": a kiosk account that
		// signs in with a token link instead of a password.
		SignIn string `json:"signIn"`
		// AllowedCategories are the categories a user of the user role may use; absent gives
		// the default category only (GONZBD-241).
		AllowedCategories *[]string `json:"allowedCategories"`
	}
	if !decode(w, r, &req) {
		return
	}
	req.Username, req.Email = strings.TrimSpace(req.Username), strings.TrimSpace(req.Email)
	if req.SignIn == signInToken {
		s.createKiosk(w, r, req.Username, req.Email, req.Role, req.Password)
		return
	}
	if req.SignIn != "" && req.SignIn != signInPassword {
		writeError(w, http.StatusBadRequest, "signIn must be password or token")
		return
	}
	for _, msg := range []string{checkUsername(req.Username), checkPassword(req.Password), checkEmail(req.Email)} {
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
	}
	if !validRole(req.Role) {
		writeError(w, http.StatusBadRequest, errRole)
		return
	}
	cats := []string{owner.DefaultCategory}
	if req.AllowedCategories != nil {
		var msg string
		if cats, msg = checkCategories(*req.AllowedCategories); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		s.fail(w, err)
		return
	}
	now := s.now().UTC().Format(timeFormat)
	var id int64
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM users WHERE username = ? COLLATE NOCASE`, req.Username).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return errNameTaken
		}
		res, err := tx.ExecContext(r.Context(),
			`INSERT INTO users(username, email, password_hash, role, created_at, updated_at, password_changed_at) VALUES(?,?,?,?,?,?,?)`,
			req.Username, req.Email, hash, req.Role, now, now, now)
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		if err != nil || req.Role != RoleUser {
			return err
		}
		return setCategoriesTx(r.Context(), tx, id, cats)
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	u, err := scanUser(s.st.Read().QueryRowContext(r.Context(), userSelect+` WHERE id = ?`, id))
	if err == nil {
		err = s.withCategories(r.Context(), &u)
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

func userID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

// adminCount counts admins other than skip inside tx.
func adminCount(ctx context.Context, tx *sql.Tx, skip int64) (int, error) {
	var n int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin' AND id <> ?`, skip).Scan(&n)
	return n, err
}

func (s *Service) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "no such user")
		return
	}
	var req struct {
		Role      *Role   `json:"role"`
		Email     *string `json:"email"`
		Password  *string `json:"password"`
		ResetTOTP bool    `json:"resetTotp"`
		// AllowedCategories replaces the categories of a user of the user role (GONZBD-241).
		AllowedCategories *[]string `json:"allowedCategories"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Role != nil && !validRole(*req.Role) {
		writeError(w, http.StatusBadRequest, errRole)
		return
	}
	var cats []string
	if req.AllowedCategories != nil {
		var msg string
		if cats, msg = checkCategories(*req.AllowedCategories); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
	}
	if req.Email != nil {
		e := strings.TrimSpace(*req.Email)
		req.Email = &e
		if msg := checkEmail(e); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
	}
	var hash string
	if req.Password != nil {
		if msg := checkPassword(*req.Password); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		h, err := hashPassword(*req.Password)
		if err != nil {
			s.fail(w, err)
			return
		}
		hash = h
	}
	now := s.now().UTC().Format(timeFormat)
	err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var role string
		var tokenOnly bool
		if err := tx.QueryRowContext(r.Context(), `SELECT role, token_only = 1 FROM users WHERE id = ?`, id).Scan(&role, &tokenOnly); err != nil {
			return err
		}
		// A token-only account is a viewer for good and has no password or
		// two-factor codes to set or reset.
		if tokenOnly && ((req.Role != nil && *req.Role != RoleViewer) || req.Password != nil || req.ResetTOTP) {
			return errTokenOnly
		}
		if req.Role != nil && Role(role) == RoleAdmin && *req.Role != RoleAdmin {
			if n, err := adminCount(r.Context(), tx, id); err != nil {
				return err
			} else if n == 0 {
				return errLastAdmin
			}
		}
		if req.Role != nil {
			if _, err := tx.ExecContext(r.Context(), `UPDATE users SET role = ?, updated_at = ? WHERE id = ?`, *req.Role, now, id); err != nil {
				return err
			}
			// A user made a user starts with the default category, unless the request names others.
			if *req.Role == RoleUser && Role(role) != RoleUser && req.AllowedCategories == nil {
				if err := setCategoriesTx(r.Context(), tx, id, []string{owner.DefaultCategory}); err != nil {
					return err
				}
			}
		}
		if req.AllowedCategories != nil {
			if err := setCategoriesTx(r.Context(), tx, id, cats); err != nil {
				return err
			}
		}
		if req.Email != nil {
			if _, err := tx.ExecContext(r.Context(), `UPDATE users SET email = ?, updated_at = ? WHERE id = ?`, *req.Email, now, id); err != nil {
				return err
			}
		}
		if req.ResetTOTP {
			if _, err := tx.ExecContext(r.Context(),
				`UPDATE users SET totp_secret = '', totp_pending = '', totp_last_step = 0, recovery_codes = '[]', updated_at = ? WHERE id = ?`, now, id); err != nil {
				return err
			}
		}
		if req.ResetTOTP || req.Password != nil {
			// A reset is how an account is taken back, so nothing that signed
			// in before it survives: passkeys (one registered from a stolen
			// session would outlive the reset) and every session.
			for _, q := range []string{`DELETE FROM passkeys WHERE user_id = ?`, `DELETE FROM auth_sessions WHERE user_id = ?`} {
				if _, err := tx.ExecContext(r.Context(), q, id); err != nil {
					return err
				}
			}
		}
		if req.Password != nil {
			if _, err := tx.ExecContext(r.Context(),
				`UPDATE users SET password_hash = ?, updated_at = ?, password_changed_at = ? WHERE id = ?`, hash, now, now, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	u, err := scanUser(s.st.Read().QueryRowContext(r.Context(), userSelect+` WHERE id = ?`, id))
	if err == nil {
		err = s.withCategories(r.Context(), &u)
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// setCategoriesTx replaces the allowed categories of a user inside tx.
func setCategoriesTx(ctx context.Context, tx *sql.Tx, id int64, cats []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM user_categories WHERE user_id = ?`, id); err != nil {
		return err
	}
	for _, c := range cats {
		if c == "" {
			c = owner.DefaultCategory
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO user_categories(user_id, category) VALUES (?, ?) ON CONFLICT DO NOTHING`, id, c); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(r)
	if !ok {
		writeError(w, http.StatusNotFound, "no such user")
		return
	}
	err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var role string
		if err := tx.QueryRowContext(r.Context(), `SELECT role FROM users WHERE id = ?`, id).Scan(&role); err != nil {
			return err
		}
		if Role(role) == RoleAdmin {
			if n, err := adminCount(r.Context(), tx, id); err != nil {
				return err
			} else if n == 0 {
				return errLastAdmin
			}
		}
		for _, q := range []string{
			`DELETE FROM auth_sessions WHERE user_id = ?`, `DELETE FROM passkeys WHERE user_id = ?`,
			// The jobs of a deleted user stay, with the system as owner (GONZBD-ADR-20); the keys and
			// tokens it owned and its allowed categories go with it (ON DELETE CASCADE).
			`UPDATE jobs SET owner_id = 0 WHERE owner_id = ?`,
			`DELETE FROM push_subscriptions WHERE user_id = ?`,
			`DELETE FROM users WHERE id = ?`,
		} {
			if _, err := tx.ExecContext(r.Context(), q, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ---- two-factor codes of the signed-in user ----

func (s *Service) totpRoutes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("POST /api/v1/auth/totp/enrol", http.HandlerFunc(s.totpEnrol))
	mux.Handle("POST /api/v1/auth/totp/confirm", http.HandlerFunc(s.totpConfirm))
	mux.Handle("POST /api/v1/auth/totp/disable", http.HandlerFunc(s.totpDisable))
}

func (s *Service) sessionUser(w http.ResponseWriter, r *http.Request) (User, bool) {
	u, ok := FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
	}
	return u, ok
}

func (s *Service) totpEnrol(w http.ResponseWriter, r *http.Request) {
	u, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	if !s.reauthRequest(w, r, u) {
		return
	}
	var active string
	if err := s.st.Read().QueryRowContext(r.Context(), `SELECT totp_secret FROM users WHERE id = ?`, u.ID).Scan(&active); err != nil {
		s.fail(w, err)
		return
	}
	if active != "" {
		writeError(w, http.StatusConflict, "two-factor codes are already on; turn them off first")
		return
	}
	secret, err := newTOTPSecret()
	if err != nil {
		s.fail(w, err)
		return
	}
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(r.Context(), `UPDATE users SET totp_pending = ? WHERE id = ?`, secret, u.ID)
		return err
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"secret": secret, "otpauthUrl": otpauthURL(u.Username, secret)})
}

func (s *Service) totpConfirm(w http.ResponseWriter, r *http.Request) {
	u, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if !decode(w, r, &req) {
		return
	}
	var pending string
	if err := s.st.Read().QueryRowContext(r.Context(), `SELECT totp_pending FROM users WHERE id = ?`, u.ID).Scan(&pending); err != nil {
		s.fail(w, err)
		return
	}
	if pending == "" {
		writeError(w, http.StatusConflict, "start enrolment first")
		return
	}
	step, ok := verifyTOTP(pending, req.Code, s.now(), 0)
	if !ok {
		writeError(w, http.StatusBadRequest, "that code is not right; check the clock of your device and try again")
		return
	}
	codes, err := newRecoveryCodes()
	if err != nil {
		s.fail(w, err)
		return
	}
	hashes := make([]string, len(codes))
	for i, c := range codes {
		if hashes[i], err = hashPassword(normaliseRecovery(c)); err != nil {
			s.fail(w, err)
			return
		}
	}
	enc, _ := json.Marshal(hashes)
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(r.Context(),
			`UPDATE users SET totp_secret = totp_pending, totp_pending = '', totp_last_step = ?, recovery_codes = ?, updated_at = ? WHERE id = ?`,
			step, string(enc), s.now().UTC().Format(timeFormat), u.ID)
		return err
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"recoveryCodes": codes})
}

func (s *Service) totpDisable(w http.ResponseWriter, r *http.Request) {
	u, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &req) {
		return
	}
	// Through the account limiter, like a sign-in: a stolen session cannot
	// guess the password here.
	if !s.reauth(w, r, u, req.Password, "", false) {
		return
	}
	err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(r.Context(),
			`UPDATE users SET totp_secret = '', totp_pending = '', totp_last_step = 0, recovery_codes = '[]', updated_at = ? WHERE id = ?`,
			s.now().UTC().Format(timeFormat), u.ID)
		return err
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// useRecoveryCode consumes a recovery code of the user: it verifies the code
// against each stored hash and removes the one that matches.
func (s *Service) useRecoveryCode(ctx context.Context, u loginRow, code string) bool {
	code = normaliseRecovery(code)
	if len(code) != recoveryLength {
		return false
	}
	var hashes []string
	if json.Unmarshal([]byte(u.recovery), &hashes) != nil {
		return false
	}
	for i, h := range hashes {
		if ok, _ := verifyPassword(code, h); !ok {
			continue
		}
		rest, _ := json.Marshal(append(append([]string{}, hashes[:i]...), hashes[i+1:]...))
		var won bool
		err := s.st.Tx(ctx, func(tx *sql.Tx) error {
			// The update only applies while the list is as read: a code works once.
			res, err := tx.ExecContext(ctx, `UPDATE users SET recovery_codes = ? WHERE id = ? AND recovery_codes = ?`, string(rest), u.ID, u.recovery)
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			won = n == 1
			return nil
		})
		if err != nil {
			s.log.Error("auth: use recovery code", "err", err)
		}
		return err == nil && won
	}
	return false
}
