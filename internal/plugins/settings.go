package plugins

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// The settings form of a plugin (GONZBD-198). The manifest's "settings" is a
// schema: gonzbd renders it with its own components inside Settings, validates
// what is saved and stores it for the plugin. A field is a text, a secret, a
// number, a boolean, a select or a list. A plugin never draws a form of its own
// there, so a plugin cannot run script in the page that holds the settings.

// FieldType is the kind of a settings field.
type FieldType string

// Field types.
const (
	FieldText    FieldType = "text"
	FieldSecret  FieldType = "secret"
	FieldNumber  FieldType = "number"
	FieldBoolean FieldType = "boolean"
	FieldSelect  FieldType = "select"
	FieldList    FieldType = "list"
)

// Bounds of the form.
const (
	MaxSettingsFields = 40
	maxFieldText      = 8000
	defaultFieldText  = 1000
	maxFieldItems     = 200
	defaultFieldItems = 50
	maxItemText       = 500
	maxSecretText     = 4096
	maxOptions        = 100
	maxLabelRunes     = 120
	maxHelpRunes      = 500
	// SettingsPrefix starts the kv keys that hold the values of the form.
	SettingsPrefix = "settings."
)

var (
	fieldKeyPattern = lazyre.New(`^[a-z][a-z0-9_]{0,39}$`)
	localePattern   = lazyre.New(`^[a-z]{2,3}(-[A-Z]{2})?$`)
)

// Labels is a text per locale ("en", "nl", "pt-BR"). English is required and is
// what a locale without its own text shows.
type Labels map[string]string

func (l Labels) check(what string, maxRunes int, required bool) error {
	if len(l) == 0 {
		if required {
			return fmt.Errorf("%s needs a text in English (\"en\")", what)
		}
		return nil
	}
	if len(l) > 20 {
		return fmt.Errorf("%s has too many locales", what)
	}
	for loc, txt := range l {
		if !localePattern.MatchString(loc) {
			return fmt.Errorf("%s: %q is not a locale such as en, nl or pt-BR", what, loc)
		}
		if n := utf8.RuneCountInString(txt); n < 1 || n > maxRunes || strings.ContainsFunc(txt, func(r rune) bool { return r < ' ' || r == 0x7f }) {
			return fmt.Errorf("%s (%s) must be 1 to %d characters without control characters", what, loc, maxRunes)
		}
	}
	if _, ok := l["en"]; !ok {
		return fmt.Errorf("%s needs a text in English (\"en\")", what)
	}
	return nil
}

// SettingsOption is a choice of a select field.
type SettingsOption struct {
	Value string `json:"value"`
	Label Labels `json:"label"`
}

// SettingsField is one field of the form.
type SettingsField struct {
	// Key names the value; the plugin reads it with settings.get.
	Key   string    `json:"key"`
	Type  FieldType `json:"type"`
	Label Labels    `json:"label"`
	Help  Labels    `json:"help,omitempty"`
	// Required refuses an empty value (text, secret, select, list).
	Required bool `json:"required,omitempty"`
	// Default is the value until one is saved. Not for a secret.
	Default any `json:"default,omitempty"`
	// Min, Max and Integer bound a number.
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	Integer bool     `json:"integer,omitempty"`
	// MaxLength bounds a text, MaxItems a list.
	MaxLength int `json:"max_length,omitempty"`
	MaxItems  int `json:"max_items,omitempty"`
	// Pattern is a regular expression a text must match in full.
	Pattern string `json:"pattern,omitempty"`
	// Placeholder is shown in an empty text field.
	Placeholder string `json:"placeholder,omitempty"`
	// Options are the choices of a select.
	Options []SettingsOption `json:"options,omitempty"`

	re *regexp.Regexp
}

// SettingsSchema is the form.
type SettingsSchema struct {
	Fields []SettingsField `json:"fields"`
}

