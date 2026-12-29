// Package clientimport is the one flow for importing the settings of another
// download client: preview, apply with a rollback copy, rollback.
//
// Settings only, for every client (AGENTS.md): servers, credentials, API keys
// (scopes kept apart), categories, folders and, for a torrent client, a few
// named settings and the scheduler rule of its alternative speed schedule. The queue, partial downloads,
// history and torrents (with or without resume data) are never taken, and a
// script is never read or run. Each client is a Parser that maps an uploaded
// file to Items; this package does the rest: it marks every item supported,
// unsupported or changed, holds the preview behind a token valid for 15
// minutes, makes the rollback copy, applies in one transaction and masks every
// secret. A client with a richer flow than a Parser (SABnzbd) implements
// Engine itself and shares the Hub, the upload reader, the token store and
// the error mapping.
//
// The uploaded file is size-bounded, parsed in memory and dropped; only the
// mapped result is held, until it is applied, cancelled or expires. Servers,
// categories and keys the import writes go through the same tables as the
// settings screens write, so a secret is stored like every other secret.
package clientimport
