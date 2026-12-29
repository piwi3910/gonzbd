package debrid

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// Account health (GONZBD-295). Gonzo learns how an account is doing from the calls it makes anyway
// (every client of a stored account reports to the Health of its Manager) and from the check the
// Monitor makes now and then. Nothing is stored: a restart forgets it, which reads as "unknown",
// never as a failure, and the next check fills it again.

// States of an account, as PickAccount and the API name them.
const (
	StateOK          = "ok"           // usable
	StateUnknown     = "unknown"      // nothing known yet; usable
	StateRefused     = "refused"      // the service refused the token
	StateExpired     = "expired"      // no premium (any more)
	StateDown        = "down"         // the service failed or did not answer; backing off
	StateRateLimited = "rate_limited" // the service said to wait; backing off
	StateFull        = "full"         // every slot of the account is in use
)

const (
	maxRecentErrors = 5
	backoffFirst    = 15 * time.Second
	backoffMax      = 10 * time.Minute
	rateLimitMax    = time.Hour
)

// HealthError is one recent failed call; its text never holds the token.
type HealthError struct {
	At      time.Time
	Message string
}

// Health remembers, per account id, what the calls and checks said.
type Health struct {
	mu  sync.Mutex
	m   map[string]*accountHealth
	now func() time.Time
}

type accountHealth struct {
	tokenKnown, tokenOK bool
	haveInfo            bool
	info                UserInfo
	checkedAt           time.Time
	fails               int
	backoffUntil        time.Time
	limited             bool
	errs                []HealthError
}

func newHealth() *Health { return &Health{m: map[string]*accountHealth{}, now: time.Now} }

// SetClock replaces the clock (tests).
func (h *Health) SetClock(now func() time.Time) {
	h.mu.Lock()
	h.now = now
	h.mu.Unlock()
}

func (h *Health) get(id string) *accountHealth {
	a := h.m[id]
	if a == nil {
		a = &accountHealth{}
		h.m[id] = a
	}
	return a
}

func (h *Health) forget(id string) {
	h.mu.Lock()
	delete(h.m, id)
	h.mu.Unlock()
}

// Reset forgets what is known of account id (its token or service changed).
func (h *Health) Reset(id string) { h.forget(id) }

// result records the outcome of one call of account id.
func (h *Health) result(id string, err error) {
	if err != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
		return // a job stopped or a timeout of the caller says nothing about the service
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	a := h.get(id)
	if err == nil {
		a.fails, a.backoffUntil, a.limited = 0, time.Time{}, false
		a.tokenKnown, a.tokenOK = true, true
		return
	}
	now := h.now()
	a.errs = append(a.errs, HealthError{At: now, Message: err.Error()})
	if len(a.errs) > maxRecentErrors {
		a.errs = a.errs[len(a.errs)-maxRecentErrors:]
	}
	var ae *APIError
	isAPI := errors.As(err, &ae)
	switch {
	case errors.Is(err, ErrAuth):
		a.tokenKnown, a.tokenOK = true, false
	case isAPI && !ae.Temporary:
		// The service answered about the item (not found, not supported): it is working.
	default:
		// A rate limit, a failing server or no answer at all: back off, longer each time in a row.
		a.fails++
		wait := min(backoffFirst<<min(a.fails-1, 10), backoffMax)
		a.limited = false
		if isAPI && ae.RetryAfter > 0 {
			wait, a.limited = min(ae.RetryAfter, rateLimitMax), true
		} else if isAPI && ae.Status == 429 {
			a.limited = true
		}
		a.backoffUntil = now.Add(wait)
	}
}

// setInfo records who the token belongs to, from a successful check.
func (h *Health) setInfo(id string, info UserInfo) {
	h.mu.Lock()
	defer h.mu.Unlock()
	a := h.get(id)
	a.info, a.haveInfo, a.checkedAt = info, true, h.now()
}

