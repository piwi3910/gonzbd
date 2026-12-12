package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Passkeys: WebAuthn registration and sign-in. Credentials are discoverable
// (resident), so the sign-in page needs no username. A passkey replaces the
// password and the two-factor code, so user verification is required.

const (
	challengeTTL  = 5 * time.Minute
	maxChallenges = 1024
	maxPasskeys   = 20
	ceremonyMS    = 120000
)

type challengeKind string

const (
	kindRegister challengeKind = "register"
	kindLogin    challengeKind = "login"
)

type challengeState struct {
	kind    challengeKind
	userID  int64 // registration: the user the credential is for
	expires time.Time
}

// challenges holds the ceremonies in flight, in memory: a restart only costs
// users a retry. It is bounded and entries are single use.
type challenges struct {
	now func() time.Time
	mu  sync.Mutex
	m   map[string]challengeState
}

func newChallenges(now func() time.Time) *challenges {
	return &challenges{now: now, m: map[string]challengeState{}}
}

// issue stores a new challenge and returns it, base64url encoded.
func (c *challenges) issue(kind challengeKind, userID int64) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	tok := b64.EncodeToString(b)
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for k, st := range c.m {
		if !now.Before(st.expires) {
			delete(c.m, k)
		}
	}
	if len(c.m) >= maxChallenges { // drop the oldest rather than refuse a real user
		oldest, at := "", time.Time{}
		for k, st := range c.m {
			if oldest == "" || st.expires.Before(at) {
				oldest, at = k, st.expires
			}
		}
		delete(c.m, oldest)
	}
	c.m[tok] = challengeState{kind: kind, userID: userID, expires: now.Add(challengeTTL)}
	return tok, nil
}

// take consumes the challenge: it works once, and only for its kind.
func (c *challenges) take(tok string, kind challengeKind) (challengeState, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.m[tok]
	if !ok {
		return st, false
	}
	delete(c.m, tok)
	return st, st.kind == kind && c.now().Before(st.expires)
}

// relyingParty returns the WebAuthn relying party id and the origin browsers
// use to reach gonzbd. It comes from the configured public URL; without one
// it is derived from the request, but only when the request carries no
// forwarding headers (behind a proxy the origin is not knowable, so passkeys
// are reported unavailable until the public URL is configured). Browsers
// refuse passkeys on IP addresses and on plain HTTP other than localhost.
func (s *Service) relyingParty(r *http.Request) (rpID, origin string, ok bool) {
	raw := s.publicURL
	if raw == "" {
		if r.Header.Get("X-Forwarded-Host") != "" || r.Header.Get("X-Forwarded-Proto") != "" || r.Header.Get("Forwarded") != "" {
			return "", "", false
		}
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		raw = scheme + "://" + r.Host
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", "", false
	}
	host := u.Hostname()
	if host == "" || net.ParseIP(host) != nil {
		return "", "", false
	}
	if u.Scheme == "http" && host != "localhost" && !strings.HasSuffix(host, ".localhost") {
		return "", "", false
	}
	return strings.ToLower(host), u.Scheme + "://" + strings.ToLower(u.Host), true
}

func (s *Service) passkeyRoutes(mux interface {
	Handle(pattern string, h http.Handler)
}) {
	mux.Handle("GET /api/v1/auth/passkeys", http.HandlerFunc(s.listPasskeys))
	mux.Handle("DELETE /api/v1/auth/passkeys/{id}", http.HandlerFunc(s.deletePasskey))
	mux.Handle("POST /api/v1/auth/passkeys/register/begin", http.HandlerFunc(s.registerBegin))
	mux.Handle("POST /api/v1/auth/passkeys/register/finish", http.HandlerFunc(s.registerFinish))
	mux.Handle("POST "+pathPasskeyLoginBegin, http.HandlerFunc(s.loginBegin))
	mux.Handle("POST "+pathPasskeyLoginFinish, http.HandlerFunc(s.loginFinish))
}

type passkeyItem struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	CreatedAt  string  `json:"createdAt"`
	LastUsedAt *string `json:"lastUsedAt"`
}

