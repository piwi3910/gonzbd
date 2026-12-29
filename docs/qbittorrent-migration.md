# Moving from qBittorrent

Gonzo can import the **settings** of a qBittorrent installation from its
`qBittorrent.conf` and `categories.json`. It never imports torrents, their
fast-resume data, the `BT_backup` folder, the queue or any history, and it never
reads or runs qBittorrent's "run external program" hook. Your torrents stay in
qBittorrent until you add them to Gonzo.

The import runs on the flow every client's settings import shares (preview,
apply with a rollback copy, rollback; see [Settings import](api.md#settings-import)
in the API reference) under `/api/v1/import/qbittorrent/`. Versions 4.6 and 5.0
are tested.

## Which files

Both files are in qBittorrent's configuration folder (`qBittorrent/config` in the
container images, `~/.config/qBittorrent` on Linux). Send them together as two
parts named `file` of one upload, or as one file that holds the configuration
followed by the categories, or as a zip of the configuration folder. Either file
alone works too. Only these two files are read from a zip: its `BT_backup`
folder and every `.fastresume` or `.torrent` entry are not opened, and the
preview only says that torrents are not imported.

## What is imported

| From qBittorrent                       | Becomes in Gonzo                                                                                                                                                                                                                                                                                                                                                                                                        |
| -------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Categories and their save paths        | Categories. A save path inside the default save path becomes the category's folder, relative to the complete folder; one outside it, or one that climbs out of it, is dropped and the category is imported without a folder. A category that exists here keeps its priority and post-processing, and its folder only changes when you ask to overwrite it. A category name with a `/` (a sub-category) is not imported. |
| Default save path                      | The complete folder, only when it exists here and can be written to.                                                                                                                                                                                                                                                                                                                                                    |
| Global download and upload limits      | The BitTorrent download and upload limits (qBittorrent counts KiB/s, Gonzo bytes per second).                                                                                                                                                                                                                                                                                                                           |
| Alternative download and upload limits | The alternative values of the same two limits. The alternative speed schedule is listed as not imported.                                                                                                                                                                                                                                                                                                                |
| Share ratio and seeding time limits    | The global seeding limits. "No limit" (-1) becomes 0.                                                                                                                                                                                                                                                                                                                                                                   |
| Listening port                         | The torrent listening port, unless the environment fixes it here (`GONZO_TORRENT_PORT`).                                                                                                                                                                                                                                                                                                                                |
| Web UI user name                       | Listed only. The password hash cannot be reused and is never read: create a new API key in Settings, API access, and give it to the apps that used the qBittorrent login.                                                                                                                                                                                                                                               |

Every item is marked supported, unsupported or changed (it differs from what is in
use here). A changed item is only imported when you name it or ask to replace.
Applying saves a backup and a rollback copy first; a rollback restores the
categories, folders, limits and port the import set.
