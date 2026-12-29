# Users, sign-in and API keys

Decision records: GONZBD-ADR-13 (users, roles and sign-in) and GONZBD-ADR-20
(the user role, which amends ADR-13's two-role rule).

## Users and roles

The first-run setup creates an admin. Admins add users under **Settings, Users**. A user has one of three roles:

- **Admin** changes anything and sees every job.
- **User** adds downloads and sees and manages only its own: pause, resume,
  retry, reorder (among its own jobs), cancel, stop the seeding of its own
  finished torrents, and delete its own history. It
  can use only the categories an admin allows it, and it changes no setting.
- **Viewer** sees every screen and every job and changes nothing.

Viewers get `403` on every route that changes state, except the ones that
manage their own sign-in: signing out, their password, two-factor codes,
passkeys and their own sessions. Viewers also cannot read the user list, the API
keys, backups, a job's password or a configuration import. The role check is one
middleware, not a check in each handler. The last admin cannot be deleted or
demoted.

### The user role

A user owns the jobs it adds: from the interface, with its own tokens, and with
the per-app keys an admin makes for it. Other people's jobs are not in its
queue, its history, a job page (`404`), its search, its statistics, its event
stream, its widget, or what an MCP client reads with its token or key. The
SABnzbd-compatible API shows a key a user owns only that user's jobs.

A user may also look at the file list of a torrent before adding it
(`POST /api/v1/torrents/preview`, GONZBD-250), as the scope that adds jobs allows:
the lookup of a magnet link goes through the same torrent client and network path as
a torrent job, creates no job and lists nothing of anyone else's.

A user may also inspect pasted or dropped items before adding them (`POST /api/v1/jobs/inspect`,
GONZBD-314): it needs the same scope as adding a job, stores nothing, and a duplicate answer lists only
the jobs the user may see.

What a user cannot do: change settings, servers, categories, other users,
plugins, backups, indexers, RSS feeds or integrations; read the activity log,
the logs, the metrics or the storage settings; pause all downloads; read a
job's archive password or any secret; choose where a download goes (its own job
page does say where its own output went). Output goes
to the category's folder, so library paths stay with the admin. All of that is
`403` from the one role check, and a user's per-app key or token reaches no
more than the user does.

**Allowed categories.** An admin picks, per user, the categories it may add jobs
to (`*` is the default category). A new user starts with the default category.
A submission, a category change or an NZB whose own category is not on the list
is refused with `403 category not allowed` and the reason. A user sees only the
names of its categories, not their folders.

**One queue.** Users share the one queue and its order: a user's reorder moves
its own jobs among the places its own jobs hold, so it can neither jump ahead
of someone else's job nor move it. The connection ceilings are shared as ever.
Admins see the owner of every job, and can filter the queue and the history by
owner (`?owner=<user id>` or `system`).

**Download allowance.** An admin can give each user an allowance of downloaded
bytes per day, per week (from Monday) or per month, and a limit of how many of
its jobs download at once (Settings, Users, the user's row, Download
allowance; `PUT /api/v1/quotas/{user_id}`). Like the quota of a server, the use
counts decoded bytes that were downloaded. They are counted when the job
saves its progress (every few seconds), never for each article, so a job can
pass the allowance by what one such interval downloads. The saved counts are
written without waiting for the disk to confirm the log, so a power failure
(not a restart or a crash of Gonzo) can lose the last few seconds of use. A
period starts at midnight in the time zone of the server (Settings, General).

- A job that would not fit what is left of the allowance, or whose owner has
  used it up, stays queued and is held: the queue shows why and when the
  allowance renews (`held_by.kind` `quota`), and the user is told once for each
  period (the **Job held** notification, hold kind `quota`, and an entry in the
  activity log). A job that is already downloading
  stops after saving its progress and goes back to the queue; it continues
  from there. A job larger than the whole allowance starts while some allowance
  is left and continues in the next period, so it is never held forever.
- The hold ends by itself when the period renews, or when an admin lifts it for
  the rest of the period (**Lift hold**, `POST /api/v1/quotas/{user_id}/lift`).
- To the SABnzbd-compatible API a held job is a paused job (status `Paused`).
- A user at its limit of jobs at once waits in the queue (`held_by.kind`
  `user_limit`) until one of its jobs ends; other users' jobs start meanwhile.
  A job held back by its own speed limit counts against its owner's limit all the same, so
  slowing a job down does not let the user start another; for the app-wide "jobs downloaded at
  once" it does not count, and the connections it leaves idle go to the next job.
- A held job takes no slot and never keeps back the jobs behind it.
- A user sees its own allowance and use (`GET /api/v1/me/quota`), admins see
  everyone's (`GET /api/v1/quotas`). Statistics show use per user
  (`GET /api/v1/stats/users`): admins see every user, a user its own row.

