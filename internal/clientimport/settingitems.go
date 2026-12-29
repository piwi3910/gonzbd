package clientimport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
)

// settingSpec says where a Setting ID is stored and how to read and write it.
type settingSpec struct {
	// keys are the settings rows the setting owns, in the rollback copy.
	keys []string
	// value renders the value as stored.
	value func(s Setting) string
	// valid reports whether the value can be stored.
	valid func(s Setting) bool
	// current renders the value stored in the rows, the default when none is.
	current func(rows map[string]string) string
	// def is the value of a setting that was never set.
	def string
	// extra rows written with it (who set a limit).
	extra map[string]string
	// merge, when set, builds the row to write from the row as it is (empty
	// when absent): the setting is one entry of a row that holds several.
	merge func(old string, s Setting) string
}

// activeJobsSpec is the cap of one protocol inside the max_active_jobs_by_protocol row.
func activeJobsSpec(kind job.Kind) settingSpec {
	key := settings.KeyMaxActiveJobsByProtocol
	read := func(row string) map[string]int {
		var m map[string]int
		if json.Unmarshal([]byte(row), &m) != nil || m == nil {
			m = map[string]int{}
		}
		return m
	}
	return settingSpec{
		def:   "0",
		keys:  []string{key},
		value: func(s Setting) string { return strconv.FormatInt(s.Int, 10) },
		valid: func(s Setting) bool {
			return s.Int == 0 || (s.Int >= settings.MinActiveJobs && s.Int <= settings.MaxActiveJobs)
		},
		current: func(rows map[string]string) string {
			return strconv.Itoa(read(rows[key])[string(kind)])
		},
		merge: func(old string, s Setting) string {
			m := read(old)
			if s.Int == 0 {
				delete(m, string(kind))
			} else {
				m[string(kind)] = int(s.Int)
			}
			b, _ := json.Marshal(m) // sorted keys
			return string(b)
		},
	}
}

func speedSpec(target string, alt bool) settingSpec {
	key := settings.TargetLimitKey(target)
	sp := settingSpec{
		def:   "0",
		value: func(s Setting) string { return strconv.FormatInt(s.Int, 10) },
		valid: func(s Setting) bool { return s.Int >= 0 && s.Int <= 1<<50 },
	}
	if alt {
		key = settings.AltLimitKey(target)
	} else {
		sp.extra = map[string]string{settings.TargetSourceKey(target): settings.LimitManual}
		sp.keys = append(sp.keys, settings.TargetSourceKey(target))
	}
	sp.keys = append(sp.keys, key)
	sp.current = func(rows map[string]string) string {
		if v, ok := rows[key]; ok {
			return v
		}
		return "0"
	}
	return sp
}

func settingSpecs() map[string]settingSpec {
	return map[string]settingSpec{
		SettingSpeedUsenet:       speedSpec(settings.TargetUsenet, false),
		SettingSpeedHTTP:         speedSpec(settings.TargetHTTP, false),
		SettingActiveJobsHTTP:    activeJobsSpec(job.KindHTTP),
		SettingSpeedTorrent:      speedSpec(settings.TargetTorrent, false),
		SettingSpeedTorrentUp:    speedSpec(settings.TargetTorrentUp, false),
		SettingAltSpeedTorrent:   speedSpec(settings.TargetTorrent, true),
		SettingAltSpeedTorrentUp: speedSpec(settings.TargetTorrentUp, true),
		SettingSeedRatio: {
			def:   strconv.FormatFloat(settings.DefaultSeedRatioLimit, 'f', -1, 64),
			keys:  []string{settings.KeySeedRatioLimit},
			value: func(s Setting) string { return strconv.FormatFloat(s.Float, 'f', -1, 64) },
			valid: func(s Setting) bool { return settings.ValidSeedLimits(s.Float, 0) == nil },
			current: func(rows map[string]string) string {
				if v, ok := rows[settings.KeySeedRatioLimit]; ok {
					return v
				}
				return strconv.FormatFloat(settings.DefaultSeedRatioLimit, 'f', -1, 64)
			},
		},
		SettingSeedMinutes: {
			def:   "0",
			keys:  []string{settings.KeySeedMinutesLimit},
			value: func(s Setting) string { return strconv.FormatInt(s.Int, 10) },
			valid: func(s Setting) bool { return settings.ValidSeedLimits(0, int(s.Int)) == nil },
			current: func(rows map[string]string) string {
				if v, ok := rows[settings.KeySeedMinutesLimit]; ok {
					return v
				}
				return "0"
			},
		},
		SettingTorrentPort: {
			def:   strconv.Itoa(settings.DefaultTorrentListenPort),
			keys:  []string{settings.KeyTorrentListenPort},
			value: func(s Setting) string { return strconv.FormatInt(s.Int, 10) },
			valid: func(s Setting) bool {
				return s.Int >= settings.MinTorrentListenPort && s.Int <= settings.MaxTorrentListenPort
			},
			current: func(rows map[string]string) string {
				if v, ok := rows[settings.KeyTorrentListenPort]; ok {
					return v
				}
				return strconv.Itoa(settings.DefaultTorrentListenPort)
			},
		},
	}
}

