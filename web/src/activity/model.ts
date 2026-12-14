// Types and helpers of the activity log, the live log tail and the
// notification channels (GONZBD-135).

export type ActivityLevel = "info" | "success" | "warn" | "error";

export interface ActivityEvent {
  id: number;
  at: string;
  type: string;
  source: string;
  level: ActivityLevel;
  title: string;
  detail?: string;
  target_type?: string;
  target_id?: string;
  actor?: string;
  read: boolean;
}

export interface ActivityCounts {
  all: number;
  unread: number;
  warn: number;
  error: number;
  audit: number;
}

export interface ActivityPage {
  events: ActivityEvent[];
  next_cursor: string;
  counts: ActivityCounts;
}

export interface LogEntry {
  seq: number;
  time: string;
  level: "DEBUG" | "INFO" | "WARN" | "ERROR";
  msg: string;
  line: string;
}

export interface LogLevelState {
  level: string;
  base: string;
  until?: string;
}

export interface LogsResponse {
  entries: LogEntry[];
  level: LogLevelState;
}

export type TabId = "all" | "unread" | "warn" | "err" | "audit";

/** The sources the screen filters by, with the label the design shows. */
export const SOURCES: { value: string; label: string }[] = [
  { value: "", label: "All sources" },
  { value: "job", label: "Job" },
  { value: "server", label: "Server" },
  { value: "storage", label: "Storage" },
  { value: "scheduler", label: "Scheduler" },
  { value: "settings", label: "Settings" },
  { value: "audit", label: "Audit" },
  { value: "notification", label: "Notification" },
  { value: "queue", label: "Queue" },
  { value: "rss", label: "RSS" },
  { value: "backup", label: "Backup" },
];

export function sourceLabel(source: string): string {
  return (
    SOURCES.find((s) => s.value === source)?.label ??
    source.charAt(0).toUpperCase() + source.slice(1)
  );
}

export interface Look {
  icon: string;
  /** Colour token of the icon. */
  tone: "good" | "warn" | "bad" | "accent" | "muted";
}

/** The icon and colour of an entry, from its type and level. */
export function lookOf(e: Pick<ActivityEvent, "type" | "level">): Look {
  const t = e.type;
  if (t === "job.completed") return { icon: "circle-check", tone: "good" };
  if (t === "job.failed") return { icon: "circle-x", tone: "bad" };
  if (t === "server.down") return { icon: "server", tone: "bad" };
  if (t === "server.up") return { icon: "server", tone: "good" };
  if (t === "quota.low") return { icon: "gauge", tone: "warn" };
  if (t === "storage.intake_resumed")
    return { icon: "circle-check", tone: "good" };
  if (t.startsWith("storage.")) return { icon: "triangle-alert", tone: "warn" };
  if (t === "queue.finished") return { icon: "circle-check", tone: "good" };
  if (t === "queue.paused") return { icon: "pause", tone: "muted" };
  if (t === "queue.resumed") return { icon: "play", tone: "good" };
  if (t === "update.available") return { icon: "download", tone: "good" };
  if (t === "backup.uploaded") return { icon: "cloud-upload", tone: "good" };
  if (t === "backup.upload_failed") return { icon: "cloud-off", tone: "bad" };
  if (t === "notify.failed") return { icon: "bell", tone: "warn" };
  if (t === "auth.signin_failed") return { icon: "shield-alert", tone: "warn" };
  if (t === "auth.signin") return { icon: "plug", tone: "muted" };
  if (t.startsWith("audit.")) return { icon: "key-round", tone: "muted" };
  if (t.startsWith("status.")) return { icon: "gauge", tone: "muted" };
  if (t.startsWith("schedule."))
    return { icon: "calendar-clock", tone: "muted" };
  if (t.startsWith("settings.")) return { icon: "settings", tone: "muted" };
  switch (e.level) {
    case "error":
      return { icon: "circle-x", tone: "bad" };
    case "warn":
      return { icon: "triangle-alert", tone: "warn" };
    case "success":
      return { icon: "circle-check", tone: "good" };
  }
  return { icon: "info", tone: "accent" };
}

/** The toast tone of an entry. */
export function toastTone(l: ActivityLevel): "good" | "warn" | "bad" | "info" {
  return l === "error"
    ? "bad"
    : l === "warn"
      ? "warn"
      : l === "success"
        ? "good"
        : "info";
}

const two = (n: number) => String(n).padStart(2, "0");

/** "15:05:12" in the browser's time zone. */
export function clockSeconds(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  return `${two(d.getHours())}:${two(d.getMinutes())}:${two(d.getSeconds())}`;
}

const DAY = 86400000;
const startOfDay = (d: Date) =>
  new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();

/** "Today · Saturday 12 December", "Yesterday · …" or "Friday 11 December". */
export function dayHeading(iso: string, now: Date = new Date()): string {
  const d = new Date(iso);
  const date = d.toLocaleDateString("en-GB", {
    weekday: "long",
    day: "numeric",
    month: "long",
  });
  const diff = Math.round((startOfDay(now) - startOfDay(d)) / DAY);
  if (diff === 0) return `Today · ${date}`;
  if (diff === 1) return `Yesterday · ${date}`;
  return date;
}

export interface DayGroup {
  key: string;
  heading: string;
  events: ActivityEvent[];
}

/** Splits entries (newest first) into local-day groups, keeping their order. */
export function groupByDay(
  events: ActivityEvent[],
  now: Date = new Date(),
): DayGroup[] {
  const out: DayGroup[] = [];
  for (const e of events) {
    const d = new Date(e.at);
    const key = `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`;
    const last = out[out.length - 1];
    if (last && last.key === key) last.events.push(e);
    else out.push({ key, heading: dayHeading(e.at, now), events: [e] });
  }
  return out;
}

