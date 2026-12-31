# Using Gonzo

A tour of the web interface and the features behind it. This is a guide: each
section says what a screen or setting does and points to the page that holds
the detail. Every screen is also reachable from the command menu (Ctrl or Cmd+K)
and the keyboard shortcuts (press `?` for the list: add an NZB, pause or resume
everything, pause or resume only the torrents with `Shift P`, move through the queue and history, go to a screen: `G O` Overview, `G D` Downloads, `G H` History, `G F` Discover, `G S` Sources, `G ,` Settings; `G Q` still opens Downloads).

The interface is in English, Dutch, German, French, Spanish, Italian,
Brazilian Portuguese, Polish, Swedish, Czech, Simplified Chinese, Japanese or
Russian. It follows the browser unless you choose
a language under **Settings, General, Language**; see
[Translations](translations.md).

## Overview

The pages of the web app, in the order of the sidebar, are Overview, Downloads, History, Discover,
Sources, Statistics, Scheduler, Diagnostics, Activity and Settings. Before this rename Overview was called Dashboard,
Downloads Queue, Discover Search and Activity the Activity log; an old address (`#/dashboard`,
`#/queue`, `#/search`) opens the new page and keeps its query string and fragment, so a bookmark or a
link in an old notification still works. The API paths and the metric names did not change.

