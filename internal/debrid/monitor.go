package debrid

import (
	"context"
	"log/slog"
	"time"
)

// Monitor checks every account now and then (GONZBD-295): it asks the service who the token belongs
// to, which fills the account's health (token valid, premium days left) even while no job runs, and
// it raises one notice for each account whose premium ends within the warning period (Accounts.WarningDays) and one more for each that ended.
type Monitor struct {
	o MonitorOptions
}

// Notice says an account's premium ends soon (or ended).
type Notice struct {
	Account  Account
	Expires  time.Time
	DaysLeft int // negative once it ended
	// State is ExpiryEnding for the warning and ExpiryEnded once the premium ended.
	State string
}

// MonitorOptions configure a Monitor.
type MonitorOptions struct {
	Manager *Manager
	// Interval is the time between two checks (default 30 minutes).
	Interval time.Duration
	// Notify receives each notice once; it must not block.
	Notify func(Notice)
	Logger *slog.Logger
	Now    func() time.Time
}

// NewMonitor returns a Monitor.
func NewMonitor(o MonitorOptions) *Monitor {
	if o.Interval <= 0 {
		o.Interval = 30 * time.Minute
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Monitor{o: o}
}

// Run checks the accounts shortly after start and then every Interval, until ctx ends.
func (mo *Monitor) Run(ctx context.Context) {
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		mo.CheckAll(ctx)
		timer.Reset(mo.o.Interval)
	}
}

// CheckAll checks every account once. An account that is backing off is left alone until its time is
// up, so a rate-limited service is not asked more.
func (mo *Monitor) CheckAll(ctx context.Context) {
	m := mo.o.Manager
	list, err := m.o.Accounts.List(ctx)
	if err != nil {
		mo.o.Logger.Warn("debrid: cannot list the accounts to check", "err", err)
		return
	}
	for _, a := range list {
		if ctx.Err() != nil {
			return
		}
		if m.health.Status(a, 0).State == StateRateLimited {
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		info, err := m.Check(cctx, a.ID)
		cancel()
		if err != nil {
			mo.o.Logger.Info("debrid: account check failed", "account", a.Name, "service", a.Service, "err", err)
			continue
		}
		mo.expiry(ctx, a, info)
	}
}

// expiry raises the notices of an account's premium: one when the end comes within the warning
// period and one more when it passed, each once for each end date (a renewed premium has a new date
// and is announced again when it nears its end). An account whose service gives no end date raises
// nothing.
func (mo *Monitor) expiry(ctx context.Context, a Account, info UserInfo) {
	if info.Expires.IsZero() {
		return
	}
	left := info.Expires.Sub(mo.o.Now())
	if left > time.Duration(mo.o.Manager.o.Accounts.WarningDays(ctx))*24*time.Hour {
		return
	}
	day := info.Expires.UTC().Format("2006-01-02")
	state, mark := ExpiryEnding, day
	if left < 0 {
		state, mark = ExpiryEnded, day+" ended"
	}
	if a.ExpiryNotified == mark || (state == ExpiryEnding && a.ExpiryNotified == day+" ended") {
		return
	}
	// Record before telling: a failure to record means no notice rather than one at every check.
	if err := mo.o.Manager.o.Accounts.markNotified(ctx, a.ID, mark); err != nil {
		mo.o.Logger.Warn("debrid: cannot record the premium notice", "account", a.Name, "err", err)
		return
	}
	days := int(left.Hours() / 24)
	if left < 0 {
		days = -int((-left).Hours()/24) - 1
	}
	if mo.o.Notify != nil {
		mo.o.Notify(Notice{Account: a, Expires: info.Expires, DaysLeft: days, State: state})
	}
}
