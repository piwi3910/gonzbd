# Notifications

gonzbd tells you about what happens to your downloads through channels you set
up in Settings, Notifications. This page lists every kind of channel, its
settings and the provider's own documentation, then how events, delivery and
the notification log work.

## What the other tools support

The channel list was drawn from the notification connections of the tools gonzbd
replaces or sits beside (sources: the Sonarr and Radarr `Notifications` folders
in their repositories, the SABnzbd 5.1 notifications page, the NZBGet extension
index).

| Provider                                               | Sonarr / Radarr | SABnzbd             | NZBGet             | gonzbd                                                                      |
| ------------------------------------------------------ | --------------- | ------------------- | ------------------ | --------------------------------------------------------------------------- |
| Apprise (many services)                                | yes             | yes                 | Notify extension   | yes                                                                         |
| Discord                                                | yes             | via Apprise         | via Notify         | yes                                                                         |
| Email (SMTP)                                           | yes             | yes                 | EMail extension    | yes                                                                         |
| Emby / Jellyfin library refresh                        | yes             | no                  | NotifyEmbyJellyfin | no: an [integration](integrations.md), it makes the app do something        |
| Gotify                                                 | yes             | via Apprise         | via Notify         | yes                                                                         |
| Join                                                   | yes             | via Apprise         | via Notify         | yes                                                                         |
| Kodi (XBMC)                                            | yes             | no                  | no                 | yes                                                                         |
| Mailgun                                                | yes             | via Apprise         | via Notify         | yes                                                                         |
| Notifiarr                                              | yes             | no                  | no                 | yes                                                                         |
| ntfy                                                   | yes             | via Apprise         | via Notify         | yes                                                                         |
| Plex library refresh                                   | yes             | no                  | NotifyPlex         | no: an [integration](integrations.md), it makes the app do something        |
| Prowl                                                  | yes             | via Apprise         | via Notify         | yes                                                                         |
| Pushbullet                                             | yes             | via Apprise         | via Notify         | yes                                                                         |
| Pushcut                                                | yes             | via Apprise         | via Notify         | yes                                                                         |
| Pushover                                               | yes             | via Apprise         | via Notify         | yes                                                                         |
| Pushsafer                                              | Radarr          | via Apprise         | via Notify         | yes                                                                         |
| SendGrid                                               | yes             | via Apprise         | via Notify         | yes                                                                         |
| Signal                                                 | yes             | via Apprise         | via Notify         | yes                                                                         |
| Simplepush                                             | yes             | via Apprise         | via Notify         | yes                                                                         |
| Slack                                                  | yes             | via Apprise         | via Notify         | yes                                                                         |
| Telegram                                               | yes             | via Apprise         | via Notify         | yes                                                                         |
| Webhook                                                | yes             | no                  | no                 | yes                                                                         |
| Custom script                                          | yes             | notification script | script extensions  | no: gonzbd never runs scripts, [integrations](integrations.md) replace them |
| Windows balloons, macOS Notification Center, NotifyOSD | no              | yes                 | no                 | no: gonzbd is a headless server, web push covers phone and desktop          |
| Synology Indexer                                       | yes             | no                  | no                 | no: it indexes a Synology library, it does not notify                       |
| Trakt                                                  | yes             | no                  | no                 | no: needs an OAuth app registration                                         |
| Twitter / X                                            | yes             | no                  | no                 | no: needs an OAuth app registration                                         |

Added beyond that list because they are common targets for a download client:
Matrix, Home Assistant, Microsoft Teams, Google Chat, Mattermost and Rocket.Chat.

## Channels

Every channel has its own typed settings, a name, an on/off switch, the events it
receives and a **Test** button that sends a message at once. Settings marked
secret (tokens, passwords, and webhook addresses that carry a token) are stored
as secrets: sealed in backups, scrubbed from logs, the diagnostics bundle and
error texts, and shown masked in the interface. Masking is not encryption; a
secret is stored in the database and decryptable by gonzbd.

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
| Notifiarr       | API key (secret); Discord channel ID                                                                | <https://notifiarr.wiki/en/Website/Integrations/Passthrough>                                                    |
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

