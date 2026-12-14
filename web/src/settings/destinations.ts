import { t } from "../i18n/index.ts";
import { formatBytes } from "../format.ts";
import type { BackupKind } from "./backup.ts";

/** What a stored credential reads as in a response, and what is sent back to keep it. */
export const MASKED = "********";

export type DestKind = "folder" | "sftp" | "ftp" | "smb" | "s3" | "webdav";

const kindDef = (
  kind: DestKind,
): { kind: DestKind; readonly label: string; readonly hint: string } => ({
  kind,
  get label() {
    return t(`settings.destinations.kind.${kind}`);
  },
  get hint() {
    return t(`settings.destinations.kind.${kind}.hint`);
  },
});

// i18n: settings.destinations.kind.*
// i18n: settings.destinations.kind.*.hint
/** The kinds of destination; label and hint are read when drawn, in the language in force. */
export const DEST_KINDS: {
  kind: DestKind;
  readonly label: string;
  readonly hint: string;
}[] = [
  kindDef("folder"),
  kindDef("sftp"),
  kindDef("ftp"),
  kindDef("smb"),
  kindDef("s3"),
  kindDef("webdav"),
];

export const kindLabel = (k: string) =>
  DEST_KINDS.find((d) => d.kind === k)?.label ?? k;

export interface DestConfig {
  path?: string;
  host?: string;
  port?: number;
  username?: string;
  host_key?: string;
  tls?: "none" | "explicit" | "implicit";
  cert_pin?: string;
  skip_verify?: boolean;
  share?: string;
  domain?: string;
  endpoint?: string;
  region?: string;
  bucket?: string;
  path_style?: boolean;
  access_key?: string;
  url?: string;
}

export interface DestSecrets {
  password: string;
  private_key: string;
  key_passphrase: string;
  secret_key: string;
}

export interface DestLast {
  status?: "ok" | "failed";
  at?: string;
  file?: string;
  bytes?: number;
  millis?: number;
  error?: string;
}

export interface Destination {
  id: string;
  name: string;
  kind: DestKind;
  enabled: boolean;
  before_upgrade: boolean;
  keep_count: number;
  keep_days: number;
  config: DestConfig;
  secrets: DestSecrets;
  location: string;
  created_at: string;
  uses_proxy?: boolean;
  last: DestLast;
}

export interface DestList {
  destinations: Destination[];
  kinds: DestKind[];
}

export interface TestStep {
  name: "connect" | "write" | "read" | "delete";
  ok: boolean;
  error?: string;
}

export interface TestResult {
  ok: boolean;
  steps: TestStep[];
  host_key?: string;
  certificate?: string;
  host_key_matches_pin?: boolean;
}

export interface RemoteBackup {
  name: string;
  kind: BackupKind;
  size: number;
  created_at: string;
  local: boolean;
}

/** The editor's state: every field as typed, numbers as text. */
export interface DestForm {
  id: string;
  name: string;
  kind: DestKind;
  enabled: boolean;
  before_upgrade: boolean;
  keep_count: string;
  keep_days: string;
  config: DestConfig;
  /** SFTP: password or key. */
  auth: "password" | "key";
  secrets: DestSecrets;
}

const noSecrets: DestSecrets = {
  password: "",
  private_key: "",
  key_passphrase: "",
  secret_key: "",
};

export function emptyForm(kind: DestKind = "sftp"): DestForm {
  return {
    id: "",
    name: "",
    kind,
    enabled: true,
    before_upgrade: false,
    keep_count: "",
    keep_days: "",
    config:
      kind === "ftp"
        ? { tls: "explicit" }
        : kind === "s3"
          ? { path_style: true }
          : {},
    auth: "password",
    secrets: { ...noSecrets },
  };
}

export function formOf(d: Destination): DestForm {
  return {
    id: d.id,
    name: d.name,
    kind: d.kind,
    enabled: d.enabled,
    before_upgrade: d.before_upgrade,
    keep_count: d.keep_count ? String(d.keep_count) : "",
    keep_days: d.keep_days ? String(d.keep_days) : "",
    config: { ...d.config },
    auth: d.secrets.private_key ? "key" : "password",
    secrets: { ...d.secrets },
  };
}

