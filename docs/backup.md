# Backup and restore

gonzbd keeps everything it persists in one SQLite database, `gonzbd.db` in the
state directory (`state_dir`, `/config` in the container). A backup is a
consistent copy of that database. Downloaded files, incomplete files and logs
are not part of a backup.

## What a backup contains

- Settings, categories, schedules and the other runtime settings.
- Usenet servers (name, host, port, user) and the API key records.
- The admin account and other users (the password hash, not the password).
- Jobs, download checkpoints and history.
- The secrets, in one separately encrypted entry (`secrets.enc`): server
  passwords, API key values and the like. Every backup has it.

Signed-in sessions are removed from the copy: restoring a backup signs every
browser out.

## Secrets

Every backup holds the secrets, encrypted, so a restore brings back a working
instance (GONZBD-161, proposed GONZBD-ADR-15). These columns are the secrets;
their values are blanked in the database snapshot (and the snapshot is
compacted, so no old value is left in free pages) and written to
`secrets.enc`:

- server passwords, API keys (main and NZB-only), the tokens, API keys and signing secrets of integrations,
  named secrets for custom webhook headers, notification channel configuration (it can hold a
  token or SMTP password), the archive password of a job, the TOTP secret of a
  user, the web push private key, the outbound and news server proxy URLs, and each server's own proxy
  URL (they can carry credentials).

Password hashes are one-way and stay in the database. Masking in the UI is not
encryption, and the database itself is not encrypted: everything that is not
in the list above is in the archive as written.

### The backup key

gonzbd keeps a **backup key**: 32 random bytes in `backup.key` in the state
directory, beside the database and never inside it. It is created on the first
start (mode 0600), kept across restarts, and never changed by gonzbd. A file
named `backup.key` that is not 32 bytes stops the start instead of being
overwritten: replacing it would lose the secrets of every backup made with it.

Every backup, automatic or on request, seals `secrets.enc` with it unless you
choose a passphrase for that one backup: the nightly backup, the backup before
an upgrade (the key file is outside the database, so it is there before any
migration), before an import and before a restore, and Back up now. The
manifest names the key by its **key id**, the first 8 bytes of SHA-256 over the
key as hex, which reveals nothing about the key.

- The payload is sealed with **AES-256-GCM** (authenticated encryption, random
  nonce per backup) directly under the key, and bound to the checksum of that
  backup's database so it cannot be moved to another archive.
- The entry is versioned (`secrets.format`), and so is the archive
  (`format_version` 3, which adds `secrets.sealing` and `secrets.key_id`).

**Showing the key.** Settings, Backup and import, Backup key shows the key id
always and the key itself only after the admin signs in again (the current
password, plus a two-factor code when the account has one on; a wrong answer is
a 403 and counts against the account like a wrong sign-in). The key can then be
copied or downloaded as a text file. It is 64 hexadecimal characters; the API
is `POST /api/v1/backups/key`. Showing the key is written to the audit log by
key id; the key is never logged.

**Keep a copy of the key somewhere other than this server**, such as a password
manager. Someone holding both the state directory and a backup can read the
secrets in it: the key protects backups copied away from the instance, not the
instance's own disk, which holds the same secrets in the database. And if the
key and the state directory are lost together, the secrets in every backup not
sealed with a passphrase are lost; everything else in them still restores.

### Sealing with a passphrase instead

Back up now has "Seal with a passphrase instead" (twice, at least 8
characters), for a backup you will restore on another machine without moving
the key. The key then comes from the passphrase with **argon2id** (64 MiB, 3
passes, 4 lanes, a random 16-byte salt per backup); the parameters are stored
in the manifest, bounded when read so a hostile manifest cannot ask for
unbounded memory or time. The passphrase is used for that one request. It is
never stored, never written to a log or a setting, and cannot be recovered:
**a backup whose passphrase is lost has lost its secrets**.

### Restoring secrets

- **On the same instance**, a backup sealed with its backup key restores the
  secrets without asking: the restore dialog says so.
