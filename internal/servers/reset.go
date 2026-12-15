package servers

import (
	"context"
	"database/sql"
	"fmt"
)

// ResetCounters sets every server's article counters (bytes, articles ok,
// missing, failed and recovered) back to zero, in memory and in the database.
// Quota usage and the per-day byte totals are not counters of this kind and
// stay: a quota the provider enforces must not be forgotten.
func (m *Manager) ResetCounters(ctx context.Context) error {
	m.fmu.Lock()
	defer m.fmu.Unlock()
	err := m.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM server_endpoint_stats`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM server_stats`)
		return err
	})
	if err != nil {
		return fmt.Errorf("servers: reset counters: %w", err)
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, e := range m.entries {
		e.bytes.Store(0)
		e.ok.Store(0)
		e.missing.Store(0)
		e.failed.Store(0)
		e.recovered.Store(0)
		if ep, ok := e.fetcher.(endpointer); ok {
			for _, c := range ep.Counters() {
				ep.RestoreCounters(c.ID, 0, 0, 0, 0)
			}
		}
	}
	return nil
}
