# MQTT, Home Assistant and dashboard widgets

gonzbd can publish its state to an MQTT broker, with Home Assistant discovery,
and it serves a small read-only summary for dashboards such as Homepage and
Homarr. Both are off until you set them up, and both use aggregated figures: a
state message at most once every few seconds, never one per article.

## MQTT

Settings, 3rd-party integrations, Add integration, **MQTT**.

| Field                 | Meaning                                                                                                            |
| --------------------- | ------------------------------------------------------------------------------------------------------------------ |
| Broker address        | `mqtt://host`, `mqtts://host` (TLS), or the schemes ws and wss with a path. Default ports 1883, 8883, 80 and 443.  |
| Username, Password    | Optional. The password is stored sealed (it is part of encrypted backups), masked in the API and left out of logs. |
| Client ID             | Default `gonzbd`. Must be unique on the broker.                                                                    |
| Base topic            | Default `gonzbd`. No wildcards, no leading or trailing slash.                                                      |
| Discovery messages    | Default yes. Publishes retained entity configurations in the Home Assistant MQTT discovery format.                 |
| Discovery prefix      | Default `homeassistant`.                                                                                           |
| QoS                   | 0, 1 (default) or 2, for the state, the discovery messages and the command subscriptions.                          |
| Retain state messages | Default yes: the broker keeps the last state for a new subscriber.                                                 |
| Publish every         | 5 (default), 10, 30 or 60 seconds.                                                                                 |
| TLS certificate check | Default: verify the certificate and the host name. "Do not verify" is for a test broker only.                      |
| CA certificate file   | A PEM file with the certificate of a private authority that signed the broker's certificate.                       |

gonzbd connects directly to the broker; the outbound web proxy of Settings,
Network and proxy does not carry MQTT. **Test connection** connects under a
client ID of its own, so a running connection is not pushed off the broker, and
publishes nothing. The integration's status shows whether the connection is up,
and the delivery history lists every change of the connection and every command
received. A lost connection is retried with a wait that grows from 1 second to 5
minutes.

### Topics

All topics are under the base topic (shown here as `gonzbd`).

| Topic                          | Direction | Payload                                                                                                                                                             |
| ------------------------------ | --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `gonzbd/availability`          | publish   | `online` when connected (retained). The last will sets `offline` when the connection drops; a clean stop sets it too.                                               |
| `gonzbd/state`                 | publish   | One JSON object, every interval and at once when the state switches between downloading, paused and idle: the fields of the widget summary below.                   |
| `gonzbd/command/pause`         | subscribe | `PRESS`                                                                                                                                                             |
| `gonzbd/command/resume`        | subscribe | `PRESS`                                                                                                                                                             |
| `gonzbd/command/downloads`     | subscribe | `PAUSE` or `RESUME` (the switch)                                                                                                                                    |
| `gonzbd/command/limit`         | subscribe | The speed limit in KiB/s (1 KiB is 1024 bytes), a whole number from 0 to 10485760; 0 removes the limit. The unit is the one `bandwidth_limit` has, divided by 1024. |
| `gonzbd/command/limit_percent` | subscribe | The speed limit as a share of the measured line speed, a whole number from 1 to 100; 0 removes the limit. Same as `bandwidth_percent` of `PUT /api/v1/status`.      |

A command is checked before anything changes: another payload, a decimal, a
negative number, a number out of range, a payload of more than 32 bytes or an
unknown command topic changes nothing and is listed as a failed command in the
history. Retained messages on the command topics are the broker replaying an old
command and are not run. At most 20 commands in 10 seconds are run. A command
goes through the same code as `PUT /api/v1/status`, so the activity log records
it (the source reads "mqtt"), the timer and the live views follow, and a refusal
comes back in the history in the app's words. Only run commands you trust the
broker's other clients to send: anyone who may publish on the command topics can
pause the queue and set the limit, so give the broker's access rules to match.

### Home Assistant discovery

With discovery on, gonzbd publishes one retained configuration per entity on
`<prefix>/<component>/<node>/<entity>/config`, where the node is the client ID
(characters other than letters, digits, `_` and `-` become `_`). Each carries a
unique ID, the availability topic, the device (one device "gonzbd", with the
version) and the origin. When Home Assistant announces itself on
`<prefix>/status` with `online`, gonzbd publishes them again.

| Entity                            | Kind   | Notes                                          |
| --------------------------------- | ------ | ---------------------------------------------- |
| Speed                             | sensor | MB/s                                           |
| Jobs in the queue                 | sensor |                                                |
| Left to download                  | sensor | GB                                             |
| State                             | sensor | `downloading`, `paused` or `idle`              |
| Current job                       | sensor | The name of the job downloading now            |
| Time left, Current job time left  | sensor | Seconds, shown as a duration                   |
| Free space, incomplete folder     | sensor | GB; diagnostic                                 |
| Free space, complete folder       | sensor | GB; diagnostic                                 |
| Completed today, Failed today     | sensor | Jobs finished since local midnight             |
| Downloads                         | switch | On while downloads run                         |
| Pause downloads, Resume downloads | button |                                                |
| Speed limit                       | number | KiB/s, 0 for none                              |
| Speed limit, share of the line    | number | Percent of the measured line speed, 0 for none |

