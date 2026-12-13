package backup

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/store"
)

// BeforeUpgrade returns the function to pass as store.Options.BeforeMigrate
// (GONZBD-154). On the first start of a version other than the one that last
// ran against the database it writes a "before upgrade" backup of the
// database as the old version left it, before any migration runs. The
// backup's manifest names the old version. A database that never recorded a
// version counts as an upgrade, so the first start of the version that
// introduced the record is covered too.
//
// Its secrets are sealed with the instance backup key (o.Key), which lives in
// the state directory outside the database, so it is there before any
// migration runs.
//
// A failed backup is logged and does not stop the start: an upgrade that
// cannot be backed up still has to come up. The backup is kept until an
// admin deletes it; pruning only removes nightly backups.
func BeforeUpgrade(o ServiceOptions, current string) func(context.Context, *store.Store) error {
	return func(ctx context.Context, st *store.Store) error {
		log := o.Logger
		if log == nil {
			log = slog.Default()
		}
		var previous string
		err := st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, settings.KeyLastVersion).Scan(&previous)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			previous = "" // no settings table yet: an old database
		}
		if previous == current {
			return nil
		}
		o.Store = st
		// The folder chosen in Settings, when there is one and it works; a
		// folder that no longer does (an unmounted volume) must not stop the
		// backup, so the default is the fallback.
		var chosen string
		if err := st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, settings.KeyBackupDir).Scan(&chosen); err == nil && chosen != "" {
			if dir, err := ValidateFolder(chosen, nil); err == nil {
				o.Dir = dir
			} else {
				log.Warn("before-upgrade backup: the backup folder in Settings is not usable, using the default", "err", err)
			}
		}
		o.AppVersion = previous
		if o.AppVersion == "" {
			o.AppVersion = "unknown"
		}
		svc, err := NewService(o)
		if err != nil {
			log.Error("before-upgrade backup failed", "err", err)
			return nil
		}
		it, err := svc.Create(ctx, KindBeforeUpgrade)
		if err != nil {
			log.Error("before-upgrade backup failed", "err", err)
			return nil
		}
		log.Info("before-upgrade backup written", "name", it.Name, "from", o.AppVersion, "to", current)
		return nil
	}
}
