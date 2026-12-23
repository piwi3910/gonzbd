package qbitapi

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/crypto/argon2"
)

// Settings keys of the API (GONZBD-231).
const (
	// KeyEnabled switches the API on. It is on by default, as the SABnzbd API is.
	KeyEnabled = "qbit.enabled"
	// KeyUsername and KeyPassword are the API's own credentials. The password is stored only as an
	// argon2id hash.
	KeyUsername = "qbit.username"
	KeyPassword = "qbit.password_hash" //nolint:gosec // the key of a setting, not a credential
)

// KV is the part of the settings store Access needs.
type KV interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string) error
}

// Access holds the API's switch and its own credentials, read at start and changed from Settings
// without a restart.
type Access struct {
	kv   KV
	path string

	gen      atomic.Uint64 // changes with the credentials, which ends the sessions of the old ones
	mu       sync.RWMutex
	enabled  bool
	username string
	hash     string
}

// NewAccess loads the stored settings. path is the base URL the API is served below, shown to the
// user.
func NewAccess(ctx context.Context, kv KV, path string) (*Access, error) {
	a := &Access{kv: kv, path: path, enabled: true}
	if v, ok, err := kv.Get(ctx, KeyEnabled); err != nil {
		return nil, err
	} else if ok {
		a.enabled = v == "true"
	}
	var err error
	if a.username, _, err = kv.Get(ctx, KeyUsername); err != nil {
		return nil, err
	}
	if a.hash, _, err = kv.Get(ctx, KeyPassword); err != nil {
		return nil, err
	}
	return a, nil
}

// Enabled reports whether the API answers.
func (a *Access) Enabled() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.enabled
}

// Check reports whether username and password are the API's own credentials, and the name to show for
// them. Both must be set in Settings for a login to work.
func (a *Access) Check(username, password string) (string, bool) {
	a.mu.RLock()
	name, hash := a.username, a.hash
	a.mu.RUnlock()
	if name == "" || hash == "" {
		return "", false
	}
	// The password is checked whatever the name was, so a wrong name takes as long as a wrong password.
	okPW := verifyPassword(password, hash)
	okName := subtle.ConstantTimeCompare([]byte(username), []byte(name)) == 1
	return name, okName && okPW
}

// View is what GET /api/v1/settings/qbittorrent returns.
type View struct {
	Enabled  bool   `json:"enabled"`
	Username string `json:"username"`
	// PasswordSet says a password is stored; it is never returned.
	PasswordSet bool `json:"password_set"`
	// Path is the base URL the API is served below: the "URL base" a client is given, empty for none.
	Path string `json:"path"`
	// Version and WebAPIVersion are what the API reports as the qBittorrent version.
	Version       string `json:"version"`
	WebAPIVersion string `json:"webapi_version"`
}

// View returns the settings.
func (a *Access) View() View {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return View{Enabled: a.enabled, Username: a.username, PasswordSet: a.hash != "", Path: a.path, Version: AppVersion, WebAPIVersion: WebAPIVersion}
}

// Limits of the credentials.
const (
	maxUsername = 64
	minPassword = 8
	maxPassword = 128
)

// update is the body of PUT /api/v1/settings/qbittorrent. A field that is absent stays as it is; an
// empty password removes the stored one.
type update struct {
	Enabled  *bool   `json:"enabled"`
	Username *string `json:"username"`
	Password *string `json:"password"`
}

var errBadSettings = errors.New("invalid qBittorrent API settings")

func (u update) validate() error {
	if u.Username != nil {
		n := *u.Username
		if len(n) > maxUsername || strings.TrimSpace(n) != n || strings.ContainsFunc(n, func(r rune) bool { return r < ' ' || r == 0x7f || r == ':' }) {
			return fmt.Errorf("%w: the user name is at most %d characters, without control characters or a colon", errBadSettings, maxUsername)
		}
	}
	if u.Password != nil {
		if p := *u.Password; p != "" && (len(p) < minPassword || len(p) > maxPassword) {
			return fmt.Errorf("%w: the password is %d to %d characters", errBadSettings, minPassword, maxPassword)
		}
	}
	return nil
}

// Apply stores u and returns the settings now in force.
func (a *Access) Apply(ctx context.Context, u update) (View, error) {
	if err := u.validate(); err != nil {
		return View{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if u.Enabled != nil {
		if err := a.kv.Set(ctx, KeyEnabled, strconv.FormatBool(*u.Enabled)); err != nil {
			return View{}, err
		}
		a.enabled = *u.Enabled
	}
	if u.Username != nil {
		if err := a.kv.Set(ctx, KeyUsername, *u.Username); err != nil {
			return View{}, err
		}
		a.username = *u.Username
		a.gen.Add(1)
	}
	if u.Password != nil {
		h := ""
		if *u.Password != "" {
			var err error
			if h, err = hashPassword(*u.Password); err != nil {
				return View{}, err
			}
		}
		if err := a.kv.Set(ctx, KeyPassword, h); err != nil {
			return View{}, err
		}
		a.hash = h
		a.gen.Add(1)
	}
	return View{Enabled: a.enabled, Username: a.username, PasswordSet: a.hash != "", Path: a.path, Version: AppVersion, WebAPIVersion: WebAPIVersion}, nil
}

// Routes registers the settings of the API on the native API's mux. The caller's middleware
// authenticates them like the rest of /api/v1 (a viewer may not read them; changing needs an admin).
//
//	GET /api/v1/settings/qbittorrent   the View
//	PUT /api/v1/settings/qbittorrent   {"enabled": true, "username": "...", "password": "..."}
func (a *Access) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	mux.Handle("GET /api/v1/settings/qbittorrent", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeSettings(w, http.StatusOK, a.View())
	}))
	mux.Handle("PUT /api/v1/settings/qbittorrent", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in update
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeSettings(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body", "detail": `send {"enabled": true, "username": "name", "password": "secret"}`})
			return
		}
		v, err := a.Apply(r.Context(), in)
		switch {
		case errors.Is(err, errBadSettings):
			writeSettings(w, http.StatusBadRequest, map[string]string{"error": "invalid settings", "detail": err.Error()})
		case err != nil:
			writeSettings(w, http.StatusInternalServerError, map[string]string{"error": "could not save the qBittorrent API settings"})
		default:
			writeSettings(w, http.StatusOK, v)
		}
	}))
}

func writeSettings(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// argon2id parameters, the OWASP profile the sign-in of the web interface uses (7 MiB, 5 passes).
const (
	argonTime    = 5
	argonMemory  = 7 << 10
	argonThreads = 1
	argonKeyLen  = 32
	argonSaltLen = 16
)

func hashPassword(pw string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("argon2id$%d$%d$%d$%s$%s", argonTime, argonMemory, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func verifyPassword(pw, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "argon2id" {
		return false
	}
	t, err1 := strconv.ParseUint(parts[1], 10, 32)
	m, err2 := strconv.ParseUint(parts[2], 10, 32)
	p, err3 := strconv.ParseUint(parts[3], 10, 8)
	salt, err4 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err5 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil || len(want) == 0 || m > 1<<20 || t > 100 {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, uint32(t), uint32(m), uint8(p), uint32(len(want))) //nolint:gosec // the length of a hash we stored
	return subtle.ConstantTimeCompare(got, want) == 1
}