### Taking entities down

A broker keeps a retained message until an empty retained one replaces it, so gonzbd
publishes empty retained messages to take down what it announced:

- When you **delete** the integration: every configuration topic, `<base>/availability` and
  `<base>/state`.
- When you **turn discovery off**: every configuration topic.
- When the **base topic** changes: the old `<base>/availability` and `<base>/state` and
  the configuration topics the new settings do not announce again.
- When the **client id** (the node id of the entities) or the **discovery prefix** changes: the
  configuration topics of the old node or prefix.
- When the **broker address** changes: all of them, on the old broker.

Switching the integration off keeps its entities (Home Assistant shows them as unavailable)
until you delete it. gonzbd only knows what it announced since it started: if you delete an
integration while gonzbd is not running, or the broker is down for good, clear the retained
messages on `<prefix>/+/<node>/+/config` yourself (or remove the device in Home Assistant).
If the broker does not answer, the clean-up is tried again every few seconds.

## Dashboard widgets

### A key for a widget

Settings, API access, API keys per app: make a key with the scope **Dashboard widget**. That
key may read `GET /api/v1/widget` and, on the SABnzbd-compatible API, the
`queue` and `history` lists and the `version`, `auth` and `translate` calls that
check a connection. It may not change anything and may not read the
configuration, the servers or any other part of the native API. Any
**Read only** key may read the widget endpoint too.

### `GET /api/v1/widget`

```sh
curl -H 'X-Api-Key: <widget key>' http://gonzbd.lan:8080/api/v1/widget
```

```json
{
  "state": "downloading",
  "paused": false,
  "speed_bytes_per_second": 38104320,
  "queue_jobs": 3,
  "bytes_left": 9123456789,
  "time_left_seconds": 239,
  "time_left": "0:03:59",
  "current_job": "Some.Release.1080p",
  "current_job_time_left_seconds": 120,
  "disk_free_incomplete_bytes": 512110190592,
  "disk_free_complete_bytes": 2199023255552,
  "completed_today": 14,
  "failed_today": 1,
  "bandwidth_limit_bytes_per_second": 0,
  "bandwidth_percent": 0,
  "at": "2026-12-15T14:02:11Z"
}
```

Every field is a plain value, so a widget can address it by name. It holds no
job id, path, address or key. `disk_free_*` is -1 when the folder cannot be
read. The same figures go out as the MQTT state.

### Homepage

Homepage's own SABnzbd widget reads `mode=queue` and shows `queue.speed`,
`queue.noofslots` and `queue.timeleft`, which gonzbd's SABnzbd-compatible API
serves (Homepage's `widget.js` for it is `{url}/api/?apikey={key}&output=json&mode={endpoint}`
with the endpoint `queue`).

```yaml
- gonzbd:
    icon: sabnzbd.png
    href: http://gonzbd.lan:8080
    widget:
      type: sabnzbd
      url: http://gonzbd.lan:8080
      key: <widget key>
```

The custom API widget shows any of the fields above:

```yaml
- gonzbd:
    href: http://gonzbd.lan:8080
    widget:
      type: customapi
      url: http://gonzbd.lan:8080/api/v1/widget
      refreshInterval: 5000
      headers:
        X-Api-Key: <widget key>
      mappings:
        - field: speed_bytes_per_second
          label: Speed
          format: bitrate
        - field: queue_jobs
          label: Queue
          format: number
        - field: time_left
          label: Time left
        - field: disk_free_complete_bytes
          label: Free
          format: bytes
```

Homepage's NZBGet widget calls NZBGet's own `/jsonrpc` with the method `status`.
gonzbd does not offer the NZBGet API, so use one of the two above.

### Homarr

Add an integration of the type SABnzbd, with the address of gonzbd and the widget
key as its API key. Homarr checks the connection with `mode=translate&value=ping`
and then reads `mode=queue` (`paused`, `kbpersec` and the slots with `status`,
`timeleft`, `nzo_id`, `index`, `filename`, `mb`, `percentage` and `cat`) and
`mode=history` (the slots with `status`, `nzo_id`, `name`, `bytes`, `completed`,
`download_time`, `postproc_time` and `category`); all of them are served.
Homarr's buttons to pause, resume and delete use write modes, which a widget key
refuses: for those, use a key with the scope **Full** instead.

## Where this was checked

- Home Assistant: the MQTT integration's discovery topic format, the `dev`, `o`
  and availability keys, and the sensor, switch, button and number configuration
  (home-assistant.io, `mqtt`, `sensor.mqtt`, `switch.mqtt`, `number.mqtt`).
- Homepage: `src/widgets/sabnzbd/widget.js` and `component.jsx`,
  `src/widgets/nzbget/widget.js`, and the custom API widget's documentation.
- Homarr: `packages/integrations/src/download-client/sabnzbd/sabnzbd-integration.ts`.
- SABnzbd: `_api_translate` in `sabnzbd/api.py`.