// settingKeys lists every settings row an import may write.
func settingKeys() []string {
	var out []string
	for _, sp := range settingSpecs() {
		out = append(out, sp.keys...)
	}
	return out
}

// readSettingRows reads the rows an import may write; q is the store's reader
// or a transaction.
type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func readSettingRows(ctx context.Context, q queryer) (map[string]string, error) {
	out := map[string]string{}
	rows, err := q.QueryContext(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, fmt.Errorf("clientimport: read settings: %w", err)
	}
	defer func() { _ = rows.Close() }()
	want := map[string]bool{}
	for _, k := range settingKeys() {
		want[k] = true
	}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		if want[k] {
			out[k] = v
		}
	}
	return out, rows.Err()
}

func planSetting(it *Item, pi *PreviewItem, h *held, cur state) {
	s := it.Setting
	if s == nil {
		invalid(it, pi, it.Kind, "setting")
		return
	}
	sp, ok := settingSpecs()[s.ID]
	if !ok || !sp.valid(*s) {
		invalid(it, pi, it.Kind, "setting")
		return
	}
	if it.Name == "" {
		it.Name, pi.Name = s.ID, s.ID
	}
	val := sp.value(*s)
	pi.Details["id"], pi.Details["value"] = s.ID, val
	if s.ID == SettingTorrentPort && cur.portFixed {
		pi.Status = StatusUnsupported
		it.Messages = append(it.Messages, Msg(CodePortFixed))
		return
	}
	now := sp.current(cur.settings)
	if now == val {
		h.same[it.Key] = true
		it.Messages = append(it.Messages, Msg("import.same_as_existing", "kind", KindSetting, "existing", s.ID))
		return
	}
	if now == sp.def {
		return // nothing was set here: importing sets it, no conflict
	}
	pi.Status = StatusChanged
	pi.Conflict = &Message{Code: CodeSettingDiffers, Params: map[string]any{"setting": s.ID, "current": now}}
}

func applySetting(ctx context.Context, tx *sql.Tx, it Item, pi PreviewItem) (AppliedItem, error) {
	ai := AppliedItem{Key: pi.Key, Kind: pi.Kind, Name: pi.Name, Action: "updated"}
	sp := settingSpecs()[it.Setting.ID]
	rows := map[string]string{}
	for k, v := range sp.extra {
		rows[k] = v
	}
	last := sp.keys[len(sp.keys)-1]
	rows[last] = sp.value(*it.Setting)
	if sp.merge != nil {
		var old string
		err := tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, last).Scan(&old)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return ai, err
		}
		rows[last] = sp.merge(old, *it.Setting)
	}
	now := nowStr()
	for k, v := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, k, v, now); err != nil {
			return ai, err
		}
	}
	return ai, nil
}

// restoreSettings puts the rows an import may write back to the copy: a row
// that was absent is deleted.
func restoreSettings(ctx context.Context, tx *sql.Tx, was map[string]string) error {
	now := nowStr()
	for _, k := range settingKeys() {
		v, ok := was[k]
		if !ok {
			if _, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, k); err != nil {
				return err
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, k, v, now); err != nil {
			return err
		}
	}
	return nil
}
