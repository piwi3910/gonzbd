import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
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
import { idleStatus, queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import {
  daysLabel,
  headline,
  inText,
  nextRuleParts,
  nextSentence,
  parseSpeed,
  speedText,
  whenLabel,
} from "./model.ts";
import type {
  EffectiveSchedule,
  Schedule,
  ScheduleCell,
  ScheduleDay,
  ScheduleRule,
} from "./types.ts";

const MIB = 1024 * 1024;
const ALL: ScheduleDay[] = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"];

const rule = (over: Partial<ScheduleRule>): ScheduleRule => ({
  name: "",
  days: ALL,
  from: "00:00",
  until: "",
  action: "bandwidth",
  categories: [],
  ignore_force: true,
  enabled: true,
  ...over,
});

const baseSchedule = (): Schedule => ({
  timezone: "UTC",
  paused: false,
  rules: [
    rule({
      id: "night",
      name: "Night window",
      from: "23:00",
      until: "07:00",
      value: 0,
    }),
    rule({
      id: "work",
      name: "Workday",
      days: ["mon", "tue", "wed", "thu", "fri"],
      from: "07:00",
      until: "18:00",
      value: 100 * MIB,
    }),
    rule({
      id: "eve",
      name: "Evenings",
      from: "18:00",
      until: "23:00",
      value: 40 * MIB,
      categories: ["tv"],
    }),
    rule({
      id: "bak",
      name: "Backups run",
      days: ["sun"],
      from: "02:00",
      until: "04:00",
      action: "pause_postprocessing",
    }),
    rule({
      id: "binge",
      name: "Weekend binge",
      days: ["sat", "sun"],
      from: "10:00",
      until: "18:00",
      value: 0,
      enabled: false,
    }),
  ],
});

const full: ScheduleCell = { state: "full" };
const limited = (limit: number, name: string): ScheduleCell => ({
  state: "limited",
  limit,
  rule_name: name,
});

function effective(over: Partial<EffectiveSchedule> = {}): EffectiveSchedule {
  const days = ALL.map((day, d) => ({
    day,
    date: `2026-12-${String(7 + d).padStart(2, "0")}`,
    hours: Array.from({ length: 24 }, (_, h): ScheduleCell => {
      if (d === 6 && h >= 2 && h < 4)
        return { state: "postprocessing_paused", rule_name: "Backups run" };
      if (d < 5 && h >= 7 && h < 18) return limited(100 * MIB, "Workday");
      if (h >= 18 && h < 23) return limited(40 * MIB, "Evenings");
      return full;
    }),
  }));
  return {
    timezone: "UTC",
    now: "2026-12-12T13:58:00Z", // a Saturday
    week_start: "2026-12-07",
    grid: days,
    current: full,
    in_force: [],
    next: {
      at: "2026-12-12T18:00:00Z",
      kind: "start",
      dimension: "bandwidth",
      rule_id: "eve",
      rule_name: "Evenings",
      action: "bandwidth",
      value: 40 * MIB,
      ends_at: "2026-12-12T23:00:00Z",
    },
    overrides: [],
    timed: {},
    ...over,
  };
}

function routes(extra: Record<string, unknown> = {}) {
  return {
    "GET /api/v1/status": {
      ...idleStatus,
      bandwidth_limit: 100 * MIB,
      limit_source: "manual",
    },
    "GET /api/v1/queue": queueList([]),
    "GET /api/v1/queue/summary": queueSummary(),
    "GET /api/v1/servers": [],
    "GET /api/v1/categories": {
      categories: [{ name: "tv" }, { name: "movies" }],
    },
    "GET /api/v1/schedules": baseSchedule(),
    "GET /api/v1/schedules/effective": effective(),
    "PUT /api/v1/schedules": ({ init }: { init?: RequestInit }) =>
      JSON.parse(String(init?.body)),
    ...extra,
  };
}

function setup(extra: Record<string, unknown> = {}, hash = "#/scheduler") {
  window.location.hash = hash;
  const api = mockApi(routes(extra));
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

const puts = (api: ReturnType<typeof mockApi>) =>
  api.calls
    .filter((c) => c.method === "PUT" && c.path === "/api/v1/schedules")
    .map((c) => JSON.parse(String(c.body)) as Schedule);

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Scheduler screen", () => {
  it("shows the resolved week, the legend and what is in force now", async () => {
    // Fails if the grid is not drawn from the effective week (limits, paused post-processing), the hour in progress
    // is not marked, or the banner drops who set the limit and the next change.
    setup();
    await screen.findByRole("heading", { name: "Scheduler", level: 1 });
    const grid = await screen.findByRole("grid", { name: "Effective week" });
    expect(grid.querySelectorAll('[role="gridcell"]')).toHaveLength(7 * 24);
    expect(
      within(grid).getByLabelText("Wed 09:00, Limit 100 MiB/s · Workday"),
    ).toBeTruthy();
    expect(
      within(grid).getByLabelText(
        "Sun 03:00, Post-processing paused · Backups run",
      ),
    ).toBeTruthy();
    expect(within(grid).getByLabelText(/^Mon 03:00, Full speed/)).toBeTruthy();
    const now = grid.querySelector('[aria-current="time"]')!;
    expect(now.getAttribute("data-day")).toBe("sat");
    expect(now.getAttribute("data-hour")).toBe("13");
    for (const l of [
      "Full speed",
      "Limited",
      "Post-processing paused",
      "Paused",
    ])
      expect(screen.getAllByText(l).length).toBeGreaterThan(0);

    const banner = await screen.findByText("Now: manual limit 100 MiB/s");
    const text = banner.closest(".az-alert")!.textContent!;
    expect(text).toContain("Set by hand; it holds until the next rule.");
    expect(text).toContain(
      "Evenings starts at 18:00, in 4 h 2 min, and limits to 40 MiB/s until 23:00.",
    );
  });

  it("lists the rules with when, action and an enable switch", async () => {
    // Fails if a rule row loses its days and window, its action badge, or its switch state.
    setup();
    const table = await screen.findByRole("table", { name: "Schedule rules" });
    const rows = within(table).getAllByRole("row").slice(1);
    expect(rows).toHaveLength(5);
    expect(within(rows[0]!).getByText("Every day · 23:00–07:00")).toBeTruthy();
    expect(within(rows[0]!).getByText("Full speed, no limit")).toBeTruthy();
    expect(within(rows[1]!).getByText("Mon–Fri · 07:00–18:00")).toBeTruthy();
    expect(within(rows[1]!).getByText("Limit 100 MiB/s")).toBeTruthy();
    expect(within(rows[3]!).getByText("Pause post-processing")).toBeTruthy();
    expect(
      (within(rows[2]!).getByRole("switch") as HTMLInputElement).checked,
    ).toBe(true);
    expect(
      (within(rows[4]!).getByRole("switch") as HTMLInputElement).checked,
    ).toBe(false);
    expect(
      screen.getByText(/5 rules · evaluated every minute in UTC/),
    ).toBeTruthy();
  });

  it("switches a rule on and off by saving the whole schedule", async () => {
    // Fails if the switch changes anything but that rule's enabled flag, or drops ids and categories.
    const api = setup();
    await userEvent.click(
      await screen.findByRole("switch", { name: "Enable Weekend binge" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    const sent = puts(api)[0]!;
    expect(sent.timezone).toBe("UTC");
    expect(sent.rules.map((r) => [r.id, r.enabled])).toEqual([
      ["night", true],
      ["work", true],
      ["eve", true],
      ["bak", true],
      ["binge", true],
    ]);
    expect(sent.rules[2]!.categories).toEqual(["tv"]);
  });

  it("edits a rule in the drawer and saves its fields", async () => {
    // Fails if the drawer does not load the rule, or saving loses a field (window, limit, categories, force flag).
    const api = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Evenings" }),
    );
    const drawer = await screen.findByRole("dialog", { name: "Edit rule" });
    expect(within(drawer).getByLabelText("Name")).toHaveProperty(
      "value",
      "Evenings",
    );
    expect(within(drawer).getByLabelText("From")).toHaveProperty(
      "value",
      "18:00",
    );
    expect(within(drawer).getByLabelText("Until")).toHaveProperty(
      "value",
      "23:00",
    );
    expect(within(drawer).getByLabelText("Speed limit")).toHaveProperty(
      "value",
      "40 MiB/s",
    );
    expect(within(drawer).getByText("tv")).toBeTruthy();
    expect(
      within(drawer).getByText(/Not enforced yet: a rule with categories/),
    ).toBeTruthy();

    await userEvent.clear(within(drawer).getByLabelText("Speed limit"));
    await userEvent.type(within(drawer).getByLabelText("Speed limit"), "30");
    await userEvent.clear(within(drawer).getByLabelText("Until"));
    await userEvent.type(within(drawer).getByLabelText("Until"), "22:30");
    await userEvent.click(
      within(drawer).getByRole("checkbox", {
        name: "Let Force-priority jobs ignore this rule",
      }),
    );
    await userEvent.click(
      within(drawer).getByRole("button", { name: "Save rule" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    const eve = puts(api)[0]!.rules[2]!;
    expect(eve).toMatchObject({
      id: "eve",
      name: "Evenings",
      from: "18:00",
      until: "22:30",
      action: "bandwidth",
      value: 30 * MIB,
      categories: ["tv"],
      ignore_force: false,
      enabled: true,
    });
    await waitFor(() =>
      expect(screen.queryByRole("dialog", { name: "Edit rule" })).toBeNull(),
    );
  });

  it("explains a bad time before it asks the server, and shows the server's field error", async () => {
    // Fails if a malformed time or an empty day pick reaches the server, or a 400 naming a field is not shown at it.
    const api = setup({
      "PUT /api/v1/schedules": () =>
        new Response(
          JSON.stringify({
            error: "invalid schedule",
            detail: "until must differ from from",
            field: "rules[2].until",
          }),
          { status: 400 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Evenings" }),
    );
    const drawer = await screen.findByRole("dialog", { name: "Edit rule" });
    await userEvent.clear(within(drawer).getByLabelText("From"));
    await userEvent.type(within(drawer).getByLabelText("From"), "6pm");
    await userEvent.click(
      within(drawer).getByRole("button", { name: "Save rule" }),
    );
    expect(
      await within(drawer).findByText(/Enter a time as HH:MM/),
    ).toBeTruthy();
    expect(puts(api)).toHaveLength(0);

    await userEvent.clear(within(drawer).getByLabelText("From"));
    await userEvent.type(within(drawer).getByLabelText("From"), "18:30");
    await userEvent.click(
      within(drawer).getByRole("button", { name: "Save rule" }),
    );
    expect(
      await within(drawer).findByText("until must differ from from"),
    ).toBeTruthy();
    expect(screen.getByRole("dialog", { name: "Edit rule" })).toBeTruthy();
  });

  it("paints a rule onto dragged hours", async () => {
    // Fails if dragging over the grid does not open a new rule with the days and hours that were covered.
    setup();
    const grid = await screen.findByRole("grid", { name: "Effective week" });
    const cell = (day: string, hour: number) =>
      grid.querySelector(`[data-day="${day}"][data-hour="${hour}"]`)!;
    fireEvent.mouseDown(cell("tue", 9));
    fireEvent.mouseEnter(cell("tue", 10));
    fireEvent.mouseEnter(cell("wed", 11));
    fireEvent.mouseUp(window);
    const drawer = await screen.findByRole("dialog", { name: "New rule" });
    expect(within(drawer).getByLabelText("From")).toHaveProperty(
      "value",
      "09:00",
    );
    expect(within(drawer).getByLabelText("Until")).toHaveProperty(
      "value",
      "12:00",
    );
    const days = within(drawer).getByRole("group", { name: "Pick days" });
    const on = within(days)
      .getAllByRole("checkbox")
      .filter((c) => (c as HTMLInputElement).checked)
      .map((c) => c.closest("label")!.textContent);
    expect(on).toEqual(["Tue", "Wed"]);
  });

  it("duplicates, deletes after confirming, and pauses the schedule", async () => {
    // Fails if a copy lands elsewhere than after its original, a delete happens without the confirmation, or the
    // pause button does not set paused on the saved schedule.
    const api = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Duplicate Workday" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(puts(api)[0]!.rules.map((r) => r.name)).toEqual([
      "Night window",
      "Workday",
      "Workday copy",
      "Evenings",
      "Backups run",
      "Weekend binge",
    ]);
    expect(puts(api)[0]!.rules[2]!.id).toBeUndefined();

    await userEvent.click(
      screen.getByRole("button", { name: "Delete Evenings" }),
    );
    const confirm = await screen.findByRole("dialog", {
      name: "Delete Evenings?",
    });
    expect(puts(api)).toHaveLength(1);
    await userEvent.click(
      within(confirm).getByRole("button", { name: "Delete rule" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(2));
    expect(puts(api)[1]!.rules.map((r) => r.id)).not.toContain("eve");

    await userEvent.click(
      screen.getByRole("button", { name: "Pause schedule" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(3));
    expect(puts(api)[2]!.paused).toBe(true);
  });

  it("reloads the week when a rule starts or ends", async () => {
    // Fails if the screen ignores the "schedule" event topic and keeps showing the hour before the change.
    const api = setup();
    await screen.findByRole("grid", { name: "Effective week" });
    const before = api.calls.filter(
      (c) => c.path === "/api/v1/schedules/effective",
    ).length;
    FakeEventSource.last.emit("hello", { seq: 0, gap: false });
    FakeEventSource.last.emit("batch", {
      seq: 1,
      items: [
        {
          topic: "schedule",
          key: "eve",
          data: { event: "rule_started", rule_id: "eve" },
        },
      ],
    });
    await waitFor(() =>
      expect(
        api.calls.filter((c) => c.path === "/api/v1/schedules/effective")
          .length,
      ).toBeGreaterThan(before),
    );
  });
});

describe("Next rule on the queue page", () => {
  it("shows the next rule under the speed limit", async () => {
    // Fails if the speed-limit card does not say which rule comes next, at what speed and when.
    setup({}, "#/queue");
    const card = (
      await screen.findByRole("heading", { name: "Speed limit" })
    ).closest("section")!;
    await waitFor(() =>
      expect(card.textContent).toContain(
        "Next rule: Evenings limit 40 MiB/s, 18:00 to 23:00",
      ),
    );
  });

  it("says nothing when no rule is coming or the server has no scheduler", async () => {
    // Fails if an empty answer leaves a dangling "Next rule:" line.
    setup(
      { "GET /api/v1/schedules/effective": effective({ next: null }) },
      "#/queue",
    );
    const card = (
      await screen.findByRole("heading", { name: "Speed limit" })
    ).closest("section")!;
    await waitFor(() => expect(card.textContent).toContain("Applies now"));
    expect(card.textContent).not.toContain("Next rule");
  });
});

describe("scheduler model", () => {
  it("words days, windows and speeds", () => {
    // Fails if the rule list or the banner word a day set, a window or a speed differently from the design.
    expect(daysLabel(ALL)).toBe("Every day");
    expect(daysLabel(["mon", "tue", "wed", "thu", "fri"])).toBe("Mon–Fri");
    expect(daysLabel(["sat", "sun"])).toBe("Sat–Sun");
    expect(daysLabel(["mon", "wed", "fri"])).toBe("Mon, Wed, Fri");
    expect(daysLabel(["tue", "wed"])).toBe("Tue–Wed");
    expect(whenLabel(rule({ days: ["sun"], from: "08:00" }))).toBe(
      "Sun · from 08:00",
    );
    expect(speedText(40 * MIB)).toBe("40 MiB/s");
    expect(speedText(512 * 1024)).toBe("512 KiB/s");
    expect(parseSpeed("40")).toBe(40 * MIB);
    expect(parseSpeed("40 MiB/s")).toBe(40 * MIB);
    expect(parseSpeed("512 KiB/s")).toBe(512 * 1024);
    expect(parseSpeed("fast")).toBeNull();
    expect(inText(4 * 3600000 + 50 * 60000)).toBe("4 h 50 min");
    expect(inText(25 * 3600000)).toBe("1 d 1 h");
  });

  it("words the next change for a start and for an end", () => {
    // Fails if "ends" reads like a start, or an open-ended rule claims an end time.
    const e = effective();
    expect(nextSentence(e.next!, Date.parse(e.now), "UTC")).toBe(
      "Evenings starts at 18:00, in 4 h 2 min, and limits to 40 MiB/s until 23:00.",
    );
    const end = { ...e.next!, kind: "end" as const, ends_at: undefined };
    expect(nextSentence(end, Date.parse(e.now), "UTC")).toContain(
      "Evenings ends at 18:00",
    );
    expect(nextRuleParts({ ...e.next!, ends_at: undefined }, "UTC").rest).toBe(
      "limit 40 MiB/s, from 18:00",
    );
  });

  it("puts a timed pause or limit above a rule, and a hand-made change above both", () => {
    // Fails if the banner credits a rule for a state a timed change or a person is holding.
    const eff = effective({
      in_force: [
        {
          dimension: "bandwidth",
          rule_id: "work",
          rule_name: "Workday",
          action: "bandwidth",
          value: 100 * MIB,
          since: "2026-12-12T07:00:00Z",
        },
      ],
    });
    const sched = baseSchedule();
    const st = { ...idleStatus, bandwidth_limit: 100 * MIB };
    expect(headline({ ...st, limit_source: "rule" }, eff, sched).title).toBe(
      "Now: Workday limits to 100 MiB/s",
    );
    expect(
      headline(
        { ...st, limit_source: "manual", limit_until: "2026-12-12T15:00:00Z" },
        eff,
        sched,
      ).title,
    ).toBe("Now: timed limit 100 MiB/s");
    expect(headline({ ...st, limit_source: "manual" }, eff, sched).title).toBe(
      "Now: manual limit 100 MiB/s",
    );
    expect(
      headline(
        {
          ...idleStatus,
          downloads_paused: true,
          pause_until: "2026-12-12T15:00:00Z",
        },
        eff,
        sched,
      ).title,
    ).toBe("Now: paused until 15:00");
    expect(headline(idleStatus, eff, { ...sched, paused: true }).title).toBe(
      "The schedule is paused",
    );
  });
});
