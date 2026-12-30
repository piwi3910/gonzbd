# Notifications

Gonzo tells you about what happens to your downloads through channels you set
up in Settings, Notifications. This page lists every kind of channel, its
settings and the provider's own documentation, then how events, delivery and
the notification log work.

## What the other tools support

The channel list was drawn from the notification connections of the tools Gonzo
replaces or sits beside (sources: the Sonarr and Radarr `Notifications` folders
in their repositories, the SABnzbd 5.1 notifications page, the NZBGet extension
index).

| Provider                                               | Sonarr / Radarr | SABnzbd             | NZBGet             | Gonzo                                                                      |
| ------------------------------------------------------ | --------------- | ------------------- | ------------------ | -------------------------------------------------------------------------- |
| Apprise (many services)                                | yes             | yes                 | Notify extension   | yes                                                                        |
| Discord                                                | yes             | via Apprise         | via Notify         | yes                                                                        |
| Email (SMTP)                                           | yes             | yes                 | EMail extension    | yes                                                                        |
| Emby / Jellyfin library refresh                        | yes             | no                  | NotifyEmbyJellyfin | no: an [integration](integrations.md), it makes the app do something       |
| Gotify                                                 | yes             | via Apprise         | via Notify         | yes                                                                        |
| Join                                                   | yes             | via Apprise         | via Notify         | yes                                                                        |
| Kodi (XBMC)                                            | yes             | no                  | no                 | yes                                                                        |
| Mailgun                                                | yes             | via Apprise         | via Notify         | yes                                                                        |
| Notifiarr                                              | yes             | no                  | no                 | yes                                                                        |
| ntfy                                                   | yes             | via Apprise         | via Notify         | yes                                                                        |
| Plex library refresh                                   | yes             | no                  | NotifyPlex         | no: an [integration](integrations.md), it makes the app do something       |
| Prowl                                                  | yes             | via Apprise         | via Notify         | yes                                                                        |
| Pushbullet                                             | yes             | via Apprise         | via Notify         | yes                                                                        |
| Pushcut                                                | yes             | via Apprise         | via Notify         | yes                                                                        |
| Pushover                                               | yes             | via Apprise         | via Notify         | yes                                                                        |
| Pushsafer                                              | Radarr          | via Apprise         | via Notify         | yes                                                                        |
| SendGrid                                               | yes             | via Apprise         | via Notify         | yes                                                                        |
| Signal                                                 | yes             | via Apprise         | via Notify         | yes                                                                        |
| Simplepush                                             | yes             | via Apprise         | via Notify         | yes                                                                        |
| Slack                                                  | yes             | via Apprise         | via Notify         | yes                                                                        |
| Telegram                                               | yes             | via Apprise         | via Notify         | yes                                                                        |
| Webhook                                                | yes             | no                  | no                 | yes                                                                        |
| Custom script                                          | yes             | notification script | script extensions  | no: Gonzo never runs scripts, [integrations](integrations.md) replace them |
| Windows balloons, macOS Notification Center, NotifyOSD | no              | yes                 | no                 | no: Gonzo is a headless server, web push covers phone and desktop          |
| Synology Indexer                                       | yes             | no                  | no                 | no: it indexes a Synology library, it does not notify                      |
| Trakt                                                  | yes             | no                  | no                 | no: needs an OAuth app registration                                        |
| Twitter / X                                            | yes             | no                  | no                 | no: needs an OAuth app registration                                        |

Added beyond that list because they are common targets for a download client:
Matrix, Home Assistant, Microsoft Teams, Google Chat, Mattermost and Rocket.Chat.

## Channels

Webhook and integration calls are marked with the DSCP value of the "Indexer and
integration calls" class when traffic marking is on; see
[network-qos.md](network-qos.md). Webhooks, push services and e-mail look their host up at the DNS servers set in Settings, Network (`dns_servers`) when there are any, else the system resolver.

