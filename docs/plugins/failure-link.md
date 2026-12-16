# Indexer link for failed jobs

`failure-link` is a first-party plugin written in JavaScript. When a job fails it finds the
indexer the release came from and keeps the address of that indexer's page. The details of a
failed job (in History, and on the job's own page) then show a button that opens it, so you can
report the release, look for another copy, or check whether the indexer has it removed.

| Plugin         | Value                                               |
| -------------- | --------------------------------------------------- |
| Id             | `failure-link`                                      |
| Kind           | `js`                                                |
| Capabilities   | `events`, `job.read`, `kv`, `log`, `ui`             |
| Hook           | `job.failed`                                        |
| Interface      | a panel in `history-detail` and in `job-detail`     |
| Network access | none: the page is opened by your browser on a click |
| Limits         | 3000 ms and 32 MB per call                          |

It shows what a plugin can do that a setting cannot: it adds a panel to gonzbd's own screens, and
the link is made from what you tell it about your indexers.

## Installing

Install it from the first-party catalogue (Settings > Plugins > Install plugin > From a
catalogue) or from the package `plugins/dist/failure-link-<version>.zip`, which is signed with
the first-party key. Approve what it asks for and enable it.

## Where the indexer comes from

When the job fails the plugin asks gonzbd for the job together with where it came from
(`job.get` with detail, which needs `job.read`). It gets two things, in this order:

1. **The NZB's meta tags.** The tags in the NZB's head that you list under _NZB tags that name the
   indexer_ (`indexer` by default) are read in order; the first one that is set names the indexer.
   The plugin does not know which tags your indexers write: list the ones that yours do. Tags that
   look like a password, key or token are never given to a plugin.
2. **The host the NZB was fetched from**, when the job was added by an address. Only the host is
   given to the plugin, never the address, because an address can hold an indexer's API key.

Then it makes the link:

- If _Indexer pages_ has an entry for that indexer, the entry's address is used.
- Otherwise, and when _Link to the indexer's home page_ is on, the home page of the host
  (`https://<host>/`) is used. A name that is not a host (such as `My Indexer`) has no page to
  guess, so no link is made.

A job that was added by upload with an NZB that names no indexer has none of these: the panel says
the indexer is not known and what to set.

## Settings

| Setting                         | Meaning                                                                                                                                                                                                                                                          |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Indexer pages                   | One entry per indexer, as `host = address`. The host is compared without `www.` and port, ignoring case. The address may hold `{name}` (the release name), `{host}` and `{meta.key}` (the first value of a meta tag of the NZB); each is escaped for an address. |
| NZB tags that name the indexer  | Meta tags of the NZB's head, tried in order. Default `indexer`.                                                                                                                                                                                                  |
| Link to the indexer's home page | On by default.                                                                                                                                                                                                                                                   |

The form takes at most 100 pages and 10 tags. An entry that is not `host = https://...` is ignored and reported in the plugin's log. Example:

```text
indexer.example = https://indexer.example/search?q={name}
```

## What it keeps

The address is kept in the plugin's storage under `links`, newest last, at most 150 jobs: a
job that fails again replaces its record, and the oldest records go. A job that failed before the
plugin was switched on has no record, and its panel says so.

## The panel

The panel reads the job's state and the kept address and shows a button that asks the interface to
open it (the bridge method `open`). The tab opens only on your click and has no way back to gonzbd
(`noopener`); an address that is not `http://` or `https://` is refused. The panel's text is in
English and Dutch, and follows the language of the interface.

See [Plugins](../plugins.md) for the host API, the bridge and the security model.
