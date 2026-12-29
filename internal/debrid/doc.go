// Package debrid sends torrents, magnet links and hoster links to a debrid service (GONZBD-227,
// GONZBD-ADR-19): Real-Debrid, AllDebrid, Premiumize or TorBox. The service fetches or caches the
// item on its side and serves it over HTTPS; the HTTP(S) downloader (internal/httpdl) then downloads
// the files, so no incoming port is needed and the user's address is not shown to peers.
//
// Only the calls a job needs are made: verify the token, add a magnet, a .torrent file or a hoster
// link, poll the item, select its files where the service wants that, turn a file into a download
// address, and delete the item once the job is published. Each client follows the service's public
// API documentation as read in December 2026:
//
//   - Real-Debrid: https://api.real-debrid.com (REST 1.0; 250 requests per minute, 429 beyond it)
//   - AllDebrid: https://docs.alldebrid.com (API v4, v4.1 for magnet/status; 12 per second and
//     600 per minute)
//   - Premiumize: https://www.premiumize.me/api (no documented rate limit; errors are HTTP 200 with
//     status "error")
//   - TorBox: https://api-docs.torbox.app (OpenAPI https://api.torbox.app/openapi.json; 300 requests
//     per minute, X-RateLimit-* and Retry-After headers)
//
// TorBox also has a Usenet downloader (GONZBD-296, usenet.go): a category can hand an NZB to it
// instead of, or after, the user's own servers. Its endpoints (createusenetdownload, myitem,
// requestdl, controlusenetdownload) were read in the OpenAPI document and the API documentation on
// 2026-12-29; the NZB and the job's name are what leave Gonzo.
//
// Every request goes through the outbound proxy and its address policy. The token is sent only to
// the service's own host (a redirect to another host is refused) and never appears in a log line, an
// error or a job record.
package debrid
