package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup"
	"github.com/piwi3910/gonzbd/internal/buildinfo"
	"github.com/piwi3910/gonzbd/internal/config"
	"github.com/piwi3910/gonzbd/internal/store"
)

// backupCmd is `gonzbd backup -o file`.
//
// Without -url it works offline on the state directory and refuses when an
// instance is running (it holds the directory lock): use -url then. With
// -url it signs in to the running instance (password from
// GONZBD_BACKUP_PASSWORD, never a flag) and downloads POST /api/v1/backup,
// which snapshots the database online.
func backupCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("o", "", "output file (.tar.gz); required")
	configPath := fs.String("config", os.Getenv("GONZBD_CONFIG"), "path to the JSON config file (offline mode)")
	baseURL := fs.String("url", "", "base URL of a running instance, e.g. http://localhost:8080 (online mode)")
	user := fs.String("user", "admin", "admin user name (online mode)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *out == "" || fs.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: gonzbd backup -o file.tar.gz [-url http://host:port -user name | -config file]")
		return 2
	}
	ctx := context.Background()
	// The secrets are sealed with the instance backup key. A passphrase from
	// the environment, never a flag, seals them instead.
	passphrase := os.Getenv("GONZBD_BACKUP_PASSPHRASE")
	var err error
	if *baseURL != "" {
		err = backupOnline(ctx, *baseURL, *user, os.Getenv("GONZBD_BACKUP_PASSWORD"), passphrase, *out)
	} else {
		err = backupOffline(ctx, *configPath, os.Environ(), passphrase, *out)
	}
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd backup: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "backup written to %s\n", *out)
	if passphrase == "" {
		fmt.Fprintln(stderr, "note: the secrets in this backup are encrypted with the instance backup key (backup.key in the state directory); keep a copy of that key somewhere else, or set GONZBD_BACKUP_PASSPHRASE to seal them with a passphrase")
	} else {
		fmt.Fprintln(stderr, "note: the secrets in this backup are encrypted with your passphrase; without it they cannot be recovered")
	}
	return 0
}

func backupOffline(ctx context.Context, configPath string, environ []string, passphrase, out string) error {
	cfg, err := config.Load(configPath, environ)
	if err != nil {
		return err
	}
	lock, err := backup.LockState(cfg.StateDir)
	if err != nil {
		if errors.Is(err, backup.ErrInUse) {
			return fmt.Errorf("%w; back up the running instance with -url instead", err)
		}
		return err
	}
	defer func() { _ = lock.Unlock() }()
	dbPath := filepath.Join(cfg.StateDir, backup.DBFile)
	if _, err := os.Stat(dbPath); err != nil {
		return fmt.Errorf("no database at %s: %w", dbPath, err)
	}
	st, err := store.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()
	key, err := backup.LoadOrCreateKey(cfg.StateDir)
	if err != nil {
		return err
	}
	_, err = backup.WriteFile(ctx, st, out, backup.Options{AppVersion: buildinfo.Version, TempDir: cfg.StateDir, Key: key, Passphrase: passphrase, PluginsDir: filepath.Join(cfg.StateDir, backup.PluginsDir)})
	return err
}

func backupOnline(ctx context.Context, base, user, password, passphrase, out string) error {
	if password == "" {
		return errors.New("set GONZBD_BACKUP_PASSWORD to the admin password")
	}
	base = strings.TrimRight(base, "/")
	jar, err := cookiejar.New(nil)
	if err != nil {
		return err
	}
	hc := &http.Client{Jar: jar, Timeout: 10 * time.Minute}
	post := func(path, csrf string, body []byte) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", originOf(base))
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		return hc.Do(req)
	}
	creds, _ := json.Marshal(map[string]string{"username": user, "password": password})
	resp, err := post("/api/v1/auth/login", "", creds)
	if err != nil {
		return err
	}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	err = decodeOK(resp, &sess, "sign in")
	if err != nil {
		return err
	}
	var reqBody []byte
	if passphrase != "" {
		reqBody, _ = json.Marshal(map[string]string{"passphrase": passphrase})
	}
	resp, err = post("/api/v1/backup", sess.CSRFToken, reqBody)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
		return fmt.Errorf("backup request: %s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	tmp := out + ".part"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // user-chosen output path
	if err != nil {
		return err
	}
	_, err = io.Copy(f, resp.Body)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, out)
}

