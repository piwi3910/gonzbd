package clientimport

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"strings"

	"github.com/piwi3910/gonzo/internal/schedule"
)

// altRuleKey identifies an alternative-speed rule by what it does: the days,
// the window and the action.
func altRuleKey(days []string, from, until string) string {
	return strings.Join(days, ",") + "|" + from + "|" + until
}

// readAltRules lists the alternative-speed rules that are here.
func readAltRules(ctx context.Context, q queryer) (map[string]bool, error) {
	out := map[string]bool{}
	rows, err := q.QueryContext(ctx, `SELECT days, time, until_time FROM schedules WHERE action = ?`, schedule.ActionAltSpeed)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var days, from, until string
		if err := rows.Scan(&days, &from, &until); err != nil {
			return nil, err
		}
		out[altRuleKey(strings.Split(days, ","), from, until)] = true
	}
	return out, rows.Err()
}

func planSchedule(it *Item, pi *PreviewItem, h *held, cur state) {
	s := it.Schedule
	if s == nil {
		invalid(it, pi, it.Kind, "schedule")
		return
	}
	r, err := schedule.Normalize(schedule.Rule{Days: s.Days, Time: s.From, Until: s.Until, Action: schedule.ActionAltSpeed}, "rule")
	if err != nil || r.Until == "" {
		invalid(it, pi, it.Kind, "schedule")
		return
	}
	it.Schedule = &Schedule{Days: r.Days, From: r.Time, Until: r.Until}
	if it.Name == "" {
		it.Name, pi.Name = "alt_speed_schedule", "alt_speed_schedule"
	}
	pi.Details["days"], pi.Details["from"], pi.Details["until"] = r.Days, r.Time, r.Until
	if cur.altRules[altRuleKey(r.Days, r.Time, r.Until)] {
		h.same[it.Key] = true
		it.Messages = append(it.Messages, Msg("import.same_as_existing", "kind", KindSchedule, "existing", it.Name))
	}
}

// applySchedule adds the rule at the end of the schedule; it never changes or
// removes a rule that is there. The rules are copied into the rollback copy
// first.
func applySchedule(ctx context.Context, tx *sql.Tx, it Item, pi PreviewItem, snap *snapshot) (AppliedItem, error) {
	ai := AppliedItem{Key: pi.Key, Kind: pi.Kind, Name: pi.Name, Action: "created"}
	if !snap.SchedulesTaken {
		rows, err := DumpRows(ctx, tx, "schedules", "position, id")
		if err != nil {
			return ai, err
		}
		snap.Schedules, snap.SchedulesTaken = rows, true
	}
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return ai, err
	}
	s := *it.Schedule
	_, err := tx.ExecContext(ctx, `INSERT INTO schedules(id, position, name, days, time, until_time, action, value, categories, ignore_force, enabled, servers, percent, target)
VALUES (?, (SELECT COALESCE(MAX(position), -1) + 1 FROM schedules), '', ?, ?, ?, ?, NULL, '[]', 1, 1, '[]', NULL, '')`,
		hex.EncodeToString(b), strings.Join(s.Days, ","), s.From, s.Until, schedule.ActionAltSpeed)
	return ai, err
}

// restoreSchedules puts the scheduler's rules back to the copy.
func restoreSchedules(ctx context.Context, tx *sql.Tx, rows []RawRow) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM schedules`); err != nil {
		return err
	}
	cols, err := TableColumns(ctx, tx, "schedules")
	if err != nil {
		return err
	}
	for _, r := range rows {
		if err := InsertRaw(ctx, tx, "schedules", cols, r); err != nil {
			return err
		}
	}
	return nil
}
