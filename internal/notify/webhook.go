package notify

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Webhooks (GONZBD-139): outgoing HTTP calls on events, in place of
// SABnzbd's post-processing scripts. gonzbd calls a URL; it never runs code.
// They share the dispatcher's bounded queue with the notification channels.

// EventJobAdded is a webhook-only event: a job was added to the queue.
const EventJobAdded = "job.added"

// WebhookEvents lists the events a webhook can subscribe to, in the order
// Settings shows them.
var WebhookEvents = append([]string{EventJobAdded}, Events...)

// Webhook bounds.
const (
	// MaxWebhooks bounds the configured webhooks.
	MaxWebhooks = 50
	// MaxSecrets bounds the stored webhook secrets.
	MaxSecrets = 50
	// DeliveryLogSize is how many attempts the per-webhook delivery list returns
	// at most; the log itself is bounded by its retention.
	DeliveryLogSize = 100
	// WebhookAttempts is the first try plus five retries.
	WebhookAttempts = 6
	// MaxRedirects is how many redirects a webhook call follows.
	MaxRedirects = 3
	// MaxResponseBody is how much of a response body the log keeps.
	MaxResponseBody = 1024

	maxHeaders       = 20
	maxHeaderValue   = 1024
	maxTemplateBytes = 8192
	maxCategories    = 50
)

// WebhookBackoff is the wait before each retry of a webhook call.
var WebhookBackoff = []time.Duration{2 * time.Second, 10 * time.Second, time.Minute, 5 * time.Minute, 15 * time.Minute}

// Delivery statuses.
const (
	StatusOK       = "ok"
	StatusRetrying = "retrying"
	StatusFailed   = "failed"
)

// JobInfo is the job an event is about, as a webhook payload carries it.
type JobInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	State       string `json:"state"`
	Bytes       int64  `json:"bytes"`
	OutputPath  string `json:"output_path,omitempty"`
	TookSeconds int64  `json:"took_seconds,omitempty"`
	Repaired    bool   `json:"repaired"`
}

// Webhook is one outgoing call.
type Webhook struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Method string `json:"method"`
	// Headers are sent with every call. A value may refer to a stored secret
	// as {{secret:name}}; the reference is kept, the secret is not.
	Headers map[string]string `json:"headers"`
	Events  []string          `json:"events"`
	// Categories, when not empty, limits events about a job to jobs of these
	// categories. Events that are not about a job are not limited.
	Categories []string `json:"categories"`
	// PayloadTemplate replaces the default JSON body; see RenderPayload.
	PayloadTemplate string `json:"payload_template"`
	// SigningSecret signs the body with HMAC-SHA256 into SignatureHeader. The
	// API shows it masked.
	SigningSecret string `json:"signing_secret,omitempty"`
	Enabled       bool   `json:"enabled"`

	Last *LastDelivery `json:"last,omitempty"`
}

// LastDelivery is the outcome of the most recent attempt.
type LastDelivery struct {
	At time.Time `json:"at"`
	// Status is ok, retrying (a retry is waiting) or failed.
	Status string `json:"status"`
	OK     bool   `json:"ok"`
	Code   int    `json:"code,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Masked returns w with the signing secret replaced by MaskedSecret.
func (w Webhook) Masked() Webhook {
	if w.SigningSecret != "" {
		w.SigningSecret = MaskedSecret
	}
	return w
}

// Delivery is one attempt, as the delivery log shows it. Webhooks, channels
// and web push share it (see Log).
type Delivery struct {
	ID           int64     `json:"id"`
	EventID      int64     `json:"event_id,omitempty"`
	Kind         string    `json:"kind,omitempty"`        // channel, webhook or push
	TargetID     string    `json:"target_id,omitempty"`   // the channel, webhook or "push"
	TargetName   string    `json:"target_name,omitempty"` // as the user named it
	Method       string    `json:"method,omitempty"`      // the channel type: discord, email, webhook, push, ...
	At           time.Time `json:"at"`
	Event        string    `json:"event"`
	Attempt      int       `json:"attempt"`
	Status       string    `json:"status"` // ok, retrying, failed or skipped
	Reason       string    `json:"reason,omitempty"`
	DurationMS   int64     `json:"duration_ms"`
	HTTPMethod   string    `json:"http_method,omitempty"`
	Target       string    `json:"target,omitempty"` // host and path, without secrets
	Signed       bool      `json:"signed,omitempty"`
	Request      string    `json:"request,omitempty"` // body preview, scrubbed
	ResponseCode int       `json:"response_code,omitempty"`
	ResponseBody string    `json:"response_body,omitempty"`
	Error        string    `json:"error,omitempty"`
}

var (
	secretName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,39}$`)
	// secretRef matches {{secret:name}} and the shorter {secret:name}.
	secretRef   = regexp.MustCompile(`\{\{secret:([A-Za-z0-9_.-]+)\}\}|\{secret:([A-Za-z0-9_.-]+)\}`)
	headerToken = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")
	placeholder = regexp.MustCompile(`\{\{\s*([a-z_.]+)\s*\}\}`)
)

