import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import {
  idleStatus,
  queueJob,
  queueList,
  queueSummary,
} from "../test/fixtures.ts";
import { mockApi } from "../test/helpers.ts";
import { BottomNav } from "./BottomNav.tsx";
import { HealthProvider } from "../protocols/health.tsx";
import { MobileDashboard } from "./MobileDashboard.tsx";
import { useIsMobile } from "./useIsMobile.ts";

const GIB = 1024 ** 3;

const jobs = queueList([
  queueJob("a", {
    name: "Blender.Open.Movie",
    state: "downloading",
    bytes: 4 * GIB,
    bytes_total: 4 * GIB,
    bytes_done: GIB,
    progress: 0.25,
    speed: 2 * 1024 * 1024,
    eta_seconds: 90,
    position: 0,
  }),
  queueJob("c", { name: "Podcast.Archive", state: "paused", position: 1 }),
]);

function setup(list = jobs) {
  const api = mockApi({
    "GET /api/v1/queue": list,
    "GET /api/v1/queue/summary": queueSummary({ total: 3 }),
    "GET /api/v1/status": idleStatus,
    "GET /api/v1/metrics/series": { points: 0 },
    "GET /api/v1/storage": { dirs: [], volumes: [] },
    "GET /api/v1/storage/forecast": { volumes: [] },
    "GET /api/v1/history": { total: 0, limit: 5, offset: 0, jobs: [] },
    "GET /api/v1/servers": [{ id: "s1", name: "Alpha", enabled: true }],
    "GET /api/v1/servers/s1/stats": { server_id: "s1" },
    "PUT /api/v1/status": { ...idleStatus, downloads_paused: true },
    "POST /api/v1/jobs/bulk": { action: "x", ok: 1, failed: 0, results: [] },
  });
  vi.stubGlobal("fetch", api.fetch);
  return api;
}

beforeEach(() => {
  window.location.hash = "#/dashboard";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("MobileDashboard", () => {
  // GONZBD-280: the phone shows the same line per protocol in use as the sidebar, from the same summary.
  it("shows a line for every protocol in use and links the one in trouble", async () => {
    setup();
    render(
      <HealthProvider
        value={{
          usenet: { total: 1, enabled: 1, up: 1 },
          debrid: { total: 1, valid: 0, invalid: 1, untested: 0 },
        }}
      >
        <MobileDashboard />
      </HealthProvider>,
    );
    const lines = await screen.findByRole("list", { name: "Protocol health" });
    expect(within(lines).getAllByRole("listitem")).toHaveLength(2);
    expect(within(lines).getByText("1 of 1 servers up")).toBeTruthy();
    expect(
      within(lines)
        .getByText("Debrid: 0 of 1 valid")
        .closest("a")
        ?.getAttribute("href"),
    ).toBe("#/debrid");
  });

  it("has no protocol card before the summary arrives", async () => {
    setup();
    render(<MobileDashboard />);
    await screen.findByText("Blender.Open.Movie");
    expect(screen.queryByTestId("md-health")).toBeNull();
  });

  it("shows the hero, the two figures and the queue with its tabs", async () => {
    setup();
    render(<MobileDashboard />);
    expect(screen.getByText("Downloading")).toBeTruthy();
    expect(screen.getByRole("button", { name: /Pause all/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: /Add download/ })).toBeTruthy();
    expect(await screen.findByText("Blender.Open.Movie")).toBeTruthy();
    expect(screen.getByText("Podcast.Archive")).toBeTruthy();
    expect(screen.getByText("1 of 1 up")).toBeTruthy();
    const tabs = screen.getByRole("radiogroup", { name: "Filter queue" });
    expect(
      within(tabs)
        .getAllByRole("radio")
        .map((b) => b.textContent),
    ).toEqual(
      expect.arrayContaining([
        expect.stringMatching(/^Active/),
        expect.stringMatching(/^Queued/),
        "Done",
      ]),
    );
    expect(
      screen.getAllByRole("img", { name: "Drag to reorder" }),
    ).toHaveLength(2);
  });

  // GONZBD-203: the phone layout shows the forecast badge of a doubtful or unlikely job,
  // with its first reason as text for assistive technology and as the tooltip.
  // Fails if the badge is missing on a doubtful job, shows on a likely one, or lacks the reason.
  it("shows the forecast badge of a doubtful job and none for a likely one", async () => {
    setup(
      queueList([
        queueJob("a", {
          name: "Doubtful.Release",
          state: "queued",
          forecast: {
            class: "doubtful",
            reason: { code: "par2_none", severity: "warn" },
          },
        }),
        queueJob("b", {
          name: "Fine.Release",
          state: "queued",
          forecast: {
            class: "likely",
            reason: { code: "sample_complete", severity: "info" },
          },
        }),
      ]),
    );
    render(<MobileDashboard />);
    const doubtful = (await screen.findByText("Doubtful.Release")).closest(
      "[data-jobid]",
    ) as HTMLElement;
    expect(
      within(doubtful).getByText(
        "Completion forecast: Doubtful. No PAR2 recovery data",
      ),
    ).toBeTruthy();
    expect(
      within(doubtful)
        .getByText("Doubtful")
        .closest("[title]")
        ?.getAttribute("title"),
    ).toBe("No PAR2 recovery data");
    const fine = screen
      .getByText("Fine.Release")
      .closest("[data-jobid]") as HTMLElement;
    expect(within(fine).queryByText(/Completion forecast/)).toBeNull();
  });

  it("pauses all downloads from the hero", async () => {
    const api = setup();
    render(<MobileDashboard />);
    await screen.findByText("Blender.Open.Movie");
    await userEvent.click(screen.getByRole("button", { name: /Pause all/ }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "PUT" && c.path === "/api/v1/status",
        ),
      ).toBe(true),
    );
    expect(
      await screen.findByRole("button", { name: /Resume all/ }),
    ).toBeTruthy();
  });

  it("moves a job to the place of the row it is dropped on", async () => {
    const api = setup();
    render(<MobileDashboard />);
    await screen.findByText("Podcast.Archive");
    const row = screen.getByText("Blender.Open.Movie").closest("[data-jobid]")!;
    document.elementFromPoint = () => row as Element;
    const handles = screen.getAllByRole("img", { name: "Drag to reorder" });
    Object.assign(handles[1]!, { setPointerCapture: () => undefined });
    fireEvent.pointerDown(handles[1]!, { pointerId: 1 });
    fireEvent.pointerUp(handles[1]!, { pointerId: 1, clientX: 5, clientY: 5 });
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "PATCH" || c.path === "/api/v1/jobs/bulk",
        ),
      ).toBe(true),
    );
  });
});

