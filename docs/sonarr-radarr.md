# Using gonzbd with Sonarr and Radarr

gonzbd presents the part of the SABnzbd API that Sonarr v4 and Radarr v5 use,
so you add it to them as a **SABnzbd** download client. It is a compatibility
layer, not full SABnzbd parity: the modes supported are inventoried in
[compatibility.md](compatibility.md#6-sabnzbd-api-internalsabapi), and the
result of running real Sonarr and Radarr against gonzbd, including their
versions, is in [compatibility-matrix.md](compatibility-matrix.md).

## 1. In gonzbd

1. Add at least one Usenet server (Servers).
2. Create a category for each application, in Settings, **Categories**: for
   example `tv` for Sonarr and `movies` for Radarr. A category has a
   destination folder (a path inside the complete directory; empty means the
   complete directory itself, for example `tv` gives
   `/downloads/complete/tv`), a default priority and a post-processing level
   (the default repairs, extracts and removes archives after publication).
3. Copy the **main API key** from Settings, **API keys** (reveal, then copy).
   The NZB-only key is not for this: it can only add jobs, and Sonarr/Radarr
   also read the queue and history.

## 2. In Sonarr / Radarr

Settings, Download Clients, add **SABnzbd**:

| Field               | Value                                                                                                                                                              |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Name                | `gonzbd`                                                                                                                                                           |
| Host                | The container name or address Sonarr/Radarr can reach, for example `gonzbd` on the same Docker network                                                             |
| Port                | `8080` (the container port, or your published port when connecting from outside Docker)                                                                            |
| Use SSL             | Off for the direct connection; on only if you connect through an HTTPS reverse proxy                                                                               |
| URL Base            | Empty by default (`/api` is used). With `GONZBD_BASE_URL=/gonzbd`, set `/gonzbd`. `sabnzbd` (or `/gonzbd/sabnzbd`) also works, as gonzbd serves `/sabnzbd/api` too |
| API Key             | The main API key                                                                                                                                                   |
| Username / Password | Leave empty; gonzbd does not support SABnzbd's `ma_username` login                                                                                                 |
| Category            | `tv` in Sonarr, `movies` in Radarr (the category you created, spelled the same)                                                                                    |
| Priority            | Per your preference (Low, Normal, High, Force map to -1, 0, 1, 2)                                                                                                  |

Press **Test**. A passing test means the key is right and gonzbd answers the
`version` and `get_config` calls. Leave **Remove Completed** and **Remove
Failed** enabled in Sonarr/Radarr (Completed/Failed Download Handling) so
history does not pile up on the gonzbd side; gonzbd itself also applies the
history retention you configure in Settings.

The category field matters: when it is empty, jobs are filed under the
default category `*`, which Sonarr/Radarr compare against. A category name
gonzbd does not know falls back to the default category.

## 3. Paths: Sonarr and Radarr must see the output

When a download is complete, gonzbd reports the folder it published (under
`/downloads/complete/...` in its own filesystem) to Sonarr/Radarr, which then
import from that path. For this to work, **the path must exist in the
Sonarr/Radarr container too**, with the same files in it.

Preferred: mount the same host directory at the same container path in all
three containers.

```yaml
services:
  gonzbd:
    volumes:
      - /srv/media/downloads:/downloads
  sonarr:
    volumes:
      - /srv/media/downloads:/downloads
      - /srv/media/tv:/tv
  radarr:
    volumes:
      - /srv/media/downloads:/downloads
      - /srv/media/movies:/movies
```

Putting downloads and the media library under one mount (for example
`/srv/media:/data` in every container) also lets Sonarr/Radarr hardlink
instead of copy on import. That is a Sonarr/Radarr feature and needs one
filesystem.

If the paths cannot be the same, define a **Remote Path Mapping** in
Sonarr/Radarr (Settings, Download Clients, Remote Path Mappings):

| Field       | Value                                                                          |
| ----------- | ------------------------------------------------------------------------------ |
| Host        | The same host name you entered for the download client                         |
| Remote Path | The path as gonzbd sees it, with a trailing slash: `/downloads/complete/`      |
| Local Path  | The same folder as Sonarr/Radarr sees it, for example `/data/usenet/complete/` |

Permissions: Sonarr/Radarr need read access to the output, and write access if
you want them to move instead of copy or to delete the source. Run them with
the same UID/GID as gonzbd, or in a shared group (see ownership in
[operations.md](operations.md#ownership)).

## 4. What shows up where

While a job downloads it is in gonzbd's queue and in Sonarr/Radarr's activity
queue. PAR2 verification, repair, extraction and publication are shown to
the applications as part of history with the statuses `Verifying`,
`Repairing`, `Extracting` and `Moving`, so they wait; only `Completed` is
imported and `Failed` triggers their failed-download handling (with a
failure message from gonzbd). The message is SABnzbd's wording with a stable
reason code in brackets at the end, for example `Unpacking failed, archive
requires a password [unpack.password_missing]`, so the application's history
tells why a release failed; the codes are on the
[troubleshooting page](troubleshooting.md). A full disk is the exception: gonzbd
sends SABnzbd's own phrase for it without a code, which both applications show
as a warning and do not blocklist, since the release itself was fine. The suite
(`test/arr`) fails three releases with three codes and checks that Sonarr and
Radarr mark each download failed, blocklist it and search again. A job paused because the disk is below the free
space floor appears as `Paused`; the reason is visible in the gonzbd UI.
Status mapping details are in
[compatibility.md](compatibility.md#63-status-mapping).

### Notify on completion (per job)

Sonarr and Radarr only poll gonzbd's history; nothing is pushed to them. Each
job has a "Notify on completion" switch (job detail, Post-processing; on by
default, also `notify_on_completion` on `PATCH /api/v1/jobs/{id}`). Its only
effect is on that poll: with the switch off, the job is left out of the history
list as soon as it is `Completed`, so the application never sees it finish and
does not import it. The job still downloads, repairs and publishes, and it
stays in gonzbd's own History; failed and cancelled jobs are always listed, so
failure handling is not affected. Switching it on again (also for a finished
job) lists the job at the next poll. An application that sees a download vanish
from its queue without a history entry may report it as removed; that is why
the default is on.

## 5. Troubleshooting

| Symptom                                                           | Likely cause                                                                                            |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| Test fails: API key incorrect                                     | The NZB-only key was used, or the key was regenerated in gonzbd                                         |
| Test fails: connection refused / timeout                          | Wrong host or port, containers not on one network, or `GONZBD_BASE_URL` set without matching URL Base   |
| Import fails: "No files found are eligible" / path does not exist | Sonarr/Radarr do not see the output path: mount it identically or add a Remote Path Mapping             |
| Download sits in "Paused"                                         | Disk below `min_free_incomplete` (Settings, Storage) or downloads are paused/scheduled                  |
| Nothing is picked up from a category folder                       | The category in Sonarr/Radarr is spelled differently from the one in gonzbd                             |
| Import works but the original is gone                             | Sonarr/Radarr moved the files, as configured; hardlinking needs downloads and library on one filesystem |
