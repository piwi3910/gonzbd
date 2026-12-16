package servers

import (
	"github.com/piwi3910/gonzbd/internal/dl"
	"github.com/piwi3910/gonzbd/internal/tuning"
)

// hourLowerShift is added to a server's priority while the provider-hours
// tuner has it lowered or held (GONZBD-243): far past any priority a user sets,
// so it comes after every server of its role that is not lowered, yet it keeps
// its order among the lowered ones and stays a primary or fallback as it was.
const hourLowerShift = 1000

// SetHourAdjust lowers or holds a server for the hour the provider-hours
// tuner is in, or, with the zero value, ends it. It is in memory: the tuner
// puts it back after a restart. It takes effect on the next assignment.
func (m *Manager) SetHourAdjust(id string, a tuning.HourAdjust) {
	m.hourMu.Lock()
	defer m.hourMu.Unlock()
	if !a.Lower && !a.Hold {
		delete(m.hourAdj, id)
		return
	}
	if m.hourAdj == nil {
		m.hourAdj = map[string]tuning.HourAdjust{}
	}
	m.hourAdj[id] = a
}

// HourAdjust returns what the tuner asks of a server now.
func (m *Manager) HourAdjust(id string) tuning.HourAdjust {
	m.hourMu.RLock()
	defer m.hourMu.RUnlock()
	return m.hourAdj[id]
}

func (m *Manager) hourAdjustments() map[string]tuning.HourAdjust {
	m.hourMu.RLock()
	defer m.hourMu.RUnlock()
	if len(m.hourAdj) == 0 {
		return nil
	}
	out := make(map[string]tuning.HourAdjust, len(m.hourAdj))
	for k, v := range m.hourAdj {
		out[k] = v
	}
	return out
}

// releaseLastHolds drops every hold when no server that could take the
// articles instead is left: the tuner checks this when it decides, and this
// checks it again against the servers that are eligible now (another may have
// been switched off or reached its quota since), so a held server is never the
// only one left and never cuts a job off from the articles it alone has. The
// engine adds that a held server is still asked for any article every other
// server failed to supply.
func releaseLastHolds(out []dl.Server) []dl.Server {
	held, alt := 0, 0
	for _, s := range out {
		if s.Held {
			held++
		}
	}
	if held == 0 {
		return out
	}
	for _, s := range out {
		if !s.Held && !s.Fallback {
			alt++
		}
	}
	if alt > 0 {
		return out
	}
	for i := range out {
		out[i].Held = false
	}
	return out
}

// HourServers lists the servers as the provider-hours tuner sees them.
func (m *Manager) HourServers() []tuning.HourServer {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]tuning.HourServer, 0, len(m.entries))
	for _, e := range m.entries {
		out = append(out, tuning.HourServer{ID: e.srv.ID, Name: e.srv.Name, Enabled: e.srv.Enabled, Fallback: e.srv.Role == RoleFallback})
	}
	return out
}