/** The query string of GET /api/v1/activity for the screen's controls. */
export function activityQuery(f: {
  tab: TabId;
  source: string;
  q: string;
  cursor?: string;
  limit?: number;
}): string {
  const p = new URLSearchParams();
  if (f.tab === "unread") p.set("unread", "1");
  if (f.tab === "warn") p.set("level", "warn");
  if (f.tab === "err") p.set("level", "error");
  const source = f.tab === "audit" ? "audit" : f.source;
  if (source) p.set("source", source);
  if (f.q.trim()) p.set("q", f.q.trim());
  if (f.cursor) p.set("cursor", f.cursor);
  p.set("limit", String(f.limit ?? 50));
  return p.toString();
}

/** Does an entry belong in the list the controls describe? */
export function matches(
  e: ActivityEvent,
  f: { tab: TabId; source: string; q: string },
): boolean {
  if (f.tab === "unread" && e.read) return false;
  if (f.tab === "warn" && e.level !== "warn") return false;
  if (f.tab === "err" && e.level !== "error") return false;
  const source = f.tab === "audit" ? "audit" : f.source;
  if (source && e.source !== source) return false;
  const q = f.q.trim().toLowerCase();
  if (q && !`${e.title} ${e.detail ?? ""}`.toLowerCase().includes(q))
    return false;
  return true;
}

/**
 * One log line as the design shows it: a JSON object that starts with the
 * time, level and message and carries the remaining fields after them.
 */
export function logLine(e: LogEntry): string {
  try {
    const raw = JSON.parse(e.line) as Record<string, unknown>;
    const { time, level, msg, ...rest } = raw;
    void time;
    void level;
    void msg;
    return JSON.stringify({
      t: clockSeconds(e.time),
      lvl: e.level.toLowerCase(),
      msg: e.msg,
      ...rest,
    });
  } catch {
    return e.line;
  }
}

/** Entries as CSV, for the Export button. */
export function activityCsv(events: ActivityEvent[]): string {
  const cell = (v: string) => `"${v.replaceAll('"', '""')}"`;
  const head = "time,source,level,type,title,detail,read";
  const rows = events.map((e) =>
    [
      e.at,
      e.source,
      e.level,
      e.type,
      cell(e.title),
      cell(e.detail ?? ""),
      e.read ? "yes" : "no",
    ].join(","),
  );
  return [head, ...rows].join("\n") + "\n";
}

// ---- notification channels ----

/** A channel kind: ntfy, webhook, email, apprise or a provider of the schema. */
export type ChannelKind = string;

export interface ChannelConfig {
  url?: string;
  topic?: string;
  token?: string;
  secret?: string;
  host?: string;
  port?: number;
  security?: "none" | "starttls" | "tls";
  username?: string;
  password?: string;
  from?: string;
  to?: string;
  tag?: string;
  /** The settings of a provider channel, by the field names of its schema. */
  fields?: Record<string, string>;
}

export interface Channel {
  id?: string;
  kind: ChannelKind;
  name: string;
  enabled: boolean;
  events: string[];
  config: ChannelConfig;
  last?: { at: string; ok: boolean; error?: string };
}

/** One setting of a provider, as the API describes it. */
export interface ChannelField {
  name: string;
  label: string;
  type: "text" | "url" | "number" | "select";
  required?: boolean;
  secret?: boolean;
  help?: string;
  placeholder?: string;
  default?: string;
  options?: { value: string; label: string }[];
}

/** A kind of channel: where it sits in the Add channel menu and its form. */
export interface ChannelType {
  kind: string;
  label: string;
  group: string;
  summary?: string;
  docs?: string;
  /** Has its own form (ntfy, webhook, email, Apprise). */
  builtin?: boolean;
  fields?: ChannelField[];
}

export interface ChannelList {
  channels: Channel[];
  events: string[];
  types?: ChannelType[];
}

export const MASK = "********";

export const EVENT_LABELS: Record<string, string> = {
  "job.added": "Job added",
  "job.failed": "Job failed",
  "job.completed": "Job completed",
  "disk.low": "Disk below threshold",
  "server.down": "Server down",
  "quota.low": "Server quota",
  "queue.finished": "Queue finished",
  "queue.paused": "Queue paused",
  "queue.resumed": "Queue resumed",
  "update.available": "Update available",
  "backup.upload_failed": "Backup upload failed",
};

/** The groups of the Add channel menu, in order. */
export const GROUPS = ["Chat", "Push", "Email", "Home and media", "Other"];

/** The kinds a server that predates the schema still offers. */
export const BUILTIN_TYPES: ChannelType[] = [
  { kind: "ntfy", label: "ntfy", group: "Push", builtin: true },
  { kind: "webhook", label: "Webhook", group: "Other", builtin: true },
  { kind: "email", label: "Email (SMTP)", group: "Email", builtin: true },
  { kind: "apprise", label: "Apprise", group: "Other", builtin: true },
];

/** The line under a channel's name: where it sends to. */
export function channelSummary(c: Channel, type?: ChannelType): string {
  const g = c.config;
  switch (c.kind) {
    case "ntfy": {
      let host = g.url ?? "";
      try {
        host = new URL(host).host;
      } catch {
        /* keep the raw text */
      }
      return `Topic ${g.topic ?? ""} on ${host || "ntfy.sh"}`;
    }
    case "webhook":
      return g.secret
        ? "POST JSON to any URL, signed with HMAC-SHA256"
        : "POST JSON to any URL";
    case "email":
      return `SMTP via ${g.host ?? ""}, to ${g.to ?? ""}`;
    case "apprise":
      return "POST to an Apprise API endpoint";
  }
  return type?.summary ?? type?.label ?? c.kind;
}
