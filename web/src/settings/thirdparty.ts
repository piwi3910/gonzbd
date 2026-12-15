import { t } from "../i18n/index.ts";
import { lazyLabels } from "./webhooks.ts";
// Types and helpers of the 3rd-party integrations (GONZBD-211).

export interface IntegrationRule {
  trigger: string;
  action: string;
}

export interface CustomRequest {
  url: string;
  method: "POST" | "GET" | "PUT";
  headers: Record<string, string>;
  payload_template: string;
  /** "********" when one is stored. */
  signing_secret?: string;
}

export interface IntegrationLast {
  at: string;
  status: "ok" | "retrying" | "failed";
  ok: boolean;
  code?: number;
  error?: string;
}

export interface Integration {
  id?: string;
  kind: string;
  name: string;
  enabled: boolean;
  /** The app's settings; secrets show as "********". */
  fields: Record<string, string>;
  custom?: CustomRequest;
  categories: string[];
  rules: IntegrationRule[];
  last?: IntegrationLast;
}

export interface AppField {
  name: string;
  label: string;
  type: "text" | "url" | "secret" | "select" | "path" | "broker";
  required?: boolean;
  secret?: boolean;
  help?: string;
  placeholder?: string;
  default?: string;
  options?: { value: string; label: string }[];
}

export interface AppAction {
  key: string;
  label: string;
  help?: string;
  triggers: string[];
  needs?: string[];
  call: string;
}

export interface IntegrationApp {
  kind: string;
  label: string;
  group: string;
  summary: string;
  docs?: string;
  fields: AppField[];
  actions: AppAction[];
  status_call?: string;
}

export interface IntegrationList {
  integrations: Integration[];
  apps: IntegrationApp[];
  triggers: { key: string; label: string }[];
}

export interface IntegrationRun {
  id: number;
  integration_id: string;
  integration_name: string;
  kind: string;
  trigger: string;
  action: string;
  at: string;
  attempt: number;
  status: "ok" | "retrying" | "failed" | "skipped";
  reason?: string;
  duration_ms: number;
  http_method?: string;
  target?: string;
  signed?: boolean;
  request?: string;
  response_code?: number;
  response_body?: string;
  error?: string;
  job_id?: string;
  job_name?: string;
}

export interface IntegrationRunsPage {
  runs: IntegrationRun[];
  next?: number;
  integrations: { id: string; name: string; kind: string }[];
}

export interface IntegrationTestResult {
  ok: boolean;
  info?: string;
  read: boolean;
  run: IntegrationRun;
}

export const GROUPS = [
  "Media servers",
  "*arr apps",
  "Indexers",
  "Home automation",
  "Custom",
];

export const TRIGGER_LABELS: Record<string, string> = lazyLabels({
  "job.added": "settings.webhooks.event.jobAdded",
  "job.completed": "settings.webhooks.event.jobCompleted",
  "job.failed": "settings.webhooks.event.jobFailed",
  "queue.finished": "settings.webhooks.event.queueFinished",
  "queue.paused": "settings.webhooks.event.queuePaused",
  "queue.resumed": "settings.webhooks.event.queueResumed",
  "disk.low": "settings.webhooks.event.diskLow",
  "server.down": "settings.webhooks.event.serverDown",
  "quota.low": "settings.webhooks.event.quotaLow",
  "update.available": "settings.webhooks.event.updateAvailable",
  test: "settings.thirdParty.trigger.test",
  sync: "settings.prowlarr.trigger.sync",
  connection: "settings.mqtt.trigger.connection",
  command: "settings.mqtt.trigger.command",
});

/** The kind of the MQTT integration (GONZBD-208): one connection, no rules. */
export const MQTT = "mqtt";

/**
 * The kind of the Prowlarr integration (GONZBD-245): one connection, no rules.
 * Its mode is "sync" (keep gonzbd's indexers in step) or "search" (search
 * through Prowlarr).
 */
export const PROWLARR = "prowlarr";

const PROWLARR_LABELS = lazyLabels({
  url: "settings.prowlarr.field.url.label",
  api_key: "settings.prowlarr.field.apiKey.label",
  mode: "settings.prowlarr.field.mode.label",
  sync_every: "settings.prowlarr.field.syncEvery.label",
});

const PROWLARR_HELP = lazyLabels({
  api_key: "settings.prowlarr.field.apiKey.help",
  mode: "settings.prowlarr.field.mode.help",
  sync_every: "settings.prowlarr.field.syncEvery.help",
});

const PROWLARR_OPTIONS = lazyLabels({
  sync: "settings.prowlarr.option.sync",
  search: "settings.prowlarr.option.search",
  "15": "settings.prowlarr.option.every15",
  "30": "settings.prowlarr.option.every30",
  "60": "settings.prowlarr.option.every60",
  "360": "settings.prowlarr.option.every360",
  "1440": "settings.prowlarr.option.every1440",
});

/** The result of a Prowlarr sync, and what is left of the last one (GET /api/v1/integrations/{id}/sync). */
export interface ProwlarrSync {
  mode: "sync" | "search";
  at?: string;
  ok: boolean;
  error?: string;
  last_ok_at?: string;
  added: number;
  updated: number;
  disabled: number;
  unchanged: number;
  skipped_torrent: number;
  skipped_manual: number;
}

const MQTT_LABELS = lazyLabels({
  url: "settings.mqtt.field.url.label",
  username: "settings.mqtt.field.username.label",
  password: "settings.mqtt.field.password.label",
  client_id: "settings.mqtt.field.clientId.label",
  base_topic: "settings.mqtt.field.baseTopic.label",
  discovery: "settings.mqtt.field.discovery.label",
  discovery_prefix: "settings.mqtt.field.discoveryPrefix.label",
  qos: "settings.mqtt.field.qos.label",
  retain: "settings.mqtt.field.retain.label",
  interval: "settings.mqtt.field.interval.label",
  tls_verify: "settings.mqtt.field.tlsVerify.label",
  tls_ca_file: "settings.mqtt.field.tlsCaFile.label",
});

