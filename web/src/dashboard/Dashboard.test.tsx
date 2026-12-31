import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { Shell } from "../shell/Shell.tsx";
import {
  idleStatus,
  queueJob,
  queueList,
  queueSummary,
} from "../test/fixtures.ts";
import { DEFAULT_CARDS } from "../prefs/prefs.tsx";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";

const GIB = 1024 ** 3;
const MIB = 1024 ** 2;

const jobs = queueList([
  queueJob("a", {
    state: "downloading",
    bytes: 4 * GIB,
    bytes_total: 4 * GIB,
    bytes_done: GIB,
    speed: 2 * 1024 * 1024,
    eta_seconds: 90,
  }),
  queueJob("b", { state: "queued" }),
  queueJob("c", { state: "paused" }),
]);

const postJobs = queueList([
  queueJob("p", {
    name: "Repairing.Job",
    state: "repairing",
    stage: "repair",
    stage_progress: 0.64,
  }),
]);

const volume = {
  id: "incomplete",
  roles: ["incomplete"],
  free_bytes: 61 * GIB,
  pause_threshold_bytes: 41 * GIB,
  projected_need_bytes: 186 * GIB,
  intake_paused: false,
};

const series = (points = 6) => ({
  start: "2026-01-01T11:00:00Z",
  window_seconds: 3600,
  step_seconds: 60,
  points,
  network_bytes_per_sec: [10, 20, null, 40, 30, 20].map((v) =>
    v == null ? null : v * 1024 * 1024,
  ),
  decoded_bytes_per_sec: [9, 19, null, 38, 29, 19].map((v) =>
    v == null ? null : v * 1024 * 1024,
  ),
  connections: [10, 12, null, 14, 14, 13],
});

function routes(extra: Record<string, unknown> = {}) {
  return {
    "GET /api/v1/queue": ({ url }: { url: URL }) =>
      url.searchParams.get("state")?.includes("repairing") ? postJobs : jobs,
    "GET /api/v1/queue/summary": queueSummary({
      total: 3,
      counts: {
        ...queueSummary().counts,
        repairing: 1,
        extracting: 1,
        waiting_for_space: 1,
      },
      active_postprocessing: 2,
    }),
    "GET /api/v1/history": ({ url }: { url: URL }) =>
      url.searchParams.get("state") === "completed"
        ? {
            total: url.searchParams.get("to") ? 4 : 7,
            limit: 200,
            offset: 0,
            jobs: [
              queueJob("x", { bytes: 3 * GIB, state: "completed" }),
              queueJob("y", { bytes: 2 * GIB, state: "completed" }),
            ],
          }
        : {
            total: 2,
            limit: 5,
            offset: 0,
            jobs: [
              queueJob("h1", {
                name: "Finished.One",
                state: "completed",
              }),
              queueJob("h2", {
                name: "Broken.Two",
                state: "failed",
                explanation: "3.1% of the articles are missing everywhere.",
              }),
            ],
          },
    "GET /api/v1/status": { ...idleStatus, bandwidth_limit: 100 * 1024 * 1024 },
    "GET /api/v1/metrics/series": series(),
    "GET /api/v1/storage": {
      dirs: [
        {
          role: "incomplete",
          path: "/downloads/incomplete",
          min_free_bytes: 0,
          free_bytes: 61 * GIB,
          total_bytes: 512 * GIB,
          volume: "incomplete",
          projected_need_bytes: 186 * GIB,
          pause_threshold_bytes: 41 * GIB,
        },
        {
          role: "complete",
          path: "/downloads/complete",
          min_free_bytes: 0,
          free_bytes: 3 * 1024 * GIB,
          total_bytes: 8 * 1024 * GIB,
          volume: "complete",
          projected_need_bytes: 0,
          pause_threshold_bytes: 0,
        },
      ],
      volumes: [volume],
    },
    "GET /api/v1/storage/forecast": {
      start: "2026-01-01T12:00:00Z",
      step_seconds: 60,
      horizon_seconds: 5400,
      speed_bytes_per_sec: 1024,
      volumes: [
        {
          ...volume,
          free_series: [61, 55, 49, 44, 47, 58].map((g) => g * GIB),
          crosses_at: "2026-01-01T12:20:00Z",
        },
      ],
    },
    "GET /api/v1/servers": [
      {
        id: "s1",
        name: "Alpha EU",
        enabled: true,
        role: "primary",
        max_conns: 60,
        quota_bytes: 0,
      },
      {
        id: "s2",
        name: "Charlie block",
        enabled: true,
        role: "fallback",
        max_conns: 40,
        quota_bytes: 500 * GIB,
      },
    ],
    "GET /api/v1/servers/s1/stats": {
      server_id: "s1",
      latency_p95_ms: 38,
      missing_rate: 0.0004,
      throughput_bytes_per_sec: 58 * 1024 * 1024,
      quota_bytes: 0,
      quota_used: 0,
    },
    "GET /api/v1/servers/s2/stats": {
      server_id: "s2",
      latency_p95_ms: 61,
      missing_rate: 0,
      throughput_bytes_per_sec: 1024,
      quota_bytes: 500 * GIB,
      quota_used: 412 * GIB,
    },
    "GET /api/v1/servers/s1/tuning": {
      server_id: "s1",
      tuned: 56,
      ceiling: 60,
      decisions: [],
    },
    "POST /api/v1/jobs/bulk": {
      action: "pause",
      ok: 1,
      failed: 0,
      results: [],
    },
    "PATCH /api/v1/jobs/c": queueJob("c"),
    ...extra,
  };
}

