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
import { formatFixed, formatNumber, formatPercent } from "../format.ts";
import { Shell } from "../shell/Shell.tsx";
import { idleStatus, queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import {
  axisLabels,
  durationLabel,
  limitSeries,
  rangeBounds,
  volumeCsv,
} from "./model.ts";

const GIB = 1024 ** 3;
const TIB = 1024 * GIB;

const days = ["2026-11-12", "2026-11-13", "2026-11-14", "2026-11-15"];

const volume = (by: "server" | "category" | "protocol" = "server") => ({
  from: "2026-11-12",
  to: "2026-11-15",
  bucket: "day",
  by,
  buckets: days,
  totals: [300 * GIB, 260 * GIB, 0, 320 * GIB],
  series:
    by === "server"
      ? [
          {
            key: "s1",
            label: "Alpha EU",
            values: [200 * GIB, 180 * GIB, 0, 220 * GIB],
            missing_rate: [0.0005, 0.0004, null, 0.0006],
            missing_rate_total: 0.0005,
            total: 600 * GIB,
          },
          {
            key: "s3",
            label: "Charlie block",
            fallback: true,
            values: [100 * GIB, 80 * GIB, 0, 100 * GIB],
            missing_rate: [0.007, 0.0071, null, 0.0069],
            missing_rate_total: 0.0071,
            total: 280 * GIB,
          },
        ]
      : by === "protocol"
        ? [
            {
              key: "nzb",
              label: "nzb",
              values: [300 * GIB, 260 * GIB, 0, 220 * GIB],
              total: 780 * GIB,
            },
            {
              key: "torrent",
              label: "torrent",
              values: [0, 0, 0, 100 * GIB],
              total: 100 * GIB,
            },
          ]
        : [
            {
              key: "movies",
              label: "movies",
              values: [300 * GIB, 260 * GIB, 0, 320 * GIB],
              total: 880 * GIB,
            },
          ],
});

// GONZBD-223: bytes and jobs per protocol. Only Usenet has data today; the structure is per protocol.
const protocols = (rows: "usenet" | "both" = "usenet") => ({
  from: "2026-11-12",
  to: "2026-12-11",
  protocols:
    rows === "usenet"
      ? [
          {
            protocol: "nzb",
            bytes: 9.8 * TIB,
            jobs: 1284,
            succeeded: 1261,
            failed: 23,
            success_rate: 1261 / 1284,
          },
        ]
      : [
          {
            protocol: "nzb",
            bytes: 9 * TIB,
            jobs: 1000,
            succeeded: 990,
            failed: 10,
            success_rate: 0.99,
          },
          {
            protocol: "torrent",
            bytes: 0.5 * TIB,
            jobs: 284,
            succeeded: 271,
            failed: 13,
            success_rate: 271 / 284,
          },
          {
            protocol: "debrid",
            bytes: 0,
            jobs: 0,
            succeeded: 0,
            failed: 0,
            success_rate: null,
          },
        ],
});

const heat = Array.from({ length: 7 }, (_, d) =>
  Array.from({ length: 24 }, (_, h) => (h < 6 ? 80 - d : h === 12 ? null : 12)),
);

function routes(extra: Record<string, unknown> = {}) {
  return {
    "GET /api/v1/status": idleStatus,
    "GET /api/v1/queue": queueList([]),
    "GET /api/v1/queue/summary": queueSummary(),
    "GET /api/v1/servers": [],
    "GET /api/v1/stats/summary": {
      from: "2026-11-12",
      to: "2026-12-11",
      bytes: 9.8 * TIB,
      previous_bytes: 8.6 * TIB,
      jobs: 1284,
      succeeded: 1261,
      failed: 23,
      success_rate: 1261 / 1284,
      avg_mbps: 71.4,
      repaired: 117,
      articles: 100000,
      fallback_articles: 410,
      fallback_bytes: 38 * GIB,
      fallback_share: 0.0041,
    },
    "GET /api/v1/stats/volume": ({ url }: { url: URL }) => {
      const by = url.searchParams.get("by");
      return volume(by === "category" || by === "protocol" ? by : "server");
    },
    "GET /api/v1/stats/protocols": protocols(),
    "GET /api/v1/stats/heatmap": {
      from: "2026-11-12",
      to: "2026-12-11",
      cells: heat,
      max_mbps: 80,
      mean_mbps: 71.4,
      samples: 5000,
    },
    "GET /api/v1/stats/durations": {
      total: 1284,
      buckets: [
        { min_minutes: 0, max_minutes: 2, jobs: 210 },
        { min_minutes: 2, max_minutes: 5, jobs: 318 },
        { min_minutes: 5, max_minutes: 10, jobs: 284 },
        { min_minutes: 10, max_minutes: 20, jobs: 241 },
        { min_minutes: 20, max_minutes: 40, jobs: 129 },
        { min_minutes: 40, max_minutes: 60, jobs: 54 },
        { min_minutes: 60, max_minutes: 120, jobs: 31 },
        { min_minutes: 120, max_minutes: 360, jobs: 12 },
        { min_minutes: 360, max_minutes: null, jobs: 5 },
      ],
    },
    "GET /api/v1/stats/failures": {
      total: 23,
      reasons: [
        { reason: "missing_articles", jobs: 12 },
        { reason: "password", jobs: 5 },
        { reason: "nzb_fetch", jobs: 3 },
        { reason: "no_space", jobs: 2 },
        { reason: "cancelled", jobs: 1 },
      ],
    },
    "GET /api/v1/stats/categories": {
      categories: [
        {
          category: "movies",
          label: "movies",
          bytes: 6.1 * TIB,
          share: 0.62,
          jobs: 412,
          succeeded: 408,
          failed: 4,
          success_rate: 0.991,
        },
        {
          category: "tv",
          label: "tv",
          bytes: 2 * TIB,
          share: 0.21,
          jobs: 688,
          succeeded: 674,
          failed: 14,
          success_rate: 0.98,
        },
        {
          category: "",
          label: "uncategorized",
          bytes: 0.1 * TIB,
          share: 0.01,
          jobs: 0,
          succeeded: 0,
          failed: 0,
          success_rate: null,
        },
      ],
    },
    "GET /api/v1/stats/cost": {
      available: false,
      note: "No server has a price yet",
      currency: null,
      total_cost: null,
      servers: [
        {
          server_id: "s3",
          name: "Charlie block",
          fallback: true,
          bytes: 38 * GIB,
          cost: null,
        },
      ],
      months: [],
      quota: [
        {
          server_id: "s3",
          name: "Charlie block",
          fallback: true,
          quota_bytes: 500 * GIB,
          used_bytes: 412 * GIB,
          daily_rate_bytes: 1.3 * GIB,
          days_left: 67.7,
          runs_out: "2027-02-18",
        },
      ],
    },
    ...extra,
  };
}

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

const section = (name: string) =>
  screen.getByRole("heading", { name }).closest("section")!;
const card = (name: string) =>
  screen
    .getAllByText(name)
    .map((e) => e.closest(".az-stat"))
    .find(Boolean) as HTMLElement;

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/statistics";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Statistics screen", () => {
  it("shows the headline numbers of the range", async () => {
    // Fails if a card reads the wrong summary field or loses its comparison with the previous range.
    setup();
    await screen.findByRole("heading", { name: "Statistics", level: 1 });
    await within(await waitFor(() => card("Downloaded"))).findByText("9.8");
    expect(within(card("Downloaded")).getByText("TiB")).toBeTruthy();
    expect(within(card("Downloaded")).getByText("+14%")).toBeTruthy();
    expect(
      within(card("Downloaded")).getByText("vs. previous 30 days"),
    ).toBeTruthy();
    expect(within(card("Jobs finished")).getByText("1,284")).toBeTruthy();
    expect(
      within(card("Jobs finished")).getByText("98.2% succeeded"),
    ).toBeTruthy();
    expect(within(card("Average speed")).getByText("68.1")).toBeTruthy();
  });

  // GONZBD-282: the cards of the page count every protocol; repair, fallback, the missing articles per
  // server and the block quota are Usenet's and sit in the Usenet section.
  // Fails if a Usenet-only card is drawn outside the Usenet section, or without Usenet.
  it("shows the Usenet-only cards in the Usenet section and nowhere else", async () => {
    setup({
      "GET /api/v1/protocols/health": {
        usenet: { total: 2, enabled: 2, up: 2 },
        bittorrent: { mode: "direct", state: "direct", indexers: 0 },
      },
    });
    const usenet = await waitFor(() => {
      const el = document.querySelector<HTMLElement>("[data-section=usenet]");
      expect(el).toBeTruthy();
      return el!;
    });
    expect(
      within(usenet).getByRole("link", { name: "Usenet" }).getAttribute("href"),
    ).toBe("#/sources/usenet");
    expect(
      within(
        within(usenet)
          .getByText("Saved by repair")
          .closest(".az-stat") as HTMLElement,
      ).getByText("117"),
    ).toBeTruthy();
    expect(within(card("Fallback used")).getByText("0.41")).toBeTruthy();
    expect(
      within(card("Fallback used")).getByText(
        /38\.0 GiB from fallback servers/,
      ),
    ).toBeTruthy();
    for (const name of [
      "Saved by repair",
      "Fallback used",
      "Missing articles by server",
      "Quota forecast",
    ]) {
      const el = screen.getByText(name, { selector: "span, h2" });
      expect(el.closest("[data-section=usenet]"), name).toBeTruthy();
    }
    // The cards of every protocol stay outside it.
    for (const name of ["Downloaded", "Jobs finished", "Average speed"])
      expect(card(name).closest("[data-section=usenet]"), name).toBeNull();
    expect(section("By protocol").closest("[data-section=usenet]")).toBeNull();
    expect(section("Daily volume").closest("[data-section=usenet]")).toBeNull();
  });

  it("has no Usenet section and no split by server without Usenet", async () => {
    setup({
      "GET /api/v1/protocols/health": {
        bittorrent: { mode: "direct", state: "direct", indexers: 0 },
      },
      "GET /api/v1/stats/protocols": protocols("both"),
    });
    const vol = await waitFor(() => section("Daily volume"));
    await within(section("By protocol")).findByText("BitTorrent");
    expect(document.querySelector("[data-section=usenet]")).toBeNull();
    for (const name of [
      "Saved by repair",
      "Fallback used",
      "Missing articles by server",
      "Quota forecast",
    ])
      expect(screen.queryByText(name)).toBeNull();
    expect(within(vol).queryByRole("radio", { name: "Server" })).toBeNull();
    expect(within(vol).getByRole("radio", { name: "Protocol" })).toBeTruthy();
  });

  // Volume, jobs and success rate of every protocol, for each range of the picker.
  // Fails if a range does not ask for its own days or the table keeps the figures of another range.
  it("shows volume, jobs and success rate per protocol for every range", async () => {
    const per = (from: string) => {
      const n = Number(from.slice(-2)) + Number(from.slice(5, 7));
      return {
        from,
        to: "2026-12-11",
        protocols: [
          {
            protocol: "nzb",
            bytes: n * GIB,
            jobs: n,
            succeeded: n - 1,
            failed: 1,
            success_rate: (n - 1) / n,
          },
          {
            protocol: "torrent",
            bytes: 2 * n * GIB,
            jobs: 2 * n,
            succeeded: 2 * n,
            failed: 0,
            success_rate: 1,
          },
        ],
      };
    };
    const api = setup({
      "GET /api/v1/stats/protocols": ({ url }: { url: URL }) =>
        per(url.searchParams.get("from")!),
    });
    await within(await waitFor(() => section("By protocol"))).findByText(
      "BitTorrent",
    );
    for (const range of ["7d", "30d", "90d", "1y", "All"] as const) {
      await userEvent.click(screen.getByRole("radio", { name: range }));
      const { from, to } = rangeBounds(range);
      await waitFor(() =>
        expect(
          api.calls.some(
            (c) =>
              c.path === "/api/v1/stats/protocols" &&
              c.search === `?from=${from}&to=${to}`,
          ),
        ).toBe(true),
      );
      const n = Number(from.slice(-2)) + Number(from.slice(5, 7));
      await waitFor(() => {
        const t = section("By protocol");
        const nzb = within(t).getByText("Usenet").closest("tr")!;
        const tor = within(t).getByText("BitTorrent").closest("tr")!;
        expect(within(nzb).getByText(`${n}.0 GiB`)).toBeTruthy();
        expect(within(nzb).getByText(formatNumber(n))).toBeTruthy();
        expect(
          within(nzb).getByText(`${formatFixed(((n - 1) / n) * 100, 1)}%`),
        ).toBeTruthy();
        expect(within(tor).getByText(formatPercent(1, 1))).toBeTruthy();
        expect(within(tor).getByText(formatNumber(2 * n))).toBeTruthy();
      });
    }
  });

  it("asks for the chosen range and bucket when the range picker changes", async () => {
    // Fails if the picker does not reload every panel with the new from, to and bucket.
    const api = setup();
    await screen.findByText("Daily volume");
    await userEvent.click(screen.getByRole("radio", { name: "90d" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.path === "/api/v1/stats/volume" &&
            c.search.includes("bucket=week"),
        ),
      ).toBe(true),
    );
    const last = api.calls
      .filter((c) => c.path === "/api/v1/stats/summary")
      .at(-1)!;
    const q = new URLSearchParams(last.search);
    const from = new Date(q.get("from")!);
    const to = new Date(q.get("to")!);
    expect(Math.round((to.getTime() - from.getTime()) / 86400000)).toBe(89);
    await userEvent.click(screen.getByRole("radio", { name: "All" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.path === "/api/v1/stats/volume" &&
            c.search.includes("bucket=month"),
        ),
      ).toBe(true),
    );
  });

  it("stacks the volume by server with a legend and splits it by category on request", async () => {
    // Fails if the legend loses a server or the category split does not ask the API for it.
    const api = setup();
    // The split starts by protocol; the Usenet servers are one choice of the picker.
    const first = await waitFor(() => section("Daily volume"));
    await userEvent.click(within(first).getByRole("radio", { name: "Server" }));
    const vol = await waitFor(() => {
      const v = section("Daily volume");
      expect(within(v).getByText("Alpha EU")).toBeTruthy();
      return v;
    });
    expect(within(vol).getByText("Alpha EU")).toBeTruthy();
    expect(within(vol).getByText("Charlie block")).toBeTruthy();
    expect(within(vol).getByText("Volume per day, by server")).toBeTruthy();
    expect(
      within(vol).getByRole("img", {
        name: /Alpha EU 600 GiB, Charlie block 280 GiB/,
      }),
    ).toBeTruthy();
    await userEvent.click(within(vol).getByRole("radio", { name: "Category" }));
    await within(vol).findByText("Volume per day, by category");
    await waitFor(() =>
      expect(within(section("Daily volume")).getByText("movies")).toBeTruthy(),
    );
    expect(api.calls.some((c) => c.search.includes("by=category"))).toBe(true);
  });

  it("charts the missing share per server with its overall rate", async () => {
    // Fails if a server's overall missing rate is not in the legend or the panel is empty with data.
    setup();
    const p = await waitFor(() => section("Missing articles by server"));
    expect(within(p).getByText("0.05%")).toBeTruthy();
    expect(within(p).getByText("0.71%")).toBeTruthy();
    expect(
      within(p).getByRole("img", { name: /reported missing/ }),
    ).toBeTruthy();
  });

  it("lists categories with share, volume, jobs and success rate", async () => {
    // Fails if a category column shows the wrong field or a missing rate is not an em dash.
    setup();
    const t = await waitFor(() => section("By category"));
    const row = within(t).getByText("movies").closest("tr")!;
    expect(within(row).getByText("62%")).toBeTruthy();
    expect(within(row).getByText("6.1 TiB")).toBeTruthy();
    expect(within(row).getByText("412")).toBeTruthy();
    expect(within(row).getByText("99.1%")).toBeTruthy();
    const none = within(t).getByText("uncategorized").closest("tr")!;
    expect(within(none).getByText("—")).toBeTruthy();
  });

  // GONZBD-223: the screen is split by protocol, with only Usenet data today and with more protocols.
  // Fails if the per-protocol panel is missing, mixes the columns of two protocols, or the volume
  // chart cannot be split by protocol.
  it("shows the use per protocol, Usenet alone and next to other protocols", async () => {
    const only = setup();
    const t = await waitFor(() => section("By protocol"));
    const usenet = within(t).getByText("Usenet").closest("tr")!;
    expect(within(usenet).getByText("100%")).toBeTruthy();
    expect(within(usenet).getByText("9.8 TiB")).toBeTruthy();
    expect(within(usenet).getByText("1,284")).toBeTruthy();
    expect(within(usenet).getByText("98.2%")).toBeTruthy();
    expect(within(t).getAllByRole("row")).toHaveLength(2); // the head and Usenet
    expect(only.calls.some((c) => c.path === "/api/v1/stats/protocols")).toBe(
      true,
    );
    cleanup();
    vi.unstubAllGlobals();
    FakeEventSource.reset();
    vi.stubGlobal("EventSource", FakeEventSource);
    setup({ "GET /api/v1/stats/protocols": protocols("both") });
    const both = await waitFor(() => {
      const el = section("By protocol");
      expect(within(el).getByText("BitTorrent")).toBeTruthy();
      return el;
    });
    const nzbRow = within(both).getByText("Usenet").closest("tr")!;
    const torrentRow = within(both).getByText("BitTorrent").closest("tr")!;
    expect(within(nzbRow).getByText("9.0 TiB")).toBeTruthy();
    expect(within(nzbRow).getByText("95%")).toBeTruthy();
    expect(within(torrentRow).getByText("512 GiB")).toBeTruthy();
    expect(within(torrentRow).getByText("5%")).toBeTruthy();
    expect(within(torrentRow).getByText("95.4%")).toBeTruthy();
    const idle = within(both).getByText("Debrid").closest("tr")!;
    expect(within(idle).getByText("—")).toBeTruthy();
  });

  it("splits the daily volume by protocol on request", async () => {
    const api = setup();
    const vol = await waitFor(() => section("Daily volume"));
    await userEvent.click(within(vol).getByRole("radio", { name: "Protocol" }));
    await within(vol).findByText("Volume per day, by protocol");
    await waitFor(() =>
      expect(
        within(section("Daily volume")).getByText("BitTorrent"),
      ).toBeTruthy(),
    );
    expect(within(section("Daily volume")).getByText("Usenet")).toBeTruthy();
    expect(api.calls.some((c) => c.search.includes("by=protocol"))).toBe(true);
  });

  // GONZBD-242: use per user, for the range the picker shows.
  // Fails if a user's bytes, allowance or counts are in the wrong column, or the range is not asked for.
  it("shows the use per user", async () => {
    const api = setup({
      "GET /api/v1/stats/users": {
        from: "2026-11-12",
        to: "2026-12-11",
        users: [
          {
            user_id: 2,
            username: "alice",
            bytes: 5 * GIB,
            period: "week",
            allowance: 10 * GIB,
            completed: 7,
            failed: 2,
          },
          {
            user_id: 0,
            bytes: GIB,
            allowance: 0,
            completed: 1,
            failed: 0,
          },
        ],
      },
    });
    const p = await waitFor(() => section("Use per user"));
    const alice = within(p).getByText("alice").closest("tr")!;
    expect(within(alice).getByText("5.0 GiB")).toBeTruthy();
    expect(within(alice).getByText("10.0 GiB per week")).toBeTruthy();
    expect(within(alice).getByText("7")).toBeTruthy();
    const sys = within(p).getByText("System").closest("tr")!;
    expect(within(sys).getByText("None")).toBeTruthy();
    expect(
      api.calls.some(
        (c) =>
          c.path === "/api/v1/stats/users" &&
          /from=\d{4}-\d\d-\d\d&to=/.test(c.search),
      ),
    ).toBe(true);
  });

  it("draws the heatmap, the duration histogram and the failures by reason", async () => {
    // Fails if a panel renders from the wrong endpoint or a reason code has no sentence.
    setup();
    const h = await waitFor(() => section("When downloads run"));
    expect(
      within(h).getByRole("img", { name: /68\.1 MiB\/s overall/ }),
    ).toBeTruthy();
    expect(h.querySelectorAll('[title$="MiB/s"]').length).toBe(7 * 23);
    expect(h.querySelector('[title="Mon 00:00 · 76.3 MiB/s"]')).toBeTruthy();
    expect(h.querySelector('[title="Mon 12:00 · idle"]')).toBeTruthy();

    const d = section("Time to done");
    expect(within(d).getByText("318")).toBeTruthy();
    expect(within(d).getByText("2–5")).toBeTruthy();
    expect(within(d).getByText(">6 h")).toBeTruthy();

    const f = section("Why jobs failed");
    expect(within(f).getByText("23 failures in range")).toBeTruthy();
    expect(within(f).getByText("Too many missing articles")).toBeTruthy();
    expect(
      within(f).getByText("Archive password wrong or missing"),
    ).toBeTruthy();
    expect(within(f).getByText("Cancelled")).toBeTruthy();
  });

  it("forecasts the quota and says why cost is missing", async () => {
    // Fails if the forecast ignores the days left or a null cost is shown as a price.
    setup();
    const q = await waitFor(() => section("Quota forecast"));
    expect(within(q).getByText("412 GiB of 500 GiB used")).toBeTruthy();
    expect(within(q).getByText("82%")).toBeTruthy();
    expect(within(q).getByText("68 days")).toBeTruthy();
    expect(within(q).getByText("18 Feb 2027")).toBeTruthy();
    expect(within(q).queryByText(/Fallback cost this month/)).toBeNull();
    expect(within(q).getByText("No cost yet")).toBeTruthy();
  });

  it("shows the fallback cost this month once a server has a price", async () => {
    // Fails if a priced fallback server's cost is not formatted in its currency.
    setup({
      "GET /api/v1/stats/cost": {
        available: true,
        currency: "USD",
        total_cost: 1.24,
        servers: [
          {
            server_id: "s3",
            name: "Charlie block",
            fallback: true,
            bytes: 38 * GIB,
            cost: 1.24,
            currency: "USD",
            per: "block",
          },
        ],
        months: [],
        quota: [
          {
            server_id: "s3",
            name: "Charlie block",
            fallback: true,
            quota_bytes: 500 * GIB,
            used_bytes: 412 * GIB,
            daily_rate_bytes: GIB,
            days_left: 88,
            runs_out: "2027-03-10",
          },
        ],
      },
    });
    const q = await waitFor(() => section("Quota forecast"));
    await within(q).findByText("$1.24");
    expect(within(q).queryByText("No cost yet")).toBeNull();
  });

  it("names the most expensive job and says how to lower block use", async () => {
    // Fails if the quota card leaves out the most expensive job, drops the
    // measured recommendation, or shows a recommendation when there is none.
    const priced = (advice: unknown) => ({
      "GET /api/v1/stats/cost": {
        available: true,
        currency: "USD",
        total_cost: 1.24,
        top_job: {
          id: "job-9",
          name: "Sprite.Fright.2160p",
          cost: 0.28,
          currency: "USD",
          bytes: 8 * GIB,
        },
        block_advice: advice,
        servers: [
          {
            server_id: "s3",
            name: "Charlie block",
            fallback: true,
            bytes: 38 * GIB,
            cost: 1.24,
            currency: "USD",
            per: "block",
          },
        ],
        months: [],
        quota: [
          {
            server_id: "s3",
            name: "Charlie block",
            fallback: true,
            quota_bytes: 500 * GIB,
            used_bytes: 412 * GIB,
            daily_rate_bytes: 1.3 * GIB,
            days_left: 67.7,
            runs_out: "2027-02-18",
          },
        ],
      },
    });
    setup(
      priced({
        kind: "raise_connections",
        server_id: "s2",
        name: "Bravo US",
        share: 0.61,
        lookups: 400,
        pushed: 244,
        connections: 40,
        suggested_connections: 60,
        message:
          "Raise Bravo US to 60 connections: 61% of block lookups were for articles Bravo US had but timed out on.",
      }),
    );
    const q = await waitFor(() => section("Quota forecast"));
    await within(q).findByText("$0.28");
    const link = within(q).getByRole("link", { name: "most expensive job" });
    expect(link.getAttribute("href")).toBe("#/job/job-9");
    expect(link.getAttribute("title")).toBe("Sprite.Fright.2160p");
    const tip = within(q).getByText("Lower block use").closest("[role=note]")!;
    expect(tip.textContent).toContain(
      "Raise Bravo US to 60 connections: 61% of block lookups were for articles Bravo US had but timed out on.",
    );
  });

  it("shows no block advice when none was measured", async () => {
    // Fails if the card invents a recommendation or a most expensive job.
    setup();
    const q = await waitFor(() => section("Quota forecast"));
    await within(q).findByText("No cost yet");
    expect(within(q).queryByText("Lower block use")).toBeNull();
    expect(within(q).queryByText("most expensive job")).toBeNull();
  });

  it("explains empty panels instead of drawing nothing", async () => {
    // Fails if a fresh install shows blank charts with no hint why.
    setup({
      "GET /api/v1/stats/volume": ({ url }: { url: URL }) => ({
        ...volume(),
        by: url.searchParams.get("by"),
        totals: [0, 0, 0, 0],
        series: [],
      }),
      "GET /api/v1/stats/heatmap": {
        cells: heat,
        max_mbps: 0,
        mean_mbps: null,
        samples: 0,
      },
      "GET /api/v1/stats/durations": { total: 0, buckets: [] },
      "GET /api/v1/stats/failures": { total: 0, reasons: [] },
      "GET /api/v1/stats/categories": { categories: [] },
      "GET /api/v1/stats/cost": {
        available: false,
        currency: null,
        total_cost: null,
        servers: [],
        months: [],
        quota: [],
      },
    });
    await screen.findByText("Nothing was downloaded in this range.");
    expect(
      screen.getByText(/No article results have been counted/),
    ).toBeTruthy();
    expect(screen.getByText(/No speed samples in this range/)).toBeTruthy();
    expect(screen.getByText("No jobs completed in this range.")).toBeTruthy();
    expect(
      screen.getByText("No job failed or was cancelled in this range."),
    ).toBeTruthy();
    expect(screen.getByText("No jobs finished in this range.")).toBeTruthy();
    expect(screen.getByText(/No server has a quota/)).toBeTruthy();
  });

  it("offers a retry when the statistics cannot be loaded", async () => {
    // Fails if an API error leaves a blank page.
    let fail = true;
    setup({
      "GET /api/v1/stats/summary": () =>
        fail
          ? new Response(
              JSON.stringify({ error: "statistics are not available" }),
              { status: 501 },
            )
          : routes()["GET /api/v1/stats/summary"],
    });
    await screen.findByText("Could not load the statistics");
    expect(screen.getByText(/statistics are not available/)).toBeTruthy();
    fail = false;
    await userEvent.click(screen.getByRole("button", { name: "Retry" }));
    await screen.findByText("Daily volume");
  });

  it("exports the volume as CSV", async () => {
    // Fails if Export downloads nothing or a wrong file name.
    const create = vi.fn(() => "blob:x");
    const revoke = vi.fn();
    vi.stubGlobal(
      "URL",
      Object.assign(URL, { createObjectURL: create, revokeObjectURL: revoke }),
    );
    setup();
    await screen.findByText("Daily volume");
    await userEvent.click(screen.getByRole("button", { name: "Export" }));
    expect(create).toHaveBeenCalledTimes(1);
    expect(revoke).toHaveBeenCalledWith("blob:x");
  });
});

