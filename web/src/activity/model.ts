import { t } from "../i18n/index.ts";
import { locale } from "../format.ts";
import { retryKindName, retryReason } from "../job/retryText.ts";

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
  /** Values for the text of `type`, for the entries that have a code to word. */
  params?: Record<string, unknown>;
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
const SOURCE_KEYS = [
  ["", "activity.source.all"],
  ["job", "activity.source.job"],
  ["server", "activity.source.server"],
  ["storage", "activity.source.storage"],
  ["scheduler", "activity.source.scheduler"],
  ["settings", "activity.source.settings"],
  ["audit", "activity.source.audit"],
  ["notification", "activity.source.notification"],
  ["queue", "activity.source.queue"],
  ["rss", "activity.source.rss"],
  ["backup", "activity.source.backup"],
  ["plugin", "activity.source.plugin"],
] as const;

/** The sources the screen filters by, labelled in the language in force. */
export const sources = (): { value: string; label: string }[] =>
  SOURCE_KEYS.map(([value, key]) => ({ value, label: t(key) }));

export function sourceLabel(source: string): string {
  const hit = SOURCE_KEYS.find(([value]) => value === source);
  return hit ? t(hit[1]) : source.charAt(0).toUpperCase() + source.slice(1);
}

export interface Look {
  icon: string;
  /** Colour token of the icon. */
  tone: "good" | "warn" | "bad" | "accent" | "muted";
}

