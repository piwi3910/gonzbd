import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { setCsrfToken } from "../api/client.ts";
import { queueJob, queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import { Shell } from "./Shell.tsx";

// The v2 chrome (G2Overview, G2Notifications): the sidebar order, the top bar and its menus, the
// notifications panel and the shortcuts that belong to them.

const status = {
  downloads_paused: false,
  postprocessing_paused: false,
  bandwidth_limit: 0,
};

const entry = (id: number, over: Record<string, unknown> = {}) => ({
  id,
  at: new Date().toISOString(),
  type: "job.failed",
  source: "job",
  level: "error",
  title: `Entry ${id}`,
  detail: `Detail ${id}`,
  read: false,
  ...over,
});

function setup(extra: Record<string, unknown> = {}, onLogout = () => {}) {
  const api = mockApi({
    "GET /api/v1/queue": queueList([queueJob("a", { state: "downloading" })]),
    "GET /api/v1/queue/summary": queueSummary(),
    "GET /api/v1/history": { total: 0, limit: 5, offset: 0, jobs: [] },
    "GET /api/v1/status": status,
    "PUT /api/v1/status": (c: { init?: RequestInit }) => ({
      ...status,
      ...JSON.parse(String(c.init?.body)),
    }),
    "GET /api/v1/protocols/health": {
      usenet: { total: 2, enabled: 2, up: 2 },
      bittorrent: { mode: "interface", state: "up", indexers: 1 },
    },
    "GET /api/v1/activity": {
      events: [
        entry(2, {
          title: "Incomplete volume at 88%",
          type: "storage.intake_paused",
          level: "warn",
        }),
        entry(1, { title: "Elephants.Dream failed" }),
        entry(0, {
          title: "Backup uploaded",
          type: "backup.uploaded",
          level: "success",
          read: true,
        }),
      ],
      next_cursor: "",
      counts: { all: 3, unread: 2, warn: 1, error: 1, audit: 0 },
    },
    "POST /api/v1/activity/read": { marked: 2, unread: 0 },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={onLogout} />);
  return api;
}

function fakeStorage(): Storage {
  const m = new Map<string, string>();
  return {
    get length() {
      return m.size;
    },
    clear: () => m.clear(),
    getItem: (k) => m.get(k) ?? null,
    key: (i) => [...m.keys()][i] ?? null,
    removeItem: (k) => void m.delete(k),
    setItem: (k, v) => void m.set(k, String(v)),
  };
}

beforeEach(() => {
  Object.defineProperty(window, "localStorage", {
    value: fakeStorage(),
    configurable: true,
  });
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/overview";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const puts = (api: ReturnType<typeof setup>) =>
  api.calls
    .filter((c) => c.method === "PUT" && c.path === "/api/v1/status")
    .map((c) => JSON.parse(String(c.body)));

describe("the sidebar", () => {
  it("lists the pages in the order of the v2 design, with Diagnostics reachable", async () => {
    setup();
    const nav = screen.getByRole("navigation", { name: "Primary" });
    await within(nav).findByRole("link", { name: "Diagnostics" });
    const names = within(nav)
      .getAllByRole("link")
      .map((a) =>
        a.textContent
          ?.replace(/\d+$/, "")
          .replace(/A protocol needs attention$/, ""),
      );
    expect(names).toEqual([
      "Overview",
      "Downloads",
      "History",
      "Discover",
      "Sources",
      "Statistics",
      "Scheduler",
      "Diagnostics",
      "Activity",
      "Settings",
    ]);
    expect(
      within(nav)
        .getByRole("link", { name: "Diagnostics" })
        .getAttribute("href"),
    ).toBe("#/diagnostics");
  });

  it("shows the health of the protocols in use only", async () => {
    setup();
    const lines = await screen.findByRole("list", { name: "Protocol health" });
    expect(within(lines).getAllByRole("listitem")).toHaveLength(2);
    expect(within(lines).queryByText(/Debrid/)).toBeNull();
  });
});

describe("the top bar", () => {
  it("shows the state of the torrent network, and nothing of it when BitTorrent is not in use", async () => {
    setup();
    const link = await screen.findByRole("link", {
      name: /BitTorrent: VPN up/,
    });
    expect(link.getAttribute("href")).toBe("#/sources/bittorrent");
    cleanup();
    setup({
      "GET /api/v1/protocols/health": {
        usenet: { total: 1, enabled: 1, up: 1 },
      },
    });
    await screen.findByText("1 of 1 servers up");
    expect(screen.queryByText(/BitTorrent: VPN up/)).toBeNull();
    // A direct connection is no network path to report either.
    cleanup();
    setup({
      "GET /api/v1/protocols/health": {
        bittorrent: { mode: "direct", state: "direct", indexers: 1 },
      },
    });
    await screen.findByRole("list", { name: "Protocol health" });
    expect(
      screen.queryByRole("link", { name: /BitTorrent: direct/ }),
    ).toBeNull();
  });

  it("opens the user menu with the account, the shortcuts and Sign out", async () => {
    const onLogout = vi.fn();
    setup({}, onLogout);
    await userEvent.click(
      screen.getByRole("button", { name: "Account menu for admin" }),
    );
    const menu = await screen.findByRole("menu");
    expect(
      within(menu).getByRole("menuitem", { name: /API and keys/ }),
    ).toBeTruthy();
    await userEvent.click(
      within(menu).getByRole("menuitem", { name: /Keyboard shortcuts/ }),
    );
    expect(
      await screen.findByRole("dialog", { name: "Keyboard shortcuts" }),
    ).toBeTruthy();
    await userEvent.keyboard("{Escape}");
    await userEvent.click(
      screen.getByRole("button", { name: "Account menu for admin" }),
    );
    await userEvent.click(
      within(await screen.findByRole("menu")).getByRole("menuitem", {
        name: "Sign out",
      }),
    );
    expect(onLogout).toHaveBeenCalled();
  });

  it("opens the command palette from the search button and with the keyboard", async () => {
    setup();
    await userEvent.click(screen.getByRole("button", { name: "Search (⌘K)" }));
    expect(
      await screen.findByRole("dialog", { name: "Command palette" }),
    ).toBeTruthy();
    await userEvent.keyboard("{Escape}");
    expect(
      screen.queryByRole("dialog", { name: "Command palette" }),
    ).toBeNull();
    fireEvent.keyDown(window, { key: "k", metaKey: true });
    expect(
      await screen.findByRole("dialog", { name: "Command palette" }),
    ).toBeTruthy();
  });

  it("toggles the theme and opens Add download", async () => {
    setup();
    await userEvent.click(screen.getByRole("button", { name: "Switch theme" }));
    expect(["light", "dark"]).toContain(document.documentElement.dataset.theme);
    await userEvent.click(screen.getByRole("button", { name: "Add download" }));
    expect(window.location.hash).toBe("#/add");
  });
});

describe("pausing", () => {
  it("offers each protocol in use and the seeding next to the timed pauses", async () => {
    const api = setup();
    await screen.findByRole("link", { name: /BitTorrent: VPN up/ });
    await userEvent.click(screen.getByRole("button", { name: "Pause all" }));
    const menu = await screen.findByRole("menu");
    for (const name of [
      /Until resumed/,
      /15 minutes/,
      /Pause Usenet/,
      /Pause BitTorrent/,
      /Pause seeding/,
    ])
      expect(within(menu).getByRole("menuitem", { name })).toBeTruthy();
    expect(
      within(menu).queryByRole("menuitem", { name: /Pause Debrid/ }),
    ).toBeNull();
    await userEvent.click(
      within(menu).getByRole("menuitem", { name: /Pause BitTorrent/ }),
    );
    await waitFor(() =>
      expect(puts(api)).toEqual([{ paused_protocols: ["torrent"] }]),
    );
    // The bar says which protocol is paused.
    expect(await screen.findByText("Paused: BitTorrent")).toBeTruthy();
  });

  it("resumes a paused protocol from the same menu and keeps the others paused", async () => {
    const api = setup({
      "GET /api/v1/status": {
        ...status,
        paused_protocols: ["torrent", "nzb"],
        seeding_paused: true,
      },
    });
    expect(await screen.findByText("Paused: BitTorrent, Usenet")).toBeTruthy();
    expect(screen.getByText("Seeding paused")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Pause all" }));
    const menu = await screen.findByRole("menu");
    await userEvent.click(
      within(menu).getByRole("menuitem", { name: /Resume BitTorrent/ }),
    );
    await waitFor(() =>
      expect(puts(api)).toEqual([{ paused_protocols: ["nzb"] }]),
    );
  });

  it("pauses and resumes the seeding", async () => {
    const api = setup();
    await screen.findByRole("link", { name: /BitTorrent: VPN up/ });
    await userEvent.click(screen.getByRole("button", { name: "Pause all" }));
    await userEvent.click(
      within(await screen.findByRole("menu")).getByRole("menuitem", {
        name: /Pause seeding/,
      }),
    );
    await waitFor(() => expect(puts(api)).toEqual([{ seeding_paused: true }]));
  });

  it("keeps Resume all for the global pause and the Shift P chord for the torrents", async () => {
    const api = setup();
    await screen.findByRole("link", { name: /BitTorrent: VPN up/ });
    await userEvent.keyboard("{Shift>}P{/Shift}");
    await waitFor(() =>
      expect(puts(api)).toEqual([{ paused_protocols: ["torrent"] }]),
    );
    // P alone is still the global pause.
    await userEvent.keyboard("p");
    await waitFor(() =>
      expect(puts(api).at(-1)).toEqual({ downloads_paused: true }),
    );
  });
});

describe("the notifications panel", () => {
  it("shows the unread count on the bell and lists the latest entries", async () => {
    setup();
    const bell = await screen.findByRole("button", {
      name: "Notifications, 2 unread",
    });
    await userEvent.click(bell);
    const panel = await screen.findByRole("region", {
      name: "Latest activity",
    });
    expect(within(panel).getByText("2 unread")).toBeTruthy();
    for (const title of [
      "Incomplete volume at 88%",
      "Elephants.Dream failed",
      "Backup uploaded",
    ])
      expect(within(panel).getByText(title)).toBeTruthy();
    expect(
      within(panel)
        .getByRole("link", { name: "Open Activity" })
        .getAttribute("href"),
    ).toBe("#/activity");
    expect(
      within(panel)
        .getByRole("link", { name: "Notification settings" })
        .getAttribute("href"),
    ).toBe("#/settings/notify");
  });

  it("marks everything read and says so", async () => {
    const api = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Notifications, 2 unread" }),
    );
    const panel = await screen.findByRole("region", {
      name: "Latest activity",
    });
    await userEvent.click(
      within(panel).getByRole("button", { name: "Mark all read" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "POST" && c.path === "/api/v1/activity/read",
        ),
      ).toBe(true),
    );
    expect(await within(panel).findByText("All caught up")).toBeTruthy();
  });

  it("closes with Escape and gives the focus back to the bell", async () => {
    setup();
    const bell = await screen.findByRole("button", {
      name: "Notifications, 2 unread",
    });
    await userEvent.click(bell);
    await screen.findByRole("region", { name: "Latest activity" });
    await userEvent.keyboard("{Escape}");
    expect(
      screen.queryByRole("region", { name: "Latest activity" }),
    ).toBeNull();
    expect(document.activeElement).toBe(bell);
  });
});

describe("the shortcuts that go with the v2 chrome", () => {
  it("goes to Discover on G F and lists the new chords on the sheet", async () => {
    setup();
    await userEvent.keyboard("gf");
    expect(window.location.hash).toBe("#/discover");
    await userEvent.keyboard("?");
    const sheet = await screen.findByRole("dialog", {
      name: "Keyboard shortcuts",
    });
    expect(
      within(sheet).getByText("Pause or resume torrents only"),
    ).toBeTruthy();
    expect(within(sheet).getByText("Discover")).toBeTruthy();
  });
});
