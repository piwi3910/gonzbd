// Fixtures for the 3rd-party integrations (GONZBD-211) and the app pane
// (GONZBD-139), used by mock.ts: the integrations, their schema, the run history
// and push devices.

interface Reply {
  body: unknown;
  status: number;
}

const ok = (body: unknown, status = 200): Reply => ({ body, status });

const today = (hm: string): string => {
  const [h, m] = hm.split(":").map(Number) as [number, number];
  const d = new Date();
  d.setHours(h, m, 0, 0);
  return d.toISOString();
};

const url = (label: string, placeholder: string) => ({
  name: "url",
  label,
  type: "url",
  required: true,
  placeholder,
});
const secret = (name: string, label: string, required = true) => ({
  name,
  label,
  type: "secret",
  secret: true,
  required,
});
const pathFields = [
  {
    name: "path_from",
    label: "gonzbd's path",
    type: "path",
    placeholder: "/downloads/complete",
    help: "Only when the app sees the download folder under another path: the start of the path as gonzbd knows it.",
  },
  {
    name: "path_to",
    label: "The app's path",
    type: "text",
    placeholder: "/data/complete",
  },
];
const arr = (
  kind: string,
  label: string,
  summary: string,
  api: string,
  cmd: string,
) => ({
  kind,
  label,
  group: "*arr apps",
  summary,
  docs: `https://${kind}.example/docs/api/`,
  status_call: `GET ${api}/system/status`,
  fields: [
    url(`${label} address`, `http://${kind}.local`),
    secret("api_key", "API key"),
    ...pathFields,
  ],
  actions: [
    {
      key: "rescan",
      label: "Scan the finished download",
      help: `Hands the finished job's folder to ${label} to import.`,
      triggers: ["job.completed"],
      call: `POST ${api}/command {name: ${cmd}, path}`,
    },
    {
      key: "refresh",
      label: "Refresh monitored downloads",
      help: `Makes ${label} ask gonzbd about its downloads now.`,
      triggers: ["job.completed", "job.failed", "queue.finished"],
      call: `POST ${api}/command {name: RefreshMonitoredDownloads}`,
    },
  ],
});
const media = (kind: string, label: string, prefix: string) => ({
  kind,
  label,
  group: "Media servers",
  summary: `Adds new files to the ${label} library`,
  status_call: `GET /${prefix}System/Info`,
  fields: [
    url(`${label} address`, `http://${kind}.local:8096`),
    secret("api_key", "API key"),
    ...pathFields,
  ],
  actions: [
    {
      key: "updated",
      label: "Add the new files",
      triggers: ["job.completed"],
      call: `POST /${prefix}Library/Media/Updated {Updates: [{Path, UpdateType: Created}]}`,
    },
    {
      key: "refresh",
      label: "Scan every library",
      triggers: ["job.completed"],
      call: `POST /${prefix}Library/Refresh`,
    },
  ],
});
const allTriggers = [
  "job.added",
  "job.completed",
  "job.failed",
  "queue.finished",
  "disk.low",
  "server.down",
];
const apps = [
  media("emby", "Emby", "emby/"),
  media("jellyfin", "Jellyfin", ""),
  {
    kind: "kodi",
    label: "Kodi",
    group: "Media servers",
    summary: "Updates the Kodi video library",
    status_call: "POST /jsonrpc JSONRPC.Ping",
    fields: [
      url("Kodi web server address", "http://kodi.local:8080"),
      { name: "username", label: "Username", type: "text" },
      secret("password", "Password", false),
      ...pathFields,
    ],
    actions: [
      {
        key: "scan",
        label: "Update the video library",
        triggers: ["job.completed"],
        call: "POST /jsonrpc VideoLibrary.Scan {directory, showdialogs: false}",
      },
    ],
  },
  {
    kind: "plex",
    label: "Plex",
    group: "Media servers",
    summary: "Scans the Plex library for new files",
    status_call: "GET /library/sections",
    fields: [
      url("Plex address", "http://plex.local:32400"),
      secret("token", "Plex token"),
      { name: "section", label: "Library section ID", type: "text" },
      ...pathFields,
    ],
    actions: [
      {
        key: "refresh",
        label: "Scan the library",
        triggers: ["job.completed"],
        call: "GET /library/sections/{section|all}/refresh[?path=]",
      },
    ],
  },
  arr(
    "lidarr",
    "Lidarr",
    "Imports finished downloads of music",
    "/api/v1",
    "DownloadedAlbumsScan",
  ),
  arr(
    "radarr",
    "Radarr",
    "Imports finished downloads of movies",
    "/api/v3",
    "DownloadedMoviesScan",
  ),
  arr(
    "readarr",
    "Readarr",
    "Imports finished downloads of books",
    "/api/v1",
    "DownloadedBooksScan",
  ),
  arr(
    "sonarr",
    "Sonarr",
    "Imports finished downloads of shows",
    "/api/v3",
    "DownloadedEpisodesScan",
  ),
  {
    kind: "homeassistant",
    label: "Home Assistant",
    group: "Home automation",
    summary: "Triggers an automation with the job's details",
    status_call: "GET /api/ (with a token)",
    fields: [
      url("Home Assistant address", "http://homeassistant.local:8123"),
      secret("webhook_id", "Webhook ID", false),
      secret("token", "Long-lived access token", false),
    ],
    actions: [
      {
        key: "webhook",
        label: "Trigger a webhook",
        triggers: allTriggers,
        needs: ["webhook_id"],
        call: "POST /api/webhook/{webhook_id}",
      },
      {
        key: "event",
        label: "Fire an event",
        triggers: allTriggers,
        needs: ["token"],
        call: "POST /api/events/gonzbd_{trigger}",
      },
    ],
  },
  {
    kind: "mqtt",
    label: "MQTT",
    group: "Home automation",
    summary:
      "Publishes the state to an MQTT broker, with Home Assistant discovery, and takes pause, resume and speed limit commands",
    fields: [
      {
        name: "url",
        label: "Broker address",
        type: "broker",
        required: true,
        placeholder: "mqtt://broker.local:1883",
        help: "The scheme is mqtt, mqtts (TLS), ws or wss. The port defaults to 1883 for mqtt, 8883 for mqtts, 80 for ws and 443 for wss.",
      },
      { name: "username", label: "Username", type: "text" },
      secret("password", "Password", false),
      {
        name: "client_id",
        label: "Client ID",
        type: "text",
        default: "gonzbd",
      },
      {
        name: "base_topic",
        label: "Base topic",
        type: "text",
        default: "gonzbd",
      },
      {
        name: "discovery",
        label: "Discovery messages",
        type: "select",
        default: "yes",
        options: [
          { value: "yes", label: "Yes" },
          { value: "no", label: "No" },
        ],
      },
      {
        name: "discovery_prefix",
        label: "Discovery prefix",
        type: "text",
        default: "homeassistant",
      },
      {
        name: "qos",
        label: "QoS",
        type: "select",
        default: "1",
        options: [
          { value: "0", label: "0, at most once" },
          { value: "1", label: "1, at least once" },
          { value: "2", label: "2, exactly once" },
        ],
      },
      {
        name: "retain",
        label: "Retain state messages",
        type: "select",
        default: "yes",
        options: [
          { value: "yes", label: "Yes" },
          { value: "no", label: "No" },
        ],
      },
      {
        name: "interval",
        label: "Publish every",
        type: "select",
        default: "5",
        options: [
          { value: "5", label: "5 seconds" },
          { value: "10", label: "10 seconds" },
          { value: "30", label: "30 seconds" },
          { value: "60", label: "60 seconds" },
        ],
      },
      {
        name: "tls_verify",
        label: "TLS certificate check",
        type: "select",
        default: "verify",
        options: [
          {
            value: "verify",
            label: "Verify the certificate and the host name",
          },
          { value: "insecure", label: "Do not verify (not recommended)" },
        ],
      },
      { name: "tls_ca_file", label: "CA certificate file", type: "path" },
    ],
    actions: [],
  },
  {
    kind: "prowlarr", // GONZBD-245
    label: "Prowlarr",
    group: "Indexers",
    summary:
      "Keeps gonzbd's indexers in step with Prowlarr's, or searches through Prowlarr",
    status_call: "GET /api/v1/system/status, GET /api/v1/indexer",
    fields: [
      url("Prowlarr address", "http://prowlarr:9696"),
      secret("api_key", "API key"),
      {
        name: "mode",
        label: "Mode",
        type: "select",
        default: "sync",
        options: [
          { value: "sync", label: "Sync indexers" },
          { value: "search", label: "Search through Prowlarr" },
        ],
      },
      {
        name: "sync_every",
        label: "Sync every",
        type: "select",
        default: "60",
        options: [
          { value: "15", label: "15 minutes" },
          { value: "30", label: "30 minutes" },
          { value: "60", label: "1 hour" },
          { value: "360", label: "6 hours" },
          { value: "1440", label: "24 hours" },
        ],
      },
    ],
    actions: [],
  },
  {
    kind: "custom",
    label: "Custom webhook",
    group: "Custom",
    summary: "Calls any URL: Node-RED, n8n, Zapier, your own service",
    fields: [],
    actions: [
      {
        key: "request",
        label: "Send the request",
        triggers: allTriggers,
        call: "the URL, method, headers and body you set",
      },
    ],
  },
];

