import { formatClock } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { SourcesTab } from "../router.ts";
import type { ProtocolKind } from "../v2/index.ts";

/** A cause as a code and its parameters (GET /api/v1/sources); never a sentence. */
export interface SourceCode {
  code: string;
  params?: Record<string, unknown>;
  at?: string;
}

export interface SourceQuota {
  unit: "bytes" | "slots";
  used: number;
  limit: number;
  resets_at?: string;
}

/** One entry of GET /api/v1/sources. */
export interface SourceItem {
  id: string;
  kind: ProtocolKind;
  name: string;
  enabled: boolean;
  state: "healthy" | "slow" | "down" | "idle" | "disabled";
  state_reason: SourceCode | null;
  role?: "primary" | "fallback";
  speed_bps: number;
  connections: number | null;
  quota: SourceQuota | null;
  expires_at?: string;
  last_error: SourceCode | null;
}

export interface SourcesResponse {
  sources: SourceItem[];
  summary: {
    total: number;
    healthy: number;
    slow: number;
    down: number;
    idle: number;
    disabled: number;
  };
}

/** The source type and its key: `server:3`, `site:example.org:8080`, `torrent:network`. */
export function splitId(id: string): { type: string; key: string } {
  const i = id.indexOf(":");
  return i < 0
    ? { type: id, key: "" }
    : { type: id.slice(0, i), key: id.slice(i + 1) };
}

/** The tab (the old address) that stands for a protocol, and back. */
export const KIND_TAB: Record<ProtocolKind, SourcesTab> = {
  nzb: "usenet",
  torrent: "bittorrent",
  debrid: "debrid",
  remote: "remote-sources",
  http: "web-sites",
};
export const TAB_KIND: Record<SourcesTab, ProtocolKind> = {
  usenet: "nzb",
  bittorrent: "torrent",
  debrid: "debrid",
  "remote-sources": "remote",
  "web-sites": "http",
};

/** What the list calls a source: the name, or what the kind is when it has none. */
export const sourceName = (s: SourceItem): string =>
  s.name || (s.kind === "torrent" ? t("sources.torrentNetwork") : s.id);

/** Only a Usenet server has a switch (PATCH /api/v1/sources/{id}). */
export const hasSwitch = (s: SourceItem) => s.kind === "nzb";
/** A server, an account and a remote source have a name of their own. */
export const canRename = (s: SourceItem) =>
  s.kind === "nzb" || s.kind === "debrid" || s.kind === "remote";

const num = (v: unknown): number => (typeof v === "number" ? v : 0);
const when = (v: unknown): string =>
  typeof v === "string" && v ? formatClock(v) : "—";

const KIND_NAME: Record<string, () => string> = {
  nzb: () => t("app.route.usenet"),
  torrent: () => t("app.route.bittorrent"),
  debrid: () => t("app.route.debrid"),
  remote: () => t("app.route.remoteSources"),
  http: () => t("app.route.webSites"),
};

/** Why a source is in its state, worded here from a code and its parameters. */
export function reasonText(r: SourceCode | null): string {
  if (!r) return "";
  const p = r.params ?? {};
  switch (r.code) {
    case "switched_off":
      return t("sources.reason.switched_off");
    case "unavailable":
      return t("sources.reason.unavailable");
    case "server_down":
      return t("sources.reason.server_down", {
        failures: num(p.failures),
        time: when(p.retry_at),
      });
    case "erroring":
      return t("sources.reason.erroring", { n: num(p.errors_hour) });
    case "high_latency":
      return t("sources.reason.high_latency", {
        ms: Math.round(num(p.p95_ms)),
      });
    case "protocol_disabled":
      return t("sources.reason.protocol_disabled", {
        protocol: KIND_NAME[String(p.protocol)]?.() ?? String(p.protocol ?? ""),
      });
    case "token_refused":
      return t("sources.reason.token_refused");
    case "premium_expired":
      return t("sources.reason.premium_expired");
    case "service_down":
      return t("sources.reason.service_down", { time: when(p.retry_at) });
    case "rate_limited":
      return t("sources.reason.rate_limited", { time: when(p.retry_at) });
    case "slots_full":
      return t("sources.reason.slots_full", {
        used: num(p.used),
        limit: num(p.limit),
      });
    case "unreachable":
      return t("sources.reason.unreachable");
    case "path_down":
      return t("sources.reason.path_down");
    default:
      return t("sources.reason.other");
  }
}

/** The last failure of a source, worded here from its code. */
export function errorLine(e: SourceCode | null): string {
  if (!e) return "";
  switch (e.code) {
    case "auth_failed":
      return t("sources.error.auth_failed");
    case "timeout":
      return t("sources.error.timeout");
    case "dns_failed":
      return t("sources.error.dns_failed");
    case "connection_refused":
      return t("sources.error.connection_refused");
    case "tls_failed":
      return t("sources.error.tls_failed");
    case "connection_lost":
      return t("sources.error.connection_lost");
    case "rate_limited":
      return t("sources.error.rate_limited");
    case "path_down":
      return t("sources.error.path_down");
    default:
      return t("sources.error.failed");
  }
}
