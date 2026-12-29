package debrid_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/outbound"
)

// TestDebridAccountGroupPicksHealthy: a job goes to the first account of its group that is healthy and
// has a free slot. An account whose token was refused, whose service is failing, that is rate-limited,
// whose premium ended or whose slots are all in use is skipped, and the answer says why for each; an
// account nothing is known about yet counts as healthy; when no account fits the answer is
// ErrNoAccount with the same reasons, and a skipped account is tried again once its back-off is over.
func TestDebridAccountGroupPicksHealthy(t *testing.T) {
	ctx := context.Background()
	acc, _ := openAccounts(t)
	rd := debridtest.New(t, debrid.RealDebrid)
	ad := debridtest.New(t, debrid.AllDebrid)
	pm := debridtest.New(t, debrid.Premiumize)
	tb := debridtest.New(t, debrid.TorBox)
	inUse := map[string]int{}
	m := debrid.NewManager(debrid.Options{
		Accounts: acc,
		HTTP:     debrid.NewHTTPClient(outbound.Guard{AllowPrivate: func(context.Context) bool { return true }}, nil),
		BaseURL: func(s debrid.Service) string {
			return map[debrid.Service]string{debrid.RealDebrid: rd.BaseURL(), debrid.AllDebrid: ad.BaseURL(), debrid.Premiumize: pm.BaseURL(), debrid.TorBox: tb.BaseURL()}[s]
		},
		SlotsInUse: func(context.Context) (map[string]int, error) { return inUse, nil },
	})
	mk := func(name string, svc debrid.Service, token string, slots int) debrid.Account {
		a, err := acc.Create(ctx, debrid.Account{Name: name, Service: svc, Token: token, Slots: slots})
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	refused := mk("refused", debrid.TorBox, "wrong-token", 0)
	down := mk("down", debrid.RealDebrid, debridtest.Token, 0)
	limited := mk("limited", debrid.AllDebrid, debridtest.Token, 0)
	expired := mk("expired", debrid.Premiumize, debridtest.Token, 0)
	full := mk("full", debrid.TorBox, debridtest.Token, 2)
	healthy := mk("healthy", debrid.TorBox, debridtest.Token, 5)
	fresh := mk("fresh", debrid.TorBox, debridtest.Token, 0)
	inUse[full.ID], inUse[healthy.ID] = 2, 1

	rd.SetFault(503, 0)
	ad.SetFault(429, 120)
	pm.SetPlan(time.Now().Add(-48*time.Hour), true)
	now := time.Now()
	m.Health().SetClock(func() time.Time { return now })
	for _, a := range []debrid.Account{refused, down, limited, expired, full, healthy} {
		_, _ = m.Check(ctx, a.ID) // fills the health of the account, like the monitor does
	}

	group := []string{refused.ID, down.ID, limited.ID, expired.ID, full.ID, healthy.ID, fresh.ID}
	got, why, err := m.PickAccount(ctx, group)
	if err != nil || got.ID != healthy.ID {
		t.Fatalf("picked %q (%v), want healthy; %s", got.Name, err, why)
	}
	for _, want := range []string{"refused: the service refused the API token", "down: the service is failing", "limited: rate limited", "expired: no active premium", "full: all 2 slots are in use", "chose healthy"} {
		if !strings.Contains(why, want) {
			t.Errorf("the reason %q lacks %q", why, want)
		}
	}
	if strings.Contains(why, debridtest.Token) || strings.Contains(why, "wrong-token") {
		t.Errorf("the reason shows a token: %s", why)
	}

	// An account the job already tried is not offered again, and an account nothing is known about
	// yet is usable.
	if got, _, err := m.PickAccount(ctx, group, healthy.ID); err != nil || got.ID != fresh.ID {
		t.Errorf("after excluding healthy: %q %v, want fresh", got.Name, err)
	}
	// A group of one is the single account of before.
	if got, _, err := m.PickAccount(ctx, []string{healthy.ID}); err != nil || got.ID != healthy.ID {
		t.Errorf("a group of one: %q %v", got.Name, err)
	}
	// A removed account is skipped.
	if got, _, err := m.PickAccount(ctx, []string{"deb_gone", healthy.ID}); err != nil || got.ID != healthy.ID {
		t.Errorf("with a removed account first: %q %v", got.Name, err)
	}

	// Nothing fits.
	_, why, err = m.PickAccount(ctx, group[:5])
	if !errors.Is(err, debrid.ErrNoAccount) || !strings.Contains(err.Error(), "full: all 2 slots") || !strings.Contains(why, "no account can take the job") {
		t.Errorf("no account fits: %v / %s", err, why)
	}

	// The failing service answers again and its back-off is over: it is picked first.
	rd.SetFault(0, 0)
	now = now.Add(11 * time.Minute)
	if got, _, err := m.PickAccount(ctx, group[1:]); err != nil || got.ID != down.ID {
		t.Errorf("after the back-off: %q %v, want down", got.Name, err)
	}
	// The rate limit asked for 120 s; after that long the account is tried again too.
	if st := m.Health().Status(limited, 0); st.State != debrid.StateOK && st.State != debrid.StateUnknown {
		t.Errorf("limited after the wait: %s", st.State)
	}

	// The health shows the numbers the Debrid tab prints.
	st, err := m.Statuses(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if s := st[full.ID]; s.State != debrid.StateFull || s.SlotsUsed != 2 || s.Slots != 2 {
		t.Errorf("full: %+v", s)
	}
	if s := st[expired.ID]; s.State != debrid.StateExpired || !s.PremiumKnown || s.Premium || s.DaysLeft >= 0 {
		t.Errorf("expired: %+v", s)
	}
	if s := st[refused.ID]; s.Token != "refused" {
		t.Errorf("refused: %+v", s)
	}
	if s := st[healthy.ID]; s.State != debrid.StateOK || s.Token != "valid" || s.DaysLeft < 365 || len(s.Errors) != 0 {
		t.Errorf("healthy: %+v", s)
	}
	if s := st[down.ID]; len(s.Errors) == 0 {
		t.Errorf("down has no recent errors: %+v", s)
	}
}

// TestDebridPremiumExpiryNotice: a premium that ends within seven days raises one notice for that end
// date, however often the account is checked; a premium with time left raises none; a renewed premium
// that nears its end is announced again; a premium that already ended is announced once too.
func TestDebridPremiumExpiryNotice(t *testing.T) {
	ctx := context.Background()
	acc, _ := openAccounts(t)
	fake := debridtest.New(t, debrid.TorBox)
	m := managerFor(t, acc, fake)
	a, err := acc.Create(ctx, debrid.Account{Name: "main", Service: debrid.TorBox, Token: debridtest.Token})
	if err != nil {
		t.Fatal(err)
	}
	var notices []debrid.Notice
	mon := debrid.NewMonitor(debrid.MonitorOptions{Manager: m, Notify: func(n debrid.Notice) { notices = append(notices, n) }})

	fake.SetPlan(time.Now().Add(40*24*time.Hour), false)
	mon.CheckAll(ctx)
	if len(notices) != 0 {
		t.Fatalf("a premium with 40 days left was announced: %+v", notices)
	}
	fake.SetPlan(time.Now().Add(3*24*time.Hour+time.Hour), false)
	for range 3 {
		mon.CheckAll(ctx)
	}
	if len(notices) != 1 || notices[0].Account.ID != a.ID || notices[0].DaysLeft != 3 {
		t.Fatalf("notices = %+v, want one with 3 days left", notices)
	}
	// Renewed, then close to its end again: a second notice, for the new date.
	fake.SetPlan(time.Now().Add(60*24*time.Hour), false)
	mon.CheckAll(ctx)
	fake.SetPlan(time.Now().Add(5*24*time.Hour), false)
	mon.CheckAll(ctx)
	mon.CheckAll(ctx)
	if len(notices) != 2 {
		t.Fatalf("after a renewal: %d notices, want 2", len(notices))
	}
	// Ended: announced once.
	fake.SetPlan(time.Now().Add(-26*time.Hour), true)
	mon.CheckAll(ctx)
	mon.CheckAll(ctx)
	if len(notices) != 3 || notices[2].DaysLeft >= 0 {
		t.Fatalf("an ended premium: %+v", notices)
	}
	// The record survives a new monitor (a restart).
	debrid.NewMonitor(debrid.MonitorOptions{Manager: m, Notify: func(debrid.Notice) { t.Error("announced again after a restart") }}).CheckAll(ctx)
}
