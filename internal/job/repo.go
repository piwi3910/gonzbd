package job

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	nzbdoc "github.com/piwi3910/gonzo/internal/nzb"
	"github.com/piwi3910/gonzo/internal/owner"
	"github.com/piwi3910/gonzo/internal/store"
)

// Repo persists jobs in the store.
type Repo struct {
	s   *store.Store
	now func() time.Time

	placement func(context.Context) string     // where new jobs go (GONZBD-157); nil = the bottom
	gate      func(context.Context, Kind) bool // whether a protocol takes new jobs (GONZBD-308); nil = all do

	beforeCommit func() error // test hook: runs inside SubmitBatch's transaction, before commit

	obsMu     sync.RWMutex
	observers []func(Job)
	seedObs   []func(SeedEnd)
}

// OnChange registers f to run after every committed change to a job's
// state, priority or position, with the job as stored after the change. It
// is how live views learn about transitions made by any component. f must
// be cheap and must not call back into the Repo synchronously.
func (r *Repo) OnChange(f func(Job)) {
	r.obsMu.Lock()
	defer r.obsMu.Unlock()
	r.observers = append(r.observers, f)
}

// changed notifies observers about id after a committed change.
func (r *Repo) changed(ctx context.Context, id string) {
	r.obsMu.RLock()
	obs := r.observers
	r.obsMu.RUnlock()
	if len(obs) == 0 {
		return
	}
	j, err := r.Get(context.WithoutCancel(ctx), id)
	if err != nil {
		return
	}
	for _, f := range obs {
		f(j)
	}
}

// NewRepo returns a Repo backed by s.
func NewRepo(s *store.Store) *Repo {
	return &Repo{s: s, now: time.Now}
}

const timeFmt = time.RFC3339Nano

func ts(t time.Time) string { return t.UTC().Format(timeFmt) }

func newID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("job: generate id: %w", err)
	}
	return "nzo_" + hex.EncodeToString(b[:]), nil
}

