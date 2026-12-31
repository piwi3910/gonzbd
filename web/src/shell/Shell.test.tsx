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
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { setCsrfToken } from "../api/client.ts";
import type { Job } from "../api/types.ts";
import { NAV, parseHash, ROUTE_TABLE } from "../router.ts";
import { queueJob, queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import { setInstanceName } from "../instanceName.ts";
import { setSpeedMode } from "../format.ts";
import { Shell } from "./Shell.tsx";

const job = (id: string, over: Partial<Job> = {}): Job => ({
  id,
  name: `Show ${id}`,
  category: "tv",
  priority: 0,
  state: "queued",
  bytes: 1000,
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
  ...over,
});

const queue = queueList([
  queueJob("a", { state: "downloading" }),
  queueJob("b", { state: "waiting_for_space", needs_space_bytes: 2048 }),
]);

const status = {
  downloads_paused: false,
  postprocessing_paused: false,
  bandwidth_limit: 5 * 1024 * 1024,
};

function setup(
  extra: Record<string, unknown> = {},
  onLogout = () => undefined,
) {
  const api = mockApi({
    "GET /api/v1/queue": queue,
    "GET /api/v1/queue/summary": queueSummary({
      total: 2,
      counts: { ...queueSummary().counts, waiting_for_space: 1 },
    }),
    "GET /api/v1/history": { total: 0, limit: 5, offset: 0, jobs: [] },
    "GET /api/v1/status": status,
    // s1 is up, s2 is down, s3 is disabled: 1 of 3 configured servers (GONZBD-280).
    "GET /api/v1/protocols/health": {
      usenet: { total: 3, enabled: 2, up: 1 },
    },
    "PUT /api/v1/status": { ...status, downloads_paused: true },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={onLogout} />);
  return api;
}

/** An in-memory Storage: the test runtime has no usable localStorage. */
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
  window.localStorage.clear();
  delete document.documentElement.dataset.theme;
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  setSpeedMode("bytes");
  vi.unstubAllGlobals();
});

