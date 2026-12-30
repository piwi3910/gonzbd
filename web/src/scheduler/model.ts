import type { Status } from "../api/types.ts";
import { getSpeedMode, locale } from "../format.ts";
import { t } from "../i18n/index.ts";
import {
  parseSpeed as parseSpeedText,
  splitSpeed,
  type SpeedMode,
} from "../settings/units.ts";
import type {
  EffectiveSchedule,
  Schedule,
  NextChange,
  ScheduleAction,
  ScheduleTarget,
  ScheduleCell,
  ScheduleDay,
  ScheduleRule,
  ScopedCell,
} from "./types.ts";

export const MIB = 1024 * 1024;

/** Monday to Sunday, the order of the week the schedule uses. */
export const DAY_KEYS: ScheduleDay[] = [
  "mon",
  "tue",
  "wed",
  "thu",
  "fri",
  "sat",
  "sun",
];

/** The days with their short names ("Mon", "ma") from Intl for the language in force. */
export const days = (): { key: ScheduleDay; label: string }[] =>
  DAY_KEYS.map((key, i) => ({
    key,
    // 1 January 2024 was a Monday.
    label: new Date(2024, 0, 1 + i).toLocaleDateString(locale(), {
      weekday: "short",
    }),
  }));

const ALL: ScheduleDay[] = DAY_KEYS;
const WEEKDAYS: ScheduleDay[] = ["mon", "tue", "wed", "thu", "fri"];
const WEEKEND: ScheduleDay[] = ["sat", "sun"];

export type DayPreset = "all" | "wd" | "we" | "custom";

