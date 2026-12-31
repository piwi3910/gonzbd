package forecast

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/store"
)

// RetentionMonths is how long a forecast and its outcome are kept: as long as
// the other statistics.
const RetentionMonths = 13

// Outcomes of a job a forecast is compared with.
const (
	OutcomeCompleted = "completed"
	OutcomeFailed    = "failed"
	OutcomeCancelled = "cancelled"
)

// Record is a forecast as stored with its job.
type Record struct {
	JobID string `json:"job_id"`
	Forecast
	// Outcome is how the job ended; empty while it has not.
	Outcome    string     `json:"outcome"`
	FinishedAt *time.Time `json:"finished_at"`
}

// Service stores the forecast of each job and compares it with the outcome.
type Service struct {
	st  *store.Store
	now func() time.Time
	log *slog.Logger
	// ended carries the jobs that reached a terminal state from the job
	// repository's observer to Run, so the observer does no I/O.
	ended chan job.Job
}

// New returns a Service. now defaults to time.Now.
func New(st *store.Store, now func() time.Time, log *slog.Logger) *Service {
	if now == nil {
		now = time.Now
	}
	if log == nil {
		log = slog.Default()
	}
	return &Service{st: st, now: now, log: log, ended: make(chan job.Job, 512)}
}

type detail struct {
	Sampled      int      `json:"sampled"`
	MissingShare *float64 `json:"missing_share"`
	Par2Coverage float64  `json:"par2_coverage"`
	Par2Unknown  bool     `json:"par2_unknown,omitempty"`
	AgeDays      *int     `json:"age_days"`
	AgeRate      *float64 `json:"age_rate"`
}

func (s *Service) day(t time.Time) string { return t.In(s.now().Location()).Format(time.DateOnly) }

// Save records f with the job, replacing an earlier forecast of the same job
// and keeping its outcome. It is called from a background goroutine, never on
// the path that adds the job.
func (s *Service) Save(ctx context.Context, jobID string, f Forecast) error {
	rs, err := json.Marshal(f.Reasons)
	if err != nil {
		return err
	}
	d, err := json.Marshal(detail{Sampled: f.Sampled, MissingShare: f.MissingShare, Par2Coverage: f.Par2Coverage, Par2Unknown: f.Par2Unknown, AgeDays: f.AgeDays, AgeRate: f.AgeRate})
	if err != nil {
		return err
	}
	err = s.st.TxGroup(ctx, func(tx *sql.Tx) error {
		ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
		_, err := tx.ExecContext(ctx, `INSERT INTO job_forecasts(job_id, class, reasons, detail, created_at, day) VALUES (?,?,?,?,?,?)
			ON CONFLICT(job_id) DO UPDATE SET class = excluded.class, reasons = excluded.reasons, detail = excluded.detail,
				created_at = excluded.created_at, day = excluded.day`,
			jobID, f.Class, string(rs), string(d), f.CreatedAt.UTC().Format(time.RFC3339), s.day(f.CreatedAt))
		return err
	})
	if err != nil {
		return fmt.Errorf("forecast: save: %w", err)
	}
	// The job may have ended while the forecast was made.
	return s.settle(ctx, jobID)
}

// ErrNone is returned by Get for a job without a forecast.
var ErrNone = errors.New("forecast: none recorded")

// Get returns the forecast of a job, or ErrNone.
func (s *Service) Get(ctx context.Context, jobID string) (Record, error) {
	var (
		r         Record
		reasons   string
		det       string
		created   string
		outcome   sql.NullString
		finished  sql.NullString
		classText string
	)
	err := s.st.Read().QueryRowContext(ctx, `SELECT class, reasons, detail, created_at, outcome, finished_at FROM job_forecasts WHERE job_id = ?`, jobID).
		Scan(&classText, &reasons, &det, &created, &outcome, &finished)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNone
	}
	if err != nil {
		return Record{}, fmt.Errorf("forecast: get: %w", err)
	}
	r.JobID, r.Class, r.Reasons = jobID, classText, []Reason{}
	if err := json.Unmarshal([]byte(reasons), &r.Reasons); err != nil {
		return Record{}, fmt.Errorf("forecast: get: %w", err)
	}
	var d detail
	if err := json.Unmarshal([]byte(det), &d); err != nil {
		return Record{}, fmt.Errorf("forecast: get: %w", err)
	}
	r.Sampled, r.MissingShare, r.Par2Coverage, r.Par2Unknown, r.AgeDays, r.AgeRate = d.Sampled, d.MissingShare, d.Par2Coverage, d.Par2Unknown, d.AgeDays, d.AgeRate
	r.CreatedAt, _ = time.Parse(time.RFC3339, created)
	r.Outcome = outcome.String
	if finished.Valid {
		if t, err := time.Parse(time.RFC3339, finished.String); err == nil {
			r.FinishedAt = &t
		}
	}
	return r, nil
}

