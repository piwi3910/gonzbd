package debrid

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// Account is the API token of one service, under a name the user chose. The token is a secret: the
// API shows it masked and the backup carries it only in its sealed entry; masking is not encryption,
// and the database holds the token as it is.
type Account struct {
	ID        string
	Name      string
	Service   Service
	Token     string
	CreatedAt time.Time
}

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
	}
	return a, nil
}

// Accounts stores the accounts. Only the main process writes.
type Accounts struct{ st *store.Store }

// NewAccounts returns the account store on st.
func NewAccounts(st *store.Store) *Accounts { return &Accounts{st: st} }

const accountCols = `id, name, service, token, created_at`

func scanAccount(sc interface{ Scan(...any) error }) (Account, error) {
	var a Account
	var svc, created string
	if err := sc.Scan(&a.ID, &a.Name, &svc, &a.Token, &created); err != nil {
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
		_, err := tx.ExecContext(ctx, `INSERT INTO debrid_accounts(id, name, service, token, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			a.ID, a.Name, string(a.Service), a.Token, a.CreatedAt.Format(time.RFC3339Nano), a.CreatedAt.Format(time.RFC3339Nano))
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
		_, err := tx.ExecContext(ctx, `UPDATE debrid_accounts SET name = ?, service = ?, token = ?, updated_at = ? WHERE id = ?`,
			a.Name, string(a.Service), a.Token, time.Now().UTC().Format(time.RFC3339Nano), id)
		return err
	})
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return Account{}, ErrExists
	}
	return a, err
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
		_, err = tx.ExecContext(ctx, `UPDATE categories SET torbox_account = '' WHERE torbox_account = ?`, id)
		return err
	})
	return n > 0, err
}

// Options configure a Manager.
type Options struct {
	Accounts *Accounts
	// HTTP is the client of every call (see NewHTTPClient); nil uses a plain one.
	HTTP *http.Client
	// BaseURL overrides the address of a service (tests point it at a fake); nil uses the real ones.
	BaseURL func(Service) string
}

// Manager builds the client of an account.
type Manager struct{ o Options }

// NewManager returns a Manager.
func NewManager(o Options) *Manager {
	if o.HTTP == nil {
		o.HTTP = &http.Client{Timeout: 2 * time.Minute}
	}
	return &Manager{o: o}
}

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
	switch a.Service {
	case RealDebrid:
		return &realDebrid{b}, nil
	case AllDebrid:
		return &allDebrid{b}, nil
	case Premiumize:
		return &premiumize{b}, nil
	}
	return &torBox{b}, nil
}
