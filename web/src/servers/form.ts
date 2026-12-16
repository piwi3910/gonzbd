import type {
  EndpointMode,
  IpVersion,
  QuotaPeriod,
  Role,
  ServerEndpoint,
  ServerEntry,
} from "../api/types.ts";
import { t } from "../i18n/index.ts";

/** What the API shows in place of a stored password. */
export const MASK = "********";

export const QUOTA_UNITS = [
  { unit: "bytes", factor: 1 },
  { unit: "MiB", factor: 1024 ** 2 },
  { unit: "GiB", factor: 1024 ** 3 },
  { unit: "TiB", factor: 1024 ** 4 },
] as const;
export type QuotaUnit = (typeof QUOTA_UNITS)[number]["unit"];

/** An alternative address of the server being edited; numbers stay strings. */
export interface EndpointValue {
  /** The stored endpoint's id; empty for one added in this session. */
  id: string;
  label: string;
  host: string;
  port: string;
  tls: boolean;
}

/** Most endpoints a server has (the server's own limit). */
export const MAX_ENDPOINTS = 8;

/** Form state: numbers stay strings so a field can be empty while typing. */
export interface FormValues {
  name: string;
  host: string;
  port: string;
  tls: boolean;
  /** The primary endpoint's id and label (its address is host, port and tls above). */
  primaryId: string;
  primaryLabel: string;
  /** The alternative endpoints, in order of preference after the primary. */
  extra: EndpointValue[];
  /** How the endpoints share the connections. */
  endpointMode: EndpointMode;
  /** Let the adaptive tuner reorder the endpoints. */
  endpointTuning: boolean;
  /** The endpoints hold different articles. */
  distinctSpools: boolean;
  username: string;
  /** What the password input shows; MASK until the user types. */
  password: string;
  /** True once the user typed a password in this session. */
  passwordTouched: boolean;
  /** True when the server holds a password for this entry. */
  passwordStored: boolean;
  maxConns: string;
  pipelineDepth: string;
  priority: string;
  role: Role;
  enabled: boolean;
  retentionDays: string;
  /** Never ask this server for articles older than its retention. */
  skipPastRetention: boolean;
  /** What happens while the server is unreachable. */
  whenDown: WhenDown;
  /** The provider group: entries sharing it are not asked for an article one reported missing. */
  providerGroup: string;
  /** The address family used to reach the server. */
  ipVersion: IpVersion;
  /** This server's own SOCKS5 proxy; the password stays masked until retyped. */
  proxy: string;
  /** The shared provider account: "" is its own, NEW_ACCOUNT creates one from the two fields below. */
  accountId: string;
  newAccountName: string;
  newAccountMax: string;
  quotaAmount: string;
  quotaUnit: QuotaUnit;
  quotaPeriod: QuotaPeriod;
  quotaResetDay: string;
  /** Cost: the amount empty means no cost. */
  costAmount: string;
  costCurrency: string;
  costPer: "block" | "month";
}

/** normal: ordinary routing; required: downloads pause; optional: skipped for a back-off. */
export type WhenDown = "normal" | "required" | "optional";

/** The account select's value that asks for a new shared account. */
export const NEW_ACCOUNT = "__new__";

export const emptyValues: FormValues = {
  name: "",
  host: "",
  port: "563",
  tls: true,
  primaryId: "",
  primaryLabel: "",
  extra: [],
  endpointMode: "failover",
  endpointTuning: true,
  distinctSpools: false,
  username: "",
  password: "",
  passwordTouched: false,
  passwordStored: false,
  maxConns: "10",
  pipelineDepth: "8",
  priority: "0",
  role: "primary",
  enabled: true,
  retentionDays: "0",
  skipPastRetention: false,
  whenDown: "normal",
  providerGroup: "",
  ipVersion: "auto",
  proxy: "",
  accountId: "",
  newAccountName: "",
  newAccountMax: "",
  quotaAmount: "",
  quotaUnit: "GiB",
  quotaPeriod: "none",
  quotaResetDay: "0",
  costAmount: "",
  costCurrency: "USD",
  costPer: "block",
};

/** Largest unit that divides the byte count exactly, so editing never rounds. */
export function splitBytes(bytes: number): { amount: string; unit: QuotaUnit } {
  if (bytes <= 0) return { amount: "", unit: "GiB" };
  for (const u of [...QUOTA_UNITS].reverse()) {
    if (bytes % u.factor === 0)
      return { amount: String(bytes / u.factor), unit: u.unit };
  }
  return { amount: String(bytes), unit: "bytes" };
}

export function toBytes(amount: string, unit: QuotaUnit): number {
  const factor = QUOTA_UNITS.find((u) => u.unit === unit)?.factor ?? 1;
  return Math.round(Number(amount || "0") * factor);
}