const triggerList = [
  { key: "job.added", label: "Job added" },
  { key: "job.completed", label: "Job completed" },
  { key: "job.failed", label: "Job failed" },
  { key: "queue.finished", label: "Queue finished" },
  { key: "disk.low", label: "Disk low" },
  { key: "server.down", label: "Server down" },
  { key: "quota.low", label: "Server quota" },
  { key: "update.available", label: "Update available" },
];

const integrations = [
  {
    id: "sonarr",
    kind: "sonarr",
    name: "Sonarr shows",
    enabled: true,
    fields: {
      url: "http://sonarr.lan:8989",
      api_key: "********",
      path_from: "/downloads/complete",
      path_to: "/data/complete",
    },
    categories: ["tv"],
    rules: [
      { trigger: "job.completed", action: "rescan" },
      { trigger: "job.failed", action: "refresh" },
    ],
    last: { at: today("14:44"), status: "ok", ok: true, code: 201 },
  },
  {
    id: "jellyfin",
    kind: "jellyfin",
    name: "Jellyfin library scan",
    enabled: true,
    fields: { url: "https://jellyfin.lan", api_key: "********" },
    categories: ["movies", "tv"],
    rules: [{ trigger: "job.completed", action: "updated" }],
    last: { at: today("15:06"), status: "retrying", ok: false, code: 500 },
  },
  {
    id: "ha",
    kind: "homeassistant",
    name: "Home Assistant",
    enabled: true,
    fields: { url: "https://ha.lan", webhook_id: "********" },
    categories: [],
    rules: [
      { trigger: "job.failed", action: "webhook" },
      { trigger: "queue.finished", action: "webhook" },
    ],
    last: { at: today("12:41"), status: "ok", ok: true, code: 200 },
  },
  {
    id: "mqtt",
    kind: "mqtt",
    name: "Home broker",
    enabled: true,
    fields: {
      url: "mqtt://broker.lan:1883",
      username: "gonzbd",
      password: "********",
      base_topic: "gonzbd",
      discovery: "yes",
    },
    categories: [],
    rules: [],
    last: { at: today("15:10"), status: "ok", ok: true },
  },
  {
    id: "prowlarr",
    kind: "prowlarr",
    name: "Prowlarr",
    enabled: true,
    fields: {
      url: "http://prowlarr:9696",
      api_key: "********",
      mode: "sync",
      sync_every: "60",
    },
    categories: [],
    rules: [],
    last: { at: today("15:00"), status: "ok", ok: true },
  },
  {
    id: "discord",
    kind: "custom",
    name: "Discord #downloads",
    enabled: true,
    fields: {},
    custom: {
      url: "https://discord.com/api/webhooks/1234567890/abcdefghijklmnop",
      method: "POST",
      headers: { "X-Token": "{secret:jellyfin}" },
      payload_template: '{"content": "{{title}}"}',
      signing_secret: "********",
    },
    categories: [],
    rules: [
      { trigger: "job.completed", action: "request" },
      { trigger: "job.failed", action: "request" },
    ],
    last: { at: today("14:58"), status: "ok", ok: true, code: 204 },
  },
];