// ValidSecretName reports whether name can name a webhook secret.
func ValidSecretName(name string) bool { return secretName.MatchString(name) }

// SecretRefs lists the secret names s refers to.
func SecretRefs(s string) []string {
	var out []string
	for _, m := range secretRef.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1]+m[2])
	}
	return out
}

// reservedHeaders are set by the HTTP client or by gonzbd itself.
var reservedHeaders = []string{"host", "content-length", "transfer-encoding", "connection", "x-gonzbd-signature", "x-gonzbd-event", "x-gonzbd-delivery"}

// templateFields are the placeholders of a payload template.
var templateFields = []string{
	"event", "at", "level", "source", "title", "detail", "target_id",
	"job.id", "job.name", "job.category", "job.state", "job.bytes", "job.output_path", "job.took_seconds", "job.repaired",
}

// Validate checks a webhook before it is stored and normalises it.
func (w *Webhook) Validate() *ValidationError {
	bad := func(field, detail string) *ValidationError { return &ValidationError{Field: field, Detail: detail} }
	w.Name = strings.TrimSpace(w.Name)
	if w.Name == "" || utf8.RuneCountInString(w.Name) > 80 {
		return bad("name", "a name of 1 to 80 characters is required")
	}
	w.URL = strings.TrimSpace(w.URL)
	if err := ValidURL(w.URL); err != nil {
		return bad("url", err.Error())
	}
	if len(w.URL) > 2048 {
		return bad("url", "at most 2048 characters")
	}
	if w.Method == "" {
		w.Method = http.MethodPost
	}
	if w.Method != http.MethodPost && w.Method != http.MethodPut && w.Method != http.MethodGet {
		return bad("method", "must be POST, PUT or GET")
	}
	if len(w.Headers) > maxHeaders {
		return bad("headers", "at most "+strconv.Itoa(maxHeaders)+" headers")
	}
	if w.Headers == nil {
		w.Headers = map[string]string{}
	}
	for name, v := range w.Headers {
		if !headerToken.MatchString(name) {
			return bad("headers", name+" is not a valid header name")
		}
		if slices.Contains(reservedHeaders, strings.ToLower(name)) {
			return bad("headers", name+" is set by gonzbd and cannot be overridden")
		}
		if len(v) > maxHeaderValue || strings.ContainsAny(v, "\r\n\x00") {
			return bad("headers", "the value of "+name+" must be one line of at most "+strconv.Itoa(maxHeaderValue)+" characters")
		}
		for _, ref := range SecretRefs(v) {
			if !ValidSecretName(ref) {
				return bad("headers", ref+" is not a valid secret name")
			}
		}
	}
	for _, e := range w.Events {
		if !slices.Contains(WebhookEvents, e) {
			return bad("events", "unknown event "+e)
		}
	}
	w.Events = dedupe(w.Events)
	if w.Categories == nil {
		w.Categories = []string{}
	}
	if len(w.Categories) > maxCategories {
		return bad("categories", "at most "+strconv.Itoa(maxCategories)+" categories")
	}
	for i, c := range w.Categories {
		w.Categories[i] = strings.TrimSpace(c)
		if w.Categories[i] == "" || len(c) > 64 {
			return bad("categories", "a category is 1 to 64 characters")
		}
	}
	w.Categories = dedupe(w.Categories)
	if len(w.PayloadTemplate) > maxTemplateBytes {
		return bad("payload_template", "at most "+strconv.Itoa(maxTemplateBytes)+" bytes")
	}
	for _, m := range placeholder.FindAllStringSubmatch(w.PayloadTemplate, -1) {
		if !slices.Contains(templateFields, m[1]) {
			return bad("payload_template", "unknown placeholder {{"+m[1]+"}}; use "+strings.Join(templateFields, ", "))
		}
	}
	if len(w.SigningSecret) > 256 {
		return bad("signing_secret", "at most 256 characters")
	}
	return nil
}

