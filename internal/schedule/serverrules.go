package schedule

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"time"
)

// ServerSwitch is what a disable_server rule needs from the servers: to read
// and flip a server's enabled flag (GONZBD-157).
type ServerSwitch interface {
	// Enabled reports whether the server is enabled; found is false for a
	// server that no longer exists.
	Enabled(ctx context.Context, id string) (enabled, found bool, err error)
	// SetEnabled turns the server on or off.
	SetEnabled(ctx context.Context, id string, enabled bool) error
}

// ServerHold is a server a rule turned off: the rule that did, and whether the
// server was enabled before, which is what the end of the window restores.
type ServerHold struct {
	ServerID    string
	RuleID      string
	PrevEnabled bool
	Since       time.Time
}

// ServerHolds lists the servers the schedule holds disabled.
func (r *Repo) ServerHolds(ctx context.Context) (map[string]ServerHold, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT server_id, rule_id, prev_enabled, since FROM schedule_server_holds`)
	if err != nil {
		return nil, fmt.Errorf("schedule: server holds: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]ServerHold{}
	for rows.Next() {
		var h ServerHold
		var since string
		if err := rows.Scan(&h.ServerID, &h.RuleID, &h.PrevEnabled, &since); err != nil {
			return nil, fmt.Errorf("schedule: server holds: %w", err)
		}
		h.Since, _ = time.Parse(time.RFC3339, since)
		out[h.ServerID] = h
	}
	return out, rows.Err()
}

// AddServerHold records a server the schedule is turning off, with the state
// it had. It is written before the server is switched, so a crash in between
// leaves a hold the next evaluation settles.
func (r *Repo) AddServerHold(ctx context.Context, h ServerHold) error {
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO schedule_server_holds(server_id, rule_id, prev_enabled, since) VALUES (?, ?, ?, ?)
			 ON CONFLICT(server_id) DO UPDATE SET rule_id = excluded.rule_id`,
			h.ServerID, h.RuleID, h.PrevEnabled, h.Since.UTC().Format(time.RFC3339))
		return err
	})
	if err != nil {
		return fmt.Errorf("schedule: add server hold: %w", err)
	}
	return nil
}

// DeleteServerHold forgets a hold.
func (r *Repo) DeleteServerHold(ctx context.Context, serverID string) error {
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM schedule_server_holds WHERE server_id = ?`, serverID)
		return err
	})
	if err != nil {
		return fmt.Errorf("schedule: delete server hold: %w", err)
	}
	return nil
}

// serversAt returns, per server ID, the rule index of the disable_server rule
// holding at t; of several the one latest in the list.
func (tl *timeline) serversAt(t time.Time) map[string]int {
	out := map[string]int{}
	for _, sp := range tl.servers {
		if sp.start.After(t) || (!sp.end.IsZero() && !t.Before(sp.end)) {
			continue
		}
		for _, id := range tl.rules[sp.idx].Servers {
			if i, ok := out[id]; !ok || sp.idx > i {
				out[id] = sp.idx
			}
		}
	}
	return out
}

// syncServers settles the servers with the rules in force at now: a server a
// rule holds is turned off, remembering whether it was on; a server no rule
// holds any more goes back to what it was. A server that was off before the
// window stays off at its end, and one the user switched on during the window
// stays on. Holds are stored, so a restart in the middle of a window neither
// forgets to restore nor remembers a state the window itself made.
func (s *Scheduler) syncServers(ctx context.Context, now time.Time) {
	if s.o.Servers == nil {
		return
	}
	s.mu.Lock()
	rules, loc, ov := s.cfg.Rules, s.loc, s.ov
	s.mu.Unlock()
	want := map[string]int{}
	// Vacation mode runs everything at full speed: the servers are left on.
	if vac, _ := ov.Vacation.ActiveAt(now, loc); !vac {
		want = buildTimeline(rules, loc, now, now).serversAt(now)
	}
	holds, err := s.o.Repo.ServerHolds(ctx)
	if err != nil {
		s.o.Logger.Error("schedule: could not read the server holds", "err", err)
		return
	}
	for _, id := range slices.Sorted(maps.Keys(want)) {
		if _, held := holds[id]; held {
			continue
		}
		on, found, err := s.o.Servers.Enabled(ctx, id)
		if err != nil {
			s.o.Logger.Error("schedule: could not read a server", "server", id, "err", err)
			continue
		}
		if !found || !on {
			continue // gone, or off already: the window has nothing to restore
		}
		h := ServerHold{ServerID: id, RuleID: rules[want[id]].ID, PrevEnabled: true, Since: now}
		if err := s.o.Repo.AddServerHold(ctx, h); err != nil {
			s.o.Logger.Error("schedule: could not record a server hold", "server", id, "err", err)
			continue
		}
		if err := s.o.Servers.SetEnabled(ctx, id, false); err != nil {
			s.o.Logger.Error("schedule: could not disable a server", "server", id, "err", err)
			_ = s.o.Repo.DeleteServerHold(ctx, id)
			continue
		}
		s.o.Logger.Info("schedule: server disabled by rule", "server", id, "rule", h.RuleID)
		s.serverEvent(id, h.RuleID, false)
	}
	for _, id := range slices.Sorted(maps.Keys(holds)) {
		if _, still := want[id]; still {
			continue
		}
		h := holds[id]
		on, found, err := s.o.Servers.Enabled(ctx, id)
		if err != nil {
			s.o.Logger.Error("schedule: could not read a server", "server", id, "err", err)
			continue
		}
		if found && !on && h.PrevEnabled {
			if err := s.o.Servers.SetEnabled(ctx, id, true); err != nil {
				s.o.Logger.Error("schedule: could not enable a server again", "server", id, "err", err)
				continue // the hold stays; the next evaluation tries again
			}
			s.o.Logger.Info("schedule: server enabled again", "server", id, "rule", h.RuleID)
			s.serverEvent(id, h.RuleID, true)
		}
		if err := s.o.Repo.DeleteServerHold(ctx, id); err != nil {
			s.o.Logger.Error("schedule: could not forget a server hold", "server", id, "err", err)
		}
	}
}

func (s *Scheduler) serverEvent(serverID, ruleID string, enabled bool) {
	if s.o.OnServer != nil {
		s.o.OnServer(serverID, ruleID, enabled)
	}
}