const runs = [
  {
    id: 5,
    integration_id: "mqtt",
    integration_name: "Home broker",
    kind: "mqtt",
    trigger: "command",
    action: "limit",
    at: today("15:12"),
    attempt: 1,
    status: "failed",
    duration_ms: 0,
    target: "broker.lan:1883",
    request: "abc",
    error: "the speed limit must be a whole number of KiB/s from 0 to 10485760",
  },
  {
    id: 4,
    integration_id: "mqtt",
    integration_name: "Home broker",
    kind: "mqtt",
    trigger: "connection",
    action: "connected",
    at: today("15:10"),
    attempt: 1,
    status: "ok",
    duration_ms: 0,
    target: "broker.lan:1883",
  },
  {
    id: 3,
    integration_id: "jellyfin",
    integration_name: "Jellyfin library scan",
    kind: "jellyfin",
    trigger: "job.completed",
    action: "updated",
    at: today("15:06"),
    attempt: 2,
    status: "failed",
    duration_ms: 1214,
    http_method: "POST",
    target: "jellyfin.lan/Library/Media/Updated",
    request:
      '{"Updates":[{"Path":"/downloads/complete/movies/Cosmos.Laundromat.2160p","UpdateType":"Created"}]}',
    response_code: 500,
    response_body: "Internal Server Error",
    error: "the app answered 500 Internal Server Error",
    job_name: "Cosmos.Laundromat.2160p",
  },
  {
    id: 2,
    integration_id: "jellyfin",
    integration_name: "Jellyfin library scan",
    kind: "jellyfin",
    trigger: "job.completed",
    action: "updated",
    at: today("15:05"),
    attempt: 1,
    status: "retrying",
    duration_ms: 187,
    http_method: "POST",
    target: "jellyfin.lan/Library/Media/Updated",
    response_code: 500,
    response_body: "Internal Server Error",
    error: "the app answered 500 Internal Server Error",
    job_name: "Cosmos.Laundromat.2160p",
  },
  {
    id: 1,
    integration_id: "sonarr",
    integration_name: "Sonarr shows",
    kind: "sonarr",
    trigger: "job.completed",
    action: "rescan",
    at: today("14:44"),
    attempt: 1,
    status: "ok",
    duration_ms: 96,
    http_method: "POST",
    target: "sonarr.lan/api/v3/command",
    request:
      '{"name":"DownloadedEpisodesScan","path":"/data/complete/tv/Show.S01E01"}',
    response_code: 201,
    job_name: "Show.S01E01",
  },
];

