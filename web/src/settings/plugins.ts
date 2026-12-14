// Types and helpers of the plugin manager (GONZBD-199).
import { t, type MessageKey } from "../i18n/index.ts";

export type PluginKind = "js" | "wasm" | "remote";

/** What a plugin asks for, or what was approved. */
export interface Requested {
  capabilities: string[];
  hosts: string[];
  hooks: string[];
  ui: string[];
}

export interface InstallRecord {
  source: "file" | "catalogue" | "url";
  source_url?: string;
  version: string;
  sha256?: string;
  signature: "valid" | "unsigned" | "unknown_key";
  key_id?: string;
  signer?: string;
  approved: Requested;
  installed_at?: string;
  updated_at?: string;
}

export interface PluginStats {
  calls: number;
  failures: number;
  total_ms: number;
  max_ms: number;
  memory_high_bytes: number;
  storage_bytes: number;
  kv_bytes: number;
  kv_keys: number;
  file_bytes: number;
}

export interface PluginInfo {
  id: string;
  name: string;
  version: string;
  description?: string;
  kind: PluginKind;
  entry?: string;
  capabilities: string[];
  hooks: string[];
  hosts: string[];
  min_gonzbd?: string;
  limits: { timeout_ms?: number; memory_mb?: number };
  state: "enabled" | "disabled" | "unusable";
  enabled: boolean;
  disabled_reason?: string;
  error?: string;
  failures: number;
  last_error?: string;
  last_call_at?: string;
  key?: { prefix: string; created_at: string; last_used_at?: string };
  ui_slots: string[];
  install?: InstallRecord;
  approval_needed?: Requested;
  stats?: PluginStats;
}

export interface Verification {
  state: "valid" | "unsigned" | "unknown_key";
  key_id?: string;
  signer?: string;
  detail?: string;
}

export interface Staged {
  token: string;
  expires_at: string;
  source: "file" | "catalogue" | "url";
  source_url?: string;
  id: string;
  name: string;
  version: string;
  kind: PluginKind;
  description?: string;
  entry?: string;
  sha256: string;
  size: number;
  requested: Requested;
  newly_requested: Requested;
  signature: Verification;
  needs_unsigned_confirm: boolean;
  update: boolean;
  previous_version?: string;
  was_enabled?: boolean;
}

export interface Credentials {
  api_key: string;
  signing_secret: string;
  key_prefix: string;
}

export interface Installed {
  plugin: PluginInfo;
  credentials?: Credentials;
  enable_error?: string;
}

export interface CatalogueItem {
  id: string;
  name: string;
  description?: string;
  kind?: PluginKind;
  latest: {
    version: string;
    signed: boolean;
    capabilities: string[];
    hosts: string[];
  };
  versions: string[];
  installed_version?: string;
  update_available: boolean;
}

export interface CatalogueView {
  name: string;
  url: string;
  plugins: CatalogueItem[];
}

export interface TrustKey {
  id: string;
  label: string;
  public_key: string;
  first_party: boolean;
  added_at?: string;
}

export interface LogEntry {
  at: string;
  level: string;
  msg: string;
  source: "plugin" | "host";
}

const plain = (k: MessageKey): string => (t as (k: MessageKey) => string)(k);

const CAPS: Record<string, [MessageKey, MessageKey]> = {
  events: [
    "settings.pluginMgr.cap.events",
    "settings.pluginMgr.cap.events.hint",
  ],
  "job.read": [
    "settings.pluginMgr.cap.job.read",
    "settings.pluginMgr.cap.job.read.hint",
  ],
  "job.write": [
    "settings.pluginMgr.cap.job.write",
    "settings.pluginMgr.cap.job.write.hint",
  ],
  http: ["settings.pluginMgr.cap.http", "settings.pluginMgr.cap.http.hint"],
  kv: ["settings.pluginMgr.cap.kv", "settings.pluginMgr.cap.kv.hint"],
  log: ["settings.pluginMgr.cap.log", "settings.pluginMgr.cap.log.hint"],
  files: ["settings.pluginMgr.cap.files", "settings.pluginMgr.cap.files.hint"],
};

/** A capability's name and what it lets the plugin do. */
export function capabilityText(cap: string): { name: string; hint: string } {
  const k = CAPS[cap];
  return k ? { name: plain(k[0]), hint: plain(k[1]) } : { name: cap, hint: "" };
}

const KINDS: Record<string, MessageKey> = {
  js: "settings.pluginMgr.kind.js",
  wasm: "settings.pluginMgr.kind.wasm",
  remote: "settings.pluginMgr.kind.remote",
};

export const kindText = (kind: string): string => {
  const k = KINDS[kind];
  return k ? plain(k) : kind;
};

const SOURCES: Record<string, MessageKey> = {
  manual: "settings.pluginMgr.source.manual",
  file: "settings.pluginMgr.source.file",
  catalogue: "settings.pluginMgr.source.catalogue",
  url: "settings.pluginMgr.source.url",
};

export const sourceName = (source: string): string => {
  const k = SOURCES[source];
  return k ? plain(k) : source;
};

export const sourceText = (p: PluginInfo): string =>
  sourceName(p.install?.source ?? "manual");

/** What an approval is missing: a short line for a message. */
export function describeRequested(r: Requested): string {
  return [...r.capabilities, ...r.hosts, ...r.hooks, ...r.ui].join(", ");
}

export const emptyRequested = (): Requested => ({
  capabilities: [],
  hosts: [],
  hooks: [],
  ui: [],
});

export const isEmpty = (r: Requested | undefined): boolean =>
  !r ||
  r.capabilities.length + r.hosts.length + r.hooks.length + r.ui.length === 0;

/** Whether enabling the plugin needs the admin to approve what it asks for first. */
export function needsApproval(p: PluginInfo): boolean {
  return p.install === undefined || !isEmpty(p.approval_needed);
}

/** What the plugin's manifest asks for, in the shape of an approval. */
export function requestedOf(p: PluginInfo): Requested {
  return {
    capabilities: p.capabilities,
    hosts: p.hosts,
    hooks: p.hooks,
    ui: p.ui_slots ?? [],
  };
}
