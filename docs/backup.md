# Backup and restore

gonzbd keeps everything it persists in one SQLite database, `gonzbd.db` in the
state directory (`state_dir`, `/config` in the container). A backup is a
consistent copy of that database. Downloaded files, incomplete files and logs
are not part of a backup.

## What a backup contains

- Settings, categories, schedules and the other runtime settings.
- Usenet servers, **including their passwords**, and the SABnzbd-style API
  keys (main and NZB-only).
- The admin account (the password hash, not the password).
- Jobs, download checkpoints and history.

Signed-in sessions are removed from the copy: restoring a backup signs every
browser out.

**A backup contains secrets in the clear.** Server passwords and API keys are
stored unencrypted in the database, and so in the archive. Anyone who can read
the file can use them. The archive is written with mode 0600; keep it that way,
store it somewhere private, and rotate the passwords and keys if it was
exposed. Restoring prints this warning too. (Masking in the UI is not
encryption; the database is not encrypted either.)

## Format

A `.tar.gz` with two entries:

| entry           | content                                                                                                                                           |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `manifest.json` | `format`, `format_version`, `app_version`, `schema_version`, `created_at`, `contains_secrets` (always `true`), `db_file`, `db_bytes`, `db_sha256` |
| `gonzbd.db`     | the database snapshot                                                                                                                             |

The snapshot comes from SQLite's online backup API (not a file copy), taken
through one read transaction: it is the committed state at one instant, WAL
included, and writers and downloads are not paused. The manifest is written
after the snapshot has been integrity-checked.

## Taking a backup

Against a running instance (works while downloads run):

```sh
GONZBD_BACKUP_PASSWORD='admin password' gonzbd backup -url http://localhost:8080 -user admin -o gonzbd-backup.tar.gz
```

The password comes from the environment, never from a flag. Under a base path,
include it (`-url http://host:8080/gonzbd`); the command signs in at the server's
login route and calls `POST /api/v1/backup`, which can also be used directly
from a script or the UI (it needs a session and the CSRF token).

Offline, with gonzbd stopped:

```sh
gonzbd backup -o gonzbd-backup.tar.gz          # uses the state dir from the config or GONZBD_STATE_DIR
```

Offline mode takes the state directory lock; if an instance holds it, the
command refuses and tells you to use `-url`.

In a container, run these inside it (`docker compose exec`, and `docker compose
run --rm --no-deps gonzbd restore ...` for the offline restore); the exact
commands, tested against the image, are in
[operations.md](operations.md#6-backup-and-restore). Upgrades and rollback
limits, which depend on a backup, are in
[operations.md](operations.md#9-upgrades).

## Before an upgrade

On the first start of a version that differs from the one that last ran
against the database, gonzbd writes a backup of the database as the old
version left it, **before any migration runs**. It is listed as "Before
upgrade" under Settings, Backup and import, is named `pre-upgrade-<UTC time
stamp>.tar.gz` in `<state_dir>/backups`, and its manifest names the version
that made the data. A database from before gonzbd recorded its version counts
as an upgrade (the manifest then says `unknown`). A new database, and a restart
of the same version, write nothing.

If this backup cannot be written (a full disk, say), gonzbd logs the error and
carries on starting: an upgrade that cannot be backed up still has to come up.
Pruning removes only nightly backups, so the "Before upgrade" ones stay until
you delete them. To go back, stop gonzbd, start the old image and restore that
backup (see Restoring).

## Restoring

Restore is offline. Stop gonzbd, then:

```sh
gonzbd restore gonzbd-backup.tar.gz
```

Restore:

1. refuses while an instance runs (it holds `<state_dir>/gonzbd.lock`);
2. extracts the database next to the target and verifies the manifest, the
   SHA-256 of the database, SQLite's integrity check and the schema version
   (an archive from a newer gonzbd is refused; an older one is migrated at
   the next start);
3. keeps the previous database as `gonzbd.db.pre-restore` (and any leftover
   `-wal`/`-shm` files as `.pre-restore-wal`/`.pre-restore-shm`; a stale WAL
   is never replayed onto the restored database);
4. renames the verified file over `gonzbd.db`;
5. prints the secrets warning.

Start gonzbd afterwards. At startup it reconciles jobs against the files that
are on disk: a job whose partial files are still in the incomplete directory
resumes from its checkpoints, one whose files are gone is downloaded again.
Restore into a fresh container or host works the same way; the downloaded data
is simply not there and jobs restart.

To undo a restore, stop gonzbd and move `gonzbd.db.pre-restore` back to
`gonzbd.db`.

## Graceful shutdown (related)

On SIGTERM gonzbd turns readiness false, refuses new jobs (503 for uploads,
URL submissions and the SABnzbd add modes; reads keep working), stops the
watched-folder scan, writes a final checkpoint for every running download,
cancels worker processes (SIGTERM, then SIGKILL of the whole process group
after a grace period) and closes the database. `shutdown_timeout` (default
`30s`, env `GONZBD_SHUTDOWN_TIMEOUT`) bounds the wait; set the container
`stop_grace_period` above it.