// AccountStatus is what is known of one account.
type AccountStatus struct {
	// State is one of the State constants.
	State string
	// Token is "valid", "refused" or "unknown".
	Token string
	// PremiumKnown says Premium and Expires come from a check; Expires is zero when the service does
	// not say.
	PremiumKnown bool
	Premium      bool
	Expires      time.Time
	// DaysLeft is the whole days until Expires (negative once it passed); only with PremiumKnown and
	// a non-zero Expires.
	DaysLeft int
	Username string
	// SlotsUsed and Slots are the jobs running at the account and its limit (0 is none).
	SlotsUsed, Slots int
	// BackoffUntil is when a rate-limited or failing account is tried again; zero when it is not.
	BackoffUntil time.Time
	CheckedAt    time.Time
	Errors       []HealthError // newest last
}

// Usable reports whether a job may be sent to an account in this state.
func (s AccountStatus) Usable() bool { return s.State == StateOK || s.State == StateUnknown }

// Status returns what is known of account a, with used jobs running at it.
func (h *Health) Status(a Account, used int) AccountStatus {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.now()
	s := AccountStatus{State: StateUnknown, Token: "unknown", SlotsUsed: used, Slots: a.Slots}
	st := h.m[a.ID]
	if st != nil {
		if st.tokenKnown {
			s.Token = "valid"
			if !st.tokenOK {
				s.Token = "refused"
			}
		}
		if st.haveInfo {
			s.PremiumKnown, s.Premium, s.Expires, s.Username, s.CheckedAt = true, st.info.Premium, st.info.Expires, st.info.Username, st.checkedAt
			if !st.info.Expires.IsZero() {
				s.DaysLeft = int(st.info.Expires.Sub(now).Hours() / 24)
				if st.info.Expires.Before(now) {
					s.DaysLeft = -int(now.Sub(st.info.Expires).Hours()/24) - 1
				}
			}
		}
		if now.Before(st.backoffUntil) {
			s.BackoffUntil = st.backoffUntil
		}
		s.Errors = slices.Clone(st.errs)
	}
	switch {
	case s.Token == "refused":
		s.State = StateRefused
	case s.PremiumKnown && (!s.Premium || (!s.Expires.IsZero() && s.Expires.Before(now))):
		s.State = StateExpired
	case !s.BackoffUntil.IsZero():
		s.State = StateDown
		if st.limited {
			s.State = StateRateLimited
		}
	case a.Slots > 0 && used >= a.Slots:
		s.State = StateFull
	case s.Token == "valid" || s.PremiumKnown:
		s.State = StateOK
	}
	return s
}

// Text says why an account is not usable, for the activity log.
func (s AccountStatus) Text() string {
	switch s.State {
	case StateRefused:
		return "the service refused the API token"
	case StateExpired:
		return "no active premium"
	case StateDown:
		return "the service is failing; trying again at " + s.BackoffUntil.Local().Format("15:04:05")
	case StateRateLimited:
		return "rate limited; trying again at " + s.BackoffUntil.Local().Format("15:04:05")
	case StateFull:
		return fmt.Sprintf("all %d slots are in use", s.Slots)
	}
	return s.State
}

// observed reports every call of a stored account to its Health.
type observed struct {
	Client
	id string
	h  *Health
}

func (o *observed) Verify(ctx context.Context) (UserInfo, error) {
	info, err := o.Client.Verify(ctx)
	o.h.result(o.id, err)
	if err == nil {
		o.h.setInfo(o.id, info)
	}
	return info, err
}

func (o *observed) Add(ctx context.Context, in Input) (Added, error) {
	a, err := o.Client.Add(ctx, in)
	o.h.result(o.id, err)
	return a, err
}

func (o *observed) Status(ctx context.Context, remoteID string, link bool) (Status, error) {
	s, err := o.Client.Status(ctx, remoteID, link)
	o.h.result(o.id, err)
	return s, err
}

func (o *observed) Resolve(ctx context.Context, remoteID string, link bool, f File) (string, error) {
	u, err := o.Client.Resolve(ctx, remoteID, link, f)
	o.h.result(o.id, err)
	return u, err
}

