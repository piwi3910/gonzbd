# Troubleshooting failed jobs

Every job that fails records one **reason code**: a short, stable name for why it
failed, with the numbers that belong to it. The history shows the reason in words
(in every interface language); the APIs carry the code, so a script or another app can act on
it without reading text.

The set of codes is closed. A code is only ever added: it is never renamed or
removed (the [API policy](api.md#native-api)), so a script may switch on one.

## Where the code appears

- **Interface**: the job's detail in the history shows the reason and its code.
- **Native API**: a failed job has `failure: {code, params, text}` (`GET /api/v1/jobs/{id}`
  and the job events). A history row has it as `failure.detail`, next to the older
  `failure.code` (a coarser code such as `articles_missing`), `failure.reason` and the
  job's `explanation`, which keep their text. `params` holds the numbers the text
  names, for example `missing` and `total`. See `FailureReason` in the
  [API reference](api-reference.md).
- **SABnzbd API**: the `fail_message` of a failed history slot is SABnzbd's own wording
  where it has one, followed by the code in brackets, for example
  `Unpacking failed, archive requires a password [unpack.password_missing]`. Only the
  text of `fail_message` differs from before; the shape of the answer does not.

## How Sonarr and Radarr react

Sonarr and Radarr treat a history slot with status `Failed` as a failed download: they
remove it from the download client, add the release to their blocklist and, with
_Redownload failed_ on, search again. They read `fail_message` in one place only. In
`Sabnzbd.cs` (Sonarr v4 and Radarr v5):

```csharp
if (sabHistoryItem.FailMessage.IsNotNullOrWhiteSpace() &&
    sabHistoryItem.FailMessage.Equals("Unpacking failed, write error or disk is full?", StringComparison.InvariantCultureIgnoreCase))
{
    historyItem.Status = DownloadItemStatus.Warning;
}
else
{
    historyItem.Status = DownloadItemStatus.Failed;
}
```

So a full disk is a **warning**, not a failure: the release is not blocklisted and no new
search starts, because the release was fine. gonzbd sends exactly that text, with no code
in brackets, for the three disk-full codes (`download.disk_full`, `unpack.disk_full`,
`publish.disk_full`). Their code is in the native API. Every other reason is a failure,
and the code in brackets lets you tell them apart in the app's history and logs.

## Output that is not imported

A job marked **Not imported** in History finished, was extracted and published, and its
folder is still in the complete folder after the time you set (see
[Output nobody imported](usage.md#output-nobody-imported)). gonzbd did nothing wrong
with the job; the app that added it did not take the files. The usual causes:

- **A BR-DISK release.** A full Blu-ray disc copy holds a disc structure (a `BDMV`
  folder or an ISO) instead of one video file, and it is the most common leftover. The
  app marks such a download "import blocked" and gives the reason in its Activity,
  Queue page. Remove the release in the app, blocklist it, and delete the files from
  History with **Delete files**.
- **The quality profile.** The release is of a quality the profile does not accept
  (an upgrade that is not wanted, a quality that is not in the profile, a size
  outside the limits), so the app leaves it in its queue. Open the app's Activity,
  Queue, read the reason, then fix the profile or import by hand.
- **Path mapping.** The app and gonzbd see the folder at different paths and the app
  cannot read what gonzbd reports. Set a remote path mapping in the app's download
  client settings (for example gonzbd's `/downloads/complete` to the app's
  `/data/complete`), and check that the app's user can read the folder.
- **The app does not remove completed downloads.** With "Remove completed" off in the
  app, it imports (or hard-links) the files and leaves the job in the history, so
  the output stays and the job is marked. Turn the setting on, or delete the files
  yourself.
- **The category.** The job's category is not the one the app polls, so the app never
  lists it. Check the category in the app's download client settings and in
  Settings, Storage and categories.

The warning never removes anything. Set `unimported_after_minutes` to 0 to switch it off.

## The codes

### Adding the NZB

| Code                   | Meaning                                                         | What to do                                                                                                     |
| ---------------------- | --------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| `intake.duplicate`     | A download with the same content or name exists: {original}.    | The download already exists. Add it with duplicates allowed, or change the duplicate action of its category.   |
| `intake.fetch_failed`  | The NZB could not be fetched from its URL.                      | Open the URL yourself. Check that the indexer link and its API key are still valid, then add the job again.    |
| `intake.nzb_empty`     | The NZB lists no files.                                         | The NZB lists no files. The indexer removed the release; search for another one.                               |
| `intake.nzb_invalid`   | The NZB is not valid or uses something gonzbd does not support. | The file is not an NZB gonzbd can read. Download it again from the indexer; a single NZB per URL is supported. |
| `intake.nzb_too_large` | The NZB is larger than the size limit.                          | The NZB is larger than the limit. Raise the limit in Settings, Downloads, or pick another release.             |

### Downloading

| Code                           | Meaning                                                                                                             | What to do                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `download.articles_missing`    | {missing} of {total} articles are missing on every server and no recovery data covers them.                         | Articles are gone from every server and no PAR2 data covers them. Search for another release; adding a server with longer retention or a different backbone can help.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `download.cannot_complete`     | {missing} of {total} articles are missing on every server and the job cannot be completed, so it was stopped early. | Articles are gone from every server and no PAR2 data covers them. gonzbd stopped the job early instead of fetching the rest; the downloaded files are kept for a retry. Search for another release, or turn off Settings, Downloads, Fail jobs that cannot complete, to download it to the end.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `download.checksum_mismatch`   | The downloaded file does not match its checksum, so nothing was published.                                          | A web file download does not match the checksum you gave, or the one the server or a `.sha256` file next to it states. The file was removed and nothing was published. Check the checksum, or download the file again: a retry starts from zero.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `download.disk_full`           | The disk is full or cannot be written while downloading.                                                            | The disk of the incomplete folder is full or cannot be written. Free space or fix permissions, then retry the job.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `download.failed`              | The download stopped with an error.                                                                                 | The download stopped with an error. The job explanation and the log hold the detail; retry the job. For a remote file, the detail names the file or the path: the source was removed (add it again), the path is not on the server, a depth or file limit was passed, a file changed on the server while it was fetched, or its size on disk is not the size the server listed. Test the source under Settings, Downloads, Remote sources. A retry continues from the bytes that were checkpointed. For a torrent, the detail says that no metadata arrived within 3 minutes (nothing answered the magnet link: check the link and the trackers), that the torrent cannot be used (an unsafe path, too many files or too large), that the port could not be opened, or that a file is not at its size after the download; a retry continues from the verified pieces. |
| `download.health_check`        | The health check before the download found only about {percent}% of the articles on the servers.                    | The check before the download predicted the job could not complete. Lower the fail early threshold in Settings, Post-processing, to download it anyway, or pick another release.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `download.nzb_gaps`            | The NZB lacks articles or files are shorter than declared, so the output would have holes.                          | The NZB itself is incomplete (segment numbers missing or files shorter than declared). Get the NZB again or pick another release.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `download.past_retention`      | The release is older than the retention of every server.                                                            | The release is older than every server keeps. Add a server with longer retention or pick a newer release.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `download.server_auth`         | A server refused the login, so articles could not be fetched: {servers}.                                            | A server refused the login. Check its username and password in Settings, Servers, and run its connection test.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `download.servers_unavailable` | Servers were unreachable, so articles could not be fetched: {servers}.                                              | A server could not be reached for a long time. Check the host, port and TLS settings of the server and your network.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |

### Verifying

| Code            | Meaning                                | What to do                                                               |
| --------------- | -------------------------------------- | ------------------------------------------------------------------------ |
| `verify.failed` | Verifying the downloaded files failed. | Verifying the files failed. See the stage log of the job; retry the job. |

### Repairing

| Code                  | Meaning                                                                         | What to do                                                                                |
| --------------------- | ------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `repair.failed`       | PAR2 repair failed.                                                             | The PAR2 repair stopped with an error. See the stage log of the job; retry the job.       |
| `repair.insufficient` | {bad} blocks are damaged or missing but only {available} recovery blocks exist. | More blocks are damaged than the NZB has recovery blocks for. Search for another release. |
| `repair.par2_invalid` | The PAR2 files are invalid, so the files cannot be verified or repaired.        | The PAR2 files in the NZB are unusable. Search for another release.                       |

### Unpacking

| Code                        | Meaning                                                  | What to do                                                                                                                                                                      |
| --------------------------- | -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `unpack.crc`                | The archive is damaged (checksum error).                 | The archive is damaged and PAR2 could not fix it. Search for another release.                                                                                                   |
| `unpack.disk_full`          | The disk is full or cannot be written while unpacking.   | The disk is full or cannot be written while unpacking. Free space on the incomplete and complete folders, then retry the job.                                                   |
| `unpack.encrypted`          | The archive is encrypted and no known password opens it. | No password the job has or the password list holds opens the archive. Add the right password to the list and retry the job.                                                     |
| `unpack.failed`             | Unpacking failed.                                        | Unpacking stopped with an error. See the stage log of the job; retry the job.                                                                                                   |
| `unpack.limit`              | The archive is larger than the unpack limits allow.      | The archive holds more data or files than the unpack limits allow. Raise the limits or pick another release.                                                                    |
| `unpack.no_files`           | The archives contain no files.                           | The archives unpacked to nothing. Pick another release.                                                                                                                         |
| `unpack.password_missing`   | The archive needs a password.                            | The archive is protected and the job has no password. Retry with the password in the job name (`Name{{password}}`) or add it to the password list in Settings, Post-processing. |
| `unpack.password_wrong`     | The archive password is wrong.                           | The password given for the job did not open the archive. Retry the job with the right password, or add it to the password list.                                                 |
| `unpack.unsupported`        | The archive format or method is not supported.           | The archive format or compression method is not supported. See [Archive formats](archive-formats.md).                                                                           |
| `unpack.unwanted_extension` | A file with an unwanted extension was found.             | A file matched the unwanted extension list. Change the list in Settings, Post-processing, or resume the job past the file when the action is pause.                             |
| `unpack.volume_missing`     | A volume of the archive is missing: {name}.              | A volume of a multi-part archive is missing. Search for another release or retry after adding recovery data.                                                                    |

### Publishing

| Code                     | Meaning                                                     | What to do                                                                                                                |
| ------------------------ | ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `publish.disk_full`      | The disk is full or cannot be written while publishing.     | The disk is full or cannot be written while publishing. Free space on the complete folder, then retry the job.            |
| `publish.failed`         | The output could not be published.                          | The output could not be moved to its destination. Check the folder's permissions and that it exists.                      |
| `publish.nothing`        | There is nothing to publish.                                | The job has no files other than PAR2 files. Pick another release.                                                         |
| `publish.plugin_emptied` | A plugin removed every file, so nothing is left to publish. | A plugin removed every file of the output. Check the plugin's rules.                                                      |
| `publish.plugin_refused` | A plugin refused the job before it was published.           | A plugin that runs before publishing refused the job. The explanation carries the plugin's reason; see the plugin's page. |
| `publish.sorter_failed`  | A sorter could not place the output.                        | A sorter could not place the output. Check its format and the destination folder.                                         |

### Plugins

| Code                | Meaning                  | What to do                                                                              |
| ------------------- | ------------------------ | --------------------------------------------------------------------------------------- |
| `plugin.job_failed` | A plugin failed the job. | A plugin failed the job when it was added. The explanation carries the plugin's reason. |

### gonzbd itself

| Code                 | Meaning                                                | What to do                                                                            |
| -------------------- | ------------------------------------------------------ | ------------------------------------------------------------------------------------- |
| `system.interrupted` | gonzbd stopped or restarted while the job was running. | gonzbd stopped or restarted while the job ran and could not resume it. Retry the job. |
| `system.unknown`     | The job failed.                                        | A failure no more specific reason covers. The job explanation holds the detail.       |

### You

| Code             | Meaning                | What to do                                                                                                        |
| ---------------- | ---------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `user.cancelled` | Cancelled by the user. | Not a failure: a job you cancelled carries this code in `failure` of the job. It is never in the SABnzbd history. |

## The `fail_message` of each code

| Code                           | `fail_message`                                                                                 |
| ------------------------------ | ---------------------------------------------------------------------------------------------- |
| `download.articles_missing`    | `Download failed - Not on your server(s) [download.articles_missing]`                          |
| `download.cannot_complete`     | `Aborted, cannot be completed [download.cannot_complete]`                                      |
| `download.disk_full`           | `Unpacking failed, write error or disk is full? [download.disk_full]`                          |
| `download.failed`              | `Download failed [download.failed]`                                                            |
| `download.health_check`        | `Aborted, cannot be completed [download.health_check]`                                         |
| `download.nzb_gaps`            | `Download failed - the NZB is incomplete [download.nzb_gaps]`                                  |
| `download.checksum_mismatch`   | `Verification failed, the checksum does not match [download.checksum_mismatch]`                |
| `download.past_retention`      | `Download failed - older than the retention of your server(s) [download.past_retention]`       |
| `download.server_auth`         | `Download failed - server login refused [download.server_auth]`                                |
| `download.servers_unavailable` | `Download failed - servers unreachable [download.servers_unavailable]`                         |
| `intake.duplicate`             | `Duplicate NZB [intake.duplicate]`                                                             |
| `intake.fetch_failed`          | `URL Fetching failed [intake.fetch_failed]`                                                    |
| `intake.nzb_empty`             | `Empty NZB file [intake.nzb_empty]`                                                            |
| `intake.nzb_invalid`           | `Unusable NZB file [intake.nzb_invalid]`                                                       |
| `intake.nzb_too_large`         | `URL Fetching failed; the NZB is too large [intake.nzb_too_large]`                             |
| `plugin.job_failed`            | `Failed by a plugin [plugin.job_failed]`                                                       |
| `publish.disk_full`            | `Unpacking failed, write error or disk is full? [publish.disk_full]`                           |
| `publish.failed`               | `Failed to move files [publish.failed]`                                                        |
| `publish.nothing`              | `Failed to move files, nothing to publish [publish.nothing]`                                   |
| `publish.plugin_emptied`       | `Failed by a plugin, nothing to publish [publish.plugin_emptied]`                              |
| `publish.plugin_refused`       | `Failed by a plugin before publishing [publish.plugin_refused]`                                |
| `publish.sorter_failed`        | `Failed to move files, sorter failed [publish.sorter_failed]`                                  |
| `repair.failed`                | `Repairing failed [repair.failed]`                                                             |
| `repair.insufficient`          | `Repair failed, not enough repair blocks (N short) [repair.insufficient]`                      |
| `repair.par2_invalid`          | `Invalid par2 files or invalid PAR2 parameters, cannot verify or repair [repair.par2_invalid]` |
| `system.interrupted`           | `Post-processing was aborted [system.interrupted]`                                             |
| `system.unknown`               | `Download failed [system.unknown]`                                                             |
| `unpack.crc`                   | `Unpacking failed, CRC error [unpack.crc]`                                                     |
| `unpack.disk_full`             | `Unpacking failed, write error or disk is full? [unpack.disk_full]`                            |
| `unpack.encrypted`             | `Unpacking failed, archive requires a password [unpack.encrypted]`                             |
| `unpack.failed`                | `Unpacking failed [unpack.failed]`                                                             |
| `unpack.limit`                 | `Unpacking failed, archive exceeds the unpack limits [unpack.limit]`                           |
| `unpack.no_files`              | `Unpacking failed, the archives contain no files [unpack.no_files]`                            |
| `unpack.password_missing`      | `Unpacking failed, archive requires a password [unpack.password_missing]`                      |
| `unpack.password_wrong`        | `Unpacking failed, archive requires a password [unpack.password_wrong]`                        |
| `unpack.unsupported`           | `Unpacking failed, unsupported archive [unpack.unsupported]`                                   |
| `unpack.unwanted_extension`    | `Aborted, unwanted extension detected [unpack.unwanted_extension]`                             |
| `unpack.volume_missing`        | `Unpacking failed, unable to find a volume [unpack.volume_missing]`                            |
| `verify.failed`                | `Verification failed [verify.failed]`                                                          |

`N` stands for the number of blocks the repair is short. A reason with free text adds it
after the wording and before the code (`Download failed: not enough articles
[download.failed]`).
