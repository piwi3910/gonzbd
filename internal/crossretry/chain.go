package crossretry

import (
	"context"
	"database/sql"
	"strings"
)

// LinkCrossProtocol is the code of a link made by the cross-protocol retry. The link carries a code
// and params so the interface words it in the user's language; other ways to retry can add codes.
const LinkCrossProtocol = "cross_protocol"

// maxChain bounds a walk up a chain: a chain is at most a handful of links long (every link is a
// protocol not tried before), so a longer one is damaged data and stops the walk.
const maxChain = 16

// Link ties a job to the other end of a retry: for RetryOf the failed job it replaces, for RetriedAs
// the job that was added in its place.
type Link struct {
	JobID string `json:"job_id"`
	// Name and Kind are the job's own while it exists, what they were when it was deleted.
	Name string `json:"name"`
	Kind string `json:"source_kind"`
	// Deleted says the job is gone; the link still tells what it was.
	Deleted bool           `json:"deleted"`
	Code    string         `json:"code"`
	Params  map[string]any `json:"params"`
}

// Links is the retry links of one job.
type Links struct {
	// Of is the failed job this one replaces; nil for a job that was not added by a retry.
	Of *Link `json:"retry_of"`
	// As are the jobs added in place of this one when it failed.
	As []Link `json:"retried_as"`
}

// linkRow is one cross_retry row with both ends resolved.
type linkRow struct {
	job, newJob      string
	jobName, jobKind string
	newName, newKind string
	jobGone, newGone bool
	title            string
	target           string
}

const linkCols = `SELECT c.job_id, c.new_job_id, COALESCE(j.name, c.job_name), COALESCE(j.kind, c.job_kind), j.id IS NULL,
	COALESCE(n.name, c.new_name), COALESCE(n.kind, c.new_kind), n.id IS NULL, c.title, c.target
	FROM cross_retry c LEFT JOIN jobs j ON j.id = c.job_id LEFT JOIN jobs n ON n.id = c.new_job_id`

func scanLinkRow(rows *sql.Rows) (linkRow, error) {
	var r linkRow
	var nj sql.NullString
	err := rows.Scan(&r.job, &nj, &r.jobName, &r.jobKind, &r.jobGone, &r.newName, &r.newKind, &r.newGone, &r.title, &r.target)
	r.newJob = nj.String
	return r, err
}

func (r linkRow) params() map[string]any {
	p := map[string]any{"from_kind": r.jobKind, "to_kind": r.target}
	if r.newKind != "" {
		p["to_kind"] = r.newKind
	}
	if r.title != "" {
		p["release"] = r.title
	}
	return p
}

// ofLink is the link of the added job to the failed one.
func (r linkRow) ofLink() Link {
	return Link{JobID: r.job, Name: r.jobName, Kind: r.jobKind, Deleted: r.jobGone, Code: LinkCrossProtocol, Params: r.params()}
}

// asLink is the link of the failed job to the added one.
func (r linkRow) asLink() Link {
	return Link{JobID: r.newJob, Name: r.newName, Kind: r.newKind, Deleted: r.newGone, Code: LinkCrossProtocol, Params: r.params()}
}

// LinksFor returns the retry links of the jobs ids in a fixed number of queries. A job without a link
// is absent from the map.
func (a *Attempts) LinksFor(ctx context.Context, ids []string) (map[string]Links, error) {
	out := map[string]Links{}
	for i := 0; i < len(ids); i += 400 {
		chunk := ids[i:min(i+400, len(ids))]
		in := strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",")
		args := make([]any, 0, 2*len(chunk))
		for range 2 {
			for _, id := range chunk {
				args = append(args, id)
			}
		}
		rows, err := a.st.Read().QueryContext(ctx, linkCols+` WHERE c.state = ? AND c.new_job_id IS NOT NULL AND (c.job_id IN (`+in+`) OR c.new_job_id IN (`+in+`)) ORDER BY c.created_at, c.target`,
			append([]any{StateAdded}, args...)...)
		if err != nil {
			return nil, err
		}
		want := map[string]bool{}
		for _, id := range chunk {
			want[id] = true
		}
		for rows.Next() {
			r, err := scanLinkRow(rows)
			if err != nil {
				_ = rows.Close()
				return nil, err
			}
			if want[r.job] {
				l := out[r.job]
				l.As = append(l.As, r.asLink())
				out[r.job] = l
			}
			if want[r.newJob] {
				l := out[r.newJob]
				of := r.ofLink()
				l.Of = &of
				out[r.newJob] = l
			}
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// LinksOf returns the retry links of one job: Of nil and As empty (not nil) when it has none.
func (a *Attempts) LinksOf(ctx context.Context, id string) (Links, error) {
	m, err := a.LinksFor(ctx, []string{id})
	l := m[id]
	if l.As == nil {
		l.As = []Link{}
	}
	return l, err
}

// Ancestors returns the failed jobs the chain of job id came from, nearest first: its parent, the
// parent's parent and so on. A job that was not added by a retry has none. The rows outlive the jobs,
// so a deleted job in the middle does not cut the chain.
func (a *Attempts) Ancestors(ctx context.Context, id string) ([]Link, error) {
	var out []Link
	seen := map[string]bool{id: true}
	for cur := id; len(out) < maxChain; {
		rows, err := a.st.Read().QueryContext(ctx, linkCols+` WHERE c.new_job_id = ? AND c.state = ?`, cur, StateAdded)
		if err != nil {
			return nil, err
		}
		var r linkRow
		found := false
		if rows.Next() {
			if r, err = scanLinkRow(rows); err != nil {
				_ = rows.Close()
				return nil, err
			}
			found = true
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, err
		}
		if !found || seen[r.job] {
			return out, nil
		}
		seen[r.job] = true
		out = append(out, r.ofLink())
		cur = r.job
	}
	return out, nil
}
