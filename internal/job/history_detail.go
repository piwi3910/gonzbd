package job

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"math/bits"
	"slices"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/owner"
)

// ServerMissing is how many of a job's articles one server reported missing.
type ServerMissing struct {
	Server  string
	Missing int
	Total   int
}

// Failure says where and why a failed job stopped.
type Failure struct {
	Stage  string // fetch, download, verify, repair, extract or publish
	Reason string // the explanation recorded with the failure
	// Reason is the precise reason (GONZBD-206): a stable code, its parameters and
	// the English text.
	Precise Reason
	Code    string // a stable machine code: the one the failing stage recorded, else a guess from the message (classifyFailure)
	// ShortBlocks is how many PAR2 blocks are still missing after counting
	// every recovery block the NZB offers; 0 when repair could cover it.
	ShortBlocks     int
	MissingByServer []ServerMissing
}

// HistoryDetail is what the history lists beyond the job row itself.
type HistoryDetail struct {
	// Repaired is set for a completed job that went through PAR2 repair.
	Repaired           bool
	DownloadSeconds    int64
	PostprocessSeconds int64
	OutputPath         string
	Failure            *Failure // failed jobs only
	// ReportedTo is the SABnzbd-API client that added the job ("" = unknown).
	ReportedTo string
	// DownloadedBytes is how much of the job's data had arrived. For a failed
	// job: each file's size scaled by the share of its segments recorded as
	// written when it stopped. For any other job: what its servers delivered
	// in total (job_servers), 0 when that was never recorded.
	DownloadedBytes int64
	// Servers is how many servers delivered bytes of the job (GONZBD-310); 0 when that was never recorded.
	Servers int
	// Route is the route a torrent took and why (GONZBD-293); nil for a job that went through no
	// route decision.
	Route *Route
	// NotImported says the job's output folder is still in place after the
	// configured time and no app took it (GONZBD-261).
	NotImported bool
	// Uploaded and Ratio are what a torrent that finished seeding uploaded and its ratio (GONZBD-323);
	// nil for every other job and for a seed whose end was not recorded with them.
	Uploaded *int64
	Ratio    *float64
}

// Durations returns the seconds a job spent downloading and in the stages
// after it, from its recorded transitions.
func Durations(hs []Transition) (download, post int64) {
	for i, h := range hs {
		if i+1 >= len(hs) {
			break
		}
		d := int64(hs[i+1].At.Sub(h.At).Seconds())
		switch h.To {
		case Downloading:
			download += d
		case Verifying, Repairing, Extracting, Finalizing:
			post += d
		}
	}
	return download, post
}

// stageOf names the stage a failed job was in from the state it left.
func stageOf(from State) string {
	switch from {
	case Submitted, FetchingNZB, Queued:
		return "fetch"
	case Downloading:
		return "download"
	case Verifying:
		return "verify"
	case Repairing:
		return "repair"
	case Extracting:
		return "extract"
	case Finalizing:
		return "publish"
	}
	return string(from)
}

// classifyFailure maps a failure to a stable code a client can switch on.
func classifyFailure(stage, reason string) string {
	r := strings.ToLower(reason)
	switch {
	case strings.Contains(r, "interrupted"):
		return "interrupted"
	case strings.Contains(r, "password"):
		return "password_required"
	case strings.Contains(r, "space") || strings.Contains(r, "disk full"):
		return "no_space"
	case strings.Contains(r, "missing on all servers") || strings.Contains(r, "articles missing"):
		return "articles_missing"
	case stage == "repair" || strings.Contains(r, "repair") || strings.Contains(r, "par2"):
		return "repair_insufficient"
	case stage == "fetch":
		return "fetch_failed"
	case stage == "extract":
		return "extract_failed"
	case stage == "publish":
		return "publish_failed"
	}
	return "failed"
}

