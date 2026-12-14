// Fixtures for the Webhooks and app pane (GONZBD-139), used by mock.ts: the
// webhooks, delivery log and push devices of the SettingsWebhooks artboard.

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

const webhooks = [
  {
    id: "ha",
    name: "Home Assistant",
    url: "https://ha.lan/api/webhook/gonzbd",
    method: "POST",
    headers: {},
    events: ["job.failed", "disk.low", "queue.finished"],
    categories: [],
    payload_template: "",
    signing_secret: "********",
    enabled: true,
    last: { at: today("14:44"), status: "ok", ok: true, code: 200 },
  },
  {
    id: "discord",
    name: "Discord #downloads",
    url: "https://discord.com/api/webhooks/1234567890/abcdefghijklmnop",
    method: "POST",
    headers: {},
    events: ["job.completed", "job.failed"],
    categories: [],
    payload_template: '{"content": "{{title}}"}',
    enabled: true,
    last: { at: today("14:58"), status: "ok", ok: true, code: 204 },
  },
  {
    id: "jellyfin",
    name: "Jellyfin library scan",
    url: "https://jellyfin.lan/Library/Refresh",
    method: "POST",
    headers: { "X-Emby-Token": "{secret:jellyfin}" },
    events: ["job.completed"],
    categories: ["movies", "tv"],
    payload_template: "",
    enabled: true,
    last: { at: today("15:06"), status: "retrying", ok: false, code: 500 },
  },
];

let metrics = {
  enabled: true,
  trusted_network: false,
  grafana_url: "https://grafana.lan/d/gonzbd",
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

const initialMetrics = structuredClone(metrics);

/** Puts the metrics settings back to their fixture, per test (see resetScheduleMock). */
export function resetWebhooksMock(): void {
  metrics = structuredClone(initialMetrics);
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
    case "GET /api/v1/webhooks":
      return ok({
        webhooks,
        events: [
          "job.added",
          "job.completed",
          "job.failed",
          "disk.low",
          "server.down",
          "queue.finished",
        ],
      });
    case "POST /api/v1/webhooks":
      return ok({ ...JSON.parse(body ?? "{}"), id: "new" }, 201);
    case "GET /api/v1/webhooks/secrets":
      return ok({
        secrets: [{ name: "jellyfin", updated_at: today("09:00"), used_by: 1 }],
      });
    case "POST /api/v1/webhooks/preview":
      return ok({ payload: completedPayload });
    case "GET /api/v1/webhooks/history": // GONZBD-207
      return ok({
        deliveries: [
          {
            id: 3,
            event_id: 7,
            kind: "webhook",
            target_id: "jellyfin",
            target_name: "Jellyfin library scan",
            method: "webhook",
            at: today("15:06"),
            event: "job.completed",
            attempt: 2,
            status: "failed",
            duration_ms: 1214,
            http_method: "POST",
            target: "jellyfin.lan/Library/Refresh",
            signed: false,
            request:
              '{"event":"job.completed","title":"Cosmos.Laundromat.2160p completed"}',
            response_code: 500,
            response_body: "Internal Server Error",
            error: "the endpoint answered 500 Internal Server Error",
          },
          {
            id: 2,
            event_id: 7,
            kind: "webhook",
            target_id: "jellyfin",
            target_name: "Jellyfin library scan",
            method: "webhook",
            at: today("15:05"),
            event: "job.completed",
            attempt: 1,
            status: "retrying",
            duration_ms: 187,
            http_method: "POST",
            target: "jellyfin.lan/Library/Refresh",
            signed: false,
            request:
              '{"event":"job.completed","title":"Cosmos.Laundromat.2160p completed"}',
            response_code: 500,
            response_body: "Internal Server Error",
            error: "the endpoint answered 500 Internal Server Error",
          },
          {
            id: 1,
            event_id: 5,
            kind: "webhook",
            target_id: "ha",
            target_name: "Home Assistant",
            method: "webhook",
            at: today("12:41"),
            event: "job.failed",
            attempt: 1,
            status: "ok",
            duration_ms: 96,
            http_method: "POST",
            target: "ha.lan/api/webhook/…",
            signed: true,
            request: '{"event":"job.failed","title":"Elephants.Dream failed"}',
            response_code: 200,
          },
        ],
        event_keys: [
          "job.added",
          "job.completed",
          "job.failed",
          "disk.low",
          "server.down",
          "queue.finished",
          "test",
        ],
        webhooks: [
          {
            kind: "webhook",
            id: "jellyfin",
            name: "Jellyfin library scan",
            method: "webhook",
          },
          {
            kind: "webhook",
            id: "ha",
            name: "Home Assistant",
            method: "webhook",
          },
        ],
      });
    case "GET /api/v1/webhooks/jellyfin/deliveries":
      return ok({
        deliveries: [
          {
            id: 3,
            at: today("15:06"),
            event: "job.completed",
            attempt: 2,
            status: "retrying",
            duration_ms: 214,
            response_code: 500,
            response_body: "Internal Server Error",
          },
          {
            id: 2,
            at: today("15:05"),
            event: "job.completed",
            attempt: 1,
            status: "retrying",
            duration_ms: 187,
            response_code: 500,
            response_body: "Internal Server Error",
          },
          {
            id: 1,
            at: today("12:41"),
            event: "job.completed",
            attempt: 1,
            status: "ok",
            duration_ms: 96,
            response_code: 204,
          },
        ],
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
  if (method === "PUT" && /^\/api\/v1\/webhooks\/[^/]+$/.test(path))
    return ok({ ...JSON.parse(body ?? "{}"), id: path.split("/")[4] });
  if (method === "POST" && /^\/api\/v1\/webhooks\/[^/]+\/test$/.test(path))
    return ok({
      ok: true,
      status: "ok",
      response_code: 204,
      duration_ms: 96,
      event: "test",
    });
  return undefined;
}
