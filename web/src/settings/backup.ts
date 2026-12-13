import { formatBytes } from "../format.ts";

export type BackupKind =
  "manual" | "nightly" | "before_upgrade" | "before_import" | "before_restore";

/** What an archive holds in the way of secrets. */
export type SecretsState = "none" | "encrypted" | "plain";

export interface BackupItem {
  name: string;
  kind: BackupKind;
  size: number;
  created_at: string;
  app_version: string;
  schema_version: number;
  secrets?: SecretsState;
  /** What encrypted secrets are sealed with. */
  sealing?: "key" | "passphrase";
  /** The backup key a key-sealed backup was made with. */
  key_id?: string;
}

interface Count {
  backup: number;
  now: number;
}

/** POST /api/v1/backups/{name}/restore with dry_run. */
export interface RestorePreview {
  name: string;
  kind: BackupKind;
  created_at: string;
  app_version: string;
  schema_version: number;
  contains_secrets: boolean;
  /** none: nothing to ask; encrypted: see secrets_open; plain: an old archive. */
  secrets?: SecretsState;
  sealing?: "key" | "passphrase";
  key_id?: string;
  /** The restore opens the secrets with what it has (this instance's backup key): nothing is asked. */
  secrets_open?: boolean;
  comparison: {
    servers: Count & { only_now: string[]; only_backup: string[] };
    categories: Count & { changed: number };
    api_keys: Count & { changed: number };
    history: Count;
  };
  pause_seconds_estimate: number;
  warnings: string[];
}

export interface RestoreResult {
  restored: boolean;
  name: string;
  previous_backup: string;
  was_paused: boolean;
  resumed: boolean;
  requeued: number;
  secrets_restored?: boolean;
  secrets_kept?: boolean;
}

/** The shortest passphrase the server accepts for a backup with secrets. */
export const MIN_PASSPHRASE = 8;

export const KIND: Record<BackupKind, { label: string; tone: string }> = {
  manual: { label: "Manual", tone: "neutral" },
  nightly: { label: "Nightly", tone: "good" },
  before_upgrade: { label: "Before upgrade", tone: "info" },
  before_import: { label: "Before import", tone: "info" },
  before_restore: { label: "Before restore", tone: "info" },
};

const clock = (d: Date) =>
  d.toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });

/** "Today 12:00", "Yesterday 12:00" or "10 Dec 09:14". */
export function madeLabel(iso: string, now = new Date()): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "—";
  const day = (x: Date) =>
    new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const diff = Math.round((day(now) - day(d)) / 86_400_000);
  if (diff === 0) return `Today ${clock(d)}`;
  if (diff === 1) return `Yesterday ${clock(d)}`;
  return `${d.getDate()} ${d.toLocaleString("en-GB", { month: "short" })} ${clock(d)}`;
}

export const sizeLabel = (n: number) => formatBytes(n);

const names = (l: string[]) => {
  const shown = l.slice(0, 3).join(", ");
  return l.length > 3 ? `${shown} and ${l.length - 3} more` : shown;
};

/** The rows of the restore dialog's comparison. */
export function comparisonRows(p: RestorePreview) {
  const c = p.comparison;
  const servers = [`${c.servers.backup} in backup · ${c.servers.now} now`];
  if (c.servers.only_now.length > 0)
    servers.push(`${names(c.servers.only_now)} would be removed`);
  if (c.servers.only_backup.length > 0)
    servers.push(`${names(c.servers.only_backup)} would come back`);
  const keys = `${c.api_keys.backup} in backup · ${c.api_keys.now} now${
    c.api_keys.changed > 0 ? `: ${c.api_keys.changed} would change` : ""
  }`;
  return [
    { label: "Servers", value: servers.join(" · ") },
    {
      label: "Categories",
      value: `${c.categories.backup} in backup · ${c.categories.now} now${
        c.categories.changed > 0 ? `, ${c.categories.changed} changed` : ""
      }`,
    },
    { label: "API keys", value: keys },
    {
      label: "History",
      value: `${c.history.backup.toLocaleString()} rows in backup · ${c.history.now.toLocaleString()} now`,
    },
  ];
}

/** Saves the blob through a temporary link, the way a download button does. */
export function saveFile(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
