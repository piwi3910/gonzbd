package integrations

import (
	"net/url"
	"slices"
	"strings"

	"github.com/piwi3910/gonzbd/internal/notify"
)

// Field types a form is built from.
const (
	FieldText   = "text"
	FieldURL    = "url"
	FieldSecret = "secret"
	FieldSelect = "select"
	FieldPath   = "path"
)

// Groups of the Add dialog, in the order it lists them.
const (
	GroupMedia  = "Media servers"
	GroupArr    = "*arr apps"
	GroupHome   = "Home automation"
	GroupCustom = "Custom"
)

var groupOrder = []string{GroupMedia, GroupArr, GroupIndexers, GroupHome, GroupCustom}

// Option is one choice of a select field.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Field is one setting of an app. A Secret field is stored in the integration's
// sealed secrets, masked in the API and scrubbed from logs.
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

// Input is what an action turns into requests.
type Input struct {
	Fields  map[string]string
	Trigger string
	Msg     notify.Message
	Job     *notify.JobInfo
	// Path is the job's output folder as the app sees it (the path mapping applied); empty without one.
	Path string
}

// Req is one HTTP call.
type Req struct {
	Method string
	URL    string
	Header map[string]string
	Body   []byte
}

// Action is something an app can be told to do.
type Action struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Help  string `json:"help,omitempty"`
	// Triggers are the triggers it can run on.
	Triggers []string `json:"triggers"`
	// Needs names the fields, beyond the required ones, a rule with this action needs.
	Needs []string `json:"needs,omitempty"`
	// Call describes the request for the form, without values ("POST /api/v3/command").
	Call string `json:"call"`
	// Build makes the requests of one run; an error is shown as the run's failure.
	Build func(in Input) ([]Req, error) `json:"-"`
}

// App is one kind of integration.
type App struct {
	Kind    string
	Label   string
	Group   string
	Summary string
	Docs    string
	Fields  []Field
	Actions []Action
	// Paths adds the path mapping fields: the app sees the job's folder under another path.
	Paths bool
	// Status is the read-only request that proves the address and credentials work; it changes nothing.
	Status func(f map[string]string) (Req, bool)
	// Info reads a line for display from the answer of Status ("Sonarr 4.0.9").
	Info func(body []byte) string
	// Verify judges a 2xx answer, for APIs that report errors in the body.
	Verify func(body []byte) error
	// StatusCall describes Status for the form.
	StatusCall string
	// Check judges the whole set of fields after the per-field checks; nil when there is nothing to add.
	Check func(f map[string]string) *ValidationError
}

// AppInfo is the schema the API serves for an app.
type AppInfo struct {
	Kind       string   `json:"kind"`
	Label      string   `json:"label"`
	Group      string   `json:"group"`
	Summary    string   `json:"summary"`
	Docs       string   `json:"docs,omitempty"`
	Fields     []Field  `json:"fields"`
	Actions    []Action `json:"actions"`
	StatusCall string   `json:"status_call,omitempty"`
}

// pathFields are added to every app that sees job folders.
var pathFields = []Field{
	{Name: "path_from", Label: "gonzbd's path", Type: FieldPath, Placeholder: "/downloads/complete",
		Help: "Only when the app sees the download folder under another path: the start of the path as gonzbd knows it."},
	{Name: "path_to", Label: "The app's path", Type: FieldText, Placeholder: "/data/complete",
		Help: "What that start of the path is called in the app."},
}

func (a *App) fields() []Field {
	if a.Paths {
		return append(slices.Clone(a.Fields), pathFields...)
	}
	return a.Fields
}

