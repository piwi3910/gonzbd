import type { QuotaPeriod, Role, ServerEntry } from "../api/types.ts";

/** What the API shows in place of a stored password. */
export const MASK = "********";

export const QUOTA_UNITS = [
  { unit: "bytes", factor: 1 },
  { unit: "MiB", factor: 1024 ** 2 },
  { unit: "GiB", factor: 1024 ** 3 },
  { unit: "TiB", factor: 1024 ** 4 },
] as const;
export type QuotaUnit = (typeof QUOTA_UNITS)[number]["unit"];

/** Form state: numbers stay strings so a field can be empty while typing. */
export interface FormValues {
  name: string;
  host: string;
  port: string;
  tls: boolean;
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
  account: string;
  accountMaxConns: string;
  quotaAmount: string;
  quotaUnit: QuotaUnit;
  quotaPeriod: QuotaPeriod;
  quotaResetDay: string;
}

export const emptyValues: FormValues = {
  name: "",
  host: "",
  port: "563",
  tls: true,
  username: "",
  password: "",
  passwordTouched: false,
  passwordStored: false,
  maxConns: "10",
  pipelineDepth: "1",
  priority: "0",
  role: "primary",
  enabled: true,
  retentionDays: "0",
  account: "",
  accountMaxConns: "0",
  quotaAmount: "",
  quotaUnit: "GiB",
  quotaPeriod: "none",
  quotaResetDay: "0",
};

/** Largest unit that divides the byte count exactly, so editing never rounds. */
export function splitBytes(bytes: number): { amount: string; unit: QuotaUnit } {
  if (bytes <= 0) return { amount: "", unit: "GiB" };
  for (const u of [...QUOTA_UNITS].reverse()) {
    if (bytes % u.factor === 0) return { amount: String(bytes / u.factor), unit: u.unit };
  }
  return { amount: String(bytes), unit: "bytes" };
}

export function toBytes(amount: string, unit: QuotaUnit): number {
  const factor = QUOTA_UNITS.find((u) => u.unit === unit)?.factor ?? 1;
  return Math.round(Number(amount || "0") * factor);
}

export function valuesFrom(s: ServerEntry): FormValues {
  const q = splitBytes(s.quota_bytes);
  return {
    name: s.name,
    host: s.host,
    port: String(s.port),
    tls: s.tls,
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
    account: s.account,
    accountMaxConns: String(s.account_max_conns),
    quotaAmount: q.amount,
    quotaUnit: q.unit,
    quotaPeriod: s.quota_period,
    quotaResetDay: String(s.quota_reset_day),
  };
}

/**
 * Typing into the masked field must replace the mask, not append to it. An
 * untouched field holds MASK; a change that still contains it was typed at the
 * mask's edge, one that deleted part of it clears the field.
 */
export function nextPasswordInput(current: FormValues, raw: string): Pick<FormValues, "password" | "passwordTouched"> {
  if (current.passwordTouched || !current.passwordStored) return { password: raw, passwordTouched: raw !== "" };
  if (raw.includes(MASK)) return { password: raw.replace(MASK, ""), passwordTouched: raw !== MASK };
  if (/^\*+$/.test(raw) && raw.length < MASK.length) return { password: "", passwordTouched: true };
  return { password: raw, passwordTouched: true };
}

/**
 * The password to send: what the user typed, or "" which makes the API keep
 * the stored one (it cannot be read back, and the mask is never sent).
 */
export function passwordToSend(v: FormValues): string {
  return v.passwordTouched ? v.password : "";
}

const intOf = (s: string): number | null => (/^-?\d+$/.test(s.trim()) ? Number(s.trim()) : null);

export type FieldErrors = Partial<Record<string, string>>;

/**
 * Mirrors Server.normalize in internal/servers/model.go, keyed by the API's
 * field names, so a rule failing here is the one the server would reject.
 */
export function validate(v: FormValues): FieldErrors {
  const e: FieldErrors = {};
  if (v.host.trim() === "") e.host = "The host name is required";
  const port = intOf(v.port);
  if (port === null || port < 1 || port > 65535) e.port = "The port must be between 1 and 65535";
  const conns = intOf(v.maxConns);
  if (conns === null || conns < 1) e.max_conns = "At least one connection is required";
  const depth = v.pipelineDepth.trim() === "" ? 0 : intOf(v.pipelineDepth);
  if (depth === null || depth < 0) e.pipeline_depth = "The pipeline depth must be at least 1";
  if (intOf(v.priority) === null) e.priority = "The priority must be a whole number";
  const ret = intOf(v.retentionDays || "0");
  if (ret === null || ret < 0) e.retention_days = "Retention cannot be negative";

  const accMax = intOf(v.accountMaxConns || "0");
  if (accMax === null) e.account_max_conns = "Enter a whole number";
  else if (v.account.trim() === "" && accMax !== 0)
    e.account_max_conns = "Set an account name to share a connection limit";
  else if (v.account.trim() !== "" && accMax < 1)
    e.account_max_conns = "An account needs a shared connection limit of at least 1";

  const amount = v.quotaAmount.trim() === "" ? 0 : Number(v.quotaAmount);
  if (!Number.isFinite(amount) || amount < 0) e.quota_bytes = "The quota cannot be negative";
  else if (v.quotaPeriod === "none" && amount !== 0)
    e.quota_period = "Choose daily, weekly or monthly for a quota";
  const day = intOf(v.quotaResetDay || "0");
  if (v.quotaPeriod === "weekly" && (day === null || day < 0 || day > 6))
    e.quota_reset_day = "The weekday must be Sunday to Saturday";
  if (v.quotaPeriod === "monthly" && (day === null || day < 1 || day > 28))
    e.quota_reset_day = "The day of month must be between 1 and 28";
  return e;
}

/** The request body. quota reset day is 0 unless the period uses it. */
export function toRequest(v: FormValues): ServerEntry {
  const usesDay = v.quotaPeriod === "weekly" || v.quotaPeriod === "monthly";
  return {
    name: v.name.trim(),
    host: v.host.trim(),
    port: Number(v.port),
    tls: v.tls,
    username: v.username,
    password: passwordToSend(v),
    max_conns: Number(v.maxConns),
    pipeline_depth: v.pipelineDepth.trim() === "" ? 1 : Number(v.pipelineDepth),
    priority: Number(v.priority),
    role: v.role,
    enabled: v.enabled,
    retention_days: Number(v.retentionDays || "0"),
    account: v.account.trim(),
    account_max_conns: v.account.trim() === "" ? 0 : Number(v.accountMaxConns || "0"),
    quota_bytes: v.quotaPeriod === "none" ? 0 : toBytes(v.quotaAmount, v.quotaUnit),
    quota_period: v.quotaPeriod,
    quota_reset_day: usesDay ? Number(v.quotaResetDay || "0") : 0,
  };
}

/** Form field (as named by the API) to the DOM id suffix of its input. */
export const FIELD_IDS: Record<string, string> = {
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
  account: "account",
  account_max_conns: "account_max_conns",
  quota_bytes: "quota_amount",
  quota_period: "quota_period",
  quota_reset_day: "quota_reset_day",
};
