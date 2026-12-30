// Package notify sends Gonzo's notifications (GONZBD-135): ntfy, signed
// webhooks, email over SMTP and Apprise API endpoints. Channels are stored in
// SQLite with the events each one receives. Delivery runs in the main process
// from a bounded queue with bounded retries and backoff; a delivery that
// finally fails becomes an activity entry.
package notify

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// Kinds of channel.
const (
	KindNtfy    = "ntfy"
	KindWebhook = "webhook"
	KindEmail   = "email"
	KindApprise = "apprise"
)

// Event keys a channel can subscribe to, as Settings lists them.
const (
	EventJobFailed = "job.failed"
	// EventJobHeld is sent when Gonzo holds a job for a reason (a missing password, a full disk,
	// an unwanted file, a duplicate, a quota; GONZBD-256), once per hold. A burst of holds is one
	// summary. A job the user paused is not held.
	EventJobHeld      = "job.held"
	EventJobCompleted = "job.completed"
	EventDiskLow      = "disk.low"
	EventServerDown   = "server.down"
	// EventQuota is sent once per quota period for each threshold of a
	// server's quota that usage reaches (GONZBD-184).
	EventQuota     = "quota.low"
	EventQueueDone = "queue.finished"
	// EventQueuePaused and EventQueueResumed are sent when the queue stops or
	// starts issuing downloads, with the reason (manual, timed, a schedule
	// rule, vacation mode) in the detail (GONZBD-212).
	EventQueuePaused  = "queue.paused"
	EventQueueResumed = "queue.resumed"
	// EventUpdateAvailable is sent once for each newer release the update
	// check finds (GONZBD-154).
	EventUpdateAvailable = "update.available"
	// EventBackupFailed is sent when a backup could not be copied to a
	// remote destination (GONZBD-213), once for each backup.
	EventBackupFailed = "backup.upload_failed"
	// EventJobNotImported is sent once for a finished job whose output folder is
	// still in place after the configured time and no app picked up (GONZBD-261).
	EventJobNotImported = "job.not_imported"
	// EventDebridPremium is sent once for each debrid account whose premium ends within seven days
	// (or ended), per end date (GONZBD-295).
	EventDebridPremium = "debrid.premium_expiring"
	// EventSeedingGoal is sent once for a torrent whose seeding ended because its ratio or time
	// goal was reached (GONZBD-327). It carries a code and params, never a sentence (see Coded).
	EventSeedingGoal = "seeding.goal_reached"
	// EventKillSwitch is sent when the torrent kill switch changes state: down (the torrents are
	// held back) or up again, once for each change, never for each check (GONZBD-327).
	EventKillSwitch = "torrent.killswitch"
	// EventSourceDown is sent when a debrid account, a remote source or a site goes down and again
	// when it works (activity types source.down and source.up), once for each change of state and
	// never for each check (GONZBD-329). Usenet servers keep server.down. It carries a code and params.
	EventSourceDown = "source.down"
)

// Events lists every event key, in the order Settings shows them.
var Events = []string{EventJobFailed, EventJobHeld, EventJobCompleted, EventDiskLow, EventServerDown, EventQuota, EventQueueDone, EventQueuePaused, EventQueueResumed, EventUpdateAvailable, EventBackupFailed, EventJobNotImported, EventDebridPremium, EventSeedingGoal, EventKillSwitch, EventSourceDown}

// EventKey maps an activity type to the event key that decides which
// channels hear about it; "" means the entry is not notified.
func EventKey(activityType string) string {
	switch activityType {
	case "job.failed":
		return EventJobFailed
	case "job.completed":
		return EventJobCompleted
	case "job.held":
		return EventJobHeld
	case "storage.intake_paused", "storage.forecast_crossing":
		return EventDiskLow
	case "server.down", "server.errors":
		return EventServerDown
	case "quota.low":
		return EventQuota
	case "queue.finished":
		return EventQueueDone
	case "queue.paused":
		return EventQueuePaused
	case "queue.resumed":
		return EventQueueResumed
	case "update.available":
		return EventUpdateAvailable
	case "backup.upload_failed":
		return EventBackupFailed
	case "job.not_imported":
		return EventJobNotImported
	case "debrid.premium_expiring":
		return EventDebridPremium
	case "seeding.goal_reached":
		return EventSeedingGoal
	case "torrent.killswitch":
		return EventKillSwitch
	case "source.down", "source.up":
		return EventSourceDown
	}
	return ""
}