func (a *App) field(name string) (Field, bool) {
	for _, f := range a.fields() {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

func (a *App) action(key string) (*Action, bool) {
	for i := range a.Actions {
		if a.Actions[i].Key == key {
			return &a.Actions[i], true
		}
	}
	return nil, false
}

// AppOf returns the app of kind; the custom webhook has none.
func AppOf(kind string) (*App, bool) {
	for _, a := range apps {
		if a.Kind == kind {
			return a, true
		}
	}
	return &App{}, false
}

// customInfo is the schema entry of the custom webhook.
var customInfo = AppInfo{
	Kind: KindCustom, Label: "Custom webhook", Group: GroupCustom,
	Summary: "Calls any URL: Node-RED, n8n, Zapier, your own service",
	Docs:    "https://github.com/piwi3910/gonzbd/blob/main/docs/integrations.md#custom-webhook",
	Fields:  []Field{},
	Actions: []Action{{Key: "request", Label: "Send the request", Triggers: slices.Clone(Triggers), Call: "the URL, method, headers and body you set"}},
}

// Schema lists every kind for the Add dialog: grouped, then by name.
func Schema() []AppInfo {
	out := []AppInfo{}
	for _, a := range apps {
		acts := make([]Action, len(a.Actions))
		copy(acts, a.Actions)
		out = append(out, AppInfo{Kind: a.Kind, Label: a.Label, Group: a.Group, Summary: a.Summary, Docs: a.Docs,
			Fields: a.fields(), Actions: acts, StatusCall: a.StatusCall})
	}
	out = append(out, customInfo)
	slices.SortStableFunc(out, func(x, y AppInfo) int {
		if gx, gy := slices.Index(groupOrder, x.Group), slices.Index(groupOrder, y.Group); gx != gy {
			return gx - gy
		}
		return strings.Compare(strings.ToLower(x.Label), strings.ToLower(y.Label))
	})
	return out
}

// validate checks the fields and rules of an app integration and normalises the fields.
func (a *App) validate(i *Integration) *ValidationError {
	bad := func(f, d string) *ValidationError { return &ValidationError{Field: f, Detail: d} }
	for k := range i.Fields {
		if _, ok := a.field(k); !ok {
			return bad("fields."+k, "unknown field")
		}
	}
	out := map[string]string{}
	for _, f := range a.fields() {
		v := strings.TrimSpace(i.Fields[f.Name])
		if v == "" {
			v = f.Default
		}
		if v == "" {
			continue
		}
		if len(v) > 2048 {
			return bad("fields."+f.Name, "too long")
		}
		switch f.Type {
		case FieldURL:
			if err := notify.ValidURL(v); err != nil {
				return bad("fields."+f.Name, err.Error())
			}
		case FieldBroker:
			if msg := checkBrokerURL(v); msg != "" {
				return bad("fields."+f.Name, msg)
			}
		case FieldSelect:
			if !slices.ContainsFunc(f.Options, func(o Option) bool { return o.Value == v }) {
				return bad("fields."+f.Name, "is not one of the choices")
			}
		}
		out[f.Name] = v
	}
	for _, f := range a.fields() {
		if f.Required && out[f.Name] == "" {
			return bad("fields."+f.Name, f.Label+" is required")
		}
	}
	if (out["path_from"] == "") != (out["path_to"] == "") {
		return bad("fields.path_to", "set both paths of the mapping, or neither")
	}
	if a.Check != nil {
		if ve := a.Check(out); ve != nil {
			return ve
		}
	}
	i.Fields = out
	for _, r := range i.Rules {
		act, ok := a.action(r.Action)
		if !ok {
			return bad("rules", a.Label+" has no action "+r.Action)
		}
		if !slices.Contains(act.Triggers, r.Trigger) {
			return bad("rules", act.Label+" cannot run on "+TriggerLabels[r.Trigger])
		}
		for _, need := range act.Needs {
			if out[need] == "" {
				fd, _ := a.field(need)
				return bad("fields."+need, fd.Label+" is required by "+act.Label)
			}
		}
	}
	return nil
}

// mapPath applies the path mapping of f to p.
func mapPath(f map[string]string, p string) string {
	from, to := strings.TrimRight(f["path_from"], "/"), strings.TrimRight(f["path_to"], "/")
	if p == "" || from == "" {
		return p
	}
	if p == from || strings.HasPrefix(p, from+"/") {
		return to + strings.TrimPrefix(p, from)
	}
	return p
}

// ---- request helpers ----

func joinURL(base string, parts ...string) string {
	return strings.TrimRight(base, "/") + "/" + strings.Join(parts, "/")
}

func withQuery(u string, kv ...string) string {
	q := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		q.Set(kv[i], kv[i+1])
	}
	return u + "?" + q.Encode()
}

func hdr(kv ...string) map[string]string {
	m := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return m
}