const prefs = {
  theme: "system",
  density: "comfortable",
  time_range: "1h",
  dashboard: { cards: DEFAULT_CARDS },
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

const metrics = {
  time: "2026-01-01T12:00:00Z",
  decoded_bytes_per_sec: 84.2 * 1024 * 1024,
  network_bytes_per_sec: 86.9 * 1024 * 1024,
  articles: { ok: 9982, missing: 18, failed: 0 },
  process: { cpu_cores: 4, worker_cpu_percent: 46 },
  servers: [
    {
      id: "s1",
      name: "Alpha EU",
      enabled: true,
      network_bytes_per_sec: 58 * 1024 * 1024,
      active_connections: 56,
      connection_ceiling: 60,
    },
    {
      id: "s2",
      name: "Charlie block",
      enabled: true,
      network_bytes_per_sec: 1024,
      active_connections: 8,
      connection_ceiling: 40,
    },
  ],
};

const card = (name: string) =>
  screen
    .getAllByText(name)
    .map((e) => e.closest(".gz2-stat"))
    .find(Boolean) as HTMLElement;
const section = (name: string) =>
  screen.getByRole("heading", { name }).closest("section")!;
const bodies = (
  calls: { method: string; path: string; body: unknown }[],
  method: string,
  path: string,
) =>
  calls
    .filter((c) => c.method === method && c.path === path)
    .map((c) => JSON.parse(c.body as string));

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/overview";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

async function ready() {
  await screen.findByRole("heading", { name: "Throughput" });
  act(() => {
    FakeEventSource.last.emit("hello", { seq: 1, gap: false });
    FakeEventSource.last.emit("batch", {
      seq: 2,
      items: [{ topic: "metrics", key: "summary", data: metrics }],
    });
  });
}

describe("Dashboard header and stats", () => {
  // The line under the title is the queue summary: count, bytes left, finish time.
  it("summarises the queue under the title", async () => {
    setup();
    expect(
      await screen.findByText(
        /3 jobs in queue · 2.0 KiB remaining · finishes around/,
      ),
    ).toBeTruthy();
  });

  // Each card must read its own feed: stream metrics, summary, history, tuning.
  it("fills the six stat cards from the metrics, summary and history", async () => {
    // The default layout has three stat cards; the other three are added cards.
    setup({
      "GET /api/v1/me/preferences": {
        ...prefs,
        dashboard: {
          cards: [
            ...prefs.dashboard.cards,
            { id: "running", width: "s", hidden: false },
            { id: "completed", width: "s", hidden: false },
            { id: "health", width: "s", hidden: false },
          ],
        },
      },
    });
    await ready();
    expect(within(card("Download speed")).getByText("84.2")).toBeTruthy();
    expect(
      within(card("Download speed")).getByText(/86.9 MiB\/s on the wire/),
    ).toBeTruthy();
    expect(
      within(card("Remaining")).getByText(/ETA 2m 00s at current speed/),
    ).toBeTruthy();
    const conns = card("Connections");
    expect(within(conns).getByText("64")).toBeTruthy();
    expect(within(conns).getByText("/ 100")).toBeTruthy();
    const post = card("Post-processing");
    expect(within(post).getByText("2")).toBeTruthy();
    expect(within(post).getByText("1 repairing · 1 extracting")).toBeTruthy();
    const done = await waitFor(() => {
      const c = card("Completed today");
      expect(within(c).getByText("7")).toBeTruthy();
      return c;
    });
    expect(within(done).getByText("5.0 GiB · +3 vs. yesterday")).toBeTruthy();
    const health = card("Article health");
    expect(within(health).getByText("99.82")).toBeTruthy();
    expect(within(health).getByText("0.18% missing")).toBeTruthy();
  });
});

describe("Dashboard throughput", () => {
  // The range must reach the series endpoint as a window and step.
  it("asks for the series of the chosen range and labels 7d as the 24 h it can show", async () => {
    const { calls } = setup();
    await ready();
    const asked = () =>
      calls
        .filter((c) => c.path === "/api/v1/metrics/series")
        .map((c) => c.search);
    await waitFor(() => expect(asked()).toContain("?window=3600s&step=60s"));
    const seg = screen.getByRole("radiogroup", { name: "Time range" });
    await userEvent.click(within(seg).getByRole("radio", { name: "6h" }));
    await waitFor(() => expect(asked()).toContain("?window=21600s&step=360s"));
    await userEvent.click(within(seg).getByRole("radio", { name: "7d" }));
    await waitFor(() =>
      expect(asked()).toContain("?window=604800s&step=10080s"),
    );
    await userEvent.click(within(seg).getByRole("radio", { name: "30d" }));
    await waitFor(() =>
      expect(asked()).toContain("?window=2592000s&step=43200s"),
    );
    // The history is no longer clamped to a day.
    expect(screen.queryByText(/telemetry ring keeps/)).toBeNull();
    expect(screen.getByText(/last 30 d/)).toBeTruthy();
  });

  // The per-server volume of the range comes from the tiered series, with the buckets of the range.
  it("shows the downloaded volume per server for the range", async () => {
    const { calls } = setup({
      "GET /api/v1/metrics/series/servers": {
        start: "2026-01-01T11:00:00Z",
        window_seconds: 3600,
        step_seconds: 60,
        points: 2,
        servers: [
          {
            id: "s1",
            decoded_bytes: [GIB, null],
            network_bytes: [GIB, null],
            decoded_bytes_total: 3 * GIB,
            network_bytes_total: 4 * GIB,
          },
          {
            id: "s2",
            decoded_bytes: [0, GIB],
            network_bytes: [0, GIB],
            decoded_bytes_total: GIB,
            network_bytes_total: GIB,
          },
        ],
        decoded_bytes: [GIB, GIB],
        network_bytes: [GIB, GIB],
        decoded_bytes_total: 4 * GIB,
        network_bytes_total: 5 * GIB,
      },
      "GET /api/v1/servers": [
        { id: "s1", name: "Alpha EU" },
        { id: "s2", name: "Charlie block" },
      ],
    });
    await ready();
    const table = await screen.findByRole("table", {
      name: "Volume per server",
    });
    expect(within(table).getByText("3.0 GiB")).toBeTruthy();
    expect(within(table).getAllByText("4.0 GiB").length).toBe(2); // Alpha's wire bytes and the decoded total
    expect(
      calls.some(
        (c) =>
          c.path === "/api/v1/metrics/series/servers" &&
          c.search === "?window=3600s&step=60s",
      ),
    ).toBe(true);
    const seg = screen.getByRole("radiogroup", { name: "Time range" });
    await userEvent.click(within(seg).getByRole("radio", { name: "30d" }));
    await waitFor(() =>
      expect(
        calls.some(
          (c) =>
            c.path === "/api/v1/metrics/series/servers" &&
            c.search === "?window=2592000s&step=86400s",
        ),
      ).toBe(true),
    );
  });

  // GONZBD-223: the speed and the volume of the range are split by protocol, Usenet alone or with others.
  // Fails if the split is not asked for with the range of the chart, mixes the columns of two protocols,
  // or shows an error on a server that has no such route.
  it("splits the speed and the volume by protocol", async () => {
    const { calls } = setup({
      "GET /api/v1/metrics/series/protocols": {
        start: "2026-01-01T11:00:00Z",
        window_seconds: 3600,
        step_seconds: 60,
        points: 2,
        protocols: [
          {
            protocol: "nzb",
            network_bytes_per_sec: [50e6, 50e6],
            decoded_bytes_per_sec: [40 * MIB, 60 * MIB],
            decoded_bytes: [3 * GIB, 1 * GIB],
            network_bytes: [3 * GIB, 1 * GIB],
            decoded_bytes_total: 4 * GIB,
            network_bytes_total: 4 * GIB,
          },
          {
            protocol: "torrent",
            network_bytes_per_sec: [null, 5e6],
            decoded_bytes_per_sec: [null, 10 * MIB],
            decoded_bytes: [null, GIB],
            network_bytes: [null, GIB],
            decoded_bytes_total: GIB,
            network_bytes_total: GIB,
          },
        ],
      },
    });
    await ready();
    const table = await screen.findByRole("table", {
      name: "Speed and volume per protocol",
    });
    const usenet = within(table).getAllByText("Usenet")[0]!.closest("tr")!;
    const torrent = within(table).getAllByText("BitTorrent")[0]!.closest("tr")!;
    expect(within(usenet).getByText("4.0 GiB")).toBeTruthy();
    expect(within(usenet).getByText(/50\.0 MiB\/s/)).toBeTruthy();
    expect(within(torrent).getByText("1.0 GiB")).toBeTruthy();
    expect(within(torrent).getByText(/10\.0 MiB\/s/)).toBeTruthy();
    expect(
      calls.some(
        (c) =>
          c.path === "/api/v1/metrics/series/protocols" &&
          c.search === "?window=3600s&step=60s",
      ),
    ).toBe(true);
  });

  it("shows no protocol split, and no error, when the server has none", async () => {
    setup();
    await ready();
    await screen
      .findByRole("table", { name: "Volume per server" })
      .catch(() => null);
    expect(
      screen.queryByRole("table", { name: "Speed and volume per protocol" }),
    ).toBeNull();
  });

  // A hidden tab's timers are throttled: coming back must refetch at once.
  it("refetches the series when the tab becomes visible again", async () => {
    const { calls } = setup();
    await ready();
    const count = () =>
      calls.filter((c) => c.path === "/api/v1/metrics/series").length;
    const before = count();
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      get: () => "visible",
    });
    act(() => {
      document.dispatchEvent(new Event("visibilitychange"));
    });
    await waitFor(() => expect(count()).toBeGreaterThan(before));
    const afterVisible = count();
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    await waitFor(() => expect(count()).toBeGreaterThan(afterVisible));
  });

  // Between fetches the newest point follows the 2 s digest, and a fetch replaces it: no point twice.
  it("moves the newest point with the stream digest until the next fetch", async () => {
    const live = {
      ...series(60),
      start: "2026-01-01T11:01:00Z",
      network_bytes_per_sec: Array.from({ length: 60 }, () => 1024 * 1024),
      decoded_bytes_per_sec: Array.from({ length: 60 }, () => 1024 * 1024),
      connections: Array.from({ length: 60 }, () => 1),
    };
    let served = live;
    const { calls } = setup({ "GET /api/v1/metrics/series": () => served });
    await ready();
    await waitFor(() =>
      expect(screen.getAllByText("1.0 MiB/s").length).toBeGreaterThan(0),
    ); // the fetched series is in
    // A digest at 12:00:00 lands in the last bucket.
    act(() => {
      FakeEventSource.last.emit("batch", {
        seq: 3,
        items: [
          {
            topic: "metrics",
            key: "summary",
            data: { ...metrics, time: "2026-01-01T12:00:00Z" },
          },
        ],
      });
    });
    const foot = (await screen.findByText(/^Peak/)).parentElement!;
    await waitFor(() =>
      expect(within(foot).getByText("86.9 MiB/s")).toBeTruthy(),
    );
    const fetches = () =>
      calls.filter((c) => c.path === "/api/v1/metrics/series").length;
    // The next fetch brings the server's own data: the live value is gone.
    served = {
      ...live,
      network_bytes_per_sec: Array.from({ length: 60 }, () => 2 * 1024 * 1024),
    };
    const before = fetches();
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      get: () => "visible",
    });
    act(() => {
      document.dispatchEvent(new Event("visibilitychange"));
    });
    await waitFor(() => expect(fetches()).toBeGreaterThan(before));
    await waitFor(() =>
      expect(within(foot).getAllByText("2.0 MiB/s").length).toBeGreaterThan(0),
    );
  });

  // Peak, average and the downloaded total come from the series, skipping gaps.
  it("shows peak, average and downloaded from the series", async () => {
    setup();
    await ready();
    const foot = (await screen.findByText(/^Peak/)).parentElement!;
    expect(within(foot).getByText("40.0 MiB/s")).toBeTruthy();
    expect(within(foot).getByText("24.0 MiB/s")).toBeTruthy();
    // (9+19+38+29+19) MiB/s over 60 s steps.
    expect(within(foot).getByText("6.7 GiB")).toBeTruthy();
    expect(
      screen.getByRole("img", { name: /Network and decoded throughput/ }),
    ).toBeTruthy();
  });

  // GONZBD-134: the line under the chart names the verdict endpoint's limit and links to Diagnostics.
  it("names the bottleneck from the verdict endpoint under the chart", async () => {
    setup({
      "GET /api/v1/diagnostics/verdict": {
        cause: "decode",
        confidence: 0.8,
        confidence_label: "high",
        title: "Likely limit: decode CPU",
        summary: "Decode CPU is at 96% of all cores.",
        idle: false,
        window_seconds: 300,
        samples: 30,
        scores: {},
        evidence: [],
      },
    });
    await ready();
    const link = await screen.findByRole("link", { name: "Decode CPU" });
    expect(link.getAttribute("href")).toContain("diagnostics");
    expect(link.parentElement!.textContent).toBe(
      "Bottleneck Decode CPU (high)",
    );
  });

  // A limit set on the server must be drawn and named.
  it("draws the limit line when a limit is set", async () => {
    setup();
    await ready();
    const legend = (await screen.findByText("Limit")).closest(".az-legend")!;
    expect(within(legend as HTMLElement).getByText("100")).toBeTruthy();
  });
});

