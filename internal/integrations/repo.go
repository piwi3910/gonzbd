package integrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/piwi3910/gonzbd/internal/notify"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Repo stores integrations, the secrets custom webhook headers refer to, and
// the history of runs. Only the main process writes.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

const cols = `id, kind, name, enabled, config, secrets, categories, rules, last_at, last_status, last_code, last_error`

type scanner interface{ Scan(...any) error }

func scan(r scanner) (Integration, error) {
	var i Integration
	var en, code int
	var cfg, sec, cats, rules, at, status, lastErr string
	if err := r.Scan(&i.ID, &i.Kind, &i.Name, &en, &cfg, &sec, &cats, &rules, &at, &status, &code, &lastErr); err != nil {
		return Integration{}, err
	}
	i.Enabled = en != 0
	conf, secrets := map[string]string{}, map[string]string{}
	_ = json.Unmarshal([]byte(cfg), &conf)
	_ = json.Unmarshal([]byte(sec), &secrets)
	if json.Unmarshal([]byte(cats), &i.Categories) != nil || i.Categories == nil {
		i.Categories = []string{}
	}
	if json.Unmarshal([]byte(rules), &i.Rules) != nil || i.Rules == nil {
		i.Rules = []Rule{}
	}
	if i.Kind == KindCustom {
		c := Custom{URL: conf["url"], Method: conf["method"], PayloadTemplate: conf["payload_template"], SigningSecret: secrets["signing_secret"], Headers: map[string]string{}}
		_ = json.Unmarshal([]byte(conf["headers"]), &c.Headers)
		if c.Headers == nil {
			c.Headers = map[string]string{}
		}
		i.Custom, i.Fields = &c, map[string]string{}
	} else {
		i.Fields = conf
		for k, v := range secrets {
			i.Fields[k] = v
		}
	}
	if t, err := time.Parse(time.RFC3339Nano, at); err == nil {
		i.Last = &Last{At: t, Status: status, OK: status == StatusOK, Code: code, Error: lastErr}
	}
	return i, nil
}

// split divides the settings of i into the part stored in the clear and the sealed part.
func split(i Integration) (config, secrets string) {
	conf, sec := map[string]string{}, map[string]string{}
	if i.Kind == KindCustom && i.Custom != nil {
		hs, _ := json.Marshal(i.Custom.Headers)
		conf["url"], conf["method"], conf["headers"], conf["payload_template"] = i.Custom.URL, i.Custom.Method, string(hs), i.Custom.PayloadTemplate
		if i.Custom.SigningSecret != "" {
			sec["signing_secret"] = i.Custom.SigningSecret
		}
	} else {
		app, _ := AppOf(i.Kind)
		for k, v := range i.Fields {
			if fd, ok := app.field(k); ok && fd.Secret {
				sec[k] = v
			} else {
				conf[k] = v
			}
		}
	}
	a, _ := json.Marshal(conf)
	b, _ := json.Marshal(sec)
	return string(a), string(b)
}

