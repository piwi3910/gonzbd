package job

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/piwi3910/gonzo/internal/owner"
)

// HTTPSource is where an http job (GONZBD-224) downloads from. The address is kept as it was given:
// it may carry a token or a login, so it is a secret (the backup blanks it), and it never appears in
// the job's Source, which is redacted.
type HTTPSource struct {
	URL string
	// Checksum is the digest of the file the user gave, "algorithm:hex" ("" for none). The download
	// is verified against it before anything is published.
	Checksum string
	// Metalink is the mirrors, hashes and piece hashes of a file of a Metalink (GONZBD-225) as the
	// downloader wrote them (JSON, "" for a plain address). The mirror addresses may carry a token,
	// so it is a secret like URL.
	Metalink string
}

// Host is the lower-case host (with the port, when the address has one) of the address: the key of
// the per-host connection limit and of the site credentials.
func (s HTTPSource) Host() string { return HostOf(s.URL) }

// HostOf returns the lower-case host:port of raw, "" when it has none.
func HostOf(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Host)
}

// HTTPHash identifies the download of an address, for duplicate detection: the same address
// submitted twice is the same download. It is stored as the job's content hash, which an http job
// has no other use for.
func HTTPHash(rawURL string) string {
	sum := sha256.Sum256([]byte(NormalizeURL(rawURL)))
	return "http:" + hex.EncodeToString(sum[:])
}

// NormalizeURL reduces an address to what identifies the download (GONZBD-284): the scheme and the host
// in lower case, the default port of the scheme left out, no fragment and "/" for an empty path. The
// path and the query are kept as they are, since they name the file. An address that does not parse is
// returned trimmed.
func NormalizeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return raw
	}
	u.Scheme = strings.ToLower(u.Scheme)
	host, port := strings.ToLower(u.Hostname()), u.Port()
	if (u.Scheme == "http" && port == "80") || (u.Scheme == "https" && port == "443") {
		port = ""
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port != "" {
		host += ":" + port
	}
	u.Host = host
	u.Fragment, u.RawFragment = "", ""
	if u.Path == "" && u.Opaque == "" {
		u.Path = "/"
	}
	return u.String()
}

func insertHTTPTx(ctx context.Context, tx *sql.Tx, id string, src HTTPSource) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO job_http(job_id, url, host, checksum, metalink) VALUES (?, ?, ?, ?, ?)`,
		id, src.URL, src.Host(), src.Checksum, src.Metalink); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE jobs SET nzb_hash = ? WHERE id = ? AND nzb_hash = ''`, HTTPHash(src.URL), id)
	return err
}

// ErrNoHTTPSource means the job has no HTTP source (it is not an http job).
var ErrNoHTTPSource = errors.New("job: no HTTP source")

// HTTPSource returns where the http job id downloads from.
func (r *Repo) HTTPSource(ctx context.Context, id string) (HTTPSource, error) {
	var s HTTPSource
	if err := r.visible(ctx, id); err != nil {
		return HTTPSource{}, err
	}
	err := r.s.Read().QueryRowContext(ctx, `SELECT url, checksum, metalink FROM job_http WHERE job_id = ?`, id).Scan(&s.URL, &s.Checksum, &s.Metalink)
	if errors.Is(err, sql.ErrNoRows) {
		return HTTPSource{}, ErrNoHTTPSource
	}
	if err != nil {
		return HTTPSource{}, fmt.Errorf("job: read HTTP source %s: %w", id, err)
	}
	return s, nil
}

// CompleteFetchAsHTTP turns a fetching_nzb job whose URL turned out not to be an NZB into an http
// job: it records the source, sets the kind and queues the job (or pauses it, startPaused), in one
// transaction.
func (r *Repo) CompleteFetchAsHTTP(ctx context.Context, id string, src HTTPSource, startPaused bool) error {
	err := r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		ctx := context.WithoutCancel(ctx)
		var cur string
		err := tx.QueryRowContext(ctx, `SELECT state FROM jobs WHERE id = ?`, id).Scan(&cur)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if State(cur) != FetchingNZB {
			return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, cur, Queued)
		}
		now := ts(r.now())
		to := Queued
		if startPaused {
			to = Paused
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE jobs SET kind = ?, state = ?, explanation = '', reason_code = ?, updated_at = ? WHERE id = ?`,
			string(KindHTTP), string(to), startPausedCode(startPaused), now, id); err != nil {
			return err
		}
		if err := insertHTTPTx(ctx, tx, id, src); err != nil {
			return err
		}
		steps := [][2]string{{cur, string(Queued)}}
		if startPaused {
			steps = append(steps, [2]string{string(Queued), string(Paused)})
		}
		for _, h := range steps {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO job_history(job_id, from_state, to_state, explanation, at) VALUES (?, ?, ?, '', ?)`,
				id, h[0], h[1], now); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		r.changed(ctx, id)
		// The URL was accepted as a possible NZB; it is a web file, and web files are switched off (GONZBD-308).
		if !startPaused && r.gate != nil && !r.gate(ctx, KindHTTP) {
			_ = r.hold(owner.Unscoped(ctx), id, HoldProtocolDisabled, "The protocol is switched off",
				NewReason(ReasonProtocolDisabled, "protocol", string(KindHTTP)), protocolPausable)
		}
	}
	return err
}

// SetBytes records the size of the job's download once it is known (an http job learns it from the
// server). It commits without waiting for the log: the size is re-learned by the next run.
func (r *Repo) SetBytes(ctx context.Context, id string, n int64) error {
	err := r.s.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET bytes = ? WHERE id = ?`, n, id)
		return err
	})
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}