// inChunks runs f for ids in batches that stay below SQLite's variable limit.
func inChunks(ids []string, f func(marks string, args []any) error) error {
	for start := 0; start < len(ids); start += batchSize {
		chunk := ids[start:min(start+batchSize, len(ids))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		if err := f(`?`+strings.Repeat(",?", len(chunk)-1), args); err != nil {
			return err
		}
	}
	return nil
}

// HistoryDetails returns the extra history fields of the listed jobs, keyed by
// id: one query per table per batch of ids, never one per job. states maps
// each id to its state (failure details only apply to failed jobs).
func (r *Repo) HistoryDetails(ctx context.Context, states map[string]State) (map[string]HistoryDetail, error) {
	ids := make([]string, 0, len(states))
	var failed, others []string
	all := make([]string, 0, len(states))
	for id := range states {
		all = append(all, id)
	}
	own, err := r.visibleAll(ctx, all)
	if err != nil {
		return nil, err
	}
	if len(own) != len(all) {
		kept := make(map[string]State, len(own))
		for _, id := range own {
			kept[id] = states[id]
		}
		states = kept
	}
	for id, s := range states {
		ids = append(ids, id)
		if s == Failed {
			failed = append(failed, id)
		} else {
			others = append(others, id)
		}
	}
	slices.Sort(ids)
	slices.Sort(failed)
	slices.Sort(others)
	trans, err := r.HistoryBatch(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]HistoryDetail, len(ids))
	for _, id := range ids {
		hs := trans[id]
		d := HistoryDetail{}
		d.DownloadSeconds, d.PostprocessSeconds = Durations(hs)
		for _, h := range hs {
			if h.To == Repairing {
				d.Repaired = states[id] == Completed
			}
		}
		if states[id] == Failed {
			f := &Failure{}
			for i := len(hs) - 1; i >= 0; i-- {
				if hs[i].To == Failed {
					f.Stage, f.Reason = stageOf(hs[i].From), hs[i].Explanation
					break
				}
			}
			f.Code = classifyFailure(f.Stage, f.Reason)
			d.Failure = f
		}
		out[id] = d
	}
	db := r.s.Read()
	run := func(ids []string, q string, scan func(rows *sql.Rows) error) error {
		return inChunks(ids, func(marks string, args []any) error {
			rows, err := db.QueryContext(ctx, strings.Replace(q, "?#", marks, 1), args...)
			if err != nil {
				return err
			}
			defer func() { _ = rows.Close() }()
			for rows.Next() {
				if err := scan(rows); err != nil {
					return err
				}
			}
			return rows.Err()
		})
	}
	err = run(ids, `SELECT id, output_path, failure_code, reason_code, reason_params, uploaded_bytes, ratio FROM jobs WHERE id IN (?#)`, func(rows *sql.Rows) error {
		var id, p, code, rc, rp string
		var up sql.NullInt64
		var ratio sql.NullFloat64
		if err := rows.Scan(&id, &p, &code, &rc, &rp, &up, &ratio); err != nil {
			return err
		}
		d := out[id]
		d.OutputPath = p
		if up.Valid {
			d.Uploaded = &up.Int64
		}
		if ratio.Valid {
			d.Ratio = &ratio.Float64
		}
		if d.Failure != nil && code != "" {
			// Recorded by the stage; jobs without one keep the guess made
			// from their message.
			d.Failure.Code = code
		}
		if d.Failure != nil {
			d.Failure.Precise = Reason{Code: ReasonCode(rc), Params: unmarshalParams(rp)}
			if rc == "" {
				// A failure recorded before reasons existed: the default of its code.
				d.Failure.Precise = DefaultReason(d.Failure.Stage, FailureCode(d.Failure.Code), "")
			}
		}
		out[id] = d
		return nil
	})
	if err == nil {
		err = run(ids, `SELECT job_id, client FROM job_client WHERE job_id IN (?#)`, func(rows *sql.Rows) error {
			var id, c string
			if err := rows.Scan(&id, &c); err != nil {
				return err
			}
			d := out[id]
			d.ReportedTo = c
			out[id] = d
			return nil
		})
	}
	if err == nil {
		err = run(ids, `SELECT job_id, route, cache, reason_code, reason, service, rule_id, rule_name FROM job_route WHERE job_id IN (?#)`, func(rows *sql.Rows) error {
			var id string
			var v Route
			if err := rows.Scan(&id, &v.Route, &v.Cache, &v.Code, &v.Reason, &v.Service, &v.RuleID, &v.RuleName); err != nil {
				return err
			}
			d := out[id]
			d.Route = &v
			out[id] = d
			return nil
		})
	}
	if err == nil && len(failed) > 0 {
		err = run(failed, `SELECT job_id, size, total_segments, bitmap FROM download_files WHERE job_id IN (?#)`, func(rows *sql.Rows) error {
			var id string
			var size int64
			var total int
			var bitmap []byte
			if err := rows.Scan(&id, &size, &total, &bitmap); err != nil {
				return err
			}
			if total <= 0 {
				return nil
			}
			set := 0
			for _, b := range bitmap {
				set += bits.OnesCount8(b)
			}
			d := out[id]
			d.DownloadedBytes += size * int64(min(set, total)) / int64(total)
			out[id] = d
			return nil
		})
	}
	if err == nil && len(others) > 0 {
		err = run(others, `SELECT job_id FROM job_unimported WHERE state = 'unimported' AND job_id IN (?#)`, func(rows *sql.Rows) error {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			d := out[id]
			d.NotImported = true
			out[id] = d
			return nil
		})
	}
	if err == nil && len(others) > 0 {
		err = run(others, `SELECT job_id, SUM(bytes), SUM(bytes > 0) FROM job_servers WHERE job_id IN (?#) GROUP BY job_id`, func(rows *sql.Rows) error {
			var id string
			var n int64
			var servers int
			if err := rows.Scan(&id, &n, &servers); err != nil {
				return err
			}
			d := out[id]
			d.DownloadedBytes, d.Servers = n, servers
			out[id] = d
			return nil
		})
	}
	if err == nil && len(failed) > 0 {
		err = run(failed, `SELECT job_id, bad_blocks, recovery_available FROM job_par2 WHERE job_id IN (?#)`, func(rows *sql.Rows) error {
			var id string
			var bad, rec int
			if err := rows.Scan(&id, &bad, &rec); err != nil {
				return err
			}
			if d := out[id]; d.Failure != nil {
				d.Failure.ShortBlocks = max(0, bad-rec)
			}
			return nil
		})
	}
	if err == nil && len(failed) > 0 {
		err = run(failed, `SELECT job_id, server_name, missing, total FROM job_missing WHERE job_id IN (?#) ORDER BY job_id, missing DESC, server_name`, func(rows *sql.Rows) error {
			var id string
			var m ServerMissing
			if err := rows.Scan(&id, &m.Server, &m.Missing, &m.Total); err != nil {
				return err
			}
			if d := out[id]; d.Failure != nil {
				d.Failure.MissingByServer = append(d.Failure.MissingByServer, m)
			}
			return nil
		})
	}
	if err != nil {
		return nil, fmt.Errorf("job: history details: %w", err)
	}
	return out, nil
}

