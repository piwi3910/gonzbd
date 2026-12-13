import type { Status } from "../api/types.ts";
import type {
  EffectiveSchedule,
  Schedule,
  NextChange,
  ScheduleAction,
  ScheduleCell,
  ScheduleDay,
  ScheduleRule,
  ScopedCell,
} from "./types.ts";

export const MIB = 1024 * 1024;

export const DAYS: { key: ScheduleDay; label: string }[] = [
  { key: "mon", label: "Mon" },
  { key: "tue", label: "Tue" },
  { key: "wed", label: "Wed" },
  { key: "thu", label: "Thu" },
  { key: "fri", label: "Fri" },
  { key: "sat", label: "Sat" },
  { key: "sun", label: "Sun" },
];

const ALL: ScheduleDay[] = DAYS.map((d) => d.key);
const WEEKDAYS: ScheduleDay[] = ["mon", "tue", "wed", "thu", "fri"];
const WEEKEND: ScheduleDay[] = ["sat", "sun"];

export type DayPreset = "all" | "wd" | "we" | "custom";

export const DAY_PRESETS: { value: DayPreset; label: string }[] = [
  { value: "all", label: "Every day" },
  { value: "wd", label: "Mon–Fri" },
  { value: "we", label: "Sat–Sun" },
  { value: "custom", label: "Pick" },
];

const same = (a: ScheduleDay[], b: ScheduleDay[]) =>
  a.length === b.length && b.every((d) => a.includes(d));

export function presetOf(days: ScheduleDay[]): DayPreset {
  if (same(days, ALL)) return "all";
  if (same(days, WEEKDAYS)) return "wd";
  if (same(days, WEEKEND)) return "we";
  return "custom";
}

export function daysOf(preset: Exclude<DayPreset, "custom">): ScheduleDay[] {
  return preset === "all" ? ALL : preset === "wd" ? WEEKDAYS : WEEKEND;
}

const label = (d: ScheduleDay) => DAYS.find((x) => x.key === d)!.label;

/** "Every day", "Mon–Fri", "Sat–Sun", "Mon–Wed", or a list such as "Mon, Wed, Fri". */
export function daysLabel(days: ScheduleDay[]): string {
  const sorted = ALL.filter((d) => days.includes(d));
  if (sorted.length === 7) return "Every day";
  if (sorted.length === 0) return "No day";
  const idx = sorted.map((d) => ALL.indexOf(d));
  const run = idx.every((v, i) => i === 0 || v === idx[i - 1]! + 1);
  if (run && sorted.length >= 2)
    return `${label(sorted[0]!)}–${label(sorted[sorted.length - 1]!)}`;
  return sorted.map(label).join(", ");
}

/** "Every day · 23:00–07:00", or "Sat · from 08:00" for a rule without an end. */
export function whenLabel(r: ScheduleRule): string {
  const t = r.until ? `${r.from}–${r.until}` : `from ${r.from}`;
  return `${daysLabel(r.days)} · ${t}`;
}

/** A speed in the unit the rest of the app uses: "40 MiB/s", "512 KiB/s". */
export function speedText(bps: number): string {
  if (bps >= MIB) {
    const v = bps / MIB;
    return `${Number.isInteger(v) ? v : v.toFixed(1)} MiB/s`;
  }
  return `${Math.round(bps / 1024)} KiB/s`;
}

/** Parses "40", "40 MiB/s" or "512 KiB/s" into bytes per second; null when it is not a speed. */
export function parseSpeed(text: string): number | null {
  const m = /^\s*(\d+(?:\.\d+)?)\s*(k|m)?(?:i?b)?(?:\/s)?\s*$/i.exec(text);
  if (!m) return null;
  const unit = (m[2] ?? "m").toLowerCase() === "k" ? 1024 : MIB;
  return Math.round(Number(m[1]) * unit);
}

/** "60%" as a share of the measured line speed; null when it is not a percentage from 1 to 100. */
export function parsePercent(text: string): number | null {
  const m = /^\s*(\d{1,3})\s*%\s*$/.exec(text);
  if (!m) return null;
  const n = Number(m[1]);
  return n >= 1 && n <= 100 ? n : null;
}

/** "40 MiB/s" for a limit in bytes, "40%" for a share of the line speed. */
export function limitText(value?: number, percent?: number): string {
  return percent ? `${percent}%` : speedText(value ?? 0);
}

export type Tone = "good" | "info" | "warn" | "bad";