let metrics = {
  enabled: true,
  trusted_network: false,
  grafana_url: "https://grafana.lan/d/gonzbd",
};

// GONZBD-209: the MCP server switch, off until an admin turns it on.
let mcp = {
  enabled: false,
  path: "/mcp",
  protocol_versions: ["2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26"],
  tools: [
    "get_server_status",
    "list_queue",
    "list_history",
    "get_job",
    "explain_job",
  ],
};

const completedPayload = JSON.stringify({
  event: "job.completed",
  at: "2026-12-12T14:58:02Z",
  level: "success",
  source: "job",
  title: "Cosmos.Laundromat.2160p completed",
  detail: "movies · 24.1 GB",
  job: {
    id: "job_01JF8QK7W3H2",
    name: "Cosmos.Laundromat.2160p",
    category: "movies",
    state: "completed",
    bytes: 25877823488,
    output_path: "/downloads/complete/movies/Cosmos.Laundromat.2160p",
    took_seconds: 662,
    repaired: false,
  },
});

/** The last sync of the Prowlarr integration (GET /api/v1/integrations/{id}/sync). */
const prowlarrSync = {
  mode: "sync",
  at: today("15:00"),
  ok: true,
  last_ok_at: today("15:00"),
  added: 2,
  updated: 1,
  disabled: 1,
  unchanged: 4,
  skipped_manual: 0,
};

// GONZBD-231: the qBittorrent-compatible API, on by default.
const initialQbit = {
  enabled: true,
  username: "",
  password_set: false,
  path: "",
  version: "v5.1.0",
  webapi_version: "2.11.4",
};
let qbit = { ...initialQbit };

const initialMetrics = structuredClone(metrics);

