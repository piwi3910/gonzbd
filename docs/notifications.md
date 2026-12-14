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
**Queue finished**, **Update available** and **Backup upload failed** (a backup could
not be copied to a remote destination, see
[Remote destinations](backup.md#remote-destinations); sent once for each backup). Webhooks and web push list the same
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
