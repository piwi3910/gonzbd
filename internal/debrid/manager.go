package debrid

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// Account is the API token of one service, under a name the user chose. The token is a secret: the
// API shows it masked and the backup carries it only in its sealed entry; masking is not encryption,
// and the database holds the token as it is.
type Account struct {
	ID      string
	Name    string
	Service Service
	Token   string
	// Slots is how many jobs of this account may be running at the service at once; 0 sets no limit
	// of Gonzo's (the service enforces its own). A full account is skipped when a job picks an
	// account from a group (GONZBD-295).
	Slots     int
	CreatedAt time.Time
	// ExpiryNotified is the premium expiry (a date) the user was already told about; see Monitor.
	ExpiryNotified string
}

// MaxSlots bounds Account.Slots.
const MaxSlots = 1000

// Masked is what the API shows in place of a token, and what a client sends back to keep it.
const Masked = "********"

// ErrInvalid is an account that cannot be stored; its text says why.
var ErrInvalid = errors.New("invalid debrid account")

// ErrAccountNotFound means no account has that id.
var ErrAccountNotFound = errors.New("debrid: account not found")

// ErrExists means an account of that name exists.
var ErrExists = errors.New("debrid: an account of that name exists")

// Check validates an account before it is stored.
func (a Account) Check() (Account, error) {
	a.Name = strings.TrimSpace(a.Name)
	a.Token = strings.TrimSpace(a.Token)
	switch {
	case a.Name == "" || len(a.Name) > 100 || strings.ContainsAny(a.Name, "\x00\r\n"):
		return a, fmt.Errorf("%w: the name is empty, too long or has a line break", ErrInvalid)
	case !a.Service.Valid():
		return a, fmt.Errorf("%w: unknown service %q (use realdebrid, alldebrid, premiumize or torbox)", ErrInvalid, string(a.Service))
	case a.Token == "" || len(a.Token) > 512 || strings.ContainsAny(a.Token, " \x00\r\n\t"):
		return a, fmt.Errorf("%w: the API token is empty or has spaces", ErrInvalid)
	case a.Slots < 0 || a.Slots > MaxSlots:
		return a, fmt.Errorf("%w: slots must be 0 to %d", ErrInvalid, MaxSlots)
	}
	return a, nil
}

// Accounts stores the accounts. Only the main process writes.
type Accounts struct {
	st *store.Store
	// OnDelete runs after an account was deleted (the health tracker forgets it).
	onDelete func(id string)
}

// NewAccounts returns the account store on st.
func NewAccounts(st *store.Store) *Accounts { return &Accounts{st: st} }

func (r *Accounts) forgetHealth(id string) {
	if r.onDelete != nil {
		r.onDelete(id)
	}
}

const accountCols = `id, name, service, token, created_at, slots, expiry_notified`

func scanAccount(sc interface{ Scan(...any) error }) (Account, error) {
	var a Account
	var svc, created string
	if err := sc.Scan(&a.ID, &a.Name, &svc, &a.Token, &created, &a.Slots, &a.ExpiryNotified); err != nil {
		return Account{}, err
	}
	a.Service = Service(svc)
	a.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return a, nil
}

// List returns every account, by name.
func (r *Accounts) List(ctx context.Context) ([]Account, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+accountCols+` FROM debrid_accounts ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("debrid: list accounts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Account{}
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Get returns the account id.
func (r *Accounts) Get(ctx context.Context, id string) (Account, error) {
	a, err := scanAccount(r.st.Read().QueryRowContext(ctx, `SELECT `+accountCols+` FROM debrid_accounts WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}
	return a, err
}

// Create stores a new account and returns it with its id.
func (r *Accounts) Create(ctx context.Context, a Account) (Account, error) {
	a, err := a.Check()
	if err != nil {
		return Account{}, err
	}
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return Account{}, err
	}
	a.ID, a.CreatedAt = "deb_"+hex.EncodeToString(b[:]), time.Now().UTC()
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO debrid_accounts(id, name, service, token, created_at, updated_at, slots) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			a.ID, a.Name, string(a.Service), a.Token, a.CreatedAt.Format(time.RFC3339Nano), a.CreatedAt.Format(time.RFC3339Nano), a.Slots)
		return err
	})
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return Account{}, ErrExists
	}
	return a, err
}

// Update replaces the name, service and token of account id; a token of Masked keeps the stored one.
func (r *Accounts) Update(ctx context.Context, id string, a Account) (Account, error) {
	old, err := r.Get(ctx, id)
	if err != nil {
		return Account{}, err
	}
	if a.Token == Masked || strings.TrimSpace(a.Token) == "" {
		a.Token = old.Token
	}
	a, err = a.Check()
	if err != nil {
		return Account{}, err
	}
	a.ID, a.CreatedAt = id, old.CreatedAt
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE debrid_accounts SET name = ?, service = ?, token = ?, slots = ?, expiry_notified = CASE WHEN token = ? THEN expiry_notified ELSE '' END, updated_at = ? WHERE id = ?`,
			a.Name, string(a.Service), a.Token, a.Slots, a.Token, time.Now().UTC().Format(time.RFC3339Nano), id)
		return err
	})
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return Account{}, ErrExists
	}
	if err == nil {
		r.forgetHealth(id) // the token or the service may be another one: what was known no longer holds
	}
	return a, err
}

// markNotified records that the user was told about the premium expiry day of account id.
func (r *Accounts) markNotified(ctx context.Context, id, day string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE debrid_accounts SET expiry_notified = ? WHERE id = ?`, day, id)
		return err
	})
}

