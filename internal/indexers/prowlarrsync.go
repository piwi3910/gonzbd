package indexers

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Modes of the Prowlarr integration.
const (
	// ModeSync keeps gonzbd's indexers in step with the usenet indexers of Prowlarr.
	ModeSync = "sync"
	// ModeSearch sends the searches of the Search page to Prowlarr instead of to gonzbd's own indexers.
	ModeSearch = "search"
)

// DefaultSyncEvery is how often the sync runs when the integration names no other interval.
const DefaultSyncEvery = time.Hour

// Reasons a synced indexer is switched off.
const (
	ReasonRemoved = "removed in Prowlarr"
	ReasonOff     = "switched off in Prowlarr"
	ReasonNotUse  = "no longer a usenet indexer in Prowlarr"
)

// ProwlarrConfig is the saved Prowlarr integration as the service needs it.
type ProwlarrConfig struct {
	ID      string
	Name    string
	URL     string
	APIKey  string // a secret
	Mode    string // ModeSync or ModeSearch
	Every   time.Duration
	Enabled bool
}

// SyncResult is what one sync did.
type SyncResult struct {
	Added   int `json:"added"`
	Updated int `json:"updated"`
	// Disabled counts the indexers switched off because Prowlarr switched them off or no longer has them.
	Disabled  int `json:"disabled"`
	Unchanged int `json:"unchanged"`
	// SkippedTorrent counts Prowlarr's torrent indexers, left out until Torznab is supported.
	SkippedTorrent int `json:"skipped_torrent"`
	// SkippedManual counts usenet indexers of Prowlarr that an indexer added by hand already points at.
	SkippedManual int `json:"skipped_manual"`
}

// SyncState is the last sync of one integration, kept in the database.
type SyncState struct {
	At time.Time `json:"at,omitzero"`
	OK bool      `json:"ok"`
	// Error is why the last sync failed; the indexers then stay as the last good one left them.
	Error    string    `json:"error,omitempty"`
	LastOKAt time.Time `json:"last_ok_at,omitzero"`
	SyncResult
}

// ---- state ----

// SyncState returns the last sync of an integration; the zero value when none ran.
func (r *Repo) SyncState(ctx context.Context, integrationID string) (SyncState, error) {
	var st SyncState
	var at, last string
	var ok int
	err := r.st.Read().QueryRowContext(ctx,
		`SELECT at, ok, error, last_ok_at, added, updated, disabled, unchanged, skipped_torrent, skipped_manual
		   FROM prowlarr_sync WHERE integration_id = ?`, integrationID).
		Scan(&at, &ok, &st.Error, &last, &st.Added, &st.Updated, &st.Disabled, &st.Unchanged, &st.SkippedTorrent, &st.SkippedManual)
	if errors.Is(err, sql.ErrNoRows) {
		return SyncState{}, nil
	}
	if err != nil {
		return SyncState{}, err
	}
	st.At, st.OK, st.LastOKAt = parseTS(at), ok == 1, parseTS(last)
	return st, nil
}

// SaveSyncState stores the outcome of a sync. A failed one keeps the counts and the time of the last good one.
func (r *Repo) SaveSyncState(ctx context.Context, integrationID string, st SyncState) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		if !st.OK {
			var prev string
			_ = tx.QueryRowContext(ctx, `SELECT last_ok_at FROM prowlarr_sync WHERE integration_id = ?`, integrationID).Scan(&prev)
			if st.LastOKAt.IsZero() {
				st.LastOKAt = parseTS(prev)
			}
			_, err := tx.ExecContext(ctx,
				`INSERT INTO prowlarr_sync(integration_id, at, ok, error, last_ok_at) VALUES (?, ?, 0, ?, ?)
				 ON CONFLICT(integration_id) DO UPDATE SET at = excluded.at, ok = 0, error = excluded.error`,
				integrationID, ts(st.At), clip(st.Error, 400), ts(st.LastOKAt))
			return err
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO prowlarr_sync(integration_id, at, ok, error, last_ok_at, added, updated, disabled, unchanged, skipped_torrent, skipped_manual)
			 VALUES (?, ?, 1, '', ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(integration_id) DO UPDATE SET at = excluded.at, ok = 1, error = '', last_ok_at = excluded.last_ok_at,
			   added = excluded.added, updated = excluded.updated, disabled = excluded.disabled, unchanged = excluded.unchanged,
			   skipped_torrent = excluded.skipped_torrent, skipped_manual = excluded.skipped_manual`,
			integrationID, ts(st.At), ts(st.At), st.Added, st.Updated, st.Disabled, st.Unchanged, st.SkippedTorrent, st.SkippedManual)
		return err
	})
}

// ReleaseManaged makes the indexers an integration owned the user's own, and forgets its sync state: they keep
// their address, key, categories and limits and are no longer touched by any sync. It runs when the integration is deleted.
func (r *Repo) ReleaseManaged(ctx context.Context, integrationID string) (int, error) {
	n := 0
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE indexers SET managed_by = '', remote_id = 0, disabled_reason = '' WHERE managed_by = ?`, integrationID)
		if err != nil {
			return err
		}
		c, _ := res.RowsAffected()
		n = int(c)
		_, err = tx.ExecContext(ctx, `DELETE FROM prowlarr_sync WHERE integration_id = ?`, integrationID)
		return err
	})
	return n, err
}

