# Moving from Transmission

Gonzo can import the **settings** of a Transmission installation from its
`settings.json`. It never imports torrents, their resume data, the queue or any
history, and it never reads or runs Transmission's "torrent done" scripts. Your
torrents stay in Transmission until you add them to Gonzo.

The import runs on the flow every client's settings import shares (preview,
apply with a rollback copy, rollback; see [Settings import](api.md#settings-import)
in the API reference) under `/api/v1/import/transmission/`.

## Which file

`settings.json` is in Transmission's configuration folder (`~/.config/transmission-daemon`
for the daemon on Linux, `/config` in most container images). Upload it as the
`file` of the preview, or upload a zip of the whole folder. Only `settings.json`
is read from a zip: the `torrents/` and `resume/` folders and every `.torrent`,
`.resume` and `.magnet` entry are not opened, and the preview only says that
torrents are not imported. Stop Transmission before you copy the file: it
rewrites `settings.json` when it quits.

Transmission 4 saves the keys in kebab-case (`download-dir`); Transmission 4.1
can save them in snake_case (`download_dir`, the default of Transmission 5).
Both are read. The two ratio keys also have new names in snake_case:
`ratio-limit` is `seed_ratio_limit` and `ratio-limit-enabled` is
`seed_ratio_limited`. The tables below use the kebab-case names.

## What is imported

| From Transmission                                   | Becomes in Gonzo                                                                                                                                                                                                                                                                                                |
| --------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `download-dir`                                      | The complete folder, only when it exists here and can be written to.                                                                                                                                                                                                                                            |
| `incomplete-dir`                                    | The incomplete folder, only when `incomplete-dir-enabled` is on and the folder exists here and can be written to.                                                                                                                                                                                               |
| `speed-limit-down`, `speed-limit-up`                | The BitTorrent download and upload limits, only while the limit is switched on in Transmission. Transmission counts kB/s of 1000 bytes; Gonzo counts bytes per second. A limit that is switched off is left out, so what you set here stays.                                                                    |
| `alt-speed-down`, `alt-speed-up`                    | The alternative values of the same two limits.                                                                                                                                                                                                                                                                  |
| `alt-speed-time-*` (the alternative speed schedule) | One scheduler rule that switches the alternative speeds on, with the days of `alt-speed-time-day` and the window from `alt-speed-time-begin` to `alt-speed-time-end` (a window that ends before it begins runs overnight). Only when the schedule is switched on. Leave the item out in the preview to skip it. |
| `ratio-limit`, `idle-seeding-limit`                 | The global seeding ratio and the seeding time in minutes, only while switched on. Transmission's idle time counts from the last activity, Gonzo's from the publish.                                                                                                                                             |
| `peer-port`                                         | The torrent listening port, unless the environment fixes it here (`GONZO_TORRENT_PORT`) or Transmission picks a random port on start.                                                                                                                                                                           |
| `peer-limit-global`, `peer-limit-per-torrent`       | Listed as not imported: Gonzo has no such setting yet.                                                                                                                                                                                                                                                          |
| `rpc-username`                                      | Listed only. The salted `rpc-password` hash cannot be reused and is never read: create a new API key in Settings, API access, and give it to the apps that used the Transmission login.                                                                                                                         |
| `script-torrent-*`                                  | Listed as not imported when a hook is switched on. The program is never read or run.                                                                                                                                                                                                                            |

The times of the alternative speed schedule are wall-clock times. Transmission
reads them in the host's time zone; the scheduler reads its rules in the zone
set under Settings, Schedule, so check that the two agree.

Every item is marked supported, unsupported or changed (it differs from what is in
use here). A changed item is only imported when you name it or ask to replace.
The schedule rule is added at the end of the rules and never changes one that is
there; importing the same file twice does not add it twice. Applying saves a
backup and a rollback copy first; a rollback restores the folders, limits, port
and the scheduler's rules the import changed.