/** The icon and colour of an entry, from its type and level. */
export function lookOf(
  e: Pick<ActivityEvent, "type" | "level" | "params">,
): Look {
  const ty = e.type;
  if (ty === "job.completed") return { icon: "circle-check", tone: "good" };
  if (ty === "job.failed") return { icon: "circle-x", tone: "bad" };
  if (ty === "server.down") return { icon: "server", tone: "bad" };
  if (ty === "server.up") return { icon: "server", tone: "good" };
  if (ty === "server.endpoint_down") return { icon: "server", tone: "warn" };
  if (ty === "server.endpoint_up") return { icon: "server", tone: "good" };
  if (ty === "tuning.endpoint_order")
    return { icon: "arrow-left-right", tone: "accent" };
  if (ty === "tuning.hour_hold") return { icon: "clock", tone: "warn" };
  if (ty.startsWith("tuning.hour_")) return { icon: "clock", tone: "accent" };
  if (ty === "server.errors") return { icon: "server", tone: "warn" };
  if (ty === "server.errors_cleared") return { icon: "server", tone: "good" };
  if (ty === "quota.low") return { icon: "gauge", tone: "warn" };
  if (ty === "storage.intake_resumed")
    return { icon: "circle-check", tone: "good" };
  if (ty.startsWith("storage."))
    return { icon: "triangle-alert", tone: "warn" };
  if (ty === "queue.finished") return { icon: "circle-check", tone: "good" };
  if (ty === "job.retry_added") return { icon: "shuffle", tone: "accent" };
  if (ty === "job.retry_none") return { icon: "shuffle", tone: "muted" };
  if (ty === "job.held") return { icon: "pause", tone: "warn" };
  if (ty === "job.not_imported") return { icon: "folder-x", tone: "warn" };
  if (ty === "seeding.goal_reached")
    return { icon: "circle-check", tone: "good" };
  if (ty === "torrent.killswitch")
    return {
      icon: "triangle-alert",
      tone: e.params?.state === "down" ? "warn" : "good",
    };
  if (ty === "source.down") return { icon: "server", tone: "bad" };
  if (ty === "source.up") return { icon: "server", tone: "good" };
  if (ty === "debrid.premium_expiring")
    return { icon: "triangle-alert", tone: "warn" };
  if (ty === "debrid.failover") return { icon: "shuffle", tone: "warn" };
  if (ty === "queue.paused") return { icon: "pause", tone: "muted" };
  if (ty === "queue.resumed") return { icon: "play", tone: "good" };
  if (ty === "update.available") return { icon: "download", tone: "good" };
  if (ty === "backup.uploaded") return { icon: "cloud-upload", tone: "good" };
  if (ty === "backup.upload_failed") return { icon: "cloud-off", tone: "bad" };
  if (ty === "notify.failed") return { icon: "bell", tone: "warn" };
  if (ty === "auth.signin_failed")
    return { icon: "shield-alert", tone: "warn" };
  if (ty === "auth.signin") return { icon: "plug", tone: "muted" };
  if (ty.startsWith("audit.")) return { icon: "key-round", tone: "muted" };
  if (ty.startsWith("status.")) return { icon: "gauge", tone: "muted" };
  if (ty.startsWith("schedule."))
    return { icon: "calendar-clock", tone: "muted" };
  if (ty.startsWith("settings.")) return { icon: "settings", tone: "muted" };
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
  // English keeps the day-month order of the design (en-GB); other languages use their own.
  const date = d.toLocaleDateString(locale() === "en" ? "en-GB" : locale(), {
    weekday: "long",
    day: "numeric",
    month: "long",
  });
  const diff = Math.round((startOfDay(now) - startOfDay(d)) / DAY);
  if (diff === 0) return t("activity.day.today", { date });
  if (diff === 1) return t("activity.day.yesterday", { date });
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
  if (
    q &&
    !`${eventTitle(e)} ${eventDetail(e) ?? ""}`.toLowerCase().includes(q)
  )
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
      cell(eventTitle(e)),
      cell(eventDetail(e) ?? ""),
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

/** The text of an entry that carries a code and params instead of a sentence (GONZBD-327). */
export interface CodedText {
  title: string;
  detail?: string;
  /** The server's detail stands in when `detail` is not worded (a code the app does not know). */
  keepDetail?: boolean;
}

const KILL_SWITCH_REASONS = {
  no_interface: "activity.coded.killSwitch.reason.noInterface",
  interfaces_unreadable:
    "activity.coded.killSwitch.reason.interfacesUnreadable",
  interface_down: "activity.coded.killSwitch.reason.interfaceDown",
  interface_no_address: "activity.coded.killSwitch.reason.interfaceNoAddress",
  interface_missing: "activity.coded.killSwitch.reason.interfaceMissing",
  no_proxy: "activity.coded.killSwitch.reason.noProxy",
  proxy_invalid: "activity.coded.killSwitch.reason.proxyInvalid",
  proxy_unreachable: "activity.coded.killSwitch.reason.proxyUnreachable",
} as const;

const SOURCE_REASONS = {
  token_refused: "activity.coded.source.reason.tokenRefused",
  premium_expired: "activity.coded.source.reason.premiumExpired",
  service_down: "activity.coded.source.reason.serviceDown",
  unreachable: "activity.coded.source.reason.unreachable",
} as const;

const text = (v: unknown): string => (typeof v === "string" ? v : "");
const count = (v: unknown): number => (typeof v === "number" ? v : 0);

/**
 * Words a coded entry in the language in force: the activity type is the code,
 * the params fill it in. It is undefined for every other entry, which keeps the
 * title and detail the server wrote.
 */
export function codedText(
  type: string,
  params: Record<string, unknown> | undefined,
): CodedText | undefined {
  const p = params ?? {};
  if (type === "seeding.goal_reached") {
    const title = t("activity.coded.seedingGoal.title", { name: text(p.name) });
    if (text(p.reason) === "time")
      return {
        title,
        detail: t("activity.coded.seedingGoal.time", {
          minutes: count(p.minutes),
        }),
      };
    const ratio = new Intl.NumberFormat(locale(), {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(count(p.ratio));
    return { title, detail: t("activity.coded.seedingGoal.ratio", { ratio }) };
  }
  if (type === "torrent.killswitch") {
    if (text(p.state) !== "down")
      return { title: t("activity.coded.killSwitch.up") };
    const reason = text(p.reason);
    const key =
      reason in KILL_SWITCH_REASONS
        ? KILL_SWITCH_REASONS[reason as keyof typeof KILL_SWITCH_REASONS]
        : "activity.coded.killSwitch.reason.unknown";
    return {
      title: t("activity.coded.killSwitch.down"),
      detail: t(key, { interface: text(p.interface) }),
    };
  }
  // The cross-protocol retry (GONZBD-320): coded entries; one without params keeps the server's text.
  if (params && type === "job.retry_added")
    return {
      title: t("activity.retry.added", {
        name: text(p.name),
        to: retryKindName(p.to_kind),
      }),
      detail: text(p.release) || undefined,
      keepDetail: true,
    };
  if (params && type === "job.retry_none")
    return {
      title: t("activity.retry.none", { name: text(p.name) }),
      detail: retryReason(text(p.code)),
      keepDetail: true,
    };
  if (type === "source.down" || type === "source.up") {
    const kind = text(p.kind);
    const name = text(p.name);
    if (type === "source.up")
      return { title: t("activity.coded.source.up", { kind, name }) };
    const reason = text(p.reason);
    const key =
      reason in SOURCE_REASONS
        ? SOURCE_REASONS[reason as keyof typeof SOURCE_REASONS]
        : "activity.coded.source.reason.unknown";
    return {
      title: t("activity.coded.source.down", { kind, name }),
      detail: t(key),
    };
  }
  // An entry from before GONZBD-328 holds a sentence and no params: it keeps its text.
  if (type === "debrid.premium_expiring" && text(p.account_id)) {
    const name = text(p.name);
    const days = count(p.days_left);
    const key =
      text(p.state) === "ended"
        ? "activity.coded.debridPremium.ended"
        : days < 1
          ? "activity.coded.debridPremium.today"
          : "activity.coded.debridPremium.ending";
    const end = new Date(text(p.expires_at));
    return {
      title: t(key, { name, days }),
      detail: t("activity.coded.debridPremium.detail", {
        service: DEBRID_SERVICES[text(p.service)] ?? text(p.service),
        name,
        date: Number.isNaN(end.getTime())
          ? ""
          : new Intl.DateTimeFormat(locale(), { dateStyle: "medium" }).format(
              end,
            ),
      }),
    };
  }
  return undefined;
}

/** The names of the debrid services, which are product names and not translated. */
const DEBRID_SERVICES: Record<string, string> = {
  realdebrid: "Real-Debrid",
  alldebrid: "AllDebrid",
  premiumize: "Premiumize",
  torbox: "TorBox",
};

/** The title of an activity entry: worded from its code, or as the server wrote it. */
export const eventTitle = (e: ActivityEvent): string =>
  codedText(e.type, e.params)?.title ?? e.title;

/** The detail of an activity entry, likewise. */
export const eventDetail = (e: ActivityEvent): string | undefined => {
  const c = codedText(e.type, e.params);
  return c ? (c.detail ?? (c.keepDetail ? e.detail : undefined)) : e.detail;
};

const EVENT_KEYS = {
  "job.added": "activity.event.jobAdded",
  "job.failed": "activity.event.jobFailed",
  "job.held": "activity.event.jobHeld",
  "job.not_imported": "activity.event.jobNotImported",
  "debrid.premium_expiring": "activity.event.debridPremium",
  "job.completed": "activity.event.jobCompleted",
  "disk.low": "activity.event.diskLow",
  "server.down": "activity.event.serverDown",
  "quota.low": "activity.event.quotaLow",
  "queue.finished": "activity.event.queueFinished",
  "queue.paused": "activity.event.queuePaused",
  "queue.resumed": "activity.event.queueResumed",
  "update.available": "activity.event.updateAvailable",
  "backup.upload_failed": "activity.event.backupUploadFailed",
  "seeding.goal_reached": "activity.event.seedingGoal",
  "torrent.killswitch": "activity.event.killSwitch",
  "source.down": "activity.event.sourceDown",
  "source.up": "activity.event.sourceDown",
} as const;

/**
 * The names of the notification events. Each value is read through a getter,
 * so it is written in the language in force whenever it is looked up, and
 * `EVENT_LABELS[key]` and `Object.keys(EVENT_LABELS)` work as on a plain table.
 */
export const EVENT_LABELS: Record<string, string> = Object.defineProperties(
  {},
  Object.fromEntries(
    Object.entries(EVENT_KEYS).map(([event, key]) => [
      event,
      { enumerable: true, get: () => t(key) },
    ]),
  ),
) as Record<string, string>;

/** The groups of the Add channel menu, in order. */
export const GROUPS = ["Chat", "Push", "Email", "Home and media", "Other"];

const GROUP_KEYS = {
  Chat: "activity.group.chat",
  Push: "activity.group.push",
  Email: "activity.group.email",
  "Home and media": "activity.group.homeMedia",
  Other: "activity.group.other",
} as const;

/** The heading of a menu group in the language in force; GROUPS stay the names the server uses. */
export const groupLabel = (group: string): string =>
  group in GROUP_KEYS ? t(GROUP_KEYS[group as keyof typeof GROUP_KEYS]) : group;

/** The kinds a server that predates the schema still offers. */
export const BUILTIN_TYPES: ChannelType[] = [
  { kind: "ntfy", label: "ntfy", group: "Push", builtin: true },
  { kind: "webhook", label: "Webhook", group: "Other", builtin: true },
  {
    kind: "email",
    get label() {
      return t("activity.channel.email");
    },
    group: "Email",
    builtin: true,
  },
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
      return t("activity.channel.ntfy", {
        topic: g.topic ?? "",
        host: host || "ntfy.sh",
      });
    }
    case "webhook":
      return g.secret
        ? t("activity.channel.webhookSigned")
        : t("activity.channel.webhook");
    case "email":
      return t("activity.channel.email.summary", {
        host: g.host ?? "",
        to: g.to ?? "",
      });
    case "apprise":
      return t("activity.channel.apprise");
  }
  return type?.summary ?? type?.label ?? c.kind;
}

/**
 * The words of an entry for a list row: the same title and detail as eventTitle and eventDetail, and
 * for an entry of the cross-protocol retry (GONZBD-320) the job it added, `newJobId`.
 */
export function eventText(e: ActivityEvent): {
  title: string;
  detail?: string;
  newJobId?: string;
} {
  const p = e.params;
  return {
    title: eventTitle(e),
    detail: eventDetail(e),
    newJobId:
      e.type === "job.retry_added" && p && typeof p.new_job_id === "string"
        ? p.new_job_id
        : undefined,
  };
}