// Observe is job.Repo.OnChange: it queues a job that reached completed, failed
// or cancelled for Run. It does no I/O and never blocks; a job dropped while
// the queue is full is picked up by the next reconcile.
func (s *Service) Observe(j job.Job) {
	if j.MarkedCompleted {
		return // marked by hand: the job did not finish downloading
	}
	switch j.State {
	case job.Completed, job.Failed, job.Cancelled:
	default:
		return
	}
	select {
	case s.ended <- j:
	default:
	}
}

func outcomeOf(st job.State) string {
	switch st {
	case job.Completed:
		return OutcomeCompleted
	case job.Failed:
		return OutcomeFailed
	case job.Cancelled:
		return OutcomeCancelled
	}
	return ""
}

// setOutcome queues the outcome of a finished job on the store's batching writer and does not
// wait for it: nobody is told the outcome is saved, and Reconcile gives a forecast the outcome
// of its ended job at the next start if a crash lost the row.
func (s *Service) setOutcome(ctx context.Context, jobID, outcome string, at time.Time) error {
	return s.st.TxAsync(ctx, func(tx *sql.Tx) error {
		ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
		_, err := tx.ExecContext(ctx, `UPDATE job_forecasts SET outcome = ?, finished_at = ? WHERE job_id = ?`,
			outcome, at.UTC().Format(time.RFC3339), jobID)
		if err != nil {
			s.log.Warn("forecast: recording the outcome failed", "job", jobID, "err", err)
		}
		return err
	})
}

// settle copies the outcome of a job that has already ended onto its forecast.
func (s *Service) settle(ctx context.Context, jobID string) error {
	var state string
	var at string
	err := s.st.Read().QueryRowContext(ctx, `SELECT state, updated_at FROM jobs WHERE id = ? AND manual_completed_at = ''`, jobID).Scan(&state, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("forecast: settle: %w", err)
	}
	out := outcomeOf(job.State(state))
	if out == "" {
		return nil
	}
	t, _ := time.Parse(time.RFC3339Nano, at)
	return s.setOutcome(ctx, jobID, out, t)
}

// Reconcile gives every forecast whose job has ended since the forecast was
// made its outcome. Run does it at start, to catch what a restart or a full
// queue missed.
func (s *Service) Reconcile(ctx context.Context) error {
	err := s.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_forecasts SET
				outcome = (SELECT j.state FROM jobs j WHERE j.id = job_forecasts.job_id),
				finished_at = (SELECT j.updated_at FROM jobs j WHERE j.id = job_forecasts.job_id)
			WHERE EXISTS (SELECT 1 FROM jobs j WHERE j.id = job_forecasts.job_id AND j.manual_completed_at = ''
					AND j.state IN ('completed','failed','cancelled')
					AND (job_forecasts.outcome IS NULL OR job_forecasts.outcome <> j.state))`)
		return err
	})
	if err != nil {
		return fmt.Errorf("forecast: reconcile: %w", err)
	}
	return nil
}

// Prune deletes forecasts older than RetentionMonths.
func (s *Service) Prune(ctx context.Context) error {
	cutoff := s.now().AddDate(0, -RetentionMonths, 0).Format(time.DateOnly)
	return s.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM job_forecasts WHERE day < ?`, cutoff)
		return err
	})
}

// Run reconciles at start and then writes the outcome of each job that ends
// until ctx is done.
func (s *Service) Run(ctx context.Context) error {
	if err := s.Reconcile(ctx); err != nil {
		s.log.Warn("forecast: reconcile failed", "err", err)
	}
	if err := s.Prune(ctx); err != nil {
		s.log.Warn("forecast: prune failed", "err", err)
	}
	daily := time.NewTicker(24 * time.Hour)
	defer daily.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case j := <-s.ended:
			if err := s.setOutcome(ctx, j.ID, outcomeOf(j.State), j.UpdatedAt); err != nil && ctx.Err() == nil {
				s.log.Warn("forecast: recording the outcome failed", "job", j.ID, "err", err)
			}
		case <-daily.C:
			if err := s.Prune(ctx); err != nil && ctx.Err() == nil {
				s.log.Warn("forecast: prune failed", "err", err)
			}
		}
	}
}