Every channel has its own typed settings, a name, an on/off switch, the events it
receives and a **Test** button that sends a message at once. Settings marked
secret (tokens, passwords, and webhook addresses that carry a token) are stored
as secrets: sealed in backups, scrubbed from logs, the diagnostics bundle and
error texts, and shown masked in the interface. Masking is not encryption; a
secret is stored in the database and decryptable by Gonzo.

All channels send through the outbound proxy set in Settings, Network and proxy,
with a 15 second timeout and up to four attempts with growing waits. The form of
each channel is built from the schema the API serves in `types` of
`GET /api/v1/notifications/channels`.

### Chat

| Channel         | Settings                                                                                            | Provider documentation                                                                                          |
| --------------- | --------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| Discord         | Webhook URL (secret); Display name, optional                                                        | <https://discord.com/developers/docs/resources/webhook#execute-webhook>                                         |
| Google Chat     | Webhook URL (secret)                                                                                | <https://developers.google.com/workspace/chat/quickstart/webhooks>                                              |
| Matrix          | Homeserver URL; Room ID; Access token (secret)                                                      | <https://spec.matrix.org/latest/client-server-api/#put_matrixclientv3roomsroomidsendeventtypetxnid>             |
| Mattermost      | Webhook URL (secret); Channel, optional                                                             | <https://developers.mattermost.com/integrate/webhooks/incoming/>                                                |
| Microsoft Teams | Workflow webhook URL (secret)                                                                       | <https://learn.microsoft.com/en-us/microsoftteams/platform/webhooks-and-connectors/how-to/add-incoming-webhook> |
| Notifiarr       | API key (secret); Discord channel ID                                                                | <https://notifiarr.wiki/pages/integrations/passthrough/>                                                        |
| Rocket.Chat     | Webhook URL (secret); Channel, optional                                                             | <https://docs.rocket.chat/docs/integrations>                                                                    |
| Signal          | signal-cli REST API URL; Sender number; Recipients; Username, optional; Password (secret), optional | <https://bbernhard.github.io/signal-cli-rest-api/#/Messages/post_v2_send>                                       |
| Slack           | Webhook URL (secret)                                                                                | <https://api.slack.com/messaging/webhooks>                                                                      |
| Telegram        | Bot token (secret); Chat ID; Topic (thread) ID, optional; Notification sound, optional              | <https://core.telegram.org/bots/api#sendmessage>                                                                |

### Push

| Channel    | Settings                                                                                  | Provider documentation                     |
| ---------- | ----------------------------------------------------------------------------------------- | ------------------------------------------ |
| Gotify     | Server URL; Application token (secret)                                                    | <https://gotify.net/docs/pushmsg>          |
| Join       | API key (secret); Device IDs, optional                                                    | <https://joaoapps.com/join/api/>           |
| ntfy       | Server URL, Topic; Access token (secret), optional                                        | <https://docs.ntfy.sh/publish/>            |
| Prowl      | API key (secret)                                                                          | <https://www.prowlapp.com/api.php>         |
| Pushbullet | Access token (secret); Device ID, optional; Channel tag, optional                         | <https://docs.pushbullet.com/#create-push> |
| Pushcut    | API key (secret); Notification name                                                       | <https://www.pushcut.io/webapi>            |
| Pushover   | User or group key (secret); Application token (secret); Device, optional; Sound, optional | <https://pushover.net/api>                 |
| Pushsafer  | Private or alias key (secret); Device or group ID, optional                               | <https://www.pushsafer.com/en/pushapi>     |
| Simplepush | Key (secret); Event, optional                                                             | <https://simplepush.io/api>                |

### Email

