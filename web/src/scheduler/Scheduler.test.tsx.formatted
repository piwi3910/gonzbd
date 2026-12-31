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
  ScheduleOverrides,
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

const baseOverrides = (): ScheduleOverrides => ({
  vacation: { enabled: false, until: "" },
  low_disk: { min_free_bytes: 50 * 1024 ** 3 },
  worker_priority: {
    enabled: true,
    nice: 15,
    from: "08:00",
    until: "23:00",
  },
});

const overridePuts = (api: ReturnType<typeof mockApi>) =>
  api.calls
    .filter(
      (c) => c.method === "PUT" && c.path === "/api/v1/schedule/overrides",
    )
    .map((c) => JSON.parse(String(c.body)) as ScheduleOverrides);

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
    "GET /api/v1/schedule/overrides": baseOverrides(),
    "PUT /api/v1/schedule/overrides": ({ init }: { init?: RequestInit }) =>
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

  // GONZBD-251. Fails if a rule of one protocol reads as the global limit, or the alternative speeds as a pause.
  it("words the limit of a protocol and the alternative speeds in the rule list", async () => {
    const sched = baseSchedule();
    sched.rules = [
      rule({ id: "u", name: "Usenet day", target: "usenet", value: 20 * MIB }),
      rule({ id: "t", name: "Torrents free", target: "torrent_up", value: 0 }),
      rule({
        id: "a",
        name: "Alt hours",
        action: "alt_speed",
        from: "08:00",
        until: "18:00",
      }),
    ];
    setup({ "GET /api/v1/schedules": sched });
    const table = await screen.findByRole("table", { name: "Schedule rules" });
    const rows = within(table).getAllByRole("row").slice(1);
    expect(within(rows[0]!).getByText("Usenet: 20 MiB/s")).toBeTruthy();
    expect(
      within(rows[1]!).getByText("BitTorrent upload: no limit"),
    ).toBeTruthy();
    expect(within(rows[2]!).getByText("Alternative speeds")).toBeTruthy();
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
      within(drawer).getByText(/Applies to jobs of these categories only/),
    ).toBeTruthy();
    expect(screen.queryByText(/Not enforced yet/)).toBeNull();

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
    setup({}, "#/downloads");
    fireEvent.click(
      await screen.findByRole("button", { name: "Queue controls" }),
    );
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
      "#/downloads",
    );
    fireEvent.click(
      await screen.findByRole("button", { name: "Queue controls" }),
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

describe("Overrides section", () => {
  it("shows vacation mode, the free-space threshold and the worker priority as the design has them", async () => {
    // Fails if a row, its copy or its control is missing, or the stored threshold and window are not shown.
    setup();
    const card = (
      await screen.findByRole("heading", { name: "Overrides" })
    ).closest("section")!;
    expect(within(card).getByText("Vacation mode")).toBeTruthy();
    expect(
      within(card).getByText("Full speed day and night until a date"),
    ).toBeTruthy();
    expect(
      (
        within(card).getByRole("switch", {
          name: "Vacation mode",
        }) as HTMLInputElement
      ).checked,
    ).toBe(false);
    expect(within(card).getByText("Pause when disk is below")).toBeTruthy();
    expect(
      within(card).getByText("Checked before each job starts"),
    ).toBeTruthy();
    expect(
      (within(card).getByLabelText("Free space threshold") as HTMLInputElement)
        .value,
    ).toBe("50 GB");
    expect(
      within(card).getByText("Lower worker priority while you use the NAS"),
    ).toBeTruthy();
    expect(
      within(card).getByText("nice 15 for repair and extraction, 08:00–23:00"),
    ).toBeTruthy();
    expect(
      (
        within(card).getByRole("switch", {
          name: "Lower worker priority",
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
  });

  it("switches vacation mode on for a week with a date, and off again", async () => {
    // Fails if switching it on sends no end date, the date cannot be changed, or switching off keeps a date.
    const api = setup();
    await userEvent.click(
      await screen.findByRole("switch", { name: "Vacation mode" }),
    );
    await waitFor(() => expect(overridePuts(api)).toHaveLength(1));
    const on = overridePuts(api)[0]!;
    expect(on.vacation.enabled).toBe(true);
    expect(on.vacation.until).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    expect(on.low_disk.min_free_bytes).toBe(50 * 1024 ** 3);
    expect(on.worker_priority.enabled).toBe(true);
  });

  it("lets a stored vacation change its last day and switch off", async () => {
    const api = setup({
      "GET /api/v1/schedule/overrides": {
        ...baseOverrides(),
        vacation: { enabled: true, until: "2026-12-20", active: true },
      },
    });
    expect(
      await screen.findByText(
        "Full speed day and night until the end of Sun 20 Dec",
      ),
    ).toBeTruthy();
    const date = screen.getByLabelText("Vacation ends after");
    fireEvent.change(date, { target: { value: "2026-12-24" } });
    await waitFor(() => expect(overridePuts(api)).toHaveLength(1));
    expect(overridePuts(api)[0]!.vacation).toMatchObject({
      enabled: true,
      until: "2026-12-24",
    });
    await userEvent.click(
      screen.getByRole("switch", { name: "Vacation mode" }),
    );
    await waitFor(() => expect(overridePuts(api)).toHaveLength(2));
    expect(overridePuts(api)[1]!.vacation).toEqual({
      enabled: false,
      until: "",
    });
  });

  it("stores a typed threshold and refuses one that is not a size", async () => {
    // Fails if "200 GB" is not stored as bytes, an empty box does not switch the check off, or nonsense is sent.
    const api = setup();
    const box = await screen.findByLabelText("Free space threshold");
    await userEvent.clear(box);
    await userEvent.type(box, "200 GB{Enter}");
    await waitFor(() => expect(overridePuts(api)).toHaveLength(1));
    expect(overridePuts(api)[0]!.low_disk.min_free_bytes).toBe(200 * 1024 ** 3);

    await userEvent.clear(box);
    await userEvent.type(box, "plenty{Enter}");
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(overridePuts(api)).toHaveLength(1);

    await userEvent.clear(box);
    await userEvent.type(box, "{Enter}");
    await waitFor(() => expect(overridePuts(api)).toHaveLength(2));
    expect(overridePuts(api)[1]!.low_disk.min_free_bytes).toBe(0);
  });

  it("switches the worker priority and says when jobs wait for space", async () => {
    const api = setup({
      "GET /api/v1/schedule/overrides": {
        ...baseOverrides(),
        low_disk: {
          min_free_bytes: 50 * 1024 ** 3,
          held: true,
          reason: "only 3 GiB free on /incomplete, below the 50 GiB threshold",
        },
      },
    });
    expect(
      await screen.findByText(/only 3 GiB free on \/incomplete/),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("switch", { name: "Lower worker priority" }),
    );
    await waitFor(() => expect(overridePuts(api)).toHaveLength(1));
    expect(overridePuts(api)[0]!.worker_priority).toMatchObject({
      enabled: false,
      nice: 15,
      from: "08:00",
      until: "23:00",
    });
  });

  // The override had a switch but no way to change the nice value or the hours.
  it("edits the nice value and the hours of the worker priority in a dialog", async () => {
    // Fails if "Edit rule" opens nothing, saves other fields than the three, or loses the switch state.
    const api = setup();
    const user = userEvent.setup();
    await user.click(
      await screen.findByRole("button", {
        name: "Edit rule for worker priority",
      }),
    );
    const dialog = screen.getByRole("dialog", { name: "Edit worker priority" });
    expect(
      (within(dialog).getByLabelText("Nice value") as HTMLInputElement).value,
    ).toBe("15");
    expect(
      (within(dialog).getByLabelText("From") as HTMLInputElement).value,
    ).toBe("08:00");
    expect(
      (within(dialog).getByLabelText("Until") as HTMLInputElement).value,
    ).toBe("23:00");
    await user.clear(within(dialog).getByLabelText("Nice value"));
    await user.type(within(dialog).getByLabelText("Nice value"), "10");
    await user.clear(within(dialog).getByLabelText("From"));
    await user.type(within(dialog).getByLabelText("From"), "22:00");
    await user.clear(within(dialog).getByLabelText("Until"));
    await user.type(within(dialog).getByLabelText("Until"), "06:30");
    await user.click(within(dialog).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(overridePuts(api)).toHaveLength(1));
    expect(overridePuts(api)[0]!.worker_priority).toMatchObject({
      enabled: true,
      nice: 10,
      from: "22:00",
      until: "06:30",
    });
    expect(overridePuts(api)[0]!.low_disk.min_free_bytes).toBe(50 * 1024 ** 3);
    await waitFor(() =>
      expect(
        screen.queryByRole("dialog", { name: "Edit worker priority" }),
      ).toBeNull(),
    );
  });

  it("refuses a nice value or hours the server would refuse, without calling it", async () => {
    // Fails if a bad value is sent, or the dialog closes without saying why.
    const api = setup();
    const user = userEvent.setup();
    await user.click(
      await screen.findByRole("button", {
        name: "Edit rule for worker priority",
      }),
    );
    const dialog = screen.getByRole("dialog", { name: "Edit worker priority" });
    await user.clear(within(dialog).getByLabelText("Nice value"));
    await user.type(within(dialog).getByLabelText("Nice value"), "25");
    await user.clear(within(dialog).getByLabelText("Until"));
    await user.type(within(dialog).getByLabelText("Until"), "08:00");
    await user.click(within(dialog).getByRole("button", { name: "Save" }));
    expect(
      within(dialog).getByText("Use a whole number from 1 to 19."),
    ).toBeTruthy();
    expect(
      within(dialog).getByText("Until must differ from From."),
    ).toBeTruthy();
    expect(overridePuts(api)).toHaveLength(0);
    await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(
      screen.queryByRole("dialog", { name: "Edit worker priority" }),
    ).toBeNull();
    expect(overridePuts(api)).toHaveLength(0);
  });

  it("keeps the dialog open and shows the server's complaint", async () => {
    // Fails if a refused save closes the dialog and the user thinks it was stored.
    setup({
      "PUT /api/v1/schedule/overrides": () =>
        new Response(
          JSON.stringify({ error: "use a nice value from 1 to 19" }),
          { status: 400 },
        ),
    });
    const user = userEvent.setup();
    await user.click(
      await screen.findByRole("button", {
        name: "Edit rule for worker priority",
      }),
    );
    const dialog = screen.getByRole("dialog", { name: "Edit worker priority" });
    await user.click(within(dialog).getByRole("button", { name: "Save" }));
    expect(await within(dialog).findByRole("alert")).toBeTruthy();
    expect(
      screen.getByRole("dialog", { name: "Edit worker priority" }),
    ).toBeTruthy();
  });

  it("marks hours a category rule holds in and says so in the banner when vacation is on", async () => {
    // Fails if a scoped rule is invisible in the week, paints the global colour, or vacation mode is not announced.
    const eff = effective({
      vacation: { until: "2026-12-20", ends_at: "2026-12-21T00:00:00Z" },
    });
    eff.grid[5]!.hours[19] = {
      state: "full",
      scoped: [
        {
          state: "paused",
          rule_id: "kids",
          rule_name: "Kids evening",
          categories: ["tv", "anime"],
        },
      ],
    };
    setup({ "GET /api/v1/schedules/effective": eff });
    const grid = await screen.findByRole("grid", { name: "Effective week" });
    const cell = within(grid).getByLabelText(
      "Sat 19:00, Full speed · Kids evening: paused for tv, anime",
    );
    expect(cell.className).toContain("gz-sc-cell--scoped");
    expect(cell.getAttribute("data-state")).toBe("full");
    expect(
      await screen.findByText("Vacation mode until the end of Sun 20 Dec"),
    ).toBeTruthy();
  });
});

describe("category rules in the model", () => {
  it("words the next change and the rule in force with their categories", () => {
    // Fails if a category rule reads like a global one in the sentences, or sets the headline's global rule.
    const next = {
      at: "2026-12-12T18:00:00Z",
      kind: "start" as const,
      dimension: "downloads" as const,
      rule_id: "kids",
      rule_name: "Kids evening",
      action: "pause" as const,
      ends_at: "2026-12-12T21:00:00Z",
      categories: ["tv", "anime"],
    };
    const now = new Date("2026-12-12T17:00:00Z").getTime();
    expect(nextSentence(next, now, "UTC")).toBe(
      "Kids evening starts at 18:00, in 1 h, and pauses downloads for tv, anime until 21:00.",
    );
    expect(nextRuleParts(next, "UTC")).toEqual({
      name: "Kids evening",
      rest: "pause downloads for tv, anime, 18:00 to 21:00",
    });
    const eff = effective({
      in_force: [
        {
          dimension: "downloads",
          rule_id: "kids",
          rule_name: "Kids evening",
          action: "pause",
          since: "2026-12-12T12:00:00Z",
          categories: ["tv"],
        },
      ],
      overrides: [],
    });
    const h = headline(
      { ...idleStatus, downloads_paused: false },
      eff,
      baseSchedule(),
    );
    expect(h.title).not.toContain("paused by Kids evening");
  });
});

describe("Scheduler disable-server rules in the week grid", () => {
  const backup = rule({
    id: "bk",
    name: "Backup window",
    from: "02:00",
    until: "05:00",
    action: "disable_server",
    servers: ["s1"],
  });
  const withBackup = () => {
    const sched = baseSchedule();
    sched.rules = [...sched.rules, backup];
    const eff = effective();
    eff.grid.forEach((row) =>
      [2, 3, 4].forEach((h) => {
        row.hours[h] = {
          ...row.hours[h]!,
          disabled_servers: [
            { rule_id: "bk", rule_name: "Backup window", servers: ["s1"] },
          ],
        };
      }),
    );
    return {
      "GET /api/v1/schedules": sched,
      "GET /api/v1/schedules/effective": eff,
      "GET /api/v1/servers": [{ id: "s1", name: "Newshosting", enabled: true }],
    };
  };

  it("draws the rule on its hours with the server's name and opens its editor on click", async () => {
    // Fails if the hours of a disable_server rule are not marked on the grid, the server is not named in the
    // cell label and on the band, the legend lacks its colour, or a click does not open that rule's editor.
    setup(withBackup());
    const grid = await screen.findByRole("grid", { name: "Effective week" });
    const cell = within(grid).getByLabelText(
      /^Mon 03:00, .*Backup window: Newshosting off/,
    );
    expect(cell.querySelector(".gz-sc-srv")).toBeTruthy();
    expect(within(grid).getByLabelText(/^Mon 06:00, Full speed$/)).toBeTruthy();
    // One name per run of hours, not one per cell.
    const names = [...grid.querySelectorAll(".gz-sc-srv__name")];
    expect(names).toHaveLength(7);
    expect(names[0]!.textContent).toBe("Newshosting");
    expect(screen.getByText("Server off")).toBeTruthy();

    await userEvent.click(
      within(cell).getByRole("button", {
        name: /Backup window: Newshosting off, Mon 03:00/,
      }),
    );
    const drawer = await screen.findByRole("dialog", { name: "Edit rule" });
    expect(
      (within(drawer).getByLabelText("Name") as HTMLInputElement).value,
    ).toBe("Backup window");
    expect(
      (within(drawer).getByLabelText("Action") as HTMLSelectElement).value,
    ).toBe("disable");
  });
});