**Fair order between users.** The queue's order menu, **Between users**:
_Queue position_ (the default: the queue as it is) or _By user in turn_. With
turns, the jobs of different users start one job per user and then the next
user, instead of one user's long queue going first. Admins weight the turns:
a user with priority weight 2 starts two jobs for each job of a user with
weight 1 (1 to 100, in the same Download allowance form). Within one user the
queue order and the job priority apply as ever; Force priority and Force start
still go first; a user who is held (allowance, jobs at once) neither blocks
nor loses a turn to anyone. With one user in the queue nothing changes. The
queue shows where each job stands in the start order and why (the turn, Force,
or the queue order). The connection ceilings of every server hold for all users
together.

**Who owns what.** A job added by a signed-in person, with that person's token, or with a
key that person owns, belongs to that person. A job nobody added belongs to the
_system_: the watched folder, RSS feeds, and an app that uses one of the global
keys (the main and NZB keys, or a key an admin made for itself). Admins see
system jobs; users do not. When a user is deleted its jobs stay, with the
system as owner, and its tokens and keys go.

**Existing jobs** when Gonzo first runs with this version: nothing recorded
who added a job, but a job added through a key is the system's, as the global
keys are. A job added in the interface goes to the admin when there is exactly
one, because only that admin could have added it; with several admins the
adder is not known and the job goes to the system.

**Notifications.** A user's web push devices are told about the events of its
own jobs only, never about servers, storage or other users' jobs. The channels an
admin sets up (webhooks, chat, e-mail and the like) and the integrations
get every event: they belong to the admin and report on the whole install.
Notification action buttons stay with admins.

**Statistics.** A user's statistics are made from its own finished jobs: bytes,
counts, categories and failures. The figures only the servers know (articles,
speed, the heat map, durations, cost, providers) are the admin's.

**Plugins** are installed by an admin and run with the admin's trust: a plugin's key
reads and manages the jobs and the queue of every owner, within the capabilities its
manifest declares.

A token-only (kiosk) account stays a viewer: the user role cannot be given to
one.

## Sign-in

- **Password.** Failed attempts are rate limited per address (five failures,
  five minutes). The error does not say whether the user or the password was
  wrong. A session without "Keep me signed in" ends after the idle timeout
  (24 hours until an admin changes it); with it, after 30 days idle.
- **Two-factor codes (TOTP).** RFC 6238: SHA-1, six digits, thirty seconds,
  one step of clock drift either way. A code works once. Turning it on shows
  ten one-time recovery codes, once; they are stored hashed. A passkey sign-in
  does not ask for a code.
- **Passkeys.** WebAuthn with ES256 and RS256, discoverable credentials, user
  verification required, attestation `none`. Gonzo verifies the ceremony
  itself instead of using a library, to keep its dependencies few.
- **Sessions.** The list under "Your sign-in" shows device, address and last
  use of each session; signing one out refuses that browser at its next
  request.

### Idle timeout

An admin sets how long a session may sit idle under **Settings, Users,
Your sign-in, Sign out idle sessions after**: 1 day (the default), 7
days, 30 days or never. It is one setting for the instance
(`GET`/`PUT /api/v1/auth/idle-timeout`; viewers can read it, only admins can
change it, and the change is recorded in the activity log). A session's limit
is its last use plus the current setting, so a change reaches sessions that
already exist at their next request: shortening it signs out sessions that
have been idle longer than the new limit, lengthening it keeps them.

"Keep me signed in" keeps its own limit of 30 days idle. The longest finite
setting is also 30 days, so a remembered session only outlasts the setting
for the shorter values. With **never**, remembered sessions do not time out
either. Never does not mean forever: signing out, a password reset, an admin
revoking a session and deleting the user still end sessions at once. The
browser cookie is renewed as the session slides (capped at 400 days).

### Passkeys need a stable origin

The WebAuthn relying party id is the host of the address users reach Gonzo
at. Set `GONZO_PUBLIC_URL` (for example `https://dl.example.com`). Without it
Gonzo uses the request's own origin, but only when the request carries no
forwarding headers, the host is a name (not an IP address) and the scheme is
HTTPS (plain HTTP only on `localhost`). Otherwise passkey sign-in is reported
unavailable (`passkeysAvailable: false`) and the UI hides it.

## Kiosk users: token only

For a wall display nobody types a password into, an admin invites a user with
sign-in **Token only** (Settings, Users, Invite user). The account is
a viewer, always (GONZBD-ADR-13, kept by GONZBD-ADR-20): a
token-only account can never be given the admin or user role (the API answers
`409`, and the database refuses it as well). It has no password, passkey or
two-factor codes, cannot add any, and the password reset command leaves it
alone. The users list shows it as "Token only" with its last sign-in time.

- **The link.** Creating the account shows a sign-in link such as
  `https://dl.example.com/login?token=...` once. Gonzo keeps only a SHA-256 of
  the token (192 bits of randomness), so the link cannot be shown again;
  rotate the token to make a new one. Opening the link signs the display in as
  a viewer, with a session that stays signed in as long as it is used.
