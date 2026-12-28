# Usenet

Reference for Usenet downloads, the first and original protocol of Gonzo. Source
kind `nzb`.

## What it does

- Downloads the articles of an NZB from your providers over NNTP, with
  priorities, fallback servers for missing articles, TLS, per-server connection
  ceilings and shared allowances for several entries of one account
  ([Configuration](../configuration.md)).
- Decodes yEnc and writes the files as they arrive.
- Verifies and repairs with PAR2, extracts RAR, ZIP, 7z and tar archives, and
  renames obfuscated files ([Using Gonzo](../usage.md#post-processing),
  [Archive formats](../archive-formats.md)).
- Tunes connections and pipelining per provider within the ceilings you set, with
  an undo.

## Add and connect

| Way in                             | Page                                                              |
| ---------------------------------- | ----------------------------------------------------------------- |
| Upload, URL, paste, watched folder | [Adding NZBs](../usage.md#adding-nzbs)                            |
| RSS feeds                          | [RSS feeds](../rss.md)                                            |
| Newznab indexers and Prowlarr      | [Indexers](../indexers.md)                                        |
| Sonarr and Radarr (SABnzbd client) | [Sonarr and Radarr](../sonarr-radarr.md)                          |
| SABnzbd-compatible API             | [Compatibility](../compatibility.md#6-sabnzbd-api-internalsabapi) |
| Import of a SABnzbd configuration  | [Moving from SABnzbd](../sabnzbd-migration.md)                    |

## Configured

The **Usenet** tab of Sources for providers, Newznab indexers and the propagation delay,
**Settings, Downloads** for limits, and post-processing under **Settings,
Post-processing**.

## Measurements

Benchmark results against SABnzbd and NZBGet are on the
[performance page](../performance.md) and in the
[benchmark report](../benchmarks/README.md). Only those results support a
statement about Usenet performance.
