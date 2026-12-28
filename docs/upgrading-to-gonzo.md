# Upgrading to Gonzo

Gonzo was called gonzbd until version 0.19.0. This page moves an existing install to Gonzo and
keeps its data: users, settings, queue, history and API keys. It is a clean break: the old names
are not accepted next to the new ones, so each step below is needed once. Plan about ten
minutes. The Sonarr, Radarr and qBittorrent client settings do not change (see step 8).

## Before you start

- Note the image tag you run today, so that you can go back to it.
- Find the state directory (`/config` in the container; the folder with `gonzbd.db`).
- Have the list of your `GONZBD_*` variables ready (compose file, environment file, Kubernetes
  config map, Unraid or TrueNAS app settings).

## Steps

1. **Stop the old container and wait for it to exit.** A clean stop writes the final checkpoints.
   For Compose, `docker compose stop`; for Kubernetes, scale the deployment to 0.

2. **Copy the state directory.** This is your way back. With the container stopped:

   ```sh
   cp -a /path/to/config /path/to/config.before-gonzo
   ```

3. **Rename the database.** Gonzo opens `gonzo.db`; it does not look for `gonzbd.db` and does
   not rename it for you. In the state directory:

   ```sh
   mv gonzbd.db gonzo.db
   mv gonzbd.db-wal gonzo.db-wal 2>/dev/null   # only present after an unclean stop
   mv gonzbd.db-shm gonzo.db-shm 2>/dev/null
   rm -f gonzbd.lock
   ```

   Keep the owner and mode of the file (the user the container runs as must own it). Without
   this step Gonzo starts with an empty database and asks you to set up an admin account; stop
   it and rename the file, nothing is lost.

4. **Change the image.** The image is now `ghcr.io/piwi3910/gonzo` (it was
   `ghcr.io/piwi3910/gonzbd`) and its entry point is `/usr/local/bin/gonzod`. The volumes
   (`/config`, `/downloads`), the port and the user are unchanged.
   - Compose: change `image:` and any `healthcheck` that names the binary. **Keep your volumes.**
     Compose prefixes named volumes with the project name, so a new `name:` makes new, empty
     volumes. Keep `name: gonzbd` in your own file (or run with `-p gonzbd`), or point the
     services at your existing volumes with `external: true`.
   - Kubernetes: change the image. Keep your existing namespace and PersistentVolumeClaim names;
     the example manifests in `deploy/kubernetes` use new names, which would create empty volumes
     for an install that applies them as they are.
   - A command that you run yourself changes from `gonzbd <command>` to `gonzod <command>` (for
     example `gonzod reset-password`, `gonzod backup`).

