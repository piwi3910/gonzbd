# HTTP(S) and Metalink

Reference for downloads of web files and Metalink files. Source kind `http`.

## What it does

- Downloads a file from an `http` or `https` link through the outbound proxy and
  the same address policy as every other fetch: private, loopback and link-local
  addresses are refused unless URL fetching may reach them.
- Fetches in byte ranges over several connections when the server answers
  ranges, at most **connections per host** at once for all jobs together;
  otherwise one stream.
- Resumes from checkpoints while the file at the server is unchanged (same ETag,
  or Last-Modified without an ETag). A stream cannot be resumed.
- Verifies a checksum (given, announced by the server, or from a `.sha256` or
  `.sha512` file next to the link) before anything is published. A mismatch fails
  the job and publishes nothing.
- Takes per-site logins (headers and a cookie), sent to that host only and sealed
  in backups.
- **Metalink** (`.meta4` and `.metalink`): a file with several mirrors, mirror
  priorities, and piece or whole-file hashes.

The file name is reduced to a plain name, so nothing is written outside the job's
folder.

## Where it is described and configured

| Topic                             | Page                                                                |
| --------------------------------- | ------------------------------------------------------------------- |
| Add a web file                    | [Adding a direct download](../usage.md#adding-a-direct-download)    |
| Add a Metalink                    | [Adding a Metalink](../usage.md#adding-a-metalink)                  |
| Links in a list                   | [A list of links](../usage.md#a-list-of-links)                      |
| Connections per host, site logins | **Web sites** tab of Sources ([Configuration](../configuration.md)) |
| Outbound proxy and address policy | **Settings, Network** ([Configuration](../configuration.md))        |
| API (`kind=http`, `checksum`)     | [API](../api.md#source-kinds)                                       |
| Secrets of site logins            | [Security](../security.md)                                          |

After the file is verified, the job goes through category, duplicate check,
extraction of an archive, sorting, plugins, integrations, notifications, history
and statistics like any other job. Bytes appear as protocol `http` in the
statistics.

## Speed test

Diagnostics can fetch an address you type, once, for at most 64 MB in 15 seconds,
to show what the line to that host gives. It uses the same client, proxy, address
policy and saved logins as downloads, takes one connection of the host's limit
(and gives up when jobs hold them all), writes nothing and is not counted in the
statistics. See [Speed tests](../usage.md#speed-tests).

## Measurements

There are no benchmark results for HTTP(S) downloads.