// Security modes of an SMTP channel.
const (
	SecNone     = "none"
	SecSTARTTLS = "starttls"
	SecTLS      = "tls"
)

// MaskedSecret is what the API shows for a stored secret, and what a client
// sends back to keep it.
const MaskedSecret = "********"

// Config is the settings of a channel; which fields apply depends on the
// kind. Secret, Token and Password are never returned by the API.
type Config struct {
	// URL is the ntfy server (default https://ntfy.sh), the webhook URL or
	// the Apprise API endpoint.
	URL   string `json:"url,omitempty"`
	Topic string `json:"topic,omitempty"` // ntfy
	Token string `json:"token,omitempty"` // ntfy access token (secret)
	// Secret signs a webhook body with HMAC-SHA256 (secret).
	Secret   string `json:"secret,omitempty"`
	Host     string `json:"host,omitempty"` // email
	Port     int    `json:"port,omitempty"`
	Security string `json:"security,omitempty"` // none, starttls or tls
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"` // secret
	From     string `json:"from,omitempty"`
	To       string `json:"to,omitempty"`  // comma separated
	Tag      string `json:"tag,omitempty"` // apprise
	// Fields holds the settings of every other kind of channel, named as the
	// provider's schema (see Providers) names them.
	Fields map[string]string `json:"fields,omitempty"`
}

// Channel is one destination.
type Channel struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Name    string   `json:"name"`
	Enabled bool     `json:"enabled"`
	Events  []string `json:"events"`
	Config  Config   `json:"config"`
	// Result of the last delivery; zero before the first.
	LastAt    time.Time `json:"last_at"`
	LastOK    bool      `json:"last_ok"`
	LastError string    `json:"last_error,omitempty"`
}

// urlIsSecret reports whether the URL of a channel of this kind is a secret:
// a webhook or Apprise endpoint carries its token in the path or the query.
// The ntfy server URL is not one.
func urlIsSecret(kind string) bool { return kind == KindWebhook || kind == KindApprise }

// Masked returns c with every set secret replaced by MaskedSecret.
func (c Channel) Masked() Channel {
	m := func(s string) string {
		if s == "" {
			return ""
		}
		return MaskedSecret
	}
	c.Config.Token, c.Config.Secret, c.Config.Password = m(c.Config.Token), m(c.Config.Secret), m(c.Config.Password)
	if urlIsSecret(c.Kind) {
		c.Config.URL = m(c.Config.URL)
	}
	if p, ok := providerOf(c.Kind); ok && len(c.Config.Fields) > 0 {
		f := make(map[string]string, len(c.Config.Fields))
		for k, v := range c.Config.Fields {
			if fd, _ := p.field(k); fd.Secret {
				v = m(v)
			}
			f[k] = v
		}
		c.Config.Fields = f
	}
	return c
}

// secretValues lists every secret the channel holds, to scrub from errors.
func (c Channel) secretValues() []string {
	out := []string{c.Config.Token, c.Config.Secret, c.Config.Password}
	if c.Config.URL != "" && c.Config.URL != MaskedSecret {
		// A webhook or Apprise URL is a secret: every path segment and query
		// value of it is scrubbed. The ntfy server URL only when it looks like
		// it carries a token.
		out = append(out, urlParts(c.Config.URL, !urlIsSecret(c.Kind))...)
	}
	if p, ok := providerOf(c.Kind); ok {
		for k, v := range c.Config.Fields {
			if fd, _ := p.field(k); fd.Secret {
				out = append(out, v)
			}
		}
	}
	return out
}

