package forecast

import (
	"context"
	"encoding/json"
	"fmt"
)

// Brief is the forecast of a job in one line: its class and the first reason,
// the worst one (reasons are stored worst first).
type Brief struct {
	Class  string
	Reason *Reason
}

// briefChunk bounds the parameters of one query.
const briefChunk = 400

// Briefs returns the brief forecast of each of ids that has one. It serves the
// queue list, so it reads only the class and the reasons, a query per
// briefChunk ids.
func (s *Service) Briefs(ctx context.Context, ids []string) (map[string]Brief, error) {
	out := make(map[string]Brief, len(ids))
	for len(ids) > 0 {
		n := min(len(ids), briefChunk)
		if err := s.briefsOf(ctx, ids[:n], out); err != nil {
			return nil, err
		}
		ids = ids[n:]
	}
	return out, nil
}

func (s *Service) briefsOf(ctx context.Context, ids []string, out map[string]Brief) error {
	args := make([]any, len(ids))
	marks := make([]byte, 0, 2*len(ids))
	for i, id := range ids {
		args[i] = id
		if i > 0 {
			marks = append(marks, ',')
		}
		marks = append(marks, '?')
	}
	rows, err := s.st.Read().QueryContext(ctx, `SELECT job_id, class, reasons FROM job_forecasts WHERE job_id IN (`+string(marks)+`)`, args...)
	if err != nil {
		return fmt.Errorf("forecast: briefs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, class, reasons string
		if err := rows.Scan(&id, &class, &reasons); err != nil {
			return fmt.Errorf("forecast: briefs: %w", err)
		}
		b := Brief{Class: class}
		var rs []Reason
		if json.Unmarshal([]byte(reasons), &rs) == nil && len(rs) > 0 {
			b.Reason = &rs[0]
		}
		out[id] = b
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("forecast: briefs: %w", err)
	}
	return nil
}
