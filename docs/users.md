# Users, sign-in and API keys

Decision record: GONZBD-ADR-13.

## Users and roles

The first-run setup creates an admin. Admins add users under **Settings, Users
and keys**. A user is an **admin** (changes anything) or a **viewer** (sees
every screen, changes nothing). Viewers get `403` on every route that changes
state, except the ones that manage their own sign-in: signing out, their
password, two-factor codes, passkeys and their own sessions. Viewers also
cannot read the user list, the API keys, backups, a job's password or a
configuration import. The role check is one middleware, not a check in each
handler. The last admin cannot be deleted or demoted.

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
  verification required, attestation `none`. gonzbd verifies the ceremony
  itself instead of using a library, to keep its dependencies few.
- **Sessions.** The list under "Your sign-in" shows device, address and last
  use of each session; signing one out refuses that browser at its next
  request.

### Idle timeout

An admin sets how long a session may sit idle under **Settings, Users and
keys, Your sign-in, Sign out idle sessions after**: 1 day (the default), 7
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

The WebAuthn relying party id is the host of the address users reach gonzbd
at. Set `GONZBD_PUBLIC_URL` (for example `https://dl.example.com`). Without it
gonzbd uses the request's own origin, but only when the request carries no
forwarding headers, the host is a name (not an IP address) and the scheme is
HTTPS (plain HTTP only on `localhost`). Otherwise passkey sign-in is reported
unavailable (`passkeysAvailable: false`) and the UI hides it.

## Kiosk users: token only

For a wall display nobody types a password into, an admin invites a user with
sign-in **Token only** (Settings, Users, Invite user). The account is
a viewer, always: GONZBD-ADR-13 allows only the admin and viewer roles, and a
token-only account can never be given the admin role (the API answers `409`,
and the database refuses it as well). It has no password, passkey or
two-factor codes, cannot add any, and the password reset command leaves it
alone. The users list shows it as "Token only" with its last sign-in time.

- **The link.** Creating the account shows a sign-in link such as
  `https://dl.example.com/login?token=...` once. gonzbd keeps only a SHA-256 of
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
Sonarr and Radarr page, so existing Sonarr and Radarr setups keep working.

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
only. Admins can list and revoke everyone's tokens with the switch above the
list. Details and examples are on the [API page](api.md).

## Locked out: `gonzbd reset-password`

Run it in the container (`docker exec -it gonzbd gonzbd reset-password`):

```
gonzbd reset-password [-user name] [-reset-totp] [-config file]
```

It asks for the new password twice (or reads one line from a pipe) and signs
that user out everywhere. Without `-user` it resets the only admin; with
several, name one. `-reset-totp` also turns off that user's two-factor codes
(lost authenticator). The password is never a flag.

While gonzbd runs, the command asks it over a unix socket in the state
directory (mode 0600: only the user gonzbd runs as, and root, can use it), so
the database is still written only by the main process. With gonzbd stopped it
opens the database itself.
