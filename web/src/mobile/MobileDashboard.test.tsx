import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import type { ProtocolHealth } from "../protocols/health.tsx";
import {
  idleStatus,
  queueJob,
  queueList,
  queueSummary,
} from "../test/fixtures.ts";
import { mockApi } from "../test/helpers.ts";
import { HealthProvider } from "../protocols/health.tsx";
import { MobileDashboard } from "./MobileDashboard.tsx";

const GIB = 1024 ** 3;

const protocolRow = (protocol: string, down: number, queued = 0) => ({
  protocol,
  counts: { ...queueSummary().counts, downloading: down, queued },
  total: down + queued,
  bytes_total: 1000,
  active_downloads: down,
  active_postprocessing: 0,
});

const seeding = {
  total: 1,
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
  ],
};

function setup(rows: ReturnType<typeof protocolRow>[]) {
  const api = mockApi({
    "GET /api/v1/queue": queueList([
      queueJob("a", { name: "Blender.Open.Movie", state: "downloading" }),
    ]),
    "GET /api/v1/queue/summary": queueSummary({ total: 1 }),
    "GET /api/v1/queue/protocols": { protocols: rows },
    "GET /api/v1/seeding": seeding,
    "GET /api/v1/status": idleStatus,
    "GET /api/v1/metrics/series": { points: 0 },
    "GET /api/v1/metrics/series/protocols": {
      start: "2026-01-01T00:00:00Z",
      window_seconds: 86400,
      step_seconds: 900,
      points: 0,
      protocols: [
        {
          protocol: "nzb",
          network_bytes_per_sec: [],
          decoded_bytes_per_sec: [],
          decoded_bytes: [],
          network_bytes: [],
          decoded_bytes_total: 5 * GIB,
          network_bytes_total: 5 * GIB,
        },
        {
          protocol: "torrent",
          network_bytes_per_sec: [],
          decoded_bytes_per_sec: [],
          decoded_bytes: [],
          network_bytes: [],
          decoded_bytes_total: 2 * GIB,
          network_bytes_total: 2 * GIB,
        },
      ],
    },
    "GET /api/v1/storage": { dirs: [], volumes: [] },
    "GET /api/v1/storage/forecast": { volumes: [] },
    "GET /api/v1/history": { total: 0, limit: 5, offset: 0, jobs: [] },
    "GET /api/v1/servers": [{ id: "s1", name: "Alpha", enabled: true }],
    "GET /api/v1/servers/s1/stats": { server_id: "s1" },
  });
  vi.stubGlobal("fetch", api.fetch);
  return api;
}

function show(health: ProtocolHealth | null) {
  render(
    <HealthProvider value={health}>
      <MobileDashboard />
    </HealthProvider>,
  );
}

const sections = () =>
  [...document.querySelectorAll("[data-section]")].map((e) =>
    e.getAttribute("data-section"),
  );

beforeEach(() => {
  window.location.hash = "#/dashboard";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

// GONZBD-281: the phone follows the split of the desktop dashboard: the figures of the whole
// downloader first, then a section for each protocol in use.
describe("MobileDashboard per protocol", () => {
  const usenet = { total: 1, enabled: 1, up: 1 };
  const torrent = { mode: "direct", state: "direct", indexers: 0 } as const;

  it("with Usenet only shows the Usenet section and no other", async () => {
    setup([protocolRow("nzb", 2, 1)]);
    show({ usenet });
    await screen.findByText("Blender.Open.Movie");
    expect(sections()).toEqual(["usenet"]);
    const dl = screen.getByTestId("md-downloads");
    await waitFor(() =>
      expect(within(dl).getByText("2 downloading · 1 waiting")).toBeTruthy(),
    );
    expect(within(dl).queryByText("BitTorrent")).toBeNull();
    expect(screen.getByText("1 of 1 up")).toBeTruthy();
    expect(screen.queryByText("Peers")).toBeNull();
  });

  it("before the summary arrives shows the Usenet section, the default protocol", async () => {
    setup([]);
    show(null);
    await screen.findByText("Blender.Open.Movie");
    expect(sections()).toEqual(["usenet"]);
  });

  it("with torrents only shows the BitTorrent section and nothing of Usenet", async () => {
    setup([protocolRow("torrent", 1)]);
    show({ bittorrent: torrent });
    await screen.findByText("Blender.Open.Movie");
    expect(sections()).toEqual(["torrent"]);
    const dl = screen.getByTestId("md-downloads");
    await waitFor(() =>
      expect(within(dl).getByText("BitTorrent")).toBeTruthy(),
    );
    expect(screen.queryByText("1 of 1 up")).toBeNull();
    const sec = screen.getByTestId("md-section");
    await waitFor(() => expect(within(sec).getByText("5")).toBeTruthy());
    expect(within(sec).getByText("1.50")).toBeTruthy();
    expect(within(sec).getByText("Peers")).toBeTruthy();
    expect(
      within(sec)
        .getByRole("link", { name: "BitTorrent" })
        .getAttribute("href"),
    ).toBe("#/sources/bittorrent");
  });

  it("with every protocol in use shows a section for each and the volume by protocol", async () => {
    setup([protocolRow("nzb", 1), protocolRow("torrent", 1)]);
    show({
      usenet,
      bittorrent: torrent,
      debrid: { total: 1, valid: 0, invalid: 1, untested: 0 },
      remote_sources: { total: 2, reachable: 2, unreachable: 0, untested: 0 },
      web_sites: { sites: 1 },
    });
    await screen.findByText("Blender.Open.Movie");
    expect(sections()).toEqual(["usenet", "torrent", "debrid", "web"]);
    const vol = screen.getByTestId("md-volume");
    await waitFor(() => expect(within(vol).getByText("5.0 GiB")).toBeTruthy());
    expect(within(vol).getByText("2.0 GiB")).toBeTruthy();
    // A protocol in trouble links to its page from its own section.
    const debrid = document.querySelector(
      "[data-section=debrid]",
    ) as HTMLElement;
    expect(
      within(debrid)
        .getByText("Debrid: 0 of 1 valid")
        .closest("a")
        ?.getAttribute("href"),
    ).toBe("#/sources/debrid");
  });
});
