import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  act,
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
import type { BenchmarkStatus, MetricsSummary } from "./types.ts";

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
    write_queue_depth: 3,
    write_backlog_bytes: 2_097_152,
    write_backlog_peak_bytes: 9_437_184,
    memory_budget_bytes: 268_435_456,
    memory_in_use_bytes: 33_554_432,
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

describe("Diagnostics live figures", () => {
  // Decoded and network rates shown as the same number would hide a wrong field mapping.
  it("shows decoded versus network throughput, per-server rows, CPU, memory and write backlog", async () => {
    setup({ "GET /api/v1/diagnostics/benchmark": { state: "idle" } });
    expect(
      await screen.findByRole("heading", { name: "Throughput" }),
    ).toBeTruthy();
    expect(
      screen.getByText("Decoded (useful data)").nextSibling?.textContent,
    ).toBe("40.0 MiB/s");
    expect(
      screen.getByText("Network (received)").nextSibling?.textContent,
    ).toBe("42.0 MiB/s");
    expect(screen.getByText("Write backlog").nextSibling?.textContent).toBe(
      "2.0 MiB",
    );
    expect(screen.getByText("gonzbd CPU").nextSibling?.textContent).toBe(
      "85.0% of one core",
    );
    expect(screen.getByText("Container memory").nextSibling?.textContent).toBe(
      "400 MiB of 2.0 GiB",
    );
    const table = screen.getByRole("region", {
      name: "Per-server measurements",
    });
    const row = within(table).getByRole("row", { name: /Main/ });
    expect(row.textContent).toContain("12 active, 3 idle of 20");
    expect(row.textContent).toContain("40 of depth 4");
    expect(row.textContent).toContain("38 ms");
    expect(
      within(screen.getByRole("region", { name: "Stage timings" })).getByText(
        "verify",
      ),
    ).toBeTruthy();
  });

  // The page must say so when container limits are unavailable instead of printing zeros.
  it("says container figures are unavailable without cgroup v2", async () => {
    setup(
      { "GET /api/v1/diagnostics/benchmark": { state: "idle" } },
      {
        ...summary,
        process: { ...summary.process, cgroup: false },
      },
    );
    expect(
      await screen.findByText("not available (no cgroup v2)"),
    ).toBeTruthy();
    expect(screen.queryByText("Container memory")).toBeNull();
  });

  // Charts must have a text alternative with the current values.
  it("labels the charts with the current values and grows them as samples arrive", async () => {
    const { rerender } = setup({
      "GET /api/v1/diagnostics/benchmark": { state: "idle" },
    });
    const chart = await screen.findByRole("img", {
      name: /Decoded 40.0 MiB\/s and network 42.0 MiB\/s/,
    });
    expect(chart.querySelectorAll("polyline").length).toBe(0); // one sample draws no line yet
    act(() =>
      rerender({
        ...summary,
        time: "2026-05-01T12:00:02Z",
        decoded_bytes_per_sec: 1_048_576,
      }),
    );
    const next = await screen.findByRole("img", { name: /Decoded 1.0 MiB\/s/ });
    expect(next.querySelectorAll("polyline").length).toBe(2);
  });

  // Without any pushed sample the page must still fill itself from the snapshot route.
  it("loads the snapshot when the stream has delivered nothing yet", async () => {
    setup({ "GET /api/v1/diagnostics/benchmark": { state: "idle" } }, null);
    expect(await screen.findByText("Decoded (useful data)")).toBeTruthy();
  });
});

describe("Diagnostic benchmark panel", () => {
  // A build without the benchmark routes must not show an error banner.
  it("tolerates a 404 from the benchmark routes", async () => {
    setup({});
    expect(
      await screen.findByText(/benchmark is not available in this build/),
    ).toBeTruthy();
    expect(screen.queryByRole("alert")).toBeNull();
    expect(
      screen.queryByRole("button", { name: /Start benchmark/ }),
    ).toBeNull();
  });

  // Showing the verdict without its uncertainty and evidence would claim more than was measured.
  it("shows the verdict with its uncertainty and evidence table", async () => {
    setup({ "GET /api/v1/diagnostics/benchmark": report });
    expect(await screen.findByText("network limited")).toBeTruthy();
    expect(screen.getByText(/confidence 70%/)).toBeTruthy();
    expect(screen.getByText(/One server only/)).toBeTruthy();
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
    await user.click(
      await screen.findByRole("button", { name: "Start benchmark" }),
    );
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
        screen.getByRole("button", {
          name: "Start benchmark",
        }) as HTMLButtonElement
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
