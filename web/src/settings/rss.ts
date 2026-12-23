import { formatBytes } from "../format.ts";
import { t } from "../i18n/index.ts";

// RSS feeds with filter rules (GONZBD-190); the shapes of /api/v1/rss.

export interface RssFeed {
  id: string;
  name: string;
  /** The address with key-like query parameters redacted. */
  url: string;
  interval_minutes: number;
  category: string;
  priority: number | null;
  enabled: boolean;
  take_backlog: boolean;
  /** The feed takes torrents: a magnet link or .torrent item that a rule accepts becomes a torrent job. */
  torrent: boolean;
  rules: number;
  last_fetch_at?: string;
  last_status: "" | "ok" | "error";
  last_error?: string;
  last_items: number;
  last_taken: number;
  failures: number;
}

export type RuleAction = "accept" | "reject" | "require";

export interface RssRule {
  id: string;
  feed_id: string;
  position: number;
  name?: string;
  action: RuleAction;
  title?: string;
  category?: string;
  size_min?: number;
  size_max?: number;
  max_age_hours?: number;
  set_category?: string;
  set_priority?: number | null;
  pause?: boolean;
}

export interface RssDecision {
  outcome: "accept" | "reject" | "ignore";
  rule: number;
  rule_id?: string;
  reason: string;
}

export interface RssPreviewItem {
  title: string;
  link: string;
  size?: number;
  categories?: string[];
  published?: string;
  decision: RssDecision;
  remembered?: "" | "seen" | "taken" | "failed";
  would: boolean;
}

export interface RssPreview {
  total: number;
  would: number;
  items: RssPreviewItem[];
}

export interface RssHistoryItem {
  feed_id: string;
  feed_name: string;
  title: string;
  state: "taken" | "failed";
  job_id?: string;
  rule?: number;
  detail?: string;
  at: string;
}

// The labels are getters: they read the language when they are used, not when
// this module loads.
export const ACTIONS: { value: RuleAction; label: string; hint: string }[] = [
  {
    value: "accept",
    get label() {
      return t("settings.rss.action.accept");
    },
    get hint() {
      return t("settings.rss.action.accept.hint");
    },
  },
  {
    value: "reject",
    get label() {
      return t("settings.rss.action.reject");
    },
    get hint() {
      return t("settings.rss.action.reject.hint");
    },
  },
  {
    value: "require",
    get label() {
      return t("settings.rss.action.require");
    },
    get hint() {
      return t("settings.rss.action.require.hint");
    },
  },
];

export const actionTone = (a: RuleAction | RssDecision["outcome"]) =>
  a === "accept" ? "good" : a === "ignore" ? "neutral" : "bad";

export const PRIORITIES: { value: string; label: string }[] = [
  {
    value: "",
    get label() {
      return t("settings.rss.priority.category");
    },
  },
  {
    value: "-1",
    get label() {
      return t("settings.rss.priority.low");
    },
  },
  {
    value: "0",
    get label() {
      return t("settings.rss.priority.normal");
    },
  },
  {
    value: "1",
    get label() {
      return t("settings.rss.priority.high");
    },
  },
  {
    value: "2",
    get label() {
      return t("settings.rss.priority.force");
    },
  },
];

export const priorityName = (p: number | null | undefined): string =>
  PRIORITIES.find((x) => x.value === String(p))?.label ?? "";

export function intervalText(min: number): string {
  if (min % 1440 === 0)
    return t("settings.rss.interval.days", { n: min / 1440 });
  if (min % 60 === 0) return t("settings.rss.interval.hours", { n: min / 60 });
  return t("settings.rss.interval.minutes", { n: min });
}

/** "500 MB", "1.5 GB", "2048" (bytes) to bytes; null when it is not a size. */
export function parseSize(text: string): number | null {
  const m = /^\s*(\d+(?:[.,]\d+)?)\s*([kmgt]i?b?|b)?\s*$/i.exec(text);
  if (!m) return null;
  const n = Number(m[1]!.replace(",", "."));
  const unit = (m[2] ?? "b").toLowerCase()[0]!;
  const pow = { b: 0, k: 1, m: 2, g: 3, t: 4 }[unit] ?? 0;
  return Math.round(n * 1024 ** pow);
}

export function sizeText(n: number | undefined): string {
  return n ? formatBytes(n) : "";
}

/** What a rule tests, in one line: "title *1080p* · 1.0 GiB to 8.0 GiB · under 48 h". */
export function ruleTests(r: RssRule): string {
  const parts: string[] = [];
  if (r.title) parts.push(t("settings.rss.tests.title", { value: r.title }));
  if (r.category)
    parts.push(t("settings.rss.tests.category", { value: r.category }));
  if (r.size_min && r.size_max)
    parts.push(
      t("settings.rss.tests.sizeRange", {
        min: formatBytes(r.size_min),
        max: formatBytes(r.size_max),
      }),
    );
  else if (r.size_min)
    parts.push(
      t("settings.rss.tests.atLeast", { size: formatBytes(r.size_min) }),
    );
  else if (r.size_max)
    parts.push(
      t("settings.rss.tests.atMost", { size: formatBytes(r.size_max) }),
    );
  if (r.max_age_hours)
    parts.push(t("settings.rss.tests.maxAge", { hours: r.max_age_hours }));
  return parts.join(" · ") || t("settings.rss.tests.everyItem");
}

/** What an accepting rule sets, in one line; "" when it sets nothing. */
export function ruleSets(r: RssRule): string {
  const parts: string[] = [];
  if (r.set_category)
    parts.push(t("settings.rss.sets.category", { value: r.set_category }));
  if (r.set_priority !== null && r.set_priority !== undefined)
    parts.push(
      t("settings.rss.sets.priority", {
        priority: priorityName(r.set_priority).toLowerCase(),
      }),
    );
  if (r.pause) parts.push(t("settings.rss.sets.paused"));
  return parts.join(", ");
}

export const blankRule = (feedId: string): RssRule => ({
  id: "",
  feed_id: feedId,
  position: 0,
  action: "accept",
});

export function ageText(iso: string | undefined, now = Date.now()): string {
  if (!iso) return "";
  const at = Date.parse(iso);
  if (Number.isNaN(at) || at < Date.parse("2000-01-01")) return "";
  const h = Math.max(0, (now - at) / 3_600_000);
  if (h < 1)
    return t("settings.rss.interval.minutes", {
      n: Math.max(1, Math.round(h * 60)),
    });
  if (h < 48) return t("settings.rss.interval.hours", { n: Math.round(h) });
  return t("settings.rss.interval.days", { n: Math.round(h / 24) });
}

export function decisionText(d: RssDecision): string {
  switch (d.outcome) {
    case "accept":
      return t("settings.rss.decision.accept", { rule: d.rule });
    case "reject":
      return d.rule
        ? t("settings.rss.decision.rejectRule", { rule: d.rule })
        : t("settings.rss.decision.reject");
    default:
      return t("settings.rss.decision.ignored");
  }
}