func originOf(base string) string {
	// scheme://host[:port] of a base URL that may carry a path prefix.
	i := strings.Index(base, "://")
	if i < 0 {
		return base
	}
	rest := base[i+3:]
	if j := strings.Index(rest, "/"); j >= 0 {
		rest = rest[:j]
	}
	return base[:i+3] + rest
}

func decodeOK(resp *http.Response, v any, what string) error {
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s: %s", what, resp.Status, strings.TrimSpace(string(b)))
	}
	return json.Unmarshal(b, v)
}

// restoreCmd is `gonzbd restore file`: offline only.
func restoreCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", os.Getenv("GONZBD_CONFIG"), "path to the JSON config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: gonzbd restore [-config file] backup.tar.gz")
		return 2
	}
	cfg, err := config.Load(*configPath, os.Environ())
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd restore: %v\n", err)
		return 1
	}
	// A backup made by this instance opens with the key in the state
	// directory. Another instance's backup needs its key (64 hexadecimal
	// characters) in GONZBD_BACKUP_KEY, or the passphrase it was sealed with.
	u := backup.Unlock{Passphrase: os.Getenv("GONZBD_BACKUP_PASSPHRASE")}
	if k := os.Getenv("GONZBD_BACKUP_KEY"); k != "" {
		if u.Key, err = backup.ParseKey(k); err != nil {
			fmt.Fprintf(stderr, "gonzbd restore: GONZBD_BACKUP_KEY: %v\n", err)
			return 1
		}
	}
	lock, err := backup.LockState(cfg.StateDir)
	if err != nil {
		if errors.Is(err, backup.ErrInUse) {
			err = fmt.Errorf("%w; stop gonzbd before restoring", err)
		}
		fmt.Fprintf(stderr, "gonzbd restore: %v\n", err)
		return 1
	}
	defer func() { _ = lock.Unlock() }()
	m, err := backup.RestoreUnlock(context.Background(), lock, cfg.StateDir, fs.Arg(0), u)
	if err != nil {
		fmt.Fprintf(stderr, "gonzbd restore: %v\n", err)
		return 1
	}
	switch m.SecretsState() {
	case backup.SecretsPlain:
		fmt.Fprintf(stderr, "warning: %s\n", backup.SecretsWarning)
	case backup.SecretsEncrypted:
		if !restoredSecrets(m, u, cfg.StateDir) {
			fmt.Fprintln(stderr, "note: the backup's secrets are encrypted and neither its backup key (GONZBD_BACKUP_KEY) nor its passphrase (GONZBD_BACKUP_PASSPHRASE) was given: server passwords and API keys were not restored; the ones already in place were kept")
		}
	}
	fmt.Fprintf(stdout, "restored the backup of %s (gonzbd %s, schema %d) into %s\n",
		m.CreatedAt.Format(time.RFC3339), m.AppVersion, m.SchemaVersion, cfg.StateDir)
	fmt.Fprintf(stdout, "the previous database is kept as %s\n", filepath.Join(cfg.StateDir, backup.DBFile+".pre-restore"))
	fmt.Fprintln(stdout, "start gonzbd: it reconciles jobs against the files on disk at startup")
	return 0
}

// restoredSecrets reports whether a restore of a backup with encrypted
// secrets opened them: with what was given, or with the key kept in stateDir.
func restoredSecrets(m backup.Manifest, u backup.Unlock, stateDir string) bool {
	if m.Secrets == nil {
		return false
	}
	if u.Passphrase != "" || len(u.Key) > 0 {
		return true
	}
	b, err := os.ReadFile(filepath.Join(stateDir, backup.KeyFile)) //nolint:gosec // fixed name in the state dir
	return err == nil && m.Secrets.ByKey() && backup.KeyID(b) == m.Secrets.KeyID
}