func (s *Service) passkeyItems(ctx context.Context, userID int64, only int64) ([]passkeyItem, error) {
	q := `SELECT id, name, created_at, last_used_at FROM passkeys WHERE user_id = ?`
	args := []any{userID}
	if only > 0 {
		q += ` AND id = ?`
		args = append(args, only)
	}
	rows, err := s.st.Read().QueryContext(ctx, q+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []passkeyItem{}
	for rows.Next() {
		var it passkeyItem
		var id int64
		var used string
		if err := rows.Scan(&id, &it.Name, &it.CreatedAt, &used); err != nil {
			return nil, err
		}
		it.ID = strconv.FormatInt(id, 10)
		if used != "" {
			it.LastUsedAt = &used
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Service) listPasskeys(w http.ResponseWriter, r *http.Request) {
	u, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	items, err := s.passkeyItems(r.Context(), u.ID, 0)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"passkeys": items})
}

// reauthBody is what actions that add or remove a way to sign in carry: the
// current password, and a two-factor code when the user has them on.
type reauthBody struct {
	Password string `json:"password"`
	TOTP     string `json:"totp"`
}

// reauthRequest reads a reauthBody and checks it, writing the refusal itself.
func (s *Service) reauthRequest(w http.ResponseWriter, r *http.Request, u User) bool {
	var body reauthBody
	if !decode(w, r, &body) {
		return false
	}
	return s.reauth(w, r, u, body.Password, body.TOTP, true)
}

func (s *Service) deletePasskey(w http.ResponseWriter, r *http.Request) {
	u, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "no such passkey")
		return
	}
	if !s.reauthRequest(w, r, u) {
		return
	}
	var n int64
	var name string
	err = s.st.Tx(r.Context(), func(tx *sql.Tx) error {
		_ = tx.QueryRowContext(r.Context(), `SELECT name FROM passkeys WHERE id = ? AND user_id = ?`, id, u.ID).Scan(&name)
		res, err := tx.ExecContext(r.Context(), `DELETE FROM passkeys WHERE id = ? AND user_id = ?`, id, u.ID)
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
		writeError(w, http.StatusNotFound, "no such passkey")
		return
	}
	s.passkeyChanged(r, u.Username, name, false)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// userHandle is the opaque id the authenticator stores for the user.
func userHandle(id int64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(id)) //nolint:gosec // ids are positive
	return b
}

// passkeyChanged tells the activity log a passkey was added or removed.
func (s *Service) passkeyChanged(r *http.Request, user, name string, added bool) {
	if s.onPasskey != nil {
		s.onPasskey(PasskeyChange{User: user, Name: name, Added: added, IP: clientIP(r), Browser: BrowserLabel(r.UserAgent())})
	}
}

func (s *Service) registerBegin(w http.ResponseWriter, r *http.Request) {
	u, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	if !s.reauthRequest(w, r, u) {
		return
	}
	rpID, _, ok := s.relyingParty(r)
	if !ok {
		writeError(w, http.StatusConflict, "passkeys are unavailable: set the public URL (GONZBD_PUBLIC_URL) to an https address")
		return
	}
	rows, err := s.st.Read().QueryContext(r.Context(), `SELECT credential_id FROM passkeys WHERE user_id = ?`, u.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer func() { _ = rows.Close() }()
	exclude := []map[string]string{}
	for rows.Next() {
		var id []byte
		if err := rows.Scan(&id); err != nil {
			s.fail(w, err)
			return
		}
		exclude = append(exclude, map[string]string{"type": "public-key", "id": b64.EncodeToString(id)})
	}
	if len(exclude) >= maxPasskeys {
		writeError(w, http.StatusConflict, "too many passkeys: remove one first")
		return
	}
	chal, err := s.chal.issue(kindRegister, u.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": map[string]any{
		"rp":        map[string]string{"id": rpID, "name": "gonzbd"},
		"user":      map[string]string{"id": b64.EncodeToString(userHandle(u.ID)), "name": u.Username, "displayName": u.Username},
		"challenge": chal,
		"pubKeyCredParams": []map[string]any{
			{"type": "public-key", "alg": algES256}, {"type": "public-key", "alg": algRS256},
		},
		"timeout": ceremonyMS, "attestation": "none",
		"authenticatorSelection": map[string]string{"residentKey": "required", "requireResidentKey": "true", "userVerification": "required"},
		"excludeCredentials":     exclude,
	}})
}

