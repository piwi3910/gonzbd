package servers

import "time"

// periodBounds returns the start of the quota period containing now and the
// start of the next one, both in now's location. For PeriodNone both are zero.
func periodBounds(period string, resetDay int, now time.Time) (start, next time.Time) {
	y, m, d := now.Date()
	loc := now.Location()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, loc)
	switch period {
	case PeriodDaily:
		return midnight, midnight.AddDate(0, 0, 1)
	case PeriodWeekly:
		back := (int(now.Weekday()) - resetDay + 7) % 7
		start = midnight.AddDate(0, 0, -back)
		return start, start.AddDate(0, 0, 7)
	case PeriodMonthly:
		start = time.Date(y, m, resetDay, 0, 0, 0, 0, loc)
		if start.After(now) {
			start = time.Date(y, m-1, resetDay, 0, 0, 0, 0, loc)
		}
		return start, time.Date(start.Year(), start.Month()+1, resetDay, 0, 0, 0, 0, loc)
	}
	return time.Time{}, time.Time{}
}