// RecordMissing stores, per server, how many of the job's total articles it
// reported missing. Servers are named from the servers table. Only the main
// process calls it. A job with no missing articles stores nothing.
//
// The commit is lazy (store.TxLazy): the engine calls it between the last
// article and the final flush, where a log fsync would delay the flush. A lost
// row costs the per-server counts of one job's failure report; the next
// ordinary commit makes it durable.
func (r *Repo) RecordMissing(ctx context.Context, jobID string, total int, byServer map[string]int) error {
	if len(byServer) == 0 {
		return nil
	}
	return r.s.TxLazy(ctx, func(tx *sql.Tx) error {
		for sid, n := range byServer {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO job_missing(job_id, server_id, server_name, missing, total)
				 SELECT ?, ?, COALESCE((SELECT name FROM servers WHERE id = ?), ?), ?, ?
				 WHERE EXISTS (SELECT 1 FROM jobs WHERE id = ?)
				 ON CONFLICT(job_id, server_id) DO UPDATE SET missing = excluded.missing, total = excluded.total`,
				jobID, sid, sid, sid, n, total, jobID); err != nil {
				return err
			}
		}
		return nil
	})
}

// RecordClient notes which client added the jobs. An empty client is ignored.
func (r *Repo) RecordClient(ctx context.Context, jobIDs []string, client string) error {
	if client == "" || len(jobIDs) == 0 {
		return nil
	}
	return r.s.Tx(ctx, func(tx *sql.Tx) error {
		for _, id := range jobIDs {
			if err := recordClientTx(ctx, tx, id, client); err != nil {
				return err
			}
		}
		return nil
	})
}

// recordClientTx notes the client of a job inside a transaction.
func recordClientTx(ctx context.Context, tx *sql.Tx, id, client string) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO job_client(job_id, client) SELECT ?, ? WHERE EXISTS (SELECT 1 FROM jobs WHERE id = ?)
		 ON CONFLICT(job_id) DO UPDATE SET client = excluded.client`, id, client, id)
	return err
}

// HistoryVersion fingerprints the job set: every transition appends a
// job_history row and deleting a job lowers the job count, so the pair
// changes whenever a history listing or summary could. It is the same
// fingerprint as sabapi.StoreHistory.Version.
func (r *Repo) HistoryVersion(ctx context.Context) (string, error) {
	var seq, n, silent, silentSum, arch int64
	err := r.s.Read().QueryRowContext(ctx,
		`SELECT COALESCE((SELECT MAX(seq) FROM job_history), 0), (SELECT COUNT(*) FROM jobs),
		        (SELECT COUNT(*) FROM jobs WHERE notify_on_completion = 0), (SELECT COALESCE(SUM(rowid), 0) FROM jobs WHERE notify_on_completion = 0),
		        (SELECT COALESCE(SUM(rowid), 0) FROM jobs WHERE archived_at != '')`).Scan(&seq, &n, &silent, &silentSum, &arch)
	if err != nil {
		return "", fmt.Errorf("job: history version: %w", err)
	}
	v := fmt.Sprintf("%d/%d/%d/%d/%d", seq, n, silent, silentSum, arch)
	if id, scoped := owner.Scope(ctx); scoped {
		// A scoped caller must not learn the counts of other owners' jobs from the
		// fingerprint, and a cache keyed by it must not hand one owner another's page.
		sum := sha256.Sum256([]byte(v))
		return fmt.Sprintf("%x/o%d", sum[:6], id), nil
	}
	return v, nil
}

// HistoryTarget is one history row a bulk delete would remove.
type HistoryTarget struct {
	ID         string
	State      State
	OutputPath string
	// OutputFiles is set when the output went into a folder shared with other jobs (sorting,
	// GONZBD-191): the paths below OutputPath that this job placed, and the only files its
	// deletion may remove.
	OutputFiles []string
}

// HistoryTargets lists the terminal jobs f selects (every match, ignoring
// Limit and Offset) or, when ids is non-empty, those of ids that are terminal.
func (r *Repo) HistoryTargets(ctx context.Context, f HistoryFilter, ids []string) ([]HistoryTarget, error) {
	f.ListFilter = scopeFilter(ctx, f.ListFilter)
	var out []HistoryTarget
	scan := func(rows *sql.Rows) error {
		for rows.Next() {
			var t HistoryTarget
			var s, files string
			if err := rows.Scan(&t.ID, &s, &t.OutputPath, &files); err != nil {
				return err
			}
			t.OutputFiles = OutputFilesOf(files)
			t.State = State(s)
			out = append(out, t)
		}
		return rows.Err()
	}
	if len(ids) > 0 {
		cond, cargs := ownerCond(ctx)
		err := inChunks(ids, func(marks string, args []any) error {
			rows, err := r.s.Read().QueryContext(ctx,
				`SELECT id, state, output_path, output_files FROM jobs WHERE state IN ('completed','failed','cancelled') AND id IN (`+marks+`)`+cond, append(args, cargs...)...)
			if err != nil {
				return err
			}
			defer func() { _ = rows.Close() }()
			return scan(rows)
		})
		if err != nil {
			return nil, fmt.Errorf("job: history targets: %w", err)
		}
		return out, nil
	}
	f.Limit, f.Offset = 0, 0
	where, args := f.where()
	rows, err := r.s.Read().QueryContext(ctx, `SELECT id, state, output_path, output_files FROM jobs`+where+` ORDER BY updated_at DESC, id`, args...)
	if err != nil {
		return nil, fmt.Errorf("job: history targets: %w", err)
	}
	defer func() { _ = rows.Close() }()
	if err := scan(rows); err != nil {
		return nil, fmt.Errorf("job: history targets: %w", err)
	}
	return out, nil
}

// DeleteHistory removes the listed terminal jobs with everything that hangs
// off them (cascade). Jobs that are not terminal are left alone. It only
// touches the database; files are the caller's business. It returns how many
// rows went.
func (r *Repo) DeleteHistory(ctx context.Context, ids []string) (int, error) {
	n := 0
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		cond, cargs := ownerCond(ctx)
		return inChunks(ids, func(marks string, args []any) error {
			//nolint:gosec // only ? placeholders are concatenated; values are bound
			res, err := tx.ExecContext(ctx, `DELETE FROM jobs WHERE state IN ('completed','failed','cancelled') AND id IN (`+marks+`)`+cond, append(args, cargs...)...)
			if err != nil {
				return err
			}
			c, err := res.RowsAffected()
			n += int(c)
			return err
		})
	})
	if err != nil {
		return 0, fmt.Errorf("job: delete history: %w", err)
	}
	return n, nil
}

