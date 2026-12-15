package forecast

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrBadRange is returned for a range that is not two days in order.
var ErrBadRange = errors.New("forecast: invalid range")

// Range is a span of local days, both ends included, as YYYY-MM-DD.
type Range struct{ From, To string }

func (r Range) check() error {
	from, err := time.Parse(time.DateOnly, r.From)
	if err != nil {
		return fmt.Errorf("%w: from", ErrBadRange)
	}
	to, err := time.Parse(time.DateOnly, r.To)
	if err != nil {
		return fmt.Errorf("%w: to", ErrBadRange)
	}
	if to.Before(from) {
		return fmt.Errorf("%w: to is before from", ErrBadRange)
	}
	return nil
}

// Classes lists the forecast classes in the order the confusion table shows
// them.
var Classes = []string{Likely, Doubtful, Unlikely, Unknown}

// Cell counts the jobs of one forecast class by how they ended.
type Cell struct {
	Class     string `json:"class"`
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"`
	Cancelled int    `json:"cancelled"`
	// Pending are the jobs that have not ended yet.
	Pending int `json:"pending"`
}

// Point is one day of the accuracy over time: the jobs forecast that day, by
// class, that completed and that failed.
type Point struct {
	Day string `json:"day"`
	// Completed and Failed map a class to a count.
	Completed map[string]int `json:"completed"`
	Failed    map[string]int `json:"failed"`
}

// Accuracy is the answer of GET /stats/forecast-accuracy.
type Accuracy struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Confusion has one row per class, forecast against outcome.
	Confusion []Cell  `json:"confusion"`
	Series    []Point `json:"series"`
	// LikelyCompleted is the share of the likely jobs that ended and completed,
	// UnlikelyFailed the share of the unlikely ones that ended and failed; null
	// until one has ended. Cancelled jobs do not count either way.
	LikelyCompleted *float64 `json:"likely_completed"`
	UnlikelyFailed  *float64 `json:"unlikely_failed"`
	// Ended is the number of forecasts whose job completed or failed.
	Ended int `json:"ended"`
}

// Accuracy compares the forecasts made in r with how their jobs ended.
func (s *Service) Accuracy(ctx context.Context, r Range) (Accuracy, error) {
	if err := r.check(); err != nil {
		return Accuracy{}, err
	}
	rows, err := s.st.Read().QueryContext(ctx, `SELECT day, class, COALESCE(outcome, ''), COUNT(*) FROM job_forecasts
		WHERE day >= ? AND day <= ? GROUP BY day, class, outcome ORDER BY day`, r.From, r.To)
	if err != nil {
		return Accuracy{}, fmt.Errorf("forecast: accuracy: %w", err)
	}
	defer func() { _ = rows.Close() }()
	a := Accuracy{From: r.From, To: r.To, Confusion: make([]Cell, len(Classes)), Series: []Point{}}
	idx := map[string]int{}
	for i, c := range Classes {
		a.Confusion[i].Class = c
		idx[c] = i
	}
	var cur *Point
	for rows.Next() {
		var day, class, outcome string
		var n int
		if err := rows.Scan(&day, &class, &outcome, &n); err != nil {
			return Accuracy{}, fmt.Errorf("forecast: accuracy: %w", err)
		}
		i, ok := idx[class]
		if !ok {
			continue
		}
		c := &a.Confusion[i]
		switch outcome {
		case OutcomeCompleted:
			c.Completed += n
		case OutcomeFailed:
			c.Failed += n
		case OutcomeCancelled:
			c.Cancelled += n
		default:
			c.Pending += n
		}
		if outcome != OutcomeCompleted && outcome != OutcomeFailed {
			continue
		}
		a.Ended += n
		if cur == nil || cur.Day != day {
			a.Series = append(a.Series, Point{Day: day, Completed: map[string]int{}, Failed: map[string]int{}})
			cur = &a.Series[len(a.Series)-1]
		}
		if outcome == OutcomeCompleted {
			cur.Completed[class] += n
		} else {
			cur.Failed[class] += n
		}
	}
	if err := rows.Err(); err != nil {
		return Accuracy{}, fmt.Errorf("forecast: accuracy: %w", err)
	}
	if l := a.Confusion[idx[Likely]]; l.Completed+l.Failed > 0 {
		v := float64(l.Completed) / float64(l.Completed+l.Failed)
		a.LikelyCompleted = &v
	}
	if u := a.Confusion[idx[Unlikely]]; u.Completed+u.Failed > 0 {
		v := float64(u.Failed) / float64(u.Completed+u.Failed)
		a.UnlikelyFailed = &v
	}
	return a, nil
}
