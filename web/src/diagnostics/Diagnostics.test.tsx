import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { LiveContext, type LiveView } from "../events/useEventStream.ts";
import { initialStream } from "../events/stream.ts";
import { mockApi } from "../test/helpers.ts";
import { Diagnostics } from "./Diagnostics.tsx";
import { HealthBadge } from "./Health.tsx";
import { formatSpeed } from "../format.ts";
import type { HealthReport, SpeedTests } from "./health.ts";
import type { MetricsSeries } from "../api/types.ts";
import type { BenchmarkStatus, MetricsSummary, Verdict } from "./types.ts";

const summary: MetricsSummary = {
  time: "2026-05-01T12:00:00Z",
  interval_seconds: 2,
  decoded_bytes_per_sec: 41_943_040,
  network_bytes_per_sec: 44_040_192,
  decoded_bytes_total: 5_000_000_000,
  network_bytes_total: 5_200_000_000,
  articles: {
    ok: 100,
    missing: 7,
    failed: 2,
    retries: 3,
    per_sec: 12.5,
    missing_per_sec: 0,
  },
  local: {
    decode_cpu_percent: 38.5,
    write_bytes_per_sec: 37_748_736,
    write_queue_depth: 3,
    write_backlog_bytes: 2_097_152,
    write_backlog_peak_bytes: 9_437_184,
    memory_budget_bytes: 268_435_456,
    memory_in_use_bytes: 33_554_432,
    memory_budget_auto: true,
    memory_budget_wanted_bytes: 104_857_600,
    memory_budget_max_bytes: 536_870_912,
    memory_limit_bytes: 2_147_483_648,
    write_latency_ms: 0.4,
    checkpoint_latency_ms: 3.2,
    active_downloads: 1,
  },
  process: {
    cpu_percent: 85,
    worker_cpu_percent: 0,
    cpu_cores: 8,
    resident_bytes: 157_286_400,
    go_bytes: 120_000_000,
    goroutines: 90,
    cgroup: true,
    cgroup_cpu_percent: 92,
    cgroup_cpu_limit: 4,
    cgroup_throttled_sec: 0,
    cgroup_memory_bytes: 419_430_400,
    cgroup_memory_max_bytes: 2_147_483_648,
  },
  servers: [
    {
      id: "s1",
      name: "Main",
      enabled: true,
      network_bytes_per_sec: 44_040_192,
      decoded_bytes_per_sec: 41_943_040,
      network_bytes_total: 5_200_000_000,
      active_connections: 12,
      idle_connections: 3,
      connection_ceiling: 20,
      pipeline_depth: 4,
      in_flight: 40,
      latency_ms: 38,
      latency_mean_ms: 40,
      latency_p95_ms: 100,
      articles_ok: 100,
      articles_missing: 7,
      articles_failed: 2,
      request_errors: 1,
      request_reissues: 1,
      missing_per_sec: 0,
      requests_per_sec: 12,
    },
  ],
  stages: [
    {
      stage: "verify",
      runs: 4,
      failed: 1,
      mean_seconds: 2.5,
      slowest_bucket_seconds: 5,
    },
  ],
  api: [
    {
      class: "native_api",
      requests: 10,
      mean_ms: 2,
      p95_ms: 5,
      recent_mean_ms: 1.5,
    },
  ],
  events: { clients: 1, batches: 10, mean_delay_ms: 120, p95_delay_ms: 250 },
};

const live = (m: MetricsSummary | null): LiveView => ({
  stream: { ...initialStream, metrics: m },
  connection: "open",
  refetchTick: 0,
  batchTick: 0,
});

const report: BenchmarkStatus = {
  state: "done",
  finished_at: "2026-05-01T12:00:20Z",
  verdict: {
    cause: "network_limited",
    confidence: 0.7,
    uncertainty: "One server only, so a provider cap cannot be excluded.",
  },
  evidence: [
    {
      name: "network_throughput",
      value: 41.9,
      unit: "MB/s",
      note: "Received per second.",
    },
  ],
};

