// Package rss polls RSS and Atom feeds of NZB links and adds the items that
// the feed's ordered rules accept (GONZBD-190).
//
// A feed holds an address (a secret: it usually carries an API key), a poll
// interval and the category and priority the jobs get. Its rules run top to
// bottom against every new item: accept and reject decide at the first rule an
// item matches, require is a gate an item must pass, and an item no accept
// rule takes is ignored. Items that were taken are remembered per feed (see
// Repo), so an item is never added twice, and the first fetch of a feed marks
// what it already lists as seen instead of taking it, unless the feed asks for
// its backlog.
//
// Only the main process writes the tables; the poller runs in it. Items are
// added through the intake service, so the NZB checks, the address policy, the
// outbound proxy, the duplicate check and the health check apply as for any
// URL submission.
package rss
