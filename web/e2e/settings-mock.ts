// Fixtures for the Settings view's endpoints, used by mock.ts.

const importPreview = {
  token: "preview-token",
  servers: [
    {
      key: "servers/a",
      name: "Eweka",
      host: "news.eweka.nl",
      port: 563,
      tls: true,
      username: "me",
      password: "********",
      importable: true,
      duplicate: false,
      selected: true,
    },
    {
      key: "servers/b",
      name: "Broken",
      host: "",
      port: 119,
      tls: false,
      username: "",
      password: "",
      importable: false,
      problem: "the server has no host name",
      duplicate: false,
      selected: false,
    },
  ],
  categories: [{ name: "tv", dir: "tv", exists: true, selected: true }],
  api_keys: [
    {
      scope: "main",
      value: "************1234",
      present: true,
      conflict: true,
      selected: false,
    },
  ],
  paths: [
    {
      setting: "complete_dir",
      value: "/mnt/old",
      target: "complete folder",
      current: "/downloads/complete",
      conflict: true,
    },
  ],
  bandwidth: {
    raw: "80%",
    percent: 80,
    bytes_per_second: 10485760,
    current: 0,
    conflict: false,
    selected: true,
  },
  items: [
    {
      area: "server",
      name: "Eweka",
      setting: "host",
      status: "supported",
      value: "news.eweka.nl",
    },
    {
      area: "script",
      setting: "script_dir",
      status: "unsupported",
      reason: "scripts are never run",
    },
    {
      area: "category",
      name: "tv",
      setting: "dir",
      status: "changed",
      target: "relative to the complete folder",
    },
  ],
  conflicts: [
    {
      kind: "api_key",
      subject: "main API key",
      detail: "differs from the key in use",
    },
  ],
  warnings: ["Passwords are masked here but are imported in full."],
  counts: { supported: 5, unsupported: 1, changed: 1 },
};

const importResult = {
  import_id: "imp-1",
  servers: [{ name: "Eweka", action: "created" }],
  categories: [{ name: "tv", action: "updated" }],
  api_keys: [
    { name: "main", action: "skipped", reason: "kept the key in use" },
  ],
  server_checks: [
    {
      name: "Eweka",
      host: "news.eweka.nl",
      port: 563,
      ok: true,
      message: "Connected and signed in",
    },
  ],
  path_checks: [
    {
      role: "complete",
      path: "/downloads/complete",
      ok: true,
      message: "writable",
    },
  ],
  rollback_available: true,
  warnings: [],
};

const schedule = {
  timezone: "Europe/Brussels",
  rules: [
    {
      id: "r1",
      days: ["mon", "tue", "wed", "thu", "fri"],
      time: "23:00",
      action: "pause",
    },
    {
      id: "r2",
      days: ["sat", "sun"],
      time: "08:00",
      action: "bandwidth",
      value: 5242880,
    },
  ],
  overrides: ["downloads"],
  next: { at: "2026-07-01T21:00:00Z", rule_id: "r1", action: "pause" },
};

const ok = (body: unknown, status = 200) => ({ body, status });

/** Answers the Settings view's endpoints; null for any other route. */
export function settingsRoute(
  method: string,
  path: string,
  body: string | null,
): { body: unknown; status: number } | null {
  switch (`${method} ${path}`) {
    case "GET /api/v1/storage":
      return ok({
        dirs: [
          {
            role: "state",
            path: "/config",
            min_free_bytes: 0,
            free_bytes: 21474836480,
          },
          {
            role: "temp",
            path: "/tmp/gonzbd",
            min_free_bytes: 0,
            free_bytes: 8589934592,
          },
          {
            role: "incomplete",
            path: "/downloads/incomplete",
            min_free_bytes: 1073741824,
            free_bytes: 536870912,
          },
          {
            role: "complete",
            path: "/downloads/complete",
            min_free_bytes: 1073741824,
            free_bytes: 1099511627776,
          },
        ].map((d) => ({
          ...d,
          // The dashboard's storage card reads the size and the volume too.
          total_bytes: d.free_bytes * 2,
          volume: d.role,
          projected_need_bytes: 0,
          pause_threshold_bytes: d.min_free_bytes,
        })),
        volumes: [
          {
            id: "incomplete",
            roles: ["incomplete"],
            free_bytes: 536870912,
            pause_threshold_bytes: 1073741824,
            projected_need_bytes: 0,
            intake_paused: true,
          },
        ],
      });
    case "GET /api/v1/schedules":
      return ok(schedule);
    case "PUT /api/v1/schedules":
      // A time other than HH:MM gets the server's field error.
      return (body ?? "").includes('"time":""')
        ? ok(
            {
              error: "invalid schedule",
              detail: 'use 24-hour HH:MM, for example "07:30"',
              field: "rules[0].time",
            },
            400,
          )
        : ok(schedule);
    case "GET /api/v1/settings/downloads":
      return ok({ cancel_policy: "retain" });
    case "GET /api/v1/apikeys":
      return ok({
        keys: [
          { scope: "main", masked: "************abcd" },
          { scope: "nzb", masked: "************wxyz" },
        ],
      });
    case "GET /api/v1/apikeys/main/reveal":
      return ok({ key: "revealed-main-key-abcd" });
    case "GET /api/v1/import/sabnzbd":
      return ok({ last: null, rollback_available: false });
    case "POST /api/v1/import/sabnzbd/preview":
      return ok(importPreview);
    case "POST /api/v1/import/sabnzbd/apply":
      return ok(importResult);
    case "POST /api/v1/backup":
      return ok({ error: "not found" }, 404);
  }
  return null;
}