The Overview shows the whole downloader first and each protocol below it. The
top cards count every protocol: the download **speed**, what is **remaining**
(the queue forecast), the **active downloads by protocol** (downloading and waiting
jobs and the speed of each protocol), the **volume by protocol** over the chosen
range, the throughput chart, **storage** (free space and its forecast),
post-processing and the recent jobs. Below them comes one section for each protocol
that is in use, that is configured or has jobs (the same rule as the
[lines at the foot of the sidebar](#sources)); a protocol that is not in use has no section.
The heading of a section links to the tab of the protocol on Sources.

![The Overview with the cards that count every protocol, then the sections of Usenet, BitTorrent, Debrid and web and remote files](assets/dashboard-protocols.png)

- **Usenet**: connections, article health, the servers, the volume per server and the block
  quota.
- **BitTorrent**: the peers of every active torrent (those that download and those that seed),
  the upload speed (measured between two checks, every 10 seconds) and the total uploaded, which
  include torrents that still download, the share ratio (uploaded over the size of the torrents
  that seed plus what the others have downloaded so far) and the number of torrents seeding.
- **Debrid**: the jobs at the service that it has not finished (queued or converting) and those
  ready to download here, the bytes the debrid accounts delivered in the chosen range and how many
  accounts were valid at their last test.
- **Web and remote**: the web and remote transfers running and their speed, the remote
  sources that were reachable at their last test and the sites with headers or a cookie of their own.
  Its heading links to both pages when both protocols are in use.

Until the state of the protocols has arrived, only the Usenet section is shown.

The cards sit on a twelve-column grid and pack like bricks: a tall card does not stretch the cards next to it,
and a card that fits a gap takes it. A card with a single figure (speed, remaining, post-processing, completed today,
article health, connections and the figures of each protocol) is two columns wide, so six of them make one row of
totals. The density of Settings, General, Appearance sets the spacing: at **Compact** the cards are tighter, the
throughput chart is lower, the queue card lists five jobs (eight at Comfortable) with each job's name and details on
one line, and an Overview of totals, throughput, downloads by protocol and queue fits one 1440 x 900 screen.

**Customize** switches the Overview itself into edit mode (the address is `#/customize`; an old
link or bookmark to it opens the Overview in edit mode). It is the same grid with the same live
cards at their real sizes and places, not a preview. Every card gets a bar above it with a drag
handle, the width (S, M or L) and **Hide**; a narrow card keeps its name on the card, not in the bar. Drag a card by its handle and the other cards make room
as you go; the card you are holding stays in the grid as a highlighted outline that shows where it
will land. With the keyboard, focus the handle and press the arrow keys to move the card one place
(the move is announced to screen readers); on a phone or a touch screen the bar also has move
earlier and later buttons. A card moves among the cards of its own grid: the cards that count every
protocol, or the cards of one protocol section. **Add card** lists every card that is hidden or not
yet on the dashboard, with a short description, including the cards of the protocols; a card of a
protocol that is not in use is listed with a note that it shows once the protocol is in use. The **Peers by country** card (off by default) ranks the countries your torrent peers are in, with a table as the alternative for the keyboard and screen readers, and credits the DB-IP data; it names no peer. The **Discover feed** card is another: it lists the newest items of your RSS feeds that matched a
rule and were not added (see [RSS feeds](rss.md)), and it does not show while you have no feed or indexer. An added
card goes to the end of its grid. **Done** saves the layout to your preferences and **Cancel** drops the
changes and restores the layout from before; **Reset to default** brings the standard layout back
into the editor, and **Done** saves it. A section whose cards are all hidden disappears. The order of
the cards decides the order inside the top cards and inside each section. A layout you saved before the
protocol cards existed gets them once, in the places the default layout has them; a card you remove
afterwards stays removed. The layout is kept for each screen size: compact (a window up to 1100 px wide,
the phone included), regular (up to 1599 px) and wide (1600 px and more). Customize edits the layout of the size of
the window you are in, and resizing the window switches to the layout of the new size without a reload. A layout
saved before sizes existed is used for all three until you edit one. The phone layout has
its own Overview, with the same split, and a bottom navigation bar ([Phone and desktop app](mobile.md)); its
Customize entry edits the same layout, with the cards in one column.

The charts (Overview, Servers, Diagnostics) keep history across a restart or an
upgrade: 24 hours in 10-second steps, 7 days in 1-minute steps and 31 days in
10-minute steps (the Overview range picker offers 15m, 1h, 6h, 24h, 7d and
30d; a longer range shows less detail). The Overview and the Usenet tab of Sources also
show how much each server downloaded in the chosen range, with bars over time
(decoded bytes, what was actually downloaded, and the network bytes).
The charts refresh when you return to a tab and move with the live samples
between refreshes. The time Gonzo was not running shows as a break in the
line, not as a drop to zero ([how it is stored](metrics.md#series-for-charts)).

## Downloads and jobs

The queue lists jobs that are downloading or waiting, with progress, speed and
time left. You can pause and resume jobs or the whole queue, change priority
(Low, Normal, High, Force), reorder, cancel, and act on several jobs at once.
A job added while the same release is already queued or in history can be
flagged as a duplicate; the Add download dialog also shows a similar release (the
same episode or movie in another quality) with the original, a link to it and
the duplicate action that will apply to the new job. A pre-download **health
check** estimates from a few articles whether a job can be completed. Add download and
the details of a queued job also give a **completion forecast** (likely,
doubtful or unlikely, with reasons); a queued job whose forecast is doubtful or
unlikely carries a small badge in the queue ([Forecast and ranking](forecast-and-ranking.md)).

Every job shows a **protocol badge**, an icon and a short name (Usenet,
BitTorrent, Debrid, HTTP or Remote files), so a queue that mixes protocols is
readable at a glance. The same badge is in the history, on the job page, in the
search results of the Discover page, in the command palette (`Ctrl+K`) and in the
notification log, next to an event about a job. A job from before the protocols
were added is a Usenet job.

The queue and the history have a **Protocol** filter: chips for all protocols or one
of them (Usenet, BitTorrent, Debrid, HTTP, Remote files), so you can work on only the
torrents or only the Usenet jobs. Every protocol is always listed, whether or not it has a
job, so the choice is the same on every installation. The choice is kept in the address
(`#/downloads?kind=torrent`), so a reload or a shared link keeps it. The history summary,
the CSV export and **Clear failed** follow the filter. The API takes `kind` (repeatable)
on `GET /api/v1/queue` and `GET /api/v1/history`; a name that is not a kind is a 400.

A row of Downloads shows the protocol icon, the name with its category and forecast
badge, the state, the progress with the bytes done, the download speed (and the upload
speed of a torrent), a **Details** column with what the protocol knows of the job
(servers and article health, seeds and peers, mirrors, the debrid service, a hold or a
duplicate note) and the time left. State chips above the list (All, Downloading,
Post-processing, Queued, Paused, Needs attention, and Seeding while a torrent seeds)
filter by state, with their counts. The pause menu, the speed limit, the queue order
and the stage switches are behind the **Queue controls** button at the top of the page.
Keyboard: `J`/`K` move, `X` selects, `Space` pauses the selection (or opens the row under
the cursor when nothing is selected), `Enter` opens the row in the pane, `Esc` closes the
pane, `Delete` removes, and `Ctrl`/`Cmd`+`A` selects all rows shown.

![The queue with one job of each protocol: Usenet, BitTorrent, Debrid, HTTP and Remote files, each with its badge under the name](assets/queue-protocol-badges.png)

When several users share one Gonzo, the queue shows each user's own jobs (an
admin sees all, and can filter by owner), a job's place in the start order, and
why a job is held back by a user's download allowance ([Users](users.md)).

Clicking a row in Downloads opens the job in a pane at the right of the list (the
address `#/downloads/<job id>` opens the same pane, so it can be shared). Every
protocol has the same four blocks there: a summary (state, progress and four
numbers: the download rate and the ETA, then two the protocol cares about: health
and PAR2 for Usenet, upload and ratio for BitTorrent, mirrors and retries for a web
file, links and service for debrid, files and retries for a remote file), the steps
the job goes through, the protocol's own block and the details. The tabs **Files**
(with the files of a torrent and their priorities, and **Play** for media),
**Log** (the stage log, the timeline and the forecast) and **Edit** (priority,
speed limit, password, post-processing, output folder and pause until) reach what
the job page has; **Open full page** goes to the job page below.

A job's page shows what its protocol has. A Usenet job has the article health,
the article map, the bytes by server, PAR2 and a stepper of fetch, verify, repair
and extract. A torrent has no articles and no news servers: it shows its peers, its
seeds, the download and upload rate, the ratio, the availability (the full copies
the connected peers hold together) and a piece map of the verified pieces while it
runs, with a stepper of download, check, extract and seed. The numbers come from
the torrent client and refresh with the page, like the queue. `GET
/api/v1/jobs/{id}` carries them in `detail.torrent.live`
([API](api.md#torrents)).

A web file, a remote file and a debrid download have no articles and no news
servers either; their page has a card about where the data comes from. A **web
file** shows its address (with the user name, password and secret parameters
masked), the file name and size the server gave, whether the server allows
**resuming** an interrupted download, the connections open and the requests that
had to be tried again, the **checksum** and its state (not checked yet, checking,
matches, does not match), and, for a Metalink, every **mirror** with its priority
and whether it is in use, on standby or dropped, and why. A **remote file** shows
the saved source's name and type, its server, the path, how many files and bytes
are in, and whether the remote copy is deleted after publishing. A **debrid**
download shows the service and the account's name, how the item was sent (magnet
link, torrent file or hoster link), where the service is with it, its progress, and
the links the service produced as the files it serves, with the ones already
fetched. Its stepper has a **Service** step before the download. What was sent
to the service, an account's token and the addresses the service answered with
are never shown. `GET /api/v1/jobs/{id}` carries these in `detail.http`,
`detail.remote` and `detail.debrid` ([API](api.md#job-source-detail)).

![The page of a web file job: the address, resume support, the checksum and its state, and the mirrors with their state](assets/job-web-file-detail.png)

![The page of a torrent job: the stepper of download, check, extract and seed, the peers, seeds, rates, ratio and availability, and the piece map](assets/job-torrent-detail.png)

Open a job to see its files, per-server article counts, log, and an
explanation of its state (for example why it waits: a paused queue, a schedule,
or free space below the floor). Jobs with a password-protected archive take
the password in the job's details or in the NZB's metadata; failed jobs can be
retried. A job's **Play** card plays its media files while they download, once
direct unpack has finished them, and after completion, in the browser or an
external player ([Streaming](streaming.md)).

A job that Gonzo itself holds (it needs a password, is a possible duplicate,
has an unwanted file, failed the health check, waits for disk space or has used
up a download allowance) says why on its page and in the queue, and sends a
**Job held** notification once ([Notifications](notifications.md#held-jobs)).
A failed job shows its title and a precise reason from a closed set of codes
([Troubleshooting](troubleshooting.md)).

## Status in the tab and on the app icon

While Gonzo runs in a browser, minimised or behind other windows, the tab shows
what the queue is doing:

- **Downloading:** the title reads `↓ <rate> · 3 queued · 61% — Downloads · gonzo`
  (the unit follows your speed-unit preference; the percentage is the progress of
  the whole queue), the icon gets a blue progress ring around the logo, and the
  badge shows 3. The rate is the same figure as the top bar and the Overview.
- **Paused:** `⏸ Paused · 3 queued — Downloads · gonzo`, an amber ring with a pause
  mark, and the badge shows 3.
- **Only post-processing:** `⚙ Extracting 40% — Downloads · gonzo`, a violet ring, and
  the badge shows the jobs being processed.
- **Idle:** the normal title and icon, and the badge is cleared.

### Which speed is which

Every screen shows a speed in the unit you chose under Settings, General, Speed units, and each quantity has one source:

- **Download speed** (tab title, top bar, queue header, the Overview card "decoded"): the bytes per second written as payload, over all jobs of every protocol (Usenet, BitTorrent, debrid, web and remote files), from the telemetry digest that arrives about every 2 seconds. Without a digest for 6 seconds it is the sum of the speeds of the jobs that report progress. It is 0 while downloads are paused.
- **On the wire** (Overview card, Diagnostics "Network"): what was received, over all servers and every other downloader. For Usenet it is higher than the decoded rate by the protocol overhead; for the other protocols the two are equal.
- **yEnc decode** and **Write** (Diagnostics pipeline): the decoded rate and the rate the writers put on disk.
- **Per server** (Overview servers, Servers): that server's wire rate from the same digest. A job's speed in the queue and on its page is that job's own figure; the jobs add up to the download speed only approximately, because each job averages over its own window.

The numbers come from the event stream the page already has open, so a
background tab keeps up to date without polling, and the title, icon and badge
change at most once a second. The rate in the title is the one in the header of
the page: both add up the jobs that reported progress in the last three seconds,
and both refresh on the same one-second tick. The icon is drawn at the screen's pixel density.

The number on the taskbar or dock icon uses the Badging API, which exists for an
**installed** app (Settings, Phone and desktop app) in Chromium browsers: Chrome,
Edge and Brave show it on the taskbar on Windows, in the dock on macOS and in the
launcher on Linux that supports badges. Firefox and Safari have no Badging API
for web apps, so they show the title and the icon only; nothing breaks there.

Turn it off under Settings, Appearance, **Show download status in the browser
tab and app icon**. It is on by default, kept in this browser for your account
(each user of a shared computer has their own choice), and the plain title and
icon come back at once. Viewers see it too.

## Adding NZBs

- the **Add download** button (drop or browse for files, or paste a link or an NZB document; also `.torrent` files and
  magnet links, see [Torrents](#torrents)),
- the **watched folder** (`GONZO_WATCH_DIR`): drop NZB, torrent, magnet,
  Metalink or link files into it; a sub-folder name selects the category;
  handled files move to `.processed/` or `.failed/` ([Watched folder](#watched-folder)),
- **RSS feeds** ([RSS feeds](rss.md)) and the **Discover** page, which searches
  your Newznab and Torznab indexers, usenet and torrent results in one list,
  and sends a result to the queue ([Indexers and search](indexers.md)),
- the **SABnzbd-compatible API**, used by Sonarr, Radarr and similar tools
  ([Sonarr and Radarr](sonarr-radarr.md)),
- the native API (`POST /api/v1/jobs`, see [API](api.md)),
- the **share sheet** of a phone with the installed app: share an NZB file or a
  link and Add download opens with it filled in, and nothing is added until you
  confirm (Android Chrome, desktop Chrome and Edge; on iOS a bookmarklet does
  the same, see [Phone and desktop app](mobile.md)),
- the **browser extension** for Chrome, Edge and Firefox: right-click a link and
  choose Download with Gonzo ([Browser extension](browser-extension.md)),
- the **MCP server** is read-only: an assistant can look, not add
  ([MCP server](mcp.md)).

A zip, 7z or rar that holds several NZBs, dropped in the watched folder or
uploaded, becomes one job per NZB, named after the NZB file (folders inside the
archive are dropped) and filed in the category of the sub-folder or upload.
Other files in the archive are ignored. The archive is refused as a whole when
it is password protected, holds another archive, has an entry that is a link or
would leave its folder, holds more than 100 files or more than 256 MiB
uncompressed, or holds an NZB over the size limit. Duplicates are judged for
each NZB on its own, by the duplicate action of its category: an NZB that is an
exact copy of a job (or of another NZB of the archive) is skipped under the
action refuse and listed, in the upload result, in a `<name>.refused.txt` beside
the archive in `.processed/` and in Activity, and the other NZBs are
added. An archive of nothing but copies goes to `.failed/`. The jobs are
recorded together in one step, and a watched archive that is seen again after a
crash adds nothing twice.

Every download has a **source kind** (Usenet NZB, web file, torrent, remote
file or debrid), and the Add download dialog shows the kind it detected for
each file and link before anything is added: an NZB file is "NZB", an `http` or
`https` link is "NZB from URL" (it is fetched as an NZB) or, when its path names
a file such as an archive, a disk image or a video, "Web file", a `.torrent`
file, a link to one or a magnet link is "Torrent" and an `ftp`, `ftps`, `sftp`,
`webdav` or `s3` link is "Remote file". NZBs, web files and remote files can be
added, and a torrent or magnet link can be sent to a [debrid service](#debrid-services); a torrent nothing routes to a debrid account is marked "Not supported yet", is left out of the checks and cannot be sent, and the API refuses it the same way ([API](api.md#source-kinds)). Everything
after the download is the same for every kind, and only Usenet jobs appear in
the SABnzbd-compatible API. The queue and the history have a **Protocol** filter that
always lists every protocol (Usenet, BitTorrent, Debrid, HTTP, Remote files), in that
order, whether or not a job of it exists; the choice is kept in the address
(`?kind=torrent`).

Add download is one dialog for every kind, with one zone: drop or browse for files
(NZB, torrent, Metalink) or paste anything (links, magnet links, or an NZB document, which
is taken as a file named `pasted.nzb`; there is no separate paste tab). Text pasted while
no text box has the focus is added at once; text typed or pasted into the box under the
zone is added with **Add URLs**. Two buttons under the zone open the other ways:
**Remote** (a saved remote source and a path) and **Link list** (many links at once).
Every item is looked at by the server before anything is added (nothing is stored and no
download starts): the row shows the protocol that fetches it (Usenet, BitTorrent, HTTP,
Remote files or Debrid), its size when known and, when more than one route is open
(for example a debrid service when the torrent is cached, or BitTorrent), a **Route**
choice worded from the routes the server lists. A row also shows only the options that apply to it: **Download in order** on a torrent, the
**checksum** on a web file, the **debrid** switch on a torrent, magnet or hoster
link when a debrid account exists, and the **archive password** only when an NZB or
an archive is listed (it is not sent for a torrent). Category, priority,
post-processing, the output folder and **Start paused** apply to every row. Files
dropped anywhere on a page (NZB, torrent or Metalink) and links pasted outside a
text field (web, magnet or remote) open the dialog with them already listed.

**Start paused** starts ticked while Settings, General, **Start new downloads
paused** is on; untick it to start a download at once. That setting records
every download added from the web app, the browser extension or the native API
paused (a request that says `start_paused: false` still starts) and leaves
downloads added through the SABnzbd and qBittorrent compatible APIs, RSS feeds
and the watched folder alone, because Sonarr and Radarr expect a download to
start. A job added paused says so in the queue ("Added paused: resume to
start") until you resume it.

### Duplicates by kind

A download is a duplicate when it is the same as a job that is not failed or
cancelled, and how that is decided depends on the kind. Add download checks every
row as it comes in, and the answer names the kind of the match:

| Kind               | Same download when                                                                                                                   | Named        |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------ | ------------ |
| NZB                | the same content (the same articles), or the same name and size                                                                      | by NZB hash  |
| Torrent            | the same info hash, from a `.torrent` file or a magnet link, in either order (also for a magnet link sent to a debrid service)       | by info hash |
| Web or remote link | the same address once normalised (scheme and host in lower case, default port and `#fragment` left out; the path and query are kept) | by address   |
| Any                | the same name and size                                                                                                               | by name      |

An NZB link is only matched by name until it is added, because its NZB is fetched
then. A duplicate follows the duplicate action of its category, as set in Settings,
Post-processing; in the API the answer of `POST /api/v1/jobs/check-duplicates` and
the `409` of `POST /api/v1/jobs` carry the kind (`by`: `hash`, `info_hash`, `url`
or `name`), see [API](api.md).

To see what a pasted or dropped list holds before adding it, `POST /api/v1/jobs/inspect` answers per
item the kind, name, size, a torrent's files and these same duplicate matches, without adding
anything. An http(s) link is fetched for it once (an NZB, a Metalink or a `.torrent` file is read,
any other file only by its headers) and a magnet link's metadata is looked up in the swarm only when
asked for; it also lists the routes the item could take (own servers, TorBox Usenet, debrid cached or
not, the BitTorrent client) with why each is or is not available, following your routing settings; see
[API](api.md).

### Adding a direct download

A link to a file on a web server (not an NZB) is a **web file**. In the Add
download dialog, paste the link into the zone of the dialog and switch **Download as
a web file** in its row (a link whose path names a file starts switched on); a
web file is not read as an NZB, so it is not checked for duplicates or health.
The row takes an optional **checksum**, for example `sha256:<hex>`. Through the
API the same is `kind=http` and `checksum`, see [API](api.md#source-kinds).

Gonzo downloads the file itself, through the outbound proxy and the same
address policy as every other fetch (private, loopback and link-local addresses
are refused unless URL fetching may reach them; see
[Configuration](configuration.md)). When the server answers byte ranges the file
is fetched in parts over several connections, at most **connections per host**
at once for all jobs together; otherwise it is one stream. The finished parts are
checkpointed every few seconds, so a restart or a stop continues where the
download was, as long as the server still serves the same file (same ETag, or
Last-Modified when it has no ETag) and ranges; otherwise the file starts again
from the beginning. A stream cannot be resumed. The file name comes from the
`Content-Disposition` header or the link, reduced to a plain name; nothing can
write outside the job's folder.

When a checksum is known, the file is verified before anything else happens to
it: the one you gave, else the one the server states (`Digest`, `Repr-Digest` or
`Content-MD5` headers), else a `.sha256` or `.sha512` file next to the link. A
mismatch fails the job with `download.checksum_mismatch`, removes the file and
publishes nothing. Without a checksum the file is published as downloaded. Then
the job goes through the same steps as any other: category, priority,
duplicates (the same link twice is a duplicate), extraction of an archive,
sorting, plugins, integrations, notifications, history and statistics.

A site that wants a login takes **headers** (for example an `Authorization`
header or an API key) and a **cookie**, set on the **Web sites** tab of Sources, Logins
for web file sites, per host. They are sent to that host only, also after a
redirect, and are shown masked; masking is not encryption (the database holds
them as they are, the backup carries them in its sealed secrets entry).

### Torrents

Paste a magnet link or the address of a `.torrent` file in **Add download**, or
drop a `.torrent` file there. Gonzo then downloads it itself, in the same
process, with DHT, peer exchange and the encrypted peer protocol, and it checks
every piece against the torrent's hashes before the piece counts as written: the
progress in the queue is the verified part, and a piece that fails its hash is
fetched again. When all the files are in, the job goes through post-processing and
is published like any other job, and then it keeps uploading from its own files
(see [Seeding](#seeding-finished-torrents)).

A `.torrent` file is read when you add it, so the job has its name, its size and
its files at once, and a file with unsafe paths or too many files is refused. A
magnet link first has to fetch the file list from the swarm: the job shows 0 until
it arrives, and it fails with "no metadata arrived" when nothing delivers it within
3 minutes. The job's detail lists the files with the part of each that is verified;
**Download in order** (a switch in the row of Add download and on the job) fetches
the pieces from the start of the files to the end, so a video can be played while
it downloads; the pieces then arrive in the order of the files instead of the order that suits the swarm. A torrent can be added with only some of its files
through the API (`files`, see [API](api.md#torrents)); the files you leave out are
not downloaded and not published.

**Choosing the files.** **Add download** shows the file tree of a torrent in its
row: folders that fold, a box per file and folder, the size of each, the selected
size against the total, and **Select all** and **Select none**. A `.torrent` file
shows it at once (the server reads the file, with the same limits and path rules as
when the job is made). A magnet link has to ask the swarm first, so the row says it
is waiting for the file list (up to 3 minutes) and the Add buttons wait with it;
**Add without choosing files** gives the wait up. Fetching the list is network traffic
like a download: it goes through the torrent client on the network path you
configured (a bound interface or the SOCKS5 proxy), and while the kill switch holds
that path down nothing is sent and the row says so. The lookup asks for the file list
only, no piece of any file is requested or written, and the swarm is let go when the
list arrives, when the time is up and when you close the dialog or remove the row. The
list is kept for 15 minutes, so adding the torrent does not fetch it again. A torrent
that goes to a debrid account is never looked up, since that would show your address to
the swarm. Files whose extension your [unwanted extension
rules](#post-processing) refuse are unselected, and the row names them and the rule;
tick one again and it is yours to take. A job with no file left selected cannot be
added. Settings, Appearance has **Choose the files when adding a torrent** (on by
default, saved per user): off, the dialog shows no tree and adds every file, with the
unwanted extensions left out, as the API does.

**Without the dialog.** A torrent added any other way (the API without `files`,
Sonarr and Radarr, an RSS feed, a Torznab grab, the browser extension) never waits
for a choice. It takes every file except those the unwanted extension rules refuse
(Settings, Post-processing; the rules are global, a category has no rule of its own for
torrents), and a torrent whose files are all unwanted is refused. The rule applies at
once to a `.torrent` file and to a magnet link whose file list was looked up in the
dialog, and when the metadata arrives for any other magnet link; the job's detail then
shows which files are selected. The rule's action (pause or fail) is about files
found in an NZB or an archive and does not apply here: a torrent's unwanted files are
simply not downloaded.

**Settings of one torrent** (GONZBD-249). The torrent card of the job's detail has a
**Files** tab and a **Trackers** tab, and the limits of the torrent.

- **File priority.** Every file has a priority: skip, low, normal or high, which you can
  change while the torrent downloads. The pieces of a file with a higher priority are asked
  for first, so a high file arrives before a normal one and a low file after it. Skip means
  the file is not downloaded and not published; it is the same choice as unticking it in the
  add dialog, so there is one list of the files that are taken. At least one file has to stay,
  and the files of a finished job cannot change. A piece that two files share is fetched at the
  higher of the two priorities. With **Download in order** on, the pieces of the next stretch of
  each file are still raised above the priorities.
- **Trackers.** The Trackers tab lists the torrent's trackers tier by tier with the state of
  each (working, updating, not contacted, or the error), the peers the last announce returned,
  and **Re-announce**, which asks every tracker for peers at once. You can add a tracker (to the
  first tier or a tier of its own), change a tracker's address and remove one; it applies to the
  running torrent at once, is kept with the job and is what the torrent starts with after a
  restart. The tracker addresses go where all the torrent traffic goes, so the address policy,
  the outbound proxy, a bound interface or the SOCKS5 proxy of the [network
  path](torrents-network.md) apply to them, and over SOCKS5 a UDP tracker shows the error that
  it cannot be reached. A tracker address of a private tracker holds your passkey, so the list
  shows it with the passkey replaced; to change a tracker you type the new address in full.
  Peers, seeds and leechers are what the tracker answered to its last announce that worked (a
  tracker that does not say how many seeds and leechers it knows shows 0; a dash means no
  announce has worked yet). Whoever can see the job (its owner and the admins) can change its
  trackers; a cancelled job cannot be changed.
  To see which tracker hosts of all your active torrents answer, use the tracker check of the
  native API (`/api/v1/diagnostics/trackers`); it goes over the torrent network path, sends
  nothing while the kill switch holds and shows hosts only, see [Torrent
  network](torrents-network.md#checking-the-trackers-of-your-torrents).
  The DNS leak check (`/api/v1/diagnostics/dns-leak`) tells whether the name lookups of torrents
  leave through the torrent interface or proxy; it is local and contacts no outside service, see
  [Torrent network](torrents-network.md#checking-the-torrent-path-for-a-dns-leak).
- **Limits.** A torrent can have its own download limit (the job's speed limit, as for any
  job), its own upload limit and a maximum of peers. They apply at once. A limit never lets a
  torrent run above the limits over it: the global limit, the limit of the BitTorrent
  protocol (download and upload) and the category's limit are checked as well, and the lowest
  holds. A torrent without limits of its own follows those, and 50 peers is the default
  maximum.

**Restart.** The pieces that are verified are kept in the state folder and written
at a bounded interval, after the files are fsynced. After a restart (or a crash)
the job continues from them. When that state is missing or does not fit the files
on disk, the data that is there is hashed again and what passes is kept; nothing
is trusted without one of the two.

**The client runs only while a torrent job does.** Nothing listens and nothing
talks to a tracker until a torrent job starts (downloading or seeding), and the
client stops after the last one has stopped downloading and seeding. Its port is `torrent_listen_port` (51413 by default), and the speed is limited
by the BitTorrent limits and the global limit ([Settings](configuration.md#speed-limits)). A torrent
is only added from Add download and the native API: the SABnzbd API, the feeds and
the watched folder never start one.

#### Where your torrent peers are

Gonzo can count the peers of the torrents that run now by country, with the speed to and from each country
(`GET /api/v1/torrents/peers/countries`, also on the event stream; see the [API](api.md#peers-by-country)). The
country comes from the bundled DB-IP database, in memory, without any outside request. Only counts are kept: no
peer's address is stored, logged or shown, and the counts are empty while no torrent runs or the torrent network
path is down. Peers that cannot be placed (private addresses) are counted as unknown.

#### Seeding finished torrents

A finished torrent is **published and completed first**, then it keeps uploading.
Nothing waits for the seeding: the job is completed in the history as soon as its
output is published, and the history, the notifications and the plugins see an
ordinary completed job.

- **What the row says of its protocol.** Under a job's name the queue and the history show a short line in your
  language: the servers and the share of articles written for Usenet, seeds and peers for a torrent, the service and
  whether it was cached for a debrid job, the mirrors of a Metalink file, the host of a remote source. The server
  sends these as codes, so they follow the interface language; a line shows only what is known yet.
- **Upload and ratio on the row.** A torrent's row in the queue shows the upload speed, what it has uploaded, the
  ratio and the goal that applies (the category's rule, else the global one). A torrent that reaches its goal raises one notification, **Seeding goal reached** ([Notifications](notifications.md#events)). A torrent that seeds is a completed
  job, so it is a queue row only where a client asks for it (`GET /api/v1/queue?include=seeding`); Sonarr, Radarr
  and other clients of the compatible APIs see no change.
- **Where the files are.** The files the torrent downloaded stay where they were
  written, in the job's own folder in the incomplete folder
  (`<incomplete>/<job id>/`), and nothing but the torrent client ever writes
  there. Post-processing does not touch them: verifying and repairing do not run
  for a torrent (every piece was checked against its hashes), extraction writes
  to a work folder, and sorting, clean-up and plugins work on a staged copy of the
  output. If the payload is an archive, the extracted files are published and
  the archive keeps seeding from the job's folder. Only what post-processing made
  in that folder (the staging tree and the extracted files) is removed after the
  publish.
- **How it is published.** On one filesystem the published files are **hard
  links** to the seeding files, so the data is on the disk once; across
  filesystems (the incomplete and the complete folder are on different disks) the
  output is a **copy**, staged, validated and then renamed into place as for every
  job, and the seeding files stay where they are. Either way the published
  output is yours: removing the seeding files never touches it.
- **When it stops.** Seeding ends at the first limit that is reached: a **ratio**
  (uploaded / the size of the selected files) or a **seed time** (since the
  publish). The limits are set globally on the **BitTorrent** tab of Sources, **Seeding
  torrents** (default: a ratio of 1, no time limit) and per category in
  **Settings, Storage and categories** (empty follows the global limit; 0 is no
  limit of that kind, so a category can lift one). Both at 0 seeds until you stop
  it. They are checked every few seconds and read each time, so a changed limit
  applies to torrents that already seed. When one is reached the torrent is
  stopped, then the job's own folder is removed (nothing else is, and only that
  folder), and the job is marked done seeding.
- **Where to see it.** The **Seeding** tab of the queue lists the torrents that
  seed, with the upload, the ratio against its limit and the time against its
  limit; the job's detail shows the same and has **Stop and remove the seeding
  copy** and **Stop and keep the files** (the second leaves the job's folder
  where it is, and it is removed with the job when you delete it from the
  history). Switching **Keep finished torrents seeding** off makes a torrent be
  published and stopped as before. Seeding is a record beside the job, not a
  state of it: the job stays completed.
- **Restart.** A torrent that seeds before a restart seeds again afterwards from
  the same files. The verified-piece state is kept for it, so the files are not
  hashed again; when that state is missing they are, and a file that is gone ends
  the seeding with that reason.
- **Speed and space.** The upload is limited by the BitTorrent upload limit (Settings,
  Downloads). The seeding files count as used space like any file: the free-space
  forecast of a queued torrent that will seed does not hand its downloaded files
  back, and the storage view shows the bytes the seeding torrents hold
  (see [Operations](operations.md#2-volume-layout)).
- **Sonarr and Radarr.** The SABnzbd-compatible API does not list torrent jobs; the
  qBittorrent-compatible API does. Add Gonzo to Sonarr, Radarr or Prowlarr as a
  **qBittorrent** client ([3rd-party integrations](integrations.md#sonarr-radarr-and-prowlarr-as-torrent-clients))
  and they send torrents to it, read the state below (`uploading` while it seeds, `stoppedUP`
  once seeding is over), import from the published output while the torrent keeps
  seeding, and remove it when its limit is reached. The state they read is the one above:
  completed, with the output published and seeding recorded beside it.

**Your address is visible** unless you bind torrents to a VPN or a proxy in
the BitTorrent tab of Sources, "Torrent network": peers and trackers of a torrent see the
address of this server, and what you download and share is your responsibility
([Security](security.md#torrents), [Torrent network, VPN and kill switch](torrents-network.md)). A [debrid service](#debrid-services) is the
alternative when that is not acceptable.

### Debrid services

A **debrid service** (Real-Debrid, AllDebrid, Premiumize or TorBox) takes a
torrent, a magnet link or a link to a file hoster, fetches or caches it on its
side and gives back HTTPS links. Gonzo sends the item to the service, shows the
service's progress in the queue while it works, and downloads the resulting
files itself with the same downloader as web files (through the outbound proxy,
with resume and the per-host connection limit). No incoming port is needed, and
the peers of a torrent see the service, not your address. What you download is
your responsibility and is subject to each service's terms; Gonzo only passes
your request on.

**Accounts.** On the **Debrid** tab of Sources, add an account with
a name, the service and the API token you copy from the service's account page.
The token is stored as a secret: it is shown masked, kept out of logs and
diagnostics, sent to that service's own host only (a redirect to another host is
refused) and included in a backup only in its sealed secrets entry. Masking is
not encryption; the database holds the token as it is. **Test** asks the service
who the token belongs to and says whether it is premium and until when.

**Sending something.** In **Add download**, a magnet link, a `.torrent` file or
link, and any `http` or `https` link can be sent with the **Send to a debrid
service** switch of its row; the **Debrid account** choice of the dialog picks
the account (by default the one the category sends torrents to, else the first
account). A hoster link is a link to a file on a hoster the service supports; the
service unlocks it and Gonzo downloads the file. Through the API this is the
`debrid` option, see [API](api.md#debrid-accounts).

**Per category.** A category can **send torrents to debrid**: its torrents and
magnet links then become debrid jobs instead of being downloaded by Gonzo. A
category that says nothing follows the default category's choice, and **Do not
use debrid** opts one out. The same applies to torrents arriving through the API
and the link list. A torrent nothing routes anywhere is downloaded by Gonzo
itself ([Torrents](#torrents)).

**Only when it is cached.** A service that has a torrent cached has it ready at
once, at full speed; one it does not have can leave it waiting for hours. The
routing of torrents that go to a debrid account is therefore an **ordered list of
routes**, tried in turn until one applies:

| Route             | Applies when                                                             |
| ----------------- | ------------------------------------------------------------------------ |
| `debrid_cached`   | the service has the torrent cached: it goes there                        |
| `torrent`         | always: Gonzo's own BitTorrent client downloads it                       |
| `debrid_uncached` | the service does not have it: it goes there anyway and fetches it itself |
| `refuse`          | always: the torrent is not added. A list that is used up refuses as well |

The built-in list is `debrid_cached, debrid_uncached`: every torrent goes to the
service, as before. `debrid_cached, torrent, debrid_uncached` takes cached items at
full debrid speed, downloads the others itself, and uses the service only if the
BitTorrent client may not be used. There is one global default list and one per
category (an empty list follows the default), and a second list for a torrent the
check cannot place: the service has no cache check, the check failed or took more
than 15 seconds, or the torrent has no readable info hash. Without that second list
such a torrent is treated as **not cached**. A list in which a cached, an uncached
and an unplaced torrent all go to the service asks the service nothing.

Each cache check is counted for the statistics (GONZBD-325): `cached`, `not cached` or
`unknown` with the account and the time, also when the torrent is then refused. The
**cache hit rate** is the cached share of the checks that got an answer; unknown
answers (Real-Debrid and AllDebrid have no cache check) are left out of it, and a range
without an answered check shows no rate rather than 0 percent. It is part of
`GET /api/v1/stats/protocols`, and resetting the statistics clears it.

In Settings, Categories, the choices **If it is not cached** and **If the service
cannot say** offer the usual orders (_Send to debrid anyway_, _Download with the
BitTorrent client_, _Refuse_); any other order, set through the API
(`GET` and `PUT /api/v1/settings/routing`, `debrid_routes` of a category), shows as
_Custom order_. The `torrent` route makes an ordinary [torrent](#torrents) job: the
torrent network settings and the kill switch apply to it like to any torrent. It is
only taken when the route may start a BitTorrent download (the web interface, the
native API, the qBittorrent-compatible API and the link list; not a feed or the
SABnzbd API, and not a build without the client). Only the steps of the list are
used: where the `torrent` step cannot be taken it is skipped and the **next listed
step** is tried, and if that is `refuse` or the list ends, the torrent is refused with
the reason (_this download may not use the BitTorrent client_). A torrent goes to the
service only if a debrid step is in its list; the built-in list has them, so a setup
that never changed it behaves as before. _Refuse_ adds nothing: the web interface and the API
answer with the reason, and Activity has an entry. The check never holds a
job: it is one request that is given up after 15 seconds, and the answer is a route
at once.

Which services can be asked is the service's choice, not Gonzo's: **Premiumize**
(`cache/check`) and **TorBox** (`torrents/checkcached`) have a documented cache
call and Gonzo uses it. **Real-Debrid** removed `instantAvailability` from its API
and **AllDebrid** documents no such call, so their torrents are always "cannot
say" and follow that setting. A download that names its account itself (the
**Debrid account** choice of Add download, or `debrid` in the API) goes to that
account without a check.

The same check marks the torrent results of [Discover](indexers.md) as cached or not
cached at the account of the category, in a call of its own that never holds the
list, at most 100 hashes per request and 12 requests a minute per account.

Every torrent that went through this decision records the route and the reason:
the job's details and the history show **Route** (_Sent to Premiumize_ or
_BitTorrent client_) and **Why** (for example _Not cached at TorBox_), and the
Activity has an entry. Sonarr and Radarr, adding the torrent through the
[qBittorrent-compatible API](compatibility.md#75-torrentsadd), see it accepted
whichever route it takes, and a refused one answered with `Fails.` and the reason in
the log.

**Several accounts, with failover.** A category can name a **group** of accounts in
priority order: pick the first account in **Send torrents to debrid** and add
**fallback accounts** below it. A new job goes to the first account that is
working and has a free slot. An account is skipped when its token was refused, its
premium ended, its service is failing or rate-limiting (until its back-off is over,
which follows the service's `Retry-After`), or all its **slots** are in use (the
number of jobs that may run at the account at once, set on its row on the Debrid
tab; 0 sets no limit of Gonzo's). A single account is a group of one, so a setup
from before keeps working. When no account of the group fits, the job goes to the
first one that still exists and waits or fails over there.

A job whose account fails **before its transfer starts** (the token is refused, the
service fails or rejects the item, its files cannot be listed or their first address
cannot be had) moves on to the next account of its group. Each account is tried once
for a job; the item left at the failed account is deleted, and the move and its
reason appear in Activity (type `debrid.failover`) and as
**Moved on from** on the job's source card. A job whose transfer already started stays
on its account: it resumes or retries by the usual rules above.

**Account health.** Each account on the Debrid tab shows its state (working, token
refused, no premium, service failing, rate limited, all slots in use), the premium's end
and the days left, the slots in use, when a failing or rate-limited service is tried
again and its last errors. Gonzo learns this from the calls it makes and from a check of
each account about every 30 minutes (one call to the service's account endpoint); the
health is kept in memory, so after a restart an account reads as not checked until the
next check. A premium that ends within the warning period (7 days; `PUT /api/v1/notifications/debrid-expiry`
sets 1 to 90), and again when it has ended, raises one notification for
that end date: the activity entry `debrid.premium_expiring`, which the event **Debrid
premium ending** of notification channels, webhooks and push devices carries
([Notifications](notifications.md#events)). The sidebar's debrid line adds the accounts
that are skipped and the premiums that end soon.

A debrid account, a remote source or a site that goes down, and one that works again, raises one
notification for each change: the activity entries `source.down` and `source.up`, which the event
**Source down or back** of notification channels, webhooks and push devices carries
([Notifications](notifications.md#events)). Gonzo reads the state of the sources every 30 seconds; a source that
stays down or is switched off says nothing, and the state at startup is not announced.

**Routing rules.** A category decides where a torrent goes; **rules** decide by more
than its category. On the **Debrid** tab, under the accounts, **Routing rules** is an
ordered list. For each download the first rule that is on and whose conditions all hold
wins; a download no rule matches is routed by its category exactly as before. A rule
matches on any of these (an empty field is no condition):

| Condition              | Matches                                                                                                                                                                         |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Categories             | the category the download is filed under, any case                                                                                                                              |
| Smallest, largest size | the size in GiB: from the indexer or feed, else the torrent file, else the `xl` of a magnet link. A download whose size is not known does not match a rule that limits the size |
| Indexers or feeds      | the name of the indexer or feed it came from (Discover, RSS), or the host of its address                                                                                        |
| Trackers               | a host name; a tracker on a subdomain of it matches too. Only the host is compared, never the passkey in the address                                                            |
| Kind of download       | a `.torrent` file, a magnet link, or a link to a file hoster                                                                                                                    |

What a matching rule does is what it sets; what it leaves empty follows the category,
then the default category:

- **Send to** the category's account, **these debrid accounts** in priority order (a
  group with failover, as for a category), or **no debrid account (direct)**: a torrent is
  downloaded by Gonzo's own BitTorrent client, a link as a web file.
- **Steps**: the order of routes of [Only when it is cached](#only-when-it-is-cached)
  for this rule.
- **Only when cached**: the rule's list is `debrid_cached` followed by a fallback, which
  is the rule's own steps or else the category's without their debrid steps, or else the
  BitTorrent client. The cache check is the one above (one request, never holding a job),
  and an item the service cannot place counts as not cached. When the fallback is the
  BitTorrent client and it cannot be used (see below), the download is refused with
  the reason: a rule's list has no debrid step after it.
- **Longest wait for an uncached item**, see below.

A link to a file hoster goes to a debrid account **only when a rule says so** (kind
_Link to a file hoster_, on a link added as a web file); without a rule it is a web file
as before.

A job sent to the service for an item that is **not cached** waits there until the
service has fetched it, which can take hours. The **longest wait** (per rule, else the
**default** under the rules; 0 waits as long as the service takes) bounds that. When it
is over and the item is still not ready, Gonzo deletes the item at the service and
the job takes the next step of its list: with the `torrent` step it becomes an ordinary
[torrent](#torrents) job (with the kill switch and the other torrent rules) and the
route says so, and without one, or when the BitTorrent client cannot take it (a link
to a hoster, or a build without the client), it fails with a reason that names the
service and the wait.

While the **torrent network path is down** (the kill switch holds torrents back) a
`torrent` step is skipped and the next step is tried; the route then reads _The torrent
network path is down, so the torrent step was skipped and it went to {service}_. A list
with no later step that takes the torrent, or with `refuse` next, refuses it with the
reason, exactly as for a submission that may not use the BitTorrent client at all.

**Test a sample download** under the rules: give a category, a size, an indexer, a
tracker and a kind, and the screen says which rule matches (or that the category's
setting applies), the accounts, and for each answer of the cache check where the
download goes. Nothing is sent to a service. The job's details and the history show
the **Routing rule** that picked the route next to the route and why. The rules are
settings: they are part of a [backup](backup.md) and are restored with it. Through the
API see [Routing rules](api.md#routing-rules).

**What the queue shows.** A debrid job is downloading from the moment it starts.
While the service works its bar is the service's own progress: _Waiting at the
debrid service_ while the item is queued there, _At the debrid service 42%_ while
it downloads, then the files are downloaded by Gonzo and the bar is the usual
one. The id of the item at the service is recorded before the first poll, so a
restart continues polling it and never adds the torrent twice. The polls start a
few seconds apart and slow down to once a minute while nothing changes, and a
service that answers _rate limit reached_ is given time (its `Retry-After`).
After the files are published, the item is deleted at the service (and a cancelled
job's item too); a failed job keeps it, so a retry can use it. Only items Gonzo
added are ever deleted.

**When it fails.** A service that gives up on an item (no peers, a dead torrent,
a file too big), a token it refuses or an account that was removed fails the job
with the service's reason in its history; a link the service cannot handle fails
at once. A retry adds the item again. A job waiting for the service counts as
downloading for the limit of jobs at once, although it uses no connections.

### TorBox Usenet

When your own Usenet servers cannot complete a job, a category can hand the NZB to
the **Usenet downloader of your TorBox account**. TorBox fetches the articles on
its side and serves the files over HTTPS; Gonzo downloads them with the same
downloader as other debrid files and then runs its usual post-processing (verify,
repair, extract) and publishes. It needs a TorBox account on the **Debrid** tab of
Sources (the other services have no Usenet downloader) and a TorBox plan that
includes Usenet.

**What TorBox receives.** The route sends **the NZB file and the job's name to
TorBox**. Nothing else of the job goes (no password, category, path or setting).
An NZB lists the newsgroups and article ids of a release and often the name of what
it contains, so only turn the route on for categories whose NZBs you are content to
share with TorBox. TorBox accepts an NZB of up to 100 MB. What you fetch and the
use of the service are subject to TorBox's terms.

**Per category.** In Settings, Categories, **TorBox Usenet** (shown once a TorBox
account exists) is:

- **Off** (the default): the NZB goes to your own servers only, and nothing is
  sent to TorBox.
- **Fallback**: the job runs on your own servers as always. When it would fail
  because articles are missing on every own server that holds them (no server has
  them, the job cannot be completed or is past every server's retention), Gonzo
  sends the NZB to TorBox instead of failing the job. The same happens at the
  start of a job when no Usenet server is available (none is set up or enabled, or
  all are over their quota). A job that fails for another reason (a server login
  refused, servers down, a full disk, a damaged NZB) fails as before, and the
  health check before the download and a PAR2 repair that comes up short still end
  the job in the usual way.
- **Always**: the NZB goes straight to TorBox and your own servers are not asked.

A category that says nothing follows the default category. The **TorBox account**
choice (shown with more than one TorBox account) picks which account fetches them;
**Automatic** takes the TorBox account of the category's debrid route, else the
first TorBox account.

**One job, both attempts.** The job keeps its place in the queue, one history entry
and one name. When the own servers give up, it goes back to the queue (never to
_failed_) and the TorBox attempt starts; the SABnzbd-compatible API shows the same
job throughout, so Sonarr and Radarr see a normal completion
([Compatibility](compatibility.md)). The job's detail and its history entry show a
**TorBox Usenet** section with the route, what the own servers lacked and where
TorBox is (_Queued_, _Fetching the files_, _Ready_). The files of the failed own
attempt are removed from the job's folder when the NZB is sent, since they cannot
be completed; the files from TorBox arrive in that folder and are published only
after post-processing succeeds. The item is added at TorBox once (its id is
recorded before the first poll, so a restart resumes polling) and deleted there
once the job is published or cancelled; a failed job keeps it, and a retry stays on
TorBox.

**When it fails.** A TorBox error (a plan without Usenet, the active-download or
monthly limit, an NZB it refuses, a token it refuses, an item it fails) fails the
job with TorBox's code and text in its history. After a fallback the text also
names why your own servers gave up. TorBox asks for the NZB to be sent as a plain
file and is told to do no post-processing of its own, so repair and extraction stay
Gonzo's.

### Adding a remote file or folder

Files and folders on an FTP, FTPS, SFTP, WebDAV or S3 server (a seedbox, a NAS,
a bucket) are downloaded from a **remote source**, a saved server. Add one on the
**Remote sources** tab of Sources: its type, address, login, a **start
folder** that paths start from, and the number of **parallel transfers** (1 to 8,
2 by default) its downloads may have open at once, across every job. The
**Test connection** button connects, signs in and lists the start folder (and the
watched folder, when there is one); it changes nothing on the server. For SFTP the
first test shows the server's host key, which is pinned when you save, so a
different server is refused later; for FTPS, WebDAV over https and S3 the
certificate can be pinned the same way as for the backup destinations. The
password, private key or secret key is shown masked, which is not encryption,
and is sealed in backups ([Security](security.md#remote-sources)).

In Add download, the **Remote** button under the zone takes a source and a path inside it: a file,
a folder, or nothing for all of the source. A folder is **one job** that pulls
every file in it and its subfolders. You can also paste an `ftp://`, `ftps://`,
`sftp://`, `webdav://`, `webdavs://` or `s3://` address into the zone of the dialog:
it is matched to the saved source of that server (host, port, and the folder it
starts at), and the job keeps only the source and the path. An address with a
password in it is refused, and so is an address of a server with no saved source,
or a path outside the source's folder: credentials are never taken from a pasted
link, they belong to a source. Links of the **Link list** are not remote
files.

The files of a job are transferred with as many parallel transfers as the
source allows, each on its own connection. A file is written at its place and
fsynced every few seconds, and only then is the number of bytes in place
committed, so after a restart a file continues from there: with `REST` over FTP,
an offset read over SFTP and a `Range` request over WebDAV and S3, while the
file on the server is still the one that was started (same size, and the same
modification time where the protocol reports it reliably; otherwise the file
starts again). Before anything is published, the size of every file on disk is
checked against the size the server listed, and a file that is not the same
fails the job and publishes nothing. The folder walk reads at most 16 levels,
10,000 files and 100,000 entries, and fails with a message when a folder is
bigger, instead of publishing part of it. Symbolic links are skipped, never
followed (over FTP and SFTP, which have them), and a name that is not a plain
name or that differs from another only in case fails the job. The speed limit
for remote files is under **Settings, Downloads, Remote file downloads**, next
to the global limit; the bytes appear as protocol `remote` in the statistics.

A source can also **watch a folder**: every item in it (a file, or a folder as
one job) becomes a download in the category you choose. An item is taken when its
size and time were the same at two checks in a row (every 60 seconds by
default), so a file the seedbox is still writing is not taken half-way; names that
start with a dot or end in `.part`, `.tmp` and similar are never items. Gonzo
remembers what it added, also across restarts and after the job is gone from the
history, so nothing is added twice. **Delete the remote copy once the download is
published** is off by default; when it is on, the files of that download are
deleted on the server only after its output was published, and only while each is
still the file that was fetched. Folders are left in place. A failed or cancelled
download deletes nothing.

### Adding a Metalink

A **Metalink** file (`.meta4`, RFC 5854, or the older `.metalink`, Metalink 3.0)
names a file, several **mirrors** that serve it, and **hashes** of it. Drop it
into Add download or paste a link to it (a link whose path ends in `.meta4` or
`.metalink`); through the API it is an upload or a URL with `kind=auto` or
`kind=http` ([API](api.md#source-kinds)). The watched folder takes it too. The
SABnzbd-compatible API and feeds stay NZB-only and refuse it.

- **One job per file.** Every `<file>` of a Metalink becomes its own web file
  job, with its own folder, so publishing and post-processing see one file per
  job like for any other web file. The Add dialog shows the kind "Metalink".
  File names go through the same reduction as other web files; a name with
  directories keeps only its last element (every job has its own folder, so two
  files cannot collide), and a name that is absolute or has a `..` part is
  refused, with the whole Metalink.
- **Mirrors.** Only `http` and `https` mirrors are used. `ftp`, magnet and
  torrent sources are skipped (never fetched); a file with no `http` or `https`
  mirror is refused. The ranges of the file are spread over the live mirrors of
  the **best priority** (1 is best; in Metalink 3.0 a higher preference is a
  better priority), each connection going to the mirror this job uses least, within
  the per-host limit of each host. A worse priority is used only when every better
  mirror has been dropped. The `location` of a mirror is read but not used.
  Every request goes through the same outbound proxy and address policy as a web
  file, and a site's login applies to its mirrors.
- **A failing mirror is dropped.** A mirror is dropped when it keeps failing
  (after the usual retries), answers a status such as 404 or 403, serves a file
  of another size than the Metalink states, or serves bytes whose piece does not
  match its hash; the piece is then fetched again from another mirror and the
  bad bytes never count as downloaded. When no mirror is left the job fails with
  a message that names each mirror's host and why it was dropped
  (`download.checksum_mismatch` when they all served wrong bytes,
  `download.failed` otherwise).
- **Hashes.** Piece hashes (RFC 5854 `pieces`, or the 3.0 `<pieces>`) are
  verified piece by piece as each part arrives, and the hash of the whole file
  before anything is published; a mismatch fails the job with
  `download.checksum_mismatch` and publishes nothing. The strongest supported
  hash is used: sha-512, then sha-256, then sha-1 and md5 only when nothing
  stronger is given. A Metalink whose hashes are all of a kind Gonzo cannot check
  (for example sha3-256) is refused with a message saying so, instead of being
  downloaded unchecked. A Metalink without any hash is downloaded as given and
  falls back to the checks of a web file (the server's digest headers, a
  `.sha256` file beside the mirror that answered first). A piece hash needs the file's size in
  the Metalink. A signature in a Metalink is ignored.
- **Resume.** The verified parts are checkpointed with the job. After a restart
  the download continues from them, from any live mirror (mirrors differ in their
  ETags, so the size and the hashes of the Metalink say it is the same file), and a mirror
  dropped for serving wrong bytes or another file is not asked again. A mirror
  dropped only because it could not be reached is tried again on the next run.
- **Limits.** A Metalink is at most 8 MiB, lists at most 100 files with at most
  64 mirrors each, and a document type declaration is refused.

### A list of links

The **Link list** button under the zone of the Add dialog takes many links at once: paste them,
one per line, or choose a `.txt` file. Blank lines and lines that start with
`#` are skipped. A list holds at most **100 links**; a longer one is refused
before anything is fetched, so split it. Each link becomes its own job, and the
category, priority, post-processing level, archive password, output folder and
"paused" choice of the dialog apply to all of them. The category is the one you
chose; with "Auto" each job is filed by its category aliases, its NZB's category
tag and the category match names, as for any other submission. A single NZB name
cannot apply to a list, so renaming is off on this tab.

Every link goes through the same URL fetch as the links of the zone and
`POST /api/v1/jobs`: only `http` and `https` links, the address policy
(private, loopback and link-local targets stay blocked unless
`url_fetch_allow_private` is on), the outbound proxy, the redirect, size and time
limits, NZB validation, category aliases and the **duplicate action of the
category**. A link is fetched and checked before its
job is recorded, so a bad link leaves no failed job behind.

Fetches are paced: at most 4 links are fetched at once (the same limit as
background URL fetches), and the jobs of a group are recorded in list order
before the next group is fetched, so the first of two identical NZBs is the
original and memory holds at most four NZBs. The dialog shows that it is working and
answers when every link has been handled. A link that repeats an
earlier line is not fetched twice.

The answer lists every line, in order:

| Result            | Meaning                                                                                                                                                                                                                                                         |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Added             | A job was recorded (its name links to the job).                                                                                                                                                                                                                 |
| Duplicate         | The NZB is a copy of an existing job or of an earlier line. With the action `refuse` the line is skipped and the original is named; with `allow`, `pause`, `fail` or `backup` a job is added and handled as the action says; the answer names the action taken. |
| Invalid           | The reason is given: a scheme other than http or https, an address that is blocked, an HTTP error, a response that is not a supported NZB, an NZB over the size limit, a timeout.                                                                               |
| Not supported yet | A magnet link or a `.torrent` link. Torrents are not downloaded yet; the line is reported and nothing is fetched.                                                                                                                                               |

Secrets in a link's query string (`apikey`, `r`, tokens) are redacted in the
answer, the job's source and the log. The native API takes the same list:
`POST /api/v1/jobs/links` with JSON `{"links": [...]}` or `{"text": "..."}` plus
the options `category`, `priority`, `post_process`, `password`, `output_dir`,
`start_paused` and `allow_duplicate`, and answers per line (see
[API](api.md) and `api/openapi.yaml`).

A submission is acknowledged only after it is stored durably.

### Watched folder

The watched folder takes every kind of download Gonzo can add, so any tool that
drops files into a folder works with it. It is scanned every few seconds
(Settings, Watched folder), and a file is taken only after its size and
modification time stayed the same across two scans, so a file that is still
being written is left alone.

| File                  | What it is                                                                                    | Becomes                                   |
| --------------------- | --------------------------------------------------------------------------------------------- | ----------------------------------------- |
| `.nzb`                | An NZB, also zipped or compressed (`.gz`, `.bz2`, `.zip`, `.7z`, `.rar`)                      | One job per NZB                           |
| `.torrent`            | A torrent file                                                                                | A torrent job                             |
| `.magnet`             | A text file with one magnet link (what a torrent blackhole writes with **Save Magnet Files**) | A torrent job                             |
| `.metalink`, `.meta4` | A Metalink                                                                                    | One web file job per file of the Metalink |
| `.url`                | A Windows internet shortcut: `[InternetShortcut]` with a `URL=` line                          | A job for the address                     |
| `.txt`                | A list of links, one address per line; blank lines and lines that start with `#` are ignored  | One job per address                       |

Every file goes through the same intake as Add download, so the same checks and
the same duplicate check apply, per kind: an NZB by its content, a torrent by
its info hash (a `.torrent` file and a magnet link of the same torrent match each
other), a link by its normalised address. A file directly in the folder has no
category; a file in `<folder>/<category>/` gets that category. A link may be a
web address, a magnet link or the address of a server that has a saved remote
source (it is matched to the source as a pasted link is, and refused when none
matches).

A handled file is moved to `.processed/`. A file that cannot be added (a duplicate,
a file that is not what its name says, a link that is not an address, a file over
the size limit, a kind this installation cannot download, such as a torrent when
there is no torrent downloader) is moved to `.failed/` with a `<name>.reason.txt`
beside it, and the reason is put in Activity. A link file that holds
several links is taken when at least one of them was added; the links that were
not added are listed in a `<name>.refused.txt` beside the file in `.processed/`
and in Activity. Files of any other name are left where they are.

Adding a torrent from a folder means Gonzo joins its swarm, as Add download
does: only put torrents in a folder you want Gonzo to download.

#### Sonarr and Radarr torrent blackhole

Sonarr and Radarr can hand torrents to Gonzo through a folder, with the
**Torrent Blackhole** download client (Settings, Download Clients):

1. Set **Torrent Folder** to Gonzo's watched folder, or to a sub-folder named
   after the category (for example `/watch/tv`).
2. Turn on **Save Magnet Files**; keep the default **Magnet File Extension**
   `.magnet`.
3. Set **Watch Folder** to the folder Gonzo publishes finished downloads in (the
   complete folder or the category's folder), so Sonarr and Radarr find them.
   Both apps must see that folder under the same path as Gonzo or have a Remote
   Path Mapping ([Sonarr and Radarr](sonarr-radarr.md#3-paths-sonarr-and-radarr-must-see-the-output)).

A torrent job is named after the name inside the torrent. The blackhole matches
a finished download to the torrent file it wrote by that name, so it finds the
download when the torrent's own name is the file name it wrote, as it is for most
indexers.

## Post-processing

After the download Gonzo verifies and repairs with PAR2, extracts RAR, ZIP
(including password-protected ZIP), 7z (multi-volume and AES-encrypted) and tar archives (plain, gzip, xz, bzip2 or zstd) and single compressed files
(including multi-volume and nested sets, within the safety rules in
[Archive formats](archive-formats.md)), can extract RAR, 7z and ZIP sets while the
download runs (direct unpack, [Archive formats](archive-formats.md#direct-unpack-of-7z-and-zip)), cleans up archives and PAR2 files, and
publishes the result into the complete folder. Repair and extraction run in
supervised worker processes. PAR2 repair transforms each source slice once per chunk, not once per recovery block; the repaired files are the same. Verify, repair and extract start as soon as the last article is written, while the download's files are still being fsynced; the job reads `downloading` until that fsync is recorded. The stage records of a job (its entry into verifying, repairing and extracting and the attempts) do not wait for the disk; after a power failure a stage whose record was lost runs again from the job's files (GONZBD-ADR-22). Output is published only after validation. The
level of post-processing is set per category or job. Cancelling or deleting a job stops its workers before it returns. The Overview's "Workers busy" counts running worker processes, so a worker that outlived its job shows there.

**Settings, Post-processing** also holds:

- **Rename obfuscated files.** A file with a hash-like name, also in a release
  without PAR2 data, gets its real name from the archive headers, the NZB
  subject or the file type, and the largest media file is named after the job.
  Extensions can be left alone. Every rename is listed in the job's log and
  stays inside the job's own folder. A category can override the switch.
- **Remove sample files.** Files named sample or proof that are below 5% of
  the largest video file are deleted, with the folders that leaves empty. The
  only video file is never removed. A category can override the switch.
- **Hard links while downloading.** A file that is complete and verified is
  hard-linked into the job's output folder while the rest still downloads, as
  NZBGet 26 does, so a media app can start on it. Only files that are not
  archive volumes, PAR2 files or obfuscated names are linked, and only after
  every PAR2 slice of the file matched (or, without PAR2 data, every article
  matched its size and CRC). The final publish keeps the links. If the job
  fails or is cancelled, the links Gonzo made are removed and the job's own
  copy stays for a retry. The incomplete and the complete folder must be on
  one filesystem; the switch is refused with the reason otherwise. A category
  can override the switch.
- **Password list.** Passwords tried in order on an encrypted archive after
  the job's own password sources (the submission, the job name, the NZB meta
  tag). The number tried per archive is bounded (10 by default) and the list
  is a secret that only admins can read.
- **Password list sources.** Up to 20 lists of archive passwords that Gonzo fetches
  for you and refreshes on a schedule; see
  [Password list sources](#password-list-sources) below.
- **Unwanted extensions.** A block or allow list of extensions (with `*` and
  `?` wildcards), checked against the file names of a new job's NZB and again
  against everything extracted from its archives. A job with an unwanted file
  is paused with the reason on it, or failed with the code
  `unwanted_extension`. The same list also leaves files out of a torrent that comes
  without a choice of files, and is the preselection of the file tree of a torrent in
  Add download (see [Torrents](#torrents)).
- **When no password opens an archive.** Continue (publish the archive as it
  is), pause until you add a password, or fail with the code
  `encrypted_no_password` (the default). A category can choose its own.

### Password list sources

**Settings, Post-processing, Password list sources** subscribes to lists of
archive passwords. Gonzo ships with no list address: you choose the sources.
A source is one of:

- **An https address.** Fetched through the outbound proxy (Settings, Network
  and proxy) under the same address rules as an NZB link, so an address that
  resolves to a private network is refused unless you allowed that. It can send
  one header, for example `Authorization: Bearer ...` or `X-Token: ...`. The
  address, its query string and the header value are stored as secrets, the
  screen shows the address as `https://host/path?REDACTED` and the header value
  as `********`, and logs and Activity never hold the query string.
- **A file in the config folder** (`/config` in the container). Give the path
  relative to that folder (`passwords/my-list.txt`) or an absolute path inside
  it. A path with `..`, a symbolic link that leads out of the folder, the
  database, the backup key and the `backups` and `plugins` folders are refused.

Each source has a refresh interval (hourly, every 6 hours, daily or weekly), a
switch, a **Refresh now** button, and shows when it was last fetched, how many
passwords it holds and the last error. A new or changed source is fetched at
once.

A list is plain text, one password per line, in UTF-8. Blank lines and lines
whose first character (after spaces) is `#` are ignored; a password keeps its
spaces, and a repeated line counts once. See
[`passwords.example.txt`](passwords.example.txt) for the format, with fake
passwords. At most 1 MiB and 10,000 passwords are read from one source. An
answer that is larger, is not text (a web page, binary data), has no password
or has a line longer than 256 characters is refused with that reason.

**A refresh never empties the list.** When a fetch fails or its answer is
refused, the last good copy stays in use, the source shows the error, and the
Activity gets one entry per source per day, not one per try.

**The order.** On an encrypted archive Gonzo tries, in this order: the job's
own password (the submission, the job name, the NZB meta tag), the hand-kept
list, then the subscribed lists in the order of the sources, without trying a
password twice. Within the hand-kept list and within each subscribed list, a
password that opened an archive before is tried first. **The number tried per
archive counts all of them**: with the default of 10, a subscribed password
that would be the 11th is never tried, so raise "Passwords tried per archive"
when you subscribe to a long list. Every try is an extraction attempt, so a
long list makes a job that no password opens take longer to give up.

A release that carries its password in the NZB meta tag needs none of this:
check that your indexer fills the `password` meta tag of the NZBs it serves, and
a password list is rarely needed.

**Retry after a refresh** (off by default). With the switch on, a refresh that
added passwords retries once the jobs that failed in the last 7 days with
`unpack.encrypted` or `unpack.password_missing` and still have their files. A
job is retried at most once this way.

**Refresh from the scheduler or the API.** The Scheduler has the action
"Refresh password lists": a rule with it runs a refresh of every enabled source
at its time on its days. It takes no end time. `POST
/api/v1/settings/postprocess/password-sources/refresh` does the same (admin
only; see the [API reference](api-reference.md)).

The subscribed passwords are secrets like the hand-kept list: only admins can
change the sources, no answer of the API, no log line, no diagnostics file and
no MCP answer holds them, and an encrypted backup carries them
([Backup](backup.md)). Masking in the screen is not encryption.

## Categories and sorting

A category has a destination folder inside the complete directory, a default
priority and a post-processing level. Create one per app (for example `tv`,
`movies`). Jobs without a category use the default; unknown names fall back
to the default. A category can also have **aliases** (with `*` and `?`
wildcards, matched case-insensitively): a category name a client sends, or an
NZB's category tag, that matches an alias files the job in that category. The
exact category name wins, then the first category in order with a matching
alias. **Settings, Storage and categories** holds the folders, the categories
and the destinations; every path field has a Browse button for the server's
folders.

**Settings, Sorting** (off by default) places and renames the files of a
finished job as SABnzbd 4.x sorters do: a sorter names the categories and
kinds of release (TV episode, dated episode, movie, other) it is for, a
minimum file size and a format such as `%sn/Season %s/%sn - S%0sE%0e.%ext`.
The first enabled sorter that fits places the files below the category's
folder; nothing is overwritten, and a name that is taken gets a number. The
pane previews the path of a sample name and the sorter that took it. A job that
another tool added through an API key is left alone unless the sorter has
"Also sort jobs added through the API".

## History

History lists finished jobs with status, size, time taken and the output path.
Filter (including by failure reason and by owner), search, retry failed jobs
(the notice says how many articles are kept from the earlier run and how many
will download, or that everything downloads again), **Mark as completed** (turns
a failed job into a completed one by hand; its files stay as they are), delete
entries (optionally with their files) and export to CSV. Retention can be set so
history does not grow without bound, and an **Archive** view holds finished
jobs older than the age you set under Settings, Downloads. Statistics (volume per day, per server, category and protocol, durations,
failures, a heat map) are on the **Statistics** screen. The screen counts every
protocol first: the headline cards (downloaded, jobs finished, average speed), the daily volume,
which starts split by protocol (category and, while Usenet is in use, server are the other
choices), and a **By protocol** table with the volume, share, jobs and success rate of each
protocol for the range you pick (7d, 30d, 90d, 1y or All; every protocol with a downloader has
data). What only Usenet has sits in a **Usenet** section at the end of the screen, which
is shown while Usenet is in use: jobs saved by repair, the share of articles a fallback server
delivered, the missing articles per server, the quota forecast and the provider detail. The
Overview's **Volume by protocol** card splits the speed and the bytes by the source
kind of the jobs too, for the shorter ranges of the Overview.

With **Cross-protocol retry** on (Settings, General), a download that failed for good
is looked for again in the other protocol: Gonzo searches your indexers for the same
release (same title, a size within 15 percent, the protocol it is looking in) and adds
the best match like a result added from the Discover page, so the category, the duplicate
check, the destination and, for a torrent, the category's route list apply. It looks
once for each failed job and protocol, also across a restart, and the failed job, its
files and its history entry stay as they are. A search that finds nothing is recorded
with the reason, and the job details list the attempts and the job that was added.

![Statistics: the cards and the volume by protocol first, the Usenet section last](assets/statistics-protocols.png)

The details of a history entry explain what happened in the job's own terms.
A **Usenet** job shows the articles missing per server and how short the PAR2
data is. A **torrent** shows what it uploaded, its ratio and how its seeding
ended (a ratio or time limit, you, or its removal). A **web file** shows the host
or mirror it came from, the mirrors that were dropped and why, the requests that
had to be tried again, and the checksum with whether it matched. A **remote
file** shows the source, the path, the files fetched and whether the remote copy
is deleted. A **debrid** job shows the service, the account's name, how the item
was sent and its files. A failure names its protocol's own cause and what to do:
a torrent that could not be fetched, a checksum that does not match, a remote
transfer that failed, a service that did not deliver, and the way back is to
retry or to add the torrent, link or file again, never "the NZB" unless it was
one. A web file's record of the hosts that served it and of its retries is kept
with the job (`detail.http.served_by` and `detail.http.retries`, see the
[API](api.md#job-source-detail)).

![The history details of a web file that failed its checksum: the checksum does not match, the host it came from, the requests tried again and what a retry does](assets/history-web-file-failure.png)

![The history details of a web file that failed its checksum: the checksum does not match, the host it came from, the requests tried again and what a retry does](assets/history-web-file-failure.png)

### Output nobody imported

A download that finished and was added through the SABnzbd API (by Sonarr, Radarr
or another app) normally leaves the complete folder soon: the app imports it and
then has the job removed. When the output folder is still in place after the time
set under Settings, Storage and categories (**Warn about output nobody imported**,
`unimported_after_minutes`, 120 minutes by default, 0 is off), the job is marked
**Not imported**:

- History shows a **Not imported** badge with the size of the output, and the
  **Import status** filter keeps only those jobs. The job's details name the folder
  and offer the existing **Delete files** action. Gonzo never deletes or moves the
  output itself.
- Settings, Storage and categories shows how many downloads and how much space are
  not imported, with a link to the filtered History.
- Once for each job, Gonzo writes an activity entry and sends the **Output not
  imported** notification (`job.not_imported`, see [Notifications](notifications.md))
  with the name, category, size and path. Web push has it on by default; a channel
  starts with it off. A restart does not send it again, and neither does a folder
  that comes back after it was cleared.

The mark clears by itself when the folder is moved or deleted. Only a job another
app added counts, and only in a category an app uses: Gonzo takes a category to
have an app behind it when an API key named it (the `cat` or `category` parameter
that apps put on their queue, history and add calls) within the last 7 days. A
download you add by hand, or in a category nobody polls, never warns. Jobs finished
before the feature was switched on are marked too but are not announced one by one
(only jobs that finished within the last 7 days are). A job whose files a sorter
placed into a folder shared with other jobs is left out, because that folder is not
its own. See [Troubleshooting](troubleshooting.md#output-that-is-not-imported) for
the usual causes.

## CPU and memory in the header

On wide screens the header shows Gonzo's CPU and memory beside the current
transfer rate, as a CPU readout and a RAM readout. The CPU readout is the share of the
processors the container may use (the CPU limit of the container, else every
core), so a full share means fully busy; it covers Gonzo and its repair and extract
workers. Memory is the container's memory use when cgroup v2 is mounted, else
the process's resident memory; with a memory limit set it turns to the warning
colour when it nears the limit (above 85 percent of it). Point at a readout for the breakdown (Gonzo
process, workers, cores available, throttling, memory limit, Go heap); click it
to open **Diagnostics**. The figures come from the metrics digest the live
stream already pushes, so the header adds no requests. Every user, viewers
included, can turn the readouts off under **Settings, Appearance, Show CPU and
memory in the top bar**. The phone layout has no speed readout and no CPU and
memory either.

## Speed limit and scheduler

The header has a speed limit menu with presets for the global limit. Below them
it lists the limit of each protocol group (Usenet; web files, remote files and
debrid together; BitTorrent download; BitTorrent upload) with what applies now, lets you
change one, and holds the switch of the alternative speeds. The **Scheduler**
applies rules by day and time: pause, limit speed (the global limit or one of
the protocol limits), switch the alternative speeds on, or restrict categories,
with temporary overrides. Quotas per server can be forecast. See
[Configuration](configuration.md#scheduler).

### Speed limits per protocol

One **global limit** caps every download together, and under it each group of
protocols has a limit of its own: **Usenet**, **Direct** (web files, remote
files and debrid together, a ceiling) and **BitTorrent download**, plus a
**BitTorrent upload** limit. Web files, remote files and debrid also have a limit
of their own under Settings, Downloads: each is held to its own limit while the
others run at theirs, and all three together to the direct limit. A protocol
limit never exceeds the global limit in force, and a group without a limit is
limited by it. The global limit is one budget for all
of them, torrents included: the torrents take what the others leave of it, and
always at least half of it, so a busy Usenet queue cannot starve them and they
cannot stop it. Each limit has an **alternative** value for times when you want
less (or more) speed: switch **Alternative speeds** on in the speed menu or in
Settings, Downloads, or let a Scheduler rule do it, and every limit that has an
alternative value uses it. Settings, Downloads shows the limits and their
alternative values in your speed unit. The statistics and the **Volume by protocol**
card of the Overview show the speed of each protocol next to these limits.
The SABnzbd API's speed limit is the Usenet limit; see
[Compatibility](compatibility.md#64-deliberate-differences-from-sabnzbd).

### A speed limit for one job

A job's row menu, and the **Speed limit** entry in the Details card of its page,
limit that one job: **No limit**, the same presets as the header menu, or a
value of your own in the unit you chose. The queue row says "limited to ..."
while it is set. The limit sits under the global limit, the category limit and
the schedule: the lowest of them holds. It is kept with the job, so it survives
a restart, and it applies to the running job within a second.

A job held back by its own limit leaves its connections idle on purpose. They go
to the next job in the queue the way connections a stalled job leaves idle do,
so a limited background download does not keep the rest of the queue waiting,
and the line stays busy. A limited job does not count against "jobs downloaded
at once" while its limit holds it back. A user of the **user** role limits its
own jobs only. The SABnzbd API has no per-job limit, so it neither shows nor
sets one.

**Settings, General, Speed units** shows and accepts every speed in bytes
(KiB/s, MiB/s, GiB/s) or in bits (Kbit/s, Mbit/s, Gbit/s), whichever your line
is sold in. It is your own preference, saved as soon as you change it, and
does not change anyone else's view. Every speed follows it: the Overview, queue
rows, statistics, the source pages, the Scheduler's limits and examples, the
limit fields and the charts with their labels. A screen reader says the unit in
full ("mebibytes per second", "megabits per second"), not the abbreviation. A new installation starts with bits
(Mbit/s); an installation that already existed when version 0.9.0 was installed keeps
bytes for every user who has not chosen.

## Sources

The main navigation has one **Sources** item (on the phone, in the More sheet). Its page is
one list of every source: each Usenet server, debrid account, remote source, web site that has a
login of its own, and the torrent network. A row shows the protocol, the state (healthy, slow,
down, idle or disabled, with the reason), the speed in your speed unit, the connections (or the
peers of the torrent network), the quota (bytes of a Usenet quota, slots of a debrid account)
and the last error. The cards above the list count the sources that work, the Usenet speed, the
torrent network, the debrid accounts and the remote and web sources. Filter the list by
protocol and by state; the old tab addresses (`#/sources/usenet`, `#/sources/bittorrent`,
`#/sources/debrid`, `#/sources/remote-sources`, `#/sources/web-sites`) open the list filtered by
that protocol. A Usenet server has a switch in its row; every other source is always on.

Click a row to open **Selected source** at the right of the list (the address then carries
`?source=<id>`). A name can be changed there for a server, a debrid account and a remote source;
a site is its host and the torrent network has no name. **Add source** opens the form of a new
Usenet server, debrid account, remote source or web site login in the same pane. **Import from
SABnzbd** and **Test all** (the Usenet servers) are in the head of the page.

- **Usenet server**: its card (state, speed, latency, missing rate, quota, forecast and cost,
  test, switch, delete), the editor (host, credentials, role, priority, ceiling, pipeline depth,
  retention, shared account, alternative addresses and the test with its result), adaptive
  tuning with its log and undo, the hours of the day, and the tuning of the addresses of a server.
- **Debrid account**: the token (masked), slots, test and health (state, premium days left, slots
  in use, back-off and recent errors), and the **routing order** of links that can go more than
  one way ([Debrid services](#debrid-services)).
- **Torrent network**: route, VPN or proxy, kill switch, listening port (with the notice when the
  container fixes it), port mapping and the local and external port test, **Seeding torrents**, and a
  button to the qBittorrent API under Settings, API access.
- **Remote source**: the editor of the source with its connection test, its watched folder and a
  way to remove it ([Adding a remote file or folder](#adding-a-remote-file-or-folder)).
- **Web site**: the headers and cookie sent to that host ([Adding a direct download](#adding-a-direct-download)).

Below the list, **Protocol settings** holds what belongs to a whole protocol: for Usenet the shared
connection allowances (several server entries on one provider account), the server volume and
ranking, the propagation delay (**Hold back very new posts**: a job whose newest article is
younger waits so every server has it; Force priority and Force start skip the wait) and **Fail jobs
that cannot complete** (on by default: a job whose missing articles exceed what its recovery data
can repair is stopped at once with the reason `download.cannot_complete`; up to 5 missing articles
never stop a job); for web files the connections open to one host at once (1 to 16, 4 by default).
A server's switch and name, like a debrid account's or a remote source's name, are also one call of
the native API ([Changing a source](api.md#changing-a-source)); each change is an entry in Activity
(Audit). The Newznab and Torznab indexers are listed under Discover.

The foot of the sidebar, and the phone's Overview, show one line for each protocol in
use: the Usenet servers that are up, the state of the BitTorrent network (VPN or proxy up,
direct with the address visible, or down with the torrents held back), the debrid accounts
whose token was last found valid (by a test, a call or the check Gonzo makes about every 30
minutes), with the accounts that are skipped for now and the premiums that end within 7
days, the remote sources whose last test reached them (a source not tested yet is counted as
such, not as failed) and the number of web sites. A line in trouble (a server down, the
torrent path down, a refused debrid token, a debrid account skipped or whose premium ends
soon, an unreachable source) is a link to the list of its protocol. Test a remote source in its pane to fill in
its line; Gonzo does not test remote sources by itself ([API](api.md#protocol-health)).

A protocol that has no source yet shows what to add instead of an empty table. The Sources item in
the menu has one warning mark, and only when a protocol that is set up is in trouble (the lines
above). The commands in the command palette open the page, and `G` then `S` opens Sources. The old
addresses `#/usenet`, `#/bittorrent`, `#/debrid`, `#/remote-sources`, `#/web-sites`, `#/servers`
and `#/settings/indexers` open the list filtered by their protocol.

### The top bar

The bar above every page shows, from left to right: the trail of the page, the download speed (in the unit you
chose under Settings, General), the limit in force (a menu to change it), the state of the BitTorrent network
when BitTorrent uses a VPN, an interface or a proxy (a link to its tab; hidden when BitTorrent is not in use
or goes out directly), what is paused one by one, then search (the command palette, `Ctrl` or `Cmd` `K`), the
notification bell, the theme switch, **Pause all**, **Add download** and the menu of your account (your keys,
the shortcuts, Sign out).

**Pause all** opens a menu: pause until resumed or for 15 minutes, 1 hour, 3 hours or a time of your own, then
**Protocols**, with one entry for each protocol in use (Pause Usenet, Pause BitTorrent, and so on) and **Pause
seeding**. A paused protocol keeps taking jobs, which wait; the other protocols go on. The bar names what is
paused ("Paused: BitTorrent"); the global pause shows as **Resume all**. `Shift P` pauses or resumes the
torrents. See [Speed limit and scheduler](#speed-limit-and-scheduler) and the API's `paused_protocols` and
`seeding_paused` ([API](api.md)).

The bell lists the latest entries of the activity log with the unread count, **Mark all read**, a link to
Settings, Notifications and webhooks, and one to the whole Activity page. Escape closes it.

### First-run setup

On a fresh install the setup wizard follows the pages above. After the administrator account it asks
which protocols you will use (Usenet, BitTorrent, Debrid, Remote sources, Web sites; pick any number)
and then has one step for each protocol you chose, with the form of its tab on Sources: the first Usenet server
(tested before it is saved), the BitTorrent network (direct, a VPN interface or a SOCKS5 proxy), a
debrid account, a remote source, the web sites. A BitTorrent or web step that you leave at its
defaults counts as done when you press **Continue**, so a setup without Usenet is not asked for a
server and can finish; skipping a step is always possible. **Upload sabnzbd.ini** on the first of
these steps chooses Usenet and opens the SABnzbd import. After the folders and categories, the last
step lists the values for Sonarr and Radarr, each with a copy button: the SABnzbd API (address and
Full API key) and, when BitTorrent was chosen, the qBittorrent API (host, port and URL base; the
user name is anything and the password an API key). The wizard is
shown once: leaving it or finishing it dismisses it.

## Where the settings are

Settings has twelve panes. Panes that earlier versions kept apart are sections of one pane, and the old address of
each still works: it opens the pane it moved to, at that section.

| Pane                       | Holds                                                                                                 |
| -------------------------- | ----------------------------------------------------------------------------------------------------- |
| General                    | the language, the theme, the density, the speed unit (Appearance) and the browser tab status          |
| Protocols                  | what was **Downloads**: the bandwidth limit, the limits per protocol, jobs at once, history retention |
| Categories and storage     | the folders and categories, **Sorting** and the **Watched folder**                                    |
| Post-processing            | unpacking, repair and the health check                                                                |
| Sonarr and Radarr          | what was **API access**: the keys, the qBittorrent API, the path mapping                              |
| Notifications and webhooks | the channels and the log, the **3rd-party integrations** and the **Phone and desktop app**            |
| Plugins                    | the plugins and their keys                                                                            |
| RSS feeds                  | the feeds, until Discover takes them                                                                  |
| Users                      | users, sign-in, the API keys of people                                                                |
| Network and proxy          | the proxies, HTTPS, the torrent network and **Metrics**                                               |
| Backup and import          | backups and the import of a SABnzbd configuration                                                     |
| About and updates          | the version, the licences and the update check                                                        |

A plugin that has settings adds a pane of its own before Backup and import. The names in the rest of this guide
(Settings, Downloads; Settings, Appearance; Settings, Watched folder) are the old pane names: look for them in the
pane that holds them in this table.

## Download settings

**Settings, Downloads** holds what every protocol shares:

- **Bandwidth limit**: the most all downloads together may use (0 is no limit);
  a schedule rule or the pause button changes it for a while.
- **Speed limits per protocol**: the limit of Usenet, of web files, remote files
  and debrid together, of the BitTorrent download and of the BitTorrent upload,
  each with an alternative value, and the switch of the alternative speeds
  ([Speed limits per protocol](#speed-limits-per-protocol)).
- **When a download is cancelled**: keep or delete the files already
  downloaded, when the cancel request does not choose. Finished downloads are
  never touched.
- **Jobs downloaded at once** (1 to 8, 1 by default): only jobs that use
  connections count, a job that has taken no article for a few seconds is
  stalled and stops counting, and the next job also starts by itself when a
  server's connections sit idle for a few seconds.
- **History retention**: keep entries for a number of days and at most a number
  of entries (0 keeps everything), and move finished jobs older than a set age
  to the history **archive** (off by default).

## RSS feeds

**Settings, RSS feeds** polls RSS and Atom feeds of NZB links and adds the
items that ordered accept, reject and require rules take, with a preview of
what each rule does to each item. A feed takes torrents (magnet links, `.torrent`
files, Torznab feeds) only when you switch **Take torrents** on for it. A SABnzbd configuration's feeds and filters
can be imported. See [RSS feeds](rss.md).

## Servers and tuning

**Servers** holds your providers with priorities, connection ceilings, TLS and a
login test. Missing articles fall back to the next server. A server is
**required** (downloads pause while it is unreachable) or **optional** (skipped
for a back-off period after repeated connection failures). Adaptive tuning
adjusts the number of connections it really uses and pipeline depth per server
within the ceiling you set, shows what it changed and can undo it. A server
added without a pipeline depth gets 8 requests per connection.

Tuning decides only from windows in which the server set the speed. A window in
which the download writers were held back by the disk (the dirty-data wait while
files are flushed, as on a pool of hard disks), waited for a speed limit, or in
which a job started or ended, makes no probe, step back or trim, because its
speed says nothing about the connection count; only a high article error rate
still backs the server off. Connections that the app closed and reopened after
you changed a server are not counted as failed articles.

**Alternative addresses.** A server can have more than one address (host and
port, TLS on or off, an optional label such as US or EU) of the same account,
instead of several server entries: one login, one connection ceiling and one
shared account allowance for all of them, also while connections move between
them. **Failover** uses the first healthy address and moves on when it fails or
does clearly worse, returning once probes on the first keep succeeding. **Load
balance** spreads connections over the healthy addresses by what each delivers
and how often it errs. An article one address reports missing is not asked of
the others unless you mark them as holding different articles. **Test
connection** checks every address. With "Let tuning reorder the addresses" on (the
default), tuning moves an address to the front after it has been steadily better
over at least 15 minutes; each move lists its numbers and has Undo, which also
locks the order. Statistics, the server replies and Prometheus say which
address served what.

**Provider hours.** From the hourly statistics of the last 4 weeks Gonzo marks
the weekdays and hours (in the schedule's time zone) in which a server is
clearly below its usual transfer rate or fails more. Per server the mode is **Off**, **Suggest only**
(the default: the map is shown, nothing changes) or **Apply** (in a bad hour the
server drops in priority for new articles, or is held when you allow that; a
server is never held when no other server could take its articles). The server's
card shows a weekday-by-hour map with the numbers, the changes with Undo, and
can turn a marked hour into a scheduler rule. It needs about 3 weeks of data
before it marks anything.

**Server replies.** The server's card lists the error replies the provider sent
(for example a 451 takedown, a login refusal or a "too many connections"), with
what each means, the count in the last hour and since start, and when it was
last seen. A 451 or 411 reply counts as an article that is not there, not as a
server failure. For an error reply the card also shows the request that drew it
(`BODY <message-id>`), so an error that follows one article can be told from a
random one.

A provider that now and then answers `500` to a `BODY` request is not treated as
failing: Gonzo keeps the connection, asks again on the same server and, if
`BODY` keeps drawing a 500, asks for the whole article (`ARTICLE`) and drops its
headers. A server that answers 500 to `BODY` several times in a row is asked
`ARTICLE` first until its connections are re-established. The article counts as
failed on that server, and in the adaptive tuning, only when those retries run
out.

**Rank servers by success** (off by default) orders the servers of the same
priority tier and role by measured success. See
[Forecast and ranking](forecast-and-ranking.md).

## Notifications

Under **Settings, Notifications** there are 26 kinds of channel (chat,
push, email, Home Assistant and Kodi messages, and Apprise), quota alerts for
servers with a quota, and a notification log that shows every event with each
delivery attempt and its result, with a resend for a failed one. **Settings, 3rd-party integrations** connects Sonarr, Radarr,
Lidarr, Readarr, Plex, Jellyfin, Emby, Kodi, Home Assistant and custom webhooks,
with the action each runs on which trigger, a test and a delivery history (see
[3rd-party integrations](integrations.md)); **Settings, Phone and desktop app** holds
web push (its notifications for a failed job, a finished job, a paused queue and
a held job carry buttons such as Retry, Resume or Open), the install code and
quiet hours; **Settings, Metrics** turns the
Prometheus endpoint on. Settings, 3rd-party integrations also holds Prowlarr
(sync its indexers into Gonzo, or search through it) and MQTT with Home
Assistant discovery for dashboards and widgets ([MQTT and widgets](mqtt-widgets.md)). See [Notifications](notifications.md). The activity
log records what happened.

## Users, sign-in and API access

The users, the app keys and the personal tokens are tables in Settings > Users; Settings > Plugins starts with the plugin policy (unsigned plugins) and shows, for a selected plugin, the hosts it may reach.

**Settings, API access** holds the main and NZB-only keys, the per-app keys
with scopes (including `stream` for players and `mcp`), the path mapping for
the apps that use the SABnzbd API, and the switch of the read-only
[MCP server](mcp.md).
**Settings, Users** holds admins, users (who add and manage their own downloads
in the categories allowed to them) and viewers, passwords, TOTP, passkeys and
kiosk users with a token only: see [Users and API keys](users.md) and
[Security](security.md). An admin can give a user a **download allowance**
(bytes per day, week or month, a limit of jobs at once and a priority weight);
a job that would go past it waits in the queue with the reason and renewal
time, and the user is told once.

## Plugins and apps

**Settings, Plugins** lists plugins (JavaScript, WebAssembly or remote HTTP
services) with their state, source and signature, installs them from a file, a
catalogue or a manifest address, and shows what each asks for before it is
approved. A plugin can add menu entries, pages and panels. See
[Plugins](plugins.md). The installed phone and desktop app is covered in
[Phone and desktop app](mobile.md), the extension in
[Browser extension](browser-extension.md).

## Backup and restore

Settings, servers, users, jobs and history are one SQLite database. Back it up
from the UI or with `gonzod backup`; restore with `gonzod
restore`. Secrets are in a separately encrypted part. See
[Backup and restore](backup.md).

## Diagnostics

The **Diagnostics** screen shows the likely limit of the current download
(network, decode, disk, CPU), per-stage figures (the buffers stage says whether the memory budget is automatic or fixed and why it has its size), a small built-in benchmark
and a redacted support bundle you can attach to a bug report. **System health**
checks the setup (no usable server, servers without TLS, folders that cannot be
written or write slowly, the incomplete and complete folders on different
filesystems, too few connections for the measured line, a clock that differs
from a news server) with a plain explanation and a link to the setting, and the
dashboard shows a badge while a check is at warning or error. **Speed tests**
for one server, the disks, the network, a web address and a remote source run
on request, one at a time and cancellable (see [Speed tests](#speed-tests)).
Logs are
available live in the UI and as JSON lines on stderr. Prometheus metrics and a
Grafana dashboard are described in [Metrics and logs](metrics.md).

### Speed tests

A test asked for by protocol takes a `protocol` and a `target` (`POST
/api/v1/speedtests`; the Diagnostics screen does it for you):

| Protocol            | Target              | What it measures                                                                 |
| ------------------- | ------------------- | -------------------------------------------------------------------------------- |
| `usenet`            | a server id         | the connection time, then articles of a recent job over up to four connections   |
| `http`              | an address you type | one fetch of that address, at most 64 MB in 15 seconds                           |
| `remote`            | a remote source id  | one read of the largest file in the source's folder, at most 64 MB in 15 seconds |
| `debrid`, `torrent` | -                   | not supported: they answer 400 with the code `speedtest_not_supported`           |

Debrid and BitTorrent have no honest test without a file or a swarm you choose
yourself, so Gonzo does not invent one. Nothing is fetched from an outside
service unless you type its address: the address field of the web address test
starts empty. (The older network test still has its own optional test file, set
in the same card; it is the only test with a default address, a public 100 Mbit
file, and you can empty the field to turn it off.)

How a test treats limits:

- The web address test goes through the same client as web downloads: only
  `http` and `https` addresses, the outbound proxy, the address policy (a
  private, loopback or link-local address is refused unless web downloads may
  reach one), the login saved for the host (sent to that host only, also after a
  redirect) and the checks on a redirect. Credentials and secret query values
  are never shown in a result.
- A test takes only connections the protocol's own limit has free and never
  waits for one: one connection of the host (the per-host limit of web
  downloads), one transfer of the remote source, or up to four connections of
  the server's account. When downloads hold them all, the test ends as failed
  with `speedtest_slots_busy` and downloads are never held back for it. Tick
  **Pause downloads during the test** to free them.
- A test writes nothing to disk. Its bytes are not counted in the statistics, the
  quotas, the history or the speed graph, and the speed limits do not slow it:
  the figure is what the line gives, not what the limit allows.
- A result has `bytes`, `seconds` and `bytes_per_sec` (numbers; the web app shows
  the speed in bytes or bits per second as set in your preferences). Failures and
  notes are a code with parameters (`error_code`, `error_params`, `note_code`),
  which the web app words in your language.