/** Puts the metrics settings back to their fixture, per test (see resetScheduleMock). */
export function resetWebhooksMock(): void {
  metrics = structuredClone(initialMetrics);
  mcp = { ...mcp, enabled: false };
  qbit = { ...initialQbit };
}

export function webhooksRoute(
  method: string,
  path: string,
  body: string | null,
): Reply | undefined {
  switch (`${method} ${path}`) {
    case "GET /api/v1/settings/metrics": // GONZBD-150
      return ok(metrics);
    case "PUT /api/v1/settings/metrics":
      metrics = { ...metrics, ...JSON.parse(body ?? "{}") };
      return ok(metrics);
    case "GET /api/v1/settings/mcp": // GONZBD-209
      return ok(mcp);
    case "PUT /api/v1/settings/mcp":
      mcp = { ...mcp, ...JSON.parse(body ?? "{}") };
      return ok(mcp);
    case "GET /api/v1/settings/qbittorrent": // GONZBD-231
      return ok(qbit);
    case "PUT /api/v1/settings/qbittorrent": {
      const b = JSON.parse(body ?? "{}");
      qbit = {
        ...qbit,
        ...(b.enabled !== undefined && { enabled: b.enabled }),
        ...(b.username !== undefined && { username: b.username }),
        ...(b.password !== undefined && { password_set: b.password !== "" }),
      };
      return ok(qbit);
    }
    case "GET /api/v1/integrations": // GONZBD-211
      return ok({ integrations, apps, triggers: triggerList });
    case "POST /api/v1/integrations":
      return ok({ ...JSON.parse(body ?? "{}"), id: "new" }, 201);
    case "POST /api/v1/integrations/test":
      return ok({
        ok: true,
        read: true,
        info: "Sonarr 4.0.9",
        run: { ...runs[2], trigger: "test", action: "status" },
      });
    case "GET /api/v1/integrations/prowlarr/sync": // GONZBD-245
      return ok(prowlarrSync);
    case "POST /api/v1/integrations/prowlarr/sync":
      return ok({
        ...prowlarrSync,
        added: 1,
        result: { added: 1, updated: 0, disabled: 0, unchanged: 6 },
      });
    case "GET /api/v1/integrations/secrets":
      return ok({
        secrets: [{ name: "jellyfin", updated_at: today("09:00"), used_by: 1 }],
      });
    case "POST /api/v1/integrations/preview":
      return ok({ payload: completedPayload });
    case "GET /api/v1/integrations/runs":
      return ok({
        runs,
        integrations: integrations.map((i) => ({
          id: i.id,
          name: i.name,
          kind: i.kind,
        })),
      });
    case "GET /api/v1/push/subscriptions":
      return ok({
        subscriptions: [
          {
            id: "a1b2c3d4e5f60718",
            device: "iPhone",
            endpoint_host: "web.push.apple.com",
            created_at: today("08:00"),
            last_at: today("14:58"),
            last_ok: true,
          },
          {
            id: "1819a0b1c2d3e4f5",
            device: "MacBook",
            endpoint_host: "fcm.googleapis.com",
            created_at: today("08:05"),
            last_at: today("14:58"),
            last_ok: true,
          },
        ],
      });
    case "GET /api/v1/push/settings":
    case "PUT /api/v1/push/settings":
      return ok({
        enabled: true,
        quiet_start: "23:00",
        quiet_end: "07:00",
        tz: "UTC",
        events: ["job.failed", "job.completed"],
        all_events: [
          "job.failed",
          "job.completed",
          "disk.low",
          "server.down",
          "queue.finished",
        ],
      });
    case "POST /api/v1/push/test":
      return ok({ sent: 2, failed: 0 });
  }
  if (method === "PUT" && /^\/api\/v1\/integrations\/[^/]+$/.test(path))
    return ok({ ...JSON.parse(body ?? "{}"), id: path.split("/")[4] });
  if (method === "POST" && /^\/api\/v1\/integrations\/[^/]+\/test$/.test(path))
    return ok({
      ok: true,
      read: true,
      info: "Connected",
      run: { ...runs[2], trigger: "test", action: "status" },
    });
  if (
    method === "POST" &&
    /^\/api\/v1\/integrations\/runs\/\d+\/rerun$/.test(path)
  )
    return ok({ ok: true }, 202);
  return undefined;
}