describe("Dashboard servers", () => {
  // Tuned connections, latency, missing share and the block quota per server.
  it("lists each server with tuned connections, latency, missing share and quota", async () => {
    setup();
    await ready();
    const sv = section("Servers");
    expect(await within(sv).findByText("Alpha EU")).toBeTruthy();
    expect(within(sv).getByText("Primary")).toBeTruthy();
    expect(within(sv).getByText("Fallback")).toBeTruthy();
    expect(
      await within(sv).findByText("Connections · tuned 56 of 60"),
    ).toBeTruthy();
    expect(within(sv).getByText("38 ms p95 · 0.04% missing")).toBeTruthy();
    expect(
      within(sv).getByText(/Connections · 8 of 40, fills missing articles/),
    ).toBeTruthy();
    expect(within(sv).getByText("Block quota")).toBeTruthy();
    expect(within(sv).getByText("412 GiB / 500 GiB")).toBeTruthy();
    expect(within(sv).getByText("58.0 MiB/s")).toBeTruthy();
  });
});

describe("Dashboard queue", () => {
  // The segmented tabs carry counts from the summary and filter through the query.
  it("filters by tab through the queue query", async () => {
    const { calls } = setup();
    await ready();
    const seg = screen.getByRole("radiogroup", { name: "Filter queue" });
    expect(within(seg).getByRole("radio", { name: "All 3" })).toBeTruthy();
    expect(within(seg).getByRole("radio", { name: "Active 3" })).toBeTruthy();
    await userEvent.click(within(seg).getByRole("radio", { name: "Paused 1" }));
    await waitFor(() =>
      expect(
        calls.some(
          (c) =>
            c.path === "/api/v1/queue" && c.search.includes("state=paused"),
        ),
      ).toBe(true),
    );
  });

  // Bulk buttons stay off without a selection and send the selected ids in one call.
  it("bulk Pause and Move to top act on the selected rows", async () => {
    const { calls } = setup();
    await ready();
    const table = await screen.findByRole("table");
    const pause = screen.getByRole("button", { name: "Pause" });
    expect((pause as HTMLButtonElement).disabled).toBe(true);
    await userEvent.click(within(table).getByLabelText("Select Show b"));
    await userEvent.click(within(table).getByLabelText("Select Show c"));
    expect(screen.getByText(/2 selected/)).toBeTruthy();
    await userEvent.click(pause);
    await userEvent.click(screen.getByRole("button", { name: "Move to top" }));
    await waitFor(() =>
      expect(bodies(calls, "POST", "/api/v1/jobs/bulk")).toEqual([
        { ids: ["b", "c"], action: "pause" },
        { ids: ["b", "c"], action: "move_top" },
      ]),
    );
  });

  // Row actions and drag-to-reorder use the same position the API reports.
  it("row actions pause, resume and reorder by drag", async () => {
    const { calls } = setup({
      "POST /api/v1/jobs/a/pause": queueJob("a"),
      "POST /api/v1/jobs/c/resume": queueJob("c"),
    });
    await ready();
    const table = await screen.findByRole("table");
    await userEvent.click(
      within(table).getByRole("button", { name: "Pause Show a" }),
    );
    await userEvent.click(
      within(table).getByRole("button", { name: "Resume Show c" }),
    );
    await waitFor(() =>
      expect(
        calls.filter(
          (c) => c.path.endsWith("/pause") || c.path.endsWith("/resume"),
        ),
      ).toHaveLength(2),
    );
    const row = (n: string) =>
      within(table).getByRole("link", { name: n }).closest("tr")!;
    const dt = { setData: () => undefined, effectAllowed: "" };
    fireEvent.dragStart(row("Show c"), { dataTransfer: dt });
    fireEvent.dragOver(row("Show b"), { dataTransfer: dt });
    fireEvent.drop(row("Show b"), { dataTransfer: dt });
    await waitFor(() =>
      expect(bodies(calls, "PATCH", "/api/v1/jobs/c")).toEqual([
        { position: 1 },
      ]),
    );
    expect(
      screen.getByRole("link", { name: "Open Downloads (3)" }),
    ).toBeTruthy();
  });

  // The empty queue shows the empty state, not a table of nothing.
  it("shows the empty state for an empty queue", async () => {
    setup({
      "GET /api/v1/queue": queueList([]),
      "GET /api/v1/queue/summary": queueSummary({ total: 0, counts: {} }),
    });
    expect(await screen.findByText("No downloads yet")).toBeTruthy();
  });

  it("shows loading cards before the queue arrives", async () => {
    const api = mockApi(routes());
    vi.stubGlobal("fetch", (u: string, i?: RequestInit) =>
      String(u).includes("/queue")
        ? new Promise(() => undefined)
        : api.fetch(u, i),
    );
    render(<Shell session={session} onLogout={() => undefined} />);
    expect(
      (await screen.findAllByText("Loading the overview…")).length,
    ).toBeGreaterThan(0);
  });
});