// ParseSettings reads and checks the schema in a manifest's "settings". An empty
// object or none is a form without fields.
func ParseSettings(raw json.RawMessage) (SettingsSchema, error) {
	var s SettingsSchema
	if len(raw) == 0 || string(raw) == "null" {
		return s, nil
	}
	// Other keys of the object are ignored (a manifest of before the form existed carried any
	// object), but each field is read strictly: a misspelt rule must not silently drop a check.
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return SettingsSchema{}, fmt.Errorf("settings: %w", err)
	}
	if fields, ok := top["fields"]; ok {
		dec := json.NewDecoder(strings.NewReader(string(fields)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&s.Fields); err != nil {
			return SettingsSchema{}, fmt.Errorf("settings: fields: %w", err)
		}
	}
	if len(s.Fields) > MaxSettingsFields {
		return SettingsSchema{}, fmt.Errorf("settings: at most %d fields", MaxSettingsFields)
	}
	seen := map[string]bool{}
	for i := range s.Fields {
		f := &s.Fields[i]
		if err := f.check(); err != nil {
			return SettingsSchema{}, fmt.Errorf("settings: field %q: %w", f.Key, err)
		}
		if seen[f.Key] {
			return SettingsSchema{}, fmt.Errorf("settings: field %q is listed twice", f.Key)
		}
		seen[f.Key] = true
	}
	return s, nil
}

func (f *SettingsField) check() error {
	if !fieldKeyPattern.MatchString(f.Key) {
		return errors.New("key must be lower-case letters, digits and underscores, starting with a letter (at most 40)")
	}
	switch f.Type {
	case FieldText, FieldSecret, FieldNumber, FieldBoolean, FieldSelect, FieldList:
	default:
		return errors.New("type must be text, secret, number, boolean, select or list")
	}
	if err := f.Label.check("label", maxLabelRunes, true); err != nil {
		return err
	}
	if err := f.Help.check("help", maxHelpRunes, false); err != nil {
		return err
	}
	if utf8.RuneCountInString(f.Placeholder) > 120 {
		return errors.New("placeholder must be at most 120 characters")
	}
	if f.MaxLength < 0 || f.MaxLength > maxFieldText || f.MaxItems < 0 || f.MaxItems > maxFieldItems {
		return fmt.Errorf("max_length is at most %d and max_items at most %d", maxFieldText, maxFieldItems)
	}
	if (f.Min != nil || f.Max != nil || f.Integer) && f.Type != FieldNumber {
		return errors.New("min, max and integer belong to a number")
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		return errors.New("min is larger than max")
	}
	if (f.MaxLength > 0 || f.Pattern != "") && f.Type != FieldText && f.Type != FieldSecret {
		return errors.New("max_length and pattern belong to a text or a secret")
	}
	if f.MaxItems > 0 && f.Type != FieldList {
		return errors.New("max_items belongs to a list")
	}
	if len(f.Options) > 0 && f.Type != FieldSelect {
		return errors.New("options belong to a select")
	}
	if f.Pattern != "" {
		if len(f.Pattern) > 200 {
			return errors.New("pattern is too long")
		}
		re, err := regexp.Compile(`^(?:` + f.Pattern + `)$`)
		if err != nil {
			return fmt.Errorf("pattern: %w", err)
		}
		f.re = re
	}
	if f.Type == FieldSelect {
		if len(f.Options) == 0 || len(f.Options) > maxOptions {
			return fmt.Errorf("a select needs 1 to %d options", maxOptions)
		}
		seen := map[string]bool{}
		for _, o := range f.Options {
			if o.Value == "" || len(o.Value) > 100 || seen[o.Value] {
				return errors.New("option values must be unique and 1 to 100 characters")
			}
			seen[o.Value] = true
			if err := o.Label.check("option label", maxLabelRunes, true); err != nil {
				return err
			}
		}
	}
	if f.Default != nil {
		if f.Type == FieldSecret {
			return errors.New("a secret has no default")
		}
		req := f.Required
		f.Required = false // a default is allowed to be empty: "required" is about the saved value
		v, err := f.validate(f.Default)
		f.Required = req
		if err != nil {
			return fmt.Errorf("default: %w", err)
		}
		f.Default = v
	}
	return nil
}