// credentialBody is what navigator.credentials.create and .get return, with
// every binary field base64url encoded by the page.
type credentialBody struct {
	Name     string `json:"name"`
	ID       string `json:"id"`
	RawID    string `json:"rawId"`
	Type     string `json:"type"`
	Remember bool   `json:"remember"`
	Response struct {
		ClientDataJSON    string `json:"clientDataJSON"`
		AttestationObject string `json:"attestationObject"`
		AuthenticatorData string `json:"authenticatorData"`
		Signature         string `json:"signature"`
		UserHandle        string `json:"userHandle"`
	} `json:"response"`
}

func (c credentialBody) decode(fields ...string) ([][]byte, error) {
	out := make([][]byte, len(fields))
	for i, f := range fields {
		b, err := b64.DecodeString(strings.TrimRight(f, "="))
		if err != nil {
			return nil, waErr("encoding")
		}
		out[i] = b
	}
	return out, nil
}

func (s *Service) registerFinish(w http.ResponseWriter, r *http.Request) {
	u, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	rpID, origin, ok := s.relyingParty(r)
	if !ok {
		writeError(w, http.StatusConflict, "passkeys are unavailable: set the public URL (GONZBD_PUBLIC_URL) to an https address")
		return
	}
	var body credentialBody
	if !decode(w, r, &body) {
		return
	}
	id, err := s.registerCredential(r.Context(), u, body, rpID, origin)
	if err != nil {
		if errors.Is(err, errWebAuthn) || errors.Is(err, errDuplicate) {
			writeError(w, http.StatusBadRequest, "the passkey was refused: "+strings.TrimPrefix(err.Error(), errWebAuthn.Error()+": "))
			return
		}
		s.fail(w, err)
		return
	}
	items, err := s.passkeyItems(r.Context(), u.ID, id)
	if err != nil || len(items) != 1 {
		s.fail(w, errors.New("stored passkey not found"))
		return
	}
	s.passkeyChanged(r, u.Username, items[0].Name, true)
	writeJSON(w, http.StatusOK, map[string]any{"passkey": items[0]})
}

var errDuplicate = errors.New("this passkey is already registered")