5. **Rename the environment variables.** Replace the prefix `GONZBD_` with `GONZO_` in every
   variable you set, and remove the old ones:

   | Old                                                                     | New                                       |
   | ----------------------------------------------------------------------- | ----------------------------------------- |
   | `GONZBD_LISTEN`                                                         | `GONZO_LISTEN`                            |
   | `GONZBD_STATE_DIR`                                                      | `GONZO_STATE_DIR`                         |
   | `GONZBD_TEMP_DIR`                                                       | `GONZO_TEMP_DIR`                          |
   | `GONZBD_INCOMPLETE_DIR`                                                 | `GONZO_INCOMPLETE_DIR`                    |
   | `GONZBD_COMPLETE_DIR`                                                   | `GONZO_COMPLETE_DIR`                      |
   | `GONZBD_WATCH_DIR`                                                      | `GONZO_WATCH_DIR`                         |
   | `GONZBD_CONFIG`                                                         | `GONZO_CONFIG`                            |
   | `GONZBD_API_KEY`                                                        | `GONZO_API_KEY`                           |
   | `GONZBD_NZB_KEY`                                                        | `GONZO_NZB_KEY`                           |
   | `GONZBD_API_RATE`                                                       | `GONZO_API_RATE`                          |
   | `GONZBD_API_BURST`                                                      | `GONZO_API_BURST`                         |
   | `GONZBD_BASE_URL`                                                       | `GONZO_BASE_URL`                          |
   | `GONZBD_PUBLIC_URL`                                                     | `GONZO_PUBLIC_URL`                        |
   | `GONZBD_TRUSTED_PROXIES`                                                | `GONZO_TRUSTED_PROXIES`                   |
   | `GONZBD_TRUSTED_ORIGINS`                                                | `GONZO_TRUSTED_ORIGINS`                   |
   | `GONZBD_SECURE_COOKIE`                                                  | `GONZO_SECURE_COOKIE`                     |
   | `GONZBD_LOG_LEVEL`                                                      | `GONZO_LOG_LEVEL`                         |
   | `GONZBD_LOG_FORMAT`                                                     | `GONZO_LOG_FORMAT`                        |
   | `GONZBD_METRICS`                                                        | `GONZO_METRICS`                           |
   | `GONZBD_PROFILING`                                                      | `GONZO_PROFILING`                         |
   | `GONZBD_MEMORY_BUDGET`                                                  | `GONZO_MEMORY_BUDGET`                     |
   | `GONZBD_MIN_FREE_INCOMPLETE`                                            | `GONZO_MIN_FREE_INCOMPLETE`               |
   | `GONZBD_MIN_FREE_COMPLETE`                                              | `GONZO_MIN_FREE_COMPLETE`                 |
   | `GONZBD_SHUTDOWN_TIMEOUT`                                               | `GONZO_SHUTDOWN_TIMEOUT`                  |
   | `GONZBD_FSYNC_LAG`                                                      | `GONZO_FSYNC_LAG`                         |
   | `GONZBD_REPAIR_WORKERS`                                                 | `GONZO_REPAIR_WORKERS`                    |
   | `GONZBD_EXTRACT_WORKERS`                                                | `GONZO_EXTRACT_WORKERS`                   |
   | `GONZBD_WORKER_NICE`                                                    | `GONZO_WORKER_NICE`                       |
   | `GONZBD_MAX_EXTRACT_DEPTH`                                              | `GONZO_MAX_EXTRACT_DEPTH`                 |
   | `GONZBD_DIRECT_UNPACK`                                                  | `GONZO_DIRECT_UNPACK`                     |
   | `GONZBD_CLEANUP_ARCHIVES`                                               | `GONZO_CLEANUP_ARCHIVES`                  |
   | `GONZBD_URL_FETCH_ALLOW_PRIVATE`                                        | `GONZO_URL_FETCH_ALLOW_PRIVATE`           |
   | `GONZBD_BACKUP_KEY`                                                     | `GONZO_BACKUP_KEY`                        |
   | `GONZBD_BACKUP_PASSPHRASE`                                              | `GONZO_BACKUP_PASSPHRASE`                 |
   | `GONZBD_BACKUP_PASSWORD`                                                | `GONZO_BACKUP_PASSWORD`                   |
   | `GONZBD_PLUGIN_SECRET` (a remote plugin service)                        | `GONZO_PLUGIN_SECRET`                     |
   | `GONZBD_PLUGIN_SIGNING_KEY` (`gonzod plugin sign`)                      | `GONZO_PLUGIN_SIGNING_KEY`                |
   | `GONZBD_IMAGE`, `GONZBD_PORT`, `GONZBD_USER` (the example compose file) | `GONZO_IMAGE`, `GONZO_PORT`, `GONZO_USER` |

   `PUID` and `PGID` are unchanged. A variable left under the old name is not read: Gonzo
   logs one error for each at startup that names the variable to use, and goes on with the
   default or the stored value. Rename `GONZBD_API_KEY` and `GONZBD_NZB_KEY` too, or the keys
   that you set from the environment are no longer applied (the keys stored in the database
   stay valid).