| Channel              | Settings                                                                       | Provider documentation                                                              |
| -------------------- | ------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| Home Assistant       | Home Assistant URL; Long-lived access token (secret); Notify service, optional | <https://developers.home-assistant.io/docs/api/rest/#post-apiservicesdomainservice> |
| Kodi                 | Kodi web server URL; Username, optional; Password (secret), optional           | <https://kodi.wiki/view/JSON-RPC_API/v12#GUI.ShowNotification>                      |
| Plex library refresh | yes                                                                            | no                                                                                  | NotifyPlex | no: an [integration](integrations.md), it makes the app do something |

### Other

| Channel | Settings                                                                                | Provider documentation                  |
| ------- | --------------------------------------------------------------------------------------- | --------------------------------------- |
| Apprise | Apprise API URL; Tag, optional                                                          | <https://github.com/caronc/apprise-api> |
| Webhook | URL; Signing secret (secret), optional. Signed with HMAC-SHA256 in `X-Gonzbd-Signature` | -                                       |

Notifications are messages for people. Library refreshes (Plex, Emby,
Jellyfin, Kodi library scans), the *arr apps, Home Assistant and custom
webhooks make an app do something and live under
[3rd-party integrations](integrations.md); the former Plex, Emby and Jellyfin
refresh channels were converted to integrations when gonzbd upgraded. Kodi's
on-screen message stays here.

## Events

A channel receives the events you tick: **Job added**, **Job failed**, **Job
completed**, **Disk below threshold**, **Server down**, **Server quota**,
**Queue finished**, **Update available**, **Backup upload failed** (a backup could
not be copied to a remote destination, see
[Remote destinations](backup.md#remote-destinations); sent once for each backup) and
**Download allowance reached** (event key `quota.held`: a user's allowance holds jobs, see
[Users](users.md); sent once for each user and quota period, about the first job held, so a
user's own devices hear about their own jobs only). Webhooks and web push list the same
events (webhook event key `quota.low` for **Server quota**).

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
| Disk below threshold, Server quota   | none                      | "Resume anyway" below the free-space margin and downloading past a quota are decisions to make with the numbers in view.                      |

Open shows the job (or the activity log, for the queue) in the app, as tapping the notification does. A job held for a
missing archive password has no push event, so it has no button.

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
demoted or deleted after the push was sent is refused. The result shows as a follow-up
notification that replaces the original. A token that expired, was used already, whose job has
moved on (a retry of a job that is no longer failed) or whose user may no longer act is refused,
and the notification then opens the job instead. A device that subscribed before buttons existed
has no user on record and gets plain notifications until push is turned on again on it.

**Who is told what.** A web push device of an admin or viewer gets every event.
The device of a user (the role that owns its downloads) gets only the events of
its own jobs, never the ones about servers, storage, other users' jobs or the
system. The channels an admin sets up (Discord, Slack, e-mail, webhooks and the
rest) and the integrations are the admin's, so they get every event of every
owner. Notification buttons are offered to admins only.

Each action and each refusal of a signed token is written to the audit log with the user, the
target, the device name and the result, and shows in the activity log (Audit tab) as "Job retried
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

Each message has a title, a body and, when the public address of gonzbd is set
(`GONZBD_PUBLIC_URL`), a link to the job (or to the activity log for events
without a job). Each provider gets the format it renders: embeds for Discord,
mrkdwn for Slack and Google Chat, HTML for Telegram and Matrix, Markdown for
Mattermost and Rocket.Chat, an Adaptive Card for Teams, plain text where the
service has nothing else.

## Notification log

Settings, Notifications shows the log: every event that fired (time, event,
subject, message) and each delivery attempt with the channel name and type, the
result (sent, failed, retrying, skipped) and the error. A delivery is skipped
when quiet hours hold back web push, or when a channel type does not act on the event. A failed delivery has a
**Re-send** button. The log can be filtered by event, channel and result and is
served at `GET /api/v1/notifications/log`.

The runs of integrations have their own delivery history under Settings,
3rd-party integrations.

The log keeps 30 days and at most 5000 events by default (settable under Keep
for, and with `PUT /api/v1/notifications/log/retention`) and is pruned by the
main process. It never holds a secret: addresses are stored as host and path with
token-like path segments and the query removed, and request and response
previews are scrubbed of every secret of the channel.
