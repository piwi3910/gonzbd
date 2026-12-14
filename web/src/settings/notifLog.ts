// Types and helpers of the notification log (GONZBD-207): every event that
// fired and each attempt to deliver it, for channels, webhooks and web push.

export type DeliveryStatus = "ok" | "retrying" | "failed" | "skipped";

export interface LogDelivery {
  id: number;
  event_id?: number;
  kind?: "channel" | "webhook" | "push";
  target_id?: string;
  target_name?: string;
  /** The channel type: discord, email, webhook, push, ... */
  method?: string;
  at: string;
  event: string;
  attempt: number;
  status: DeliveryStatus;
  reason?: string;
  duration_ms: number;
  http_method?: string;
  target?: string;
  signed?: boolean;
  request?: string;
  response_code?: number;
  response_body?: string;
  error?: string;
}

export interface LogEvent {
  id: number;
  at: string;
  type: string;
  level: string;
  source?: string;
  subject?: string;
  message?: string;
  target_type?: string;
  target_id?: string;
  deliveries: LogDelivery[];
}

export interface LogTarget {
  kind: "channel" | "webhook" | "push";
  id: string;
  name: string;
  method: string;
}

export interface Retention {
  days: number;
  max_events: number;
}

export interface NotificationLogPage {
  events: LogEvent[];
  next?: number;
  event_keys: string[];
  targets: LogTarget[];
  retention: Retention;
}

export interface WebhookHistoryPage {
  deliveries: LogDelivery[];
  next?: number;
  event_keys: string[];
  webhooks: LogTarget[];
}

export const RESULT_LABELS: Record<DeliveryStatus, string> = {
  ok: "Sent",
  failed: "Failed",
  retrying: "Retrying",
  skipped: "Skipped",
};

export const RESULT_TONES = {
  ok: "good",
  failed: "bad",
  retrying: "warn",
  skipped: "neutral",
} as const;

export const LOG_EVENT_LABELS: Record<string, string> = {
  "job.added": "Job added",
  "job.failed": "Job failed",
  "job.completed": "Job completed",
  "disk.low": "Disk low",
  "server.down": "Server down",
  "quota.low": "Server quota",
  "queue.finished": "Queue finished",
  "queue.paused": "Queue paused",
  "queue.resumed": "Queue resumed",
  "update.available": "Update available",
  "backup.upload_failed": "Backup upload failed",
  test: "Test",
};

const METHODS: Record<string, string> = {
  push: "Web push",
  webhook: "Webhook",
  email: "Email",
  ntfy: "ntfy",
  apprise: "Apprise",
  googlechat: "Google Chat",
  homeassistant: "Home Assistant",
  rocketchat: "Rocket.Chat",
  teams: "Microsoft Teams",
  sendgrid: "SendGrid",
  simplepush: "Simplepush",
  pushbullet: "Pushbullet",
  pushsafer: "Pushsafer",
  notifiarr: "Notifiarr",
  mailgun: "Mailgun",
  plex: "Plex",
  emby: "Emby",
  jellyfin: "Jellyfin",
};

/** The type of a channel as the log names it: "Discord", "Web push", ... */
export function methodLabel(m: string | undefined): string {
  if (!m) return "";
  return METHODS[m] ?? m.charAt(0).toUpperCase() + m.slice(1);
}

/** "kind:id" of the Channel filter, split back into the two query parameters. */
export function targetParams(v: string): string {
  if (!v) return "";
  const [kind, ...id] = v.split(":");
  const q = new URLSearchParams({ kind: kind ?? "" });
  if (id.join(":")) q.set("target", id.join(":"));
  return q.toString();
}

export interface LogFilters {
  event: string;
  target: string;
  result: string;
}

/** The query string of a log request. */
export function logQuery(f: LogFilters, before?: number): string {
  const q = new URLSearchParams(targetParams(f.target));
  if (f.event) q.set("event", f.event);
  if (f.result) q.set("result", f.result);
  if (before) q.set("before", String(before));
  const s = q.toString();
  return s ? `?${s}` : "";
}

/** When an attempt happened, to the second. */
export const logTime = (iso: string): string => {
  const d = new Date(iso);
  return Number.isNaN(d.getTime())
    ? iso
    : d.toLocaleString([], {
        month: "short",
        day: "numeric",
        hour: "2-digit",
        minute: "2-digit",
        second: "2-digit",
      });
};
