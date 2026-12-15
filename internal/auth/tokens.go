package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
)

// Personal API tokens (GONZBD-214, GONZBD-ADR-18). A user makes a token for a script or another
// tool and sends it as "Authorization: Bearer <token>" to /api/v1. The token has a scope (read,
// write or admin) and acts as the user, never with more than the user's role allows. Only its
// SHA-256 is stored; the secret is shown once, in the reply that creates it. A token cannot make
// tokens: that needs a signed-in session.

// TokenPrefix starts every personal token, so a leaked one is recognisable and a secret scanner
// can look for it.
const TokenPrefix = "gzt_"

const (
	maxTokensPerUser = 50
	maxTokenLife     = 10 * 365 * 24 * time.Hour
	tokenTouchEvery  = time.Minute
)

// TokenInfo is how the API describes a token. It never carries the secret.
type TokenInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Prefix   string `json:"prefix"`
	Scope    string `json:"scope"`
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
	// Effective is what the token may do now: its scope, or less when the user's role is lower.
	Effective  string  `json:"effective"`
	CreatedAt  string  `json:"createdAt"`
	ExpiresAt  *string `json:"expiresAt"`
	LastUsedAt *string `json:"lastUsedAt"`
	LastIP     string  `json:"lastIp"`
	Expired    bool    `json:"expired"`
}

// TokenChange describes a token being made or revoked, for the audit log. Never the secret.
type TokenChange struct {
	By      string // who did it
	Owner   string // whose token it is
	Name    string
	Prefix  string
	Scope   string
	Created bool // false: revoked
	IP      string
}

var (
	errTokenName    = errors.New("a token needs a name of 1 to 64 characters without control characters")
	errTokenScope   = errors.New(`scope must be "stream", "read", "write" or "admin"`)
	errTokenNameUse = errors.New("you already have a token with that name")
	errTokenLimit   = errors.New("at most 50 tokens per user: revoke one first")
	errTokenExpiry  = errors.New("expiresAt must be a future time (RFC 3339) no more than ten years away")
)

func (s *Service) tokensRoutes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET /api/v1/me/tokens", http.HandlerFunc(s.listMyTokens))
	mux.Handle("POST /api/v1/me/tokens", http.HandlerFunc(s.createToken))
	mux.Handle("DELETE /api/v1/me/tokens/{id}", http.HandlerFunc(s.revokeMyToken))
	mux.Handle("GET /api/v1/tokens", http.HandlerFunc(s.listAllTokens))
	mux.Handle("DELETE /api/v1/tokens/{id}", http.HandlerFunc(s.revokeAnyToken))
}

const tokenCols = `t.id, t.name, t.prefix, t.scope, t.user_id, u.username, u.role, t.created_at, t.expires_at, t.last_used_at, t.last_ip` //nolint:gosec // column list, not a credential

func (s *Service) scanToken(row rowScanner) (TokenInfo, error) {
	var t TokenInfo
	var role, expires, used string
	if err := row.Scan(&t.ID, &t.Name, &t.Prefix, &t.Scope, &t.UserID, &t.Username, &role, &t.CreatedAt, &expires, &used, &t.LastIP); err != nil {
		return t, err
	}
	lvl, _ := ParseScope(t.Scope)
	t.Effective = minLevel(lvl, roleLevel(Role(role))).String()
	if expires != "" {
		t.ExpiresAt = &expires
		if at, err := time.Parse(timeFormat, expires); err == nil && !s.now().Before(at) {
			t.Expired = true
		}
	}
	if used != "" {
		t.LastUsedAt = &used
	}
	return t, nil
}

