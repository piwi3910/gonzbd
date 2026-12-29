package job

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// RowSource is what a queue or history row's facts need of a job whose kind keeps it beside the job
// row (GONZBD-310): the mirrors of a web file, the host of a remote source, the service and the cache
// check of a debrid job. Only the fields of the job's kind are set.
type RowSource struct {
	// Mirrors is how many mirrors a Metalink file has; 0 for a plain address.
	Mirrors int
	// Host is the host of the saved remote source a remote job downloads from; "" when it has none.
	Host string
	// Service is the debrid service's id (realdebrid, alldebrid, premiumize, torbox) of a debrid job.
	Service string
	// Cache is what the cache check of a debrid job said: cached, not_cached or unknown; "" when none was made.
	Cache string
}

// RowSources returns the RowSource of the http, remote and debrid jobs among kinds (job id to kind), in
// at most one query per kind and batch of ids, never one per job. Jobs of any other kind, and jobs
// that have no such record, are left out.
func (r *Repo) RowSources(ctx context.Context, kinds map[string]Kind) (map[string]RowSource, error) {
	var web, remote, debrid []string
	all := make([]string, 0, len(kinds))
	for id := range kinds {
		all = append(all, id)
	}
	own, err := r.visibleAll(ctx, all) // a scoped actor gets the records of its own jobs only
	if err != nil {
		return nil, err
	}
	for _, id := range own {
		switch k := kinds[id]; k {
		case KindHTTP:
			web = append(web, id)
		case KindRemote:
			remote = append(remote, id)
		case KindDebrid:
			debrid = append(debrid, id)
		}
	}
	out := map[string]RowSource{}
	db := r.s.Read()
	run := func(ids []string, q string, scan func(scan func(...any) error) error) error {
		return inChunks(ids, func(marks string, args []any) error {
			rows, err := db.QueryContext(ctx, strings.Replace(q, "?#", marks, 1), args...)
			if err != nil {
				return err
			}
			defer func() { _ = rows.Close() }()
			for rows.Next() {
				if err := scan(rows.Scan); err != nil {
					return err
				}
			}
			return rows.Err()
		})
	}
	if len(web) > 0 {
		// The mirrors are counted in SQLite: the Metalink of a file can be large (piece hashes).
		err := run(web, `SELECT job_id, CASE WHEN metalink = '' THEN 0 ELSE COALESCE(json_array_length(json_extract(metalink, '$.mirrors')), 0) END
			FROM job_http WHERE job_id IN (?#)`, func(scan func(...any) error) error {
			var id string
			var n int
			if err := scan(&id, &n); err != nil {
				return err
			}
			out[id] = RowSource{Mirrors: n}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("job: row sources of web files: %w", err)
		}
	}
	if len(remote) > 0 {
		err := run(remote, `SELECT jr.job_id, rs.config FROM job_remote jr JOIN remote_sources rs ON rs.id = jr.source_id
			WHERE jr.job_id IN (?#)`, func(scan func(...any) error) error {
			var id, cfg string
			if err := scan(&id, &cfg); err != nil {
				return err
			}
			out[id] = RowSource{Host: sourceHost(cfg)}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("job: row sources of remote files: %w", err)
		}
	}
	if len(debrid) > 0 {
		err := run(debrid, `SELECT jd.job_id, COALESCE(da.service, ''), COALESCE(rt.cache, '')
			FROM job_debrid jd LEFT JOIN debrid_accounts da ON da.id = jd.account_id LEFT JOIN job_route rt ON rt.job_id = jd.job_id
			WHERE jd.job_id IN (?#)`, func(scan func(...any) error) error {
			var id string
			var s RowSource
			if err := scan(&id, &s.Service, &s.Cache); err != nil {
				return err
			}
			out[id] = s
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("job: row sources of debrid jobs: %w", err)
		}
	}
	return out, nil
}

// sourceHost is the host (without port) a saved remote source's config names: its host, or for S3 the
// host of its endpoint; "" when it names none (AWS S3 by default).
func sourceHost(config string) string {
	var c struct {
		Host     string `json:"host"`
		Endpoint string `json:"endpoint"`
	}
	if json.Unmarshal([]byte(config), &c) != nil {
		return ""
	}
	h := strings.TrimSpace(c.Host)
	if h == "" {
		e := strings.TrimSpace(c.Endpoint)
		if e == "" {
			return ""
		}
		if !strings.Contains(e, "://") {
			e = "https://" + e
		}
		if u, err := url.Parse(e); err == nil {
			h = u.Hostname()
		}
	}
	return strings.ToLower(h)
}