describe("BottomNav", () => {
  it("links the four main screens, marks the current one and opens More", async () => {
    render(<BottomNav route="queue" />);
    const nav = screen.getByRole("navigation", { name: "Main" });
    expect(
      within(nav)
        .getByRole("link", { name: "Queue" })
        .getAttribute("aria-current"),
    ).toBe("page");
    expect(
      within(nav).getByRole("link", { name: "Home" }).getAttribute("href"),
    ).toBe("#/dashboard");
    expect(
      within(nav).getByRole("link", { name: "History" }).getAttribute("href"),
    ).toBe("#/history");
    expect(
      within(nav).getByRole("link", { name: "Usenet" }).getAttribute("href"),
    ).toBe("#/usenet");
    await userEvent.click(within(nav).getByRole("button", { name: "More" }));
    const dlg = screen.getByRole("dialog", { name: "More" });
    expect(
      within(dlg).getByRole("link", { name: "Settings" }).getAttribute("href"),
    ).toBe("#/settings");
    expect(
      within(dlg).getByRole("link", { name: "Customize dashboard" }),
    ).toBeTruthy();
  });
});

describe("useIsMobile", () => {
  it("follows the 600 px query", () => {
    let on: (() => void) | undefined;
    const mq = {
      matches: true,
      addEventListener: (_: string, fn: () => void) => (on = fn),
      removeEventListener: () => undefined,
    };
    vi.stubGlobal("matchMedia", () => mq);
    const { result } = renderHook(() => useIsMobile());
    expect(result.current).toBe(true);
    mq.matches = false;
    on?.();
    return waitFor(() => expect(result.current).toBe(false));
  });

  // Chromium reports a width of 1 px while it resizes the window for a full-page screenshot. The
  // phone layout used to replace the dashboard for that moment, and an open dialog went with it
  // (the flaky "dashboard cleanup dialog" test of design.e2e.ts when DESIGN_SHOTS is set).
  it("keeps the layout while the window has no real width", async () => {
    let on: (() => void) | undefined;
    const mq = {
      matches: false,
      addEventListener: (_: string, fn: () => void) => (on = fn),
      removeEventListener: () => undefined,
    };
    vi.stubGlobal("matchMedia", () => mq);
    const wide = window.innerWidth;
    const { result } = renderHook(() => useIsMobile());
    expect(result.current).toBe(false);
    try {
      window.innerWidth = 1;
      mq.matches = true; // (max-width: 600px) matches a 1 px window
      on?.();
      await act(async () => {
        await Promise.resolve();
      });
      expect(result.current).toBe(false);
      // A phone is a real width and does switch.
      window.innerWidth = 390;
      on?.();
      await waitFor(() => expect(result.current).toBe(true));
    } finally {
      window.innerWidth = wide;
    }
  });
});
