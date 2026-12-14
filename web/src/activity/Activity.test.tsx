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
import { Shell } from "../shell/Shell.tsx";
import { idleStatus, queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import {
  activityQuery,
  dayHeading,
  groupByDay,
  logLine,
  lookOf,
  matches,
  sourceLabel,
  sources,
  type ActivityEvent,
} from "./model.ts";

const at = (hms: string, daysAgo = 0) => {
  const [h, m, s] = hms.split(":").map(Number) as [number, number, number];
  const d = new Date();
  d.setDate(d.getDate() - daysAgo);
  d.setHours(h, m, s, 0);
  return d.toISOString();
};

const ev = (id: number, over: Partial<ActivityEvent> = {}): ActivityEvent => ({
  id,
  at: at("14:00:00"),
  type: "job.completed",
  source: "job",
  level: "success",
  title: `Entry ${id}`,
  detail: `Detail ${id}`,
  read: true,
  ...over,
});

const page = (
  events: ActivityEvent[],
  counts = { all: events.length, unread: 0, warn: 0, error: 0, audit: 0 },
  next = "",
) => ({ events, next_cursor: next, counts });

const logs = (level = "info") => ({
  entries: [
    {
      seq: 1,
      time: at("14:22:09"),
      level: "ERROR" as const,
      msg: "server down",
      line: JSON.stringify({
        time: at("14:22:09"),
        level: "ERROR",
        msg: "server down",
        server: "delta",
        apikey: "[redacted]",
      }),
    },
  ],
  level: { level, base: "info" },
});

function routes(extra: Record<string, unknown> = {}) {
  return {
    "GET /api/v1/status": idleStatus,
    "GET /api/v1/queue": queueList([]),
    "GET /api/v1/queue/summary": queueSummary(),
    "GET /api/v1/servers": [],
    "GET /api/v1/activity": page(
      [
        ev(3, {
          type: "storage.intake_paused",
          source: "storage",
          level: "warn",
          title: "Incomplete volume at 88%",
          detail: "/downloads/incomplete has 61 GB free.",
          read: false,
        }),
        ev(2, {
          type: "job.failed",
          level: "error",
          title: "Elephants.Dream.Restored.1080p failed",
          detail: "Verify: 1.7% short after repair.",
          read: false,
        }),
        ev(1, {
          type: "audit.apikey.regenerate",
          source: "audit",
          level: "warn",
          title: "API key for Radarr regenerated",
          at: at("09:00:00", 1),
        }),
      ],
      { all: 214, unread: 2, warn: 6, error: 3, audit: 18 },
    ),
    "GET /api/v1/logs": logs(),
    "POST /api/v1/logs/subscribe": { lease_seconds: 30 },
    "POST /api/v1/activity/read": { marked: 2, unread: 0 },
    ...extra,
  };
}

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/activity";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("model helpers", () => {
  // A wrong icon or colour for a failure would make it look routine in the list.
  it("picks the icon and tone of an entry from its type", () => {
    expect(lookOf({ type: "job.failed", level: "error" })).toEqual({
      icon: "circle-x",
      tone: "bad",
    });
    expect(lookOf({ type: "storage.intake_paused", level: "warn" }).tone).toBe(
      "warn",
    );
    expect(lookOf({ type: "something.new", level: "success" }).tone).toBe(
      "good",
    );
  });

  // Day headings that ignore the local day would file late-night entries under the wrong date.
  it("groups entries by local day with Today and Yesterday headings", () => {
    const now = new Date();
    const groups = groupByDay([
      ev(3, { at: at("15:00:00") }),
      ev(2, { at: at("08:00:00") }),
      ev(1, { at: at("23:00:00", 1) }),
    ]);
    expect(groups.map((g) => g.events.length)).toEqual([2, 1]);
    expect(dayHeading(at("10:00:00"), now)).toMatch(/^Today · /);
    expect(dayHeading(at("10:00:00", 1), now)).toMatch(/^Yesterday · /);
    expect(dayHeading(at("10:00:00", 5), now)).not.toMatch(/·/);
  });

  // Plugins write activity entries (source "plugin"): the filter must offer them.
  it("lists plugins in the source filter and labels their entries", () => {
    expect(sources().map((s) => s.value)).toContain("plugin");
    expect(sourceLabel("plugin")).toBe("Plugin");
    expect(activityQuery({ tab: "all", source: "plugin", q: "" })).toContain(
      "source=plugin",
    );
  });

  // A tab that sends the wrong filter would list entries the tab's count does not describe.
  it("turns the tabs into API filters and applies the same filters to live entries", () => {
    expect(activityQuery({ tab: "warn", source: "", q: "" })).toContain(
      "level=warn",
    );
    expect(activityQuery({ tab: "err", source: "job", q: " x " })).toBe(
      "level=error&source=job&q=x&limit=50",
    );
    // The audit tab forces the audit source, whatever the select says.
    expect(activityQuery({ tab: "audit", source: "job", q: "" })).toContain(
      "source=audit",
    );
    const e = ev(1, { level: "warn", read: false, source: "storage" });
    expect(matches(e, { tab: "unread", source: "", q: "" })).toBe(true);
    expect(matches(e, { tab: "err", source: "", q: "" })).toBe(false);
    expect(matches(e, { tab: "all", source: "job", q: "" })).toBe(false);
    expect(matches(e, { tab: "all", source: "", q: "DETAIL 1" })).toBe(true);
  });

  // Log lines that lose their fields would hide why something failed.
  it("shows a log line with time, level and message first and the fields after", () => {
    const line = logLine(logs().entries[0]!);
    expect(line).toMatch(
      /^\{"t":"\d\d:\d\d:\d\d","lvl":"error","msg":"server down"/,
    );
    expect(line).toContain('"server":"delta"');
    expect(line).not.toContain('"time"');
  });
});

