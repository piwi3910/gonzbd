import { t } from "../i18n/index.ts";
import type { MessageKey } from "../i18n/index.ts";
// Types and helpers of the webhooks and push notifications (GONZBD-139).

export interface WebhookLast {
  at: string;
  status: "ok" | "retrying" | "failed";
  ok: boolean;
  code?: number;
  error?: string;
}

export interface Webhook {
  id?: string;
  name: string;
  url: string;
  method: "POST" | "GET" | "PUT";
  headers: Record<string, string>;
  events: string[];
  categories: string[];
  payload_template: string;
  /** "********" when one is stored. */
  signing_secret?: string;
  enabled: boolean;
  last?: WebhookLast;
}

export interface WebhookList {
  webhooks: Webhook[];
  events: string[];
}

export interface WebhookSecret {
  name: string;
  updated_at: string;
  used_by: number;
}

export interface WebhookDelivery {
  id: number;
  at: string;
  event: string;
  attempt: number;
  status: "ok" | "retrying" | "failed";
  duration_ms: number;
  response_code?: number;
  response_body?: string;
  error?: string;
}

export const MASK = "********";

/**
 * A table of texts in the language in force: each entry reads its message when
 * it is looked up, so `TABLE[key]` and `Object.entries(TABLE)` follow a change
 * of language without the module being built again.
 */
export function lazyLabels(
  map: Record<string, MessageKey>,
): Record<string, string> {
  return Object.defineProperties(
    {},
    Object.fromEntries(
      Object.entries(map).map(([k, key]) => [
        k,
        { enumerable: true, get: () => (t as (k: MessageKey) => string)(key) },
      ]),
    ),
  ) as Record<string, string>;
}

export const EVENT_LABELS: Record<string, string> = lazyLabels({
  "job.added": "settings.webhooks.event.jobAdded",
  "job.completed": "settings.webhooks.event.jobCompleted",
  "job.failed": "settings.webhooks.event.jobFailed",
  "job.held": "settings.webhooks.event.jobHeld",
  "job.not_imported": "settings.webhooks.event.jobNotImported",
  "debrid.premium_expiring": "settings.webhooks.event.debridPremium",
  "seeding.goal_reached": "settings.webhooks.event.seedingGoal",
  "torrent.killswitch": "settings.webhooks.event.killSwitch",
  "source.down": "settings.webhooks.event.sourceDown",
  "disk.low": "settings.webhooks.event.diskLow",
  "server.down": "settings.webhooks.event.serverDown",
  "quota.low": "settings.webhooks.event.quotaLow",
  "queue.finished": "settings.webhooks.event.queueFinished",
  "queue.paused": "settings.webhooks.event.queuePaused",
  "queue.resumed": "settings.webhooks.event.queueResumed",
  "update.available": "settings.webhooks.event.updateAvailable",
  "backup.upload_failed": "settings.webhooks.event.backupUploadFailed",
});

const sentence = (key: string): string =>
  EVENT_LABELS[key] ?? key.replace(/[._]/g, " ");

/** "Job failed, disk low, queue finished", with the category filter after a colon. */
export function eventsSummary(w: Pick<Webhook, "events" | "categories">) {
  if (w.events.length === 0) return t("settings.webhooks.noEvents");
  const names = w.events.map((e, i) => {
    const s = sentence(e);
    return i === 0 ? s : s.charAt(0).toLowerCase() + s.slice(1);
  });
  const list = names.join(", ");
  return w.categories.length > 0 ? `${list}: ${w.categories.join(", ")}` : list;
}

export const blankWebhook = (): Webhook => ({
  name: "",
  url: "",
  method: "POST",
  headers: {},
  events: ["job.completed"],
  categories: [],
  payload_template: "",
  enabled: true,
});

/** The headers as the editor's lines: "Name: value". */
export function headersToText(h: Record<string, string>): string {
  return Object.entries(h)
    .map(([k, v]) => `${k}: ${v}`)
    .join("\n");
}

/** Parses "Name: value" lines; a line without a colon is an error naming it. */
export function parseHeaders(
  text: string,
): { headers: Record<string, string> } | { error: string } {
  const headers: Record<string, string> = {};
  for (const raw of text.split("\n")) {
    const line = raw.trim();
    if (!line) continue;
    const i = line.indexOf(":");
    if (i <= 0) {
      return { error: t("settings.webhooks.notAHeader", { line }) };
    }
    headers[line.slice(0, i).trim()] = line.slice(i + 1).trim();
  }
  return { headers };
}

/** Secret names a text refers to as {{secret:name}} or {secret:name}. */
export function secretRefs(text: string): string[] {
  const out: string[] = [];
  for (const m of text.matchAll(
    /\{\{secret:([A-Za-z0-9_.-]+)\}\}|\{secret:([A-Za-z0-9_.-]+)\}/g,
  ))
    out.push((m[1] ?? m[2])!);
  return out;
}

// ---- push ----

export interface PushDevice {
  id: string;
  device: string;
  endpoint_host: string;
  created_at: string;
  last_at?: string;
  last_ok: boolean;
  last_error?: string;
}

export interface PushSettings {
  enabled: boolean;
  quiet_start: string;
  quiet_end: string;
  tz: string;
  events: string[];
}

/** "23:00–07:00" for the quiet hours, "" when there are none. */
export const quietText = (
  s: Pick<PushSettings, "quiet_start" | "quiet_end">,
) => (s.quiet_start && s.quiet_end ? `${s.quiet_start}–${s.quiet_end}` : "");

/** Reads "23:00–07:00" (also with a hyphen or "to"); "" turns them off. */
export function parseQuiet(
  text: string,
): { start: string; end: string } | { error: string } {
  const x = text.trim();
  if (!x) return { start: "", end: "" };
  const m = /^(\d{1,2}):(\d{2})\s*(?:[–—-]|to)\s*(\d{1,2}):(\d{2})$/.exec(x);
  const ok = (h: string, mi: string) => Number(h) < 24 && Number(mi) < 60;
  if (!m || !ok(m[1]!, m[2]!) || !ok(m[3]!, m[4]!))
    return { error: t("settings.webhooks.quietRule") };
  const pad = (h: string, mi: string) => `${h.padStart(2, "0")}:${mi}`;
  return { start: pad(m[1]!, m[2]!), end: pad(m[3]!, m[4]!) };
}

/** A short name for this browser, from the user agent. */
export function deviceName(ua = navigator.userAgent): string {
  const browser = /Edg\//.test(ua)
    ? "Edge"
    : /Firefox\//.test(ua)
      ? "Firefox"
      : /Chrome\//.test(ua)
        ? "Chrome"
        : /Safari\//.test(ua)
          ? "Safari"
          : t("settings.webhooks.device.browser");
  const os = /iPhone/.test(ua)
    ? "iPhone"
    : /iPad/.test(ua)
      ? "iPad"
      : /Android/.test(ua)
        ? "Android"
        : /Mac OS X/.test(ua)
          ? "macOS"
          : /Windows/.test(ua)
            ? "Windows"
            : /Linux/.test(ua)
              ? "Linux"
              : "";
  return os ? t("settings.webhooks.device.on", { browser, os }) : browser;
}