| Channel      | Settings                                                                                           | Provider documentation                                                               |
| ------------ | -------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| Email (SMTP) | SMTP host, Port, Security (STARTTLS, TLS or none); Username, Password (secret), optional; From, To | -                                                                                    |
| Mailgun      | API key (secret); Domain; Region, optional; From; To                                               | <https://documentation.mailgun.com/docs/mailgun/api-reference/send/mailgun/messages> |
| SendGrid     | API key (secret); From; To                                                                         | <https://www.twilio.com/docs/sendgrid/api-reference/mail-send/mail-send>             |

### Home and media

| Channel        | Settings                                                                       | Provider documentation                                                              |
| -------------- | ------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| Home Assistant | Home Assistant URL; Long-lived access token (secret); Notify service, optional | <https://developers.home-assistant.io/docs/api/rest/#post-apiservicesdomainservice> |
| Kodi           | Kodi web server URL; Username, optional; Password (secret), optional           | <https://kodi.wiki/view/JSON-RPC_API/v12#GUI.ShowNotification>                      |

### Other

| Channel | Settings                                                                               | Provider documentation                  |
| ------- | -------------------------------------------------------------------------------------- | --------------------------------------- |
| Apprise | Apprise API URL; Tag, optional                                                         | <https://github.com/caronc/apprise-api> |
| Webhook | URL; Signing secret (secret), optional. Signed with HMAC-SHA256 in `X-Gonzo-Signature` | -                                       |

Notifications are messages for people. Library refreshes (Plex, Emby,
Jellyfin, Kodi library scans), the *arr apps, Home Assistant and custom
webhooks make an app do something and live under
[3rd-party integrations](integrations.md); the former Plex, Emby and Jellyfin
refresh channels were converted to integrations when Gonzo upgraded. Kodi's
on-screen message stays here.

## Events