export function valuesFrom(s: ServerEntry): FormValues {
  const q = splitBytes(s.quota_bytes);
  const eps = s.endpoints ?? [];
  const first = eps[0];
  return {
    name: s.name,
    host: first?.host ?? s.host,
    port: String(first?.port ?? s.port),
    tls: first?.tls ?? s.tls,
    primaryId: first?.id ?? "",
    primaryLabel: first?.label ?? "",
    extra: eps.slice(1).map((e) => ({
      id: e.id ?? "",
      label: e.label ?? "",
      host: e.host,
      port: String(e.port),
      tls: e.tls,
    })),
    endpointMode: s.endpoint_mode ?? "failover",
    endpointTuning: s.endpoint_tuning ?? true,
    distinctSpools: s.endpoint_distinct_spools ?? false,
    username: s.username,
    password: s.password,
    passwordTouched: false,
    passwordStored: s.password !== "",
    maxConns: String(s.max_conns),
    pipelineDepth: String(s.pipeline_depth),
    priority: String(s.priority),
    role: s.role,
    enabled: s.enabled,
    retentionDays: String(s.retention_days),
    skipPastRetention: s.skip_past_retention ?? false,
    whenDown: s.required ? "required" : s.optional ? "optional" : "normal",
    providerGroup: s.provider_group ?? "",
    ipVersion: s.ip_version ?? "auto",
    proxy: s.proxy ?? "",
    accountId: s.account_id ?? "",
    newAccountName: "",
    newAccountMax: "",
    quotaAmount: q.amount,
    quotaUnit: q.unit,
    quotaPeriod: s.quota_period,
    quotaResetDay: String(s.quota_reset_day),
    costAmount: s.cost ? String(s.cost.amount) : "",
    costCurrency: s.cost?.currency ?? "USD",
    costPer: s.cost?.per ?? (s.quota_period === "block" ? "block" : "month"),
  };
}

/**
 * Typing into the masked field must replace the mask, not append to it. An
 * untouched field holds MASK; a change that still contains it was typed at the
 * mask's edge, one that deleted part of it clears the field.
 */
export function nextPasswordInput(
  current: FormValues,
  raw: string,
): Pick<FormValues, "password" | "passwordTouched"> {
  if (current.passwordTouched || !current.passwordStored)
    return { password: raw, passwordTouched: raw !== "" };
  if (raw.includes(MASK))
    return { password: raw.replace(MASK, ""), passwordTouched: raw !== MASK };
  if (/^\*+$/.test(raw) && raw.length < MASK.length)
    return { password: "", passwordTouched: true };
  return { password: raw, passwordTouched: true };
}

/**
 * The password to send: what the user typed, or "" which makes the API keep
 * the stored one (it cannot be read back, and the mask is never sent).
 */
export function passwordToSend(v: FormValues): string {
  return v.passwordTouched ? v.password : "";
}

const intOf = (s: string): number | null =>
  /^-?\d+$/.test(s.trim()) ? Number(s.trim()) : null;

export type FieldErrors = Partial<Record<string, string>>;

/**
 * Mirrors Server.normalize in internal/servers/model.go, keyed by the API's
 * field names, so a rule failing here is the one the server would reject.
 */
export function validate(v: FormValues): FieldErrors {
  const e: FieldErrors = {};
  if (v.host.trim() === "") e.host = t("servers.form.error.host");
  const port = intOf(v.port);
  if (port === null || port < 1 || port > 65535)
    e.port = t("servers.form.error.port");
  if (v.primaryLabel.trim().length > 32)
    e.label = t("servers.form.error.endpointLabel");
  const seen = new Set<string>([addressKey(v.host, v.port)]);
  v.extra.forEach((x, i) => {
    const at = `endpoints[${i + 1}]`;
    const xp = intOf(x.port);
    if (x.host.trim() === "") e[`${at}.host`] = t("servers.form.error.host");
    else if (xp === null || xp < 1 || xp > 65535)
      e[`${at}.port`] = t("servers.form.error.port");
    else if (seen.has(addressKey(x.host, x.port)))
      e[`${at}.host`] = t("servers.form.error.endpointTwice");
    seen.add(addressKey(x.host, x.port));
    if (x.label.trim().length > 32)
      e[`${at}.label`] = t("servers.form.error.endpointLabel");
  });
  const conns = intOf(v.maxConns);
  if (conns === null || conns < 1)
    e.max_conns = t("servers.form.error.maxConns");
  const depth = v.pipelineDepth.trim() === "" ? 0 : intOf(v.pipelineDepth);
  if (depth === null || depth < 0)
    e.pipeline_depth = t("servers.form.error.pipelineDepth");
  if (intOf(v.priority) === null) e.priority = t("servers.form.error.priority");
  const ret = intOf(v.retentionDays || "0");
  if (ret === null || ret < 0)
    e.retention_days = t("servers.form.error.retention");

  if (v.providerGroup.trim().length > 64)
    e.provider_group = t("servers.form.error.providerGroup");
  const proxy = v.proxy.trim();
  if (proxy !== "") {
    try {
      const u = new URL(proxy);
      if (!/^socks5h?:$/.test(u.protocol) || u.hostname === "")
        throw new Error("scheme");
    } catch {
      e.proxy = t("servers.form.error.proxy");
    }
  }

  if (v.accountId === NEW_ACCOUNT) {
    if (v.newAccountName.trim() === "")
      e.account_name = t("servers.form.error.accountName");
    const max = intOf(v.newAccountMax);
    if (max === null || max < 1)
      e.account_max = t("servers.form.error.accountMax");
  }

  if (v.costAmount.trim() !== "") {
    const cost = Number(v.costAmount);
    if (!Number.isFinite(cost) || cost < 0)
      e.cost = t("servers.form.error.costNegative");
    else if (!/^[A-Za-z]{3}$/.test(v.costCurrency.trim()))
      e.cost = t("servers.form.error.currency");
  }

  const amount = v.quotaAmount.trim() === "" ? 0 : Number(v.quotaAmount);
  if (!Number.isFinite(amount) || amount < 0)
    e.quota_bytes = t("servers.form.error.quotaNegative");
  else if (v.quotaPeriod === "none" && amount !== 0)
    e.quota_period = t("servers.form.error.quotaPeriod");
  const day = intOf(v.quotaResetDay || "0");
  if (v.quotaPeriod === "weekly" && (day === null || day < 0 || day > 6))
    e.quota_reset_day = t("servers.form.error.weekday");
  if (v.quotaPeriod === "monthly" && (day === null || day < 1 || day > 28))
    e.quota_reset_day = t("servers.form.error.monthDay");
  return e;
}

