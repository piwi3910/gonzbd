# BitTorrent

Reference for torrent downloads. Source kind `torrent`.

**Your responsibility.** A torrent is a peer-to-peer download: its peers and
trackers see your address and what you share. What you download and share is your
responsibility and is subject to the law and to the terms of the networks and
services you use. To keep your address from the swarm, use a
[debrid service](debrid.md) or a [network path with a kill
switch](../torrents-network.md).

## What it does

- Downloads a magnet link or a `.torrent` file in the Gonzo process, with DHT,
  peer exchange and the encrypted peer protocol. Every piece is checked against
  the torrent's hashes before it counts as written, and progress resumes after a
  restart.
- Lets you **choose files** in a file picker, and **download in order** so media
  can play while it downloads.
- **Seeds** a finished torrent from its own files after the job is published and
  completed: output is published by hard link or copy, the seeding stops at a
  ratio or seed-time limit, and only the job's own files are removed.
- **Network safety**: bind to a network interface or a SOCKS5 proxy, a kill switch
  that stops traffic when that path is down, a listening port with a reachability
  check, and UPnP off unless you switch it on. By default no path is chosen
  and traffic uses the default route ([Torrent network, VPN and kill
  switch](../torrents-network.md)).
- Treats a `.torrent` file and magnet metadata as untrusted: unsafe paths, too
  many files or too large a torrent are refused, and web seeds are off.
- Is reached by **Sonarr, Radarr and Prowlarr** through the
  [qBittorrent-compatible API](../compatibility.md#7-qbittorrent-api-internalqbitapi),
  and by Torznab indexers and RSS feeds that you set to take torrents
  ([Indexers](../indexers.md), [RSS feeds](../rss.md)).

## Where it is described and configured

| Topic                              | Page                                                                                                                                                               |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Adding, files, download in order   | [Torrents](../usage.md#torrents)                                                                                                                                   |
| Seeding, hard links, limits        | [Seeding finished torrents](../usage.md#seeding-finished-torrents)                                                                                                 |
| Network, VPN, kill switch, port    | [Torrent network, VPN and kill switch](../torrents-network.md)                                                                                                     |
| Speed limits (download and upload) | [Speed limits per protocol](../usage.md#speed-limits-per-protocol)                                                                                                 |
| qBittorrent API                    | [Compatibility](../compatibility.md#7-qbittorrent-api-internalqbitapi), [3rd-party integrations](../integrations.md#sonarr-radarr-and-prowlarr-as-torrent-clients) |
| Exposure and untrusted input       | [Security](../security.md#torrents)                                                                                                                                |

Settings are on the **BitTorrent** tab of Sources ("Torrent network", "Seeding torrents", and the Torznab indexers).

## Measurements

There are no benchmark results for BitTorrent downloads.
