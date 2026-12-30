// Mock of the system health checks and the speed tests (GONZBD-195). State is
// kept per call of createHealthMock, so every test starts from the same page.

export interface MockReply {
  body: unknown;
  status: number;
}

const ok = (body: unknown, status = 200): MockReply => ({ body, status });

export const healthReport = {
  checks: [
    {
      id: "folders_writable",
      code: "folder_unwritable",
      params: {
        items: [
          { role: "temp", path: "/tmp/gonzo", error: "permission denied" },
        ],
      },
      title: "A folder cannot be written",
      severity: "error",
      detail:
        "the temp folder (/tmp/gonzo): permission denied. Jobs cannot download or publish there. Check that it exists and that Gonzo's user may write to it.",
      fix: { label: "Open storage settings", href: "#/settings/storage" },
    },
    {
      id: "folders_filesystem",
      code: "folders_split_filesystem",
      title: "Incomplete and complete folders are on different filesystems",
      severity: "warning",
      detail:
        "Finished jobs cannot be moved into place with a rename. Gonzo copies them, checks the copy and then publishes it, which takes extra time and about one more job's worth of free space. Put both folders on one filesystem to publish with a rename.",
      fix: { label: "Open storage settings", href: "#/settings/storage" },
    },
    {
      id: "connections_for_line",
      code: "connections_too_few",
      params: {
        line_bytes_per_sec: 94 * 1024 * 1024,
        total: 20,
        per_conn_bytes_per_sec: 1024 * 1024,
        measured: false,
        need: 95,
      },
      title: "Too few connections for the line speed",
      severity: "warning",
      detail:
        "The measured line speed is 94 MiB/s. With 20 connections allowed and taking one connection to carry about 1.0 MiB/s (an assumption; a server speed test measures it), about 95 connections are needed to fill it.",
      fix: { label: "Run a server speed test", href: "#/diagnostics" },
    },
    {
      id: "servers_setup",
      code: "server_low_retention",
      params: { names: ["Backup"], days: 100 },
      title: "A server has a low retention",
      severity: "info",
      detail:
        "Backup is set to less than 100 days of retention. Unless skipping is switched on the figure only orders servers, but older posts are less likely to be there.",
      fix: { label: "Open Servers", href: "#/servers" },
    },
  ],
  passed: ["servers", "servers_tls", "clock", "disk_speed"],
  worst: "error",
  attention: 3,
  checked_at: "2026-05-01T11:58:00Z",
  pending: false,
};

const settings = {
  network_url: "https://proof.ovh.net/files/100Mb.dat",
  default_network_url: "https://proof.ovh.net/files/100Mb.dat",
};

const base = (kind: string, id: string) => ({
  id,
  kind,
  state: "done",
  started_at: "2026-05-01T11:59:40Z",
  finished_at: "2026-05-01T11:59:52Z",
  paused_downloads: false,
});

/** The speed tests of a fresh page: a server test of Main and a disk test done earlier, no network test. */
function fresh() {
  return {
    current: null as unknown,
    servers: [
      {
        ...base("server", "st-1"),
        server: {
          server_id: "s1",
          server_name: "Main",
          connect_ms: 38,
          connections: 4,
          articles: 40,
          missing: 0,
          errors: 0,
          bytes: 28_311_552,
          seconds: 2.4,
          bytes_per_sec: 11_796_480,
          per_connection_bytes_per_sec: 2_949_120,
          article_source: 'job "Show.S01E01"',
        },
      },
    ] as unknown[],
    disk: {
      ...base("disk", "st-2"),
      disks: [
        {
          role: "incomplete",
          path: "/downloads/incomplete",
          bytes: 33_554_432,
          seconds: 0.4,
          bytes_per_sec: 83_886_080,
          sync_ms: 9,
        },
        {
          role: "complete",
          path: "/downloads/complete",
          bytes: 33_554_432,
          seconds: 0.6,
          bytes_per_sec: 55_924_053,
          sync_ms: 14,
        },
      ],
    } as unknown,
    network: null as unknown,
    http: null as unknown,
    remotes: [] as unknown[],
    settings: { ...settings },
  };
}

/** The routes of the health checks and speed tests; returns null for any other route. */
export function createHealthMock() {
  let report: typeof healthReport = healthReport;
  const state = fresh();
  return (
    method: string,
    path: string,
    body: string | null,
  ): MockReply | null => {
    switch (`${method} ${path}`) {
      case "GET /api/v1/health":
        return ok(report);
      case "POST /api/v1/health/refresh":
        report = { ...report, checked_at: "2026-05-01T12:00:00Z" };
        return ok(report);
      case "GET /api/v1/speedtests":
        return ok(state);
      case "POST /api/v1/speedtests": {
        const req = JSON.parse(body ?? "{}") as {
          kind: string;
          pause_downloads?: boolean;
        };
        if (state.current)
          return ok({ error: "a speed test is already running" }, 409);
        const run = {
          id: "st-9",
          kind: req.kind,
          state: "running",
          started_at: "2026-05-01T12:00:00Z",
          paused_downloads: !!req.pause_downloads,
        };
        state.current = run;
        return ok(run, 202);
      }
      case "DELETE /api/v1/speedtests/current":
        state.current = null;
        return ok({}, 202);
      case "PUT /api/v1/speedtests/settings": {
        const req = JSON.parse(body ?? "{}") as { network_url: string };
        state.settings.network_url = req.network_url;
        return ok(state.settings);
      }
    }
    return null;
  };
}