describe("statistics model", () => {
  it("labels the axis, durations and CSV", () => {
    expect(axisLabels(days, "day")).toEqual([
      "12 Nov",
      "13 Nov",
      "14 Nov",
      "15 Nov",
    ]);
    expect(axisLabels(["2026-11-01", "2026-12-01"], "month")).toEqual([
      "Nov 2026",
      "Dec 2026",
    ]);
    expect(durationLabel(0, 2)).toBe("<2");
    expect(durationLabel(60, 120)).toBe("1–2 h");
    expect(durationLabel(360, null)).toBe(">6 h");
    const v = volume() as Parameters<typeof volumeCsv>[0];
    expect(volumeCsv(v).split("\n")[0]).toBe(
      "day,Alpha EU,Charlie block,total",
    );
  });

  it("keeps five series and folds the rest into Other", () => {
    const s = Array.from({ length: 8 }, (_, i) => ({
      key: `k${i}`,
      label: `S${i}`,
      values: [i, 1],
      total: i + 1,
    }));
    const out = limitSeries(s);
    expect(out.map((x) => x.label)).toEqual([
      "S0",
      "S1",
      "S2",
      "S3",
      "S4",
      "Other",
    ]);
    expect(out[5]!.values).toEqual([5 + 6 + 7, 3]);
  });

  it("covers the range ending today, and 13 months for All", () => {
    const now = new Date(2026, 11, 12);
    expect(rangeBounds("7d", now)).toMatchObject({
      from: "2026-12-06",
      to: "2026-12-12",
      bucket: "day",
    });
    expect(rangeBounds("All", now)).toMatchObject({
      from: "2025-11-12",
      bucket: "month",
    });
  });
});