describe("Dashboard post-processing and history", () => {
  // Stage chips: done before the current stage, progress on it, outline after.
  it("shows a chip per stage with the repair progress", async () => {
    setup();
    await ready();
    const pp = section("Post-processing");
    expect(await within(pp).findByText("Repairing.Job")).toBeTruthy();
    expect(within(pp).getByText("Verify").className).toContain(
      "az-badge--good",
    );
    expect(within(pp).getByText("Repair 64%").className).toContain(
      "az-badge--info",
    );
    expect(within(pp).getByText("Extract").className).toContain(
      "az-badge--outline",
    );
    expect(within(pp).getByText("Worker CPU")).toBeTruthy();
    expect(within(pp).getByText("46% (0.5 cores)")).toBeTruthy();
  });

  // Worker CPU is percent of one core: 250% on a 4-core box is 2.5 cores, and
  // the bar is full at every core busy (400%), not at 100%.
  it("labels the worker CPU with percent and cores on a multi-core box", async () => {
    setup();
    await ready();
    const pp = section("Post-processing");
    act(() => {
      FakeEventSource.last.emit("batch", {
        seq: 3,
        items: [
          {
            topic: "metrics",
            key: "summary",
            data: {
              ...metrics,
              process: { cpu_cores: 4, worker_cpu_percent: 250 },
            },
          },
        ],
      });
    });
    expect(await within(pp).findByText("250% (2.5 cores)")).toBeTruthy();
    const meter = within(pp).getByRole("meter", { name: "Worker CPU" });
    expect(meter.getAttribute("aria-valuemax")).toBe("400");
    expect(meter.getAttribute("aria-valuenow")).toBe("250");
  });

  // A worker that outlived its job must show: the count is of processes, not
  // of the jobs in repair or extract.
  it("counts the worker processes the server reports, not the jobs", async () => {
    setup();
    await ready();
    const pp = section("Post-processing");
    expect(
      await within(pp).findByText("1 job repairing or extracting"),
    ).toBeTruthy();
    act(() => {
      FakeEventSource.last.emit("batch", {
        seq: 3,
        items: [
          {
            topic: "metrics",
            key: "summary",
            data: {
              ...metrics,
              process: {
                cpu_cores: 4,
                worker_cpu_percent: 80,
                workers_live: 2,
              },
            },
          },
        ],
      });
    });
    expect(
      await within(pp).findByText("2 jobs repairing or extracting"),
    ).toBeTruthy();
  });

  // GONZBD-141: the chip follows the stage progress the stream carries.
  it("moves the stage chip with the stream", async () => {
    setup();
    await ready();
    const pp = section("Post-processing");
    expect(await within(pp).findByText("Repair 64%")).toBeTruthy();
    act(() => {
      FakeEventSource.last.emit("hello", { seq: 1, gap: false });
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "job",
            key: "p",
            data: { job_id: "p", stage: "repair", stage_progress: 0.82 },
          },
        ],
      });
    });
    expect(await within(pp).findByText("Repair 82%")).toBeTruthy();
  });

  it("lists recently finished jobs and why the failed one failed", async () => {
    setup();
    await ready();
    const rf = section("Recently finished");
    expect(await within(rf).findByText("Finished.One")).toBeTruthy();
    expect(within(rf).getByText("Failed")).toBeTruthy();
    expect(
      within(rf).getByText(
        /Broken.Two: 3.1% of the articles are missing everywhere/,
      ),
    ).toBeTruthy();
  });
});