func (s *Service) queryTokens(ctx context.Context, where string, args ...any) ([]TokenInfo, error) {
	rows, err := s.st.Read().QueryContext(ctx,
		`SELECT `+tokenCols+` FROM api_tokens t JOIN users u ON u.id = t.user_id `+where+` ORDER BY t.created_at, t.id`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []TokenInfo{}
	for rows.Next() {
		t, err := s.scanToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Service) listMyTokens(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	out, err := s.queryTokens(r.Context(), `WHERE t.user_id = ?`, u.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"tokens": out})
}

// listAllTokens is the admin's list of everyone's tokens (the middleware keeps viewers out).
func (s *Service) listAllTokens(w http.ResponseWriter, r *http.Request) {
	out, err := s.queryTokens(r.Context(), ``)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"tokens": out})
}

func (s *Service) createToken(w http.ResponseWriter, r *http.Request) {
	sess, ok := r.Context().Value(ctxKey{}).(sessionInfo)
	if !ok {
		writeError(w, http.StatusForbidden, "a token is made from a signed-in session, not with another token or key")
		return
	}
	u := sess.user
	var in struct {
		Name      string  `json:"name"`
		Scope     string  `json:"scope"`
		ExpiresAt *string `json:"expiresAt"`
	}
	if !decode(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 64 || strings.ContainsFunc(name, func(c rune) bool { return c < ' ' || c == 0x7f }) {
		writeError(w, http.StatusBadRequest, errTokenName.Error())
		return
	}
	lvl, valid := ParseScope(in.Scope)
	if !valid {
		writeError(w, http.StatusBadRequest, errTokenScope.Error())
		return
	}
	if u.TokenOnly {
		writeError(w, http.StatusForbidden, "a token-only account cannot make API tokens")
		return
	}
	if u.Role != RoleAdmin && lvl > roleLevel(u.Role) {
		if u.Role == RoleUser {
			writeError(w, http.StatusForbidden, "a user can make stream, read and write tokens, not admin tokens")
			return
		}
		writeError(w, http.StatusForbidden, "a viewer can only make read tokens")
		return
	}
	expires := ""
	if in.ExpiresAt != nil && *in.ExpiresAt != "" {
		at, err := time.Parse(time.RFC3339, *in.ExpiresAt)
		if err != nil || !at.After(s.now()) || at.After(s.now().Add(maxTokenLife)) {
			writeError(w, http.StatusBadRequest, errTokenExpiry.Error())
			return
		}
		expires = at.UTC().Format(timeFormat)
	}
	secret, err := newTokenSecret()
	if err != nil {
		s.fail(w, err)
		return
	}
	idb := make([]byte, 8)
	if _, err := rand.Read(idb); err != nil {
		s.fail(w, err)
		return
	}
	id := hex.EncodeToString(idb)
	prefix := secret[:len(TokenPrefix)+4]
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM api_tokens WHERE user_id = ?`, u.ID).Scan(&n); err != nil {
			return err
		}
		if n >= maxTokensPerUser {
			return errTokenLimit
		}
		if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM api_tokens WHERE user_id = ? AND name = ? COLLATE NOCASE`, u.ID, name).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return errTokenNameUse
		}
		_, err := tx.ExecContext(r.Context(),
			`INSERT INTO api_tokens(id, user_id, name, prefix, token_hash, scope, created_at, expires_at) VALUES (?,?,?,?,?,?,?,?)`,
			id, u.ID, name, prefix, hashToken(secret), lvl.String(), s.now().UTC().Format(timeFormat), expires)
		return err
	})
	switch {
	case errors.Is(err, errTokenLimit), errors.Is(err, errTokenNameUse):
		writeError(w, http.StatusConflict, err.Error())
		return
	case err != nil:
		s.fail(w, err)
		return
	}
	infos, err := s.queryTokens(r.Context(), `WHERE t.id = ?`, id)
	if err != nil || len(infos) != 1 {
		s.fail(w, errors.Join(err, sql.ErrNoRows))
		return
	}
	if s.onToken != nil {
		s.onToken(TokenChange{By: u.Username, Owner: u.Username, Name: name, Prefix: prefix, Scope: lvl.String(), Created: true, IP: clientIP(r)})
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, struct {
		TokenInfo
		Token string `json:"token"`
	}{infos[0], secret})
}