const num = (s: string) => (s.trim() === "" ? 0 : Number(s.trim()));

/** The request body for the create, update and test routes. */
export function bodyOf(f: DestForm) {
  const config: DestConfig = { ...f.config };
  let secrets: DestSecrets;
  if (f.kind === "sftp")
    // Only the credential in use is sent: the other is cleared.
    secrets =
      f.auth === "key"
        ? { ...f.secrets, password: "" }
        : { ...f.secrets, private_key: "", key_passphrase: "" };
  else if (f.kind === "s3")
    secrets = { ...noSecrets, secret_key: f.secrets.secret_key };
  else secrets = { ...noSecrets, password: f.secrets.password };
  return {
    ...(f.id ? { id: f.id } : {}),
    name: f.name.trim(),
    kind: f.kind,
    enabled: f.enabled,
    before_upgrade: f.before_upgrade,
    keep_count: num(f.keep_count),
    keep_days: num(f.keep_days),
    config,
    secrets,
  };
}

/** Checks what can be checked before sending; the server checks the rest. */
export function validate(f: DestForm): Record<string, string> {
  const e: Record<string, string> = {};
  const c = f.config;
  const has = (v?: string) => !!v && v.trim() !== "";
  if (!has(f.name)) e.name = t("settings.destinations.err.name");
  for (const [k, v] of [
    ["keep_count", f.keep_count],
    ["keep_days", f.keep_days],
  ] as const)
    if (v.trim() !== "" && !/^\d+$/.test(v.trim()))
      e[k] = t("settings.destinations.err.number");
  if (f.kind === "folder") {
    if (!has(c.path) || !c.path!.trim().startsWith("/"))
      e.path = t("settings.destinations.err.path");
    return e;
  }
  if (f.kind === "s3") {
    if (!has(c.bucket)) e.bucket = t("settings.destinations.err.bucket");
    if (!has(c.access_key))
      e.access_key = t("settings.destinations.err.accessKey");
    if (!f.secrets.secret_key)
      e.secret_key = t("settings.destinations.err.secretKey");
    return e;
  }
  if (f.kind === "webdav") {
    if (!/^https?:\/\/[^/\s]+/i.test((c.url ?? "").trim()))
      e.url = t("settings.destinations.err.url");
    return e;
  }
  if (!has(c.host)) e.host = t("settings.destinations.err.host");
  if (c.port !== undefined && (c.port < 0 || c.port > 65535))
    e.port = t("settings.destinations.err.port");
  if (f.kind === "smb" && !has(c.share))
    e.share = t("settings.destinations.err.share");
  if ((f.kind === "sftp" || f.kind === "smb") && !has(c.username))
    e.username = t("settings.destinations.err.username");
  if (f.kind === "sftp") {
    if (f.auth === "password" && !f.secrets.password)
      e.password = t("settings.destinations.err.password");
    if (f.auth === "key" && !f.secrets.private_key)
      e.private_key = t("settings.destinations.err.privateKey");
  }
  return e;
}

/** "Retention" as one line for the list. */
export function retentionText(
  d: Pick<Destination, "keep_count" | "keep_days">,
) {
  const count = String(d.keep_count);
  const days = String(d.keep_days);
  if (d.keep_count && d.keep_days)
    return t("settings.destinations.keepsBoth", { count, days });
  if (d.keep_count) return t("settings.destinations.keepsCount", { count });
  if (d.keep_days) return t("settings.destinations.keepsDays", { days });
  return t("settings.destinations.keepsAll");
}

/** The last upload as a badge tone and text. */
export function lastText(l: DestLast): { tone: string; text: string } {
  if (!l.status)
    return { tone: "neutral", text: t("settings.destinations.notUploaded") };
  if (l.status === "ok")
    return { tone: "good", text: t("settings.destinations.uploaded") };
  return { tone: "bad", text: t("settings.destinations.failed") };
}

export const sizeOf = (n: number | undefined) => formatBytes(n ?? 0);
