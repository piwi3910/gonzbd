package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
)

// Action tokens of push notifications (GONZBD-239). A notification can carry buttons (Retry,
// Remove, Resume). The service worker that handles a click has no session cookie and may run
// with the app closed, so each button carries its own proof: a token that names
//
//   - the user whose browser subscribed (the token is made for that user's role),
//   - the push subscription it was sent to (a removed device stops working),
//   - the target (a job id, or "queue") and the one action it may do there,
//   - an expiry, PushActionTTL after it was made,
//   - a random id, which is stored when the token is used, so it works once.
//
// The token is an HMAC-SHA256 over those fields with a secret that lives in the settings
// (auth.push_action_secret) and is sealed in backups with the other secrets. It rides inside the
// encrypted push payload, so only the device that subscribed can read it. The role is read again
// when the token is used: a user who was demoted or deleted since the push cannot act on it.

// pathPushAction is where a notification button posts its token; the token is the credential.
const pathPushAction = "/api/v1/push/actions"

const (
	settingPushActionKey = "auth.push_action_secret"
	pushActionDomain     = "gonzbd-push-action-v1"
	pushActionPrefix     = "v1."
	// PushActionTTL is how long a token lasts: as long as the push service keeps a
	// notification that the device has not received yet (the push TTL is also 24 hours).
	PushActionTTL = 24 * time.Hour
	maxPushToken  = 1024
	// pushTimeFormat has a fixed width, so the stored expiries compare as text.
	pushTimeFormat = "2006-01-02T15:04:05Z"
)

// Push actions. The names are the ones the service worker sends back in "action".
const (
	PushRetry  = "retry"  // queue a failed job again
	PushRemove = "remove" // remove a finished job from the history; its files are never touched
	PushResume = "resume" // resume the paused queue (target PushQueue), or one held job (target a job id)
)

// PushQueue is the target of the actions that are about the whole queue, not one job.
const PushQueue = "queue"

// Errors of UsePushAction. Each means the action was not done.
var (
	ErrPushActionInvalid = errors.New("the action link is not valid")
	ErrPushActionExpired = errors.New("the action link has expired")
	ErrPushActionReused  = errors.New("the action link was already used")
	ErrPushActionRole    = errors.New("this account may not do that any more")
)

// PushActionAllowed reports whether a user with role may do action from a notification. Every
// action changes something, so only an admin may; a viewer is offered none.
func PushActionAllowed(role Role, action string) bool {
	switch action {
	case PushRetry, PushRemove, PushResume:
		return role == RoleAdmin
	}
	return false
}

// PushActionAllowedOn is PushActionAllowed for one target. Resuming a single held job (GONZBD-256)
// is also open to a user of the user role, which manages the jobs it owns; the target must then be
// one of its own jobs (see pushActionOwned). Everything else stays with the admin.
func PushActionAllowedOn(role Role, action, target string) bool {
	if action == PushResume && target != PushQueue && target != "" && role == RoleUser {
		return true
	}
	return PushActionAllowed(role, action)
}

// pushActionOwned reports whether user u may act on target: always for an admin, and for a user of
// the user role only on a job it owns. The queue is not any user's.
func (s *Service) pushActionOwned(ctx context.Context, u User, target string) bool {
	if u.Role != RoleUser {
		return true
	}
	if target == PushQueue || target == "" {
		return false
	}
	var o int64
	if err := s.st.Read().QueryRowContext(ctx, `SELECT owner_id FROM jobs WHERE id = ?`, target).Scan(&o); err != nil {
		return false
	}
	return o == u.ID
}

// PushActionClaims is what a verified token says.
type PushActionClaims struct {
	ID      string
	UserID  int64
	Sub     string // the push subscription it was sent to
	Target  string // a job id or PushQueue
	Action  string
	Expires time.Time
}

type pushActionWire struct {
	ID     string `json:"i"`
	UserID int64  `json:"u"`
	Sub    string `json:"s"`
	Target string `json:"j"`
	Action string `json:"a"`
	Exp    int64  `json:"x"`
}

func (s *Service) pushActionMAC(payload []byte) []byte {
	m := hmac.New(sha256.New, s.pushActionKey())
	m.Write([]byte(pushActionDomain))
	m.Write([]byte{0})
	m.Write(payload)
	return m.Sum(nil)
}

