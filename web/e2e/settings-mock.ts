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

const ok = (body: unknown, status = 200) => ({ body, status });

/** Answers the Settings view's endpoints; null for any other route. */
export function settingsRoute(
  method: string,
  path: string,
): { body: unknown; status: number } | null {
  switch (`${method} ${path}`) {
    case "GET /api/v1/settings/integrations":
    case "PUT /api/v1/settings/integrations":
      // GONZBD-155: the API access pane of the Settings artboard.
      return ok({
        report_failures: true,
        path_mappings: [
          { from: "/downloads/complete", to: "/data/usenet/complete" },
        ],
        local_folders: [],
      });
    case "POST /api/v1/stats/reset":
      return ok({ reset: true });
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
            path: "/tmp/gonzo",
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
    case "GET /api/v1/settings/downloads":
      return ok({
        cancel_policy: "retain",
        propagation_delay_minutes: 0,
        fail_hopeless_jobs: true,
        max_active_jobs: 1,
      });
    // GONZBD-251: the limits per protocol and the alternative speeds.
    case "GET /api/v1/settings/speed-limits":
    case "PUT /api/v1/settings/speed-limits":
      return ok({
        limits: {
          global: 52_428_800,
          usenet: 20_971_520,
          direct: 0,
          http: 0,
          remote: 0,
          debrid: 0,
          torrent: 8_388_608,
          torrent_up: 2_097_152,
        },
        alt: {
          global: 5_242_880,
          usenet: 0,
          direct: 0,
          http: 0,
          remote: 0,
          debrid: 0,
          torrent: 1_048_576,
          torrent_up: 0,
        },
        alt_active: false,
        effective: {
          global: 52_428_800,
          usenet: 20_971_520,
          direct: 52_428_800,
          http: 52_428_800,
          remote: 52_428_800,
          debrid: 52_428_800,
          torrent: 8_388_608,
          torrent_up: 2_097_152,
        },
      });
    case "PUT /api/v1/settings/downloads":
      return ok({ cancel_policy: "retain", propagation_delay_minutes: 15 });
    // GONZBD-226: one saved remote source with a watched folder; a credential reads as the mask.
    // GONZBD-279: debrid, the torrent network and the sites of web files, none of them set up.
    case "GET /api/v1/settings/debrid-accounts":
      return ok({
        accounts: [],
        services: [{ id: "realdebrid", label: "Real-Debrid" }],
      });
    case "GET /api/v1/settings/torrent-network":
      return ok({
        mode: "direct",
        interface: "",
        proxy: "",
        port_mapping: false,
        port: 0,
        interfaces: [],
        status: { state: "direct", running: false },
      });
    case "GET /api/v1/settings/http-sites":
      return ok({ sites: [] });
    case "GET /api/v1/remote-sources":
      return ok({
        kinds: ["ftp", "sftp", "webdav", "s3"],
        sources: [
          {
            id: "rs_a1",
            name: "Seedbox",
            kind: "sftp",
            max_parallel: 3,
            config: {
              host: "seed.example.net",
              username: "me",
              path: "/downloads",
              host_key: "SHA256:nThbg6kXUpJWGl7E1IGOCspRomTxdCARLviKw6E5SY8",
            },
            secrets: {
              password: "********",
              private_key: "",
              key_passphrase: "",
              secret_key: "",
            },
            watch: {
              enabled: true,
              path: "complete",
              category: "tv",
              interval_seconds: 60,
              delete_remote: false,
            },
            location: "sftp://seed.example.net:22/downloads",
            created_at: "2026-12-01T10:00:00Z",
          },
        ],
      });
    case "POST /api/v1/remote-sources/test":
      return ok({
        ok: true,
        steps: [
          { name: "connect", ok: true },
          { name: "list", ok: true },
          { name: "watch", ok: true },
        ],
        host_key: "SHA256:nThbg6kXUpJWGl7E1IGOCspRomTxdCARLviKw6E5SY8",
        host_key_matches_pin: true,
      });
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
