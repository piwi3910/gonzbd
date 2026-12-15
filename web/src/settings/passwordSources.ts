import { t } from "../i18n/index.ts";

// Archive password list sources (GONZBD-235); the shapes of
// /api/v1/settings/postprocess/password-sources. No answer holds a password.

export const PASSWORD_SOURCES = "/api/v1/settings/postprocess/password-sources";

/** What the API shows in place of a stored header value; sending it back keeps the value. */
export const MASKED_HEADER = "********";

export type PasswordSourceKind = "url" | "file";
export type PasswordSourceInterval = "hourly" | "6h" | "daily" | "weekly";

export interface PasswordSource {
  id: string;
  name: string;
  kind: PasswordSourceKind;
  /** The address without its query string, which shows as ?REDACTED; empty for a file. */
  url: string;
  path: string;
  header_name: string;
  /** "********" when a header value is stored, else "". */
  header_value: string;
  interval: PasswordSourceInterval;
  enabled: boolean;
  /** How many passwords the last good copy holds. */
  count: number;
  fetched_at?: string;
  attempted_at?: string;
  last_error?: string;
}

export interface PasswordSourcesView {
  sources: PasswordSource[];
  retry_encrypted: boolean;
  config_dir: string;
  max_entries: number;
  max_bytes: number;
}

export interface PasswordSourcesRefresh {
  refreshed: number;
  failed: number;
  added: number;
  retried: number;
  sources: PasswordSource[];
}

export const intervalOptions = (): {
  value: PasswordSourceInterval;
  label: string;
}[] => [
  { value: "hourly", label: t("settings.passwordSources.interval.hourly") },
  { value: "6h", label: t("settings.passwordSources.interval.6h") },
  { value: "daily", label: t("settings.passwordSources.interval.daily") },
  { value: "weekly", label: t("settings.passwordSources.interval.weekly") },
];

export const intervalLabel = (i: PasswordSourceInterval) =>
  intervalOptions().find((o) => o.value === i)?.label ?? i;