/** What an action does, as the rule list and the "next" sentences word it. */
export function actionText(
  action: ScheduleAction,
  value?: number,
  percent?: number,
): { label: string; tone: Tone; verb: string } {
  switch (action) {
    case "bandwidth":
      return value || percent
        ? {
            label: `Limit ${limitText(value, percent)}`,
            tone: "info",
            verb: `limits to ${limitText(value, percent)}`,
          }
        : {
            label: "Full speed, no limit",
            tone: "good",
            verb: "runs at full speed",
          };
    case "pause":
      return {
        label: "Pause downloads",
        tone: "bad",
        verb: "pauses downloads",
      };
    case "resume":
      return {
        label: "Resume downloads",
        tone: "good",
        verb: "resumes downloads",
      };
    case "pause_postprocessing":
      return {
        label: "Pause post-processing",
        tone: "warn",
        verb: "pauses post-processing",
      };
    case "disable_server":
      return {
        label: "Disable a server",
        tone: "warn",
        verb: "turns a server off",
      };
    default:
      return {
        label: "Resume post-processing",
        tone: "good",
        verb: "resumes post-processing",
      };
  }
}

/** The editor's action choices. Resume actions undo a broader pause where rules overlap. */
export type ActionChoice =
  "limit" | "full" | "pause" | "resume" | "pausepp" | "resumepp" | "disable";

export const ACTION_CHOICES: { value: ActionChoice; label: string }[] = [
  { value: "limit", label: "Limit speed" },
  { value: "full", label: "Full speed" },
  { value: "pause", label: "Pause downloads" },
  { value: "resume", label: "Resume downloads" },
  { value: "pausepp", label: "Pause post-processing" },
  { value: "resumepp", label: "Resume post-processing" },
  { value: "disable", label: "Disable a server" },
];

export function choiceOf(
  r: Pick<ScheduleRule, "action" | "value" | "percent">,
): ActionChoice {
  switch (r.action) {
    case "bandwidth":
      return r.value || r.percent ? "limit" : "full";
    case "disable_server":
      return "disable";
    case "pause":
      return "pause";
    case "resume":
      return "resume";
    case "pause_postprocessing":
      return "pausepp";
    default:
      return "resumepp";
  }
}

export function actionOf(c: ActionChoice): ScheduleAction {
  return c === "limit" || c === "full"
    ? "bandwidth"
    : c === "pausepp"
      ? "pause_postprocessing"
      : c === "resumepp"
        ? "resume_postprocessing"
        : c === "disable"
          ? "disable_server"
          : c;
}

export function emptyRule(over: Partial<ScheduleRule> = {}): ScheduleRule {
  return {
    name: "",
    days: ALL,
    from: "00:00",
    until: "",
    action: "bandwidth",
    value: 40 * MIB,
    categories: [],
    ignore_force: true,
    enabled: true,
    ...over,
  };
}

/** The name shown for a rule; unnamed rules read as "Rule 3". */
export const ruleName = (r: ScheduleRule, i: number) =>
  r.name || `Rule ${i + 1}`;

// ---- the week grid ----

export function cellText(
  c: ScheduleCell,
  serverNames?: (id: string) => string,
): string {
  const base =
    c.state === "limited"
      ? `Limit ${limitText(c.limit, c.percent)}`
      : c.state === "paused"
        ? "Paused"
        : c.state === "postprocessing_paused"
          ? "Post-processing paused"
          : "Full speed";
  const by = c.rule_name ? ` · ${c.rule_name}` : "";
  const scoped = (c.scoped ?? []).map(
    (s) => ` · ${s.rule_name}: ${scopedText(s)} for ${s.categories.join(", ")}`,
  );
  const off = (c.disabled_servers ?? []).map(
    (s) => ` · ${s.rule_name}: ${serverList(s.servers, serverNames)} off`,
  );
  return `${base}${by}${scoped.join("")}${off.join("")}${c.mixed ? " · changes within this hour" : ""}`;
}

/** The names of the servers a rule turns off: "Newshosting, Eweka". */
export function serverList(
  ids: string[],
  name: (id: string) => string = (id) => id,
): string {
  return ids.map(name).join(", ");
}

/** What a rule scoped to categories does in an hour, for the cell's label. */
export function scopedText(s: ScopedCell): string {
  return s.state === "limited"
    ? `limit ${limitText(s.limit, s.percent)}`
    : s.state === "paused"
      ? "paused"
      : s.state === "postprocessing_paused"
        ? "post-processing paused"
        : "full speed";
}

const catsOf = (c?: string[]) => (c && c.length > 0 ? c.join(", ") : "");

