package auth

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Password recovery from the container shell (`gonzbd reset-password`).
//
// The command works two ways, both ending in ResetPassword: while no instance
// runs it opens the database itself; while one runs it asks that instance,
// over a unix socket in the state directory. The socket sits in a 0700
// directory and has mode 0600, so only the user gonzbd runs as (and root) can reach it: the same
// authority that can read the database file. It serves nothing else and
// there is no way to reach it over the network.

// LocalSocket is the name of the recovery socket, inside LocalSocketDir of the
// state directory. The directory is created 0700 before the socket exists, so
// the socket is never reachable between its creation and any chmod.
const (
	LocalSocket    = "admin.sock"
	LocalSocketDir = "recovery"
)

// SocketPath is where the recovery socket of an instance with stateDir lives.
func SocketPath(stateDir string) string {
	return filepath.Join(stateDir, LocalSocketDir, LocalSocket)
}

// maxSocketPath is the longest path a unix socket address can have on the
// platforms gonzbd runs on (macOS allows 104 bytes).
const maxSocketPath = 100

// ErrNoUser means the user to reset does not exist.
var ErrNoUser = errors.New("no such user")

// ResetPassword sets a new password for a user and signs the user out
// everywhere. With username "" it picks the only admin and refuses when there
// are several. resetTOTP also turns the user's two-factor codes off, for an
// admin who lost the device. Passkeys are removed too, unless keepPasskeys:
// a passkey registered from a stolen session would otherwise outlive the
// reset. It returns the name of the user it changed.
func ResetPassword(ctx context.Context, st *store.Store, username, password string, resetTOTP, keepPasskeys bool) (string, error) {
	if msg := checkPassword(password); msg != "" {
		return "", errors.New(msg)
	}
	hash, err := hashPassword(password)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC().Format(timeFormat)
	var name string
	err = st.Tx(ctx, func(tx *sql.Tx) error {
		var id int64
		if strings.TrimSpace(username) == "" {
			rows, err := tx.QueryContext(ctx, `SELECT id, username FROM users WHERE role = 'admin' ORDER BY id`)
			if err != nil {
				return err
			}
			defer func() { _ = rows.Close() }()
			var names []string
			for rows.Next() {
				var n string
				if err := rows.Scan(&id, &n); err != nil {
					return err
				}
				names = append(names, n)
			}
			if err := rows.Err(); err != nil {
				return err
			}
			switch len(names) {
			case 0:
				return ErrNoUser
			case 1:
				name = names[0]
			default:
				return fmt.Errorf("there are several admins (%s): name one with -user", strings.Join(names, ", "))
			}
		} else if err := tx.QueryRowContext(ctx, `SELECT id, username FROM users WHERE username = ? COLLATE NOCASE`, strings.TrimSpace(username)).Scan(&id, &name); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNoUser
			}
			return err
		}
		var tokenOnly bool
		if err := tx.QueryRowContext(ctx, `SELECT token_only = 1 FROM users WHERE id = ?`, id).Scan(&tokenOnly); err != nil {
			return err
		}
		if tokenOnly {
			return errTokenOnly
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = ?, password_changed_at = ? WHERE id = ?`, hash, now, now, id); err != nil {
			return err
		}
		if resetTOTP {
			if _, err := tx.ExecContext(ctx,
				`UPDATE users SET totp_secret = '', totp_pending = '', totp_last_step = 0, recovery_codes = '[]' WHERE id = ?`, id); err != nil {
				return err
			}
		}
		if !keepPasskeys {
			if _, err := tx.ExecContext(ctx, `DELETE FROM passkeys WHERE user_id = ?`, id); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE user_id = ?`, id)
		return err
	})
	return name, err
}

type resetRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	ResetTOTP bool   `json:"resetTotp"`
	// KeepPasskeys leaves the user's passkeys in place (the default removes them).
	KeepPasskeys bool `json:"keepPasskeys"`
}

// ServeLocal answers password recovery requests on the unix socket
// stateDir/admin.sock until ctx ends. A state directory whose path is too long
// for a socket address gets no socket (the command then works offline only).
func (s *Service) ServeLocal(ctx context.Context, stateDir string) error {
	path := SocketPath(stateDir)
	if len(path) > maxSocketPath {
		s.log.Warn("auth: no recovery socket: the state directory path is too long for one", "path_length", len(path))
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("recovery socket: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil { //nolint:gosec // a directory needs the x bit
		return fmt.Errorf("recovery socket: %w", err)
	}
	_ = os.Remove(path) // a stale socket of a crashed run
	ln, err := net.Listen("unix", path)
	if err != nil {
		return fmt.Errorf("recovery socket: %w", err)
	}
	_ = os.Chmod(path, 0o600)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /reset-password", func(w http.ResponseWriter, r *http.Request) {
		var req resetRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		name, err := ResetPassword(r.Context(), s.st, req.Username, req.Password, req.ResetTOTP, req.KeepPasskeys)
		switch {
		case errors.Is(err, ErrNoUser):
			writeError(w, http.StatusNotFound, err.Error())
		case err != nil:
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			s.log.Info("auth: password reset from the command line", "user", name)
			writeJSON(w, http.StatusOK, map[string]string{"username": name})
		}
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
		_ = os.Remove(path)
	}()
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// RequestLocalReset asks the running instance of stateDir to reset a password.
func RequestLocalReset(ctx context.Context, stateDir, username, password string, resetTOTP, keepPasskeys bool) (string, error) {
	path := SocketPath(stateDir)
	hc := &http.Client{Timeout: time.Minute, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", path)
		},
	}}
	body, _ := json.Marshal(resetRequest{username, password, resetTOTP, keepPasskeys}) //nolint:gosec // sent over the local socket to the running instance
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://gonzbd/reset-password", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("the running instance did not answer on %s: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
	var out struct {
		Username string `json:"username"`
		Error    string `json:"error"`
	}
	_ = json.Unmarshal(b, &out)
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return "", ErrNoUser
		}
		return "", errors.New(out.Error)
	}
	return out.Username, nil
}