describe("Activity screen", () => {
  // Fails if the screen drops the tabs and their counts, the filters, or the artboard's sections.
  it("renders the artboard: tabs with counts, filters, day heading, entries and raw logs", async () => {
    setup();
    await screen.findByRole("heading", { name: "Activity log", level: 1 });
    const tabs = screen.getByRole("tablist");
    for (const [name, n] of [
      ["All", "214"],
      ["Unread", "2"],
      ["Warnings", "6"],
      ["Errors", "3"],
      ["Audit", "18"],
    ] as const) {
      expect(
        within(tabs).getByRole("tab", { name: `${name}${n}` }),
      ).toBeTruthy();
    }
    expect(screen.getByRole("textbox", { name: "Search events" })).toBeTruthy();
    expect(screen.getByRole("combobox", { name: "Source" })).toBeTruthy();
    expect(screen.getByRole("switch", { name: "Follow live" })).toHaveProperty(
      "checked",
      true,
    );
    expect(screen.getByRole("button", { name: "Mark all read" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Export" })).toBeTruthy();
    expect(await screen.findByText("Incomplete volume at 88%")).toBeTruthy();
    expect(screen.getByText(/^Today · /)).toBeTruthy();
    expect(screen.getByText(/^Yesterday · /)).toBeTruthy();
    // Unread entries carry a dot button; read ones do not.
    expect(
      screen.getAllByRole("button", { name: /^Mark as read:/ }),
    ).toHaveLength(2);
    expect(screen.getByRole("heading", { name: "Raw logs" })).toBeTruthy();
    expect(screen.getByText("Structured JSON, redacted")).toBeTruthy();
    await screen.findByText(/"msg":"server down"/);
    expect(screen.getByRole("button", { name: "Download logs" })).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "Debug for 15 min" }),
    ).toBeTruthy();
  });

  // Fails if a tab or source change does not reach the API as a filter.
  it("filters through the tabs and the source select", async () => {
    const api = setup();
    const user = userEvent.setup();
    await screen.findByText("Incomplete volume at 88%");
    await user.click(screen.getByRole("tab", { name: /^Errors/ }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.path === "/api/v1/activity" && c.search.includes("level=error"),
        ),
      ).toBe(true),
    );
    await user.click(screen.getByRole("tab", { name: /^All/ }));
    await user.selectOptions(
      screen.getByRole("combobox", { name: "Source" }),
      "storage",
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.path === "/api/v1/activity" &&
            c.search.includes("source=storage"),
        ),
      ).toBe(true),
    );
  });

  // Fails if read state is not sent to the API, so a reload would bring the entries back as unread.
  it("marks one entry or all entries as read", async () => {
    const api = setup({
      "POST /api/v1/activity/read": ({ init }: { init?: RequestInit }) => ({
        marked: 1,
        unread: String(init?.body).includes('"all":true') ? 0 : 1,
      }),
    });
    const user = userEvent.setup();
    await screen.findByText("Incomplete volume at 88%");
    await user.click(
      screen.getByRole("button", {
        name: "Mark as read: Incomplete volume at 88%",
      }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) =>
            c.path === "/api/v1/activity/read" &&
            String(c.body).includes('"ids":[3]'),
        ),
      ).toBeTruthy(),
    );
    await user.click(screen.getByRole("button", { name: "Mark all read" }));
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) =>
            c.path === "/api/v1/activity/read" &&
            String(c.body).includes('"all":true'),
        ),
      ).toBeTruthy(),
    );
    await waitFor(() =>
      expect(
        screen.queryAllByRole("button", { name: /^Mark as read:/ }),
      ).toHaveLength(0),
    );
  });

  // Fails if "Load earlier events" does not continue from the cursor, or never goes away on the last page.
  it("loads earlier events from the cursor", async () => {
    const api = setup({
      "GET /api/v1/activity": ({ url }: { url: URL }) =>
        url.searchParams.get("cursor")
          ? page([ev(1, { title: "Older entry" })])
          : page([ev(2, { title: "Newer entry" })], undefined, "2"),
    });
    const user = userEvent.setup();
    await screen.findByText("Newer entry");
    await user.click(
      screen.getByRole("button", { name: "Load earlier events" }),
    );
    await screen.findByText("Older entry");
    expect(api.calls.some((c) => c.search.includes("cursor=2"))).toBe(true);
    expect(
      screen.queryByRole("button", { name: "Load earlier events" }),
    ).toBeNull();
  });

  // Fails if a live entry is not shown, or if switching Follow live off does not stop it.
  it("adds live entries on top while following and stops when following is off", async () => {
    setup();
    const user = userEvent.setup();
    await screen.findByText("Incomplete volume at 88%");
    const src = FakeEventSource.last;
    act(() => {
      src.emit("hello", { seq: 0, gap: false });
      src.emit("batch", {
        seq: 1,
        items: [
          {
            topic: "activity",
            key: "9",
            data: ev(9, { title: "Live entry", level: "info", read: false }),
          },
        ],
      });
    });
    await screen.findByText("Live entry");
    await user.click(screen.getByRole("switch", { name: "Follow live" }));
    act(() => {
      src.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "activity",
            key: "10",
            data: ev(10, { title: "Missed entry", level: "info", read: false }),
          },
        ],
      });
    });
    await waitFor(() => expect(screen.queryByText("Missed entry")).toBeNull());
  });

  // Fails if the raw log ignores the level control or the debug button does not ask for a bounded raise.
  it("filters the raw log by level and raises debug for 15 minutes", async () => {
    const api = setup({
      "PUT /api/v1/logs/level": ({ init }: { init?: RequestInit }) => ({
        level: "debug",
        base: "info",
        until: (JSON.parse(String(init?.body)) as { until: string }).until,
      }),
    });
    const user = userEvent.setup();
    await screen.findByText(/"msg":"server down"/);
    await user.click(screen.getByRole("radio", { name: "warn" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.path === "/api/v1/logs" && c.search.includes("level=warn"),
        ),
      ).toBe(true),
    );
    await user.click(screen.getByRole("button", { name: "Debug for 15 min" }));
    await waitFor(() => {
      const put = api.calls.find(
        (c) => c.method === "PUT" && c.path === "/api/v1/logs/level",
      );
      expect(put).toBeTruthy();
      const b = JSON.parse(String(put!.body)) as {
        level: string;
        until: string;
      };
      expect(b.level).toBe("debug");
      const mins = (new Date(b.until).getTime() - Date.now()) / 60000;
      expect(mins).toBeGreaterThan(14);
      expect(mins).toBeLessThan(16);
    });
    await screen.findByRole("button", {
      name: /^Debug until \d\d:\d\d · Stop$/,
    });
  });

  // Fails if the view does not subscribe (no log lines would ever stream), or shows lines from the stream twice.
  it("subscribes to the log topic and appends streamed lines", async () => {
    const api = setup();
    await screen.findByText(/"msg":"server down"/);
    expect(
      api.calls.some(
        (c) => c.method === "POST" && c.path === "/api/v1/logs/subscribe",
      ),
    ).toBe(true);
    const src = FakeEventSource.last;
    const line = {
      seq: 2,
      time: at("15:00:00"),
      level: "WARN",
      msg: "free space low",
      line: JSON.stringify({
        time: at("15:00:00"),
        level: "WARN",
        msg: "free space low",
        pct: 88,
      }),
    };
    act(() => {
      src.emit("hello", { seq: 0, gap: false });
      src.emit("batch", {
        seq: 1,
        items: [{ topic: "log", key: "2", data: { lines: [line] } }],
      });
    });
    await screen.findByText(/"msg":"free space low"/);
    act(() => {
      src.emit("batch", {
        seq: 2,
        items: [{ topic: "log", key: "2", data: { lines: [line] } }],
      });
    });
    expect(screen.getAllByText(/"msg":"free space low"/)).toHaveLength(1);
  });

  // Fails if an API failure leaves a blank screen instead of a message with a way to retry.
  it("explains a failure to load", async () => {
    setup({
      "GET /api/v1/activity": new Response(JSON.stringify({ error: "boom" }), {
        status: 500,
      }),
    });
    expect(
      await screen.findByText("Could not load the activity log"),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Retry" })).toBeTruthy();
  });

  // Fails if an empty log shows an empty frame instead of saying nothing happened yet.
  it("says so when nothing has happened", async () => {
    setup({ "GET /api/v1/activity": page([]) });
    expect(await screen.findByText("Nothing has happened yet")).toBeTruthy();
  });
});

