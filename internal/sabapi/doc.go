// Package sabapi is gonzbd's SABnzbd-compatible HTTP API (GONZBD-ADR-6).
//
// It is a compatibility layer scoped to the modes Sonarr v4 and Radarr v5
// actually call, not a full SABnzbd clone; docs/compatibility.md lists every
// mode, its parameters, its response fields and its gonzbd mapping.
//
// The endpoint is served at /sabnzbd/api and /api (below the configured base
// URL). It sits outside the session and CSRF protection of the native API and
// authenticates every request by API key instead: the main key may use every
// mode, the NZB key only adds NZBs. Responses are always JSON with HTTP 200,
// errors are {"status":false,"error":"..."}, as SABnzbd answers.
//
// nzo ids are job ids with SABnzbd's "SABnzbd_" prefix ("SABnzbd_nzo_...").
package sabapi