/** The free-space threshold as typed: "50 GB". Empty for 0 (the check is off). Binary units, like every size in the app. */
export function sizeText(bytes: number): string {
  if (bytes <= 0) return "";
  const GB = 1024 ** 3;
  for (const [f, u] of [
    [1024 * GB, "TB"],
    [GB, "GB"],
    [1024 ** 2, "MB"],
  ] as const) {
    if (bytes % f === 0) return `${bytes / f} ${u}`;
  }
  return `${Math.round((bytes / GB) * 100) / 100} GB`;
}

/** Bytes from "50 GB", "500 MB", "1.5 TB" or a bare number of GB; empty or "off" is 0. Null when unreadable. */
export function parseSize(text: string): number | null {
  const t = text.trim();
  if (t === "" || /^(off|none|0)$/i.test(t)) return 0;
  const m = /^(\d+(?:\.\d+)?)\s*([mgt])?i?b?$/i.exec(t);
  if (!m) return null;
  const unit = (m[2] ?? "g").toLowerCase();
  const f = unit === "m" ? 1024 ** 2 : unit === "t" ? 1024 ** 4 : 1024 ** 3;
  return Math.round(Number(m[1]) * f);
}

/** The first and last day of vacation mode as the page words it: "Sun 20 Dec". */
export function dayText(date: string): string {
  const d = new Date(`${date}T12:00:00Z`);
  if (Number.isNaN(d.getTime())) return date;
  return d.toLocaleDateString("en-GB", {
    weekday: "short",
    day: "numeric",
    month: "short",
    timeZone: "UTC",
  });
}

/** Today in a time zone as YYYY-MM-DD, plus `days` days. */
export function dateIn(tz: string, days = 0, from = new Date()): string {
  const base = new Date(from.getTime() + days * 86400000);
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: tz || undefined,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(base);
}

/** "nice 15 for par2 and extraction, 08:00–23:00": the line under the worker-priority switch. */
export function workerPriorityText(w: {
  nice: number;
  from: string;
  until: string;
}): string {
  return `nice ${w.nice} for par2 and extraction, ${w.from}–${w.until}`;
}

/** Lighter blue for a lower limit, as in the design: 100 MB/s dark, 40 MB/s lighter. */
export function limitShades(cells: ScheduleCell[]): Map<number, string> {
  const limits = [
    ...new Set(
      cells.filter((c) => c.state === "limited").map((c) => c.limit ?? 0),
    ),
  ].sort((a, b) => b - a);
  const out = new Map<number, string>();
  limits.forEach((l, i) => {
    const t = limits.length === 1 ? 0 : i / (limits.length - 1);
    out.set(l, `oklch(${(0.42 + 0.13 * t).toFixed(3)} 0.1 250)`);
  });
  return out;
}

export function cellColor(
  c: ScheduleCell,
  shades: Map<number, string>,
): string {
  switch (c.state) {
    case "limited":
      return shades.get(c.limit ?? 0) ?? "var(--az-brand-sky)";
    case "paused":
      return "var(--az-track)";
    case "postprocessing_paused":
      return "var(--az-warn)";
    default:
      return "var(--az-brand-mint)";
  }
}

// ---- clock arithmetic for the headline ----

export const hhmm = (iso: string, tz?: string): string =>
  new Date(iso).toLocaleTimeString("en-GB", {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone: tz,
  });

/** "4 h 50 min", "12 min", "2 d 3 h". */
export function inText(ms: number): string {
  const min = Math.max(0, Math.round(ms / 60000));
  if (min < 1) return "under a minute";
  const d = Math.floor(min / 1440);
  const h = Math.floor((min % 1440) / 60);
  const m = min % 60;
  if (d > 0) return h > 0 ? `${d} d ${h} h` : `${d} d`;
  if (h > 0) return m > 0 ? `${h} h ${m} min` : `${h} h`;
  return `${m} min`;
}

/** "Evenings starts at 18:00, in 4 h 50 min, and limits to 40 MiB/s until 23:00." */
export function nextSentence(n: NextChange, now: number, tz: string): string {
  const a = actionText(n.action, n.value, n.percent);
  const at = `${hhmm(n.at, tz)}, in ${inText(new Date(n.at).getTime() - now)}`;
  const cats = catsOf(n.categories);
  const only = cats ? ` for ${cats}` : "";
  if (n.kind === "end") return `${n.rule_name} ends at ${at}.`;
  const until = n.ends_at ? ` until ${hhmm(n.ends_at, tz)}` : "";
  return `${n.rule_name} starts at ${at}, and ${a.verb}${only}${until}.`;
}

