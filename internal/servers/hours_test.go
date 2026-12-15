package servers

import (
	"context"
	"sort"
	"testing"

	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

func hourEnv(t *testing.T, specs ...Server) (*env, []string) {
	t.Helper()
	e := newEnv(t)
	ctx := context.Background()
	var ids []string
	for _, s := range specs {
		s.Host, s.Port, s.MaxConns, s.Enabled = s.Name, 119, 2, true
		c, err := e.m.repo.Create(ctx, s)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, c.ID)
	}
	if err := e.m.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	return e, ids
}

func order(e *env) (ids []string, held map[string]bool) {
	held = map[string]bool{}
	list := e.m.Eligible()
	// The engine's order: every primary before any fallback, then by priority.
	rank := func(s dl.Server) int {
		if s.Fallback {
			return s.Priority + 1<<30
		}
		return s.Priority
	}
	sort.SliceStable(list, func(i, j int) bool { return rank(list[i]) < rank(list[j]) })
	for _, s := range list {
		ids = append(ids, s.ID)
		held[s.ID] = s.Held
	}
	return ids, held
}

// TestProviderHourRouting: GONZBD-243. The servers the engine sees follow what
// the provider-hours tuner asks: a lowered server comes after the others of its
// role (and stays a primary), a held one is marked held, and lifting the
// adjustment puts the order back.
// Fails if: a lowered server stays ahead, goes behind a fallback, or an
// adjustment is not lifted.
func TestProviderHourRouting(t *testing.T) {
	e, ids := hourEnv(t,
		Server{Name: "a", Priority: 0},
		Server{Name: "b", Priority: 1},
		Server{Name: "f", Priority: 5, Role: RoleFallback},
	)
	a, b, f := ids[0], ids[1], ids[2]
	if got, _ := order(e); got[0] != a || got[1] != b || got[2] != f {
		t.Fatalf("order %v, want a b f", got)
	}
	e.m.SetHourAdjust(a, tuning.HourAdjust{Lower: true})
	if got, held := order(e); got[0] != b || got[1] != a || got[2] != f || held[a] {
		t.Fatalf("lowered: order %v held %v, want b a f and a not held", got, held)
	}
	e.m.SetHourAdjust(a, tuning.HourAdjust{Hold: true})
	if got, held := order(e); got[1] != a || !held[a] {
		t.Fatalf("held: order %v held %v, want a behind b and held", got, held)
	}
	e.m.SetHourAdjust(a, tuning.HourAdjust{})
	if got, held := order(e); got[0] != a || held[a] {
		t.Fatalf("lifted: order %v held %v, want a first and not held", got, held)
	}
}

// TestNeverHoldLastServer: GONZBD-243. A hold is dropped when the held server
// is the only one that could carry the work: the only eligible server, or the
// only primary next to fallbacks. The tuner decided with the servers it saw;
// this checks again with those eligible now.
// Fails if: a sole server, or the last primary, is marked held.
func TestNeverHoldLastServer(t *testing.T) {
	t.Run("the only server", func(t *testing.T) {
		e, ids := hourEnv(t, Server{Name: "a"})
		e.m.SetHourAdjust(ids[0], tuning.HourAdjust{Hold: true})
		if _, held := order(e); held[ids[0]] {
			t.Fatal("the only server is held")
		}
	})
	t.Run("the last primary next to a fallback", func(t *testing.T) {
		e, ids := hourEnv(t, Server{Name: "a"}, Server{Name: "f", Role: RoleFallback})
		e.m.SetHourAdjust(ids[0], tuning.HourAdjust{Hold: true})
		if _, held := order(e); held[ids[0]] {
			t.Fatal("the last primary is held, which would send everything to the fallback")
		}
	})
	t.Run("a second server that is switched off", func(t *testing.T) {
		e, ids := hourEnv(t, Server{Name: "a"}, Server{Name: "b", Priority: 1})
		e.m.SetHourAdjust(ids[0], tuning.HourAdjust{Hold: true})
		if _, held := order(e); !held[ids[0]] {
			t.Fatal("with another server up the hold must stand")
		}
		tg := Toggle{Repo: e.m.repo, Manager: e.m}
		if err := tg.SetEnabled(context.Background(), ids[1], false); err != nil {
			t.Fatal(err)
		}
		if _, held := order(e); held[ids[0]] {
			t.Fatal("the other server is off, so the hold must be dropped")
		}
	})
}