// KeepSecrets fills a signing secret the client sent masked from stored.
func (w *Webhook) KeepSecrets(stored Webhook) {
	if w.SigningSecret == MaskedSecret {
		w.SigningSecret = stored.SigningSecret
	}
}

// Matches reports whether the webhook subscribes to an event about job.
func (w Webhook) Matches(event string, job *JobInfo) bool {
	if !w.Enabled || !slices.Contains(w.Events, event) {
		return false
	}
	if len(w.Categories) > 0 && job != nil {
		return slices.Contains(w.Categories, job.Category)
	}
	return true
}

// ---- payload ----

// body is the default payload of a webhook call:
//
//	{"event":"job.completed","at":"2026-12-12T14:58:02Z","level":"success","source":"job",
//	 "title":"…","detail":"…","job":{"id":"…","name":"…","category":"…","state":"completed",
//	 "bytes":1,"output_path":"…","took_seconds":662,"repaired":false}}
//
// "job" is present when the event is about a job. The signature is in the
// X-Gonzbd-Signature header, not in the body.
type body struct {
	Event  string    `json:"event"`
	At     time.Time `json:"at"`
	Level  string    `json:"level"`
	Source string    `json:"source"`
	Title  string    `json:"title"`
	Detail string    `json:"detail,omitempty"`
	Job    *JobInfo  `json:"job,omitempty"`
}

// RenderPayload builds the body of a call. Without a template it is the
// fixed JSON schema above. A template is rendered by replacing {{field}}
// placeholders (see templateFields): text values are escaped for the inside
// of a JSON string literal, so "title": "{{title}}" stays valid JSON; numbers
// and booleans are written as they are. Nothing else is interpreted.
func RenderPayload(w Webhook, m Message, job *JobInfo) []byte {
	if w.PayloadTemplate == "" {
		b, _ := json.Marshal(body{Event: m.Type, At: m.At.UTC(), Level: m.Level, Source: m.Source, Title: m.Title, Detail: m.Detail, Job: job})
		return b
	}
	var j JobInfo
	if job != nil {
		j = *job
	}
	esc := func(s string) string {
		b, _ := json.Marshal(s)
		return string(b[1 : len(b)-1])
	}
	vals := map[string]string{
		"event": esc(m.Type), "at": m.At.UTC().Format(time.RFC3339), "level": esc(m.Level), "source": esc(m.Source),
		"title": esc(m.Title), "detail": esc(m.Detail), "target_id": esc(m.TargetID),
		"job.id": esc(j.ID), "job.name": esc(j.Name), "job.category": esc(j.Category), "job.state": esc(j.State),
		"job.bytes": strconv.FormatInt(j.Bytes, 10), "job.output_path": esc(j.OutputPath),
		"job.took_seconds": strconv.FormatInt(j.TookSeconds, 10), "job.repaired": strconv.FormatBool(j.Repaired),
	}
	return []byte(placeholder.ReplaceAllStringFunc(w.PayloadTemplate, func(s string) string {
		return vals[placeholder.FindStringSubmatch(s)[1]]
	}))
}

