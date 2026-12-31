# Backup and restore

Gonzo keeps everything it persists in one SQLite database, `gonzo.db` in the
state directory (`state_dir`, `/config` in the container). A backup is a
consistent copy of that database. Downloaded files, incomplete files and logs
are not part of a backup.

## What a backup contains

- Settings, categories, schedules and the other runtime settings, including the
  [debrid routing rules](usage.md#debrid-services).
- Usenet servers (name, host, port, user) and the API key records.
- The admin account and other users (the password hash, not the password).
- Jobs, download checkpoints and history.
- The secrets, in one separately encrypted entry (`secrets.enc`): server
  passwords, API key values and the like. Every backup has it. The credentials
  of the remote destinations are among them.
- The remote destinations themselves (where, how often, retention), without
  their credentials in the snapshot.
- The plugins (GONZBD-199): the files of each plugin folder as the entries
  `plugins/<id>/...` (plain files only, no links), and in the snapshot their key-value
  storage, state, install records and trusted keys. See [Plugins in
  backups](plugins.md#plugins-in-backups).

Signed-in sessions are removed from the copy: restoring a backup signs every
browser out.

## Secrets

Every backup holds the secrets, encrypted, so a restore brings back a working
instance (GONZBD-161, proposed GONZBD-ADR-15). These columns are the secrets;
their values are blanked in the database snapshot (and the snapshot is
compacted, so no old value is left in free pages) and written to
`secrets.enc`:

- server passwords, API keys (main and NZB-only), the tokens, API keys and signing secrets of integrations,
  named secrets for custom webhook headers, the credentials of the backup destinations and of the remote sources of remote file downloads (SFTP, FTP, SMB and WebDAV passwords, an SSH private key, an S3 secret key), notification channel configuration (it can hold a
  token or SMTP password), the archive password of a job, the TOTP secret of a
  user, the web push private key, the outbound, news server and torrent SOCKS5 proxy URLs, the DNS provider credential of the HTTPS certificate (DNS-01), and each server's own proxy
  URL (they can carry credentials), the signing secret of a remote plugin and the address a plugin was installed from,
  and, for web file downloads, the address of each download and the mirrors of a Metalink download (they can carry a login or a token) and the headers and cookie stored per site, and, for torrents, the magnet link or `.torrent` file of each torrent job and the tracker list a person made of it (they can carry a tracker passkey), and, for debrid services, the API token of each account and what a debrid job sent to its service (a magnet link, a `.torrent` file or a hoster link can carry a tracker passkey or a token).

Password hashes are one-way and stay in the database. Masking in the UI is not
encryption, and the database itself is not encrypted: everything that is not
in the list above is in the archive as written.

### The backup key

Gonzo keeps a **backup key**: 32 random bytes in `backup.key` in the state
directory, beside the database and never inside it. It is created on the first
start (mode 0600), kept across restarts, and never changed by Gonzo. A file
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
always, and the key itself when the admin clicks Show backup key, for as long
as they are signed in: no password or two-factor code is asked again. The key
can then be copied or downloaded as a text file. It is 64 hexadecimal
characters; the API is `POST /api/v1/backups/key`, which needs an admin's
browser session and its CSRF token (a bearer token or API key does not get the
key). Showing the key is written to the audit log by key id; the key is never
logged.

**Keep a copy of the key somewhere other than this server**, such as a password
manager. Someone holding both the state directory and a backup can read the
secrets in it: the key protects backups copied away from the instance, not the
instance's own disk, which holds the same secrets in the database. And if the
key and the state directory are lost together, the secrets in every backup not
sealed with a passphrase are lost; everything else in them still restores.

### Labels

A backup made on request can carry a **label** of at most 40 characters
(letters, digits, dash and underscore), for example `before-0_23`. It is kept
in the manifest, shown in the backup list and returned as `label` by
`GET /api/v1/backups`; `POST /api/v1/backups` takes it as `label`. A label does
not change the kind: the backup stays "manual". About offers Back up now when a
newer release was found and labels the backup `before-<version>`.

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
  secrets" in the restore dialog; `GONZO_BACKUP_KEY` for `gonzod restore`) or,
  for a backup sealed with a passphrase, the passphrase (field "Passphrase for
  secrets"; `GONZO_BACKUP_PASSPHRASE`). The key is the 64 hexadecimal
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

## Automatic backups

Settings, Backup and import, Automatic backups sets a daily backup time
(`nightly_at`, a 24 hour time such as `02:30`, in the server's local time;
empty means no automatic backups, which is the default) and how long automatic
backups are kept (`keep_days`, 1 to 3650, default 14; `GET` and `PUT
/api/v1/settings/backup`). Each is sealed like any other backup. Pruning removes
only the nightly backups older than `keep_days`; manual backups and those made
before an import, a restore or an upgrade stay until you delete them.

## Backup folder

Backups are kept in `<state_dir>/backups` unless you choose another folder
under Settings, Backup and import, Folder (stored; API `folder` in
`PUT /api/v1/settings/backup`; empty goes back to the default). The folder must
be an absolute path, writable (Gonzo creates it, mode 0700, and checks by
writing a file) and **not the incomplete or complete folder or inside one**
(symlinks are resolved), so a backup is never mistaken for downloaded data or
removed with it. A folder that is refused is not stored and changes nothing.

Backups already made stay in the old folder: the list shows the current folder
only, and pruning touches only that one. The backup before an upgrade runs
before the web UI exists; it uses the stored folder if it works and the
default otherwise. If the stored folder does not work at start-up (an
unmounted volume), Gonzo logs it and uses the default; the setting is left
for you to fix.

## Remote destinations

A backup on the disk that holds the database is lost together with it. Settings,
Backup and import, Remote destinations copies every backup to places elsewhere
after it is written (GONZBD-213). Add as many as you like; each has its own
settings, retention and result.

What is uploaded:

- Every backup Gonzo writes: the nightly one, Back up now, the ones before an
  import and before a restore, and the backup before an upgrade when "Also
  upload the backup made before an upgrade" is on for that destination (off by
  default). A backup written before the destination was added is not sent on
  its own; use the upload button on the row to send the newest one, or a named
  one through the API.
- In the main process, in the background, after the backup exists locally and
  with a bounded number of destinations at a time. A slow or unreachable
  destination never delays the backup, start-up or the download pipeline. The
  first round after start-up waits 30 seconds.
- Under a temporary name that is renamed once the file is complete, where the
  protocol allows (folder, SFTP, FTP, SMB, WebDAV); S3 stores an object in one
  request, which is atomic by itself. The size is checked in the destination's
  listing afterwards.
- With retries: three more tries after 5 seconds, 30 seconds and 2 minutes. A
  backup that still failed is tried again at the next round (every 15 minutes,
  with a growing wait of up to 6 hours), and a restart makes up for what was
  missed: what was uploaded is recorded in the database.

The result of the last upload is on the row (uploaded or failed, when, which
file, and the reason when it failed), is an entry in Activity (source
Backup, types `backup.uploaded` and `backup.upload_failed`), and a failure is
the notification event **Backup upload failed** (`backup.upload_failed`) that
channels, webhooks and push devices can subscribe to. It is sent once for each
backup that fails, not at every retry.

### Retention

Per destination: "Keep the newest" N backups and/or "Keep for" D days (empty is
no limit). With both set a backup is kept when either rule keeps it. After a
successful upload Gonzo lists the destination and deletes what falls outside.

Only Gonzo's own backup files are ever deleted: names of the form
`backup-`, `nightly-`, `pre-import-` or `pre-restore-` followed by the UTC time
stamp and `.tar.gz`, exactly as Gonzo names them. Anything else in the place (a
file that looks similar, another tool's file, a folder) is left alone, the
newest backup is always kept, and the backup made before an upgrade
(`pre-upgrade-...`) is never deleted by retention, as it is not locally. The
age is read from the time stamp in the name, not from the file's date, which
copying can change.

### The destinations

| Kind            | Needs                                                                                                                            | Notes                                                                                                                                                                                                |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Folder or mount | An absolute path.                                                                                                                | A local disk, or an NFS or SMB share mounted into the container (below). Not the local backup folder or inside it, and not inside the incomplete or complete folder.                                 |
| SFTP            | Host, port (22), user, a password or a private key (PEM, with its passphrase if encrypted), directory.                           | The host key is pinned (below). Directory is created when missing.                                                                                                                                   |
| FTP and FTPS    | Host, port (21; 990 for implicit TLS), user (empty is anonymous), password, directory, security: none, explicit or implicit TLS. | Certificates are verified against the system roots by default. For a self-signed one, pin its SHA-256 fingerprint; "Do not verify the certificate" exists for a lab and is off by default.           |
| SMB             | Host, port (445), share, domain (optional), user, password, directory.                                                           | SMB 2 and 3 with NTLM, in the process, so no mount is needed. Kerberos is not supported.                                                                                                             |
| S3-compatible   | Endpoint (empty for AWS), region, bucket, prefix, path-style, access key, secret key.                                            | AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 and others. Path-style addressing is what MinIO and most self-hosted stores want; B2 and R2 use it with their endpoint. One object is at most 5 GiB. |
| WebDAV          | The collection's address (http or https), user, password.                                                                        | Created, with its parents, when missing. A server without MOVE is written to directly.                                                                                                               |

Credentials and the pins:

- **Credentials are secrets.** The password, private key, key passphrase and S3
  secret key are in their own column, blanked in the database snapshot of every
  backup and sealed into `secrets.enc` with the backup key like the Usenet
  passwords (see Secrets above). The API shows a set one as `********` and
  keeps it when `********` is sent back; the page masks it; logs, the activity
  log, notification text and the result of a test have the credentials scrubbed
  from them, also when a server echoes them back in an error.
  Restoring a backup onto an instance without its key brings the destinations
  back without their credentials; enter them again.
- **SFTP host key.** The first "Test connection" shows the key the server
  presented as its SHA-256 fingerprint and pins it. From then on a server
  that presents a different key is refused with an explanation, until you test
  again and choose "Pin the new key". A destination cannot be saved before its
  host key is pinned.
- **Test connection** connects, writes a small probe file, reads it back,
  compares it and deletes it, and shows which of the four steps failed and why.
  The probe's name never matches a backup name, so it can never be mistaken for
  one by retention.

### Proxies

S3 and WebDAV are HTTP and go through the outbound proxy (Settings, Network and
proxy) when one is set, and otherwise honour the `HTTP_PROXY` and `HTTPS_PROXY`
environment variables. SFTP, FTP, SMB and a mounted folder connect directly:
their protocols are not carried by an HTTP proxy, so the container needs a
route to them.

S3, WebDAV, SFTP, FTP and SMB look up the name of the destination with the DNS servers and the IPv6 setting of
Settings, Network and proxy (`dns_servers`, `ipv6`). With IPv6 disabled an FTP connection, including its data
connections, uses no IPv6 socket.

### NFS and SMB as a mounted folder

Gonzo runs as an unprivileged user in a container with a read-only root file
system. It cannot mount a file system, so there is no NFS destination of its own
(no maintained pure Go NFS client exists: the only one found,
`vmware/go-nfs-client`, was last changed in 2019), and mounting is left to the
container runtime. Mount the export or share where the container sees it and
choose that folder as a Folder destination.

Docker Compose, NFS through a volume (the host needs no mount):

```yaml
services:
  gonzo:
    volumes:
      - gonzo-backups:/mnt/backups
volumes:
  gonzo-backups:
    driver: local
    driver_opts:
      type: nfs
      o: addr=nas.lan,nfsvers=4,rw
      device: ":/volume1/gonzo-backups"
```

The same for a share with `type: cifs`, `o: addr=nas.lan,username=...,password=...,uid=1000,gid=1000`
and `device: "//nas.lan/backups"` (the CIFS password is then in the compose file; prefer
the SMB destination, which keeps it as a secret). Or mount on the host and
bind-mount the path. The user Gonzo runs as must be able to write there; see
Ownership in the Docker guide.

Kubernetes: a PersistentVolume of the NFS or CSI kind and a claim, mounted in the
pod as an extra volume:

```yaml
apiVersion: v1
kind: PersistentVolume
metadata: { name: gonzo-backups }
spec:
  capacity: { storage: 20Gi }
  accessModes: [ReadWriteMany]
  nfs: { server: nas.lan, path: /volume1/gonzo-backups }
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata: { name: gonzo-backups }
spec:
  accessModes: [ReadWriteMany]
  storageClassName: ""
  volumeName: gonzo-backups
  resources: { requests: { storage: 20Gi } }
```

then add the claim to the pod's `volumes` and mount it at `/mnt/backups`. Keep `/config`
(the database) off NFS: only the backup copies belong there.

### Restoring from a destination

The history icon on a destination's row lists the backups on it (only those named
like Gonzo's backups). Download copies one into the local backup folder, where
it is checked (a gzip archive that begins with a valid manifest) and renamed into
place, and opens the usual restore dialog on it: the comparison with what runs now,
and the backup key or passphrase for its secrets (a backup made by this instance
opens with its own key; one from another instance needs the key pasted, see
Restoring secrets). Restore after a disk loss is the same, on a fresh instance:
add the destination again, download, restore.

The API is `GET /api/v1/backup-destinations`, `POST` and `PUT` to add and change
one, `POST /api/v1/backup-destinations/test`, `POST .../{id}/upload`,
`GET .../{id}/backups` and `POST .../{id}/backups/{name}/fetch`; see
`api/openapi.yaml`.

## Format

A `.tar.gz` with these entries:

| entry           | content                                                                                                                                                                                                                                                                                                                               |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `manifest.json` | `format`, `format_version` (3), `app_version`, `schema_version`, `created_at`, `label` (only when one was given), `contains_secrets` (true only for a format 1 archive), `secrets` (`sealing`: `key` with its `key_id`, or `passphrase` with the key derivation parameters; the cipher and nonce), `db_file`, `db_bytes`, `db_sha256` |
| `gonzo.db`      | the database snapshot, secrets blanked                                                                                                                                                                                                                                                                                                |
| `secrets.enc`   | the encrypted secrets                                                                                                                                                                                                                                                                                                                 |

The snapshot comes from SQLite's online backup API (not a file copy), taken
through one read transaction: it is the committed state at one instant, WAL
included, and writers and downloads are not paused. The manifest is written
after the snapshot has been integrity-checked. Format 1 archives (two entries,
secrets inside the database) and format 2 archives are still read.

## Importing another app's settings

Settings > Backup lists the apps whose settings Gonzo can import: SABnzbd, qBittorrent, NZBGet, Transmission and
JDownloader. Each row opens the import page for that app (preview, apply, rollback, cancel). Only settings are
imported: the queue, partial downloads and history never are.

## Taking a backup

Against a running instance (works while downloads run):

```sh
GONZO_BACKUP_PASSWORD='admin password' gonzod backup -url http://localhost:8080 -user admin -o gonzo-backup.tar.gz
```

The password comes from the environment, never from a flag. Under a base path,
include it (`-url http://host:8080/gonzo`); the command signs in at the server's
login route and calls `POST /api/v1/backup`, which can also be used directly
from a script or the UI (it needs a session and the CSRF token). The archive
holds the secrets sealed with the backup key; add
`GONZO_BACKUP_PASSPHRASE='...'` (also from the environment) to seal them with
that passphrase instead.

Offline, with Gonzo stopped:

```sh
gonzod backup -o gonzo-backup.tar.gz          # uses the state dir from the config or GONZO_STATE_DIR
```

Offline mode takes the state directory lock; if an instance holds it, the
command refuses and tells you to use `-url`. It seals the secrets with the
backup key in that state directory (creating it if there is none).

In a container, run these inside it (`docker compose exec`, and `docker compose
run --rm --no-deps gonzod restore ...` for the offline restore); the exact
commands, tested against the image, are in
[operations.md](operations.md#6-backup-and-restore). Upgrades and rollback
limits, which depend on a backup, are in
[operations.md](operations.md#9-upgrades).

## Before an upgrade

On the first start of a version that differs from the one that last ran
against the database, Gonzo writes a backup of the database as the old
version left it, **before any migration runs**. It is listed as "Before
upgrade" under Settings, Backup and import, is named `pre-upgrade-<UTC time
stamp>.tar.gz` in `<state_dir>/backups`, and its manifest names the version
that made the data. A database from before Gonzo recorded its version counts
as an upgrade (the manifest then says `unknown`). A new database, and a restart
of the same version, write nothing.

If this backup cannot be written (a full disk, say), Gonzo logs the error and
carries on starting: an upgrade that cannot be backed up still has to come up.
Pruning removes only nightly backups, so the "Before upgrade" ones stay until
you delete them. To go back, stop Gonzo, start the old image and restore that
backup (see Restoring).

## Restoring

Restore is offline. Stop Gonzo, then:

```sh
gonzod restore gonzo-backup.tar.gz
# a backup of another instance: GONZO_BACKUP_KEY='<64 hex characters>' gonzod restore gonzo-backup.tar.gz
# sealed with a passphrase: GONZO_BACKUP_PASSPHRASE='...' gonzod restore gonzo-backup.tar.gz
```

A backup made by the instance whose state directory you restore into opens
with the `backup.key` there; no variable is needed. (The running UI also
restores a stored backup without stopping Gonzo: Settings, Backup and import,
Restore. See Secrets above for the key and the passphrase.)

Restore:

1. refuses while an instance runs (it holds `<state_dir>/gonzo.lock`);
2. extracts the database next to the target and verifies the manifest, the
   SHA-256 of the database, SQLite's integrity check and the schema version
   (an archive from a newer Gonzo is refused; an older one is migrated at
   the next start);
3. keeps the previous database as `gonzo.db.pre-restore` (and any leftover
   `-wal`/`-shm` files as `.pre-restore-wal`/`.pre-restore-shm`; a stale WAL
   is never replayed onto the restored database);
4. renames the verified file over `gonzo.db`;
5. says whether the secrets were restored, kept from the old database, or
   (a format 1 archive) warns that the archive held them in the clear.

Start Gonzo afterwards. At startup it reconciles jobs against the files that
are on disk: a job whose partial files are still in the incomplete directory
resumes from its checkpoints, one whose files are gone is downloaded again.
Restore into a fresh container or host works the same way; the downloaded data
is simply not there and jobs restart.

To undo a restore, stop Gonzo and move `gonzo.db.pre-restore` back to
`gonzo.db`.

## Graceful shutdown (related)

On SIGTERM Gonzo turns readiness false, refuses new jobs (503 for uploads,
URL submissions and the SABnzbd add modes; reads keep working), stops the
watched-folder scan, writes a final checkpoint for every running download,
cancels worker processes (SIGTERM, then SIGKILL of the whole process group
after a grace period) and closes the database. `shutdown_timeout` (default
`30s`, env `GONZO_SHUTDOWN_TIMEOUT`) bounds the wait; set the container
`stop_grace_period` above it.