describe("Dashboard storage", () => {
  // The forecast crossing the pause line must raise the warning with the numbers behind it.
  it("warns when the forecast crosses the pause line", async () => {
    setup();
    await ready();
    expect(
      await screen.findByText("The incomplete volume is projected to run low"),
    ).toBeTruthy();
    expect(
      screen.getByText(/has 61.0 GiB free. Intake pauses below 41.0 GiB/),
    ).toBeTruthy();
  });

  it("says intake is paused when the volume is below the floor", async () => {
    setup({
      "GET /api/v1/storage": {
        dirs: [],
        volumes: [{ ...volume, intake_paused: true, free_bytes: 10 * GIB }],
      },
    });
    await ready();
    expect(
      await screen.findByText(
        "Downloads paused: the incomplete volume is low on space",
      ),
    ).toBeTruthy();
  });

  it("shows used space per directory and the forecast with its lowest point", async () => {
    setup();
    await ready();
    const st = section("Storage");
    expect(await within(st).findByText("/downloads/incomplete")).toBeTruthy();
    expect(within(st).getByText("451 GiB / 512 GiB")).toBeTruthy();
    expect(within(st).getByText("5.0 TiB / 8.0 TiB")).toBeTruthy();
    expect(
      within(st).getByText("Free space forecast · incomplete"),
    ).toBeTruthy();
    expect(within(st).getByText("44.0 GiB")).toBeTruthy();
    expect(within(st).getByText(/3.0 GiB above the pause line/)).toBeTruthy();
  });

  // A quiet system has no forecast chart to draw; the section must not break.
  it("Thresholds opens the storage settings", async () => {
    setup();
    await ready();
    await userEvent.click(
      await within(section("Storage")).findByRole("button", {
        name: "Thresholds",
      }),
    );
    expect(window.location.hash).toBe("#/settings/storage");
  });

  // Dry run first, remove only what stays ticked, and show what was freed.
  it("cleans orphaned files: dry run, confirm the list, then apply the chosen paths", async () => {
    const orphan = (path: string, bytes: number) => ({
      path,
      role: "incomplete",
      kind: "dir",
      bytes,
      reason: "no job owns this directory",
    });
    const { calls } = setup({
      "POST /api/v1/storage/cleanup": ({ init }: { init?: RequestInit }) => {
        const body = JSON.parse(init!.body as string);
        return body.dry_run
          ? {
              dry_run: true,
              orphans: [orphan("/inc/old1", 2 * GIB), orphan("/inc/old2", GIB)],
              total_bytes: 3 * GIB,
            }
          : {
              dry_run: false,
              orphans: [],
              total_bytes: 0,
              removed: [orphan("/inc/old1", 2 * GIB)],
              freed_bytes: 2 * GIB,
            };
      },
    });
    await ready();
    await userEvent.click(
      await within(section("Storage")).findByRole("button", {
        name: "Clean orphaned files",
      }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Clean orphaned files",
    });
    expect(await within(dlg).findByText("/inc/old1")).toBeTruthy();
    expect(bodies(calls, "POST", "/api/v1/storage/cleanup")).toEqual([
      { dry_run: true },
    ]);
    await userEvent.click(within(dlg).getByLabelText("Remove /inc/old2"));
    await userEvent.click(
      within(dlg).getByRole("button", { name: /Remove 1 item \(2.0 GiB\)/ }),
    );
    expect(
      await within(dlg).findByText(/Removed 1 item, freed 2.0 GiB/),
    ).toBeTruthy();
    expect(bodies(calls, "POST", "/api/v1/storage/cleanup")[1]).toEqual({
      dry_run: false,
      paths: ["/inc/old1"],
    });
  });

  it("says so when there is nothing to clean", async () => {
    setup({
      "POST /api/v1/storage/cleanup": {
        dry_run: true,
        orphans: [],
        total_bytes: 0,
      },
    });
    await ready();
    await userEvent.click(
      await within(section("Storage")).findByRole("button", {
        name: "Clean orphaned files",
      }),
    );
    expect(await screen.findByText("No orphaned files found.")).toBeTruthy();
  });
});