describe("routes", () => {
  // A design screen without a route would be unreachable.
  it("gives every design screen a route that round-trips through the hash", () => {
    for (const r of ROUTE_TABLE) {
      expect(parseHash(`#/${r.path}`).route).toBe(r.route);
    }
    expect(parseHash("#/job/abc%20d")).toEqual({
      route: "job",
      param: "abc d",
    });
    expect(parseHash("#/settings/storage").route).toBe("settings-storage");
    expect(parseHash("#/nonsense").route).toBe("dashboard");
    expect(NAV.map((n) => n.label)).toEqual([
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
  });
});

describe("Shell", () => {
  // GONZBD-280: one line per protocol in use, from the one summary of the API; a protocol in trouble
  // is a link to its page, one that is fine is text, and one not in use has no line.
  it("shows a line for every protocol in use and links the ones in trouble", async () => {
    setup({
      "GET /api/v1/protocols/health": {
        usenet: { total: 2, enabled: 2, up: 2 },
        bittorrent: {
          mode: "interface",
          state: "down",
          reason: "interface wg0 is down",
          indexers: 0,
        },
        debrid: { total: 2, valid: 1, invalid: 1, untested: 0 },
        remote_sources: { total: 2, reachable: 1, unreachable: 0, untested: 1 },
      },
    });
    const lines = await screen.findByRole("list", { name: "Protocol health" });
    const text = (re: RegExp) => within(lines).getByText(re);
    expect(text(/2 of 2 servers up/).closest("a")).toBeNull();
    const vpn = text(/BitTorrent: network down/).closest("a");
    expect(vpn?.getAttribute("href")).toBe("#/sources/bittorrent");
    expect(
      text(/Debrid: 1 of 2 valid/)
        .closest("a")
        ?.getAttribute("href"),
    ).toBe("#/sources/debrid");
    // Untested is not trouble: the line is text, and says how many were not tested.
    const remote = text(/Remote sources: 1 of 2 reachable, 1 not tested/);
    expect(remote.closest("a")).toBeNull();
    expect(within(lines).queryByText(/Web sites/)).toBeNull();
    expect(within(lines).getAllByRole("listitem")).toHaveLength(4);
  });

  it("marks a server that is down on the Usenet line and links it", async () => {
    setup({
      "GET /api/v1/protocols/health": {
        usenet: { total: 2, enabled: 2, up: 1 },
      },
    });
    const line = await screen.findByText("1 of 2 servers up");
    expect(line.closest("a")?.getAttribute("href")).toBe("#/sources/usenet");
  });

  // GONZBD-288: the menu has one Sources item. A protocol in use that is in trouble puts one warning on it;
  // the mark of a protocol that is not set up is on its tab, not here.
  it("marks the Sources item once when a protocol in use is in trouble", async () => {
    setup({
      "GET /api/v1/protocols/health": {
        usenet: { total: 2, enabled: 2, up: 1 },
        debrid: { total: 2, valid: 1, invalid: 1, untested: 0 },
      },
      "GET /api/v1/indexers": { indexers: [] },
      "GET /api/v1/settings/debrid-accounts": { accounts: [], services: [] },
    });
    const nav = screen.getByRole("navigation", { name: "Primary" });
    const link = within(nav).getByRole("link", { name: /^Sources/ });
    await within(link).findByText("A protocol needs attention");
    expect(within(link).getAllByTestId("sources-trouble")).toHaveLength(1);
    expect(within(nav).queryByText("Not set up")).toBeNull();
    expect(link.getAttribute("href")).toBe("#/sources");
  });

  it("shows no warning on the Sources item while every protocol in use is fine", async () => {
    setup({
      "GET /api/v1/protocols/health": {
        usenet: { total: 2, enabled: 2, up: 2 },
      },
    });
    const nav = screen.getByRole("navigation", { name: "Primary" });
    await within(nav).findByRole("link", { name: "Sources" });
    await screen.findByText("2 of 2 servers up");
    expect(within(nav).queryByTestId("sources-trouble")).toBeNull();
  });

  // The sidebar of Main.dc.html: logo, nav, activity badge, server footer, user block.
  it("renders the sidebar with the logo, nav, badge, servers up and the user", async () => {
    const onLogout = vi.fn();
    setup({}, onLogout);
    const nav = screen.getByRole("navigation", { name: "Primary" });
    // One queue job is waiting for disk space: the activity badge counts it.
    await within(nav).findByText("1");
    expect(
      within(nav)
        .getAllByRole("link")
        .map((a) => a.textContent),
    ).toEqual([
      "Overview",
      "Downloads",
      "History",
      "Discover",
      // The fixture has a server that is down: the one warning of the item.
      "SourcesA protocol needs attention",
      "Statistics",
      "Scheduler",
      "Diagnostics",
      "Activity1",
      "Settings",
    ]);
    expect(
      within(nav)
        .getByRole("link", { name: "Overview" })
        .getAttribute("aria-current"),
    ).toBe("page");
    expect(await screen.findByText("1 of 3 servers up")).toBeTruthy();
    expect(screen.getByText("admin")).toBeTruthy();
    expect(document.querySelector(".az-sidebar__brand img")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Sign out" }));
    expect(onLogout).toHaveBeenCalledOnce();
  });

  // The top bar of Main.dc.html, without its LIVE marker: crumbs, speed, limit, search, bell, theme, pause, add.
  it("renders the top bar with crumbs, live speed, the limit and the actions", async () => {
    setup();
    const bar = screen.getByRole("banner");
    expect(
      within(bar).getByRole("navigation", { name: "Breadcrumb" }).textContent,
    ).toBe("GonzoOverview");
    expect(await within(bar).findByText("Limit 5.0 MiB/s")).toBeTruthy();
    for (const name of [
      "Search (⌘K)",
      "Notifications",
      "Switch theme",
      "Pause all",
      "Add download",
    ]) {
      expect(within(bar).getByRole("button", { name })).toBeTruthy();
    }
    // No LIVE marker, before or after the stream says hello.
    act(() => FakeEventSource.last.emit("hello", { seq: 1 }));
    expect(within(bar).queryByText("LIVE")).toBeNull();
    act(() =>
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "job",
            key: "a",
            data: {
              JobID: "a",
              BytesDone: 1,
              BytesTotal: 2,
              Speed: 2 * 1024 * 1024,
            },
          },
        ],
      }),
    );
    expect(
      within(screen.getByRole("group", { name: "Download status" })).getByText(
        "2.0 MiB/s",
      ),
    ).toBeTruthy();
  });

  // GONZBD-194: the speed unit preference turns every speed and every limit
  // input of the shell into bits; the API still gets bytes per second.
  it("shows the limit in Mbit/s and offers bit presets when the preference is bits", async () => {
    const api = setup({
      "GET /api/v1/me/preferences": {
        theme: "system",
        density: "comfortable",
        speed_units: "bits",
        time_range: "1h",
        dashboard: { cards: [] },
      },
      "PUT /api/v1/status": { ...status, bandwidth_limit: 12_500_000 },
    });
    const btn = await screen.findByRole("button", {
      name: "Limit 41.9 Mbit/s",
    });
    await userEvent.click(btn);
    for (const label of [
      "100 Mbit/s",
      "250 Mbit/s",
      "500 Mbit/s",
      "1000 Mbit/s",
    ]) {
      expect(screen.getByRole("menuitem", { name: label })).toBeTruthy();
    }
    expect(screen.queryByRole("menuitem", { name: "25 MiB/s" })).toBeNull();
    await userEvent.click(screen.getByRole("menuitem", { name: "100 Mbit/s" }));
    await waitFor(() =>
      expect(
        JSON.parse(
          String(
            api.calls.find(
              (c) => c.method === "PUT" && c.path === "/api/v1/status",
            )?.body,
          ),
        ),
      ).toEqual({ bandwidth_limit: 12_500_000 }),
    );
    expect(
      await screen.findByRole("button", { name: "Limit 100 Mbit/s" }),
    ).toBeTruthy();
  });

  // The limit badge opens a menu: a preset is sent as bytes per second.
  it("the limit badge sets a preset limit from its menu", async () => {
    const { calls } = setup({
      "PUT /api/v1/status": { ...status, bandwidth_limit: 50 * 1024 * 1024 },
    });
    const btn = await screen.findByRole("button", { name: "Limit 5.0 MiB/s" });
    await userEvent.click(btn);
    expect(screen.getByRole("menuitem", { name: "No limit" })).toBeTruthy();
    await userEvent.click(screen.getByRole("menuitem", { name: "50 MiB/s" }));
    expect(
      await screen.findByRole("button", { name: "Limit 50.0 MiB/s" }),
    ).toBeTruthy();
    const put = calls.find(
      (c) => c.method === "PUT" && c.path === "/api/v1/status",
    )!;
    expect(JSON.parse(put.body as string)).toEqual({
      bandwidth_limit: 50 * 1024 * 1024,
    });
  });

  // Custom… takes a speed in MiB/s or a percent of the line speed.
  it("the limit badge sets a custom percent limit", async () => {
    const { calls } = setup({
      "PUT /api/v1/status": {
        ...status,
        bandwidth_limit: 0,
        bandwidth_percent: 60,
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Limit 5.0 MiB/s" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "Custom…" }));
    const dialog = await screen.findByRole("dialog");
    const setBtn = within(dialog).getByRole("button", { name: "Set limit" });
    expect((setBtn as HTMLButtonElement).disabled).toBe(true);
    await userEvent.type(within(dialog).getByLabelText("Limit"), "60%");
    await userEvent.click(setBtn);
    expect(
      await screen.findByRole("button", { name: "Limit 60%" }),
    ).toBeTruthy();
    const put = calls.find(
      (c) => c.method === "PUT" && c.path === "/api/v1/status",
    )!;
    expect(JSON.parse(put.body as string)).toEqual({ bandwidth_percent: 60 });
  });

  // Pause all must call the API and flip to Resume all.
  it("Pause all PUTs the flag and the button becomes Resume all", async () => {
    const { calls } = setup();
    const btn = await screen.findByRole("button", { name: "Pause all" });
    await waitFor(() =>
      expect((btn as HTMLButtonElement).disabled).toBe(false),
    );
    await userEvent.click(btn);
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Until resumed" }),
    );
    await screen.findByRole("button", { name: "Resume all" });
    const put = calls.find(
      (c) => c.method === "PUT" && c.path === "/api/v1/status",
    )!;
    expect(JSON.parse(put.body as string)).toEqual({ downloads_paused: true });
  });

  // The theme toggle must switch <html data-theme> and survive a reload via localStorage.
  it("the theme toggle switches data-theme and remembers the choice", async () => {
    window.localStorage.setItem("gonzo.theme", "dark");
    document.documentElement.dataset.theme = "dark";
    setup();
    await userEvent.click(screen.getByRole("button", { name: "Switch theme" }));
    expect(document.documentElement.dataset.theme).toBe("light");
    expect(window.localStorage.getItem("gonzo.theme")).toBe("light");
    await userEvent.click(screen.getByRole("button", { name: "Switch theme" }));
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(window.localStorage.getItem("gonzo.theme")).toBe("dark");
  });

  // Every screen of the design must render inside the shell, not a blank page.
  it.each(
    ROUTE_TABLE.filter((r) => r.route !== "job" && r.route !== "setup").map(
      (r) => [r.route, r.path],
    ),
  )("%s renders a heading inside the shell", async (_route, path) => {
    window.location.hash = `#/${path}`;
    setup();
    expect(screen.getByRole("navigation", { name: "Primary" })).toBeTruthy();
    expect(
      (await screen.findAllByRole("heading", { level: 1 })).length,
    ).toBeGreaterThan(0);
    expect(screen.getByRole("main")).toBeTruthy();
  });

  it("shows the job screen for #/job/<id>", async () => {
    window.location.hash = "#/job/a";
    setup({
      "GET /api/v1/jobs/a": {
        job: job("a"),
        transitions: [
          { from: "queued", to: "downloading", at: "2026-01-01T00:00:00Z" },
        ],
      },
    });
    expect(
      await screen.findByRole("heading", { name: "Show a", level: 1 }),
    ).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Timeline" })).toBeTruthy();
    expect(screen.getByText("Downloading", { selector: "b" })).toBeTruthy();
  });

  // The queue table and the full-queue link come from the API; the waiting job shows what it needs.
  it("the dashboard shows the queue table and the job that waits for space", async () => {
    setup();
    expect(
      (
        await within(await screen.findByRole("table")).findByRole("link", {
          name: "Show a",
        })
      ).getAttribute("href"),
    ).toBe("#/job/a");
    expect(screen.getByText(/needs 2.0 KiB free/)).toBeTruthy();
    expect(
      screen.getByRole("link", { name: "Open Downloads (2)" }),
    ).toBeTruthy();
  });

  // The tuner's lowering arrives on the "tuner" topic; Undo must call the undo
  // route of that server and say it is pinned.
  it("shows a toast when the tuner slows a server down, and Undo pins the previous count", async () => {
    const api = setup({
      "POST /api/v1/servers/s1/tuning/undo": {
        server_id: "s1",
        tuned: 60,
        override: 60,
        mode: "pin",
      },
      "PUT /api/v1/servers/s1/tuning": {
        server_id: "s1",
        tuned: 60,
        override: null,
        mode: "auto",
      },
    });
    act(() => FakeEventSource.last.emit("hello", { seq: 1 }));
    act(() =>
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "tuner",
            key: "s1",
            data: {
              server_id: "s1",
              name: "Bravo US",
              from: 60,
              to: 40,
              kind: "backoff",
              reason: "errors",
              at: "2026-12-13T10:00:00Z",
            },
          },
        ],
      }),
    );
    expect(await screen.findByText("Bravo US slowed down")).toBeTruthy();
    expect(
      screen.getByText("Tuner reduced it to 40 connections after errors"),
    ).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Undo" }));
    expect(
      await screen.findByText("Bravo US pinned at 60 connections"),
    ).toBeTruthy();
    expect(
      api.calls.filter(
        (c) =>
          c.method === "POST" && c.path === "/api/v1/servers/s1/tuning/undo",
      ),
    ).toHaveLength(1);
    expect(screen.queryByText("Bravo US slowed down")).toBeNull();

    await userEvent.click(screen.getByRole("button", { name: "Clear pin" }));
    await waitFor(() =>
      expect(
        screen.queryByText("Bravo US pinned at 60 connections"),
      ).toBeNull(),
    );
    const put = api.calls.find(
      (c) => c.method === "PUT" && c.path === "/api/v1/servers/s1/tuning",
    );
    expect(JSON.parse(String(put?.body))).toEqual({ mode: "auto" });
  });

  it("says so when there is nothing left to undo", async () => {
    setup({
      "POST /api/v1/servers/s1/tuning/undo": new Response(
        JSON.stringify({ error: "nothing to undo" }),
        { status: 409 },
      ),
    });
    act(() => FakeEventSource.last.emit("hello", { seq: 1 }));
    act(() =>
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "tuner",
            key: "s1",
            data: {
              server_id: "s1",
              name: "Bravo US",
              from: 60,
              to: 40,
              kind: "backoff",
              reason: "",
              at: "",
            },
          },
        ],
      }),
    );
    await userEvent.click(await screen.findByRole("button", { name: "Undo" }));
    expect(
      await screen.findByText(/the tuner has changed it since/i),
    ).toBeTruthy();
  });

  it("shows the offline banner while the stream reconnects", async () => {
    setup();
    act(() => FakeEventSource.last.fail());
    expect(
      (await screen.findAllByText(/Reconnecting/)).length,
    ).toBeGreaterThanOrEqual(2);
  });
});

