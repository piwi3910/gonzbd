package job

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Torrent inputs.
const (
	TorrentMagnet = "magnet"  // a magnet link
	TorrentFile   = "torrent" // a .torrent file
)

// TorrentFileInfo is one file of a torrent job: its index in the torrent's own file list (what a
// selection names), its path below the job's folder and its size.
type TorrentFileInfo struct {
	Index int    `json:"index"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
}

// TorrentSource is what a torrent job (GONZBD-228) downloads. Magnet and Torrent may carry a tracker
// passkey, so they are secrets (the backup blanks them) and are never shown.
type TorrentSource struct {
	Input   string // TorrentMagnet or TorrentFile
	Magnet  string
	Torrent []byte // the .torrent file, or the metainfo recorded for a magnet link once it was fetched
	// InfoHash is the lower-case hex info hash ("" until known; known at once for a magnet link).
	InfoHash string
	// Selected are the indexes of the files to download; nil is every file.
	Selected []int
	// Sequential downloads the pieces in order, for streaming.
	Sequential bool
	// Files is the list of files, recorded once the metadata is known.
	Files []TorrentFileInfo
	// Priorities are the files that are not at normal priority (GONZBD-249): the file index to
	// FilePrioLow or FilePrioHigh. A file that is not in Selected is skipped, whatever it says here.
	Priorities map[int]string
	// Trackers is the tracker list the user made of the torrent, tier by tier; nil leaves the trackers the
	// torrent or the magnet link names. The URLs can carry a passkey.
	Trackers [][]string
	// UpLimit is the torrent's own upload limit in bytes per second, MaxPeers its maximum of connected
	// peers; 0 is none.
	UpLimit  int64
	MaxPeers int
}

// The priorities of a file besides normal and skipped.
const (
	FilePrioLow  = "low"
	FilePrioHigh = "high"
)

// TorrentHash identifies what a torrent job fetches, for duplicate detection: the same info hash
// submitted twice is the same download.
func TorrentHash(infoHash string) string { return "torrent:" + infoHash }

func insertTorrentTx(ctx context.Context, tx *sql.Tx, id string, src TorrentSource, now time.Time) error {
	sel := ""
	if src.Selected != nil {
		b, err := json.Marshal(src.Selected)
		if err != nil {
			return err
		}
		sel = string(b)
	}
	files := []TorrentFileInfo{}
	if src.Files != nil {
		files = src.Files
	}
	fb, err := json.Marshal(files)
	if err != nil {
		return err
	}
	trackers, err := encodeTrackers(src.Trackers)
	if err != nil {
		return err
	}
	prios, err := encodePriorities(src.Priorities)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO job_torrent(job_id, input, source, torrent, info_hash, selected, sequential, files, trackers, priorities, up_limit, max_peers, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, src.Input, src.Magnet, base64.StdEncoding.EncodeToString(src.Torrent), src.InfoHash, sel, b2i(src.Sequential), string(fb),
		trackers, prios, max(src.UpLimit, 0), max(src.MaxPeers, 0), ts(now)); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE jobs SET nzb_hash = ? WHERE id = ? AND nzb_hash = ''`, TorrentHash(src.InfoHash), id)
	return err
}

// ErrNoTorrentSource means the job has no torrent source (it is not a torrent job).
var ErrNoTorrentSource = errors.New("job: no torrent source")

// TorrentSource returns what the torrent job id downloads.
func (r *Repo) TorrentSource(ctx context.Context, id string) (TorrentSource, error) {
	if err := r.visible(ctx, id); err != nil {
		return TorrentSource{}, err
	}
	var s TorrentSource
	var torrent, sel, files, trackers, prios string
	var seq int
	err := r.s.Read().QueryRowContext(ctx,
		`SELECT input, source, torrent, info_hash, selected, sequential, files, trackers, priorities, up_limit, max_peers FROM job_torrent WHERE job_id = ?`, id).
		Scan(&s.Input, &s.Magnet, &torrent, &s.InfoHash, &sel, &seq, &files, &trackers, &prios, &s.UpLimit, &s.MaxPeers)
	if errors.Is(err, sql.ErrNoRows) {
		return TorrentSource{}, ErrNoTorrentSource
	}
	if err != nil {
		return TorrentSource{}, fmt.Errorf("job: read torrent source %s: %w", id, err)
	}
	if torrent != "" {
		if s.Torrent, err = base64.StdEncoding.DecodeString(torrent); err != nil {
			return TorrentSource{}, fmt.Errorf("job: torrent file of %s: %w", id, err)
		}
	}
	if sel != "" {
		if err := json.Unmarshal([]byte(sel), &s.Selected); err != nil {
			return TorrentSource{}, fmt.Errorf("job: torrent selection of %s: %w", id, err)
		}
	}
	if files != "" {
		if err := json.Unmarshal([]byte(files), &s.Files); err != nil {
			return TorrentSource{}, fmt.Errorf("job: torrent files of %s: %w", id, err)
		}
	}
	if trackers != "" {
		if err := json.Unmarshal([]byte(trackers), &s.Trackers); err != nil {
			return TorrentSource{}, fmt.Errorf("job: torrent trackers of %s: %w", id, err)
		}
	}
	if s.Priorities, err = decodePriorities(prios); err != nil {
		return TorrentSource{}, fmt.Errorf("job: torrent priorities of %s: %w", id, err)
	}
	s.Sequential = seq != 0
	return s, nil
}