const band = (
  name: string,
  found: number,
  missing: number,
  unique = 0,
  fill = 0,
) => ({
  band: name,
  found,
  missing,
  errors: 0,
  success_rate: found + missing ? found / (found + missing) : null,
  fill_lookups: fill,
  unique,
});

const providers = (suggest: boolean) => ({
  from: "2026-11-12",
  to: "2026-12-11",
  bands: ["lt_1d", "lt_7d", "lt_30d", "lt_1y", "lt_3y", "older"],
  articles: 1_250_000,
  min_samples: 100,
  thresholds: {
    min_fill_lookups: 200,
    min_articles: 10000,
    share_below: 0.001,
  },
  servers: [
    {
      server_id: "s1",
      name: "Alpha EU",
      fallback: false,
      configured: true,
      enabled: true,
      unique_share: 0,
      suggest_drop: false,
      total: band("", 1_240_000, 10_000),
      bands: [
        band("lt_1d", 900_000, 1000),
        band("lt_7d", 200_000, 2000),
        band("lt_30d", 100_000, 3000),
        band("lt_1y", 30_000, 2000),
        band("lt_3y", 9_000, 1500),
        band("older", 1_000, 500),
      ],
    },
    {
      server_id: "s3",
      name: "Charlie block",
      fallback: true,
      configured: true,
      enabled: true,
      unique_share: suggest ? 0.00004 : 0.012,
      suggest_drop: suggest,
      total: { ...band("", 0, 0, suggest ? 50 : 15000, 600), errors: 0 },
      bands: [
        band("lt_1d", 0, 0),
        band("lt_7d", 0, 0, 0, 10),
        band("lt_30d", 0, 0, suggest ? 20 : 5000, 100),
        band("lt_1y", 0, 0, suggest ? 20 : 5000, 200),
        band("lt_3y", 0, 0, suggest ? 10 : 5000, 290),
        band("older", 0, 0),
      ],
    },
  ],
});