// SampleJob and SampleMessage are what a test call and the editor's payload
// preview use for an event.
func SampleMessage(event string, now time.Time) (Message, *JobInfo) {
	m := Message{Type: event, At: now, Level: "info", Source: "job", Title: "Cosmos.Laundromat.2160p completed", Detail: "movies · 24.1 GB", TargetType: "job", TargetID: "job_sample"}
	job := &JobInfo{ID: "job_sample", Name: "Cosmos.Laundromat.2160p", Category: "movies", State: "completed", Bytes: 25877823488,
		OutputPath: "/downloads/complete/movies/Cosmos.Laundromat.2160p", TookSeconds: 662}
	switch event {
	case EventJobAdded:
		m.Title, m.Detail, m.Level = job.Name+" added", "movies · 24.1 GB", "info"
		job.State, job.OutputPath, job.TookSeconds = "queued", "", 0
	case EventJobFailed:
		m.Title, m.Detail, m.Level = job.Name+" failed", "Verify: 1.7% short", "error"
		job.State, job.OutputPath = "failed", ""
	case EventDiskLow:
		m.Source, m.Level, m.Title, m.Detail, m.TargetType, m.TargetID, job = "storage", "warn", "Intake paused: downloads is low on space", "12.0 GB free", "volume", "downloads", nil
	case EventServerDown:
		m.Source, m.Level, m.Title, m.Detail, m.TargetType, m.TargetID, job = "server", "warn", "Server Eweka is down", "connection refused", "server", "srv_sample", nil
	case EventQuota:
		m.Source, m.Level, m.Title, m.Detail, m.TargetType, m.TargetID, job = "server", "warn", "Eweka quota at 90%", "902.0 GB of 1000.0 GB used this period.", "server", "srv_sample", nil
	case EventQueueDone:
		m.Source, m.Level, m.Title, m.Detail, m.TargetType, m.TargetID, job = "queue", "success", "Queue finished", "", "", "", nil
	case "test":
		m.Title, m.Detail, m.Type = "gonzbd test webhook", "If you can read this, the webhook works.", "test"
		m.Source, m.Level, m.TargetType, m.TargetID, job = "notification", "info", "", "", nil
	default:
		m.Level = "success"
	}
	return m, job
}

// ---- repository ----

// WebhookRepo stores webhooks, their secrets and their delivery log.
type WebhookRepo struct{ st *store.Store }

// NewWebhookRepo returns a WebhookRepo on st.
func NewWebhookRepo(st *store.Store) *WebhookRepo { return &WebhookRepo{st: st} }

// ErrSecretInUse is returned when a secret a webhook refers to is deleted.
var ErrSecretInUse = errors.New("notify: the secret is used by a webhook")

const webhookCols = `id, name, url, method, headers, events, categories, payload_template, signing_secret, enabled, last_at, last_status, last_code, last_error`

type rowScanner interface{ Scan(...any) error }

func scanWebhook(r rowScanner) (Webhook, error) {
	var w Webhook
	var hs, evs, cats, at, status string
	var en, code int
	var lastErr string
	if err := r.Scan(&w.ID, &w.Name, &w.URL, &w.Method, &hs, &evs, &cats, &w.PayloadTemplate, &w.SigningSecret, &en, &at, &status, &code, &lastErr); err != nil {
		return Webhook{}, err
	}
	w.Enabled = en != 0
	if json.Unmarshal([]byte(hs), &w.Headers) != nil || w.Headers == nil {
		w.Headers = map[string]string{}
	}
	if json.Unmarshal([]byte(evs), &w.Events) != nil || w.Events == nil {
		w.Events = []string{}
	}
	if json.Unmarshal([]byte(cats), &w.Categories) != nil || w.Categories == nil {
		w.Categories = []string{}
	}
	if t, err := time.Parse(time.RFC3339Nano, at); err == nil {
		w.Last = &LastDelivery{At: t, Status: status, OK: status == StatusOK, Code: code, Error: lastErr}
	}
	return w, nil
}

