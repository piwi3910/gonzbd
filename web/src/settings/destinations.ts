import { formatBytes } from "../format.ts";
import type { BackupKind } from "./backup.ts";

/** What a stored credential reads as in a response, and what is sent back to keep it. */
export const MASKED = "********";

export type DestKind = "folder" | "sftp" | "ftp" | "smb" | "s3" | "webdav";

export const DEST_KINDS: {
  kind: DestKind;
  label: string;
  hint: string;
}[] = [
  {
    kind: "folder",
    label: "Folder or mount",
    hint: "A folder gonzbd can write to: a local disk, or an NFS or SMB share mounted into the container",
  },
  { kind: "sftp", label: "SFTP", hint: "SSH file transfer, host key pinned" },
  { kind: "ftp", label: "FTP / FTPS", hint: "Plain FTP, or FTP over TLS" },
  { kind: "smb", label: "SMB", hint: "A Windows or Samba share, SMB 2 and 3" },
  {
    kind: "s3",
    label: "S3 storage",
    hint: "AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 and other S3-compatible stores",
  },
  {
    kind: "webdav",
    label: "WebDAV",
    hint: "A WebDAV collection over http or https",
  },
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
  if (!has(f.name)) e.name = "Give the destination a name.";
  for (const [k, v] of [
    ["keep_count", f.keep_count],
    ["keep_days", f.keep_days],
  ] as const)
    if (v.trim() !== "" && !/^\d+$/.test(v.trim()))
      e[k] = "Enter a whole number, or leave empty for no limit.";
  if (f.kind === "folder") {
    if (!has(c.path) || !c.path!.trim().startsWith("/"))
      e.path = "Use an absolute path, one that starts with /.";
    return e;
  }
  if (f.kind === "s3") {
    if (!has(c.bucket)) e.bucket = "Enter the bucket name.";
    if (!has(c.access_key)) e.access_key = "Enter the access key.";
    if (!f.secrets.secret_key) e.secret_key = "Enter the secret key.";
    return e;
  }
  if (f.kind === "webdav") {
    if (!/^https?:\/\/[^/\s]+/i.test((c.url ?? "").trim()))
      e.url = "Enter the address, for example https://dav.example.com/backups.";
    return e;
  }
  if (!has(c.host)) e.host = "Enter the server's host name or address.";
  if (c.port !== undefined && (c.port < 0 || c.port > 65535))
    e.port = "The port is between 1 and 65535.";
  if (f.kind === "smb" && !has(c.share)) e.share = "Enter the share name.";
  if ((f.kind === "sftp" || f.kind === "smb") && !has(c.username))
    e.username = "Enter the user name.";
  if (f.kind === "sftp") {
    if (f.auth === "password" && !f.secrets.password)
      e.password = "Enter the password, or use a private key.";
    if (f.auth === "key" && !f.secrets.private_key)
      e.private_key = "Paste the private key.";
  }
  return e;
}

/** "Retention" as one line for the list. */
export function retentionText(
  d: Pick<Destination, "keep_count" | "keep_days">,
) {
  const parts: string[] = [];
  if (d.keep_count) parts.push(`newest ${d.keep_count}`);
  if (d.keep_days) parts.push(`newer than ${d.keep_days} days`);
  return parts.length ? `Keeps ${parts.join(" or ")}` : "Keeps everything";
}

/** The last upload as a badge tone and text. */
export function lastText(l: DestLast): { tone: string; text: string } {
  if (!l.status) return { tone: "neutral", text: "Not uploaded yet" };
  if (l.status === "ok") return { tone: "good", text: "Uploaded" };
  return { tone: "bad", text: "Failed" };
}

export const sizeOf = (n: number | undefined) => formatBytes(n ?? 0);