const verdictBody: Verdict = {
  cause: "provider",
  confidence: 0.62,
  confidence_label: "medium",
  title: "Likely limit: provider throughput",
  summary:
    "Connections are 92% used while decode CPU sits at 31%. Local decoding and storage have headroom, so the provider side limits the rate.",
  idle: false,
  window_seconds: 300,
  samples: 30,
  scores: { provider: 0.62, decode: 0.1, disk: 0, memory: 0 },
  evidence: [
    {
      name: "network",
      label: "Network",
      value: 90_000_000,
      unit: "bytes_per_sec",
      note: "mean over the window",
    },
    {
      name: "decode_cpu",
      label: "Decode CPU",
      value: 31,
      unit: "percent",
      note: "share of all cores, latest sample",
    },
  ],
};

const series: MetricsSeries = {
  start: "2026-05-01T11:55:00Z",
  window_seconds: 300,
  step_seconds: 10,
  points: 4,
  cpu_percent: [100, 120, null, 160],
  worker_cpu_percent: [0, 0, 40, 80],
  memory_bytes: [1_073_741_824, 1_073_741_824, 1_073_741_824, 1_073_741_824],
};

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

function setup(
  routes: Record<string, unknown>,
  m: MetricsSummary | null = summary,
) {
  const api = mockApi({
    "GET /api/v1/metrics": { summary, families: [] },
    "GET /api/v1/diagnostics/verdict": verdictBody,
    "GET /api/v1/metrics/series": series,
    ...routes,
  });
  vi.stubGlobal("fetch", api.fetch);
  const view = (v: LiveView) => (
    <LiveContext.Provider value={v}>
      <Diagnostics />
    </LiveContext.Provider>
  );
  const r = render(view(live(m)));
  return {
    api,
    rerender: (next: MetricsSummary) => r.rerender(view(live(next))),
  };
}

const idle = { "GET /api/v1/diagnostics/benchmark": { state: "idle" } };