// List returns every webhook in display order.
func (r *WebhookRepo) List(ctx context.Context) ([]Webhook, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+webhookCols+` FROM webhooks ORDER BY position, rowid`)
	if err != nil {
		return nil, fmt.Errorf("notify: list webhooks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Webhook{}
	for rows.Next() {
		w, err := scanWebhook(rows)
		if err != nil {
			return nil, fmt.Errorf("notify: read webhook: %w", err)
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// Get returns the webhook with id; ok is false when there is none.
func (r *WebhookRepo) Get(ctx context.Context, id string) (Webhook, bool, error) {
	w, err := scanWebhook(r.st.Read().QueryRowContext(ctx, `SELECT `+webhookCols+` FROM webhooks WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Webhook{}, false, nil
	}
	if err != nil {
		return Webhook{}, false, fmt.Errorf("notify: get webhook: %w", err)
	}
	return w, true, nil
}

// ErrTooMany is returned when a limit on the number of rows is reached.
var ErrTooMany = errors.New("notify: too many entries")

// checkRefs refuses a webhook whose headers name a secret that is not stored.
func (r *WebhookRepo) checkRefs(ctx context.Context, w Webhook) *ValidationError {
	known, err := r.SecretNames(ctx)
	if err != nil {
		return &ValidationError{Field: "headers", Detail: "the stored secrets could not be read"}
	}
	for name, v := range w.Headers {
		for _, ref := range SecretRefs(v) {
			if !slices.Contains(known, ref) {
				return &ValidationError{Field: "headers", Detail: name + " refers to the secret " + ref + ", which is not stored"}
			}
		}
	}
	return nil
}

// Save inserts or updates w (the id is the key). It validates secret
// references; w must have passed Validate.
func (r *WebhookRepo) Save(ctx context.Context, w Webhook, isNew bool) (*ValidationError, error) {
	if ve := r.checkRefs(ctx, w); ve != nil {
		return ve, nil
	}
	hs, _ := json.Marshal(w.Headers)
	evs, _ := json.Marshal(w.Events)
	cats, _ := json.Marshal(w.Categories)
	en := 0
	if w.Enabled {
		en = 1
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		if isNew {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM webhooks`).Scan(&n); err != nil {
				return err
			}
			if n >= MaxWebhooks {
				return ErrTooMany
			}
			_, err := tx.ExecContext(ctx,
				`INSERT INTO webhooks(id, name, url, method, headers, events, categories, payload_template, signing_secret, enabled, position)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				w.ID, w.Name, w.URL, w.Method, string(hs), string(evs), string(cats), w.PayloadTemplate, w.SigningSecret, en, n)
			return err
		}
		res, err := tx.ExecContext(ctx,
			`UPDATE webhooks SET name = ?, url = ?, method = ?, headers = ?, events = ?, categories = ?, payload_template = ?,
			   signing_secret = ?, enabled = ? WHERE id = ?`,
			w.Name, w.URL, w.Method, string(hs), string(evs), string(cats), w.PayloadTemplate, w.SigningSecret, en, w.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return nil, nil
}

// SetEnabled switches a webhook on or off.
func (r *WebhookRepo) SetEnabled(ctx context.Context, id string, on bool) error {
	n := 0
	if on {
		n = 1
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE webhooks SET enabled = ? WHERE id = ?`, n, id)
		return err
	})
}

// Delete removes a webhook and its delivery log; false means there was none.
func (r *WebhookRepo) Delete(ctx context.Context, id string) (bool, error) {
	found := false
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM notification_deliveries WHERE kind = 'webhook' AND target_id = ?`, id); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM webhooks WHERE id = ?`, id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		found = n > 0
		return nil
	})
	return found, err
}

// Secret is a stored webhook secret as the API shows it: the name only.
type Secret struct {
	Name      string    `json:"name"`
	UpdatedAt time.Time `json:"updated_at"`
	// UsedBy counts the webhooks whose headers refer to it.
	UsedBy int `json:"used_by"`
}

// SecretNames lists the stored secret names.
func (r *WebhookRepo) SecretNames(ctx context.Context) ([]string, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT name FROM webhook_secrets ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// Secrets lists the stored secrets without their values.
func (r *WebhookRepo) Secrets(ctx context.Context) ([]Secret, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT name, updated_at FROM webhook_secrets ORDER BY name`)
	if err != nil {
		return nil, err
	}
	var out []Secret
	for rows.Next() {
		var s Secret
		var at string
		if err := rows.Scan(&s.Name, &at); err != nil {
			_ = rows.Close()
			return nil, err
		}
		s.UpdatedAt, _ = time.Parse(time.RFC3339Nano, at)
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	_ = rows.Close()
	hooks, err := r.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out {
		for _, h := range hooks {
			for _, v := range h.Headers {
				if slices.Contains(SecretRefs(v), out[i].Name) {
					out[i].UsedBy++
					break
				}
			}
		}
	}
	if out == nil {
		out = []Secret{}
	}
	return out, nil
}

// SetSecret stores or replaces a secret.
func (r *WebhookRepo) SetSecret(ctx context.Context, name, value string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM webhook_secrets WHERE name = ?`, name).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM webhook_secrets`).Scan(&n); err != nil {
				return err
			}
			if n >= MaxSecrets {
				return ErrTooMany
			}
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO webhook_secrets(name, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(name) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			name, value, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
}

// DeleteSecret removes a secret no webhook refers to; false means there was none.
func (r *WebhookRepo) DeleteSecret(ctx context.Context, name string) (bool, error) {
	hooks, err := r.List(ctx)
	if err != nil {
		return false, err
	}
	for _, h := range hooks {
		for _, v := range h.Headers {
			if slices.Contains(SecretRefs(v), name) {
				return false, ErrSecretInUse
			}
		}
	}
	found := false
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM webhook_secrets WHERE name = ?`, name)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		found = n > 0
		return nil
	})
	return found, err
}

