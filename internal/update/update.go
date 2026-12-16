// Package update is the optional check for a newer gonzbd release
// (GONZBD-154). It is off until an admin turns it on. When on it asks the
// GitHub releases API for the latest release at most once a day, through the
// outbound proxy, with the generic user agent "gonzbd/<version>" and nothing
// that identifies the installation or the user. A failure is quiet: it is
// logged at debug level and the next attempt is a day later.
package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/lazyre"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// DefaultURL is the releases API of the project.
const DefaultURL = "https://api.github.com/repos/piwi3910/gonzbd/releases/latest"

// Interval is the least time between two checks.
const Interval = 24 * time.Hour

// How often a running checker looks whether a check is due.
const wake = time.Hour

// Setting keys of the check's state.
const (
	keyChecked  = "update_last_checked"
	keyOK       = "update_last_ok"
	keyLatest   = "update_latest_version"
	keyURL      = "update_latest_url"
	keyNotified = "update_notified_version"
)

// Release is a published release.
type Release struct {
	Version string
	URL     string
}

// Options configure a Checker.
type Options struct {
	Settings *settings.Store
	// Version is the running version.
	Version string
	// URL is the releases endpoint; empty uses DefaultURL.
	URL string
	// Client performs the request; nil makes a client with a 15 second
	// timeout and no proxy.
	Client *http.Client
	Now    func() time.Time
	// Notify is called once for each newer release, after it was stored.
	Notify func(ctx context.Context, r Release)
	Logger *slog.Logger
}

// Checker runs the release check.
type Checker struct {
	o    Options
	kick chan struct{}
}

// New returns a Checker; start it with Run.
func New(o Options) *Checker {
	if o.URL == "" {
		o.URL = DefaultURL
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 15 * time.Second}
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Checker{o: o, kick: make(chan struct{}, 1)}
}

// Kick asks a running Checker to look now whether a check is due, for when
// the admin turns the check on. It does not skip the once-a-day limit.
func (c *Checker) Kick() {
	select {
	case c.kick <- struct{}{}:
	default:
	}
}

// Run checks when due until ctx ends.
func (c *Checker) Run(ctx context.Context) error {
	t := time.NewTicker(wake)
	defer t.Stop()
	for {
		_, _ = c.CheckIfDue(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		case <-c.kick:
		}
	}
}

// Status is what About shows.
type Status struct {
	Enabled bool `json:"enabled"`
	// Latest is the newest release found, "" before any check succeeded.
	Latest string `json:"latest,omitempty"`
	URL    string `json:"url,omitempty"`
	// Newer says Latest is newer than the running version. It is only true
	// while the check is on.
	Newer bool `json:"newer"`
	// CheckedAt is when the last check ran, nil before the first.
	CheckedAt *time.Time `json:"checked_at,omitempty"`
	// OK says the last check got an answer.
	OK bool `json:"ok"`
}

// Status reads the stored state.
func (c *Checker) Status(ctx context.Context) (Status, error) {
	var st Status
	var err error
	if st.Enabled, err = c.o.Settings.UpdateCheckEnabled(ctx); err != nil {
		return st, err
	}
	get := func(k string) string {
		if err != nil {
			return ""
		}
		var v string
		v, err = c.o.Settings.String(ctx, k, "")
		return v
	}
	st.Latest, st.URL = get(keyLatest), get(keyURL)
	checked, ok := get(keyChecked), get(keyOK)
	if err != nil {
		return st, err
	}
	if t, perr := time.Parse(time.RFC3339, checked); perr == nil {
		st.CheckedAt = &t
	}
	st.OK = ok == "true"
	st.Newer = st.Enabled && st.Latest != "" && Newer(st.Latest, c.o.Version)
	return st, nil
}

// CheckIfDue runs one check when the check is on and the last one is more
// than Interval ago. It reports whether it asked GitHub. A failed attempt
// counts: it is not repeated before the interval has passed.
func (c *Checker) CheckIfDue(ctx context.Context) (bool, error) {
	on, err := c.o.Settings.UpdateCheckEnabled(ctx)
	if err != nil || !on {
		return false, err
	}
	if last, _, _ := c.o.Settings.Get(ctx, keyChecked); last != "" {
		if t, err := time.Parse(time.RFC3339, last); err == nil && c.o.Now().Sub(t) < Interval {
			return false, nil
		}
	}
	if err := c.o.Settings.Set(ctx, keyChecked, c.o.Now().UTC().Format(time.RFC3339)); err != nil {
		return false, err
	}
	rel, ferr := c.fetch(ctx)
	if ferr != nil {
		c.o.Logger.Debug("update check failed", "err", ferr)
		_ = c.o.Settings.Set(ctx, keyOK, "false")
		return true, nil
	}
	for k, v := range map[string]string{keyOK: "true", keyLatest: rel.Version, keyURL: rel.URL} {
		if err := c.o.Settings.Set(ctx, k, v); err != nil {
			return true, err
		}
	}
	if Newer(rel.Version, c.o.Version) {
		if done, _, _ := c.o.Settings.Get(ctx, keyNotified); done != rel.Version {
			if err := c.o.Settings.Set(ctx, keyNotified, rel.Version); err != nil {
				return true, err
			}
			if c.o.Notify != nil {
				c.o.Notify(ctx, rel)
			}
		}
	}
	return true, nil
}

// fetch asks the releases endpoint for the latest release.
func (c *Checker) fetch(ctx context.Context) (Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.o.URL, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("User-Agent", "gonzbd/"+c.o.Version)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := c.o.Client.Do(req)
	if err != nil {
		return Release{}, errors.New("the release server could not be reached")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("the release server answered %d", resp.StatusCode)
	}
	var body struct {
		Tag        string `json:"tag_name"`
		URL        string `json:"html_url"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return Release{}, errors.New("the release answer was not understood")
	}
	if body.Tag == "" || body.Draft || body.Prerelease {
		return Release{}, errors.New("no release found")
	}
	if _, ok := parse(body.Tag); !ok {
		return Release{}, errors.New("the release has no version number")
	}
	u := body.URL
	if !strings.HasPrefix(u, "https://") {
		u = ""
	}
	return Release{Version: strings.TrimPrefix(body.Tag, "v"), URL: u}, nil
}

var (
	verRE   = lazyre.New(`^v?(\d+)\.(\d+)(?:\.(\d+))?(?:[-+](.+))?$`)
	describ = lazyre.New(`^\d+-g[0-9a-f]+`)
)

type version struct {
	n [3]int
	// pre is a semver pre-release such as "rc.1". A build made after a tag
	// (git describe: "-5-gabc123") counts as the tagged release.
	pre string
}

func parse(s string) (version, bool) {
	m := verRE.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return version{}, false
	}
	var v version
	for i := range 3 {
		if m[i+1] != "" {
			n, err := strconv.Atoi(m[i+1])
			if err != nil {
				return version{}, false
			}
			v.n[i] = n
		}
	}
	if suffix := m[4]; suffix != "" {
		if !describ.MatchString(suffix) {
			v.pre = suffix
		}
	}
	return v, true
}

// Newer reports whether release is newer than running. A running version
// that is not a version number (a "dev" build) is never older.
func Newer(release, running string) bool {
	r, ok := parse(release)
	if !ok {
		return false
	}
	c, ok := parse(running)
	if !ok {
		return false
	}
	for i := range 3 {
		if r.n[i] != c.n[i] {
			return r.n[i] > c.n[i]
		}
	}
	// Same numbers: a pre-release is older than the release.
	return c.pre != "" && r.pre == ""
}