func compress(b []byte) ([]byte, error) {
	if len(b) == 0 {
		return nil, nil
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(b); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Create durably records a new job in the submitted state. The write is
// committed before Create returns.
func (r *Repo) Create(ctx context.Context, n NewJob) (Job, error) {
	if err := r.admitKinds(ctx, n.Kind); err != nil {
		return Job{}, err
	}
	id, err := newID()
	if err != nil {
		return Job{}, err
	}
	nzb, err := compress(n.NZB)
	if err != nil {
		return Job{}, fmt.Errorf("job: compress nzb: %w", err)
	}
	now := r.now().UTC()
	j := Job{
		ID: id, Name: n.Name, Category: n.Category, Priority: n.Priority,
		State: Submitted, Password: n.Password, Bytes: n.Bytes,
		CreatedAt: now, UpdatedAt: now, OwnerID: owner.From(ctx).ID,
	}
	j.applyIntake(n)
	j.PostDate = nzbdoc.NewestDate(n.NZB)
	mode := r.placementMode(ctx)
	err = r.s.Tx(ctx, func(tx *sql.Tx) error {
		pos, err := placeTx(ctx, tx, mode, j.Priority, j.Bytes, "")
		if err != nil {
			return err
		}
		if err := insertJob(ctx, tx, j, pos, nzb, n.Client, n.Origin); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, '', ?, '', ?)`,
			j.ID, string(j.State), ts(now))
		return err
	})
	if err != nil {
		return Job{}, fmt.Errorf("job: create: %w", err)
	}
	return j, nil
}

// applyIntake copies the intake fields of n onto j.
func (j *Job) applyIntake(n NewJob) {
	j.OutputDir, j.Source, j.NZBHash, j.ViaAPI = n.OutputDir, n.Source, n.NZBHash, n.ViaAPI
	j.Kind = n.Kind.OrNZB()
	j.NotifyOnCompletion = true
	j.PostProcess = DefaultPostProcess
	if n.PostProcess != nil {
		j.PostProcess = *n.PostProcess
	}
}

// insertJob writes the jobs row of j, with the stored (compressed) NZB.
func insertJob(ctx context.Context, tx *sql.Tx, j Job, pos int64, nzb []byte, client, origin string) error {
	if err := checkKind(j.Kind); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO jobs(id, name, category, priority, state, explanation, password, bytes, position,
		                  output_dir, post_process, source, nzb_hash, created_at, updated_at, post_date, via_api, owner_id, kind, reason_code)
		 VALUES (?, ?, ?, ?, ?, '', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		j.ID, j.Name, j.Category, j.Priority, string(j.State), j.Password, j.Bytes, pos,
		j.OutputDir, j.PostProcess, j.Source, j.NZBHash, ts(j.CreatedAt), ts(j.UpdatedAt), j.PostDate, b2i(j.ViaAPI), j.OwnerID, string(j.Kind), string(j.Reason.Code))
	if err != nil {
		return err
	}
	if err := storeNZB(ctx, tx, j.ID, nzb); err != nil {
		return err
	}
	if origin != "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO job_origin(job_id, origin) VALUES (?, ?)`, j.ID, origin); err != nil {
			return err
		}
	}
	if client != "" {
		return recordClientTx(ctx, tx, j.ID, client)
	}
	return nil
}

// storeNZB records the stored (compressed) NZB of a job in job_nzbs, apart from the jobs row so that
// listing jobs does not walk the pages of the blob. An empty blob (a job whose NZB is still being
// fetched) has no row.
func storeNZB(ctx context.Context, tx *sql.Tx, id string, blob []byte) error {
	if len(blob) == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO job_nzbs(job_id, nzb) VALUES (?, ?) ON CONFLICT(job_id) DO UPDATE SET nzb = excluded.nzb`, id, blob)
	return err
}

const jobCols = `id, name, category, priority, state, explanation, password, bytes, output_dir, post_process, source, nzb_hash, created_at, updated_at, direct_unpack, notify_on_completion, post_date, archived_at != '', manual_completed_at != '', via_api, reason_code, reason_params, owner_id, speed_limit, kind`

type scanner interface{ Scan(...any) error }

func scanJob(sc scanner) (Job, error) {
	var j Job
	var state, created, updated string
	var du, notify, arch, manual, api int
	var reasonCode, reasonParams, kind string
	if err := sc.Scan(&j.ID, &j.Name, &j.Category, &j.Priority, &state, &j.Explanation, &j.Password, &j.Bytes, &j.OutputDir, &j.PostProcess, &j.Source, &j.NZBHash, &created, &updated, &du, &notify, &j.PostDate, &arch, &manual, &api, &reasonCode, &reasonParams, &j.OwnerID, &j.SpeedLimit, &kind); err != nil {
		return Job{}, err
	}
	j.NotifyOnCompletion = notify != 0
	j.Kind = Kind(kind)
	j.Reason = Reason{Code: ReasonCode(reasonCode), Params: unmarshalParams(reasonParams)}
	j.Archived, j.MarkedCompleted, j.ViaAPI = arch != 0, manual != 0, api != 0
	if du >= 0 {
		b := du != 0
		j.DirectUnpack = &b
	}
	j.State = State(state)
	var err error
	if j.CreatedAt, err = time.Parse(timeFmt, created); err != nil {
		return Job{}, err
	}
	if j.UpdatedAt, err = time.Parse(timeFmt, updated); err != nil {
		return Job{}, err
	}
	return j, nil
}

// Get returns the job with the given id, or ErrNotFound.
func (r *Repo) Get(ctx context.Context, id string) (Job, error) {
	cond, args := ownerCond(ctx)
	j, err := scanJob(r.s.Read().QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id = ?`+cond, append([]any{id}, args...)...))
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, ErrNotFound
	}
	if err != nil {
		return Job{}, fmt.Errorf("job: get %s: %w", id, err)
	}
	return j, nil
}

