# RSS feeds

Settings, RSS feeds polls RSS and Atom feeds of NZB links and adds the items its rules accept.

- A feed has a name, an address, an interval (1 minute to 7 days, 15 minutes by default), a category, a priority, an enable switch and a switch to take its backlog. The address usually carries an indexer key, so it is stored as a secret (sealed in backups, redacted in logs and API answers; only an admin can reveal it). Feeds are fetched through the outbound proxy, with the same address policy as an NZB URL.
- The first fetch of a feed marks what it lists as seen and adds nothing, unless the feed takes its backlog. One fetch adds at most 100 items, and reads at most 8 MiB of feed. After failed fetches the wait doubles for each failure in a row, up to 6 hours (or the interval, if that is longer); the feed shows its last status, error and counts.
- Rules run top to bottom. An accept rule that matches adds the item, a reject rule that matches skips it, and either ends the run. A require rule skips the item unless it matches, and otherwise goes on to the next rule. An item no accept rule takes is ignored, so a feed with no rules adds nothing.
- A rule tests the title and the feed's category (a wildcard with `*` and `?` matching the whole value, or `re:` and a regular expression, case ignored; a pattern is at most 500 characters, a feed has at most 200 rules), the size (minimum and maximum, in bytes) and the age (in hours). All tests of a rule must hold, a test left empty holds, and an item whose feed gives no size or no date does not pass a size or an age test. The feed's category test looks at every category of the item. An accept rule can set the category and priority of the job and add it paused.
- Items that were added are remembered per feed, so they are never added twice. The preview shows what every rule does with each item without adding anything.
- The history lists what each fetch did to each item and why. The API is under `/api/v1/rss` (`feeds`, `feeds/{id}/rules`, `fetch`, `preview`, `history`; see `api/openapi.yaml`). The SABnzbd API's `rss_now` mode fetches every feed (main and full keys only). Feeds and filters of a sabnzbd.ini are imported with the rest of the configuration; see [Moving from SABnzbd](sabnzbd-migration.md#rss-filters).

The API is under `/api/v1/rss`, documented in `api/openapi.yaml`.
