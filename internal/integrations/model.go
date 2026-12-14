// Package integrations connects gonzbd to the apps around it (GONZBD-211).
//
// An integration is a connection to one app (its address, its credentials as
// secrets sealed in backups, a path mapping and a category filter) plus rules.
// A rule pairs a trigger (a job was added, completed or failed, the queue
// finished, a disk is low, a server is down) with one of the actions the app
// supports (rescan the finished download, refresh a library, fire an event).
// Each kind of app is one entry of a table (see Apps); the schema of that table
// is what the API serves and the form is built from.
//
// Integrations are not notifications: notifications are messages for people,
// integrations make apps do something. They listen to the same activity
// stream, run through the outbound proxy with timeouts and a bounded retry,
// and keep a history of their runs.
package integrations

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/notify"
)

// Triggers, the events an action can run on.
const (
	JobAdded     = "job.added"
	JobCompleted = "job.completed" // after post-processing, the output is published
	JobFailed    = "job.failed"
	QueueDone    = "queue.finished"
	DiskLow      = "disk.low"
	QueuePaused  = "queue.paused"  // downloads stopped; the detail names the reason
	QueueResumed = "queue.resumed" // downloads started again
	ServerDown   = "server.down"
	UpdateAvail  = "update.available" // a newer release exists
	QuotaLow     = "quota.low"        // a server reached 75, 90 or 100 percent of its quota
)

// Triggers lists every trigger in the order the GUI shows them.
var Triggers = []string{JobAdded, JobCompleted, JobFailed, QueueDone, QueuePaused, QueueResumed, DiskLow, ServerDown, QuotaLow, UpdateAvail}

// TriggerLabels name the triggers for people.
var TriggerLabels = map[string]string{
	JobAdded: "Job added", JobCompleted: "Job completed", JobFailed: "Job failed",
	QueueDone: "Queue finished", QueuePaused: "Queue paused", QueueResumed: "Queue resumed", DiskLow: "Disk low", ServerDown: "Server down", QuotaLow: "Server quota", UpdateAvail: "Update available",
}

// Kinds of integration with no app table entry.
const KindCustom = "custom"

// Run statuses.
const (
	StatusOK       = "ok"
	StatusRetrying = "retrying"
	StatusFailed   = "failed"
	StatusSkipped  = "skipped"
)

// Bounds.
const (
	MaxIntegrations = 50
	MaxRules        = 24
	maxCategories   = 50
	// RunsPerIntegration is how many runs the history keeps for each integration.
	RunsPerIntegration = 200
	// Attempts is the first try plus five retries.
	Attempts = 6
	// MaskedSecret is what the API shows for a stored secret; a client sends it back to keep the secret.
	MaskedSecret = notify.MaskedSecret
)

// Rule runs Action when Trigger fires.
type Rule struct {
	Trigger string `json:"trigger"`
	Action  string `json:"action"`
}

// Custom is the request a custom webhook makes. It is the settings of the
// kind "custom"; the other kinds use Fields.
type Custom struct {
	URL    string `json:"url"`
	Method string `json:"method"`
	// Headers are sent with every call. A value may refer to a stored secret as {{secret:name}}.
	Headers         map[string]string `json:"headers"`
	PayloadTemplate string            `json:"payload_template"`
	// SigningSecret signs the body with HMAC-SHA256; the API shows it masked.
	SigningSecret string `json:"signing_secret,omitempty"`
}

// Last is the outcome of the most recent run.
type Last struct {
	At     time.Time `json:"at"`
	Status string    `json:"status"`
	OK     bool      `json:"ok"`
	Code   int       `json:"code,omitempty"`
	Error  string    `json:"error,omitempty"`
}

// Integration is one connection to an app.
type Integration struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	// Fields are the app's settings, named as the schema of its kind names
	// them; secrets show as MaskedSecret.
	Fields map[string]string `json:"fields"`
	// Custom holds the request of a custom webhook; nil for the other kinds.
	Custom *Custom `json:"custom,omitempty"`
	// Categories, when not empty, limits job triggers to jobs of these categories.
	Categories []string `json:"categories"`
	Rules      []Rule   `json:"rules"`
	Last       *Last    `json:"last,omitempty"`
}

