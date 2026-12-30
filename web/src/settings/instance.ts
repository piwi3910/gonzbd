// Types of the General, Network and proxy and About panes (GONZBD-154).
import { locale } from "../format.ts";

export interface GeneralSettings {
  instance_name: string;
  /** The zone in force: the host's while use_host is on. */
  time_zone: string;
  /** The zone chosen by hand; kept while use_host is on. */
  chosen_time_zone?: string;
  use_host?: boolean;
  /** The zone of the host or container (TZ, else /etc/localtime). */
  host_time_zone: string;
  base_url: string;
  base_url_running: string;
  base_url_provisioned: boolean;
  restart_required: boolean;
  /** New downloads from the web app, the extension and the native API start paused unless the request says otherwise. */
  start_paused_default?: boolean;
  allow_unsigned_plugins?: boolean;
  cross_protocol_retry?: {
    enabled: boolean;
    from: string[];
    to: string[];
    max_attempts: number;
    compat_jobs: boolean;
  };
}

export type TlsClass = "indexers" | "webhooks" | "remote";

export interface NetworkSettings {
  trusted_proxies: string[];
  public_url: string;
  outbound_proxy: string;
  /** The SOCKS5 proxy news server connections use unless a server has its own. */
  news_proxy: string;
  dns_servers: string[];
  ipv6: "enabled" | "prefer_ipv4" | "disabled";
  dns_status: { server: string; code?: string; at: string }[];
  /** Whether certificates are verified, per class of outbound calls (GONZBD-345). */
  verify_tls: Record<TlsClass, boolean>;
  /** The classes whose verification is off; empty while everything verifies. */
  unverified_tls: TlsClass[];
  listen: string;
  running: { trusted_proxies: string[]; public_url: string };
  provisioned: ("trusted_proxies" | "public_url")[];
  restart_required: boolean;
}

export interface UpdateStatus {
  enabled: boolean;
  latest?: string;
  url?: string;
  newer: boolean;
  checked_at?: string;
  ok: boolean;
}

export interface About {
  version: string;
  commit: string;
  build_date: string;
  go_version: string;
  os: string;
  arch: string;
  licences: { name: string; licence: string; note?: string }[];
  updates: UpdateStatus;
  /** The bundled IP-to-country database and the credit its CC BY 4.0 licence asks for. */
  geo?: {
    available: boolean;
    source: string;
    source_url: string;
    licence: string;
    built?: string;
  };
}

/** The IANA zones the browser knows, with the current one added when it is not among them. */
export function timeZones(current: string): string[] {
  let all: string[] = [];
  try {
    all = Intl.supportedValuesOf("timeZone");
  } catch {
    all = [];
  }
  if (!all.includes("UTC")) all = ["UTC", ...all];
  return current && !all.includes(current) ? [current, ...all] : all;
}

/** The date and time now in an IANA zone, or "" when the browser does not know the zone. */
export function formatZoneNow(zone: string, now: Date): string {
  try {
    const f = new Intl.DateTimeFormat(locale() === "en" ? "en-GB" : locale(), {
      timeZone: zone,
      weekday: "short",
      day: "numeric",
      month: "short",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
      hour12: false,
      timeZoneName: "short",
    });
    return f.format(now).replace(",", "");
  } catch {
    return "";
  }
}