// List returns every integration in display order.
func (r *Repo) List(ctx context.Context) ([]Integration, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+cols+` FROM integrations ORDER BY position, rowid`)
	if err != nil {
		return nil, fmt.Errorf("integrations: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Integration{}
	for rows.Next() {
		i, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("integrations: read: %w", err)
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// Get returns the integration with id; ok is false when there is none.
func (r *Repo) Get(ctx context.Context, id string) (Integration, bool, error) {
	i, err := scan(r.st.Read().QueryRowContext(ctx, `SELECT `+cols+` FROM integrations WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Integration{}, false, nil
	}
	if err != nil {
		return Integration{}, false, fmt.Errorf("integrations: get: %w", err)
	}
	return i, true, nil
}

// CheckRefs refuses a custom webhook whose headers name a secret that is not stored.
func (r *Repo) CheckRefs(ctx context.Context, i Integration) *ValidationError {
	if i.Custom == nil {
		return nil
	}
	known, err := r.SecretNames(ctx)
	if err != nil {
		return &ValidationError{Field: "custom.headers", Detail: "the stored secrets could not be read"}
	}
	for name, v := range i.Custom.Headers {
		for _, ref := range notify.SecretRefs(v) {
			if !slices.Contains(known, ref) {
				return &ValidationError{Field: "custom.headers", Detail: name + " refers to the secret " + ref + ", which is not stored"}
			}
		}
	}
	return nil
}

// Save inserts or updates i; it must have passed Validate.
func (r *Repo) Save(ctx context.Context, i Integration, isNew bool) (*ValidationError, error) {
	if ve := r.CheckRefs(ctx, i); ve != nil {
		return ve, nil
	}
	conf, sec := split(i)
	cats, _ := json.Marshal(i.Categories)
	rules, _ := json.Marshal(i.Rules)
	en := 0
	if i.Enabled {
		en = 1
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		if isNew {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM integrations`).Scan(&n); err != nil {
				return err
			}
			if n >= MaxIntegrations {
				return ErrTooMany
			}
			_, err := tx.ExecContext(ctx, `INSERT INTO integrations(id, kind, name, enabled, position, config, secrets, categories, rules)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, i.ID, i.Kind, i.Name, en, n, conf, sec, string(cats), string(rules))
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE integrations SET name = ?, enabled = ?, config = ?, secrets = ?, categories = ?, rules = ? WHERE id = ?`,
			i.Name, en, conf, sec, string(cats), string(rules), i.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		return nil
	})
	return nil, err
}

// Delete removes an integration and its history; false means there was none.
func (r *Repo) Delete(ctx context.Context, id string) (bool, error) {
	found := false
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM integration_runs WHERE integration_id = ?`, id); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM integrations WHERE id = ?`, id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		found = n > 0
		return nil
	})
	return found, err
}

// SetResult records the outcome of the latest run.
func (r *Repo) SetResult(ctx context.Context, id string, at time.Time, status string, code int, errText string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE integrations SET last_at = ?, last_status = ?, last_code = ?, last_error = ? WHERE id = ?`,
			at.UTC().Format(time.RFC3339Nano), status, code, errText, id)
		return err
	})
}

// ---- secrets of custom webhook headers ----

// SecretNames lists the stored secret names.
func (r *Repo) SecretNames(ctx context.Context) ([]string, error) {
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
func (r *Repo) Secrets(ctx context.Context) ([]notify.Secret, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT name, updated_at FROM webhook_secrets ORDER BY name`)
	if err != nil {
		return nil, err
	}
	var out []notify.Secret
	for rows.Next() {
		var s notify.Secret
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
	all, err := r.List(ctx)
	if err != nil {
		return nil, err
	}
	for k := range out {
		for _, i := range all {
			if i.usesSecret(out[k].Name) {
				out[k].UsedBy++
			}
		}
	}
	if out == nil {
		out = []notify.Secret{}
	}
	return out, nil
}

func (i Integration) usesSecret(name string) bool {
	if i.Custom == nil {
		return false
	}
	for _, v := range i.Custom.Headers {
		if slices.Contains(notify.SecretRefs(v), name) {
			return true
		}
	}
	return false
}

// SetSecret stores or replaces a secret.
func (r *Repo) SetSecret(ctx context.Context, name, value string) error {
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
			if n >= notify.MaxSecrets {
				return ErrTooMany
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO webhook_secrets(name, value, updated_at) VALUES (?, ?, ?)
			ON CONFLICT(name) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			name, value, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
}

// ErrSecretInUse is returned when a secret an integration refers to is deleted.
var ErrSecretInUse = errors.New("integrations: the secret is used by an integration")

// DeleteSecret removes a secret nothing refers to; false means there was none.
func (r *Repo) DeleteSecret(ctx context.Context, name string) (bool, error) {
	all, err := r.List(ctx)
	if err != nil {
		return false, err
	}
	for _, i := range all {
		if i.usesSecret(name) {
			return false, ErrSecretInUse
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

// secretValues returns the values of the secrets a custom webhook's headers refer to.
func (r *Repo) secretValues(ctx context.Context, i Integration) (map[string]string, error) {
	out := map[string]string{}
	if i.Custom == nil {
		return out, nil
	}
	for _, v := range i.Custom.Headers {
		for _, ref := range notify.SecretRefs(v) {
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

// SecretValues lists every literal secret of every integration, for the
// diagnostics bundle's second line of defence.
func (r *Repo) SecretValues(ctx context.Context) []string {
	all, err := r.List(ctx)
	if err != nil {
		return nil
	}
	var out []string
	for _, i := range all {
		out = append(out, i.Secrets()...)
	}
	return out
}