/** The queue card's line: "Evenings" + "limit 40 MiB/s, 18:00 to 23:00". */
export function nextRuleParts(
  n: NextChange,
  tz: string,
): { name: string; rest: string } {
  if (n.kind === "end")
    return { name: n.rule_name, rest: `ends at ${hhmm(n.at, tz)}` };
  const what =
    n.action === "bandwidth"
      ? n.value || n.percent
        ? `limit ${limitText(n.value, n.percent)}`
        : "full speed"
      : actionText(n.action, n.value).label.toLowerCase();
  const span = n.ends_at
    ? `${hhmm(n.at, tz)} to ${hhmm(n.ends_at, tz)}`
    : `from ${hhmm(n.at, tz)}`;
  const cats = catsOf(n.categories);
  return {
    name: n.rule_name,
    rest: `${what}${cats ? ` for ${cats}` : ""}, ${span}`,
  };
}

/** The date (YYYY-MM-DD) and hour of an instant on the wall clock of a time zone. */
export function localParts(
  iso: string,
  tz: string,
): { date: string; hour: number } {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: tz || undefined,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    hourCycle: "h23",
  }).formatToParts(new Date(iso));
  const get = (t: string) => parts.find((p) => p.type === t)?.value ?? "";
  return {
    date: `${get("year")}-${get("month")}-${get("day")}`,
    hour: Number(get("hour")) % 24,
  };
}

/**
 * The banner above the week: what is in force right now and who put it there
 * (precedence: a hand-made change, then a timed pause or limit, then a rule),
 * followed by the next change.
 */
export function headline(
  status: Status | null,
  eff: EffectiveSchedule,
  schedule: Schedule,
): { tone: "info" | "warn"; title: string; body: string } {
  const tz = eff.timezone;
  const now = new Date(eff.now).getTime();
  const next = eff.next ? nextSentence(eff.next, now, tz) : "";
  if (schedule.paused)
    return {
      tone: "warn",
      title: "The schedule is paused",
      body: "No rule applies until you resume it. Speed and pausing stay as they are set by hand.",
    };
  const held = (d: string) => eff.overrides.includes(d as never);
  // Rules scoped to categories never put the global state in force.
  const rule = (d: string) =>
    eff.in_force.find((f) => f.dimension === d && !f.categories?.length);
  const join = (...s: string[]) => s.filter(Boolean).join(" ");

  // Vacation mode outranks every rule and timed change; a pause made by hand still wins.
  if (eff.vacation && !(status?.downloads_paused && held("downloads")))
    return {
      tone: "info",
      title: `Vacation mode until the end of ${dayText(eff.vacation.until)}`,
      body: "Full speed day and night; rules and timed changes are set aside. It switches itself off then and the schedule takes over again.",
    };

  if (status?.downloads_paused) {
    if (status.pause_until)
      return {
        tone: "info",
        title: `Now: paused until ${hhmm(status.pause_until, tz)}`,
        body: join(
          "A timed pause; the schedule takes over again after it.",
          next,
        ),
      };
    const r = rule("downloads");
    if (r?.action === "pause" && !held("downloads"))
      return {
        tone: "info",
        title: `Now: paused by ${r.rule_name}`,
        body: join(
          r.until
            ? `It ends at ${hhmm(r.until, tz)}.`
            : "It holds until the next rule.",
          next,
        ),
      };
    return {
      tone: "info",
      title: "Now: paused by hand",
      body: join("Set by hand; it holds until the next rule.", next),
    };
  }
  const limit = status?.bandwidth_limit ?? 0;
  if (limit > 0) {
    if (status?.limit_until)
      return {
        tone: "info",
        title: `Now: timed limit ${speedText(limit)}`,
        body: join(
          `Held until ${hhmm(status.limit_until, tz)}; the schedule takes over again after it.`,
          next,
        ),
      };
    if (status?.limit_source === "rule") {
      const r = rule("bandwidth");
      return {
        tone: "info",
        title: r
          ? `Now: ${r.rule_name} limits to ${speedText(limit)}`
          : `Now: limit ${speedText(limit)} set by a rule`,
        body: next,
      };
    }
    return {
      tone: "info",
      title: `Now: manual limit ${speedText(limit)}`,
      body: join("Set by hand; it holds until the next rule.", next),
    };
  }
  const r = rule("bandwidth");
  return {
    tone: "info",
    title:
      r && !held("bandwidth")
        ? `Now: full speed by ${r.rule_name}`
        : "Now: full speed, no limit",
    body: next || "No rule is coming up.",
  };
}
