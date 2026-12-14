import { formatBytes } from "../format.ts";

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

export const ACTIONS: { value: RuleAction; label: string; hint: string }[] = [
  {
    value: "accept",
    label: "Accept",
    hint: "Add the item when it matches, and stop",
  },
  {
    value: "reject",
    label: "Reject",
    hint: "Skip the item when it matches, and stop",
  },
  {
    value: "require",
    label: "Require",
    hint: "Skip the item unless it matches; if it does, go on to the next rule",
  },
];

export const actionTone = (a: RuleAction | RssDecision["outcome"]) =>
  a === "accept" ? "good" : a === "ignore" ? "neutral" : "bad";

export const PRIORITIES: { value: string; label: string }[] = [
  { value: "", label: "The category's priority" },
  { value: "-1", label: "Low" },
  { value: "0", label: "Normal" },
  { value: "1", label: "High" },
  { value: "2", label: "Force" },
];

export const priorityName = (p: number | null | undefined): string =>
  PRIORITIES.find((x) => x.value === String(p))?.label ?? "";

export function intervalText(min: number): string {
  if (min % 1440 === 0) return `${min / 1440} d`;
  if (min % 60 === 0) return `${min / 60} h`;
  return `${min} min`;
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
  if (r.title) parts.push(`title ${r.title}`);
  if (r.category) parts.push(`category ${r.category}`);
  if (r.size_min && r.size_max)
    parts.push(`${formatBytes(r.size_min)} to ${formatBytes(r.size_max)}`);
  else if (r.size_min) parts.push(`at least ${formatBytes(r.size_min)}`);
  else if (r.size_max) parts.push(`at most ${formatBytes(r.size_max)}`);
  if (r.max_age_hours) parts.push(`under ${r.max_age_hours} h old`);
  return parts.join(" · ") || "every item";
}

/** What an accepting rule sets, in one line; "" when it sets nothing. */
export function ruleSets(r: RssRule): string {
  const parts: string[] = [];
  if (r.set_category) parts.push(`category ${r.set_category}`);
  if (r.set_priority !== null && r.set_priority !== undefined)
    parts.push(`${priorityName(r.set_priority).toLowerCase()} priority`);
  if (r.pause) parts.push("added paused");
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
  const t = Date.parse(iso);
  if (Number.isNaN(t) || t < Date.parse("2000-01-01")) return "";
  const h = Math.max(0, (now - t) / 3_600_000);
  if (h < 1) return `${Math.max(1, Math.round(h * 60))} min`;
  if (h < 48) return `${Math.round(h)} h`;
  return `${Math.round(h / 24)} d`;
}

export function decisionText(d: RssDecision): string {
  switch (d.outcome) {
    case "accept":
      return `Accept · rule ${d.rule}`;
    case "reject":
      return d.rule ? `Reject · rule ${d.rule}` : "Reject";
    default:
      return "Ignored";
  }
}