// HasMaskedSecret reports whether any secret is the mask.
func (c Channel) HasMaskedSecret() bool {
	return slices.Contains(c.secretValues(), MaskedSecret) || (urlIsSecret(c.Kind) && c.Config.URL == MaskedSecret)
}

// KeepSecrets fills secrets a client sent masked from stored, the channel it
// replaces; a masked secret on a channel of another kind is dropped.
func (c *Channel) KeepSecrets(stored Channel) {
	same := c.Kind == stored.Kind
	keep := func(in *string, old string) {
		if *in != MaskedSecret {
			return
		}
		if same {
			*in = old
		} else {
			*in = ""
		}
	}
	keep(&c.Config.Token, stored.Config.Token)
	keep(&c.Config.Secret, stored.Config.Secret)
	keep(&c.Config.Password, stored.Config.Password)
	if urlIsSecret(c.Kind) {
		keep(&c.Config.URL, stored.Config.URL)
	}
	if p, ok := providerOf(c.Kind); ok {
		for k, v := range c.Config.Fields {
			if fd, _ := p.field(k); fd.Secret && v == MaskedSecret {
				if same {
					c.Config.Fields[k] = stored.Config.Fields[k]
				} else {
					c.Config.Fields[k] = ""
				}
			}
		}
	}
}

// ValidationError names the field a channel failed validation on.
type ValidationError struct {
	Index  int // position in the submitted list
	Field  string
	Detail string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Detail }

// ValidURL reports whether raw is an absolute http or https URL with a host.
func ValidURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("must be an absolute http or https URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("the scheme must be http or https")
	}
	return nil
}

// Validate checks a channel before it is stored and normalises it.
func (c *Channel) Validate() *ValidationError {
	bad := func(field, detail string) *ValidationError { return &ValidationError{Field: field, Detail: detail} }
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" || len(c.Name) > 80 {
		return bad("name", "a name of 1 to 80 characters is required")
	}
	for _, e := range c.Events {
		if !slices.Contains(WebhookEvents, e) {
			return bad("events", "unknown event "+e)
		}
	}
	if c.Events == nil {
		c.Events = []string{}
	}
	c.Events = dedupe(c.Events)
	cfg := &c.Config
	switch c.Kind {
	case KindNtfy:
		if cfg.URL == "" {
			cfg.URL = "https://ntfy.sh"
		}
		if err := ValidURL(cfg.URL); err != nil {
			return bad("config.url", err.Error())
		}
		cfg.Topic = strings.TrimSpace(cfg.Topic)
		if cfg.Topic == "" || strings.ContainsAny(cfg.Topic, " /?#") {
			return bad("config.topic", "a topic without spaces or slashes is required")
		}
	case KindWebhook, KindApprise:
		if err := ValidURL(cfg.URL); err != nil {
			return bad("config.url", err.Error())
		}
	case KindEmail:
		if strings.TrimSpace(cfg.Host) == "" {
			return bad("config.host", "an SMTP host is required")
		}
		cfg.Host = strings.TrimSpace(cfg.Host)
		if cfg.Security == "" {
			cfg.Security = SecSTARTTLS
		}
		if !slices.Contains([]string{SecNone, SecSTARTTLS, SecTLS}, cfg.Security) {
			return bad("config.security", "must be none, starttls or tls")
		}
		if cfg.Port == 0 {
			cfg.Port = map[string]int{SecNone: 25, SecSTARTTLS: 587, SecTLS: 465}[cfg.Security]
		}
		if cfg.Port < 1 || cfg.Port > 65535 {
			return bad("config.port", "must be 1 to 65535")
		}
		if _, err := mail.ParseAddress(cfg.From); err != nil {
			return bad("config.from", "a valid sender address is required")
		}
		if len(recipients(cfg.To)) == 0 {
			return bad("config.to", "at least one valid recipient is required")
		}
		for _, a := range recipients(cfg.To) {
			if _, err := mail.ParseAddress(a); err != nil {
				return bad("config.to", a+" is not a valid address")
			}
		}
	default:
		p, ok := providerOf(c.Kind)
		if !ok {
			return bad("kind", "must be one of "+strings.Join(KindNames(), ", "))
		}
		return p.validate(cfg)
	}
	return nil
}

