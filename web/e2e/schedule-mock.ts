// GET/PUT /api/v1/schedules and GET /api/v1/schedules/effective for the
// Scheduler screen: the five rules of the design artboard, laid over the
// current week (in UTC) so the "now" hour is always inside the grid.

const MIB = 1024 * 1024;
const DAYS = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"];

const rule = (over: Record<string, unknown>) => ({
  name: "",
  days: DAYS,
  from: "00:00",
  until: "",
  action: "bandwidth",
  categories: [],
  ignore_force: true,
  enabled: true,
  ...over,
});

let saved: { timezone: string; paused: boolean; rules: unknown[] } = {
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
};

// The Overrides section of the artboard: vacation off, 50 GB threshold, worker priority on.
let overrides: Record<string, unknown> = {
  vacation: { enabled: false, until: "", active: false },
  low_disk: { min_free_bytes: 50 * 1024 ** 3, held: false },
  worker_priority: {
    enabled: true,
    nice: 15,
    from: "08:00",
    until: "23:00",
    active: false,
  },
};

const ok = (body: unknown, status = 200) => ({ body, status });

function effective() {
  const now = new Date();
  const monday = new Date(
    Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()),
  );
  monday.setUTCDate(monday.getUTCDate() - ((monday.getUTCDay() + 6) % 7));
  const grid = DAYS.map((day, d) => {
    const date = new Date(monday);
    date.setUTCDate(monday.getUTCDate() + d);
    return {
      day,
      date: date.toISOString().slice(0, 10),
      hours: Array.from({ length: 24 }, (_, h) => {
        const cell = baseCell(d, h);
        const off = disabledAt(d, h);
        return off.length > 0 ? { ...cell, disabled_servers: off } : cell;
      }),
    };
  });
  return finish(now, grid);
}

/** The hours the disable_server rules of the saved schedule hold, as the grid lists them. */
function disabledAt(d: number, h: number) {
  const rules = saved.rules as {
    id?: string;
    name: string;
    days: string[];
    from: string;
    until: string;
    action: string;
    servers?: string[];
    enabled: boolean;
  }[];
  const hour = (t: string) => Number(t.slice(0, 2));
  return rules
    .filter((r) => r.enabled && r.action === "disable_server" && r.until)
    .filter((r) => {
      const from = hour(r.from);
      const until = hour(r.until);
      if (from < until)
        return r.days.includes(DAYS[d]!) && h >= from && h < until;
      // Overnight: the evening of the rule's day and the morning after it.
      return (
        (r.days.includes(DAYS[d]!) && h >= from) ||
        (r.days.includes(DAYS[(d + 6) % 7]!) && h < until)
      );
    })
    .map((r) => ({
      rule_id: r.id ?? "",
      rule_name: r.name,
      servers: r.servers ?? [],
    }));
}

function baseCell(d: number, h: number) {
  if (d === 6 && h >= 2 && h < 4)
    return { state: "postprocessing_paused", rule_name: "Backups run" };
  if (d < 5 && h >= 7 && h < 18)
    return {
      state: "limited",
      limit: 100 * MIB,
      rule_id: "work",
      rule_name: "Workday",
    };
  if (h >= 18 && h < 23)
    return {
      state: "limited",
      limit: 40 * MIB,
      rule_id: "eve",
      rule_name: "Evenings",
    };
  return { state: "full", rule_id: "night", rule_name: "Night window" };
}

function finish(now: Date, grid: { date: string }[]) {
  const at = new Date(now.getTime() + (4 * 60 + 50) * 60000);
  at.setUTCSeconds(0, 0);
  return {
    timezone: "UTC",
    now: now.toISOString(),
    week_start: grid[0]!.date,
    grid,
    current: { state: "full" },
    in_force: [],
    next: {
      at: at.toISOString(),
      kind: "start",
      dimension: "bandwidth",
      rule_id: "eve",
      rule_name: "Evenings",
      action: "bandwidth",
      value: 40 * MIB,
      ends_at: new Date(at.getTime() + 5 * 3600000).toISOString(),
    },
    overrides: [],
    timed: {},
  };
}

const initialSaved = structuredClone(saved);
const initialOverrides = structuredClone(overrides);

/** Puts the schedule and overrides back as the artboard shows them, so a PUT in one test never leaks into the next one in the same worker. */
export function resetScheduleMock(): void {
  saved = structuredClone(initialSaved);
  overrides = structuredClone(initialOverrides);
}

export function scheduleRoute(
  method: string,
  path: string,
  body: string | null,
): { body: unknown; status: number } | null {
  switch (`${method} ${path}`) {
    case "GET /api/v1/schedules":
      return ok(saved);
    case "GET /api/v1/schedules/effective":
      return ok(effective());
    case "PUT /api/v1/schedules":
      saved = JSON.parse(body ?? "{}");
      return ok(saved);
    case "GET /api/v1/schedule/overrides":
      return ok(overrides);
    case "PUT /api/v1/schedule/overrides":
      overrides = JSON.parse(body ?? "{}");
      return ok(overrides);
  }
  return null;
}