func encodeTrackers(t [][]string) (string, error) {
	if t == nil {
		return "", nil
	}
	b, err := json.Marshal(t)
	return string(b), err
}

func encodePriorities(p map[int]string) (string, error) {
	if len(p) == 0 {
		return "", nil
	}
	m := make(map[string]string, len(p))
	for i, v := range p {
		if v != FilePrioLow && v != FilePrioHigh {
			return "", fmt.Errorf("job: file priority %q", v)
		}
		m[strconv.Itoa(i)] = v
	}
	b, err := json.Marshal(m)
	return string(b), err
}

func decodePriorities(raw string) (map[int]string, error) {
	if raw == "" {
		return nil, nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, err
	}
	out := make(map[int]string, len(m))
	for k, v := range m {
		i, err := strconv.Atoi(k)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// SetTorrentTrackers records the tracker list of a torrent job, tier by tier; nil goes back to the
// trackers the torrent names. It is durable before it returns.
func (r *Repo) SetTorrentTrackers(ctx context.Context, id string, tiers [][]string) error {
	if err := r.visible(ctx, id); err != nil {
		return err
	}
	b, err := encodeTrackers(tiers)
	if err != nil {
		return err
	}
	return r.updateTorrent(ctx, id, `trackers = ?`, b)
}

// SetTorrentFiles records which files are downloaded (nil is every file) and the priorities of those that
// are not at normal priority, in one write: the two are one choice.
func (r *Repo) SetTorrentFiles(ctx context.Context, id string, selected []int, prios map[int]string) error {
	if err := r.visible(ctx, id); err != nil {
		return err
	}
	sel := ""
	if selected != nil {
		b, err := json.Marshal(selected)
		if err != nil {
			return err
		}
		sel = string(b)
	}
	p, err := encodePriorities(prios)
	if err != nil {
		return err
	}
	return r.updateTorrent(ctx, id, `selected = ?, priorities = ?`, sel, p)
}

// SetTorrentLimits records the torrent's own upload limit (bytes per second) and its maximum of peers;
// 0 is none.
func (r *Repo) SetTorrentLimits(ctx context.Context, id string, upLimit int64, maxPeers int) error {
	if err := r.visible(ctx, id); err != nil {
		return err
	}
	return r.updateTorrent(ctx, id, `up_limit = ?, max_peers = ?`, max(upLimit, 0), max(maxPeers, 0))
}

// updateTorrent sets columns of the job's row of job_torrent (set is a fixed fragment) and tells the
// watchers the job changed.
func (r *Repo) updateTorrent(ctx context.Context, id, set string, args ...any) error {
	var n int64
	err := r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		//nolint:gosec // set is a fixed fragment of the callers above; the values are bound
		res, err := tx.ExecContext(ctx, `UPDATE job_torrent SET `+set+`, updated_at = ? WHERE job_id = ?`, append(args, ts(r.now()), id)...)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		return nil
	})
	if err == nil && n == 0 {
		return ErrNoTorrentSource
	}
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}

// SetTorrentMeta records what is known once the metadata is: the info hash, the files and, when
// metainfo is not empty, the metainfo of a magnet link (so a restart does not fetch it again). It is
// durable before the download goes on.
func (r *Repo) SetTorrentMeta(ctx context.Context, id, infoHash string, metainfo []byte, files []TorrentFileInfo) error {
	if files == nil {
		files = []TorrentFileInfo{}
	}
	b, err := json.Marshal(files)
	if err != nil {
		return err
	}
	err = r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		if len(metainfo) > 0 {
			_, err := tx.ExecContext(ctx, `UPDATE job_torrent SET info_hash = ?, torrent = ?, files = ?, updated_at = ? WHERE job_id = ?`,
				infoHash, base64.StdEncoding.EncodeToString(metainfo), string(b), ts(r.now()), id)
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE job_torrent SET info_hash = ?, files = ?, updated_at = ? WHERE job_id = ?`,
			infoHash, string(b), ts(r.now()), id)
		return err
	})
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}

// SetTorrentSelected records the indexes of the files to download, for a job that was added without a
// choice and was narrowed when its file list was known (GONZBD-250).
func (r *Repo) SetTorrentSelected(ctx context.Context, id string, selected []int) error {
	b, err := json.Marshal(selected)
	if err != nil {
		return err
	}
	var n int64
	err = r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE job_torrent SET selected = ?, updated_at = ? WHERE job_id = ?`, string(b), ts(r.now()), id)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		return nil
	})
	if err == nil && n == 0 {
		return ErrNoTorrentSource
	}
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}

// SetTorrentSequential records whether the job downloads in order.
func (r *Repo) SetTorrentSequential(ctx context.Context, id string, on bool) error {
	if err := r.visible(ctx, id); err != nil {
		return err
	}
	var n int64
	err := r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE job_torrent SET sequential = ?, updated_at = ? WHERE job_id = ?`, b2i(on), ts(r.now()), id)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		return nil
	})
	if err == nil && n == 0 {
		return ErrNoTorrentSource
	}
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}