func (s *Service) revokeMyToken(w http.ResponseWriter, r *http.Request) {
	u, ok := FromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	s.revoke(w, r, `WHERE t.id = ? AND t.user_id = ?`, r.PathValue("id"), u.ID)
}

func (s *Service) revokeAnyToken(w http.ResponseWriter, r *http.Request) {
	s.revoke(w, r, `WHERE t.id = ?`, r.PathValue("id"))
}

func (s *Service) revoke(w http.ResponseWriter, r *http.Request, where string, args ...any) {
	found, err := s.queryTokens(r.Context(), where, args...)
	if err != nil {
		s.fail(w, err)
		return
	}
	if len(found) == 0 {
		writeError(w, http.StatusNotFound, "no such token")
		return
	}
	t := found[0]
	if err := s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		_, err := tx.ExecContext(r.Context(), `DELETE FROM api_tokens WHERE id = ?`, t.ID)
		return err
	}); err != nil {
		s.fail(w, err)
		return
	}
	if s.onToken != nil {
		by := t.Username
		if u, ok := FromContext(r.Context()); ok {
			by = u.Username
		}
		s.onToken(TokenChange{By: by, Owner: t.Username, Name: t.Name, Prefix: t.Prefix, Scope: t.Scope, IP: clientIP(r)})
	}
	w.WriteHeader(http.StatusNoContent)
}

// newTokenSecret returns "gzt_" and 256 random bits in URL-safe base64.
func newTokenSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return TokenPrefix + base64.RawURLEncoding.EncodeToString(b), nil
}

// tokenPrincipal looks the token up by its hash. The user's role is read now, so a demoted user's
// tokens are demoted at once, and a deleted user's tokens are gone with the user.
func (s *Service) tokenPrincipal(ctx context.Context, secret string) (principal, error) {
	var p principal
	var scope, role, expires string
	var tokenOnly bool
	err := s.st.Read().QueryRowContext(ctx,
		`SELECT t.id, t.name, t.prefix, t.scope, t.expires_at, u.id, u.username, u.role, u.token_only = 1
		 FROM api_tokens t JOIN users u ON u.id = t.user_id WHERE t.token_hash = ?`, hashToken(secret)).
		Scan(&p.cred.ID, &p.cred.Name, &p.cred.Prefix, &scope, &expires, &p.user.ID, &p.user.Username, &role, &tokenOnly)
	if errors.Is(err, sql.ErrNoRows) {
		return principal{}, errUnknownCredential
	}
	if err != nil {
		return principal{}, err
	}
	if expires != "" {
		if at, perr := time.Parse(timeFormat, expires); perr != nil || !s.now().Before(at) {
			return principal{}, errTokenExpired
		}
	}
	p.user.Role, p.user.TokenOnly = Role(role), tokenOnly
	lvl, _ := ParseScope(scope)
	p.cred.Kind, p.cred.Scope, p.hasUser = "token", scope, true
	p.level = minLevel(lvl, roleLevel(p.user.Role))
	return p, nil
}

// touchToken records the use of a token, at most once a minute per token.
func (s *Service) touchToken(ctx context.Context, id, ip string) {
	now := s.now()
	s.touchMu.Lock()
	if last, ok := s.touched[id]; ok && now.Sub(last) < tokenTouchEvery {
		s.touchMu.Unlock()
		return
	}
	if len(s.touched) > maxBuckets {
		clear(s.touched)
	}
	s.touched[id] = now
	s.touchMu.Unlock()
	bg := context.WithoutCancel(ctx)
	err := s.st.Tx(bg, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(bg, `UPDATE api_tokens SET last_used_at = ?, last_ip = ? WHERE id = ?`, now.UTC().Format(timeFormat), ip, id)
		return err
	})
	if err != nil {
		s.log.Warn("auth: recording the use of a token", "err", err)
	}
}