describe("drop and paste", () => {
  const dupes = {
    "POST /api/v1/jobs/check-duplicates": ({
      init,
    }: {
      init: RequestInit | undefined;
    }) => {
      const f = init?.body as FormData;
      const n = f.getAll("nzb").length + f.getAll("url").length;
      return {
        items: Array.from({ length: n }, (_, i) => ({
          index: i,
          name: "x",
          matches: [],
        })),
      };
    },
    "GET /api/v1/categories": { categories: [] },
  };

  // Fails if a dropped NZB on a page other than the queue is ignored (or sent without asking), or a file that is not an NZB opens the dialog.
  it("NZB files dropped on any page open Add download with them listed", async () => {
    setup(dupes);
    await screen.findByRole("heading", { name: "Overview" });
    fireEvent.drop(window, {
      dataTransfer: {
        types: ["Files"],
        files: [
          new File(["<nzb/>"], "Show.S01E01.nzb"),
          new File(["x"], "notes.txt"),
        ],
      },
    });
    const dialog = await screen.findByRole("dialog", { name: "Add download" });
    expect(window.location.hash).toBe("#/add");
    const list = await within(dialog).findByRole("list", {
      name: "Files to add",
    });
    expect(within(list).getByText("Show.S01E01.nzb")).toBeTruthy();
    expect(within(list).queryByText("notes.txt")).toBeNull();
  });

  // GONZBD-283: any download file opens the one dialog, which names the protocol of each row.
  it("torrent and Metalink files dropped on any page open Add download with their protocol", async () => {
    setup(dupes);
    await screen.findByRole("heading", { name: "Overview" });
    fireEvent.drop(window, {
      dataTransfer: {
        types: ["Files"],
        files: [
          new File(["d8:announce"], "Movie.torrent"),
          new File(["<metalink/>"], "Disc.meta4"),
        ],
      },
    });
    const dialog = await screen.findByRole("dialog", { name: "Add download" });
    const list = await within(dialog).findByRole("list", {
      name: "Files to add",
    });
    const proto = (name: string) =>
      within(list)
        .getByText(name)
        .closest("li")
        ?.querySelector("[data-protocol]")
        ?.getAttribute("data-protocol");
    expect(proto("Movie.torrent")).toBe("torrent");
    expect(proto("Disc.meta4")).toBe("http");
  });

  it("a magnet link pasted outside a text field opens Add download with it", async () => {
    setup(dupes);
    await screen.findByRole("heading", { name: "Overview" });
    fireEvent.paste(document.body, {
      clipboardData: {
        files: [],
        getData: () => "magnet:?xt=urn:btih:abc&dn=Linux",
      },
    });
    const dialog = await screen.findByRole("dialog", { name: "Add download" });
    const list = await within(dialog).findByRole("list", {
      name: "Files to add",
    });
    expect(
      list.querySelector("[data-protocol]")?.getAttribute("data-protocol"),
    ).toBe("torrent");
  });

  it("the drop-anywhere panel of the queue names Add download, not NZB files", async () => {
    setup(dupes);
    window.location.hash = "#/downloads";
    const panel = await screen.findByRole("region", {
      name: "Add download by dropping files",
    });
    expect(panel.textContent).toContain("Add download");
    expect(panel.textContent).not.toMatch(/NZB files/);
  });

  it("a drop without an NZB does not open the dialog", async () => {
    setup(dupes);
    await screen.findByRole("heading", { name: "Overview" });
    fireEvent.drop(window, {
      dataTransfer: { types: ["Files"], files: [new File(["x"], "notes.txt")] },
    });
    await new Promise((r) => setTimeout(r, 20));
    expect(screen.queryByRole("dialog", { name: "Add download" })).toBeNull();
  });

  // Fails if Cmd+V / Ctrl+V of an NZB URL on a page outside a text field is ignored, or the URL is sent without the dialog.
  it("an NZB URL pasted with Cmd+V or Ctrl+V opens Add download with it listed", async () => {
    const { calls } = setup(dupes);
    await screen.findByRole("heading", { name: "Overview" });
    fireEvent.paste(document.body, {
      clipboardData: {
        files: [],
        getData: () => "https://indexer.example/get/abc.nzb?apikey=secret",
      },
    });
    const dialog = await screen.findByRole("dialog", { name: "Add download" });
    const list = await within(dialog).findByRole("list", {
      name: "Files to add",
    });
    // The list shows the URL without its query, which may hold the indexer key.
    expect(
      within(list).getByRole("button", {
        name: "Remove file indexer.example/get/abc.nzb",
      }),
    ).toBeTruthy();
    expect(within(list).queryByText(/secret/)).toBeNull();
    expect(
      calls.some((c) => c.method === "POST" && c.path === "/api/v1/jobs"),
    ).toBe(false);
  });

  // Fails if pasting text into a field (typing) is taken over, or text that is not a URL opens the dialog.
  it("leaves a paste into a text field and a paste of plain text alone", async () => {
    setup(dupes);
    await screen.findByRole("heading", { name: "Overview" });
    fireEvent.paste(document.body, {
      clipboardData: { files: [], getData: () => "just some words" },
    });
    const field = document.createElement("input");
    document.body.appendChild(field);
    fireEvent.paste(field, {
      clipboardData: { files: [], getData: () => "https://example.com/a.nzb" },
    });
    field.remove();
    await new Promise((r) => setTimeout(r, 20));
    expect(screen.queryByRole("dialog", { name: "Add download" })).toBeNull();
  });
});