// List returns jobs ordered by queue position, then creation time.
func (r *Repo) List(ctx context.Context, f ListFilter) ([]Job, error) {
	f = scopeFilter(ctx, f)
	where, args := f.where()
	q := `SELECT ` + jobCols + ` FROM jobs` + where
	if f.NewestFirst {
		q += ` ORDER BY updated_at DESC, id`
	} else {
		q += ` ORDER BY position, created_at, id`
	}
	if f.Limit > 0 {
		q += ` LIMIT ? OFFSET ?`
		args = append(args, f.Limit, max(f.Offset, 0))
	} else if f.Offset > 0 {
		q += ` LIMIT -1 OFFSET ?`
		args = append(args, f.Offset)
	}
	rows, err := r.s.Read().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("job: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, fmt.Errorf("job: list: %w", err)
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("job: list: %w", err)
	}
	return out, nil
}

// Transition moves a job to state to in one transaction: it validates the
// move, updates the job and appends a timestamped history row.
func (r *Repo) Transition(ctx context.Context, id string, to State, explanation string) error {
	return r.transition(ctx, id, to, explanation, "", Reason{})
}

// Fail moves a job to failed and records the code of the failure with it. Use
// it instead of Transition(Failed) wherever the cause is known.
func (r *Repo) Fail(ctx context.Context, id string, code FailureCode, explanation string) error {
	if !code.Valid() {
		code = CodeFailed
	}
	return r.transition(ctx, id, Failed, explanation, code, Reason{})
}

// FailReason moves a job to failed and records the precise reason with it; the
// coarse failure code follows from the reason.
func (r *Repo) FailReason(ctx context.Context, id string, reason Reason, explanation string) error {
	return r.FailWith(ctx, id, reason.Failure(), reason, explanation)
}

// FailWith is FailReason for a caller that keeps a coarse failure code other
// than the one the reason belongs to.
func (r *Repo) FailWith(ctx context.Context, id string, code FailureCode, reason Reason, explanation string) error {
	if !reason.Code.Valid() {
		reason = Reason{}
	}
	if !code.Valid() {
		code = CodeFailed
	}
	return r.transition(ctx, id, Failed, explanation, code, reason)
}

// TransitionLazy is Transition for a move whose loss on power failure is
// harmless: the commit does not wait for the log to reach the disk (see
// store.TxLazy), and the next ordinary commit makes it durable. Use it only
// for a move that is followed, before anything irreversible, by a commit that
// is not lazy, and whose absence startup reconciliation recovers from the
// job's data: the move into finalizing is one, because the destination is
// recorded with an ordinary commit before the output is renamed into place.
func (r *Repo) TransitionLazy(ctx context.Context, id string, to State, explanation string) error {
	return r.transitionWith(ctx, r.s.TxLazy, id, to, explanation, "", Reason{})
}

func (r *Repo) transition(ctx context.Context, id string, to State, explanation string, code FailureCode, reason Reason) error {
	return r.transitionWith(ctx, r.s.TxGroup, id, to, explanation, code, reason)
}

func (r *Repo) transitionWith(ctx context.Context, tx func(context.Context, func(*sql.Tx) error) error, id string, to State, explanation string, code FailureCode, reason Reason) error {
	if RequiresExplanation(to) && strings.TrimSpace(explanation) == "" {
		return fmt.Errorf("%w: %s", ErrExplanationRequired, to)
	}
	var settled []string
	err := tx(ctx, func(tx *sql.Tx) error {
		settled = nil
		// The move may run on the store's writer (TxGroup): a cancelled statement would roll the
		// whole batch back there.
		return r.transitionTx(context.WithoutCancel(ctx), tx, id, to, explanation, code, reason, &settled)
	})
	if err == nil {
		r.changed(ctx, id)
		for _, b := range settled {
			r.changed(ctx, b)
		}
	}
	return err
}