// applySync stores what the sync decided for one managed indexer: its name, address and key follow Prowlarr, and it is
// switched on or off with the reason. Categories and limits are the user's and stay as they are.
func (r *Repo) applySync(ctx context.Context, i Indexer) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		var oldURL string
		if err := tx.QueryRowContext(ctx, `SELECT url FROM indexers WHERE id = ?`, i.ID).Scan(&oldURL); errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE indexers SET name = ?, url = ?, api_key = ?, enabled = ?, disabled_reason = ?, source = 'prowlarr', managed_by = ?, remote_id = ? WHERE id = ?`,
			i.Name, i.URL, i.APIKey, b2i(i.Enabled), i.DisabledReason, i.ManagedBy, i.RemoteID, i.ID); err != nil {
			return err
		}
		if oldURL != i.URL {
			_, err := tx.ExecContext(ctx, `UPDATE indexers SET caps = '', caps_at = '', last_status = '', last_error = '' WHERE id = ?`, i.ID)
			return err
		}
		return nil
	})
}

// ---- the sync ----

// ErrNoProwlarr is returned when no Prowlarr integration has the id.
var ErrNoProwlarr = errors.New("indexers: no such Prowlarr integration")

func (s *Service) prowlarrConfigs(ctx context.Context) ([]ProwlarrConfig, error) {
	if s.o.Prowlarrs == nil {
		return nil, nil
	}
	return s.o.Prowlarrs(ctx)
}

// ProwlarrByID returns the saved Prowlarr integration with the id.
func (s *Service) ProwlarrByID(ctx context.Context, id string) (ProwlarrConfig, error) {
	list, err := s.prowlarrConfigs(ctx)
	if err != nil {
		return ProwlarrConfig{}, err
	}
	for _, c := range list {
		if c.ID == id {
			return c, nil
		}
	}
	return ProwlarrConfig{}, ErrNoProwlarr
}

// SearchSource says where the Search page asks: "own" for gonzbd's own indexers, or "prowlarr" with the name of the
// integration when an enabled Prowlarr integration is in the search mode.
func (s *Service) SearchSource(ctx context.Context) (mode, name string) {
	if c, ok := s.searchConfig(ctx); ok {
		return "prowlarr", c.Name
	}
	return "own", ""
}

func (s *Service) searchConfig(ctx context.Context) (ProwlarrConfig, bool) {
	list, err := s.prowlarrConfigs(ctx)
	if err != nil {
		return ProwlarrConfig{}, false
	}
	for _, c := range list {
		if c.Enabled && c.Mode == ModeSearch && c.URL != "" {
			return c, true
		}
	}
	return ProwlarrConfig{}, false
}

// SyncProwlarr makes gonzbd's indexers match the enabled usenet indexers of the Prowlarr in cfg.
//
// Each of them becomes an indexer pointing at Prowlarr's Newznab address {prowlarr}/{id}/api with Prowlarr's key;
// its name, address and key follow Prowlarr and its categories and limits are the user's. An indexer Prowlarr no
// longer has, switched off or lists as another protocol is switched off with the reason, never deleted. Indexers added
// by hand are not touched, and one imported once from Prowlarr is adopted when its address is the same. When
// Prowlarr cannot be read nothing changes: the indexers stay as the last good sync left them.
func (s *Service) SyncProwlarr(ctx context.Context, cfg ProwlarrConfig) (res SyncResult, err error) {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	at := s.o.Now().UTC()
	defer func() {
		st := SyncState{At: at, OK: err == nil, SyncResult: res}
		if err != nil {
			st.Error = err.Error()
		}
		_ = s.o.Repo.SaveSyncState(context.WithoutCancel(ctx), cfg.ID, st)
		s.noteProwlarr(cfg.URL, "sync", err)
	}()
	base, err := checkProwlarr(cfg.URL, cfg.APIKey)
	if err != nil {
		return res, err
	}
	key := strings.TrimSpace(cfg.APIKey)
	list, err := s.prowlarrList(ctx, base, key)
	if err != nil {
		return res, err
	}
	have, err := s.o.Repo.List(ctx)
	if err != nil {
		return res, err
	}
	managed := map[int]Indexer{}
	byURL := map[string]Indexer{}
	for _, ix := range have {
		if ix.ManagedBy == cfg.ID {
			managed[ix.RemoteID] = ix
		}
		byURL[strings.TrimSpace(ix.URL)] = ix
	}
	listed := map[int]prowlarrIndexer{}
	for _, p := range list {
		listed[p.ID] = p
		if !p.usenet() {
			res.SkippedTorrent++
			continue
		}
		want := Indexer{Name: p.Name, URL: ProwlarrProxyURL(base, p.ID), APIKey: key, Enabled: p.Enabled, Source: "prowlarr", ManagedBy: cfg.ID, RemoteID: p.ID}
		if want.Name == "" {
			want.Name = "Prowlarr " + strconv.Itoa(p.ID)
		}
		cur, mine := managed[p.ID]
		if !mine {
			other, taken := byURL[want.URL]
			switch {
			case taken && other.ManagedBy == "" && other.Source == "prowlarr":
				cur, mine = other, true // imported once from this Prowlarr: adopted
			case taken:
				res.SkippedManual++
				continue
			}
		}
		if !mine {
			if !want.Enabled {
				want.DisabledReason = ReasonOff
			}
			if _, err := s.o.Repo.Create(ctx, want, s.o.Now()); err != nil {
				return res, err
			}
			res.Added++
			continue
		}
		next := cur
		next.Name, next.URL, next.APIKey, next.ManagedBy, next.RemoteID = want.Name, want.URL, want.APIKey, cfg.ID, p.ID
		switch {
		case !p.Enabled && cur.Enabled:
			next.Enabled, next.DisabledReason = false, ReasonOff
		case p.Enabled && !cur.Enabled && cur.DisabledReason != "":
			next.Enabled, next.DisabledReason = true, "" // the sync had switched it off; Prowlarr has it on again
		}
		if same(cur, next) {
			res.Unchanged++
			continue
		}
		if err := s.o.Repo.applySync(ctx, next); err != nil {
			return res, err
		}
		if cur.Enabled && !next.Enabled {
			res.Disabled++
		} else {
			res.Updated++
		}
	}
	for rid, ix := range managed {
		if p, ok := listed[rid]; ok && p.usenet() {
			continue
		}
		reason := ReasonRemoved
		if _, ok := listed[rid]; ok {
			reason = ReasonNotUse
		}
		if !ix.Enabled && ix.DisabledReason == reason {
			res.Unchanged++
			continue
		}
		next := ix
		next.Enabled, next.DisabledReason = false, reason
		if err := s.o.Repo.applySync(ctx, next); err != nil {
			return res, err
		}
		res.Disabled++
	}
	return res, nil
}

func same(a, b Indexer) bool {
	return a.Name == b.Name && a.URL == b.URL && a.APIKey == b.APIKey && a.Enabled == b.Enabled &&
		a.DisabledReason == b.DisabledReason && a.ManagedBy == b.ManagedBy && a.RemoteID == b.RemoteID && a.Source == b.Source
}

// noteProwlarr logs a Prowlarr that stops answering once, when it stops, and once more when it answers again.
func (s *Service) noteProwlarr(base, what string, err error) {
	base, _ = ProwlarrBase(base)
	s.mu.Lock()
	was := s.down[base]
	s.down[base] = err != nil
	s.mu.Unlock()
	switch {
	case err != nil && !was:
		s.log.Warn("prowlarr: not answering", "what", what, "err", err.Error())
	case err == nil && was:
		s.log.Info("prowlarr: answering again", "what", what)
	}
}

// ---- the schedule ----

// RunProwlarrSync syncs every enabled Prowlarr integration in the sync mode when its interval has passed since its
// last sync, until ctx ends. A sync that failed is tried again after the same interval, not every minute.
func (s *Service) RunProwlarrSync(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	s.syncDue(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.syncDue(ctx)
		}
	}
}

func (s *Service) syncDue(ctx context.Context) {
	list, err := s.prowlarrConfigs(ctx)
	if err != nil {
		return
	}
	for _, c := range list {
		if !c.Enabled || c.Mode != ModeSync || ctx.Err() != nil {
			continue
		}
		every := c.Every
		if every <= 0 {
			every = DefaultSyncEvery
		}
		st, err := s.o.Repo.SyncState(ctx, c.ID)
		if err != nil || (!st.At.IsZero() && s.o.Now().Sub(st.At) < every) {
			continue
		}
		_, _ = s.SyncNow(ctx, c, true)
	}
}

// SyncNow runs one sync and tells the owner of the integration how it went.
func (s *Service) SyncNow(ctx context.Context, c ProwlarrConfig, scheduled bool) (SyncResult, error) {
	sctx, cancel := context.WithTimeout(ctx, 2*s.o.Timeout)
	defer cancel()
	res, err := s.SyncProwlarr(sctx, c)
	if s.o.OnProwlarrSync != nil {
		s.o.OnProwlarrSync(context.WithoutCancel(ctx), c, res, err, scheduled)
	}
	return res, err
}
