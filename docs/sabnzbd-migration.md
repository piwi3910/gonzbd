# Moving from SABnzbd

Gonzo can import the **configuration** of a SABnzbd installation from its
`sabnzbd.ini`. It never migrates the queue, partial downloads or history, and
it never runs or copies SABnzbd's scripts.

The import runs on the flow every client's settings import shares (preview,
apply with a rollback copy, rollback; see [Settings import](api.md#settings-import)
in the API reference), and its routes under `/api/v1/import/sabnzbd/` answer
what they always did.

The import page (**Settings, Backup and import, Import**, or `#/import`) is the same for
every app. Pick SABnzbd, NZBGet, qBittorrent, Transmission or JDownloader at the top, upload the
settings file (qBittorrent takes `qBittorrent.conf` and `categories.json` together or one zip;
Transmission takes `settings.json` or a zip of its folder; JDownloader takes the JSON files of its
`cfg` folder or a zip), and read the preview: every item is marked ready, differs here or not
imported, and the ones that differ are only imported when you tick **Replace**. SABnzbd keeps its
longer review with path mapping, duplicate servers and a check of the folders. After the import a
rollback copy is kept: **Roll back this import** restores servers, categories, API keys and
folders. **Cancel import** drops a preview that was not applied. Only settings are imported, never
the queue, history, torrents or resume data.

## What is imported

