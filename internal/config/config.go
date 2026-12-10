// Package config loads and validates gonzbd's runtime configuration.
//
// The optional config file is JSON. Unknown keys are rejected with the key
// named. Environment variables (GONZBD_*) override file values, which
// override the defaults.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/storage"
)

// Config is the effective runtime configuration.
type Config struct {
	Listen        string `json:"listen"`
	StateDir      string `json:"state_dir"`
	TempDir       string `json:"temp_dir"`
	IncompleteDir string `json:"incomplete_dir"`
	CompleteDir   string `json:"complete_dir"`
	LogLevel      string `json:"log_level"`
	BaseURL       string `json:"base_url"`

	// MinFreeIncomplete and MinFreeComplete are free-space floors in bytes.
	// Below MinFreeIncomplete on IncompleteDir, running jobs wait for space
	// instead of failing; MinFreeComplete is kept free on CompleteDir when
	// output has to be copied there. 0 disables the check.
	MinFreeIncomplete int64 `json:"min_free_incomplete"`
	MinFreeComplete   int64 `json:"min_free_complete"`
}

// DefaultMinFree is the default free-space floor of each download directory.
const DefaultMinFree int64 = 1 << 30

// Default returns the built-in defaults.
func Default() Config {
	return Config{
		Listen:        ":8080",
		StateDir:      "/config",
		TempDir:       "/tmp/gonzbd",
		IncompleteDir: "/downloads/incomplete",
		CompleteDir:   "/downloads/complete",
		LogLevel:      "info",

		MinFreeIncomplete: DefaultMinFree,
		MinFreeComplete:   DefaultMinFree,
	}
}

// Load builds a Config from defaults, the optional JSON file at path (empty
// means no file) and environ (in os.Environ form). It does not validate.
func Load(path string, environ []string) (Config, error) {
	c := Default()
	if path != "" {
		data, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return Config{}, fmt.Errorf("config file %q: %w", path, err)
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			return Config{}, fmt.Errorf("config file %q: %s", path, describeJSONError(err))
		}
		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
			return Config{}, fmt.Errorf("config file %q: unexpected data after the JSON object", path)
		}
	}
	env := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	for name, dst := range map[string]*string{
		"GONZBD_LISTEN":         &c.Listen,
		"GONZBD_STATE_DIR":      &c.StateDir,
		"GONZBD_TEMP_DIR":       &c.TempDir,
		"GONZBD_INCOMPLETE_DIR": &c.IncompleteDir,
		"GONZBD_COMPLETE_DIR":   &c.CompleteDir,
		"GONZBD_LOG_LEVEL":      &c.LogLevel,
		"GONZBD_BASE_URL":       &c.BaseURL,
	} {
		if v, ok := env[name]; ok {
			*dst = v
		}
	}
	for name, dst := range map[string]*int64{
		"GONZBD_MIN_FREE_INCOMPLETE": &c.MinFreeIncomplete,
		"GONZBD_MIN_FREE_COMPLETE":   &c.MinFreeComplete,
	} {
		if v, ok := env[name]; ok {
			n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return Config{}, fmt.Errorf("%s %q: must be a whole number of bytes", name, v)
			}
			*dst = n
		}
	}
	return c, nil
}

// describeJSONError turns encoding/json errors into messages that name the key.
func describeJSONError(err error) string {
	if key, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		return "unknown key " + key
	}
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) {
		return fmt.Sprintf("key %q must be a %s, got %s", te.Field, te.Type, te.Value)
	}
	return err.Error()
}

var logLevels = map[string]bool{"debug": true, "info": true, "warn": true, "error": true}

// Validate checks every value and verifies the directories are usable.
func (c Config) Validate() error {
	var errs []error
	if err := validateListen(c.Listen); err != nil {
		errs = append(errs, fmt.Errorf("listen %q: %w", c.Listen, err))
	}
	if !logLevels[c.LogLevel] {
		errs = append(errs, fmt.Errorf("log_level %q: must be one of debug, info, warn, error", c.LogLevel))
	}
	if c.BaseURL != "" && (!strings.HasPrefix(c.BaseURL, "/") || strings.HasSuffix(c.BaseURL, "/")) {
		errs = append(errs, fmt.Errorf("base_url %q: must be empty or start with / and not end with /", c.BaseURL))
	}
	for _, d := range []struct{ key, path string }{
		{"state_dir", c.StateDir},
		{"temp_dir", c.TempDir},
		{"incomplete_dir", c.IncompleteDir},
		{"complete_dir", c.CompleteDir},
	} {
		if err := checkDir(d.path); err != nil {
			errs = append(errs, fmt.Errorf("%s %w", d.key, err))
		}
	}
	for _, m := range []struct {
		key string
		n   int64
	}{{"min_free_incomplete", c.MinFreeIncomplete}, {"min_free_complete", c.MinFreeComplete}} {
		if m.n < 0 {
			errs = append(errs, fmt.Errorf("%s %d: must not be negative (0 disables the check)", m.key, m.n))
		}
	}
	return errors.Join(errs...)
}

func validateListen(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("must be host:port: %w", err)
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("port %q is not numeric", port)
	}
	if n < 1 || n > 65535 {
		return fmt.Errorf("port %d is out of range 1-65535", n)
	}
	return nil
}

// checkDir applies the documented directory rule: a configured directory
// that does not exist is created (the container image pre-creates them, so
// this only matters for bare-metal runs); one that exists must be a writable
// directory. The error names the path and the reason.
func checkDir(path string) error {
	return ValidateDirectory(path)
}

// ValidateDirectory is what saving a directory setting runs: create it when
// missing, then require a writable directory. The returned error is a
// *storage.DirError whose message states the reason.
func ValidateDirectory(path string) error {
	return storage.ValidateDir(path, storage.ValidateOptions{Create: true})
}

// LogValue implements slog.LogValuer. Fields whose key looks secret are
// masked; none exist yet, but new fields are routed through the same check.
func (c Config) LogValue() slog.Value {
	attrs := []slog.Attr{
		slog.String("listen", c.Listen),
		slog.String("state_dir", c.StateDir),
		slog.String("temp_dir", c.TempDir),
		slog.String("incomplete_dir", c.IncompleteDir),
		slog.String("complete_dir", c.CompleteDir),
		slog.String("log_level", c.LogLevel),
		slog.String("base_url", c.BaseURL),
		slog.Int64("min_free_incomplete", c.MinFreeIncomplete),
		slog.Int64("min_free_complete", c.MinFreeComplete),
	}
	for i, a := range attrs {
		attrs[i] = maskSecret(a)
	}
	return slog.GroupValue(attrs...)
}

func maskSecret(a slog.Attr) slog.Attr {
	k := strings.ToLower(a.Key)
	for _, s := range []string{"password", "secret", "token", "apikey", "api_key"} {
		if strings.Contains(k, s) && a.Value.String() != "" {
			return slog.String(a.Key, "***")
		}
	}
	return a
}