describe("Diagnostics verdict", () => {
  // The finding names the buffer budget as the limit and says what to do about it (GONZBD-259).
  it("shows the finding that the buffer budget limits the download", async () => {
    setup({
      ...idle,
      "GET /api/v1/diagnostics/verdict": {
        ...verdictBody,
        findings: [
          {
            code: "budget_limited",
            title: "The buffer budget limits the download",
            summary:
              "Buffers are 99% full while only 49% of the connections are in use.",
            suggestion: "Raise the container's memory limit.",
            evidence: [],
          },
        ],
      },
    });
    expect(
      await screen.findByText("The buffer budget limits the download"),
    ).toBeTruthy();
    expect(screen.getByText(/Raise the container's memory limit/)).toBeTruthy();
  });

  // The headline must name the limit and fold the evidence behind a button, so a number is never shown without its source.
  it("shows the likely limit and reveals the evidence numbers on demand", async () => {
    const { api } = setup(idle);
    expect(
      await screen.findByText("Likely limit: provider throughput"),
    ).toBeTruthy();
    expect(
      screen.getByText(/Local decoding and storage have headroom/),
    ).toBeTruthy();
    expect(
      api.calls.some(
        (c) =>
          c.path === "/api/v1/diagnostics/verdict" &&
          c.search.includes("window=300s"),
      ),
    ).toBe(true);
    expect(
      screen.queryByRole("region", { name: "Evidence behind the verdict" }),
    ).toBeNull();
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Show evidence" }));
    const ev = screen.getByRole("region", {
      name: "Evidence behind the verdict",
    });
    expect(within(ev).getByText("Decode CPU")).toBeTruthy();
    expect(within(ev).getByText("31%")).toBeTruthy();
    expect(within(ev).getByText("85.8 MiB/s")).toBeTruthy();
    expect(within(ev).getByText(/confidence medium \(62%\)/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Hide evidence" })).toBeTruthy();
  });

  // Changing the window must ask for that window, not keep the old verdict.
  it("asks for the chosen window", async () => {
    const { api } = setup(idle);
    await screen.findByText("Likely limit: provider throughput");
    await userEvent.click(screen.getByRole("radio", { name: "1h" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.path === "/api/v1/diagnostics/verdict" &&
            c.search.includes("window=3600s"),
        ),
      ).toBe(true),
    );
  });

  // Without a named cause the alert must not pretend to know one.
  it("says so when nothing is downloading", async () => {
    setup({
      ...idle,
      "GET /api/v1/diagnostics/verdict": {
        ...verdictBody,
        cause: "unknown",
        idle: true,
        title: "No limit to name: nothing is downloading",
        summary: "The network moved almost nothing in this window.",
      },
    });
    expect(
      await screen.findByText("No limit to name: nothing is downloading"),
    ).toBeTruthy();
  });

  // GONZBD-150: the button is a dead end until an admin sets an address.
  it("opens Grafana at the address from Settings, and is disabled without one", async () => {
    const { api } = setup({
      ...idle,
      "GET /api/v1/settings/metrics": {
        enabled: true,
        trusted_network: false,
        grafana_url: "https://grafana.lan/d/gonzo",
      },
    });
    const link = (await screen.findByRole("link", {
      name: /Open in Grafana/,
    })) as HTMLAnchorElement;
    expect(link.getAttribute("href")).toBe("https://grafana.lan/d/gonzo");
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toContain("noopener");
    expect(api.calls.some((c) => c.path === "/api/v1/settings/metrics")).toBe(
      true,
    );
    cleanup();

    setup({
      ...idle,
      "GET /api/v1/settings/metrics": {
        enabled: false,
        trusted_network: false,
        grafana_url: "",
      },
    });
    await screen.findByText("Likely limit: provider throughput");
    const btn = screen.getByRole("button", {
      name: /Open in Grafana/,
    }) as HTMLButtonElement;
    expect(btn.disabled).toBe(true);
    expect(screen.queryByRole("link", { name: /Open in Grafana/ })).toBeNull();
  });

  it("links the support bundle as a download", async () => {
    setup(idle);
    const link = (await screen.findByRole("link", {
      name: /Download support bundle/,
    })) as HTMLAnchorElement;
    expect(link.getAttribute("href")).toContain("/api/v1/diagnostics/bundle");
    expect(link.hasAttribute("download")).toBe(true);
  });
});

describe("Diagnostics live figures", () => {
  // Decoded and network rates shown as the same number would hide a wrong field mapping.
  it("shows the pipeline stages with their own rates and meters", async () => {
    setup(idle);
    const pipe = (
      await screen.findByRole("heading", { name: "Pipeline" })
    ).closest("section")!;
    expect(within(pipe).getByText("42.0 MiB/s")).toBeTruthy(); // network
    expect(within(pipe).getAllByText("40.0 MiB/s").length).toBe(1); // decode
    // The writer's own count, not the decoded rate again.
    expect(within(pipe).getByText("36.0 MiB/s")).toBeTruthy();
    expect(
      within(pipe).getByText("12 conns · 4 deep · 40 in flight"),
    ).toBeTruthy();
    expect(
      within(pipe).getByText(/of 256 MiB budget · backlog peak 9.0 MiB/),
    ).toBeTruthy();
    expect(
      within(pipe).getByText(/queue 3 · write 0.4 ms · backlog 2.0 MiB/),
    ).toBeTruthy();
    // Decode CPU: 38.5% of one core over eight cores is 5% of all cores.
    expect(
      within(pipe)
        .getByRole("meter", { name: "Decode CPU" })
        .getAttribute("aria-valuenow"),
    ).toBe("4.8125");
    expect(
      within(pipe)
        .getByRole("meter", { name: "Provider capacity used" })
        .getAttribute("aria-valuenow"),
    ).toBe("60");
  });

  it("shows process meters against the CPU quota and the container memory limit", async () => {
    setup(idle, {
      ...summary,
      process: {
        ...summary.process,
        cgroup_cpu_limit: 4,
        uptime_seconds: 6 * 86400 + 4 * 3600,
        cgroup_throttled_sec: 0,
      },
    });
    const proc = (
      await screen.findByRole("heading", { name: "Process" })
    ).closest("section")!;
    expect(within(proc).getByText("0.9 of 4 cores")).toBeTruthy();
    expect(
      within(proc).getByText(
        "400 / 2048 MiB".replace("400 / 2048 MiB", "0.39 / 2.00 GiB"),
      ),
    ).toBeTruthy();
    expect(within(proc).getByText("0 s in window")).toBeTruthy();
    expect(within(proc).getByText("6 d 4 h")).toBeTruthy();
    expect(within(proc).getByText("90")).toBeTruthy(); // goroutines
  });

  // The page must say so when container limits are unavailable instead of printing zeros.
  it("says container figures are unavailable without cgroup v2", async () => {
    setup(idle, { ...summary, process: { ...summary.process, cgroup: false } });
    expect(
      await screen.findByText("not available (no cgroup v2)"),
    ).toBeTruthy();
    expect(screen.queryByText("Memory · container")).toBeNull();
    expect(screen.getByText("Memory · process")).toBeTruthy();
  });

  it("lists connections by server with errors and the missing share", async () => {
    setup(idle);
    const table = await screen.findByRole("region", {
      name: "Per-server connection measurements",
    });
    const row = within(table).getByRole("row", { name: /Main/ });
    expect(row.textContent).toContain("12 / 3 / 20");
    expect(row.textContent).toContain("38 ms");
    expect(row.textContent).toContain("100 ms"); // p95
    expect(row.textContent).toContain("6.54%"); // 7 missing of 107 articles
    expect(
      within(row).getByRole("link", { name: "Main" }).getAttribute("href"),
    ).toContain("usenet");
  });

  it("shows API classes, the event stream freshness and the stage timings", async () => {
    setup(idle);
    const api = await screen.findByRole("region", {
      name: "API response times",
    });
    expect(within(api).getByText("Native API")).toBeTruthy();
    expect(within(api).getByText("1.5 ms")).toBeTruthy();
    expect(within(api).getByText("live")).toBeTruthy();
    const stages = screen
      .getByRole("heading", { name: "Post-processing stages" })
      .closest("section")!;
    expect(within(stages).getByText("Verify · 4 runs, 1 failed")).toBeTruthy();
    expect(within(stages).getByText("mean 3 s")).toBeTruthy();
  });

  // The stage counts of 30 days come from the database, so a restart does not empty them.
  it("shows the stage counts of the last 30 days with the cross-device copies", async () => {
    const { api } = setup({
      ...idle,
      "GET /api/v1/diagnostics/stages": {
        days: 30,
        stages: [
          {
            stage: "verify",
            runs: 1284,
            failed: 0,
            mean_seconds: 38,
            cross_device_copies: 0,
          },
          {
            stage: "repair",
            runs: 131,
            failed: 4,
            mean_seconds: 130,
            cross_device_copies: 0,
          },
          {
            stage: "finalize",
            runs: 900,
            failed: 0,
            mean_seconds: 4,
            cross_device_copies: 12,
          },
        ],
      },
    });
    const card = (
      await screen.findByRole("heading", { name: "Post-processing stages" })
    ).closest("section")!;
    expect(await within(card).findByText("Last 30 days")).toBeTruthy();
    expect(within(card).getByText("Verify · 1,284 runs")).toBeTruthy();
    expect(within(card).getByText("mean 38 s")).toBeTruthy();
    expect(within(card).getByText("Repair · 131 runs, 4 failed")).toBeTruthy();
    expect(within(card).getByText("mean 2 m 10 s")).toBeTruthy();
    expect(
      within(card).getByText("Finalize · cross-device copies 12"),
    ).toBeTruthy();
    expect(within(card).queryByText("Since Gonzo started")).toBeNull();
    expect(
      api.calls.some(
        (c) =>
          c.path === "/api/v1/diagnostics/stages" && c.search === "?days=30",
      ),
    ).toBe(true);
  });

  // Charts must have a text alternative.
  it("draws the resources in percent of their limit with a legend of the latest values", async () => {
    setup(idle);
    const chart = await screen.findByRole("img", {
      name: /Resource use as a percent of its limit, last 5 min/,
    });
    // The null in the CPU column is a gap: that line breaks there (two runs), the others are whole.
    expect(chart.querySelectorAll("polyline").length).toBe(4);
    const card = chart.closest("section")!;
    // 160% of one core with a 4 core quota = 40%; workers 80% = 20%; memory 1 GiB of 2 GiB = 50%.
    expect(
      within(card).getByText("Gonzo CPU").parentElement!.textContent,
    ).toContain("40%");
    expect(
      within(card).getByText("Workers CPU").parentElement!.textContent,
    ).toContain("20%");
    expect(
      within(card).getByText("Memory").parentElement!.textContent,
    ).toContain("50%");
  });

  // Without a container memory limit a percent of limit cannot be drawn honestly.
  it("leaves memory out of the chart without a container limit", async () => {
    setup(idle, {
      ...summary,
      process: { ...summary.process, cgroup_memory_max_bytes: 0 },
    });
    const chart = await screen.findByRole("img", { name: /Resource use/ });
    expect(chart.querySelectorAll("polyline").length).toBe(3);
    expect(screen.getByText(/Memory is not drawn/)).toBeTruthy();
  });

  // Without any pushed sample the page must still fill itself from the snapshot route.
  it("loads the snapshot when the stream has delivered nothing yet", async () => {
    setup(idle, null);
    expect(
      await screen.findByRole("heading", { name: "Pipeline" }),
    ).toBeTruthy();
  });
});

describe("Diagnostic benchmark panel", () => {
  // A build without the benchmark routes must not show an error banner.
  it("tolerates a 404 from the benchmark routes", async () => {
    setup({});
    expect(
      await screen.findByText(/benchmark is not available in this build/),
    ).toBeTruthy();
    expect(screen.queryByText(/Benchmark running/)).toBeNull();
    expect(
      (
        screen.getAllByRole("button", {
          name: "Run benchmark",
        })[0] as HTMLButtonElement
      ).disabled,
    ).toBe(true);
  });

  // Showing the verdict without its uncertainty and evidence would claim more than was measured.
  it("shows the measured rates, the verdict with its uncertainty and the evidence", async () => {
    setup({
      "GET /api/v1/diagnostics/benchmark": {
        ...report,
        measurements: {
          network: {
            raw: { bytes_per_sec: 100 * 1048576, samples: 9 },
            servers: [
              { id: "s1", name: "Alpha", connections: 60, bytes_per_sec: 1 },
            ],
          },
          decode: {
            multi_core: { bytes_per_sec: 1840 * 1048576, samples: 9 },
            cores: 4,
          },
          storage: {
            write_sync: { bytes_per_sec: 612 * 1048576, samples: 9 },
            dir: "/downloads/incomplete",
          },
        },
      },
    });
    expect(await screen.findByText("network limited")).toBeTruthy();
    expect(screen.getByText(/confidence 70%/)).toBeTruthy();
    expect(screen.getByText(/One server only/)).toBeTruthy();
    expect(screen.getByText("Provider (Alpha, 60 conns)")).toBeTruthy();
    expect(screen.getByText("100 MiB/s")).toBeTruthy();
    expect(screen.getByText("Decode, 4 cores")).toBeTruthy();
    expect(screen.getByText("Disk write, /downloads/incomplete")).toBeTruthy();
    expect(screen.getByText(/Last run/)).toBeTruthy();
    const ev = screen.getByRole("region", { name: "Benchmark evidence" });
    expect(within(ev).getByText("network throughput")).toBeTruthy();
    expect(within(ev).getByText("41.90 MB/s")).toBeTruthy();
    expect(within(ev).getByText("Received per second.")).toBeTruthy();
  });

  // The button must POST once, then poll until the state leaves "running".
  it("starts the benchmark, polls while it runs and shows the report", async () => {
    let state: BenchmarkStatus = { state: "idle" };
    const { api } = setup({
      "GET /api/v1/diagnostics/benchmark": () => state,
      "POST /api/v1/diagnostics/benchmark": () => {
        state = { state: "running" };
        return new Response(JSON.stringify(state), { status: 202 });
      },
    });
    const user = userEvent.setup();
    const buttons = await screen.findAllByRole("button", {
      name: "Run benchmark",
    });
    await user.click(buttons[buttons.length - 1]!);
    await waitFor(() =>
      expect(api.calls.filter((c) => c.method === "POST").length).toBe(1),
    );
    expect(await screen.findByText(/Running the benchmark/)).toBeTruthy();
    expect(
      (
        screen.getByRole("button", {
          name: /Benchmark running/,
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    state = report;
    expect(
      await screen.findByText("network limited", {}, { timeout: 5000 }),
    ).toBeTruthy();
    expect(
      (
        screen.getAllByRole("button", {
          name: "Run benchmark",
        })[0] as HTMLButtonElement
      ).disabled,
    ).toBe(false);
  }, 10000);

  // A failure must surface the reason rather than an empty result.
  it("shows a failed benchmark with its error", async () => {
    setup({
      "GET /api/v1/diagnostics/benchmark": {
        state: "failed",
        error: "no server is configured",
      },
    });
    expect(
      await screen.findByText(/The benchmark failed: no server is configured/),
    ).toBeTruthy();
  });
});

const healthReport: HealthReport = {
  checks: [
    {
      id: "folders_filesystem",
      title: "Incomplete and complete folders are on different filesystems",
      severity: "warning",
      detail: "Finished jobs cannot be moved into place with a rename.",
      fix: { label: "Open storage settings", href: "#/settings/storage" },
    },
    {
      id: "servers",
      title: "No server is switched on",
      severity: "error",
      detail: "Every server is disabled.",
      fix: { label: "Open Servers", href: "#/servers" },
    },
    {
      id: "servers_setup",
      title: "A server allows few connections",
      severity: "info",
      detail: "Main allows fewer than 8 connections.",
    },
  ],
  passed: ["servers_tls", "clock"],
  worst: "error",
  attention: 2,
  checked_at: "2026-05-01T12:00:00Z",
  pending: false,
};

const speed = (over: Partial<SpeedTests> = {}): SpeedTests => ({
  current: null,
  servers: [],
  disk: null,
  network: null,
  http: null,
  remotes: [],
  settings: {
    network_url: "https://files.example/100M.bin",
    default_network_url: "https://files.example/100M.bin",
  },
  ...over,
});

const serverRoute = {
  "GET /api/v1/servers": [
    { id: "s1", name: "Main", enabled: true },
    { id: "s2", name: "Backup", enabled: false },
  ],
};

describe("Diagnostics system health", () => {
  // Each finding must say how bad it is, why, and where the fix is.
  it("lists the findings with their explanation and a link to the setting", async () => {
    setup({
      ...idle,
      "GET /api/v1/health": healthReport,
      "GET /api/v1/speedtests": speed(),
      ...serverRoute,
    });
    const list = await screen.findByRole("list", { name: "Findings" });
    const items = within(list).getAllByRole("listitem");
    expect(items).toHaveLength(3);
    expect(within(items[0]!).getByText("Warning")).toBeTruthy();
    expect(
      within(items[0]!).getByText(/cannot be moved into place with a rename/),
    ).toBeTruthy();
    expect(
      within(items[0]!)
        .getByRole("link", { name: "Open storage settings" })
        .getAttribute("href"),
    ).toBe("#/settings/storage");
    expect(within(items[1]!).getByText("Error")).toBeTruthy();
    expect(within(items[2]!).getByText("Note")).toBeTruthy();
    expect(within(items[2]!).queryByRole("link")).toBeNull();
    expect(screen.getByText("2 to look at")).toBeTruthy();
    expect(
      screen.getByText(/Fine: server encryption and clock\./),
    ).toBeTruthy();
  });

  // A clean setup must say what it looked at rather than show an empty box.
  it("says so when nothing is wrong", async () => {
    setup({
      ...idle,
      "GET /api/v1/health": {
        ...healthReport,
        checks: [],
        worst: "ok",
        attention: 0,
      },
      "GET /api/v1/speedtests": speed(),
      ...serverRoute,
    });
    expect(await screen.findByText("No problems")).toBeTruthy();
    expect(screen.getByText(/Nothing to fix\. Looked at/)).toBeTruthy();
  });

  // The page must not claim to be checking forever when the build has no checks.
  it("leaves the card out when the route is absent", async () => {
    setup({ ...idle });
    await screen.findByText("Likely limit: provider throughput");
    await waitFor(() => expect(screen.queryByText("Checking…")).toBeNull());
    expect(screen.queryByText("System health")).toBeNull();
  });

  it("runs the disk and clock checks again on request", async () => {
    let body: HealthReport = healthReport;
    const { api } = setup({
      ...idle,
      "GET /api/v1/health": () => body,
      "POST /api/v1/health/refresh": () => {
        body = { ...healthReport, checks: [], worst: "ok", attention: 0 };
        return body;
      },
      "GET /api/v1/speedtests": speed(),
      ...serverRoute,
    });
    await screen.findByRole("list", { name: "Findings" });
    await userEvent.click(screen.getByRole("button", { name: "Check again" }));
    expect(await screen.findByText("No problems")).toBeTruthy();
    expect(
      api.calls.filter((c) => c.path === "/api/v1/health/refresh"),
    ).toHaveLength(1);
  });
});

describe("Diagnostics speed tests", () => {
  // The server test must name the server, and nothing is paused unless asked.
  it("starts a server test for the chosen server without pausing anything", async () => {
    let state = speed();
    const { api } = setup({
      ...idle,
      "GET /api/v1/health": healthReport,
      "GET /api/v1/speedtests": () => state,
      "POST /api/v1/speedtests": () => {
        state = speed({
          current: {
            id: "st-1",
            kind: "server",
            state: "running",
            started_at: "2026-05-01T12:00:00Z",
            paused_downloads: false,
            bytes: 0,
            seconds: 0,
            bytes_per_sec: 0,
          },
        });
        return new Response("{}", { status: 202 });
      },
      ...serverRoute,
    });
    const user = userEvent.setup();
    await screen.findByRole("heading", { name: "Speed tests" });
    await user.selectOptions(
      await screen.findByRole("combobox", { name: "Server" }),
      "s2",
    );
    await user.click(screen.getByRole("button", { name: "Test server" }));
    await waitFor(() =>
      expect(api.calls.filter((c) => c.method === "POST")).toHaveLength(1),
    );
    const sent = JSON.parse(
      String(api.calls.find((c) => c.method === "POST")!.body),
    );
    expect(sent).toEqual({
      kind: "server",
      server_id: "s2",
      pause_downloads: false,
    });
    // While it runs: one test at a time, and it can be cancelled.
    expect(
      await screen.findByText(/Downloading articles from the server/),
    ).toBeTruthy();
    for (const name of ["Test server", "Test disks", "Test network"])
      expect(
        (screen.getByRole("button", { name }) as HTMLButtonElement).disabled,
      ).toBe(true);
    expect(
      screen.getByRole("button", { name: "Cancel the test" }),
    ).toBeTruthy();
  });

  // The web address and a remote source are tested by protocol and target; no address is filled in for the user.
  it("starts an http test with the address typed and a remote test with the chosen source", async () => {
    const { api } = setup({
      ...idle,
      "GET /api/v1/health": healthReport,
      "GET /api/v1/speedtests": speed(),
      "GET /api/v1/remote-sources": {
        sources: [{ id: "rs_1", name: "Seedbox" }],
        kinds: ["sftp"],
      },
      "POST /api/v1/speedtests": () => new Response("{}", { status: 202 }),
      ...serverRoute,
    });
    const user = userEvent.setup();
    const address = await screen.findByRole("textbox", {
      name: "Address to fetch",
    });
    expect((address as HTMLInputElement).value).toBe("");
    const test = screen.getByRole("button", { name: "Test address" });
    expect((test as HTMLButtonElement).disabled).toBe(true);
    await user.type(address, "https://files.example/big.bin");
    await user.click(test);
    await user.click(
      await screen.findByRole("button", { name: "Test source" }),
    );
    await waitFor(() =>
      expect(api.calls.filter((c) => c.method === "POST")).toHaveLength(2),
    );
    const sent = api.calls
      .filter((c) => c.method === "POST")
      .map((c) => JSON.parse(String(c.body)));
    expect(sent).toEqual([
      {
        protocol: "http",
        target: "https://files.example/big.bin",
        pause_downloads: false,
      },
      { protocol: "remote", target: "rs_1", pause_downloads: false },
    ]);
    expect(
      screen.getByText(/Debrid services and BitTorrent have no speed test/),
    ).toBeTruthy();
  });

  it("sends pause_downloads when the box is ticked", async () => {
    const { api } = setup({
      ...idle,
      "GET /api/v1/health": healthReport,
      "GET /api/v1/speedtests": speed(),
      "POST /api/v1/speedtests": () => new Response("{}", { status: 202 }),
      ...serverRoute,
    });
    const user = userEvent.setup();
    await user.click(
      await screen.findByRole("checkbox", {
        name: /Pause downloads during the test/,
      }),
    );
    await user.click(screen.getByRole("button", { name: "Test disks" }));
    await waitFor(() =>
      expect(api.calls.some((c) => c.method === "POST")).toBe(true),
    );
    expect(
      JSON.parse(String(api.calls.find((c) => c.method === "POST")!.body)),
    ).toEqual({ kind: "disk", pause_downloads: true });
  });

  it("cancels the running test", async () => {
    const { api } = setup({
      ...idle,
      "GET /api/v1/health": healthReport,
      "GET /api/v1/speedtests": speed({
        current: {
          id: "st-2",
          kind: "network",
          state: "running",
          started_at: "2026-05-01T12:00:00Z",
          paused_downloads: false,
          bytes: 0,
          seconds: 0,
          bytes_per_sec: 0,
        },
      }),
      "DELETE /api/v1/speedtests/current": () =>
        new Response("", { status: 202 }),
      ...serverRoute,
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Cancel the test" }),
    );
    await waitFor(() =>
      expect(api.calls.some((c) => c.method === "DELETE")).toBe(true),
    );
  });

  // Figures must come out in the user's speed unit, and a failure must say why.
  it("shows the figures of each test in the speed unit, and why one failed or was skipped", async () => {
    setup({
      ...idle,
      "GET /api/v1/health": healthReport,
      "GET /api/v1/speedtests": speed({
        servers: [
          {
            id: "st-1",
            kind: "server",
            state: "done",
            started_at: "2026-05-01T12:00:00Z",
            finished_at: "2026-05-01T12:00:10Z",
            paused_downloads: false,
            bytes: 0,
            seconds: 0,
            bytes_per_sec: 0,
            server: {
              server_id: "s1",
              server_name: "Main",
              connect_ms: 42,
              connections: 4,
              articles: 40,
              missing: 1,
              errors: 0,
              bytes: 30_000_000,
              seconds: 3,
              bytes_per_sec: 10_000_000,
              per_connection_bytes_per_sec: 2_500_000,
            },
          },
        ],
        disk: {
          id: "st-3",
          kind: "disk",
          state: "done",
          started_at: "2026-05-01T12:00:00Z",
          finished_at: "2026-05-01T12:00:10Z",
          paused_downloads: false,
          bytes: 0,
          seconds: 0,
          bytes_per_sec: 0,
          disks: [
            {
              role: "incomplete",
              path: "/downloads/incomplete",
              bytes: 33_554_432,
              seconds: 0.5,
              bytes_per_sec: 67_108_864,
              sync_ms: 12,
            },
            {
              role: "complete",
              path: "/downloads/complete",
              bytes: 0,
              seconds: 0,
              bytes_per_sec: 0,
              sync_ms: 0,
              error: "permission denied",
            },
          ],
        },
        network: {
          id: "st-4",
          kind: "network",
          state: "skipped",
          started_at: "2026-05-01T12:00:00Z",
          finished_at: "2026-05-01T12:00:00Z",
          paused_downloads: false,
          bytes: 0,
          seconds: 0,
          bytes_per_sec: 0,
          note: "No test file address is set, so the network test was skipped.",
        },
      }),
      ...serverRoute,
    });
    await screen.findByRole("heading", { name: "Speed tests" });
    expect(await screen.findByText(formatSpeed(10_000_000))).toBeTruthy();
    expect(screen.getByText(formatSpeed(2_500_000))).toBeTruthy();
    expect(screen.getByText("42 ms")).toBeTruthy();
    expect(
      screen.getByText(new RegExp(`^${formatSpeed(67_108_864)}, sync 12 ms`)),
    ).toBeTruthy();
    expect(screen.getByText("cannot write: permission denied")).toBeTruthy();
    expect(screen.getByText(/the network test was skipped/)).toBeTruthy();
  });

  it("saves the test file address", async () => {
    const { api } = setup({
      ...idle,
      "GET /api/v1/health": healthReport,
      "GET /api/v1/speedtests": speed(),
      "PUT /api/v1/speedtests/settings": {},
      ...serverRoute,
    });
    const user = userEvent.setup();
    const field = await screen.findByRole("textbox", {
      name: "Test file address",
    });
    await user.clear(field);
    await user.type(field, "https://other.example/10M.bin");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(api.calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(
      JSON.parse(String(api.calls.find((c) => c.method === "PUT")!.body)),
    ).toEqual({ network_url: "https://other.example/10M.bin" });
  });
});

describe("HealthBadge", () => {
  const badge = (body: HealthReport) => {
    vi.stubGlobal("fetch", mockApi({ "GET /api/v1/health": body }).fetch);
    return render(
      <LiveContext.Provider value={live(null)}>
        <HealthBadge />
      </LiveContext.Provider>,
    );
  };

  // The dashboard must stay quiet while nothing needs attention, and count only warnings and errors.
  it("shows the number of warnings and errors and links to Diagnostics", async () => {
    badge(healthReport);
    const link = await screen.findByRole("link", { name: /2 health problems/ });
    expect(link.getAttribute("href")).toBe("#/diagnostics");
  });

  it("is absent when nothing needs attention", async () => {
    const { container } = badge({
      ...healthReport,
      checks: [healthReport.checks[2]!],
      worst: "info",
      attention: 0,
    });
    await new Promise((r) => setTimeout(r, 50));
    expect(container.textContent).toBe("");
  });
});
