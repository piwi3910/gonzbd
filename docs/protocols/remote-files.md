# Remote files

Reference for downloads from FTP, FTPS, SFTP, WebDAV and S3 servers. Source kind
`remote`. Remote sources are an admin's: they are servers you entered.

## What it does

- Downloads a file, or a folder as one job, from a **remote source**, a saved
  server with its login, start folder and number of parallel transfers (1 to 8).
- Resumes a file from the bytes already in place (`REST` for FTP, an offset for
  SFTP, `Range` for WebDAV and S3) while the file at the server is the one that
  was started.
- Checks the size of every file before anything is published; a difference fails
  the job and publishes nothing.
- Bounds a folder walk (16 levels, 10,000 files, 100,000 entries), skips symbolic
  links and refuses names that are not plain names.
- Pins the SFTP host key, and optionally the certificate of FTPS, WebDAV and S3.
- **Watches a folder** of a source and adds each item, once, as a download in a
  category you choose.
- **Deletes the remote copy** only when you switch that on, only after the output
  was published, and only while the file is still the one that was fetched.
  Folders are left in place.

Credentials belong to a source and are never taken from a pasted link.

## Where it is described and configured

| Topic                                | Page                                                                         |
| ------------------------------------ | ---------------------------------------------------------------------------- |
| Add a file or folder, watched folder | [Adding a remote file or folder](../usage.md#adding-a-remote-file-or-folder) |
| Sources, parallel transfers, limit   | **Remote sources** tab of Sources ([Configuration](../configuration.md))     |
| Secrets, pinning, remote delete      | [Security](../security.md#remote-sources)                                    |
| Backup of the secrets                | [Backup and restore](../backup.md)                                           |

Bytes appear as protocol `remote` in the statistics.

## Speed test

Diagnostics can read the largest file in a source's folder (the folder and the
folders directly in it), for at most 64 MB in 15 seconds, to show what the link to
that source gives. It takes one of the source's transfers and gives up when jobs
hold them all, writes nothing and is not counted in the statistics. See
[Speed tests](../usage.md#speed-tests).

## Measurements

There are no benchmark results for remote file downloads.