// secretValues returns the values of the secrets w's headers refer to; a
// missing one is an error naming the secret, not its value.
func (r *WebhookRepo) secretValues(ctx context.Context, w Webhook) (map[string]string, error) {
	out := map[string]string{}
	for _, v := range w.Headers {
		for _, ref := range SecretRefs(v) {
			if _, ok := out[ref]; ok {
				continue
			}
			var val string
			err := r.st.Read().QueryRowContext(ctx, `SELECT value FROM webhook_secrets WHERE name = ?`, ref).Scan(&val)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("the secret %s is not stored", ref)
			}
			if err != nil {
				return nil, err
			}
			out[ref] = val
		}
	}
	return out, nil
}

// Log records one attempt in the notification log and updates the webhook's
// last result. The attempt belongs to the event d.EventID, when set.
func (r *WebhookRepo) Log(ctx context.Context, webhookID string, d Delivery) error {
	var name string
	_ = r.st.Read().QueryRowContext(ctx, `SELECT name FROM webhooks WHERE id = ?`, webhookID).Scan(&name)
	d.Kind, d.TargetID, d.TargetName, d.Method = TargetWebhook, webhookID, name, "webhook"
	if _, err := NewLog(r.st).AddDelivery(ctx, d); err != nil {
		return err
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE webhooks SET last_at = ?, last_status = ?, last_code = ?, last_error = ? WHERE id = ?`,
			d.At.UTC().Format(time.RFC3339Nano), d.Status, d.ResponseCode, d.Error, webhookID)
		return err
	})
}

// Deliveries returns the newest attempts of a webhook first, at most limit.
func (r *WebhookRepo) Deliveries(ctx context.Context, webhookID string, limit int) ([]Delivery, error) {
	if limit <= 0 || limit > DeliveryLogSize {
		limit = DeliveryLogSize
	}
	// Attempts only: a skipped delivery is in the notification log, not here.
	all, _, err := NewLog(r.st).Deliveries(ctx, LogFilter{Kind: TargetWebhook, Target: webhookID, Limit: DeliveryLogSize})
	out := make([]Delivery, 0, len(all))
	for _, d := range all {
		if d.Status != StatusSkipped && len(out) < limit {
			out = append(out, d)
		}
	}
	return out, err
}