// validate checks a value for the field and returns it as stored.
func (f *SettingsField) validate(v any) (any, error) {
	switch f.Type {
	case FieldText, FieldSecret:
		s, ok := v.(string)
		if !ok {
			return nil, errors.New("must be text")
		}
		limit := defaultFieldText
		switch {
		case f.Type == FieldSecret:
			limit = maxSecretText
		case f.MaxLength > 0:
			limit = f.MaxLength
		}
		if utf8.RuneCountInString(s) > limit || !utf8.ValidString(s) {
			return nil, fmt.Errorf("must be at most %d characters", limit)
		}
		if f.Type == FieldText && strings.ContainsFunc(s, func(r rune) bool { return r < ' ' && r != '\n' && r != '\t' || r == 0x7f }) {
			return nil, errors.New("must not contain control characters")
		}
		if f.Required && strings.TrimSpace(s) == "" {
			return nil, errors.New("is required")
		}
		if s != "" && f.re != nil && !f.re.MatchString(s) {
			return nil, errors.New("does not have the expected form")
		}
		return s, nil
	case FieldNumber:
		n, ok := v.(float64)
		if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, errors.New("must be a number")
		}
		if f.Integer && n != math.Trunc(n) {
			return nil, errors.New("must be a whole number")
		}
		if f.Min != nil && n < *f.Min {
			return nil, fmt.Errorf("must be at least %v", *f.Min)
		}
		if f.Max != nil && n > *f.Max {
			return nil, fmt.Errorf("must be at most %v", *f.Max)
		}
		return n, nil
	case FieldBoolean:
		b, ok := v.(bool)
		if !ok {
			return nil, errors.New("must be true or false")
		}
		return b, nil
	case FieldSelect:
		s, ok := v.(string)
		if !ok {
			return nil, errors.New("must be one of the options")
		}
		if s == "" && !f.Required {
			return s, nil
		}
		if !slices.ContainsFunc(f.Options, func(o SettingsOption) bool { return o.Value == s }) {
			return nil, errors.New("must be one of the options")
		}
		return s, nil
	default: // list
		arr, ok := v.([]any)
		if !ok {
			return nil, errors.New("must be a list of texts")
		}
		limit := defaultFieldItems
		if f.MaxItems > 0 {
			limit = f.MaxItems
		}
		if len(arr) > limit {
			return nil, fmt.Errorf("must have at most %d entries", limit)
		}
		if f.Required && len(arr) == 0 {
			return nil, errors.New("is required")
		}
		out := make([]any, 0, len(arr))
		for _, it := range arr {
			s, ok := it.(string)
			s = strings.TrimSpace(s)
			if !ok || s == "" || utf8.RuneCountInString(s) > maxItemText || strings.ContainsFunc(s, func(r rune) bool { return r < ' ' || r == 0x7f }) {
				return nil, fmt.Errorf("entries must be texts of 1 to %d characters", maxItemText)
			}
			out = append(out, s)
		}
		return out, nil
	}
}

// Schema returns the manifest's settings form; a manifest that was accepted has a valid one.
func (m *Manifest) Schema() SettingsSchema {
	s, _ := ParseSettings(m.Settings)
	return s
}

// SettingsError is why a settings update was refused; Field names the field.
type SettingsError struct {
	Field string
	Msg   string
}

func (e *SettingsError) Error() string { return e.Field + ": " + e.Msg }

// SettingsView is what the API shows of a plugin's settings: the values the plugin
// reads, and which secrets are set. A secret's value is never part of it.
type SettingsView struct {
	Values map[string]any `json:"values"`
	// SecretsSet lists the secret fields that hold a value.
	SecretsSet []string `json:"secrets_set"`
}

// SettingsUpdate maps a field key to the new value. A missing key stays as it is;
// null returns a field to its default (clears a secret). The values are JSON.
type SettingsUpdate map[string]json.RawMessage

func settingsKey(k string) string { return SettingsPrefix + k }