A channel receives the events you tick: **Job failed**, **Job held**, **Job
completed**, **Disk below threshold**, **Server down**, **Server quota**,
**Queue finished**, **Queue paused**, **Queue resumed**, **Update available**,
**Seeding goal reached** (`seeding.goal_reached`: a torrent stopped seeding because its ratio or its seed
time goal was reached, see [Usage](usage.md); sent once for each torrent, never for a seed you stopped),
**Source down or back** (`source.down` and `source.up`: a debrid account, a remote source or a site went
down, or works again; one notification for each change of state in the list of
[sources](api.md#sources), never for each look, none for a source that is switched off. Usenet servers keep **Server
down** and the torrent network keeps the kill switch), **Torrent kill switch** (`torrent.killswitch`: the torrent network path went down and the torrents are held
back, or it is up again, see [Torrent network](torrents-network.md); one notification for each change of state, not
one for each check of the path), **Debrid premium ending** (`debrid.premium_expiring`: a debrid account's premium ends
within the warning period (7 days unless you set another, `GET`/`PUT /api/v1/notifications/debrid-expiry`)
or has ended, see [Debrid services](usage.md#debrid-services); sent once when the remaining time crosses
the period and once more when it ended, for each end date, with the account id, name, service and end date as
params and no sentence), **Backup upload failed** (a backup could not be copied to a remote
destination, see [Remote destinations](backup.md#remote-destinations); sent once
for each backup) and **Output not imported** (`job.not_imported`: a finished job's
folder is still in the complete folder after the time you set and no app picked it
up, see [Output nobody imported](usage.md#output-nobody-imported); sent once for
each job, with its name, category, size and path; web push has it on by default). **Job added** (`job.added`) exists for webhooks only. Webhooks
and web push list the same events (webhook event key `quota.low` for **Server
quota**).

### Events with a code instead of a sentence

`seeding.goal_reached`, `torrent.killswitch`, `debrid.premium_expiring`, `source.down` and `source.up` carry no text from the server. The Activity entry, the notification
log and a webhook call hold the event's `code` (the event key) and its `params`, and the web app words them in the
language you use. `seeding.goal_reached` has `name`, `reason` (`ratio` or `time`), `ratio`, `minutes` and
`uploaded_bytes`, and its target is the job. `torrent.killswitch` has `state` (`down` or `up`) and, when down, a
`reason` code (`no_interface`, `interfaces_unreadable`, `interface_down`, `interface_no_address`,
`interface_missing`, `no_proxy`, `proxy_invalid` or `proxy_unreachable`) with `interface` where it names one.
`source.down` has `kind` (`debrid`, `remote` or `http`), `id` (the id of the sources list), `name` and `reason`, the
`state_reason` code of the source (`token_refused`, `premium_expired`, `service_down`, `unreachable`); `source.up` has
the same without `reason`; the target is the source. `debrid.premium_expiring` has `account_id`, `name`, `service`, `expires_at`, `days_left` and `state` (`expiring` or
`ended`), and its target is the debrid account. A
webhook channel and a custom webhook get the same: the default body has `code` and `params` next to the other
fields, with an empty `title`, and a payload template can use `{{code}}`. Every other channel (ntfy, e-mail, Apprise,
the chat and push services, web push) needs words, so Gonzo makes an English title and detail at the moment it sends;
they are not stored. The payloads of the other events are unchanged.

**Server down** follows the server's error replies (see
[Usage](usage.md)): a lone `500` to `BODY` is retried on the same server and
is not counted as an error of the article, so it does not announce a server as
failing by itself.

### Held jobs

**Job held** (`job.held`) is sent when Gonzo, not you, holds one job and says why. A job you
paused yourself is not held. It is sent once for each hold, through every channel, webhook and web
push device that has the event on; web push has it on by default, a channel starts with it off.
The message names the job and gives the reason the job page shows; the webhook payload also has
`hold`, the kind of hold from the table below.

Holds that arrive close together are one message. The first hold opens a window of 15 seconds; every
hold in it, from any job, is sent when it ends: one hold as itself, several as a summary ("6 jobs
are held", how many for each reason, the first three names). The window does not grow with each
hold, so a message is never more than 15 seconds late, and a window keeps at most 50 jobs (more are
counted). The summary has no buttons. A device of the user role is told about its own held jobs
only, in its own message or its own summary. A hold that lifts itself (a full disk, a quota) is
announced once in 30 minutes for the same job, so a disk that fills and empties around its margin
does not send a message at every swing.

| Reason                                      | Where it comes from                                                                    | Resume on the push | Why                                                                                                                   |
| ------------------------------------------- | -------------------------------------------------------------------------------------- | ------------------ | --------------------------------------------------------------------------------------------------------------------- |
| Password needed (`encrypted`)               | An archive no password opens, with "Encrypted archives" set to pause                   | yes                | Resuming retries with the passwords known by then. With no new one the job is held again. Nothing is lost.            |
| Possible duplicate (`duplicate`)            | The duplicate setting is "pause", for you to check                                     | yes                | You asked to check by hand, and resuming downloads the job as asked.                                                  |
| Unwanted file (`unwanted`)                  | A file the unwanted extension list refuses, at intake or in the archive, set to pause  | no, Open only      | Resuming accepts a file your own list refuses. Decide with the file name in view.                                     |
| Incomplete on the servers (`health`)        | The health check on intake found too few articles, with the action set to pause        | no, Open only      | Downloading it anyway is a decision to make with the figures in view; the job page shows them.                        |
| Disk full (`disk_full`)                     | The job waits for space (`waiting_for_space`), while downloading or copying the output | no, Open only      | The job goes on by itself when there is room. A button cannot make room, and must not override the free-space margin. |
| Quota reached (`quota`)                     | A user's download allowance holds the job back (see [Users](users.md))                 | no, Open only      | Resuming would download past an allowance you set.                                                                    |
| Protocol switched off (`protocol_disabled`) | You switched the protocol of the job off in Settings                                   | not announced      | You just did it, and switching the protocol on resumes the job.                                                       |
| Protocol paused (`protocol_paused`)         | You paused the protocol of the job from the top bar or the API                         | not announced      | You just did it, and resuming the protocol resumes the job.                                                           |
| Backup copy waiting (`backup`)              | A backup copy of a duplicate waits for its original                                    | not announced      | It waits on purpose and returns to the queue by itself if the original fails.                                         |
| Any kind that is not in this table          |                                                                                        | no, Open only      | A new reason offers Resume only after it was decided here, in `HoldReasons`.                                          |

The table is `HoldReasons` in `internal/notify/held.go`, and a test fails when a hold kind of the job
store is missing from it. A job paused by a plugin at `job.added` carries no reason, so it is not a
hold. The rows come from the places that hold a job: the post-processing pipeline (a password, an
unwanted file in an archive), the checks at intake (an unwanted file in the NZB, the health check,
duplicates) and the engine (a full disk).

Resume on the push resumes that one job, and obeys ownership: an admin may resume any held job, a
user only the jobs it owns, and a viewer is offered no button. When the button is tapped, the server
looks at the hold the job has then. A job that was resumed and held again for another reason, paused
by hand, or is waiting for space is not resumed, and the notification opens the job instead.

### Quota alerts

A server with a quota raises **Server quota** once per quota period at each of
75, 90 and 100 percent of the quota. Usage that jumps past two percentages at
once sends one message for the highest and counts the lower ones as sent. Which
percentages were sent in a period is stored, so a restart does not send them
again, and the next period starts over. A block quota, which never renews, alerts
once for each percentage.

Settings, Notifications, **Quota alerts** changes the percentages (one to six
whole numbers from 1 to 100) or turns the alerts off; the percentages are kept
while they are off. The same settings are available at
`GET`/`PUT /api/v1/notifications/quota-alerts`.

A quota warning used to arrive under **Server down**. The update that added
**Server quota** subscribed every channel, webhook and web push that listened for
**Server down** to it as well, so none of them loses the warning.

### Buttons on web push notifications

A web push can carry buttons, so a phone or desktop notification can fix a job without opening
the app. What is offered depends on the event:

| Event                                | Buttons                   | What the button does                                                                                                                          |
| ------------------------------------ | ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| Job failed                           | Retry, Open               | Queues the failed job again, as **Retry** on the job does.                                                                                    |
| Job completed                        | Open, Remove from history | Removes the job's entry from the history. The output files stay: a notification never deletes output. The job is no longer listed in History. |
| Queue paused (by hand or on a timer) | Resume, Open              | Resumes downloads. A pause from a schedule rule or vacation mode is on purpose, so it has no button.                                          |
| Job held (password, duplicate)       | Resume, Open              | Resumes that one job. The other reasons and a summary of several holds have Open only, see [held jobs](#held-jobs).                           |
| Disk below threshold, Server quota   | none                      | "Resume anyway" below the free-space margin and downloading past a quota are decisions to make with the numbers in view.                      |

Open shows the job (or Downloads, for the summary of held jobs, or Activity for the other events) in the app, as tapping the notification does.

**How it is made safe.** Every button except Open carries a token. It is inside the encrypted push
payload, so only the device it was sent to can read it. A token is signed (HMAC-SHA256) with a
server secret that is stored with the settings and sealed in backups like the other secrets, and it
names

- the user who turned push on on that device (Settings, Phone and desktop app),
- that device (remove the device and its buttons stop working),
- one target, a job or the queue, and one action,
- an expiry: 24 hours after the push was made, the time a push service keeps an undelivered push,
- a random id. The id is stored when the token is used, so a token works once; the stored ids are
  dropped after the tokens expire.

The service worker posts the token to `POST /api/v1/push/actions`. The call needs no cookie or key
(the token is the credential), so it works with the app closed. The role of the user is read again
at that moment: only an admin may act, so a viewer is never offered a button, and a user who was
demoted or deleted after the push was sent is refused. Resuming one held job is also open to a user of the user role for
its own jobs. The result shows as a follow-up
notification that replaces the original. A token that expired, was used already, whose job has
moved on (a retry of a job that is no longer failed) or whose user may no longer act is refused,
and the notification then opens the job instead. A device that subscribed before buttons existed
has no user on record and gets plain notifications until push is turned on again on it.

**Who is told what.** A web push device of an admin or viewer gets every event.
The device of a user (the role that owns its downloads) gets only the events of
its own jobs, never the ones about servers, storage, other users' jobs or the
system. The channels an admin sets up (Discord, Slack, e-mail, webhooks and the
rest) and the integrations are the admin's, so they get every event of every
owner. Notification buttons are offered to admins, and to a user for resuming one of its own held jobs.

Each action and each refusal of a signed token is written to the audit log with the user, the
target, the device name and the result, and shows in Activity (Audit tab) as "Job retried
from a notification", "Job removed from the history from a notification", "Downloads resumed from
a notification" or "Notification action refused". A token with a bad signature is refused with 401
and leaves no entry, because anyone who can reach the server can send one.

**Browser support.** Buttons use notification actions, which the service worker feature-tests
(`Notification.maxActions`). Per the MDN browser compatibility data:

| Browser                         | Buttons                                                                     |
| ------------------------------- | --------------------------------------------------------------------------- |
| Chrome, Edge (desktop, Android) | yes (Chrome 48, Edge 18); at most the number the browser reports, usually 2 |
| Firefox (desktop, Android)      | from version 152                                                            |
| Safari (macOS), Safari on iOS   | no                                                                          |
| Android WebView                 | no                                                                          |

Where the browser has no actions, the notification has no buttons and a tap opens the job, as
before. The texts of the buttons and of the follow-up are in the language of the interface; the page
hands them to the service worker when it starts, when push is turned on and when the language
changes, and the worker uses English until it has them.

## Messages

Each message has a title, a body and, when the public address of Gonzo is set
(`GONZO_PUBLIC_URL`), a link to the job (or to Activity for events
without a job). Each provider gets the format it renders: embeds for Discord,
mrkdwn for Slack and Google Chat, HTML for Telegram and Matrix, Markdown for
Mattermost and Rocket.Chat, an Adaptive Card for Teams, plain text where the
service has nothing else.

## Notification log

Settings, Notifications shows the log: every event that fired (time, event,
subject, message) and each delivery attempt with the channel name and type, the
result (sent, failed, retrying, skipped) and the error. A delivery is skipped
when quiet hours hold back web push, or when a channel type does not act on the event. An event about a job shows the job's protocol badge
(`source_kind` in the API), as long as the job still exists. A failed delivery has a
**Re-send** button. The log can be filtered by event, channel and result and is
served at `GET /api/v1/notifications/log`. An event is written to the log with the next batch of database writes and is delivered, and announced to the open pages, once that write has committed, up to about 50 ms after the event. A delivery never vanishes: if a channel cannot be
read from the database when its turn comes, the delivery is tried again like any other and, after
the last attempt, shows as failed with that error (secrets removed) and a warning in the log.

The runs of integrations have their own delivery history under Settings,
3rd-party integrations.

The log keeps 30 days and at most 5000 events by default (settable under Keep
for, and with `PUT /api/v1/notifications/log/retention`) and is pruned by the
main process. It never holds a secret: addresses are stored as host and path with
token-like path segments and the query removed, and request and response
previews are scrubbed of every secret of the channel.

## Webhooks with a self-signed certificate

A webhook to a target with a self-signed certificate fails the certificate check. Switch the check off for
the **Webhooks** class in Settings, Network, Certificate checks; only the webhook's own host is then
accepted without verification, and the token in its address is redacted from the log as always. Other
channels (Discord, Slack and so on) always verify. See
[security.md](security.md#certificate-checks-for-selected-outbound-calls).