func (s *Service) registerCredential(ctx context.Context, u User, body credentialBody, rpID, origin string) (int64, error) {
	parts, err := body.decode(body.Response.ClientDataJSON, body.Response.AttestationObject)
	if err != nil {
		return 0, err
	}
	cdJSON, obj := parts[0], parts[1]
	cd, err := parseClientData(cdJSON, "webauthn.create")
	if err != nil {
		return 0, err
	}
	st, ok := s.chal.take(cd.Challenge, kindRegister)
	if !ok || st.userID != u.ID {
		return 0, waErr("unknown or expired challenge")
	}
	adRaw, err := attestationAuthData(obj)
	if err != nil {
		return 0, err
	}
	ad, err := parseAuthData(adRaw, true)
	if err != nil {
		return 0, err
	}
	if err := checkRP(cd, ad, rpID, origin); err != nil {
		return 0, err
	}
	if ad.flags&flagUP == 0 || ad.flags&flagUV == 0 {
		return 0, waErr("user verification is required")
	}
	if ad.alg != algES256 && ad.alg != algRS256 {
		return 0, waErr("unsupported algorithm")
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = "Passkey"
	}
	if len(name) > 64 {
		name = name[:64]
	}
	var id int64
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM passkeys WHERE user_id = ?`, u.ID).Scan(&n); err != nil {
			return err
		}
		if n >= maxPasskeys {
			return waErr("too many passkeys")
		}
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM passkeys WHERE credential_id = ?`, ad.credID).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return errDuplicate
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO passkeys(user_id, credential_id, public_key, alg, sign_count, name, created_at) VALUES(?,?,?,?,?,?,?)`,
			u.ID, ad.credID, ad.cosePubKey, ad.alg, ad.signCount, name, s.now().UTC().Format(timeFormat))
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	return id, err
}

func (s *Service) loginBegin(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(r) {
		writeError(w, http.StatusForbidden, "cross-site request rejected")
		return
	}
	rpID, _, ok := s.relyingParty(r)
	if !ok {
		writeError(w, http.StatusConflict, "passkeys are unavailable: set the public URL (GONZBD_PUBLIC_URL) to an https address")
		return
	}
	// Unauthenticated, so bounded per address: a flood must not push real
	// users' challenges out of the store.
	if !s.limiter.allowBegin(clientIP(r)) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many requests, try again later")
		return
	}
	chal, err := s.chal.issue(kindLogin, 0)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"publicKey": map[string]any{
		"challenge": chal, "rpId": rpID, "timeout": ceremonyMS, "userVerification": "required",
		"allowCredentials": []any{},
	}})
}

func (s *Service) loginFinish(w http.ResponseWriter, r *http.Request) {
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
	rpID, origin, ok := s.relyingParty(r)
	if !ok {
		writeError(w, http.StatusConflict, "passkeys are unavailable: set the public URL (GONZBD_PUBLIC_URL) to an https address")
		return
	}
	var body credentialBody
	if !decode(w, r, &body) {
		return
	}
	u, err := s.assertCredential(r.Context(), body, rpID, origin)
	if err != nil {
		if !errors.Is(err, errWebAuthn) {
			s.fail(w, err)
			return
		}
		s.limiter.fail(ip)
		s.signedIn(r, "", false)
		writeError(w, http.StatusUnauthorized, "passkey sign-in failed")
		return
	}
	s.signedIn(r, u.Username, true)
	s.startSession(w, r, u, body.Remember)
}

// assertCredential verifies a sign-in assertion and returns its user.
func (s *Service) assertCredential(ctx context.Context, body credentialBody, rpID, origin string) (User, error) {
	var none User
	parts, err := body.decode(body.RawIDOrID(), body.Response.ClientDataJSON, body.Response.AuthenticatorData, body.Response.Signature)
	if err != nil {
		return none, err
	}
	credID, cdJSON, adRaw, sig := parts[0], parts[1], parts[2], parts[3]
	cd, err := parseClientData(cdJSON, "webauthn.get")
	if err != nil {
		return none, err
	}
	if _, ok := s.chal.take(cd.Challenge, kindLogin); !ok {
		return none, waErr("unknown or expired challenge")
	}
	ad, err := parseAuthData(adRaw, false)
	if err != nil {
		return none, err
	}
	if err := checkRP(cd, ad, rpID, origin); err != nil {
		return none, err
	}
	if ad.flags&flagUP == 0 || ad.flags&flagUV == 0 {
		return none, waErr("user verification is required")
	}
	var pkID, signCount int64
	var pub []byte
	var alg int
	var role string
	err = s.st.Read().QueryRowContext(ctx,
		`SELECT p.id, p.public_key, p.alg, p.sign_count, u.id, u.username, u.role
		 FROM passkeys p JOIN users u ON u.id = p.user_id WHERE p.credential_id = ?`, credID).
		Scan(&pkID, &pub, &alg, &signCount, &none.ID, &none.Username, &role)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, waErr("unknown credential")
	}
	if err != nil {
		return User{}, err
	}
	none.Role = Role(role)
	if body.Response.UserHandle != "" {
		h, err := b64.DecodeString(strings.TrimRight(body.Response.UserHandle, "="))
		if err != nil || subtle.ConstantTimeCompare(h, userHandle(none.ID)) != 1 {
			return User{}, waErr("user handle")
		}
	}
	if err := verifySignature(pub, alg, adRaw, cdJSON, sig); err != nil {
		return User{}, err
	}
	// A counter that does not move forward means a cloned authenticator
	// (authenticators that do not count always send 0). The check and the
	// update are one statement, so two assertions with the same counter
	// cannot both pass.
	var moved bool
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE passkeys SET sign_count = ?, last_used_at = ? WHERE id = ? AND (sign_count < ? OR (? = 0 AND sign_count = 0))`,
			int64(ad.signCount), s.now().UTC().Format(timeFormat), pkID, int64(ad.signCount), int64(ad.signCount))
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		moved = n == 1
		return nil
	})
	if err != nil {
		return User{}, err
	}
	if !moved {
		return User{}, waErr("signature counter went backwards")
	}
	return none, nil
}

// RawIDOrID is the credential id the page sent (rawId, or id when absent).
func (c credentialBody) RawIDOrID() string {
	if c.RawID != "" {
		return c.RawID
	}
	return c.ID
}