// pushActionKey returns the signing secret, making and storing one on first use.
func (s *Service) pushActionKey() []byte {
	s.pushKeyMu.Lock()
	defer s.pushKeyMu.Unlock()
	if s.pushKey != nil {
		return s.pushKey
	}
	var v string
	if s.st != nil {
		if err := s.st.Read().QueryRow(`SELECT value FROM settings WHERE key = ?`, settingPushActionKey).Scan(&v); err == nil {
			if b, err := hex.DecodeString(v); err == nil && len(b) == 32 {
				s.pushKey = b
				return b
			}
		}
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic("auth: no randomness for the push action secret: " + err.Error())
	}
	if s.st != nil {
		err := s.st.Tx(context.Background(), func(tx *sql.Tx) error {
			_, err := tx.Exec(`INSERT INTO settings(key, value, updated_at) VALUES(?,?,?)
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
				settingPushActionKey, hex.EncodeToString(key), s.now().UTC().Format(timeFormat))
			return err
		})
		if err != nil {
			s.log.Warn("auth: storing the push action secret failed; action buttons stop working at a restart", "err", err)
		}
	}
	s.pushKey = key
	return key
}

type pushActionState struct {
	pushKeyMu sync.Mutex
	pushKey   []byte
}

func (s *Service) userRole(ctx context.Context, id int64) (User, bool) {
	u := User{ID: id}
	var role string
	var tokenOnly int
	err := s.st.Read().QueryRowContext(ctx, `SELECT username, role, token_only FROM users WHERE id = ?`, id).Scan(&u.Username, &role, &tokenOnly)
	if err != nil {
		return User{}, false
	}
	u.Role, u.TokenOnly = Role(role), tokenOnly != 0
	return u, true
}

// IssuePushActions makes a token for each of actions on target, for the push subscription sub of
// user userID. It returns only the actions the user's role allows; a user that is gone or may do
// none gets an empty map and no error.
func (s *Service) IssuePushActions(ctx context.Context, userID int64, sub, target string, actions []string) (map[string]string, error) {
	out := map[string]string{}
	u, ok := s.userRole(ctx, userID)
	if !ok || target == "" {
		return out, nil
	}
	exp := s.now().Add(PushActionTTL).Unix()
	for _, a := range actions {
		if !PushActionAllowedOn(u.Role, a, target) || !s.pushActionOwned(ctx, u, target) {
			continue
		}
		id := make([]byte, 16)
		if _, err := rand.Read(id); err != nil {
			return nil, err
		}
		payload, _ := json.Marshal(pushActionWire{ID: hex.EncodeToString(id), UserID: userID, Sub: sub, Target: target, Action: a, Exp: exp})
		out[a] = pushActionPrefix + base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(s.pushActionMAC(payload))
	}
	return out, nil
}

// parsePushAction checks the shape and the signature of a token.
func (s *Service) parsePushAction(token string) (PushActionClaims, error) {
	if len(token) > maxPushToken || !strings.HasPrefix(token, pushActionPrefix) {
		return PushActionClaims{}, ErrPushActionInvalid
	}
	body, sig, ok := strings.Cut(strings.TrimPrefix(token, pushActionPrefix), ".")
	if !ok {
		return PushActionClaims{}, ErrPushActionInvalid
	}
	payload, err1 := base64.RawURLEncoding.DecodeString(body)
	got, err2 := base64.RawURLEncoding.DecodeString(sig)
	if err1 != nil || err2 != nil || !hmac.Equal(got, s.pushActionMAC(payload)) {
		return PushActionClaims{}, ErrPushActionInvalid
	}
	var w pushActionWire
	if json.Unmarshal(payload, &w) != nil || w.ID == "" {
		return PushActionClaims{}, ErrPushActionInvalid
	}
	return PushActionClaims{ID: w.ID, UserID: w.UserID, Sub: w.Sub, Target: w.Target, Action: w.Action, Expires: time.Unix(w.Exp, 0)}, nil
}

// UsePushAction checks a token and spends it. It returns the claims and the user it was made for.
// On ErrPushActionExpired, ErrPushActionReused and ErrPushActionRole the claims are returned too
// (the signature was good), so the caller can record who tried what; nothing is done then.
// remote is the caller's address, used to slow down someone guessing tokens.
func (s *Service) UsePushAction(ctx context.Context, token, remote string) (PushActionClaims, User, error) {
	c, err := s.parsePushAction(token)
	if err != nil {
		if ok, _ := s.failures.take(remote); !ok {
			return PushActionClaims{}, User{}, ErrPushActionInvalid
		}
		return PushActionClaims{}, User{}, err
	}
	now := s.now()
	if !now.Before(c.Expires) {
		return c, User{}, ErrPushActionExpired
	}
	u, ok := s.userRole(ctx, c.UserID)
	if !ok || !PushActionAllowedOn(u.Role, c.Action, c.Target) || !s.pushActionOwned(ctx, u, c.Target) {
		return c, u, ErrPushActionRole
	}
	err = s.st.Tx(ctx, func(tx *sql.Tx) error {
		// An expired token cannot be replayed (it is refused above), so its row can go.
		if _, err := tx.ExecContext(ctx, `DELETE FROM push_action_tokens WHERE exp < ?`, now.UTC().Format(pushTimeFormat)); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO push_action_tokens(id, exp, used_at) VALUES (?, ?, ?) ON CONFLICT(id) DO NOTHING`,
			c.ID, c.Expires.UTC().Format(pushTimeFormat), now.UTC().Format(pushTimeFormat))
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrPushActionReused
		}
		return nil
	})
	if err != nil {
		return c, u, err
	}
	return c, u, nil
}
