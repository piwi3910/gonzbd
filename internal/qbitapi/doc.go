// Package qbitapi is Gonzo's qBittorrent-compatible Web API v2 (GONZBD-231, GONZBD-ADR-19).
//
// Like the SABnzbd API it is a compatibility layer, not a clone: it answers the endpoints and
// fields that the pinned Sonarr v4 and Radarr v5 (and Prowlarr, which only sends) read from a
// qBittorrent download client, as their source shows, and the few calls the story names besides
// (pause and resume, tags). docs/compatibility.md lists every endpoint with the application, the
// version and the file it comes from; endpoints nobody lists there are not answered.
//
// The API lives at /api/v2 below the configured base URL, next to the native /api/v1, and is
// outside the session and CSRF protection of the native API. A client signs in with
// /api/v2/auth/login: with any user name and a password that is a main key or a per-app key (its
// scope limits what the client may do, as for the SABnzbd API); the API has no sign-in of its own
// (GONZBD-290). The
// answer carries the SID cookie of a session that is kept in memory and expires after an hour
// without a request. A Bearer header with such a key works without a session (Sonarr's "API key"
// field). Failed logins are limited per address, every credential is rate limited, and logins and
// changes are audited with the credential's name, never its secret.
//
// A torrent is a Gonzo job of source kind torrent and its hash is the info hash. The states a client
// reads come from the job and its seeding record: a finished torrent that still seeds is "uploading"
// (or "stalledUP"), one that stopped is "stoppedUP", which is what Sonarr and Radarr need to import
// and then remove it. content_path is where Gonzo published the output.
package qbitapi