// ValidationError names the field that failed validation.
type ValidationError struct{ Field, Detail string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Detail }

// ErrTooMany is returned when a limit on the number of rows is reached.
var ErrTooMany = errors.New("integrations: too many entries")

// Masked returns i with every set secret replaced by MaskedSecret.
func (i Integration) Masked() Integration {
	f := make(map[string]string, len(i.Fields))
	app, _ := AppOf(i.Kind)
	for k, v := range i.Fields {
		if fd, ok := app.field(k); ok && fd.Secret && v != "" {
			v = MaskedSecret
		}
		f[k] = v
	}
	i.Fields = f
	if i.Custom != nil {
		c := *i.Custom
		if c.SigningSecret != "" {
			c.SigningSecret = MaskedSecret
		}
		i.Custom = &c
	}
	return i
}

// KeepSecrets fills secrets a client sent masked from stored, the integration it replaces.
func (i *Integration) KeepSecrets(stored Integration) {
	same := i.Kind == stored.Kind
	for k, v := range i.Fields {
		if v == MaskedSecret {
			if same {
				i.Fields[k] = stored.Fields[k]
			} else {
				i.Fields[k] = ""
			}
		}
	}
	if i.Custom != nil && i.Custom.SigningSecret == MaskedSecret {
		i.Custom.SigningSecret = ""
		if same && stored.Custom != nil {
			i.Custom.SigningSecret = stored.Custom.SigningSecret
		}
	}
}

// HasMaskedSecret reports whether a secret is still the mask (a new integration cannot keep one).
func (i Integration) HasMaskedSecret() bool {
	for _, v := range i.Fields {
		if v == MaskedSecret {
			return true
		}
	}
	return i.Custom != nil && i.Custom.SigningSecret == MaskedSecret
}

// Secrets lists the literal secret values, to scrub from logs.
func (i Integration) Secrets() []string {
	app, _ := AppOf(i.Kind)
	var out []string
	for k, v := range i.Fields {
		if fd, ok := app.field(k); ok && fd.Secret && v != "" {
			out = append(out, v)
		}
	}
	if i.Custom != nil && i.Custom.SigningSecret != "" {
		out = append(out, i.Custom.SigningSecret)
	}
	return out
}

// Matches reports whether a job in category cat passes the category filter.
func (i Integration) Matches(job *notify.JobInfo) bool {
	return len(i.Categories) == 0 || job == nil || slices.Contains(i.Categories, job.Category)
}

// Validate checks i before it is stored and normalises it.
func (i *Integration) Validate() *ValidationError {
	bad := func(field, detail string) *ValidationError { return &ValidationError{Field: field, Detail: detail} }
	i.Name = strings.TrimSpace(i.Name)
	if i.Name == "" || utf8.RuneCountInString(i.Name) > 80 {
		return bad("name", "a name of 1 to 80 characters is required")
	}
	if len(i.Rules) > MaxRules {
		return bad("rules", "at most 24 rules")
	}
	if i.Categories == nil {
		i.Categories = []string{}
	}
	if len(i.Categories) > maxCategories {
		return bad("categories", "at most 50 categories")
	}
	for n, c := range i.Categories {
		i.Categories[n] = strings.TrimSpace(c)
		if i.Categories[n] == "" || len(c) > 64 {
			return bad("categories", "a category is 1 to 64 characters")
		}
	}
	i.Categories = dedupe(i.Categories)
	if i.Rules == nil {
		i.Rules = []Rule{}
	}
	seen := map[Rule]bool{}
	for _, r := range i.Rules {
		if !slices.Contains(Triggers, r.Trigger) {
			return bad("rules", "unknown trigger "+r.Trigger)
		}
		if seen[r] {
			return bad("rules", "the rule "+r.Trigger+" to "+r.Action+" is listed twice")
		}
		seen[r] = true
	}
	if i.Kind == KindCustom {
		return i.validateCustom()
	}
	app, ok := AppOf(i.Kind)
	if !ok {
		return bad("kind", "unknown kind "+i.Kind)
	}
	return app.validate(i)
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
