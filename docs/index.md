# Gonzo

**Gonzo is a self-hosted multi-protocol downloader**, Usenet first, with a web
interface and a SABnzbd-compatible API. It downloads NZBs from your Usenet
providers, verifies and repairs them with PAR2, extracts the archives and hands
the result to the tools that asked for it, such as Sonarr and Radarr. The same
queue, post-processing and history also take HTTP(S) and Metalink downloads,
remote files, debrid services and BitTorrent.

## Protocols

| Protocol                                         | Page                                      |
| ------------------------------------------------ | ----------------------------------------- |
| Usenet (first, and the Sonarr/Radarr path)       | [Usenet](protocols/usenet.md)             |
| HTTP(S) and Metalink                             | [HTTP(S) and Metalink](protocols/http.md) |
| Remote files over FTP, FTPS, SFTP, WebDAV and S3 | [Remote files](protocols/remote-files.md) |
| Debrid services                                  | [Debrid services](protocols/debrid.md)    |
| BitTorrent                                       | [BitTorrent](protocols/bittorrent.md)     |

[Protocols](protocols/index.md) explains what each is for and what stays shared.
What you download over BitTorrent or a debrid service is your responsibility.

## Why it exists

Gonzo is a modern replacement for SABnzbd as the download client of Sonarr,
Radarr and similar tools: one container and one Go process, SQLite for state,
PAR2 repair and RAR, ZIP, 7z and tar extraction built in, adaptive connection tuning,
crash recovery, and a non-root, read-only-root deployment.

## Drop-in replacement for SABnzbd

Gonzo answers the SABnzbd API at `/api` and `/sabnzbd/api`. Add it to Sonarr
or Radarr as a **SABnzbd** download client with its host, port and API key.
The supported modes and the versions validated in CI are on the
[SABnzbd API compatibility](compatibility.md#6-sabnzbd-api-internalsabapi)
and [compatibility matrix](compatibility-matrix.md) pages. An existing SABnzbd
configuration (servers, keys, categories, paths) can be imported:
[Moving from SABnzbd](sabnzbd-migration.md).

## Licence

Gonzo is licensed under the
[Apache License 2.0](https://github.com/piwi3910/gonzo/blob/main/LICENSE). The
licences of the bundled components are in
[THIRD_PARTY_NOTICES.md](https://github.com/piwi3910/gonzo/blob/main/THIRD_PARTY_NOTICES.md).

IP geolocation uses the free IP to Country Lite database by [DB-IP](https://db-ip.com), licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) (IP Geolocation by DB-IP, https://db-ip.com).

## What it does

Every feature family below has its own page; `docs/features.yml` lists them and
a test fails when a page or this list loses one.

- **API:** the [SABnzbd-compatible API](compatibility.md) for Sonarr and Radarr,
  Gonzo's own [native API](api.md) and an import of a
  [SABnzbd configuration](sabnzbd-migration.md).
- **Downloading:** [multiple providers](configuration.md) with
  [alternative addresses](configuration.md) and [provider hours](configuration.md),
  adaptive tuning, a [scheduler and speed limits](usage.md),
  [quota forecasts](forecast-and-ranking.md), [RSS feeds](rss.md),
  [indexers and Prowlarr](indexers.md), [streaming](streaming.md) while a
  job downloads, and [direct HTTP(S) downloads](protocols/http.md)
  of web files with resume and checksums, also from a
  [Metalink](protocols/http.md) with several mirrors,
  [debrid services](protocols/debrid.md) for torrents, magnet links and
  hoster links, [torrent downloads](protocols/bittorrent.md) in Gonzo itself, which Sonarr, Radarr and
  Prowlarr reach through the
  [qBittorrent-compatible API](compatibility.md#7-qbittorrent-api-internalqbitapi), and
  [remote files](protocols/remote-files.md) and folders from FTP,
  FTPS, SFTP, WebDAV and S3 sources, with a watched folder.
- **Post-processing:** [PAR2 verify and repair](usage.md), extraction of RAR,
  ZIP, 7z and tar with [direct unpack](archive-formats.md), and renaming of
  obfuscated files.
- **People:** [users, roles and quotas](users.md) with a fair order between
  users, and [sign-in security](security.md) with passkeys and TOTP.
- **Around it:** [notifications](notifications.md) and web push,
  [3rd-party integrations](integrations.md), [MQTT and Home Assistant](mqtt-widgets.md),
  an [MCP server](mcp.md), [plugins](plugins.md), a
  [browser extension](browser-extension.md), the phone
  [share target](mobile.md) and [translations](translations.md).
- **Operations:** [backup and restore](backup.md), [Prometheus metrics](metrics.md),
  [diagnostics with a support bundle](diagnostics.md),
  [Docker and Kubernetes](install-kubernetes.md), a
  [reverse proxy](reverse-proxy.md), [DSCP traffic marking for router QoS](network-qos.md)
  and [benchmarks](performance.md).

## Where to go

| I want to...                           | Read                                                                                                                                                                     |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Get a first download working           | [Getting started](getting-started.md)                                                                                                                                    |
| Run it                                 | [Docker](install-docker.md), [Kubernetes](install-kubernetes.md), [standalone](install-standalone.md), [container image](container.md)                                   |
| Connect Sonarr or Radarr               | [Sonarr and Radarr](sonarr-radarr.md)                                                                                                                                    |
| Pick a protocol                        | [Protocols](protocols/index.md)                                                                                                                                          |
| Learn the interface and features       | [Using Gonzo](usage.md)                                                                                                                                                  |
| Add and search from a phone or browser | [Mobile](mobile.md), [Browser extension](browser-extension.md), [Indexers](indexers.md), [RSS feeds](rss.md)                                                             |
| Add users and API keys                 | [Users](users.md), [API](api.md)                                                                                                                                         |
| Connect other tools                    | [Notifications](notifications.md), [Integrations](integrations.md), [MQTT and widgets](mqtt-widgets.md), [Streaming](streaming.md), [MCP](mcp.md), [Plugins](plugins.md) |
| Look up a setting                      | [Configuration](configuration.md)                                                                                                                                        |
| Operate it                             | [Operations](operations.md), [Backup](backup.md), [Metrics](metrics.md), [Diagnostics](diagnostics.md), [Troubleshooting](troubleshooting.md)                            |
| Understand the design                  | [Architecture](architecture.md), [Security](security.md), [Reverse proxy](reverse-proxy.md)                                                                              |
| See the measurements                   | [Benchmark report](benchmarks/README.md)                                                                                                                                 |
| Contribute                             | [Contributing](contributing.md)                                                                                                                                          |

Source and issues: <https://github.com/piwi3910/gonzo>.