const accuracy = {
  from: "2026-11-12",
  to: "2026-12-11",
  ended: 29,
  likely_completed: 18 / 20,
  unlikely_failed: 6 / 7,
  confusion: [
    { class: "likely", completed: 18, failed: 2, cancelled: 1, pending: 3 },
    { class: "doubtful", completed: 1, failed: 1, cancelled: 0, pending: 0 },
    { class: "unlikely", completed: 1, failed: 6, cancelled: 0, pending: 1 },
    { class: "unknown", completed: 0, failed: 0, cancelled: 0, pending: 2 },
  ],
  series: [
    { day: "2026-12-09", completed: { likely: 9 }, failed: { unlikely: 3 } },
    {
      day: "2026-12-10",
      completed: { likely: 9, unlikely: 1 },
      failed: { likely: 2, unlikely: 3 },
    },
  ],
};

// GONZBD-204 and GONZBD-203 on the Statistics screen.
describe("Statistics: providers and forecast accuracy", () => {
  it("shows each provider's success by article age and its unique contribution", async () => {
    // Fails if a band shows another band's rate, the unique count or share is wrong, or a
    // server that supplied nothing of its own is not shown as such.
    setup({ "GET /api/v1/stats/providers": providers(false) });
    await screen.findByRole("heading", { name: "Provider contribution" });
    const panel = within(section("Provider contribution"));
    const alpha = within(await panel.findByRole("row", { name: /Alpha EU/ }));
    expect(alpha.getByText("99.9 %")).toBeTruthy(); // under a day: 900000 of 901000
    expect(alpha.getByText("97.1 %")).toBeTruthy(); // under a month: 100000 of 103000
    expect(alpha.getByText("66.7 %")).toBeTruthy(); // older: 1000 of 1500
    const charlie = within(panel.getByRole("row", { name: /Charlie block/ }));
    expect(charlie.getByText("fallback")).toBeTruthy();
    expect(charlie.getAllByText("5,000 unique")).toHaveLength(3);
    expect(charlie.getByText("15,000")).toBeTruthy(); // unique in all
    expect(charlie.getByText("1.20%")).toBeTruthy(); // of every article delivered
    expect(charlie.getByText("600")).toBeTruthy(); // asked as a backup
    expect(panel.queryByText(/adds little/)).toBeNull();
    // The columns are the age bands, in order.
    const heads = panel.getAllByRole("columnheader").map((h) => h.textContent);
    expect(heads).toEqual([
      "Server",
      "<1 day",
      "<1 week",
      "<1 month",
      "<1 year",
      "<3 years",
      "Older",
      "Unique",
      "Asked as backup",
    ]);
  });

  it("suggests dropping a server that adds little, with the numbers and careful wording", async () => {
    // Fails if the suggestion is missing, states a verdict instead of a suggestion, leaves out
    // the numbers it rests on or the rule that triggers it.
    setup({ "GET /api/v1/stats/providers": providers(true) });
    await screen.findByRole("heading", { name: "Provider contribution" });
    const panel = within(section("Provider contribution"));
    expect(
      await panel.findByText("Charlie block adds little in this range"),
    ).toBeTruthy();
    const text = panel.getByText(/came only from this server/).textContent!;
    expect(text).toContain("50 of 1,250,000 articles (0.004%)");
    expect(text).toContain("asked 600 times as a backup");
    expect(text).toContain("This is a suggestion");
    expect(text).toContain("not a verdict");
    expect(
      panel.getByText(
        /at least 200 times as a backup.*at least 10,000 articles together.*under 0\.1%/,
      ),
    ).toBeTruthy();
    expect(panel.queryByText(/Alpha EU adds little/)).toBeNull();
  });

  it("shows the forecast accuracy as a confusion table and the shares that held", async () => {
    // Fails if a class lands in another's row, an outcome in another's column, or the
    // headline shares are not the likely that completed and the unlikely that failed.
    setup({ "GET /api/v1/stats/forecast-accuracy": accuracy });
    await screen.findByRole("heading", { name: "Forecast accuracy" });
    const panel = within(section("Forecast accuracy"));
    const likely = within(await panel.findByRole("row", { name: /^Likely/ }));
    expect(likely.getAllByRole("cell").map((c) => c.textContent)).toEqual([
      "18",
      "2",
      "1",
      "3",
    ]);
    const unlikely = within(panel.getByRole("row", { name: /^Unlikely/ }));
    expect(unlikely.getAllByRole("cell").map((c) => c.textContent)).toEqual([
      "1",
      "6",
      "0",
      "1",
    ]);
    expect(
      panel.getByText("90.0% of the likely jobs completed (18 of 20)."),
    ).toBeTruthy();
    expect(
      panel.getByText("85.7% of the unlikely jobs failed (6 of 7)."),
    ).toBeTruthy();
    expect(panel.getByRole("img", { name: /per day/ })).toBeTruthy();
  });

  it("says so when no forecast has been compared yet, and survives a failed load", async () => {
    // Fails if an empty accuracy shows a share, or an endpoint that errors breaks the page.
    setup({
      "GET /api/v1/stats/forecast-accuracy": {
        ...accuracy,
        ended: 0,
        likely_completed: null,
        unlikely_failed: null,
        series: [],
        confusion: accuracy.confusion.map((c) => ({
          ...c,
          completed: 0,
          failed: 0,
          cancelled: 0,
          pending: 1,
        })),
      },
    });
    await screen.findByRole("heading", { name: "Forecast accuracy" });
    const panel = within(section("Forecast accuracy"));
    expect(
      await panel.findByText(
        "No forecast has been compared with an outcome in this range yet.",
      ),
    ).toBeTruthy();
    expect(panel.queryByText(/of the likely jobs/)).toBeNull();
    // Providers were not routed: the panel is left out and the rest of the page stays.
    expect(
      screen.queryByRole("heading", { name: "Provider contribution" }),
    ).toBeNull();
    expect(
      screen.getByRole("heading", { name: "Statistics", level: 1 }),
    ).toBeTruthy();
  });
});