export const dayPresets = (): { value: DayPreset; label: string }[] => [
  { value: "all", label: t("scheduler.model.days.every") },
  { value: "wd", label: daysLabel(WEEKDAYS) },
  { value: "we", label: daysLabel(WEEKEND) },
  { value: "custom", label: t("scheduler.model.days.pick") },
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

const label = (d: ScheduleDay) => days().find((x) => x.key === d)!.label;

/** "Every day", "Mon–Fri", "Sat–Sun", "Mon–Wed", or a list such as "Mon, Wed, Fri". */
export function daysLabel(days: ScheduleDay[]): string {
  const sorted = ALL.filter((d) => days.includes(d));
  if (sorted.length === 7) return t("scheduler.model.days.every");
  if (sorted.length === 0) return t("scheduler.model.days.none");
  const idx = sorted.map((d) => ALL.indexOf(d));
  const run = idx.every((v, i) => i === 0 || v === idx[i - 1]! + 1);
  if (run && sorted.length >= 2)
    return `${label(sorted[0]!)}–${label(sorted[sorted.length - 1]!)}`;
  return sorted.map(label).join(", ");
}

/** "Every day · 23:00–07:00", or "Sat · from 08:00" for a rule without an end. */
export function whenLabel(r: ScheduleRule): string {
  const time = r.until
    ? `${r.from}–${r.until}`
    : t("scheduler.model.from", { time: r.from });
  return t("scheduler.model.when", { days: daysLabel(r.days), time });
}

/** A speed in the chosen unit: "40 MiB/s", "512 KiB/s" or "335.54 Mbit/s". */
export function speedText(
  bps: number,
  mode: SpeedMode = getSpeedMode(),
): string {
  const { amount, unit } = splitSpeed(bps, mode);
  return `${amount} ${unit}`;
}

/** Parses "40", "40 MiB/s" or "300 Mbit/s" into bytes per second; null when it is not a speed. */
export function parseSpeed(
  text: string,
  mode: SpeedMode = getSpeedMode(),
): number | null {
  return parseSpeedText(text, mode);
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
  target?: ScheduleRule["target"],
): { label: string; tone: Tone; verb: string } {
  switch (action) {
    case "alt_speed":
      return {
        label: t("scheduler.model.action.altspeed"),
        tone: "info",
        verb: t("scheduler.model.action.altspeed.verb"),
      };
    case "bandwidth":
      if (target && target !== "global") {
        const name = targetName(target as ScheduleTarget);
        return value
          ? {
              label: t("scheduler.model.action.targetLimit", {
                name,
                limit: limitText(value),
              }),
              tone: "info",
              verb: t("scheduler.model.action.targetLimit.verb", {
                name,
                limit: limitText(value),
              }),
            }
          : {
              label: t("scheduler.model.action.targetFull", { name }),
              tone: "good",
              verb: t("scheduler.model.action.targetFull.verb", { name }),
            };
      }
      return value || percent
        ? {
            label: t("scheduler.model.action.limit", {
              limit: limitText(value, percent),
            }),
            tone: "info",
            verb: t("scheduler.model.action.limit.verb", {
              limit: limitText(value, percent),
            }),
          }
        : {
            label: t("scheduler.model.action.full"),
            tone: "good",
            verb: t("scheduler.model.action.full.verb"),
          };
    case "pause":
      return {
        label: t("scheduler.model.action.pause"),
        tone: "bad",
        verb: t("scheduler.model.action.pause.verb"),
      };
    case "resume":
      return {
        label: t("scheduler.model.action.resume"),
        tone: "good",
        verb: t("scheduler.model.action.resume.verb"),
      };
    case "pause_seeding":
      return {
        label: t("scheduler.model.action.pauseseeding"),
        tone: "warn",
        verb: t("scheduler.model.action.pauseseeding.verb"),
      };
    case "pause_postprocessing":
      return {
        label: t("scheduler.model.action.pausepp"),
        tone: "warn",
        verb: t("scheduler.model.action.pausepp.verb"),
      };
    case "disable_server":
      return {
        label: t("scheduler.model.action.disable"),
        tone: "warn",
        verb: t("scheduler.model.action.disable.verb"),
      };
    case "refresh_passwords":
      return {
        label: t("scheduler.model.action.refresh"),
        tone: "info",
        verb: t("scheduler.model.action.refresh.verb"),
      };
    default:
      return {
        label: t("scheduler.model.action.resumepp"),
        tone: "good",
        verb: t("scheduler.model.action.resumepp.verb"),
      };
  }
}

/** What a limit target is called: Usenet, the direct downloads, BitTorrent download or upload. */
export function targetName(target: ScheduleTarget): string {
  switch (target) {
    case "usenet":
      return t("shell.speed.usenet");
    case "direct":
      return t("shell.speed.direct");
    case "torrent":
      return t("shell.speed.torrent");
    case "torrent_up":
      return t("shell.speed.torrentUp");
    default:
      return t("scheduler.model.target.global");
  }
}

/** The limits a bandwidth rule can set; Global is what rules always set. */
export const targetChoices = (): { value: ScheduleTarget; label: string }[] =>
  (["global", "usenet", "direct", "torrent", "torrent_up"] as const).map(
    (value) => ({ value, label: targetName(value) }),
  );

/** The editor's action choices. Resume actions undo a broader pause where rules overlap. */
export type ActionChoice =
  | "limit"
  | "full"
  | "pause"
  | "resume"
  | "pausepp"
  | "resumepp"
  | "disable"
  | "refresh"
  | "altspeed"
  | "pauseseed";

export const actionChoices = (): { value: ActionChoice; label: string }[] => [
  { value: "limit", label: t("scheduler.model.choice.limit") },
  { value: "full", label: t("scheduler.model.choice.full") },
  { value: "pause", label: t("scheduler.model.action.pause") },
  { value: "resume", label: t("scheduler.model.action.resume") },
  { value: "pausepp", label: t("scheduler.model.action.pausepp") },
  { value: "resumepp", label: t("scheduler.model.action.resumepp") },
  { value: "disable", label: t("scheduler.model.action.disable") },
  { value: "refresh", label: t("scheduler.model.action.refresh") },
  { value: "altspeed", label: t("scheduler.model.action.altspeed") },
  { value: "pauseseed", label: t("scheduler.model.action.pauseseeding") },
];

export function choiceOf(
  r: Pick<ScheduleRule, "action" | "value" | "percent">,
): ActionChoice {
  switch (r.action) {
    case "bandwidth":
      return r.value || r.percent ? "limit" : "full";
    case "disable_server":
      return "disable";
    case "refresh_passwords":
      return "refresh";
    case "alt_speed":
      return "altspeed";
    case "pause_seeding":
      return "pauseseed";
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
          : c === "refresh"
            ? "refresh_passwords"
            : c === "altspeed"
              ? "alt_speed"
              : c === "pauseseed"
                ? "pause_seeding"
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
  r.name || t("scheduler.model.ruleName", { n: i + 1 });

// ---- the week grid ----

export function cellText(
  c: ScheduleCell,
  serverNames?: (id: string) => string,
): string {
  const base =
    c.state === "limited"
      ? t("scheduler.model.action.limit", {
          limit: limitText(c.limit, c.percent),
        })
      : c.state === "paused"
        ? t("scheduler.model.cell.paused")
        : c.state === "postprocessing_paused"
          ? t("scheduler.model.cell.ppPaused")
          : t("scheduler.model.cell.full");
  const parts = [base];
  if (c.rule_name) parts.push(c.rule_name);
  for (const s of c.scoped ?? [])
    parts.push(
      t("scheduler.model.cell.scoped", {
        rule: s.rule_name,
        what: scopedText(s),
        categories: s.categories.join(", "),
      }),
    );
  for (const s of c.disabled_servers ?? [])
    parts.push(
      t("scheduler.model.cell.serversOff", {
        rule: s.rule_name,
        servers: serverList(s.servers, serverNames),
      }),
    );
  if (c.mixed) parts.push(t("scheduler.model.cell.mixed"));
  return parts.join(" · ");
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
    ? t("scheduler.model.scoped.limit", {
        limit: limitText(s.limit, s.percent),
      })
    : s.state === "paused"
      ? t("scheduler.model.scoped.paused")
      : s.state === "postprocessing_paused"
        ? t("scheduler.model.scoped.ppPaused")
        : t("scheduler.model.scoped.full");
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
  const typed = text.trim();
  if (typed === "" || /^(off|none|0)$/i.test(typed)) return 0;
  const m = /^(\d+(?:\.\d+)?)\s*([mgt])?i?b?$/i.exec(typed);
  if (!m) return null;
  const unit = (m[2] ?? "g").toLowerCase();
  const f = unit === "m" ? 1024 ** 2 : unit === "t" ? 1024 ** 4 : 1024 ** 3;
  return Math.round(Number(m[1]) * f);
}

/** The first and last day of vacation mode as the page words it: "Sun 20 Dec". */
export function dayText(date: string): string {
  const d = new Date(`${date}T12:00:00Z`);
  if (Number.isNaN(d.getTime())) return date;
  // English keeps its day-first form ("Sun 20 Dec"); other languages use their own.
  return d.toLocaleDateString(locale() === "en" ? "en-GB" : locale(), {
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

/** "nice 15 for repair and extraction, 08:00–23:00": the line under the worker-priority switch. */
export function workerPriorityText(w: {
  nice: number;
  from: string;
  until: string;
}): string {
  return t("scheduler.model.workerPriority", w);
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
  new Date(iso).toLocaleTimeString(locale() === "en" ? "en-GB" : locale(), {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
    timeZone: tz,
  });

/** "4 h 50 min", "12 min", "2 d 3 h". */
export function inText(ms: number): string {
  const min = Math.max(0, Math.round(ms / 60000));
  if (min < 1) return t("scheduler.model.in.under");
  const d = Math.floor(min / 1440);
  const h = Math.floor((min % 1440) / 60);
  const m = min % 60;
  if (d > 0)
    return h > 0
      ? t("scheduler.model.in.dh", { d, h })
      : t("scheduler.model.in.d", { d });
  if (h > 0)
    return m > 0
      ? t("scheduler.model.in.hm", { h, m })
      : t("scheduler.model.in.h", { h });
  return t("scheduler.model.in.m", { m });
}

/** "Evenings starts at 18:00, in 4 h 50 min, and limits to 40 MiB/s until 23:00." */
export function nextSentence(n: NextChange, now: number, tz: string): string {
  const a = actionText(n.action, n.value, n.percent);
  const at = t("scheduler.model.next.at", {
    time: hhmm(n.at, tz),
    in: inText(new Date(n.at).getTime() - now),
  });
  const cats = catsOf(n.categories);
  if (n.kind === "end")
    return t("scheduler.model.next.end", { rule: n.rule_name, at });
  const p = { rule: n.rule_name, at, verb: a.verb };
  const end = n.ends_at ? hhmm(n.ends_at, tz) : "";
  if (cats && end)
    return t("scheduler.model.next.startForUntil", {
      ...p,
      categories: cats,
      end,
    });
  if (cats)
    return t("scheduler.model.next.startFor", { ...p, categories: cats });
  if (end) return t("scheduler.model.next.startUntil", { ...p, end });
  return t("scheduler.model.next.start", p);
}

/** The queue card's line: "Evenings" + "limit 40 MiB/s, 18:00 to 23:00". */
export function nextRuleParts(
  n: NextChange,
  tz: string,
): { name: string; rest: string } {
  if (n.kind === "end")
    return {
      name: n.rule_name,
      rest: t("scheduler.model.parts.ends", { time: hhmm(n.at, tz) }),
    };
  const what =
    n.action === "bandwidth"
      ? n.value || n.percent
        ? t("scheduler.model.scoped.limit", {
            limit: limitText(n.value, n.percent),
          })
        : t("scheduler.model.scoped.full")
      : actionText(n.action, n.value).label.toLocaleLowerCase(locale());
  const span = n.ends_at
    ? t("scheduler.model.parts.span", {
        from: hhmm(n.at, tz),
        to: hhmm(n.ends_at, tz),
      })
    : t("scheduler.model.from", { time: hhmm(n.at, tz) });
  const cats = catsOf(n.categories);
  return {
    name: n.rule_name,
    rest: cats
      ? t("scheduler.model.parts.restFor", { what, categories: cats, span })
      : t("scheduler.model.parts.rest", { what, span }),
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
  const get = (type: string) => parts.find((p) => p.type === type)?.value ?? "";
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
      title: t("scheduler.model.head.paused.title"),
      body: t("scheduler.model.head.paused.body"),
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
      title: t("scheduler.model.head.vacation.title", {
        day: dayText(eff.vacation.until),
      }),
      body: t("scheduler.model.head.vacation.body"),
    };

  if (status?.downloads_paused) {
    if (status.pause_until)
      return {
        tone: "info",
        title: t("scheduler.model.head.timedPause.title", {
          time: hhmm(status.pause_until, tz),
        }),
        body: join(t("scheduler.model.head.timedPause.body"), next),
      };
    const r = rule("downloads");
    if (r?.action === "pause" && !held("downloads"))
      return {
        tone: "info",
        title: t("scheduler.model.head.ruleTitle", { rule: r.rule_name }),
        body: join(
          r.until
            ? t("scheduler.model.head.endsAt", { time: hhmm(r.until, tz) })
            : t("scheduler.model.head.holds"),
          next,
        ),
      };
    return {
      tone: "info",
      title: t("scheduler.model.head.byHand.title"),
      body: join(t("scheduler.model.head.byHand.body"), next),
    };
  }
  const limit = status?.bandwidth_limit ?? 0;
  if (limit > 0) {
    if (status?.limit_until)
      return {
        tone: "info",
        title: t("scheduler.model.head.timedLimit.title", {
          limit: speedText(limit),
        }),
        body: join(
          t("scheduler.model.head.timedLimit.body", {
            time: hhmm(status.limit_until, tz),
          }),
          next,
        ),
      };
    if (status?.limit_source === "rule") {
      const r = rule("bandwidth");
      return {
        tone: "info",
        title: r
          ? t("scheduler.model.head.ruleLimit.title", {
              rule: r.rule_name,
              limit: speedText(limit),
            })
          : t("scheduler.model.head.ruleLimit.anon", {
              limit: speedText(limit),
            }),
        body: next,
      };
    }
    return {
      tone: "info",
      title: t("scheduler.model.head.manualLimit.title", {
        limit: speedText(limit),
      }),
      body: join(t("scheduler.model.head.byHand.body"), next),
    };
  }
  const r = rule("bandwidth");
  return {
    tone: "info",
    title:
      r && !held("bandwidth")
        ? t("scheduler.model.head.full.rule", { rule: r.rule_name })
        : t("scheduler.model.head.full.none"),
    body: next || t("scheduler.model.head.noRule"),
  };
}