// settingsStored reads the saved values of the form (JSON texts, no defaults) and the secrets.
func (r repo) settingsStored(ctx context.Context, id string) (vals, secrets map[string]string, err error) {
	vals, secrets = map[string]string{}, map[string]string{}
	rows, err := r.st.Read().QueryContext(ctx, `SELECT key, value FROM plugin_kv WHERE plugin_id = ? AND substr(key, 1, ?) = ?`, id, len(SettingsPrefix), SettingsPrefix)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			_ = rows.Close()
			return nil, nil, err
		}
		vals[strings.TrimPrefix(k, SettingsPrefix)] = v
	}
	if err := rows.Close(); err != nil {
		return nil, nil, err
	}
	srows, err := r.st.Read().QueryContext(ctx, `SELECT key, value FROM plugin_secrets WHERE plugin_id = ?`, id)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = srows.Close() }()
	for srows.Next() {
		var k, v string
		if err := srows.Scan(&k, &v); err != nil {
			return nil, nil, err
		}
		secrets[k] = v
	}
	return vals, secrets, srows.Err()
}

// effective is the values of the form as the plugin sees them: what is saved,
// else the default. Values of fields the form no longer has are left out.
func effective(s SettingsSchema, vals, secrets map[string]string, withSecrets bool) (map[string]any, []string) {
	out := map[string]any{}
	set := []string{}
	for i := range s.Fields {
		f := &s.Fields[i]
		if f.Type == FieldSecret {
			if v, ok := secrets[f.Key]; ok {
				set = append(set, f.Key)
				if withSecrets {
					out[f.Key] = v
				}
			}
			continue
		}
		if raw, ok := vals[f.Key]; ok {
			var v any
			if json.Unmarshal([]byte(raw), &v) == nil {
				out[f.Key] = v
				continue
			}
		}
		if f.Default != nil {
			out[f.Key] = f.Default
		}
	}
	return out, set
}

// Settings returns the values of a plugin's form. A disabled plugin has one too: it
// can be filled in before the plugin is switched on.
func (m *Manager) Settings(ctx context.Context, id string) (SettingsView, error) {
	p := m.get(id)
	if p == nil {
		return SettingsView{}, ErrNotFound
	}
	return m.settingsView(ctx, p, false)
}

func (m *Manager) settingsView(ctx context.Context, p *plugin, withSecrets bool) (SettingsView, error) {
	vals, secrets, err := m.repo.settingsStored(ctx, p.manifest.ID)
	if err != nil {
		return SettingsView{}, err
	}
	v, set := effective(p.manifest.Schema(), vals, secrets, withSecrets)
	return SettingsView{Values: v, SecretsSet: set}, nil
}