const MQTT_HELP = lazyLabels({
  url: "settings.mqtt.field.url.help",
  password: "settings.mqtt.field.password.help",
  client_id: "settings.mqtt.field.clientId.help",
  base_topic: "settings.mqtt.field.baseTopic.help",
  discovery: "settings.mqtt.field.discovery.help",
  discovery_prefix: "settings.mqtt.field.discoveryPrefix.help",
  retain: "settings.mqtt.field.retain.help",
  interval: "settings.mqtt.field.interval.help",
  tls_verify: "settings.mqtt.field.tlsVerify.help",
  tls_ca_file: "settings.mqtt.field.tlsCaFile.help",
});

const MQTT_OPTIONS = lazyLabels({
  yes: "settings.mqtt.option.yes",
  no: "settings.mqtt.option.no",
  "qos.0": "settings.mqtt.option.qos0",
  "qos.1": "settings.mqtt.option.qos1",
  "qos.2": "settings.mqtt.option.qos2",
  "interval.5": "settings.mqtt.option.interval5",
  "interval.10": "settings.mqtt.option.interval10",
  "interval.30": "settings.mqtt.option.interval30",
  "interval.60": "settings.mqtt.option.interval60",
  verify: "settings.mqtt.option.verify",
  insecure: "settings.mqtt.option.insecure",
});

const MQTT_ACTIONS = lazyLabels({
  connected: "settings.mqtt.action.connected",
  disconnected: "settings.mqtt.action.disconnected",
  pause: "settings.mqtt.action.pause",
  resume: "settings.mqtt.action.resume",
  downloads: "settings.mqtt.action.downloads",
  limit: "settings.mqtt.action.limit",
  limit_percent: "settings.mqtt.action.limitPercent",
});

/** The history's name of what an MQTT run did. */
export const mqttActionLabel = (action: string) =>
  MQTT_ACTIONS[action] ?? action;

/** The field as the form shows it: the MQTT texts come from the catalogue, the others as the server sends them. */
export function localizeField(kind: string, f: AppField): AppField {
  if (kind === PROWLARR)
    return {
      ...f,
      label: PROWLARR_LABELS[f.name] ?? f.label,
      help: PROWLARR_HELP[f.name] ?? f.help,
      options: f.options?.map((o) => ({
        value: o.value,
        label: PROWLARR_OPTIONS[o.value] ?? o.label,
      })),
    };
  if (kind !== MQTT) return f;
  const opt = (v: string) =>
    MQTT_OPTIONS[`${f.name}.${v}`] ?? MQTT_OPTIONS[v] ?? v;
  return {
    ...f,
    label: MQTT_LABELS[f.name] ?? f.label,
    help: MQTT_HELP[f.name] ?? f.help,
    options: f.options?.map((o) => ({ value: o.value, label: opt(o.value) })),
  };
}

export const triggerLabel = (trigger: string) =>
  TRIGGER_LABELS[trigger] ?? trigger;

/** The heading of a group of apps; GROUPS stay the names the server uses. */
const GROUP_LABELS = lazyLabels({
  "Media servers": "settings.thirdParty.group.mediaServers",
  "*arr apps": "settings.thirdParty.group.arr",
  "Home automation": "settings.thirdParty.group.homeAutomation",
  Indexers: "settings.thirdParty.group.indexers",
  Custom: "settings.thirdParty.group.custom",
});
export const groupLabel = (g: string) => GROUP_LABELS[g] ?? g;

/** The app of a kind, or a stand-in for one the server does not list. */
export function appOf(apps: IntegrationApp[], kind: string): IntegrationApp {
  return (
    apps.find((a) => a.kind === kind) ?? {
      kind,
      label: kind,
      group: "Custom",
      summary: "",
      fields: [],
      actions: [],
    }
  );
}

/** "Scan the finished download on job completed, refresh monitored downloads on job failed". */
export function rulesSummary(
  app: IntegrationApp,
  rules: IntegrationRule[],
  fields: Record<string, string> = {},
) {
  if (app.kind === MQTT) return t("settings.mqtt.does");
  if (app.kind === PROWLARR)
    return fields["mode"] === "search"
      ? t("settings.prowlarr.does.search")
      : t("settings.prowlarr.does.sync");
  if (rules.length === 0) return t("settings.thirdParty.noTriggers");
  return rules
    .map((r) => {
      const a = app.actions.find((x) => x.key === r.action)?.label ?? r.action;
      return t("settings.thirdParty.rule", {
        action: a,
        trigger: triggerLabel(r.trigger).toLowerCase(),
      });
    })
    .join("; ");
}

export const blankIntegration = (app: IntegrationApp): Integration => {
  const fields: Record<string, string> = {};
  for (const f of app.fields) if (f.default) fields[f.name] = f.default;
  const first = app.actions[0];
  const base = {
    kind: app.kind,
    name: app.label,
    enabled: true,
    fields,
    categories: [],
    rules: first
      ? [{ trigger: first.triggers[0] ?? "job.completed", action: first.key }]
      : [],
  };
  return app.kind === "custom"
    ? {
        ...base,
        name: "",
        custom: {
          url: "",
          method: "POST",
          headers: {},
          payload_template: "",
        },
      }
    : base;
};

/** The line under an app's name; the MQTT text comes from the catalogue. */
export const appSummary = (a: IntegrationApp) =>
  a.kind === MQTT
    ? t("settings.mqtt.summary")
    : a.kind === PROWLARR
      ? t("settings.prowlarr.summary")
      : a.summary;
