# Moving from NZBGet

Gonzo can import the **settings** of an NZBGet installation from its
`nzbget.conf`. It never imports the queue, partial downloads or history, and it
never reads or runs NZBGet's scripts, extensions or schedule commands. Your
downloads stay in NZBGet until you add them to Gonzo.

The import runs on the flow every client's settings import shares (preview,
apply with a rollback copy, rollback; see [Settings import](api.md#settings-import)
in the API reference) under `/api/v1/import/nzbget/`. Send `nzbget.conf` as the
multipart field `file`; it is parsed in memory and never stored. It is in
NZBGet's configuration folder (`/config/nzbget.conf` in the common container
images).

## What is imported

| From `nzbget.conf`                                                                                              | Becomes in Gonzo                                                                                                                                                                                                                                                                                                                                                     |
| --------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| News servers (`Server1..`: host, port, encryption, user name, password, connections, retention, active, `Name`) | Usenet servers. A server with the same host, port and user name as one here is the same server: the preview marks it changed and replaces its settings only when you ask to, instead of adding a second one. The placeholder server NZBGet ships (`my.newsserver.com`) is skipped. Passwords are never shown.                                                        |
| `Level`                                                                                                         | Level 0 is a primary server; a higher level is a fallback server with that priority.                                                                                                                                                                                                                                                                                 |
| `Group`                                                                                                         | A group above 0 becomes the provider group `nzbget-<group>`: articles one server lacks are not asked of the others in the group.                                                                                                                                                                                                                                     |
| `Optional`, `IpVersion`                                                                                         | The optional switch and the address family of the server. `JoinGroup` and `Cipher` are noted as not imported on the server.                                                                                                                                                                                                                                          |
| Categories (`Category1..`: name, `DestDir`, `Unpack`)                                                           | Categories. A folder inside `DestDir` becomes the category's folder, relative to the complete folder; one outside it is dropped and the category is imported without a folder. `Unpack=yes` (also when it is on globally and not set for the category) is post-processing with unpack and delete; `no` keeps verify and repair. `Aliases` are noted as not imported. |
| `DestDir`, `InterDir`                                                                                           | The complete and the incomplete folder, each only when it exists here and can be written to.                                                                                                                                                                                                                                                                         |
| `DownloadRate` (KB/s)                                                                                           | The Usenet download limit (bytes per second here). 0 is no limit.                                                                                                                                                                                                                                                                                                    |
| `ControlUsername`, `ControlPassword`                                                                            | Listed only. The password is never read and never reused: create a new API key in Settings, API access, and give it to the apps that used the NZBGet login.                                                                                                                                                                                                          |

## Paths

NZBGet writes directories with variables, such as `DestDir=${MainDir}/dst`.
The import resolves `${Name}` and `$Name` against the other options of the
file (never the environment) and a relative path against `MainDir`. A path with
a variable that is not in the file, or that does not exist or cannot be written
here, is marked unsupported with the folder-unusable message. Paths must be the
ones the folders have on this host: when NZBGet ran in a container, set the
complete and incomplete folders in Settings, Storage and categories, or map
them to the same mounts.

## Not imported

| From `nzbget.conf`                                                                                                        | Why                                                                                                                   |
| ------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| Scripts and extensions (`ScriptDir`, `ScriptOrder`, `QueueScript`, `PostScript`, `Extensions`, a category's `Extensions`) | Never read, imported or run. The preview lists them as one item that is not imported.                                 |
| The schedule (`Task1..`)                                                                                                  | Listed as not imported, one item for each task. Its commands are never read or run. Use the [Scheduler](usage.md).    |
| RSS feeds (`Feed1..`)                                                                                                     | Listed as not imported; the feed's address (which can hold a key) is never read. Add feeds under [RSS feeds](rss.md). |
| `NzbDir` (the watch folder)                                                                                               | Listed as not imported. Set the watched folder in Settings.                                                           |
| Article cache, direct write, write buffer, retries, timeouts, par and unpack tuning                                       | Listed when present: Gonzo has its own download and write pipeline and adaptive tuning, so there is no equivalent.    |
| The queue, partial downloads, history                                                                                     | Not in `nzbget.conf` and never imported.                                                                              |

Every item is marked supported, unsupported or changed (it differs from what is in
use here). A changed item is only imported when you name it or ask to replace.
Applying saves a backup and a rollback copy first; a rollback restores the
servers, categories, folders and limit the import set.