const addressKey = (host: string, port: string) =>
  `${host.trim().toLowerCase()}:${port.trim()}`;

/** The endpoints to send: the primary first, then the alternatives in order. */
export function endpointsOf(v: FormValues): ServerEndpoint[] {
  const one = (
    id: string,
    label: string,
    host: string,
    port: string,
    tls: boolean,
  ): ServerEndpoint => ({
    ...(id ? { id } : {}),
    host: host.trim(),
    port: Number(port),
    tls,
    label: label.trim(),
  });
  return [
    one(v.primaryId, v.primaryLabel, v.host, v.port, v.tls),
    ...v.extra.map((x) => one(x.id, x.label, x.host, x.port, x.tls)),
  ];
}

/** The request body. quota reset day is 0 unless the period uses it. */
export function toRequest(v: FormValues): ServerEntry {
  const usesDay = v.quotaPeriod === "weekly" || v.quotaPeriod === "monthly";
  return {
    name: v.name.trim(),
    host: v.host.trim(),
    port: Number(v.port),
    tls: v.tls,
    endpoints: endpointsOf(v),
    endpoint_mode: v.endpointMode,
    endpoint_tuning: v.endpointTuning,
    endpoint_distinct_spools: v.distinctSpools,
    username: v.username,
    password: passwordToSend(v),
    max_conns: Number(v.maxConns),
    pipeline_depth: v.pipelineDepth.trim() === "" ? 0 : Number(v.pipelineDepth),
    priority: Number(v.priority),
    role: v.role,
    enabled: v.enabled,
    retention_days: Number(v.retentionDays || "0"),
    skip_past_retention: v.skipPastRetention,
    required: v.whenDown === "required",
    optional: v.whenDown === "optional",
    provider_group: v.providerGroup.trim(),
    ip_version: v.ipVersion,
    proxy: v.proxy.trim(),
    account_id: v.accountId === NEW_ACCOUNT ? "" : v.accountId,
    account: "",
    account_max_conns: 0,
    quota_bytes:
      v.quotaPeriod === "none" ? 0 : toBytes(v.quotaAmount, v.quotaUnit),
    quota_period: v.quotaPeriod,
    quota_reset_day: usesDay ? Number(v.quotaResetDay || "0") : 0,
    cost:
      v.costAmount.trim() === ""
        ? null
        : {
            amount: Number(v.costAmount),
            currency: v.costCurrency.trim().toUpperCase(),
            per: v.costPer,
          },
  };
}

/**
 * The DOM id suffix of an endpoint input named by the API, "endpoints[2].host"
 * becoming "ep2-host" (endpoint 0, the primary, has the form's own fields).
 */
export function endpointFieldId(field: string): string | undefined {
  const m = /^endpoints\[(\d+)\]\.(host|port|label)$/.exec(field);
  if (!m) return undefined;
  return m[1] === "0"
    ? m[2] === "label"
      ? "label"
      : m[2]
    : `ep${m[1]}-${m[2]}`;
}

/** Form field (as named by the API) to the DOM id suffix of its input. */
export const FIELD_IDS: Record<string, string> = {
  label: "label",
  endpoints: "ep1-host",
  name: "name",
  host: "host",
  port: "port",
  username: "username",
  password: "password",
  max_conns: "max_conns",
  pipeline_depth: "pipeline_depth",
  priority: "priority",
  role: "role",
  retention_days: "retention_days",
  optional: "when_down",
  provider_group: "provider_group",
  ip_version: "ip_version",
  proxy: "proxy",
  account_id: "account",
  account_name: "account_name",
  account_max: "account_max",
  cost: "cost_amount",
  quota_bytes: "quota_amount",
  quota_period: "quota_period",
  quota_reset_day: "quota_reset_day",
};