// Delete removes account id and every category's route to it; it reports whether there was one. Jobs
// that use it fail with a clear text when they next run.
func (r *Accounts) Delete(ctx context.Context, id string) (bool, error) {
	n := int64(0)
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM debrid_accounts WHERE id = ?`, id)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		if _, err = tx.ExecContext(ctx, `UPDATE categories SET debrid_account = '' WHERE debrid_account = ?`, id); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE categories SET torbox_account = '' WHERE torbox_account = ?`, id); err != nil {
			return err
		}
		return dropFromGroups(ctx, tx, id)
	})
	if err == nil {
		r.forgetHealth(id)
	}
	return n > 0, err
}

// dropFromGroups removes account id from the group of every category that names it; the category's
// single debrid_account follows the group's new first member.
func dropFromGroups(ctx context.Context, tx *sql.Tx, id string) error {
	rows, err := tx.QueryContext(ctx, `SELECT name, debrid_accounts FROM categories WHERE debrid_accounts LIKE ?`, "%"+id+"%")
	if err != nil {
		return err
	}
	type upd struct {
		name  string
		group []string
	}
	var todo []upd
	for rows.Next() {
		var name, raw string
		if err := rows.Scan(&name, &raw); err != nil {
			_ = rows.Close()
			return err
		}
		var group []string
		if json.Unmarshal([]byte(raw), &group) != nil {
			continue
		}
		if kept := slices.DeleteFunc(slices.Clone(group), func(g string) bool { return g == id }); len(kept) != len(group) {
			todo = append(todo, upd{name, kept})
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, u := range todo {
		b, _ := json.Marshal(u.group)
		first := ""
		if len(u.group) > 0 {
			first = u.group[0]
		}
		if _, err := tx.ExecContext(ctx, `UPDATE categories SET debrid_accounts = ?, debrid_account = ? WHERE name = ? COLLATE NOCASE`, string(b), first, u.name); err != nil {
			return err
		}
	}
	return nil
}

// Options configure a Manager.
type Options struct {
	Accounts *Accounts
	// SlotsInUse returns, per account id, how many jobs are running at the service (GONZBD-295); nil
	// counts none, so no account is ever full.
	SlotsInUse func(ctx context.Context) (map[string]int, error)
	// HTTP is the client of every call (see NewHTTPClient); nil uses a plain one.
	HTTP *http.Client
	// BaseURL overrides the address of a service (tests point it at a fake); nil uses the real ones.
	BaseURL func(Service) string
}

// Manager builds the client of an account.
type Manager struct {
	o      Options
	health *Health
}

// NewManager returns a Manager.
func NewManager(o Options) *Manager {
	if o.HTTP == nil {
		o.HTTP = &http.Client{Timeout: 2 * time.Minute}
	}
	m := &Manager{o: o, health: newHealth()}
	if o.Accounts != nil {
		o.Accounts.onDelete = m.health.forget
	}
	return m
}

// Health returns what is known of the accounts' health (GONZBD-295).
func (m *Manager) Health() *Health { return m.health }

// Accounts returns the account store.
func (m *Manager) Accounts() *Accounts { return m.o.Accounts }

// Client returns the client of account id.
func (m *Manager) Client(ctx context.Context, id string) (Client, error) {
	a, err := m.o.Accounts.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return m.For(a)
}

// Cached asks the service of account id whether it has the torrents of hashes cached (GONZBD-293).
// It returns debrid.ErrNoCacheCheck for a service without a cache check.
func (m *Manager) Cached(ctx context.Context, id string, hashes []string) (map[string]CacheState, error) {
	cl, err := m.Client(ctx, id)
	if err != nil {
		return nil, err
	}
	return cl.Cached(ctx, hashes)
}

// For returns the client of an account that need not be stored (the test of a form).
func (m *Manager) For(a Account) (Client, error) {
	url := ""
	switch a.Service {
	case RealDebrid:
		url = realDebridURL
	case AllDebrid:
		url = allDebridURL
	case Premiumize:
		url = premiumizeURL
	case TorBox:
		url = torBoxURL
	default:
		return nil, fmt.Errorf("%w: unknown service %q", ErrInvalid, string(a.Service))
	}
	if m.o.BaseURL != nil {
		if u := m.o.BaseURL(a.Service); u != "" {
			url = u
		}
	}
	b := base{svc: a.Service, c: m.o.HTTP, url: strings.TrimRight(url, "/"), token: a.Token}
	var cl Client
	switch a.Service {
	case RealDebrid:
		cl = &realDebrid{b}
	case AllDebrid:
		cl = &allDebrid{b}
	case Premiumize:
		cl = &premiumize{b}
	default:
		cl = &torBox{b}
	}
	if a.ID == "" {
		return cl, nil // an account of a form: its calls say nothing about a stored account
	}
	o := &observed{Client: cl, id: a.ID, h: m.health}
	if uc, ok := cl.(UsenetClient); ok {
		return &observedUsenet{observed: o, uc: uc}, nil
	}
	return o, nil
}