describe("Shell header instance name", () => {
  afterEach(() => act(() => setInstanceName("")));

  it("shows the instance name of Settings > General in the header and follows a save without a reload", async () => {
    // Fails if the breadcrumb root keeps the fixed product name, the name is not read from
    // the settings, or a save in Settings > General needs a reload to reach the header.
    const general = {
      instance_name: "Basement",
      time_zone: "UTC",
      base_url: "",
      base_url_running: "",
      base_url_provisioned: false,
      restart_required: false,
    };
    window.location.hash = "#/settings/general";
    setup({
      "GET /api/v1/settings/general": general,
      "PUT /api/v1/settings/general": { ...general, instance_name: "Garage" },
    });
    const crumbs = () =>
      // The first banner is the top bar; the page's own header comes after it.
      within(screen.getAllByRole("banner")[0]!).getByRole("navigation", {
        name: "Breadcrumb",
      });
    await waitFor(() => expect(crumbs().textContent).toMatch(/^Basement/));
    const field = await screen.findByLabelText("Instance name");
    await waitFor(() =>
      expect((field as HTMLInputElement).value).toBe("Basement"),
    );
    await userEvent.clear(field);
    await userEvent.type(field, "Garage");
    await userEvent.click(
      screen.getByRole("button", { name: "Save general settings" }),
    );
    await waitFor(() => expect(crumbs().textContent).toMatch(/^Garage/));
    expect(document.title).toContain("Garage");
  });
});

