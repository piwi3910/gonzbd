// Types of the General, Network and proxy and About panes (GONZBD-154).

export interface GeneralSettings {
  instance_name: string;
  time_zone: string;
  base_url: string;
  base_url_running: string;
  base_url_provisioned: boolean;
  restart_required: boolean;
}

export interface NetworkSettings {
  trusted_proxies: string[];
  public_url: string;
  outbound_proxy: string;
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
