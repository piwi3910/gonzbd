# Debrid services

Reference for downloads through a debrid service. Source kind `debrid`.

**Your responsibility.** What you ask a service to fetch and what you download
through it is your responsibility and is subject to each service's terms. Gonzo
only passes your request on and downloads the result.

## What it does

- Supports **Real-Debrid**, **AllDebrid**, **Premiumize** and **TorBox**.
- Sends a torrent, a magnet link or a hoster link to the service, shows the
  service's progress in the queue, and downloads the resulting HTTPS links itself
  with the downloader of [web files](http.md) (outbound proxy, resume, per-host
  limit).
- Needs no incoming port. The peers of a torrent see the service, not your
  address.
- Can **route torrents per category** to a debrid account instead of the
  BitTorrent client; a category that says nothing follows the default category.
- Hands an **NZB** to **TorBox's Usenet downloader** per category (off, as a
  fallback when your own servers cannot complete the job or none is set up, or
  always) and downloads the result the same way. The NZB and its name are sent to
  TorBox. The job stays one job with one history entry that shows both attempts
  ([TorBox Usenet](../usage.md#torbox-usenet)).
- Can **ask the service whether a torrent is cached** before sending it, and
  follow an ordered list of routes (cached at the service, the BitTorrent client,
  uncached at the service, refuse) globally and per category. Premiumize and TorBox have a cache check;
  Real-Debrid and AllDebrid do not, so theirs follow the "cannot say" setting.
  The job records the route and why.
- Can **route by rules**: an ordered list that matches a download on its category, size,
  indexer, tracker and kind (torrent file, magnet link, hoster link) and sends it to an
  account group, to none, or only when the service has it cached; the first match wins and
  the category stays the fallback. A job that waits too long for an uncached item moves
  to the BitTorrent client or fails, and a torrent step is skipped while the torrent
  network path is down, and then the next listed step is tried or the download is refused. The job shows the rule that picked its route.
- Can name a **group of accounts** per category, in priority order: a job goes to the
  first healthy account with a free slot, and a job whose account fails before its
  transfer starts moves to the next one. The Debrid tab shows each account's health
  (token, premium days left, slots, errors, back-off) and a premium that ends within 7
  days raises one notification.
- Deletes the item at the service after the files are published, but only items
  Gonzo added. A failed job keeps its item so a retry can use it.

An API token is a secret: shown masked (which is not encryption), kept out of
logs and diagnostics, sent to that service's host only, and sealed in backups.

## Where it is described and configured

| Topic                                        | Page                                           |
| -------------------------------------------- | ---------------------------------------------- |
| TorBox Usenet for NZBs                       | [TorBox Usenet](../usage.md#torbox-usenet)     |
| Accounts, sending, routing, groups, failover | [Debrid services](../usage.md#debrid-services) |
| Accounts                                     | **Debrid** tab of Sources                      |
| API                                          | [API](../api.md#debrid-accounts)               |
| Tokens and what a service sees               | [Security](../security.md)                     |

Compare [BitTorrent](bittorrent.md), where Gonzo downloads and seeds the torrent
itself.

## Measurements

There are no benchmark results for debrid downloads.