// transitionTx is Transition inside the caller's transaction. A job that
// fails or completes settles its duplicate backups (GONZBD-181); settled, when
// not nil, receives the ids of the backups it changed so the caller can tell
// the observers after the commit.
func (r *Repo) transitionTx(ctx context.Context, tx *sql.Tx, id string, to State, explanation string, code FailureCode, reason Reason, settled *[]string) error {
	if err := visibleIn(ctx, tx, id); err != nil {
		return err
	}
	var cur string
	err := tx.QueryRowContext(ctx, `SELECT state FROM jobs WHERE id = ?`, id).Scan(&cur)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	from := State(cur)
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, from, to)
	}
	if err := releaseHoldTx(ctx, tx, id, from); err != nil {
		return err
	}
	if to == Failed && code == "" {
		// A caller that names no code still gets one, so a failed job can
		// always be filtered; the stages pass theirs through Fail.
		code = FailureCode(classifyFailure(stageOf(from), explanation))
	}
	switch {
	case to == Failed && reason.Zero():
		reason = DefaultReason(stageOf(from), code, explanation)
	case to == Cancelled:
		reason = Reason{Code: ReasonCancelled}
	case to != Failed:
		reason = Reason{}
	}
	now := ts(r.now())
	if _, err := tx.ExecContext(ctx,
		`UPDATE jobs SET state = ?, explanation = ?, updated_at = ?, failure_code = ?, archived_at = '', manual_completed_at = '',
		   reason_code = ?, reason_params = ?,
		   paused_until = CASE WHEN ? = 'paused' THEN paused_until ELSE '' END WHERE id = ?`,
		string(to), explanation, now, string(code), string(reason.Code), reason.marshalParams(), string(to), id); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, ?, ?, ?, ?)`,
		id, string(from), string(to), explanation, now)
	if err != nil {
		return err
	}
	ids, err := r.settleBackupsTx(ctx, tx, id, to)
	if settled != nil {
		*settled = append(*settled, ids...)
	}
	return err
}

// History returns the job's transitions oldest first. The first entry is the
// creation (From is empty). It returns ErrNotFound for an unknown job.
func (r *Repo) History(ctx context.Context, id string) ([]Transition, error) {
	if _, err := r.Get(ctx, id); err != nil {
		return nil, err
	}
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT from_state, to_state, explanation, at FROM job_history WHERE job_id = ? ORDER BY seq`, id)
	if err != nil {
		return nil, fmt.Errorf("job: history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Transition
	for rows.Next() {
		var t Transition
		var from, to, at string
		if err := rows.Scan(&from, &to, &t.Explanation, &at); err != nil {
			return nil, fmt.Errorf("job: history: %w", err)
		}
		t.From, t.To = State(from), State(to)
		if t.At, err = time.Parse(timeFmt, at); err != nil {
			return nil, fmt.Errorf("job: history: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("job: history: %w", err)
	}
	return out, nil
}

// batchSize bounds the bound parameters of one IN query.
const batchSize = 500

// HistoryBatch returns the transitions of every listed job, oldest first,
// keyed by job id. Unknown ids are absent from the result. It replaces one
// History call per job with one query per batchSize jobs.
func (r *Repo) HistoryBatch(ctx context.Context, ids []string) (map[string][]Transition, error) {
	out := make(map[string][]Transition, len(ids))
	ids, err := r.visibleAll(ctx, ids)
	if err != nil {
		return nil, err
	}
	for start := 0; start < len(ids); start += batchSize {
		chunk := ids[start:min(start+batchSize, len(ids))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		rows, err := r.s.Read().QueryContext(ctx,
			`SELECT job_id, from_state, to_state, explanation, at FROM job_history WHERE job_id IN (?`+
				strings.Repeat(",?", len(chunk)-1)+`) ORDER BY job_id, seq`, args...)
		if err != nil {
			return nil, fmt.Errorf("job: history batch: %w", err)
		}
		err = func() error {
			defer func() { _ = rows.Close() }()
			for rows.Next() {
				var t Transition
				var id, from, to, at string
				if err := rows.Scan(&id, &from, &to, &t.Explanation, &at); err != nil {
					return err
				}
				t.From, t.To = State(from), State(to)
				var perr error
				if t.At, perr = time.Parse(timeFmt, at); perr != nil {
					return perr
				}
				out[id] = append(out[id], t)
			}
			return rows.Err()
		}()
		if err != nil {
			return nil, fmt.Errorf("job: history batch: %w", err)
		}
	}
	return out, nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