func dedupe(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

func recipients(to string) []string {
	var out []string
	for _, a := range strings.FieldsFunc(to, func(r rune) bool { return r == ',' || r == ';' }) {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}
	return out
}

// Repo stores channels.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

// List returns every channel in display order.
func (r *Repo) List(ctx context.Context) ([]Channel, error) {
	rows, err := r.st.Read().QueryContext(ctx,
		`SELECT id, kind, name, enabled, config, events, last_at, last_ok, last_error FROM notification_channels ORDER BY position, rowid`)
	if err != nil {
		return nil, fmt.Errorf("notify: list channels: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Channel{}
	for rows.Next() {
		var c Channel
		var en, ok int
		var cfg, evs, at string
		if err := rows.Scan(&c.ID, &c.Kind, &c.Name, &en, &cfg, &evs, &at, &ok, &c.LastError); err != nil {
			return nil, err
		}
		c.Enabled, c.LastOK = en != 0, ok != 0
		c.LastAt, _ = time.Parse(time.RFC3339Nano, at)
		if err := json.Unmarshal([]byte(cfg), &c.Config); err != nil {
			return nil, fmt.Errorf("notify: channel %s config: %w", c.ID, err)
		}
		if err := json.Unmarshal([]byte(evs), &c.Events); err != nil || c.Events == nil {
			c.Events = []string{}
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Get returns the channel with id; ok is false when there is none.
func (r *Repo) Get(ctx context.Context, id string) (Channel, bool, error) {
	all, err := r.List(ctx)
	if err != nil {
		return Channel{}, false, err
	}
	for _, c := range all {
		if c.ID == id {
			return c, true, nil
		}
	}
	return Channel{}, false, nil
}

// Replace makes list the whole set of channels: listed ones are inserted or
// updated (their delivery results kept), the rest deleted.
func (r *Repo) Replace(ctx context.Context, list []Channel) error {
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		keep := make([]any, 0, len(list))
		marks := make([]string, 0, len(list))
		for i, c := range list {
			cfg, _ := json.Marshal(c.Config) //nolint:gosec // the secrets are stored; the API only ever returns Masked copies
			evs, _ := json.Marshal(c.Events)
			en := 0
			if c.Enabled {
				en = 1
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO notification_channels(id, kind, name, enabled, config, events, position) VALUES (?, ?, ?, ?, ?, ?, ?)
				 ON CONFLICT(id) DO UPDATE SET kind = excluded.kind, name = excluded.name, enabled = excluded.enabled,
				   config = excluded.config, events = excluded.events, position = excluded.position`,
				c.ID, c.Kind, c.Name, en, string(cfg), string(evs), i); err != nil {
				return err
			}
			keep = append(keep, c.ID)
			marks = append(marks, "?")
		}
		if len(list) == 0 {
			_, err := tx.ExecContext(ctx, `DELETE FROM notification_channels`)
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM notification_channels WHERE id NOT IN (`+strings.Join(marks, ",")+`)`, keep...) //nolint:gosec // only "?" placeholders are joined
		return err
	})
	if err != nil {
		return fmt.Errorf("notify: save channels: %w", err)
	}
	return nil
}

// SetResult records the outcome of a delivery.
func (r *Repo) SetResult(ctx context.Context, id string, at time.Time, ok bool, errText string) error {
	n := 0
	if ok {
		n = 1
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`UPDATE notification_channels SET last_at = ?, last_ok = ?, last_error = ? WHERE id = ?`,
			at.UTC().Format(time.RFC3339Nano), n, errText, id)
		return err
	})
}

// NewID returns a fresh channel id.
func NewID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// SecretValues lists the literal secrets of every channel (tokens, passwords,
// webhook URLs that carry tokens), for the diagnostics bundle's second line
// of defence.
func (r *Repo) SecretValues(ctx context.Context) []string {
	cs, err := r.List(ctx)
	if err != nil {
		return nil
	}
	var out []string
	for _, c := range cs {
		for _, s := range c.secretValues() {
			if s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}