describe("bell and toasts", () => {
  // Fails if the bell loses its unread count (the badge and the label), or the sidebar badge stops following it.
  it("shows the unread count on the bell and the sidebar badge", async () => {
    setup();
    expect(
      await screen.findByRole("button", { name: "Notifications, 2 unread" }),
    ).toBeTruthy();
    const nav = screen.getByRole("navigation", { name: "Primary" });
    expect(
      within(nav).getByText("Activity log").closest("a")!.textContent,
    ).toContain("2");
  });

  // Fails if the bell does not open a panel with the latest entries and a way to mark them read.
  it("opens a panel with the latest entries and marks them all read", async () => {
    const api = setup();
    const user = userEvent.setup();
    window.location.hash = "#/dashboard";
    const bell = await screen.findByRole("button", {
      name: "Notifications, 2 unread",
    });
    await user.click(bell);
    const panel = screen.getByRole("region", { name: "Latest activity" });
    expect(
      within(panel).getByText("Elephants.Dream.Restored.1080p failed"),
    ).toBeTruthy();
    expect(
      within(panel).getByRole("link", { name: "Open the activity log" }),
    ).toBeTruthy();
    await user.click(
      within(panel).getByRole("button", { name: "Mark all read" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) =>
            c.path === "/api/v1/activity/read" &&
            String(c.body).includes('"all":true'),
        ),
      ).toBe(true),
    );
    await screen.findByRole("button", { name: "Notifications" });
  });

  // Fails if a warning or error arriving on the stream shows no toast, or if routine entries do.
  it("toasts warnings and errors from the stream, not routine entries", async () => {
    setup();
    await screen.findByRole("button", { name: "Notifications, 2 unread" });
    const src = FakeEventSource.last;
    act(() => {
      src.emit("batch", {
        seq: 1,
        items: [
          {
            topic: "activity",
            key: "20",
            data: ev(20, { title: "Quiet entry", level: "info", read: false }),
          },
          {
            topic: "activity",
            key: "21",
            data: ev(21, {
              type: "server.down",
              source: "server",
              level: "error",
              title: "Delta marked down",
              read: false,
            }),
          },
        ],
      });
    });
    const toast = await screen.findByRole("alert");
    expect(within(toast).getByText("Delta marked down")).toBeTruthy();
    expect(
      screen.queryByText("Quiet entry", { selector: ".az-toast__title" }),
    ).toBeNull();
    await screen.findByRole("button", { name: "Notifications, 4 unread" });
    await userEvent
      .setup()
      .click(within(toast).getByRole("button", { name: "Dismiss" }));
    await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
  });
});
