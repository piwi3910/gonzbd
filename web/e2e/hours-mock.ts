// /api/v1/servers/{id}/hours for the provider hours of Settings, Servers
// (GONZBD-243). The first server has four weeks of history with two marked
// stretches (slow on Monday evenings, failing on Tuesday nights); the second
// has too little data to say anything. State is per test: resetHoursMock.

const MIB = 1024 * 1024;

type Mode = "off" | "suggest" | "apply";

interface State {
  mode: Mode;
  allow_hold: boolean;
  decisions: Record<string, unknown>[];
  applied: boolean;
}

const fresh = (): State => ({
  mode: "suggest",
  allow_hold: false,
  decisions: [],
  applied: false,
});

let state: Record<string, State> = { s1: fresh(), s2: fresh() };

export function resetHoursMock(): void {
  state = { s1: fresh(), s2: fresh() };
}

const figures = (weekday: number, hour: number, over = {}) => ({
  weekday,
  hour,
  observations: 4,
  requests: 4200,
  speed_bps: 5 * MIB,
  fail_rate: 0.002,
  typical_speed_bps: 5 * MIB,
  typical_fail_rate: 0.002,
  slow_observations: 0,
  fail_observations: 0,
  ...over,
});

function cells() {
  const out: Record<string, unknown>[] = [];
  for (let wd = 0; wd < 7; wd++) {
    for (let h = 0; h < 24; h++) {
      if (wd === 0 && (h === 20 || h === 21)) {
        out.push({
          ...figures(wd, h, {
            speed_bps: 1.1 * MIB,
            slow_observations: 4,
          }),
          bad: true,
          kind: "slow",
          reason: `Slow on Mondays at ${String(h).padStart(2, "0")}:00: 1.1 MB/s against a typical 5.0 MB/s, in 4 of 4 observed weeks`,
        });
      } else if (wd === 1 && h === 3) {
        out.push({
          ...figures(wd, h, { fail_rate: 0.18, fail_observations: 4 }),
          bad: true,
          kind: "failing",
          reason:
            "Failing on Tuesdays at 03:00: 18.0% of articles failed against a typical 0.2%, in 4 of 4 observed weeks",
        });
      } else if (!(wd >= 5 && h < 6)) {
        out.push({
          ...figures(wd, h, {
            speed_bps: (3.5 + ((wd * 7 + h * 3) % 10) / 4) * MIB,
          }),
          bad: false,
        });
      }
    }
  }
  return out;
}

// The mock's "now" is Wednesday 09:00, not a marked hour.
const now = { weekday: 2, hour: 9, bad: false, applied: false };

function status(id: string) {
  const st = state[id]!;
  if (id === "s2") {
    return {
      mode: st.mode,
      allow_hold: st.allow_hold,
      zone: "Europe/Brussels",
      enough_data: false,
      not_enough_reason: "only 9 days of history so far; 21 days are needed",
      data_days: 9,
      observations: 18,
      typical_speed_bps: 0,
      typical_fail_rate: 0,
      cells: [{ ...figures(0, 12, { observations: 1 }), bad: false }],
      now,
      decisions: [],
      can_undo: false,
    };
  }
  return {
    mode: st.mode,
    allow_hold: st.allow_hold,
    zone: "Europe/Brussels",
    enough_data: true,
    data_days: 28,
    observations: 640,
    typical_speed_bps: 5 * MIB,
    typical_fail_rate: 0.002,
    cells: cells(),
    now: st.applied
      ? { weekday: 0, hour: 20, bad: true, action: "lower", applied: true }
      : now,
    decisions: [...st.decisions].reverse(),
    can_undo: st.applied,
  };
}

export function hoursRoute(
  method: string,
  path: string,
  body: string | null,
): { body: unknown; status?: number } | undefined {
  const m =
    /^\/api\/v1\/servers\/([^/]+)\/hours(\/undo|\/schedule-rule)?$/.exec(path);
  if (!m) return undefined;
  const id = m[1]!;
  if (!state[id]) return { body: { error: "server not found" }, status: 404 };
  const st = state[id]!;
  if (method === "GET" && !m[2]) return { body: status(id) };
  if (method === "PUT" && !m[2]) {
    const b = JSON.parse(body ?? "{}") as { mode: Mode; allow_hold: boolean };
    st.mode = b.mode;
    st.allow_hold = b.allow_hold;
    return { body: status(id) };
  }
  if (method === "POST" && m[2] === "/undo") {
    if (!st.applied) return { body: { error: "nothing to undo" }, status: 409 };
    st.applied = false;
    st.mode = "suggest";
    for (const d of st.decisions) d.undone = true;
    st.decisions.push({
      id: 9,
      at: "2026-12-14T19:20:00Z",
      kind: "hour_restore",
      weekday: 0,
      hour: 20,
      reason:
        "Primary provider is back at its normal priority: the admin undid it; the server's provider hours are set to suggest only",
      figures: figures(0, 20),
      undone: false,
    });
    return { body: status(id) };
  }
  if (method === "POST" && m[2] === "/schedule-rule") {
    const b = JSON.parse(body ?? "{}") as { hour: number; hours: number };
    const pad = (n: number) => String(n % 24).padStart(2, "0");
    return {
      body: {
        id: "rule-hours",
        name: `Hold Primary provider: Mondays ${pad(b.hour)}:00-${pad(b.hour + (b.hours || 1))}:00`,
        days: ["mon"],
        from: `${pad(b.hour)}:00`,
        until: `${pad(b.hour + (b.hours || 1))}:00`,
        action: "disable_server",
        servers: [id],
        categories: [],
        ignore_force: true,
        enabled: true,
      },
      status: 201,
    };
  }
  return undefined;
}

/** The mock's way of showing a change in force: the server is already in a bad hour and lowered. */
export function startHoursApplied(id = "s1"): void {
  const st = state[id]!;
  st.mode = "apply";
  st.applied = true;
  st.decisions = [
    {
      id: 8,
      at: "2026-12-14T19:00:00Z",
      kind: "hour_lower",
      weekday: 0,
      hour: 20,
      reason:
        "Primary provider is lowered in priority for this hour. Slow on Mondays at 20:00: 1.1 MB/s against a typical 5.0 MB/s, in 4 of 4 observed weeks",
      figures: figures(0, 20, { speed_bps: 1.1 * MIB, slow_observations: 4 }),
      undone: false,
    },
  ];
}
