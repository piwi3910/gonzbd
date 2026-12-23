package qbitapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Store reads what the qBittorrent API needs beside the job: the torrent's info hash and files, its
// seeding record, the published output and the tags.
type Store struct{ St *store.Store }

// Row is one torrent job as the API lists it, beside the job itself.
type Row struct {
	JobID    string
	InfoHash string
	// NoMeta is a magnet link whose metadata has not arrived yet: it has no file list.
	NoMeta     bool
	OutputPath string
	// Seed is the seeding record, nil for a job that never seeded.
	Seed *job.Seed
	Tags []string
}

// Rows returns the torrent jobs that are not archived and not cancelled, the ones the actor of ctx
// may see, keyed by job id.
func (s Store) Rows(ctx context.Context) (map[string]Row, error) {
	cond, cargs := owner.Cond(ctx)
	rows, err := s.St.Read().QueryContext(ctx,
		`SELECT j.id, j.output_path, t.info_hash, t.files = '[]', COALESCE(s.state, ''), COALESCE(s.size, 0), COALESCE(s.uploaded, 0),
		        COALESCE(s.started_at, ''), COALESCE(s.ended_at, ''), COALESCE(s.reason, '')
		 FROM jobs j JOIN job_torrent t ON t.job_id = j.id LEFT JOIN job_seed s ON s.job_id = j.id
		 WHERE j.archived_at = '' AND j.state != 'cancelled'`+strings.ReplaceAll(cond, " owner_id", " j.owner_id"), cargs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]Row{}
	for rows.Next() {
		var r Row
		var sState, started, ended, reason string
		var size, uploaded int64
		if err := rows.Scan(&r.JobID, &r.OutputPath, &r.InfoHash, &r.NoMeta, &sState, &size, &uploaded, &started, &ended, &reason); err != nil {
			return nil, err
		}
		if sState != "" {
			r.Seed = &job.Seed{JobID: r.JobID, State: sState, Size: size, Uploaded: uploaded, Reason: reason}
			r.Seed.StartedAt = parseTime(started)
			r.Seed.EndedAt = parseTime(ended)
		}
		out[r.JobID] = r
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	tags, err := s.tags(ctx)
	if err != nil {
		return nil, err
	}
	for id, r := range out {
		r.Tags = tags[id]
		out[id] = r
	}
	return out, nil
}

func (s Store) tags(ctx context.Context) (map[string][]string, error) {
	rows, err := s.St.Read().QueryContext(ctx, `SELECT job_id, tag FROM job_tag ORDER BY tag COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]string{}
	for rows.Next() {
		var id, tag string
		if err := rows.Scan(&id, &tag); err != nil {
			return nil, err
		}
		out[id] = append(out[id], tag)
	}
	return out, rows.Err()
}

// AllTags lists every tag in use, sorted.
func (s Store) AllTags(ctx context.Context) ([]string, error) {
	rows, err := s.St.Read().QueryContext(ctx, `SELECT DISTINCT tag FROM job_tag ORDER BY tag COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Files returns the files of a torrent job, as recorded once its metadata is known.
func (s Store) Files(ctx context.Context, id string) ([]job.TorrentFileInfo, error) {
	var raw string
	cond, cargs := owner.Cond(ctx)
	err := s.St.Read().QueryRowContext(ctx,
		`SELECT t.files FROM job_torrent t JOIN jobs ON jobs.id = t.job_id WHERE t.job_id = ?`+cond, append([]any{id}, cargs...)...).Scan(&raw)
	if err != nil {
		return nil, err
	}
	return decodeFiles(raw)
}

// AddTags adds tags to the jobs. A tag is trimmed, at most maxTag bytes, without a comma.
func (s Store) AddTags(ctx context.Context, ids, tags []string) error {
	return s.St.Tx(ctx, func(tx *sql.Tx) error {
		for _, id := range ids {
			for _, t := range tags {
				if _, err := tx.ExecContext(ctx, `INSERT INTO job_tag(job_id, tag) SELECT ?, ? WHERE EXISTS (SELECT 1 FROM jobs WHERE id = ?)
					ON CONFLICT(job_id, tag) DO NOTHING`, id, t, id); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// RemoveTags removes tags from the jobs; with no tags named it removes every tag of them.
func (s Store) RemoveTags(ctx context.Context, ids, tags []string) error {
	return s.St.Tx(ctx, func(tx *sql.Tx) error {
		for _, id := range ids {
			if len(tags) == 0 {
				if _, err := tx.ExecContext(ctx, `DELETE FROM job_tag WHERE job_id = ?`, id); err != nil {
					return err
				}
				continue
			}
			for _, t := range tags {
				if _, err := tx.ExecContext(ctx, `DELETE FROM job_tag WHERE job_id = ? AND tag = ? COLLATE NOCASE`, id, t); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

const (
	maxTag  = 64
	maxTags = 32
)

// splitTags reads the comma separated tags of a request, trimmed, without duplicates.
func splitTags(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range strings.Split(s, ",") {
		t = strings.TrimSpace(t)
		k := strings.ToLower(t)
		if t == "" || len(t) > maxTag || seen[k] || len(out) >= maxTags {
			continue
		}
		seen[k] = true
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// TorrentSettings are the choices recorded for a torrent job: the files it downloads (nil is every file),
// the priority of those that are not at normal priority, and its own upload limit and maximum of peers.
type TorrentSettings struct {
	Selected   []int
	Priorities map[int]string
	UpLimit    int64
	MaxPeers   int
}

// Settings returns the settings of a torrent job.
func (s Store) Settings(ctx context.Context, id string) (TorrentSettings, error) {
	var sel, prios string
	var out TorrentSettings
	cond, cargs := owner.Cond(ctx)
	err := s.St.Read().QueryRowContext(ctx,
		`SELECT t.selected, t.priorities, t.up_limit, t.max_peers FROM job_torrent t JOIN jobs ON jobs.id = t.job_id WHERE t.job_id = ?`+cond,
		append([]any{id}, cargs...)...).Scan(&sel, &prios, &out.UpLimit, &out.MaxPeers)
	if err != nil {
		return out, err
	}
	if sel != "" {
		if err := json.Unmarshal([]byte(sel), &out.Selected); err != nil {
			return out, err
		}
	}
	if prios != "" {
		var m map[string]string
		if err := json.Unmarshal([]byte(prios), &m); err != nil {
			return out, err
		}
		out.Priorities = make(map[int]string, len(m))
		for k, v := range m {
			if i, err := strconv.Atoi(k); err == nil {
				out.Priorities[i] = v
			}
		}
	}
	return out, nil
}

// Delete removes a finished job and, by cascade, everything recorded about it. A job that is still
// in the pipeline is left alone.
func (s Store) Delete(ctx context.Context, id string) error {
	return s.St.Tx(ctx, func(tx *sql.Tx) error {
		cond, cargs := owner.Cond(ctx)
		//nolint:gosec // cond is a fixed fragment with a ? placeholder; the values are bound
		_, err := tx.ExecContext(ctx, `DELETE FROM jobs WHERE id = ? AND state IN (?, ?, ?)`+cond,
			append([]any{id, string(job.Completed), string(job.Failed), string(job.Cancelled)}, cargs...)...)
		return err
	})
}
