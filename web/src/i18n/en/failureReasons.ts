// Messages for the precise failure reasons (GONZBD-206): one per reason code the server
// records. Keys: history.reason.<code>, the code as the server sends it.
export const failureReasons = {
  "history.reason.intake.fetch_failed":
    "The NZB could not be fetched from its URL.",
  "history.reason.intake.nzb_invalid":
    "The NZB is not valid, or uses something gonzbd does not support.",
  "history.reason.intake.nzb_empty": "The NZB lists no files.",
  "history.reason.intake.nzb_too_large":
    "The NZB is larger than the size limit.",
  "history.reason.intake.duplicate":
    "A download with the same content or name exists: {original}.",
  "history.reason.download.articles_missing":
    "{missing} of {total} articles are missing on every server, and no recovery data covers them.",
  "history.reason.download.health_check":
    "The health check before the download found only about {percent}% of the articles on the servers.",
  "history.reason.download.cannot_complete":
    "{missing} of {total} articles are missing on every server, so the job cannot be completed and was stopped early.",
  "history.reason.download.nzb_gaps":
    "The NZB lacks articles, or files are shorter than declared, so the output would have holes.",
  "history.reason.download.past_retention":
    "The release is older than the retention of every server.",
  "history.reason.download.server_auth":
    "A server refused the login, so articles could not be fetched: {servers}.",
  "history.reason.download.servers_unavailable":
    "Servers were unreachable, so articles could not be fetched: {servers}.",
  "history.reason.download.disk_full":
    "The disk is full or cannot be written while downloading.",
  "history.reason.download.failed": "The download stopped with an error.",
  "history.reason.download.checksum_mismatch":
    "The downloaded file does not match its checksum, so nothing was published.",
  "history.reason.verify.failed": "Verifying the downloaded files failed.",
  "history.reason.repair.insufficient":
    "{bad} blocks are damaged or missing, but only {available} recovery blocks exist.",
  "history.reason.repair.failed": "PAR2 repair failed.",
  "history.reason.repair.par2_invalid":
    "The PAR2 files are invalid, so the files cannot be verified or repaired.",
  "history.reason.unpack.password_wrong": "The archive password is wrong.",
  "history.reason.unpack.password_missing": "The archive needs a password.",
  "history.reason.unpack.encrypted":
    "The archive is encrypted and no known password opens it.",
  "history.reason.unpack.crc": "The archive is damaged (checksum error).",
  "history.reason.unpack.volume_missing":
    "A volume of the archive is missing: {name}.",
  "history.reason.unpack.unsupported":
    "The archive format or method is not supported.",
  "history.reason.unpack.limit":
    "The archive is larger than the unpack limits allow.",
  "history.reason.unpack.no_files": "The archives contain no files.",
  "history.reason.unpack.disk_full":
    "The disk is full or cannot be written while unpacking.",
  "history.reason.unpack.unwanted_extension":
    "A file with an unwanted extension was found.",
  "history.reason.unpack.failed": "Unpacking failed.",
  "history.reason.publish.nothing": "There is nothing to publish.",
  "history.reason.publish.plugin_refused":
    "A plugin refused the job before it was published.",
  "history.reason.publish.plugin_emptied":
    "A plugin removed every file, so nothing is left to publish.",
  "history.reason.publish.sorter_failed":
    "A sorter could not place the output.",
  "history.reason.publish.disk_full":
    "The disk is full or cannot be written while publishing.",
  "history.reason.publish.failed": "The output could not be published.",
  "history.reason.plugin.job_failed": "A plugin failed the job.",
  "history.reason.system.interrupted":
    "gonzbd stopped or restarted while the job was running.",
  "history.reason.system.unknown": "The job failed.",
  "history.reason.user.cancelled": "Cancelled by the user.",
} as const;