describe("Shell header resources", () => {
  const summary = {
    time: "2026-05-01T12:00:00Z",
    interval_seconds: 2,
    process: {
      cpu_percent: 80,
      worker_cpu_percent: 0,
      cpu_cores: 4,
      resident_bytes: 150 * 1024 * 1024,
      go_bytes: 90 * 1024 * 1024,
      goroutines: 40,
      cgroup: false,
      cgroup_cpu_percent: 0,
      cgroup_cpu_limit: 0,
      cgroup_throttled_sec: 0,
      cgroup_memory_bytes: 0,
      cgroup_memory_max_bytes: 0,
    },
  };
  const prefs = (show: boolean) => ({
    theme: "system",
    density: "comfortable",
    speed_units: "bytes",
    language: "auto",
    time_range: "1h",
    show_resources: show,
    dashboard: { cards: [] },
  });

  it("shows CPU and memory next to the speed", async () => {
    // Fails if the readout is missing from the status group of the top bar.
    setup({
      "GET /api/v1/metrics": { summary, families: [] },
      "GET /api/v1/me/preferences": prefs(true),
    });
    const group = screen.getByRole("group", { name: "Download status" });
    expect(await within(group).findByText("CPU 20%")).toBeTruthy();
    expect(within(group).getByText("RAM 150 MiB")).toBeTruthy();
  });

  it("hides them when the user turned them off", async () => {
    // Fails if the preference does not reach the top bar.
    setup({
      "GET /api/v1/metrics": { summary, families: [] },
      "GET /api/v1/me/preferences": prefs(false),
    });
    await new Promise((r) => setTimeout(r, 100));
    expect(screen.queryByText(/^CPU \d+%$/)).toBeNull();
    expect(screen.queryByText(/^RAM /)).toBeNull();
  });
});
