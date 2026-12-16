# gonzbd

**gonzbd is a self-hosted Usenet downloader** with a web interface and a
SABnzbd-compatible API. It downloads NZBs from your Usenet providers, verifies
and repairs them with PAR2, extracts the archives and hands the result to the
tools that asked for it, such as Sonarr and Radarr.

## Why it exists

gonzbd is a modern replacement for SABnzbd as the download client of Sonarr,
Radarr and similar tools: one container and one Go process, SQLite for state,
PAR2 repair and RAR, ZIP, 7z and tar extraction built in, adaptive connection tuning,
crash recovery, and a non-root, read-only-root deployment.

## Drop-in replacement for SABnzbd

gonzbd answers the SABnzbd API at `/api` and `/sabnzbd/api`. Add it to Sonarr
or Radarr as a **SABnzbd** download client with its host, port and API key.
The supported modes and the versions validated in CI are on the
[SABnzbd API compatibility](compatibility.md#6-sabnzbd-api-internalsabapi)
and [compatibility matrix](compatibility-matrix.md) pages. An existing SABnzbd
configuration (servers, keys, categories, paths) can be imported:
[Moving from SABnzbd](sabnzbd-migration.md).

## Licence

gonzbd is licensed under the
[Apache License 2.0](https://github.com/piwi3910/gonzbd/blob/main/LICENSE). The
licences of the bundled components are in
[THIRD_PARTY_NOTICES.md](https://github.com/piwi3910/gonzbd/blob/main/THIRD_PARTY_NOTICES.md).

## Where to go

| I want to...                           | Read                                                                                                                                                                     |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Get a first download working           | [Getting started](getting-started.md)                                                                                                                                    |
| Run it                                 | [Docker](install-docker.md), [Kubernetes](install-kubernetes.md), [standalone](install-standalone.md), [container image](container.md)                                   |
| Connect Sonarr or Radarr               | [Sonarr and Radarr](sonarr-radarr.md)                                                                                                                                    |
| Learn the interface and features       | [Using gonzbd](usage.md)                                                                                                                                                 |
| Add and search from a phone or browser | [Mobile](mobile.md), [Browser extension](browser-extension.md), [Indexers](indexers.md), [RSS feeds](rss.md)                                                             |
| Add users and API keys                 | [Users](users.md), [API](api.md)                                                                                                                                         |
| Connect other tools                    | [Notifications](notifications.md), [Integrations](integrations.md), [MQTT and widgets](mqtt-widgets.md), [Streaming](streaming.md), [MCP](mcp.md), [Plugins](plugins.md) |
| Look up a setting                      | [Configuration](configuration.md)                                                                                                                                        |
| Operate it                             | [Operations](operations.md), [Backup](backup.md), [Metrics](metrics.md), [Diagnostics](diagnostics.md), [Troubleshooting](troubleshooting.md)                            |
| Understand the design                  | [Architecture](architecture.md), [Security](security.md), [Reverse proxy](reverse-proxy.md)                                                                              |
| See the measurements                   | [Benchmark report](benchmarks/README.md)                                                                                                                                 |
| Contribute                             | [Contributing](contributing.md)                                                                                                                                          |

Source and issues: <https://github.com/piwi3910/gonzbd>.