// HistorySummary is the roll-up behind the history screen's summary strip.
type HistorySummary struct {
	Completed, Failed, Cancelled int
	// Repaired counts the completed jobs that needed PAR2 repair.
	Repaired int
	// SuccessRate is completed / (completed + failed) in percent; 0 when
	// neither happened. Cancelled jobs are not an outcome of the download.
	SuccessRate float64
	// Median seconds of the completed jobs, from the start of the download to
	// done, and the same split into download and post-processing.
	MedianDoneSeconds, MedianDownloadSeconds, MedianPostprocessSeconds int64
	BytesDelivered                                                     int64
	Daily                                                              []DailyCount
}

// DailyCount is how many jobs finished on one UTC day.
type DailyCount struct {
	Day               string
	Completed, Failed int
}

const maxDailyBuckets = 90

// Summary rolls up the terminal jobs f selects (States, Limit, Offset, Sort
// and Repaired are ignored). Everything is aggregated in SQL except the
// medians, which read one pair of timestamps per completed job.
func (r *Repo) Summary(ctx context.Context, f HistoryFilter) (HistorySummary, error) {
	f.ListFilter = scopeFilter(ctx, f.ListFilter)
	f.States, f.Limit, f.Offset, f.Repaired = nil, 0, 0, false
	where, args := f.where()
	var s HistorySummary
	db := r.s.Read()
	//nolint:gosec // where holds only fixed fragments with ? placeholders; values are bound
	rows, err := db.QueryContext(ctx, `SELECT state, COUNT(*), COALESCE(SUM(bytes), 0) FROM jobs`+where+` GROUP BY state`, args...)
	if err != nil {
		return s, fmt.Errorf("job: summary: %w", err)
	}
	for rows.Next() {
		var st string
		var n int
		var b int64
		if err := rows.Scan(&st, &n, &b); err != nil {
			_ = rows.Close()
			return s, fmt.Errorf("job: summary: %w", err)
		}
		switch State(st) {
		case Completed:
			s.Completed, s.BytesDelivered = n, b
		case Failed:
			s.Failed = n
		case Cancelled:
			s.Cancelled = n
		}
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return s, fmt.Errorf("job: summary: %w", err)
	}
	if s.Completed+s.Failed > 0 {
		s.SuccessRate = float64(s.Completed) / float64(s.Completed+s.Failed) * 100
	}
	if err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM jobs`+where+` AND state = 'completed' AND id IN (SELECT job_id FROM job_history WHERE to_state = 'repairing')`,
		args...).Scan(&s.Repaired); err != nil {
		return s, fmt.Errorf("job: summary: %w", err)
	}

	// Median durations: first downloading transition, first later stage, finish.
	//nolint:gosec // see above
	drows, err := db.QueryContext(ctx,
		`SELECT updated_at,
		        (SELECT MIN(at) FROM job_history h WHERE h.job_id = jobs.id AND h.to_state = 'downloading'),
		        (SELECT MIN(at) FROM job_history h WHERE h.job_id = jobs.id AND h.to_state IN ('verifying','repairing','extracting','finalizing'))
		 FROM jobs`+where+` AND state = 'completed'`, args...)
	if err != nil {
		return s, fmt.Errorf("job: summary: %w", err)
	}
	var done, dl, post []int64
	for drows.Next() {
		var fin string
		var start, mid sql.NullString
		if err := drows.Scan(&fin, &start, &mid); err != nil {
			_ = drows.Close()
			return s, fmt.Errorf("job: summary: %w", err)
		}
		ft, e1 := time.Parse(timeFmt, fin)
		st, e2 := time.Parse(timeFmt, start.String)
		if !start.Valid || e1 != nil || e2 != nil {
			continue
		}
		done = append(done, int64(ft.Sub(st).Seconds()))
		if mt, err := time.Parse(timeFmt, mid.String); mid.Valid && err == nil {
			dl = append(dl, int64(mt.Sub(st).Seconds()))
			post = append(post, int64(ft.Sub(mt).Seconds()))
		} else {
			dl = append(dl, int64(ft.Sub(st).Seconds()))
			post = append(post, 0)
		}
	}
	err = drows.Err()
	_ = drows.Close()
	if err != nil {
		return s, fmt.Errorf("job: summary: %w", err)
	}
	s.MedianDoneSeconds, s.MedianDownloadSeconds, s.MedianPostprocessSeconds = median(done), median(dl), median(post)

	// Per-day counts; the newest days are kept when the range is long.
	//nolint:gosec // see above
	brows, err := db.QueryContext(ctx,
		`SELECT substr(updated_at, 1, 10) AS day, SUM(state = 'completed'), SUM(state = 'failed') FROM jobs`+where+
			` AND state IN ('completed','failed') GROUP BY day ORDER BY day DESC LIMIT ?`, append(slices.Clone(args), maxDailyBuckets)...)
	if err != nil {
		return s, fmt.Errorf("job: summary: %w", err)
	}
	defer func() { _ = brows.Close() }()
	for brows.Next() {
		var d DailyCount
		if err := brows.Scan(&d.Day, &d.Completed, &d.Failed); err != nil {
			return s, fmt.Errorf("job: summary: %w", err)
		}
		s.Daily = append(s.Daily, d)
	}
	if err := brows.Err(); err != nil {
		return s, fmt.Errorf("job: summary: %w", err)
	}
	slices.Reverse(s.Daily)
	return s, nil
}

func median(v []int64) int64 {
	if len(v) == 0 {
		return 0
	}
	slices.Sort(v)
	n := len(v)
	if n%2 == 1 {
		return v[n/2]
	}
	return (v[n/2-1] + v[n/2]) / 2
}
