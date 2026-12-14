package notify

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Field types a provider form uses; the frontend builds its form from them.
const (
	FieldText   = "text"
	FieldURL    = "url"
	FieldNumber = "number"
	FieldSelect = "select"
)

// Groups of the Add channel menu, in the order it lists them.
const (
	GroupChat  = "Chat"
	GroupPush  = "Push"
	GroupEmail = "Email"
	GroupHome  = "Home and media"
	GroupOther = "Other"
)

var groupOrder = []string{GroupChat, GroupPush, GroupEmail, GroupHome, GroupOther}

// Option is one choice of a select field.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Field describes one setting of a provider. A Secret field (a token, a
// password, a webhook URL that carries a token) is stored like every other
// channel secret: masked in the API, scrubbed from logs, sealed in backups.
type Field struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Type        string   `json:"type"`
	Required    bool     `json:"required,omitempty"`
	Secret      bool     `json:"secret,omitempty"`
	Help        string   `json:"help,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Default     string   `json:"default,omitempty"`
	Options     []Option `json:"options,omitempty"`
}

// Rendered is a Message ready for a provider: the text to show and the link
// to the job (empty without a public URL).
type Rendered struct {
	Title string
	Body  string // may be empty
	Link  string
	Level string
	Event string
	At    time.Time
	// TargetID identifies the job or object, for idempotency keys.
	TargetID string
}

// Text is the whole message as plain text.
func (r Rendered) Text() string {
	s := r.Title
	if r.Body != "" {
		s += "\n" + r.Body
	}
	if r.Link != "" {
		s += "\n" + r.Link
	}
	return s
}

// BodyOrTitle is the detail, or the title when there is none.
func (r Rendered) BodyOrTitle() string { return firstNonEmpty(r.Body, r.Title) }

// Input is what a provider turns into requests.
type Input struct {
	Cfg  map[string]string
	Msg  Rendered
	Base string // the provider's API base, overridable in tests
}

// Request is one HTTP call a provider makes.
type Request struct {
	Method string
	URL    string
	Header map[string]string
	Body   []byte
	Form   url.Values // sent as application/x-www-form-urlencoded when Body is nil
}

// Provider is one kind of channel behind the shared sender.
type Provider struct {
	Kind    string
	Label   string
	Group   string
	Summary string // the line under a channel's name
	Docs    string // the provider's own documentation
	Fields  []Field
	// Base is the default API base of providers with a fixed host.
	Base string
	// Events limits the events a provider acts on (a library refresh runs
	// for completed jobs only); empty means every event.
	Events []string
	// Build makes the requests for one message; none means nothing to do.
	Build func(in Input) ([]Request, error)
	// Verify judges a 2xx answer, for APIs that report errors in the body.
	Verify func(body []byte) error
	// Check validates the fields together; it returns the field and why.
	Check func(cfg map[string]string) (field, detail string)
}

// ProviderInfo is the schema the API serves for a provider.
type ProviderInfo struct {
	Kind    string  `json:"kind"`
	Label   string  `json:"label"`
	Group   string  `json:"group"`
	Summary string  `json:"summary,omitempty"`
	Docs    string  `json:"docs,omitempty"`
	Builtin bool    `json:"builtin,omitempty"` // has its own form (ntfy, webhook, email, Apprise)
	Fields  []Field `json:"fields,omitempty"`
}

var registry = map[string]*Provider{}

func register(p *Provider) {
	if _, dup := registry[p.Kind]; dup {
		panic("notify: duplicate provider " + p.Kind)
	}
	for i := range p.Fields {
		if p.Fields[i].Type == "" {
			p.Fields[i].Type = FieldText
		}
	}
	registry[p.Kind] = p
}

// builtins are the original kinds, which keep their own typed settings.
var builtins = []ProviderInfo{
	{Kind: KindNtfy, Label: "ntfy", Group: GroupPush, Docs: "https://docs.ntfy.sh/publish/", Builtin: true},
	{Kind: KindWebhook, Label: "Webhook", Group: GroupOther, Builtin: true},
	{Kind: KindEmail, Label: "Email (SMTP)", Group: GroupEmail, Builtin: true},
	{Kind: KindApprise, Label: "Apprise", Group: GroupOther, Docs: "https://github.com/caronc/apprise-api", Builtin: true},
}

// Providers lists every channel kind for the Add channel menu: grouped, then
// by name.
func Providers() []ProviderInfo {
	out := slices.Clone(builtins)
	for _, p := range registry {
		out = append(out, ProviderInfo{Kind: p.Kind, Label: p.Label, Group: p.Group, Summary: p.Summary, Docs: p.Docs, Fields: p.Fields})
	}
	sort.Slice(out, func(i, j int) bool {
		gi, gj := slices.Index(groupOrder, out[i].Group), slices.Index(groupOrder, out[j].Group)
		if gi != gj {
			return gi < gj
		}
		return strings.ToLower(out[i].Label) < strings.ToLower(out[j].Label)
	})
	return out
}

// providerOf returns the registered provider of kind.
func providerOf(kind string) (*Provider, bool) {
	p, ok := registry[kind]
	return p, ok
}

// KindNames lists every valid kind.
func KindNames() []string {
	out := []string{}
	for _, p := range Providers() {
		out = append(out, p.Kind)
	}
	return out
}

func (p *Provider) field(name string) (Field, bool) {
	for _, f := range p.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// validate normalises cfg.Fields against the schema.
func (p *Provider) validate(cfg *Config) *ValidationError {
	bad := func(f, d string) *ValidationError { return &ValidationError{Field: "config.fields." + f, Detail: d} }
	in := cfg.Fields
	for k := range in {
		if _, ok := p.field(k); !ok {
			return bad(k, "unknown field")
		}
	}
	out := map[string]string{}
	for _, f := range p.Fields {
		v := strings.TrimSpace(in[f.Name])
		if v == "" {
			v = f.Default
		}
		if v == "" {
			if f.Required {
				return bad(f.Name, f.Label+" is required")
			}
			continue
		}
		if len(v) > 2048 {
			return bad(f.Name, "too long")
		}
		switch f.Type {
		case FieldURL:
			if err := ValidURL(v); err != nil {
				return bad(f.Name, err.Error())
			}
		case FieldNumber:
			if n, err := strconv.ParseInt(v, 10, 64); err != nil || n < 0 {
				return bad(f.Name, "must be a number")
			}
		case FieldSelect:
			if !slices.ContainsFunc(f.Options, func(o Option) bool { return o.Value == v }) {
				return bad(f.Name, "is not one of the choices")
			}
		}
		out[f.Name] = v
	}
	if p.Check != nil {
		if field, detail := p.Check(out); field != "" {
			return bad(field, detail)
		}
	}
	cfg.Fields = out
	return nil
}

// ---- field constructors ----

func text(name, label, help string, required bool) Field {
	return Field{Name: name, Label: label, Type: FieldText, Help: help, Required: required}
}

func secretField(name, label, help string, required bool) Field {
	return Field{Name: name, Label: label, Type: FieldText, Help: help, Required: required, Secret: true}
}

func urlField(name, label, help, placeholder string, required bool) Field {
	return Field{Name: name, Label: label, Type: FieldURL, Help: help, Placeholder: placeholder, Required: required}
}

// webhookURL is a URL that carries its token, so it is a secret.
func webhookURL(label, help, placeholder string) Field {
	return Field{Name: "webhook_url", Label: label, Type: FieldURL, Help: help, Placeholder: placeholder, Required: true, Secret: true}
}

func selectField(name, label, help, def string, opts ...Option) Field {
	return Field{Name: name, Label: label, Type: FieldSelect, Help: help, Default: def, Options: opts}
}

func numberField(name, label, help string, required bool) Field {
	return Field{Name: name, Label: label, Type: FieldNumber, Help: help, Required: required}
}

// ---- request helpers ----

func jsonReq(method, u string, v any, header map[string]string) Request {
	b, _ := json.Marshal(v)
	h := map[string]string{"Content-Type": "application/json"}
	for k, x := range header {
		h[k] = x
	}
	return Request{Method: method, URL: u, Header: h, Body: b}
}

func joinURL(base string, parts ...string) string {
	return strings.TrimRight(base, "/") + "/" + strings.Join(parts, "/")
}

func basicAuth(user, pass string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
}

// clip shortens s to at most n runes.
func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

// levelColor is the accent of a level, as 0xRRGGBB.
func levelColor(level string) int {
	switch level {
	case "error":
		return 0xE5484D
	case "warn":
		return 0xF5A524
	case "success":
		return 0x30A46C
	}
	return 0x3E63DD
}

// idemKey is a stable key for one message, so a retried delivery is not shown
// twice by APIs that deduplicate.
func idemKey(r Rendered) string {
	h := sha256.Sum256([]byte(r.Event + "|" + r.TargetID + "|" + r.Title + "|" + strconv.FormatInt(r.At.UnixNano(), 10)))
	return "gonzbd-" + hex.EncodeToString(h[:12])
}

// ---- delivery ----

// render turns a message into what providers show.
func (s *Sender) render(m Message) Rendered {
	r := Rendered{Title: oneLine(m.Title), Body: m.Detail, Level: m.Level, Event: m.Type, At: m.At, TargetID: m.TargetID}
	if r.Title == "" {
		r.Title = "gonzbd"
	}
	if root := strings.TrimRight(s.PublicURL, "/"); root != "" {
		r.Link = root + "/#/activity"
		if m.TargetType == "job" && m.TargetID != "" {
			r.Link = root + "/#/job/" + url.PathEscape(m.TargetID)
		}
	}
	return r
}

// sendProvider delivers m through a registered provider.
func (s *Sender) sendProvider(ctx context.Context, p *Provider, c Channel, m Message) error {
	if len(p.Events) > 0 && m.Type != "test" && !slices.Contains(p.Events, m.Type) {
		return nil
	}
	base := p.Base
	if o := s.Base[p.Kind]; o != "" {
		base = o
	}
	reqs, err := p.Build(Input{Cfg: c.Config.Fields, Msg: s.render(m), Base: base})
	if err != nil {
		return err
	}
	for _, r := range reqs {
		if err := s.doRequest(ctx, p, r); err != nil {
			return err
		}
	}
	return nil
}

func (s *Sender) doRequest(ctx context.Context, p *Provider, r Request) error {
	body := r.Body
	header := map[string]string{"User-Agent": "gonzbd"}
	if body == nil && r.Form != nil {
		body = []byte(r.Form.Encode())
		header["Content-Type"] = "application/x-www-form-urlencoded"
	}
	for k, v := range r.Header {
		header[k] = v
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, r.URL, rd)
	if err != nil {
		return err
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	tr := traceFrom(ctx)
	tr.note(r.Method, r.URL, body, false)
	resp, err := s.HTTP.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // drop the URL: it may carry a token
		}
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	answer, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	tr.answer(resp.StatusCode, answer)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("the endpoint answered %s%s", resp.Status, snippet(answer))
	}
	if p.Verify != nil {
		return p.Verify(answer)
	}
	return nil
}

// snippet is the start of an error answer, which usually says what is wrong.
func snippet(b []byte) string {
	t := strings.Join(strings.Fields(string(b)), " ")
	if t == "" {
		return ""
	}
	return ": " + clip(t, 160)
}