6. **Start Gonzo and check the log.** Sign in again: the session cookie has a new name, so
   every browser signs in once, and each browser starts with the default theme and language.
   Your users, servers, categories, queue and history are there. An instance name that is still
   the old default (`gonzbd`) is renamed to `Gonzo` at startup; a name you chose stays. Then make a backup
   (see [Backup and restore](backup.md)): Gonzo restores only backups that it made (format `gonzo-backup`, database
   `gonzo.db`), so backups of 0.19.0 and earlier can be restored only with the old image.
   Keep the old image and the copy from step 2 until a new backup exists.

7. **Change what talks to the old names.**
   - Prometheus, Grafana and alerts: every metric starts with `gonzo_` instead of `gonzbd_`
     (`gonzo_active_downloads`, `gonzo_network_bytes_total`, and so on). Change the queries and
     the alert rules, and import the dashboard `deploy/grafana/gonzo.json` again: its uid is
     `gonzo` now. Old series stay in Prometheus until they expire.
   - Webhook receivers: the headers are `X-Gonzo-Signature`, `X-Gonzo-Event` and
     `X-Gonzo-Delivery` (they were `X-Gonzbd-...`). A receiver that checks the signature
     header must read the new name. Remote plugins also receive `X-Gonzo-Plugin`.
   - Home Assistant, Node-RED and the event bus: the events are `gonzo_<trigger>`, for example
     `gonzo_job_completed`. MQTT settings that you saved keep their client id and base topic; a
     new setup defaults to `gonzo`. Home Assistant lists the discovered device as a new one,
     because its identifier starts with `gonzo_`.
   - MCP clients: the server is named `gonzo`; run `claude mcp add` again, or rename the entry.
   - Scripts that run `gonzbd`, use the binary path `/usr/local/bin/gonzbd`, read
     `X-Gonzbd-Backup-*` headers, or download `gonzbd-backup-*.tar.gz` files.
   - The browser extension: Firefox sees a new add-on (`gonzo-extension@piwi3910.github.io`).
     Remove the old extension, install the new build from the release and enter the Gonzo
     address and API key again. A Chrome or Edge extension that you loaded unpacked is replaced
     the same way.
   - Plugins: the manifest is `gonzo-plugin.json` with the field `min_gonzo`, a WebAssembly
     plugin imports the module `gonzo`, and the interface script is `gonzo-ui.js`. A plugin built
     for 0.19.0 or earlier does not load: it is listed as invalid. Rebuild it with the SDK of this
     version and sign it again, or install its new release.

8. **Check that the apps that use Gonzo did not change.** These addresses and keys stay as they
   were, so Sonarr, Radarr, Prowlarr and qBittorrent clients keep working without a change:
   - the SABnzbd API at `/sabnzbd/api` and `/api`, with the same main and NZB-only API keys;
   - the qBittorrent API at `/api/v2`, signing in with an API key (the separate qBittorrent password is gone, see the [changelog](changelog.md));
   - the JSON API at `/api/v1`, its tokens and the paths of the web UI, including a base URL.

   Send a test download from Sonarr or Radarr to confirm.

## Leftover files

- `gonzbd-*` and `.gonzbd-*` files and folders in the temp directory, the incomplete directory
  or next to output (for example `.gonzbd-staging-*` and `.gonzbd-dulinks`) were made by the old
  version. Gonzo recognises only `gonzo-*` and `.gonzo-*` as its own, so it does not clean these
  up. Delete them when no job uses them.
- `gonzbd.db.pre-restore`, if present, is a copy from an earlier restore. Keep it or delete it.
- The default temp directory is `/tmp/gonzo` now. The image sets `GONZO_TEMP_DIR=/downloads/tmp`,
  so a container is not affected.

## Go back

Stop Gonzo, restore the copy of the state directory from step 2, and start the old image with the
old variables. Do not rename `gonzo.db` back: a database that Gonzo has opened can have been
migrated to a newer schema than the old version knows.
