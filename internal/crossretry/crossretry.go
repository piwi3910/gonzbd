// Package crossretry holds the setting of the cross-protocol retry and the rules that say when a
// job qualifies for it (GONZBD-318): when a download fails for good, Gonzo may look for the same
// release in another protocol (a failed NZB looks for a torrent). The search and the retry chain
// build on this (GONZBD-319, GONZBD-320); this package decides nothing but eligibility and never
// writes.
package crossretry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/piwi3910/gonzo/internal/job"
)

// Key is the settings key the setting is stored under, as JSON.
const Key = "cross_protocol_retry"

// Limits of max_attempts.
const (
	DefaultMaxAttempts = 1
	MaxMaxAttempts     = 5
)

// Protocols a failed job can have come from (the job kinds that fail for good in a way another
// protocol can answer) and the ones to look in. A debrid job is never searched for: a torrent found
// goes through the routing rules, which may send it to a debrid service.
var (
	FromProtocols = []string{string(job.KindNZB), string(job.KindTorrent), string(job.KindDebrid)}
	ToProtocols   = []string{string(job.KindNZB), string(job.KindTorrent)}
)

// ErrInvalid is wrapped by every validation error; Field names the offending field.
var ErrInvalid = errors.New("crossretry: invalid setting")

// FieldError is a validation error for one field.
type FieldError struct {
	Field  string
	Detail string
}

func (e *FieldError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Detail) }
func (e *FieldError) Unwrap() error { return ErrInvalid }

// Settings is the general setting "Cross-protocol retry".
type Settings struct {
	// Enabled is the master switch; off until turned on.
	Enabled bool `json:"enabled"`
	// From are the protocols whose failed jobs are retried in another.
	From []string `json:"from"`
	// To are the protocols to look in, for a job of a protocol in From.
	To []string `json:"to"`
	// MaxAttempts is how many other releases are tried for one failed download, 1 to MaxMaxAttempts.
	MaxAttempts int `json:"max_attempts"`
	// CompatJobs says a job added through the SABnzbd or qBittorrent compatible API is eligible too.
	// Off by default: Sonarr and Radarr run their own retry for those.
	CompatJobs bool `json:"compat_jobs"`
}

// Default is the setting before anyone changes it.
func Default() Settings {
	return Settings{From: []string{string(job.KindNZB)}, To: []string{string(job.KindTorrent)}, MaxAttempts: DefaultMaxAttempts}
}

// Validate checks the setting; the error is a *FieldError.
func (s Settings) Validate() error {
	if err := checkList("from", s.From, FromProtocols); err != nil {
		return err
	}
	if err := checkList("to", s.To, ToProtocols); err != nil {
		return err
	}
	if !s.hasOtherProtocol() {
		return &FieldError{"to", "name at least one protocol other than those in from, or there is nothing to try"}
	}
	if s.MaxAttempts < 1 || s.MaxAttempts > MaxMaxAttempts {
		return &FieldError{"max_attempts", fmt.Sprintf("use a number from 1 to %d", MaxMaxAttempts)}
	}
	return nil
}

func checkList(field string, list, allowed []string) error {
	if len(list) == 0 {
		return &FieldError{field, "name at least one protocol"}
	}
	seen := map[string]bool{}
	for _, p := range list {
		if !slices.Contains(allowed, p) {
			return &FieldError{field, fmt.Sprintf("%q is not a protocol here; use %v", p, allowed)}
		}
		if seen[p] {
			return &FieldError{field, fmt.Sprintf("%q is listed twice", p)}
		}
		seen[p] = true
	}
	return nil
}

// hasOtherProtocol reports whether some protocol of To differs from some protocol of From.
func (s Settings) hasOtherProtocol() bool {
	for _, f := range s.From {
		for _, t := range s.To {
			if f != t {
				return true
			}
		}
	}
	return false
}

// Targets returns the protocols to look in for a failed job of protocol from: those of To other than
// from itself. It is empty when from is not in From.
func (s Settings) Targets(from string) []string {
	if !slices.Contains(s.From, from) {
		return nil
	}
	var out []string
	for _, t := range s.To {
		if t != from {
			out = append(out, t)
		}
	}
	return out
}

// KV is the settings store the setting lives in.
type KV interface {
	Get(ctx context.Context, key string) (value string, ok bool, err error)
	Set(ctx context.Context, key, value string) error
}

// Load reads the setting; Default until one is stored. A stored value that no longer parses or
// validates reads as the default with the switch off, so a damaged value never turns the retry on.
func Load(ctx context.Context, kv KV) (Settings, error) {
	v, ok, err := kv.Get(ctx, Key)
	if err != nil || !ok {
		return Default(), err
	}
	s := Default()
	if json.Unmarshal([]byte(v), &s) != nil || s.Validate() != nil {
		return Default(), nil
	}
	return s, nil
}

// Save validates and stores the setting.
func Save(ctx context.Context, kv KV, s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return kv.Set(ctx, Key, string(b))
}