- **On another instance**, paste the backup key (field "Backup key for
  secrets" in the restore dialog; `GONZBD_BACKUP_KEY` for `gonzbd restore`) or,
  for a backup sealed with a passphrase, the passphrase (field "Passphrase for
  secrets"; `GONZBD_BACKUP_PASSPHRASE`). The key is the 64 hexadecimal
  characters shown in Settings (case and surrounding space do not matter). A
  wrong key or passphrase stops the restore before anything pauses, is backed
  up or replaced, and says so on the field.
- **With neither**: everything else is restored. For every server, key,
  channel and so on that exists both in the backup and in the running
  instance, the instance keeps its current secret; one only the backup has
  comes back with a blank secret (a server without a password, an API key
  generated again on first use). Restoring onto a fresh instance without the
  key therefore leaves servers to re-enter. A user's TOTP secret is among
  those: it comes back off, so set it up again.
- A backup made before GONZBD-161 still restores. A format 2
  archive has its secrets sealed with a passphrase, or none at all (one made
  without), and restores as before. A format 1 archive holds its secrets in the
  clear and is restored as it always was; the dialog says so. These older
  archives hold no `key_id`, so the backup key does not open them.

The setting `backup_include_secrets` of GONZBD-156 is no longer used: it is
still read without effect, and the API still accepts `include_secrets` and
ignores it.

## Backup folder

Backups are kept in `<state_dir>/backups` unless you choose another folder
under Settings, Backup and import, Folder (stored; API `folder` in
`PUT /api/v1/settings/backup`; empty goes back to the default). The folder must
be an absolute path, writable (gonzbd creates it, mode 0700, and checks by
writing a file) and **not the incomplete or complete folder or inside one**
(symlinks are resolved), so a backup is never mistaken for downloaded data or
removed with it. A folder that is refused is not stored and changes nothing.

Backups already made stay in the old folder: the list shows the current folder
only, and pruning touches only that one. The backup before an upgrade runs
before the web UI exists; it uses the stored folder if it works and the
default otherwise. If the stored folder does not work at start-up (an
unmounted volume), gonzbd logs it and uses the default; the setting is left
for you to fix.

## Format

A `.tar.gz` with these entries:

| entry           | content                                                                                                                                                                                                                                                                                            |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `manifest.json` | `format`, `format_version` (3), `app_version`, `schema_version`, `created_at`, `contains_secrets` (true only for a format 1 archive), `secrets` (`sealing`: `key` with its `key_id`, or `passphrase` with the key derivation parameters; the cipher and nonce), `db_file`, `db_bytes`, `db_sha256` |
| `gonzbd.db`     | the database snapshot, secrets blanked                                                                                                                                                                                                                                                             |
| `secrets.enc`   | the encrypted secrets                                                                                                                                                                                                                                                                              |

The snapshot comes from SQLite's online backup API (not a file copy), taken
through one read transaction: it is the committed state at one instant, WAL
included, and writers and downloads are not paused. The manifest is written
after the snapshot has been integrity-checked. Format 1 archives (two entries,
secrets inside the database) and format 2 archives are still read.

## Taking a backup

Against a running instance (works while downloads run):

```sh
GONZBD_BACKUP_PASSWORD='admin password' gonzbd backup -url http://localhost:8080 -user admin -o gonzbd-backup.tar.gz
```

The password comes from the environment, never from a flag. Under a base path,
include it (`-url http://host:8080/gonzbd`); the command signs in at the server's
login route and calls `POST /api/v1/backup`, which can also be used directly
from a script or the UI (it needs a session and the CSRF token). The archive
holds the secrets sealed with the backup key; add
`GONZBD_BACKUP_PASSPHRASE='...'` (also from the environment) to seal them with
that passphrase instead.

Offline, with gonzbd stopped:

```sh
gonzbd backup -o gonzbd-backup.tar.gz          # uses the state dir from the config or GONZBD_STATE_DIR
```

Offline mode takes the state directory lock; if an instance holds it, the
command refuses and tells you to use `-url`. It seals the secrets with the
backup key in that state directory (creating it if there is none).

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
# a backup of another instance: GONZBD_BACKUP_KEY='<64 hex characters>' gonzbd restore gonzbd-backup.tar.gz
# sealed with a passphrase: GONZBD_BACKUP_PASSPHRASE='...' gonzbd restore gonzbd-backup.tar.gz
```

A backup made by the instance whose state directory you restore into opens
with the `backup.key` there; no variable is needed. (The running UI also
restores a stored backup without stopping gonzbd: Settings, Backup and import,
Restore. See Secrets above for the key and the passphrase.)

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
5. says whether the secrets were restored, kept from the old database, or
   (a format 1 archive) warns that the archive held them in the clear.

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