- **Not in history or logs.** The page takes the token from the address,
  replaces the address at once and sends the token to `POST /api/v1/auth/token`
  in the request body. The request log masks the `token` parameter, and a link
  with the token after `#` (`/login#token=...`) is never sent to the server at
  all.
- **Rotate and revoke.** Rotating replaces the token and signs the kiosk out;
  revoking removes the token and signs it out, and the account stays listed
  until deleted. Both are in the row's menu and ask first.
- **Bad tokens.** A wrong token counts against the sender's address, and
  against the kiosk account when it names one: the same limits as a wrong
  password (five failures, then `429` with `Retry-After`).

## API keys per client

**Settings, API access, API keys per app** makes one key per client. A key
has a name and a scope:

| Scope           | What it may do with the SABnzbd-compatible API (`/api`)                                                                                                                |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `full`          | Everything the API offers.                                                                                                                                             |
| `add_only`      | Add NZBs and read the queue and history.                                                                                                                               |
| `read_only`     | Read the queue and history.                                                                                                                                            |
| `own_jobs_only` | Add NZBs; see and change only the jobs this key added (not the global pause).                                                                                          |
| `metrics`       | Nothing on the SABnzbd API. It reads `/metrics` (see [metrics.md](metrics.md)).                                                                                        |
| `widget`        | Only the read modes of a dashboard widget: `queue`, `history`, `version`, `auth`, `translate`. It reads `GET /api/v1/widget` (see [mqtt-widgets.md](mqtt-widgets.md)). |
| `stream`        | Nothing on the SABnzbd API. It reads the stream endpoints of the native API only, to play a job's media (see [streaming.md](streaming.md)).                            |
| `mcp`           | Nothing on the SABnzbd API or the native API. It reads through the read-only MCP endpoint (see [mcp.md](mcp.md)).                                                      |

A key is shown once, when it is created or rotated. Only its SHA-256 is
stored, so it cannot be shown again; rotate it to get a new one. Revoking ends
a key for good; the switch in the list turns it off and on. The two API
keys (the Full API key and the NZB key) stay as they were: the Full API key counts as `full` and the NZB key as an
add-only key (it adds NZBs and nothing else), with their reveal flow on the
Sonarr and Radarr page, so existing Sonarr and Radarr setups keep working. Showing or copying them works for as long as you are signed in as an admin.

### Keys a user owns

An admin can give a key to a user of the user role (**Settings, API access,
API keys per app**, owner; `ownerId` on `POST /api/v1/apikeys`). The jobs the key
adds belong to that user, and the key sees and changes only that user's jobs on
the SABnzbd-compatible API, the native API and MCP, whatever its scope. Only the
scopes that act on jobs are allowed: `add_only`, `read_only`, `own_jobs_only`,
`mcp`, `stream` and `widget`. A key a user owns cannot change the configuration,
pause or resume the whole downloader, read the servers or the folders, or read a
local path, and it adds only to the categories the user may use. A global key
(the main and NZB keys, and a key without an owner) belongs to the admin: it
sees every job, and jobs added with it belong to the system. The key ends with
its user.

### Keys on the native API

A per-app key also works on the native API (`/api/v1`), sent as
`Authorization: Bearer <key>` or `X-Api-Key: <key>`, within its scope: `read_only`
reads, `add_only` reads and adds jobs, `own_jobs_only` and the NZB key add jobs
only, `full` and the main key do everything except manage users, keys and
tokens. A `metrics` key does not reach it, a `widget` key reaches `GET /api/v1/widget` only, a `stream` key the stream endpoints of a job only (`/api/v1/jobs/{id}/stream...`), and an `mcp` key none of it (it reads through `/mcp`). Keys never go in the query string
there. See [API](api.md).

## Personal API tokens

**Settings, API access, Personal API tokens** makes tokens for your own scripts
(`Authorization: Bearer gzt_...`). Each has a name, a scope (read, write or
admin) and an optional expiry, is shown once, and can be revoked. A token acts
as you and never does more than your role allows; a viewer can make read tokens
only, and a user stream, read and write tokens (a user's token sees and manages
the user's own jobs, like the user). Admins can list and revoke everyone's tokens with the switch above the
list. Details and examples are on the [API page](api.md).

## Locked out: `gonzod reset-password`

Run it in the container (`docker exec -it gonzo gonzod reset-password`):

```
gonzod reset-password [-user name] [-reset-totp] [-config file]
```

It asks for the new password twice (or reads one line from a pipe) and signs
that user out everywhere. Without `-user` it resets the only admin; with
several, name one. `-reset-totp` also turns off that user's two-factor codes
(lost authenticator). The password is never a flag.

While Gonzo runs, the command asks it over a unix socket in the state
directory (mode 0600: only the user Gonzo runs as, and root, can use it), so
the database is still written only by the main process. With Gonzo stopped it
opens the database itself.
