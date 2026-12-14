package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/piwi3910/gonzbd/internal/store"
)

// PluginsDir is the folder in the state directory the plugins live in.
const PluginsDir = "plugins"

// LockFile is the file in the state directory that `gonzbd serve` holds a
// lock on for as long as it runs.
const LockFile = "gonzbd.lock"

// ErrInUse means another gonzbd process holds the state directory.
var ErrInUse = errors.New("another gonzbd process is using the state directory")

// Lock is an exclusive advisory lock on a state directory.
type Lock struct{ f *os.File }

// LockState takes the state directory lock without waiting. `serve` holds it
// for its whole run, so restore (and offline backup) can tell that an
// instance is running. The lock is released when the process exits, even
// when it crashes.
func LockState(stateDir string) (*Lock, error) {
	if err := os.MkdirAll(stateDir, 0o750); err != nil {
		return nil, fmt.Errorf("state dir: %w", err)
	}
	f, err := os.OpenFile(filepath.Join(stateDir, LockFile), os.O_RDWR|os.O_CREATE, 0o600) //nolint:gosec // fixed name in the state dir
	if err != nil {
		return nil, fmt.Errorf("state dir lock: %w", err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil { //nolint:gosec // fd fits an int
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("%w (%s)", ErrInUse, stateDir)
		}
		return nil, fmt.Errorf("state dir lock: %w", err)
	}
	return &Lock{f: f}, nil
}

// Unlock releases the lock.
func (l *Lock) Unlock() error {
	if l == nil || l.f == nil {
		return nil
	}
	err := l.f.Close() // closing the descriptor drops the flock
	l.f = nil
	return err
}

// Restore replaces the database in stateDir with the one in the archive at
// path. The caller must hold the state directory lock (LockState), which is
// what guarantees no instance is running. The archive is extracted next to
// the target, its checksum, integrity and schema version verified, and only
// then moved into place with a rename. The previous database is kept as
// gonzbd.db.pre-restore (its -wal and -shm files, if a crash left any, as
// .pre-restore-wal and .pre-restore-shm): a stale WAL must never be replayed
// onto the restored database.
//
// The returned manifest tells the caller to warn about secrets
// (Manifest.ContainsSecrets).
func Restore(ctx context.Context, lock *Lock, stateDir, path string) (Manifest, error) {
	return RestoreWith(ctx, lock, stateDir, path, "")
}

// RestoreUnlock is RestoreWith with a pasted backup key as well. The backup
// key kept in stateDir is tried too, so a backup made by this instance opens
// without asking.
func RestoreUnlock(ctx context.Context, lock *Lock, stateDir, path string, u Unlock) (Manifest, error) {
	if u.Instance == nil {
		if b, err := os.ReadFile(filepath.Join(stateDir, KeyFile)); err == nil && len(b) == KeyBytes { //nolint:gosec // fixed name in the state dir
			u.Instance = b
		}
	}
	return restoreUnlock(ctx, lock, stateDir, path, u)
}

// RestoreWith is Restore with the passphrase of a backup's encrypted
// secrets. With a passphrase the secrets are decrypted and restored; a wrong
// one fails before anything is changed. Without one everything else is
// restored and the secrets of the database being replaced stay for the rows
// both hold (the rest get blank secrets). The passphrase is not kept.
func RestoreWith(ctx context.Context, lock *Lock, stateDir, path, passphrase string) (Manifest, error) {
	return RestoreUnlock(ctx, lock, stateDir, path, Unlock{Passphrase: passphrase})
}

func restoreUnlock(ctx context.Context, lock *Lock, stateDir, path string, u Unlock) (Manifest, error) {
	if lock == nil || lock.f == nil {
		return Manifest{}, errors.New("backup: restore needs the state directory lock")
	}
	tmp := filepath.Join(stateDir, DBFile+".restoring")
	_ = os.Remove(tmp)
	livePlugins := filepath.Join(stateDir, PluginsDir)
	ptmp := livePlugins + ".restoring"
	_ = os.RemoveAll(ptmp)
	if err := os.Mkdir(ptmp, 0o750); err != nil {
		return Manifest{}, fmt.Errorf("backup: %w", err)
	}
	defer func() { _ = os.RemoveAll(ptmp) }() // a no-op once renamed into place
	m, sealed, err := ExtractWithPlugins(path, tmp, ptmp)
	if err != nil {
		return Manifest{}, err
	}
	defer func() { _ = os.Remove(tmp) }() // a no-op once renamed into place
	v, err := store.VerifyFile(ctx, tmp)
	if err != nil {
		return Manifest{}, fmt.Errorf("backup: the archive's database is not usable: %w", err)
	}
	if v != m.SchemaVersion {
		return Manifest{}, fmt.Errorf("backup: manifest says schema version %d, the database has %d", m.SchemaVersion, v)
	}
	live := filepath.Join(stateDir, DBFile)
	if _, err := prepareSecrets(ctx, tmp, m, sealed, u, func(ctx context.Context) ([]secretItem, error) {
		if _, err := os.Stat(live); err != nil {
			return nil, nil
		}
		// A database that cannot be read (damaged, or a crash left a WAL
		// behind) has no secrets to keep; the restore replaces it anyway.
		db, err := openFile(live, false)
		if err != nil {
			return nil, nil
		}
		defer func() { _ = db.Close() }()
		items, err := readSecrets(ctx, db)
		if err != nil {
			return nil, nil
		}
		return items, nil
	}); err != nil {
		return Manifest{}, err
	}
	if _, err := os.Stat(live); err == nil {
		if err := keepPrevious(live); err != nil {
			return Manifest{}, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Manifest{}, fmt.Errorf("backup: %w", err)
	}
	if err := os.Rename(tmp, live); err != nil {
		return Manifest{}, fmt.Errorf("backup: replacing the database: %w", err)
	}
	if m.Plugins != nil {
		if err := swapPlugins(livePlugins, ptmp); err != nil {
			return m, fmt.Errorf("the database was restored but %w", err)
		}
	}
	if d, err := os.Open(stateDir); err == nil { //nolint:gosec // state dir from config
		_ = d.Sync()
		_ = d.Close()
	}
	return m, nil
}

// keepPrevious links (or copies) the live database to .pre-restore and moves
// its WAL files aside. The live name keeps existing until the rename of the
// restored file replaces it, so a crash never leaves the state without a
// database.
func keepPrevious(live string) error {
	prev := live + ".pre-restore"
	_ = os.Remove(prev)
	if err := os.Link(live, prev); err != nil {
		if err := copyFile(live, prev); err != nil {
			return fmt.Errorf("backup: keeping the previous database: %w", err)
		}
	}
	for _, sfx := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(live + sfx); err != nil {
			continue
		}
		_ = os.Remove(prev + sfx[1:])
		if err := os.Rename(live+sfx, prev+sfx); err != nil {
			return fmt.Errorf("backup: moving %s aside: %w", filepath.Base(live+sfx), err)
		}
	}
	return nil
}

func copyFile(src, dst string) (err error) {
	in, err := os.Open(src) //nolint:gosec // state dir file
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // state dir file
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
