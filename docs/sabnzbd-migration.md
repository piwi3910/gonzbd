# Moving from SABnzbd

gonzbd can import the **configuration** of a SABnzbd installation from its
`sabnzbd.ini`. It never migrates the queue, partial downloads or history, and
it never runs or copies SABnzbd's scripts.

## What is imported

| From `sabnzbd.ini`                                                              | Becomes in gonzbd                                                                                                                                                                                                                                                                                                    |
| ------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Servers (host, port, TLS, username, password, connections, priority, retention) | Usenet servers. Passwords in SABnzbd's encoded form are decoded; one that cannot be read is flagged and must be re-entered. SABnzbd's priority ordering maps to gonzbd's priority and fallback role. Several entries with the same host and username become one shared account with a combined connection allowance. |
| Main and NZB API keys                                                           | The two key scopes, kept separate: the main key gets full API access, the NZB key can only add NZBs. A key that differs from the one in use is replaced only if you ask.                                                                                                                                             |
| Categories (name, priority, post-processing level, folder)                      | Categories. A folder becomes a destination inside gonzbd's complete directory; one that climbs out of it (`..`) is refused and the category is imported without a folder.                                                                                                                                            |
| Global IPv6 switch (`ipv6_servers`)                                             | The address family of the imported servers: with the switch off, SABnzbd used IPv4 only, so they are imported as IPv4 only; on (SABnzbd's default) or absent, they stay automatic. An existing server you overwrite keeps its own family unless the switch was off.                                                  |
| Bandwidth limit                                                                 | The bandwidth limit (you choose whether to apply it)                                                                                                                                                                                                                                                                 |
| RSS feeds (`[rss]`: address, category, priority, on or off, `filterN`)          | [RSS feeds](rss.md): one feed per address (a feed with several addresses gives several feeds), the check interval from `rss_rate`, and the filters as ordered rules. See the table below.                                                                                                                            |
| Complete and incomplete folders                                                 | Applied through Map paths when the mapped folder exists and is writable (see below); otherwise shown as a path warning only, and gonzbd's own folders stay                                                                                                                                                           |

Everything else is listed in the preview as **not imported** with the reason:
scripts, sorting rules, the parts of RSS feeds below, indexer tag matching, server `optional` /
`required` flags, TLS cipher and verification levels, timeouts and
subscription expiry. The preview counts settings as supported, changed or not
imported, so nothing is silently dropped.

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
SABnzbd looks for a wildcard anywhere in the title; gonzbd matches the whole
title, so the imported rule has a `*` at both ends. Not imported, each listed
with its reason: scripts (never imported or run), post-processing levels (set
them on the category), a minimum age (`G` with `>`), season and episode filters
(`F`, `S`), filters of an unknown type, switched-off filters, a feed priority
of `-2` or below, and a regular expression that gonzbd's engine cannot read.

## Procedure

1. **Back up gonzbd first** if it already has configuration worth keeping
   ([operations.md](operations.md#6-backup-and-restore)). An import keeps its
   own rollback copy too, but a backup is the safe default.
2. Take `sabnzbd.ini` from your SABnzbd configuration folder (for the
   linuxserver image: `/config/sabnzbd.ini`). It contains your provider
   passwords and API keys: treat it like a secret. gonzbd reads the upload in
   memory (up to 2 MiB), keeps only the mapped result until you apply or
   cancel, and never stores the file.
3. In gonzbd open Settings, **Import**.
   1. **Upload** the file and press **Preview import**. Nothing is changed.
   2. **Review and choose.** The table lists each setting as supported,
      changed or not imported. Conflicts (a server or category that already
      exists, an API key that differs) are called out. Pick the servers and
      categories to import and whether to replace the API keys and apply the
      bandwidth limit. A preview is valid for 15 minutes.
   3. **Apply.** The result lists what was created, updated or skipped. gonzbd
      then tests each imported server's connection and checks the storage
      paths, and reports the outcome per server and folder.
4. **Check the paths.** A folder from the old installation (for example
   `/downloads/complete`) is only meaningful if the same location is mounted
   into gonzbd, and into Sonarr/Radarr at the same path. gonzbd always warns
   about this. Under **Map paths** you map SABnzbd's incomplete (`download_dir`)
   and complete (`complete_dir`) folders, and its category folders, to folders
   gonzbd can write: a mapped folder that exists and is writable becomes
   gonzbd's incomplete or complete folder, stored like any change in Settings,
   Storage (new jobs use it, running jobs keep theirs, see
   [Storage settings](configuration.md#storage-settings)). A folder that is not
   mapped, does not exist, is not writable or would nest in the other one is
   skipped with the reason in the result and the rest of the import goes on.
   Mount the locations into the container first
   ([configuration.md](configuration.md)). Rolling the import back puts the
   previous folders back.
5. **Keep the API keys or update the clients.** If you chose to import the
   main API key, Sonarr/Radarr's existing SABnzbd client keeps working after
   you point its host and port at gonzbd. Otherwise copy the new key from
   Settings, **API keys** into each client. Category names must match what
   Sonarr/Radarr send ([sonarr-radarr.md](sonarr-radarr.md)).
6. Stop SABnzbd (or at least its downloading) before you start gonzbd on the
   same Usenet account if your plan has a low connection limit, and finish or
   re-add anything in SABnzbd's queue by hand: queue, partial downloads and
   history are not migrated.

## Rollback

The last import can be rolled back from the same Import section (**Last
import**). gonzbd keeps a copy of what the import replaced, and rollback
puts it back; only the most recent import can be rolled back, and a rollback
can be done once. For anything older, restore a gonzbd backup
([backup.md](backup.md)).

## Differences to expect

- The API reports itself as SABnzbd 4.3.3 and answers JSON only; modes that
  Sonarr and Radarr do not use are not implemented
  ([compatibility.md](compatibility.md#6-sabnzbd-api-internalsabapi)).
- `ma_username`/`ma_password` login is not supported; use the API key.
- There is no history archive: deleting a history entry deletes it.
- Connection counts per server are ceilings; gonzbd tunes the actual number.
