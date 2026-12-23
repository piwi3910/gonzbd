import { t } from "../i18n/index.ts";
import type { DestConfig, DestSecrets, TestStep } from "./destinations.ts";

/** The kinds of remote source: FTP (and FTPS through its security setting), SFTP, WebDAV and S3. */
export type RemoteKind = "ftp" | "sftp" | "webdav" | "s3";

// i18n: settings.destinations.kind.*
export const REMOTE_KINDS: RemoteKind[] = ["ftp", "sftp", "webdav", "s3"];

export const remoteKindLabel = (k: string) =>
  t(`settings.destinations.kind.${k as RemoteKind}`);

/** The watched folder of a source, as the API has it. */
export interface RemoteWatch {
  enabled: boolean;
  path: string;
  category: string;
  interval_seconds: number;
  delete_remote: boolean;
  checked_at?: string;
  error?: string;
}

/** A saved remote source; a credential reads as the mask. */
export interface RemoteSource {
  id: string;
  name: string;
  kind: RemoteKind;
  max_parallel: number;
  config: DestConfig;
  secrets: DestSecrets;
  watch: RemoteWatch;
  location: string;
}

/** The answer of GET /api/v1/remote-sources. */
export interface RemoteList {
  sources: RemoteSource[];
  kinds: RemoteKind[];
}

/** The answer of the connection test: one step per stage, with the key or certificate to pin. */
export interface RemoteTestResult {
  ok: boolean;
  steps: (Omit<TestStep, "name"> & { name: "connect" | "list" | "watch" })[];
  host_key?: string;
  certificate?: string;
  host_key_matches_pin?: boolean;
}

/** The editor's state: every field as typed, numbers as text. */
export interface RemoteForm {
  id: string;
  name: string;
  kind: RemoteKind;
  max_parallel: string;
  config: DestConfig;
  /** SFTP: password or key. */
  auth: "password" | "key";
  secrets: DestSecrets;
  watch: Omit<RemoteWatch, "interval_seconds"> & { interval: string };
}

const noSecrets: DestSecrets = {
  password: "",
  private_key: "",
  key_passphrase: "",
  secret_key: "",
};

/** The editor's state for a new source of a kind. */
export function emptyRemoteForm(kind: RemoteKind = "sftp"): RemoteForm {
  return {
    id: "",
    name: "",
    kind,
    max_parallel: "2",
    config:
      kind === "ftp"
        ? { tls: "explicit" }
        : kind === "s3"
          ? { path_style: true }
          : {},
    auth: "password",
    secrets: { ...noSecrets },
    watch: {
      enabled: false,
      path: "",
      category: "",
      interval: "60",
      delete_remote: false,
    },
  };
}

/** The editor's state for a saved source. */
export function remoteFormOf(s: RemoteSource): RemoteForm {
  return {
    id: s.id,
    name: s.name,
    kind: s.kind,
    max_parallel: String(s.max_parallel || 2),
    config: { ...s.config },
    auth: s.secrets.private_key ? "key" : "password",
    secrets: { ...s.secrets },
    watch: {
      enabled: s.watch.enabled,
      path: s.watch.path,
      category: s.watch.category,
      interval: String(s.watch.interval_seconds || 60),
      delete_remote: s.watch.delete_remote,
    },
  };
}

const whole = (s: string) => /^\d+$/.test(s.trim());

/** The request body of the create, update and test routes. */
export function remoteBodyOf(f: RemoteForm) {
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
  const w = f.watch;
  return {
    ...(f.id ? { id: f.id } : {}),
    name: f.name.trim(),
    kind: f.kind,
    max_parallel: Number(f.max_parallel.trim() || "2"),
    config: { ...f.config },
    secrets,
    watch: {
      enabled: w.enabled,
      path: w.path.trim(),
      category: w.category.trim(),
      interval_seconds: Number(w.interval.trim() || "60"),
      delete_remote: w.enabled && w.delete_remote,
    },
  };
}

/** Checks what can be checked before sending; the server checks the rest. */
export function validateRemote(f: RemoteForm): Record<string, string> {
  const e: Record<string, string> = {};
  const c = f.config;
  const has = (v?: string) => !!v && v.trim() !== "";
  if (!has(f.name)) e.name = t("settings.remoteSources.err.name");
  if (!whole(f.max_parallel) || +f.max_parallel < 1 || +f.max_parallel > 8)
    e.max_parallel = t("settings.remoteSources.parallel.error");
  if (
    f.watch.enabled &&
    (!whole(f.watch.interval) ||
      +f.watch.interval < 10 ||
      +f.watch.interval > 86400)
  )
    e.interval = t("settings.remoteSources.watch.interval.error");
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
  if (f.kind === "sftp") {
    if (!has(c.username)) e.username = t("settings.destinations.err.username");
    if (f.auth === "password" && !f.secrets.password)
      e.password = t("settings.destinations.err.password");
    if (f.auth === "key" && !f.secrets.private_key)
      e.private_key = t("settings.destinations.err.privateKey");
  }
  return e;
}
