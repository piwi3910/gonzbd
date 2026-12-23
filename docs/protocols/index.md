# Protocols

gonzbd is a self-hosted multi-protocol downloader. **Usenet comes first**: it is
the reason gonzbd exists, and it replaces SABnzbd as the download client of
Sonarr and Radarr. Since GONZBD-ADR-19
(accepted 2026-12-15) four more kinds of source are downloaded by the same
process, queue, post-processing and history. Nothing about Usenet changed: the
NNTP engine, PAR2 repair, extraction, the SABnzbd-compatible API and the
connection tuner work as before.

This page is an explanation: what each protocol is for and what the protocols
share. Each protocol has its own reference page.

## What each protocol is for

| Protocol                        | Source kind | Use it for                                                       | Page                            |
| ------------------------------- | ----------- | ---------------------------------------------------------------- | ------------------------------- |
| [Usenet](usenet.md)             | `nzb`       | NZB files from your Usenet providers; the Sonarr/Radarr path     | [Usenet](usenet.md)             |
| [HTTP(S) and Metalink](http.md) | `http`      | A file on a web server, or a Metalink with several mirrors       | [HTTP(S)](http.md)              |
| [Remote files](remote-files.md) | `remote`    | Files and folders on FTP, FTPS, SFTP, WebDAV and S3 servers      | [Remote files](remote-files.md) |
| [Debrid services](debrid.md)    | `debrid`    | Torrents, magnet links and hoster links fetched by a service     | [Debrid](debrid.md)             |
| [BitTorrent](bittorrent.md)     | `torrent`   | Torrents and magnet links downloaded and seeded by gonzbd itself | [BitTorrent](bittorrent.md)     |

Every job has one source kind. It shows in the queue, in the history and in the
statistics, which are split per protocol, and it is the `kind` of the job in the
[native API](../api.md#source-kinds).

## What stays shared

Whatever the protocol, a job goes through the same steps after the bytes are in:

- the **queue**, priorities, categories and the limit of jobs at once;
- **post-processing**: extraction of archives, sorting, plugins, integrations,
  notifications and history ([Using gonzbd](../usage.md));
- **publishing**: the output appears at its destination only after it was
  processed and validated, by an atomic rename on one filesystem, or staged and
  then published across filesystems;
- **durability**: a submission is acknowledged after it is recorded, and progress
  is checkpointed so a restart continues;
- **safety**: names and destinations are validated, archives are guarded against
  traversal and symlink writes, and credentials are kept out of logs;
- **limits**: one global speed limit with a limit per protocol group and
  alternative speeds ([Speed limits per protocol](../usage.md#speed-limits-per-protocol));
- **users**: owners, allowances and the fair order between users
  ([Users](../users.md)).

What differs is what comes before and after the download. PAR2 verify and repair
belong to Usenet jobs; a torrent is verified piece by piece against its own
hashes. A finished torrent keeps its files and uploads; the other protocols
publish and are done.

## Where each is configured

| Protocol   | Settings                                                                       | Add it with                                        |
| ---------- | ------------------------------------------------------------------------------ | -------------------------------------------------- |
| Usenet     | Servers; Downloads                                                             | Upload, URL, paste, watched folder, RSS, the API   |
| HTTP(S)    | Downloads: connections per host, logins for web file sites; Network: the proxy | **From URL**, **Download as a web file**, Metalink |
| Remote     | Downloads: remote sources and remote file downloads                            | The **Remote** tab, a pasted `sftp://` style link  |
| Debrid     | Downloads: debrid accounts; a category's debrid route                          | **Send to a debrid service**                       |
| BitTorrent | Downloads: torrent network, seeding; storage and categories                    | A magnet link or a `.torrent` file                 |

Sonarr, Radarr and Prowlarr reach gonzbd as a SABnzbd download client for
Usenet and as a qBittorrent download client for torrents; both APIs are
compatibility layers validated against the real applications
([compatibility](../compatibility.md)).

## Your responsibility

Torrents and debrid services move content that someone shared. What you download
and what you share is your responsibility, and it is subject to the terms of the
services and networks you use. gonzbd provides no access to any content: you
bring your own Usenet providers, indexers, accounts and sources.

## Measurements

The benchmarks compare the Usenet path with SABnzbd and NZBGet
([performance](../performance.md)). There are no benchmark results for HTTP(S),
remote files, debrid services or BitTorrent, so the documentation makes no
statement about how quickly they download.