// One stream state, one figure per quantity: the tab, the top bar, the Dashboard card, the
// Diagnostics pipeline stages and the Servers card all print the same string.
// GONZBD-281: the top cards count every protocol and the sections below them follow the protocols in use.
describe("Dashboard sections per protocol", () => {
  const usenet = { total: 2, enabled: 2, up: 2 };
  const torrent = { mode: "direct", state: "direct", indexers: 0 };
  const byProtocol = (
    rows: { protocol: string; down: number; queued?: number }[],
  ) => ({
    protocols: rows.map((r) => ({
      protocol: r.protocol,
      counts: {
        ...queueSummary().counts,
        downloading: r.down,
        queued: r.queued ?? 0,
      },
      total: r.down + (r.queued ?? 0),
      bytes_total: 1000,
      active_downloads: r.down,
      active_postprocessing: 0,
    })),
  });
  const seeding = {
    total: 2,
    jobs: [
      {
        id: "t1",
        name: "Linux.iso",
        category: "",
        seeding: {
          state: "seeding",
          uploaded_bytes: 3 * GIB,
          size_bytes: 2 * GIB,
          ratio: 1.5,
          seconds: 60,
          started_at: "2026-01-01T00:00:00Z",
          ended_at: null,
          peers: 5,
          ratio_limit: 0,
          minutes_limit: 0,
        },
      },
      {
        id: "t2",
        name: "Other.iso",
        category: "",
        seeding: {
          state: "seeding",
          uploaded_bytes: GIB,
          size_bytes: 2 * GIB,
          ratio: 0.5,
          seconds: 60,
          started_at: "2026-01-01T00:00:00Z",
          ended_at: null,
          peers: 2,
          ratio_limit: 0,
          minutes_limit: 0,
        },
      },
    ],
  };
  const sections = () =>
    [...document.querySelectorAll("[data-section]")].map((e) =>
      e.getAttribute("data-section"),
    );

  function protocolSetup(
    health: Record<string, unknown>,
    queued: { protocol: string; down: number; queued?: number }[],
  ) {
    return setup({
      "GET /api/v1/protocols/health": health,
      "GET /api/v1/queue/protocols": byProtocol(queued),
      "GET /api/v1/seeding": seeding,
    });
  }

  it("with Usenet only shows the Usenet section and no other", async () => {
    protocolSetup({ usenet }, [{ protocol: "nzb", down: 2, queued: 1 }]);
    await ready();
    await waitFor(() => expect(sections()).toEqual(["usenet"]));
    expect(screen.getByRole("heading", { name: "Servers" })).toBeTruthy();
    expect(card("Connections")).toBeTruthy();
    const dl = section("Active downloads");
    expect(within(dl).getByText("Usenet")).toBeTruthy();
    expect(within(dl).queryByText("BitTorrent")).toBeNull();
    await waitFor(() =>
      expect(within(dl).getByText("2 downloading · 1 waiting")).toBeTruthy(),
    );
    expect(screen.queryByText("Peers")).toBeNull();
    // The heading of the section is a link to the page of the protocol.
    expect(
      within(document.querySelector("[data-section=usenet]")!)
        .getByRole("link", { name: "Usenet" })
        .getAttribute("href"),
    ).toBe("#/sources/usenet");
  });

  it("with torrents only shows the BitTorrent section and nothing of Usenet", async () => {
    protocolSetup({ bittorrent: torrent }, [{ protocol: "torrent", down: 1 }]);
    await ready();
    await waitFor(() => expect(sections()).toEqual(["torrent"]));
    // The top cards stay: the speed, the count by protocol and the queue.
    expect(card("Download speed")).toBeTruthy();
    const dl = section("Active downloads");
    expect(within(dl).getByText("BitTorrent")).toBeTruthy();
    expect(within(dl).queryByText("Usenet")).toBeNull();
    expect(screen.queryByRole("heading", { name: "Servers" })).toBeNull();
    expect(screen.queryByText("Connections")).toBeNull();
    // The section: peers, upload, ratio and seeding come from the seeding list.
    await waitFor(() =>
      expect(within(card("Peers")).getByText("7")).toBeTruthy(),
    );
    expect(within(card("Share ratio")).getByText("1.00")).toBeTruthy();
    expect(within(card("Seeding")).getByText("2")).toBeTruthy();
    expect(
      within(card("Upload")).getByText(/4\.0 GiB uploaded in total/),
    ).toBeTruthy();
  });

  it("counts torrents that still download in the peers, the upload and the ratio", async () => {
    setup({
      "GET /api/v1/protocols/health": { bittorrent: torrent },
      "GET /api/v1/queue/protocols": byProtocol([
        { protocol: "torrent", down: 2 },
      ]),
      // Two torrents downloading, none seeding.
      "GET /api/v1/seeding": {
        total: 0,
        jobs: [],
        totals: {
          torrents: 2,
          seeding: 0,
          peers: 9,
          uploaded_bytes: GIB,
          size_bytes: 4 * GIB,
          ratio: 0.25,
        },
      },
    });
    await ready();
    await waitFor(() =>
      expect(within(card("Peers")).getByText("9")).toBeTruthy(),
    );
    expect(within(card("Peers")).getByText(/across 2 torrents/)).toBeTruthy();
    expect(within(card("Peers")).getByText(/0 seeding/)).toBeTruthy();
    expect(within(card("Share ratio")).getByText("0.25")).toBeTruthy();
    expect(
      within(card("Upload")).getByText(/1\.0 GiB uploaded in total/),
    ).toBeTruthy();
    expect(within(card("Seeding")).getByText("0")).toBeTruthy();
  });

  it("with every protocol in use shows a section for each, below the top cards", async () => {
    protocolSetup(
      {
        usenet,
        bittorrent: torrent,
        debrid: { total: 2, valid: 1, invalid: 0, untested: 1 },
        remote_sources: { total: 3, reachable: 2, unreachable: 1, untested: 0 },
        web_sites: { sites: 4 },
      },
      [
        { protocol: "nzb", down: 1 },
        { protocol: "torrent", down: 2 },
        { protocol: "http", down: 3 },
      ],
    );
    await ready();
    await waitFor(() =>
      expect(sections()).toEqual(["usenet", "torrent", "debrid", "web"]),
    );
    // The top cards come before the first section in the page.
    const first = document.querySelector("[data-section]")!;
    const top = document.querySelector("[data-card=downloads]")!;
    expect(
      top.compareDocumentPosition(first) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    const dl = section("Active downloads");
    for (const name of [
      "Usenet",
      "BitTorrent",
      "Debrid",
      "HTTP",
      "Remote files",
    ])
      expect(within(dl).getByText(name)).toBeTruthy();
    await waitFor(() =>
      expect(within(dl).getByText("3 downloading · 0 waiting")).toBeTruthy(),
    );
    // Debrid: the accounts; web and remote: the sources and sites, and links to both pages.
    expect(
      within(card("Account usage")).getByText(
        "1 of 2 accounts valid · 1 not tested",
      ),
    ).toBeTruthy();
    const web = document.querySelector("[data-section=web]") as HTMLElement;
    expect(
      within(web)
        .getByRole("link", { name: "Web and remote" })
        .getAttribute("href"),
    ).toBe("#/sources/web-sites");
    expect(
      within(web)
        .getByRole("link", { name: "Remote sources" })
        .getAttribute("href"),
    ).toBe("#/sources/remote-sources");
    expect(
      within(card("Sources and sites")).getByText(
        "1 unreachable · 4 sites with their own headers or cookie",
      ),
    ).toBeTruthy();
    expect(within(card("Transfers")).getByText("3")).toBeTruthy();
  });

  it("hides the section of a card the user hid, and lists no section without cards", async () => {
    setup({
      "GET /api/v1/protocols/health": { usenet, bittorrent: torrent },
      "GET /api/v1/queue/protocols": byProtocol([]),
      "GET /api/v1/seeding": seeding,
      "GET /api/v1/me/preferences": {
        ...prefs,
        dashboard: {
          cards: prefs.dashboard.cards.map((c) =>
            c.id.startsWith("torrent-") ? { ...c, hidden: true } : c,
          ),
        },
      },
    });
    await ready();
    await waitFor(() => expect(sections()).toEqual(["usenet"]));
  });
});

describe("the same quantity prints the same everywhere", () => {
  it("decoded and wire speed agree on the dashboard, the tab and the top bar", async () => {
    setup();
    await ready();
    await waitFor(() => expect(document.title).toMatch(/^↓ 84\.2 MiB\/s/), {
      timeout: 5000,
    });
    const bar = document.querySelector(".gz-speed")?.textContent ?? "";
    expect(bar).toContain("84.2 MiB/s");
    const dash = card("Download speed").textContent ?? "";
    expect(dash).toContain("84.2");
    expect(dash).toContain("86.9 MiB/s on the wire");
    // The servers panel prints the per-server digest rate with the same formatter.
    expect(await screen.findByText("58.0 MiB/s")).toBeTruthy();
  });
});

// The tab title, the top bar and the Dashboard card are three readers of one figure: the engine's
// decoded rate from the telemetry digest, or the job sum once that digest is older than 6 s.
// Last in the file: its stale test moves the clock, which the title throttle remembers.
describe("one download speed everywhere", () => {
  const MIB = 1024 * 1024;
  const job = (speed: number) => ({
    topic: "job",
    key: "a",
    data: { JobID: "a", BytesDone: 1, BytesTotal: 9, Speed: speed },
  });
  const shown = () => ({
    tab: document.title,
    bar: document.querySelector(".gz-speed")?.textContent ?? "",
    card: card("Download speed").querySelector(".gz2-stat__value")?.textContent,
  });
  afterEach(() => vi.restoreAllMocks());

  it("shows the digest rate in the tab, the top bar and the card, not the job sum", async () => {
    setup();
    await ready();
    act(() =>
      FakeEventSource.last.emit("batch", { seq: 3, items: [job(82.5 * MIB)] }),
    );
    await waitFor(() => expect(document.title).toMatch(/^↓ 84\.2 MiB\/s/), {
      timeout: 5000,
    });
    expect(shown().bar).toContain("84.2 MiB/s");
    expect(within(card("Download speed")).getByText("84.2")).toBeTruthy();
  });

  it("shows nothing downloaded while paused on all three", async () => {
    setup();
    await ready();
    act(() =>
      FakeEventSource.last.emit("batch", {
        seq: 3,
        items: [
          {
            topic: "queue.summary",
            key: "global",
            data: queueSummary({
              downloads_paused: true,
              counts: { ...queueSummary().counts, downloading: 1 },
            }),
          },
        ],
      }),
    );
    await waitFor(() => expect(document.title).toMatch(/^⏸ Paused/), {
      timeout: 5000,
    });
    expect(shown().bar).not.toContain("84.2");
    expect(within(card("Download speed")).queryByText("84.2")).toBeNull();
  });

  // Last: it moves the clock forward, which the title throttle remembers.
  it("falls back to the job sum on all three when the digest is stale", async () => {
    setup();
    await ready();
    const real = Date.now();
    vi.spyOn(Date, "now").mockReturnValue(real + 7000);
    act(() =>
      FakeEventSource.last.emit("batch", { seq: 3, items: [job(2 * MIB)] }),
    );
    await waitFor(() => expect(document.title).toMatch(/^↓ 2\.0 MiB\/s/), {
      timeout: 5000,
    });
    await waitFor(() => expect(shown().bar).toContain("2.0 MiB/s"));
    expect(within(card("Download speed")).getByText("2.0")).toBeTruthy();
  });
});

describe("Dashboard density", () => {
  const queueLimit = (calls: { path: string; search?: string }[]) =>
    calls
      .filter((c) => c.path === "/api/v1/queue")
      .map((c) => new URLSearchParams(c.search).get("limit"));

  it("asks for eight queue rows at the comfortable density", async () => {
    const { calls } = setup();
    await ready();
    await waitFor(() => expect(queueLimit(calls)).toContain("8"));
  });

  it("asks for five queue rows at the compact density, so the Overview fits one screen", async () => {
    const { calls } = setup({
      "GET /api/v1/me/preferences": { ...prefs, density: "compact" },
    });
    await ready();
    await waitFor(() => expect(queueLimit(calls)).toContain("5"));
    // The first request goes out before the preferences arrive; the last one follows them.
    expect(
      queueLimit(calls)
        .filter((l) => l === "5" || l === "8")
        .at(-1),
    ).toBe("5");
  });
});
