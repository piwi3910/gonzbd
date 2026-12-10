import type { Page, Route } from "@playwright/test";

// Fixtures and an API mock for the browser tests. Everything under /api/ is
// answered here; an unexpected route fails loudly with 404.

export type SessionKind = "authenticated" | "signedOut" | "setup";

const job = (id: string, over: Record<string, unknown>) => ({
  id,
  name: `Example.Show.S01E0${id}.1080p.WEB-DL`,
  category: "tv",
  priority: 0,
  state: "queued",
  explanation: "",
  bytes: 4_500_000_000,
  created_at: "2026-05-01T10:00:00Z",
  updated_at: "2026-05-01T10:00:00Z",
  ...over,
});

export const queueJobs = [
  job("1", { state: "downloading" }),
  job("2", { state: "paused", priority: 1 }),
  job("3", { state: "queued" }),
  job("4", {
    state: "waiting_for_space",
    explanation: "There is not enough free disk space in the incomplete folder. Free some space and the download continues.",
  }),
];

export const failedJobs = [
  job("9", {
    state: "failed",
    name: "Another.Show.S02E05.720p",
    explanation: "Too many articles are missing on your servers, so the files cannot be repaired.",
    updated_at: "2026-05-01T09:00:00Z",
  }),
];

export const servers = [
  {
    id: "s1",
    name: "Primary provider",
    host: "news.provider.example",
    port: 563,
    tls: true,
    username: "user",
    password: "********",
    max_conns: 30,
    pipeline_depth: 4,
    priority: 0,
    role: "primary",
    enabled: true,
    retention_days: 4000,
    account: "acme",
    account_max_conns: 40,
    quota_bytes: 1_099_511_627_776,
    quota_period: "monthly",
    quota_reset_day: 1,
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-01-01T00:00:00Z",
  },
  {
    id: "s2",
    name: "Backup block",
    host: "backup.example.net",
    port: 119,
    tls: false,
    username: "",
    password: "",
    max_conns: 8,
    pipeline_depth: 1,
    priority: 5,
    role: "fallback",
    enabled: false,
    retention_days: 0,
    account: "",
    account_max_conns: 0,
    quota_bytes: 0,
    quota_period: "none",
    quota_reset_day: 0,
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-01-01T00:00:00Z",
  },
];

const stats = (id: string) => ({
  server_id: id,
  bytes: 123_456_789_012,
  articles_ok: 1_234_567,
  articles_missing: 321,
  articles_failed: 12,
  active_connections: id === "s1" ? 28 : 0,
  throughput_bytes_per_sec: id === "s1" ? 52_428_800 : 0,
  quota_used: id === "s1" ? 300_000_000_000 : 0,
  quota_bytes: id === "s1" ? 1_099_511_627_776 : 0,
  next_reset: "2026-06-01T00:00:00Z",
});

const progress = {
  JobID: "1",
  BytesDone: 1_800_000_000,
  BytesTotal: 4_500_000_000,
  DecodedBytes: 1_700_000_000,
  Speed: 41_943_040,
  ArticlesTotal: 6400,
  ArticlesOK: 2560,
  ArticlesMissing: 14,
  ArticlesFailed: 2,
  ETA: 64_000_000_000,
  Waiting: false,
  Paused: false,
};

export interface Recorded {
  method: string;
  path: string;
  search: string;
  body: string | null;
}

const json = (route: Route, body: unknown, status = 200) =>
  route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

/** Installs the API mock. Returns the list of state-changing requests seen. */
export async function mockApi(page: Page, kind: SessionKind = "authenticated"): Promise<Recorded[]> {
  const writes: Recorded[] = [];
  await page.route("**/api/**", async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    const path = url.pathname;
    const method = req.method();
    if (method !== "GET") {
      writes.push({ method, path, search: url.search, body: req.postData() });
    }
    switch (`${method} ${path}`) {
      case "GET /api/v1/auth/session":
        return json(route, {
          authenticated: kind === "authenticated",
          setupRequired: kind === "setup",
          username: kind === "authenticated" ? "admin" : "",
          csrfToken: kind === "authenticated" ? "csrf-token" : "",
        });
      case "GET /api/v1/queue":
        return json(route, { total: queueJobs.length, limit: 50, offset: 0, jobs: queueJobs });
      case "GET /api/v1/history":
        return json(route, { total: failedJobs.length, limit: 10, offset: 0, jobs: failedJobs });
      case "GET /api/v1/status":
        return json(route, { downloads_paused: false, postprocessing_paused: false, bandwidth_limit: 52_428_800 });
      case "GET /api/v1/servers":
        return json(route, servers);
      case "POST /api/v1/servers":
        return json(route, { ...servers[1], id: "s3" }, 201);
      case "POST /api/v1/servers/test":
        return json(route, { ok: true, stage: "ok", message: "Connected to news.provider.example on port 563 and signed in" });
      case "GET /api/v1/jobs/9":
        return json(route, {
          job: failedJobs[0],
          transitions: [
            { from: "downloading", to: "repairing", at: "2026-05-01T08:50:00Z" },
            { from: "repairing", to: "failed", explanation: "par2: not enough recovery blocks", at: "2026-05-01T09:00:00Z" },
          ],
        });
      case "GET /api/v1/events":
        // A finite body: the stream "ends" right after, so the UI shows its reconnect state.
        // retry keeps the browser's own reconnect out of the way.
        return route.fulfill({
          status: 200,
          contentType: "text/event-stream",
          body:
            "retry: 600000\n\nevent: hello\ndata: {\"seq\":0,\"gap\":false}\n\n" +
            `id: 1\nevent: batch\ndata: ${JSON.stringify({ seq: 1, items: [{ topic: "job", key: "1", data: progress }] })}\n\n`,
        });
    }
    if (method === "POST" && /^\/api\/v1\/servers\/[^/]+\/test$/.test(path)) {
      return json(route, { ok: true, stage: "ok", message: "Connected to news.provider.example on port 563 and signed in" });
    }
    if (method === "GET" && /^\/api\/v1\/servers\/[^/]+\/stats$/.test(path)) {
      return json(route, stats(path.split("/")[4]!));
    }
    if (method === "POST" && /^\/api\/v1\/jobs\/[^/]+\/(pause|resume|cancel)$/.test(path)) {
      return json(route, queueJobs[0]);
    }
    if (method === "PATCH" && /^\/api\/v1\/jobs\/[^/]+$/.test(path)) return json(route, queueJobs[0]);
    if (method === "PUT" && path === "/api/v1/status") {
      return json(route, { downloads_paused: true, postprocessing_paused: false, bandwidth_limit: 52_428_800 });
    }
    return json(route, { error: `unmocked ${method} ${path}` }, 404);
  });
  return writes;
}