// SaveSettings validates the update against the form and stores it in one step: either all of
// it is saved or none.
func (m *Manager) SaveSettings(ctx context.Context, id string, upd SettingsUpdate) (SettingsView, error) {
	p := m.get(id)
	if p == nil {
		return SettingsView{}, ErrNotFound
	}
	if p.loadErr != "" {
		return SettingsView{}, fmt.Errorf("%w: %s", ErrUnusable, p.loadErr)
	}
	schema := p.manifest.Schema()
	fields := map[string]*SettingsField{}
	for i := range schema.Fields {
		fields[schema.Fields[i].Key] = &schema.Fields[i]
	}
	vals, secrets, err := m.repo.settingsStored(ctx, id)
	if err != nil {
		return SettingsView{}, err
	}
	setKV, setSecret := map[string]string{}, map[string]string{}
	var delKV, delSecret []string
	keys := make([]string, 0, len(upd))
	for k := range upd {
		keys = append(keys, k)
	}
	slices.Sort(keys) // the first refusal is the same every time
	for _, k := range keys {
		f, ok := fields[k]
		if !ok {
			return SettingsView{}, &SettingsError{Field: k, Msg: "the plugin has no such setting"}
		}
		var v any
		if err := json.Unmarshal(upd[k], &v); err != nil {
			return SettingsView{}, &SettingsError{Field: k, Msg: "is not valid JSON"}
		}
		switch {
		case v == nil && f.Type == FieldSecret:
			delSecret = append(delSecret, k)
			delete(secrets, k)
		case v == nil:
			delKV = append(delKV, k)
			delete(vals, k)
		case f.Type == FieldSecret:
			cv, err := f.validate(v)
			if err == nil && cv.(string) == "" {
				err = errors.New("is empty: send null to clear a secret")
			}
			if err != nil {
				return SettingsView{}, &SettingsError{Field: k, Msg: err.Error()}
			}
			setSecret[k] = cv.(string)
			secrets[k] = cv.(string)
		default:
			cv, err := f.validate(v)
			if err != nil {
				return SettingsView{}, &SettingsError{Field: k, Msg: err.Error()}
			}
			b, _ := json.Marshal(cv)
			if len(b) > MaxKVValueBytes {
				return SettingsView{}, &SettingsError{Field: k, Msg: "is too large"}
			}
			setKV[k] = string(b)
			vals[k] = string(b)
		}
	}
	// Every required field must have a value once the update is applied.
	eff, set := effective(schema, vals, secrets, false)
	for i := range schema.Fields {
		f := &schema.Fields[i]
		if !f.Required {
			continue
		}
		if f.Type == FieldSecret {
			if !slices.Contains(set, f.Key) {
				return SettingsView{}, &SettingsError{Field: f.Key, Msg: "is required"}
			}
			continue
		}
		if cur, ok := eff[f.Key]; !ok {
			return SettingsView{}, &SettingsError{Field: f.Key, Msg: "is required"}
		} else if _, err := f.validate(cur); err != nil {
			return SettingsView{}, &SettingsError{Field: f.Key, Msg: err.Error()}
		}
	}
	if err := m.repo.settingsApply(ctx, id, setKV, delKV, setSecret, delSecret); err != nil {
		return SettingsView{}, err
	}
	return m.settingsView(ctx, p, false)
}

func (r repo) settingsApply(ctx context.Context, id string, setKV map[string]string, delKV []string, setSecret map[string]string, delSecret []string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		now := ts(time.Now())
		for k, v := range setKV {
			if _, err := tx.ExecContext(ctx, `INSERT INTO plugin_kv(plugin_id, key, value, updated_at) VALUES (?,?,?,?)
ON CONFLICT(plugin_id, key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, id, settingsKey(k), v, now); err != nil {
				return err
			}
		}
		for _, k := range delKV {
			if _, err := tx.ExecContext(ctx, `DELETE FROM plugin_kv WHERE plugin_id = ? AND key = ?`, id, settingsKey(k)); err != nil {
				return err
			}
		}
		for k, v := range setSecret {
			if _, err := tx.ExecContext(ctx, `INSERT INTO plugin_secrets(ref, plugin_id, key, value, updated_at) VALUES (?,?,?,?,?)
ON CONFLICT(ref) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, id+"/"+k, id, k, v, now); err != nil {
				return err
			}
		}
		for _, k := range delSecret {
			if _, err := tx.ExecContext(ctx, `DELETE FROM plugin_secrets WHERE ref = ?`, id+"/"+k); err != nil {
				return err
			}
		}
		var n, size int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(length(key) + length(value)), 0) FROM plugin_kv WHERE plugin_id = ?`, id).Scan(&n, &size); err != nil {
			return err
		}
		if n > MaxKVKeys || size > MaxKVTotalBytes {
			return errKVFull
		}
		return nil
	})
}

// opSettings runs settings.get: one value, or all of them without a key. It is the
// plugin's own view, so secrets are included. It needs the kv capability: the form's
// values live in the plugin's storage.
func (h *Host) opSettings(ctx context.Context, args []byte) (any, error) {
	var a struct {
		Key string `json:"key"`
	}
	if err := decodeArgs(args, &a); err != nil {
		return nil, err
	}
	v, err := h.m.settingsView(ctx, h.p, true)
	if err != nil {
		return nil, err
	}
	if a.Key == "" {
		return map[string]any{"values": v.Values}, nil
	}
	val, found := v.Values[a.Key]
	if !found {
		return map[string]any{"found": false, "value": nil}, nil
	}
	return map[string]any{"found": true, "value": val}, nil
}
