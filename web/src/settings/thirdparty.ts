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
  type: "text" | "url" | "secret" | "select" | "path";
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
  "Home automation",
  "Custom",
];

export const TRIGGER_LABELS: Record<string, string> = {
  "job.added": "Job added",
  "job.completed": "Job completed",
  "job.failed": "Job failed",
  "queue.finished": "Queue finished",
  "queue.paused": "Queue paused",
  "queue.resumed": "Queue resumed",
  "disk.low": "Disk low",
  "server.down": "Server down",
  "quota.low": "Server quota",
  "update.available": "Update available",
  test: "Test",
};

export const triggerLabel = (t: string) => TRIGGER_LABELS[t] ?? t;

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
export function rulesSummary(app: IntegrationApp, rules: IntegrationRule[]) {
  if (rules.length === 0) return "No triggers";
  return rules
    .map((r) => {
      const a = app.actions.find((x) => x.key === r.action)?.label ?? r.action;
      return `${a} when ${triggerLabel(r.trigger).toLowerCase()}`;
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