| From `sabnzbd.ini`                                                                                                         | Becomes in Gonzo                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| -------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Servers (host, port, TLS, username, password, connections, pipelining, priority, retention, `required`, `optional`, quota) | Usenet servers. Passwords in SABnzbd's encoded form are decoded; one that cannot be read is flagged and must be re-entered. SABnzbd's priority ordering maps to Gonzo's priority and fallback role. Several entries with the same host and username become one shared account with a combined connection allowance. A `required` server keeps downloads paused while it is unreachable; an `optional` one is skipped for a back-off period after repeated failures (a server that is both is imported as required). A quota becomes a monthly quota resetting on day 1, because SABnzbd's is not tied to a calendar period. |
| Main and NZB API keys                                                                                                      | The two key scopes, kept separate: the main key gets full API access, the NZB key can only add NZBs. A key that differs from the one in use is replaced only if you ask.                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| Categories (name, priority, post-processing level, folder, indexer categories)                                             | Categories. A folder becomes a destination inside Gonzo's complete directory; one that climbs out of it (`..`) is refused and the category is imported without a folder. The indexer categories (`newzbin`) become aliases of the category.                                                                                                                                                                                                                                                                                                                                                                                 |
| Global IPv6 switch (`ipv6_servers`)                                                                                        | The address family of the imported servers: with the switch off, SABnzbd used IPv4 only, so they are imported as IPv4 only; on (SABnzbd's default) or absent, they stay automatic. An existing server you overwrite keeps its own family unless the switch was off.                                                                                                                                                                                                                                                                                                                                                         |
| Bandwidth limit                                                                                                            | The bandwidth limit (you choose whether to apply it)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| RSS feeds (`[rss]`: address, category, priority, on or off, `filterN`)                                                     | [RSS feeds](rss.md): one feed per address (a feed with several addresses gives several feeds), the check interval from `rss_rate`, and the filters as ordered rules. See the table below.                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| Sorters (`[sorters]`: format, categories, types, minimum size, multipart label)                                            | Sorters for TV, movie and date downloads. A sorter with an absolute format, a `%GI` property token or no format is not imported, and one without categories is imported switched off; the preview says why for each. A name that exists is not replaced. A rollback removes the sorters the import created.                                                                                                                                                                                                                                                                                                                 |
| `disable_archive` and `fail_hopeless_jobs`                                                                                 | The history setting Keep deleted jobs in the archive (the inverse of `disable_archive`) and the setting of the same name for failing hopeless jobs. Applied with the import whenever the file carries them, with no conflict to choose.                                                                                                                                                                                                                                                                                                                                                                                     |
| Complete and incomplete folders                                                                                            | Applied through Map paths when the mapped folder exists and is writable (see below); otherwise shown as a path warning only, and Gonzo's own folders stay                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |

Two settings are only pointed out, not applied: `propagation_delay` (set the
same minutes on the Usenet tab of Sources, Hold back very new posts) and
`direct_unpack` (set `GONZO_DIRECT_UNPACK`).

Everything else is listed in the preview as **not imported** with the reason:
scripts, the parts of sorters and RSS feeds noted above, indexer definitions,
TLS cipher and verification levels, server timeouts, subscription expiry, the
global download quota, email and other notification services, SABnzbd's own web
login and listener settings, scheduling, password files and file permission
masks. The preview counts settings as supported, changed or not imported, so
nothing is silently dropped.

### RSS filters

Feed addresses carry your indexer key. The preview hides every query value,
the address is stored as a secret and sealed in backups, and a rollback of the
import removes the feeds and rules it created. A feed keeps its on or off state
and starts with nothing seen, so its first fetch marks what the feed lists
and downloads nothing. A feed that already has the same address is left out.

| SABnzbd filter type  | Becomes                                                                                                                                      |
| -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `A` accept           | An accept rule on the title. The rule's category becomes the category of the job, priority `-2` adds it paused, other priorities carry over. |
| `R` reject           | A reject rule on the title                                                                                                                   |
| `M` must match       | A require rule on the title                                                                                                                  |
| `C` category         | A require rule on the feed's category                                                                                                        |
| `<` and `>` size     | A require rule with a largest or smallest size. An item with no size in the feed does not pass here.                                         |
| `G` age, `<` or bare | A require rule with a largest age in hours (rounded up)                                                                                      |

A filter text is a wildcard or `re:` and a regular expression, as in SABnzbd.
SABnzbd looks for a wildcard anywhere in the title; Gonzo matches the whole
title, so the imported rule has a `*` at both ends. Not imported, each listed
with its reason: scripts (never imported or run), post-processing levels (set
them on the category), a minimum age (`G` with `>`), season and episode filters
(`F`, `S`), filters of an unknown type, switched-off filters, a feed priority
of `-2` or below, and a regular expression that Gonzo's engine cannot read.

## Procedure

1. **Back up Gonzo first** if it already has configuration worth keeping
   ([operations.md](operations.md#6-backup-and-restore)). An import keeps its
   own rollback copy too, but a backup is the safe default.
2. Take `sabnzbd.ini` from your SABnzbd configuration folder (for the
   linuxserver image: `/config/sabnzbd.ini`). It contains your provider
   passwords and API keys: treat it like a secret. Gonzo reads the upload in
   memory (up to 2 MiB), keeps only the mapped result until you apply or
   cancel, and never stores the file.
3. In Gonzo open Settings, **Backup and import**, **Import from SABnzbd**.
   1. **Upload** the file and press **Preview import**. Nothing is changed.
   2. **Review and choose.** The table lists each setting as supported,
      changed or not imported. Conflicts (a server or category that already
      exists, an API key that differs) are called out. Pick the servers and
      categories to import and whether to replace the API keys and apply the
      bandwidth limit. A preview is valid for 15 minutes.
   3. **Apply.** Gonzo first makes a backup of your current settings and
      names it in the result (when the backup fails, nothing is imported). The
      result lists what was created, updated or skipped. Gonzo then tests each imported server's connection and checks the storage
      paths, and reports the outcome per server and folder.
4. **Check the paths.** A folder from the old installation (for example
   `/downloads/complete`) is only meaningful if the same location is mounted
   into Gonzo, and into Sonarr/Radarr at the same path. Gonzo always warns
   about this. Under **Map paths** you map SABnzbd's incomplete (`download_dir`)
   and complete (`complete_dir`) folders, and its category folders, to folders
   Gonzo can write: a mapped folder that exists and is writable becomes
   Gonzo's incomplete or complete folder, stored like any change in Settings,
   Storage (new jobs use it, running jobs keep theirs, see
   [Storage settings](configuration.md#storage-settings)). A folder that is not
   mapped, does not exist, is not writable or would nest in the other one is
   skipped with the reason in the result and the rest of the import goes on.
   Mount the locations into the container first
   ([configuration.md](configuration.md)). Rolling the import back puts the
   previous folders back.
5. **Keep the API keys or update the clients.** If you chose to import the
   main API key, Sonarr/Radarr's existing SABnzbd client keeps working after
   you point its host and port at Gonzo. Otherwise copy the Full API key from
   Settings, **API access** into each client. Category names must match what
   Sonarr/Radarr send ([sonarr-radarr.md](sonarr-radarr.md)).
6. Stop SABnzbd (or at least its downloading) before you start Gonzo on the
   same Usenet account if your plan has a low connection limit, and finish or
   re-add anything in SABnzbd's queue by hand: queue, partial downloads and
   history are not migrated.

## Rollback

The last import can be rolled back from the same section (**Last import**,
**Roll back this import**). Gonzo keeps a copy of what the import replaced, and
rollback puts servers, categories, API keys and the bandwidth limit back as they
were, removes the feeds, rules and sorters the import created, and discards
changes you made to those since. Only the most recent import can be rolled
back, and a rollback can be done once. For anything older, or to undo
everything the import touched, restore a Gonzo backup ([backup.md](backup.md)),
for instance the one made when you applied.

## Differences to expect

- The API reports itself as SABnzbd 4.3.3 and answers JSON (and XML on
  `output=xml`); `config`, scripts and sorting modes are not implemented
  ([compatibility.md](compatibility.md#6-sabnzbd-api-internalsabapi)).
- `ma_username`/`ma_password` login is not supported; use the API key.
- The history archive works as in SABnzbd 4: a delete through the API archives finished jobs unless `archive=0`.
- Connection counts per server are ceilings; Gonzo tunes the actual number.