func (o *observed) Delete(ctx context.Context, remoteID string, link bool) error {
	err := o.Client.Delete(ctx, remoteID, link)
	o.h.result(o.id, err)
	return err
}

// ErrNoAccount means no account of a group can take a job now; its text says why for each.
var ErrNoAccount = errors.New("debrid: no account can take the job")

// PickAccount chooses the account a job goes to from group, a list of account ids in priority order:
// the first that exists, is not in exclude (accounts the job already tried), and is healthy and not
// full. It returns the account and a sentence saying what was chosen and which accounts were skipped
// and why (for the activity log); when no account fits it returns ErrNoAccount and the same sentence.
// An account nothing is known about yet counts as healthy. The routing rules of GONZBD-294 call it
// with the account or the group a rule names.
func (m *Manager) PickAccount(ctx context.Context, group []string, exclude ...string) (Account, string, error) {
	used := map[string]int{}
	if m.o.SlotsInUse != nil {
		if u, err := m.o.SlotsInUse(ctx); err == nil {
			used = u
		}
	}
	var skipped []string
	for _, id := range group {
		if slices.Contains(exclude, id) {
			continue
		}
		a, err := m.o.Accounts.Get(ctx, id)
		if errors.Is(err, ErrAccountNotFound) {
			skipped = append(skipped, "an account was removed")
			continue
		}
		if err != nil {
			return Account{}, "", err
		}
		st := m.health.Status(a, used[id])
		if !st.Usable() {
			skipped = append(skipped, a.Name+": "+st.Text())
			continue
		}
		why := "chose " + a.Name
		if len(skipped) > 0 {
			why += "; skipped " + strings.Join(skipped, "; ")
		}
		return a, why, nil
	}
	why := "no account can take the job"
	if len(skipped) > 0 {
		why += ": " + strings.Join(skipped, "; ")
	}
	return Account{}, why, fmt.Errorf("%w: %s", ErrNoAccount, strings.TrimPrefix(why, "no account can take the job: "))
}

// Statuses returns every account with what is known of it, in the order of Accounts.List.
func (m *Manager) Statuses(ctx context.Context) (map[string]AccountStatus, error) {
	list, err := m.o.Accounts.List(ctx)
	if err != nil {
		return nil, err
	}
	used := map[string]int{}
	if m.o.SlotsInUse != nil {
		if u, err := m.o.SlotsInUse(ctx); err == nil {
			used = u
		}
	}
	out := make(map[string]AccountStatus, len(list))
	for _, a := range list {
		out[a.ID] = m.health.Status(a, used[a.ID])
	}
	return out, nil
}

// Check asks the service who the token of stored account id belongs to and records the answer in the
// account's health; a refused token shows as such until a later check passes.
func (m *Manager) Check(ctx context.Context, id string) (UserInfo, error) {
	cl, err := m.Client(ctx, id)
	if err != nil {
		return UserInfo{}, err
	}
	return cl.Verify(ctx)
}

// observedUsenet is observed for a service that also has a Usenet downloader (TorBox): its calls
// report to the account's health too.
type observedUsenet struct {
	*observed
	uc UsenetClient
}

func (o *observedUsenet) UsenetAdd(ctx context.Context, nzb []byte, name string) (string, error) {
	id, err := o.uc.UsenetAdd(ctx, nzb, name)
	o.h.result(o.id, err)
	return id, err
}

func (o *observedUsenet) UsenetStatus(ctx context.Context, id string) (Status, error) {
	s, err := o.uc.UsenetStatus(ctx, id)
	o.h.result(o.id, err)
	return s, err
}

func (o *observedUsenet) UsenetResolve(ctx context.Context, id string, f File) (string, error) {
	u, err := o.uc.UsenetResolve(ctx, id, f)
	o.h.result(o.id, err)
	return u, err
}

func (o *observedUsenet) UsenetDelete(ctx context.Context, id string) error {
	err := o.uc.UsenetDelete(ctx, id)
	o.h.result(o.id, err)
	return err
}
