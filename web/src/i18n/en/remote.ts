// Remote file downloads over FTP, FTPS, SFTP, WebDAV and S3: Settings -> Downloads and Add download (GONZBD-226).
export const remote = {
  "settings.remoteSources.title": "Remote sources",
  "settings.remoteSources.description":
    "Servers that files and folders are downloaded from over FTP, FTPS, SFTP, WebDAV or S3. Their credentials are shown masked here, which is not encryption, and are sealed in backups.",
  "settings.remoteSources.add": "Add source",
  "settings.remoteSources.empty": "No remote source yet.",
  "settings.remoteSources.what": "the remote sources",
  "settings.remoteSources.col.source": "Source",
  "settings.remoteSources.col.type": "Type",
  "settings.remoteSources.col.actions": "Actions",
  "settings.remoteSources.edit": "Edit {name}",
  "settings.remoteSources.remove": "Remove {name}",
  "settings.remoteSources.removeTitle": "Remove {name}?",
  "settings.remoteSources.removeBody":
    "The source is forgotten, with what its watched folder remembered. Nothing on the server is touched. Downloads that use it fail until it is added again.",
  "settings.remoteSources.removeButton": "Remove source",
  "settings.remoteSources.removed": "Remote source removed",
  "settings.remoteSources.couldNotRemove": "Could not remove the source",
  "settings.remoteSources.addTitle": "Add remote source",
  "settings.remoteSources.editTitle": "Edit remote source · {name}",
  "settings.remoteSources.added": "Remote source added",
  "settings.remoteSources.saved": "Remote source saved",
  "settings.remoteSources.couldNotSave": "Could not save the remote source",
  "settings.remoteSources.err.name": "Give the source a name.",
  "settings.remoteSources.root": "Start folder",
  "settings.remoteSources.root.hint":
    "Paths of downloads start here. Empty is the login folder.",
  "settings.remoteSources.prefix.hint":
    "Paths of downloads start under this key prefix.",
  "settings.remoteSources.parallel": "Parallel transfers",
  "settings.remoteSources.parallel.hint":
    "Open to this server at once, across all downloads (1 to 8).",
  "settings.remoteSources.parallel.error": "Enter a whole number from 1 to 8.",
  "settings.remoteSources.watch.enable": "Watch a folder",
  "settings.remoteSources.watch.enable.hint":
    "Each new item in the folder becomes a download. An item is taken when its size and time were the same at two checks in a row, so a file that is still being written is left alone.",
  "settings.remoteSources.watch.path": "Folder to watch",
  "settings.remoteSources.watch.path.hint":
    "Relative to the start folder. Empty is the start folder itself.",
  "settings.remoteSources.watch.category": "Category",
  "settings.remoteSources.watch.interval": "Check every (seconds)",
  "settings.remoteSources.watch.interval.error":
    "Enter a whole number from 10 to 86400.",
  "settings.remoteSources.watch.delete":
    "Delete the remote copy once the download is published",
  "settings.remoteSources.watch.delete.hint":
    "Off by default. It deletes only the files of that download on the server, only after the output is published and only while they are unchanged. Folders are left in place.",
  "settings.remoteSources.watch.error": "The last check failed: {error}",
  "settings.remoteSources.step.list": "List the start folder",
  "settings.remoteSources.step.watch": "List the watched folder",
  "settings.remoteSources.works": "The source can be reached.",
  "settings.remoteSources.limit.title": "Remote file downloads",
  "settings.remoteSources.limit.description":
    "Files from remote sources download with several transfers at once per source. The global speed limit applies to them as well.",
  "settings.remoteSources.limit.save": "Save speed limit",
  "settings.remoteSources.limit.saved": "Remote speed limit saved",
  "add.tabs.remote": "Remote",
  "add.remote.source": "Remote source",
  "add.remote.path": "Path",
  "add.remote.path.hint":
    "A file or a folder, relative to the start folder of the source. Empty is all of it.",
  "add.remote.add": "Add to list",
  "add.remote.none":
    "No remote source yet. Add one in Settings, Downloads, then pick it here.",
  "add.remote.loading": "Loading the remote sources…",
  "add.remote.loadFailed": "The remote sources could not be loaded",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "everything",
} as const;
