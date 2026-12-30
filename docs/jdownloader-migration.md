# Moving from JDownloader

Gonzo can import the **settings** of a JDownloader installation from the JSON
files of its `cfg` folder. It never imports the download list, the link grabber
list, the history or any account password, and it never reads or runs a script.
Your links stay in JDownloader until you add them to Gonzo.

The import runs on the flow every client's settings import shares (preview,
apply with a rollback copy, rollback; see [Settings import](api.md#settings-import)
in the API reference) under `/api/v1/import/jdownloader/`.

## Which files

The files are in the `cfg` folder of JDownloader's installation. Send
`org.jdownloader.settings.GeneralSettings.json` (the other cfg files are
optional), several files as several parts named `file` of one upload, one file
that holds them one after the other, or a zip of the `cfg` folder. From a zip
only `GeneralSettings` is opened: every other entry is only looked at by its name.

## What is imported

| From JDownloader               | Becomes in Gonzo                                                                                                                                                                                                |
| ------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Default download folder        | The complete folder, only when it exists here and can be written to. A relative path, a Windows path or a path that climbs out is refused like a path typed by hand.                                            |
| Download speed limit           | The download limit of the http protocol, in bytes per second. A limit that is switched off in JDownloader becomes no limit.                                                                                     |
| Maximum simultaneous downloads | The number of http jobs that download at once (Settings, Downloads, jobs at once per protocol) (`MaxSimultaneDownloads`). Gonzo allows 1 to 8, so a larger number is brought down to 8 and the preview says so. |

The key names were checked against `org.jdownloader.settings.GeneralSettings`
in JDownloader's source (the JSON key is the getter name in lower case:
`defaultdownloadfolder`, `maxsimultanedownloads`, `downloadspeedlimit`,
`downloadspeedlimitenabled`, `downloadspeedlimitrememberedenabled`).

## What is not imported

- **Accounts and Usenet servers.** JDownloader stores them encrypted with a key
  of its own. Gonzo never decrypts them: the preview lists them as unsupported
  with a code, and you type the accounts and servers in Settings.
- **Package-name rules** have no equivalent here and are listed as unsupported.
- **The download list and the link grabber list** (`downloadList*.zip`,
  `linkcollector*.zip`) are never opened; the preview only says that the queue
  is not imported.

Every item is marked supported, unsupported or changed (it differs from what is in
use here). A changed item is only imported when you name it or ask to replace.
Applying saves a backup and a rollback copy first; a rollback restores the
folder, the http speed limit and the http jobs-at-once cap the import set.
