import { t } from "../i18n/index.ts";
import { formatBytes, formatClock, formatNumber, locale } from "../format.ts";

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

const kind = (
  k: BackupKind,
  tone: string,
): { readonly label: string; tone: string } => ({
  get label() {
    return t(`settings.backup.kind.${k}`);
  },
  tone,
});

// i18n: settings.backup.kind.*
export const KIND: Record<
  BackupKind,
  { readonly label: string; tone: string }
> = {
  manual: kind("manual", "neutral"),
  nightly: kind("nightly", "good"),
  before_upgrade: kind("before_upgrade", "info"),
  before_import: kind("before_import", "info"),
  before_restore: kind("before_restore", "info"),
};

const clock = formatClock;

/** "Today 12:00", "Yesterday 12:00" or "10 Dec 09:14". */
export function madeLabel(iso: string, now = new Date()): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "—";
  const day = (x: Date) =>
    new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const diff = Math.round((day(now) - day(d)) / 86_400_000);
  if (diff === 0) return t("settings.backup.today", { time: clock(d) });
  if (diff === 1) return t("settings.backup.yesterday", { time: clock(d) });
  // English reads "10 Dec" (day first), as the other languages here do.
  const month = d.toLocaleString(locale() === "en" ? "en-GB" : locale(), {
    month: "short",
  });
  return t("settings.backup.dayTime", {
    day: String(d.getDate()),
    month,
    time: clock(d),
  });
}

export const sizeLabel = (n: number) => formatBytes(n);

const names = (l: string[]) => {
  const shown = l.slice(0, 3).join(", ");
  return l.length > 3
    ? t("settings.backup.andMore", { shown, count: l.length - 3 })
    : shown;
};

/** The rows of the restore dialog's comparison. */
export function comparisonRows(p: RestorePreview) {
  const c = p.comparison;
  const counts = (x: { backup: number; now: number }) =>
    t("settings.backup.cmp.counts", { backup: x.backup, now: x.now });
  const servers = [counts(c.servers)];
  if (c.servers.only_now.length > 0)
    servers.push(
      t("settings.backup.cmp.wouldBeRemoved", {
        names: names(c.servers.only_now),
      }),
    );
  if (c.servers.only_backup.length > 0)
    servers.push(
      t("settings.backup.cmp.wouldComeBack", {
        names: names(c.servers.only_backup),
      }),
    );
  const keys =
    c.api_keys.changed > 0
      ? t("settings.backup.cmp.keysChanged", {
          backup: c.api_keys.backup,
          now: c.api_keys.now,
          changed: c.api_keys.changed,
        })
      : counts(c.api_keys);
  return [
    { label: t("settings.backup.cmp.servers"), value: servers.join(" · ") },
    {
      label: t("settings.backup.cmp.categories"),
      value:
        c.categories.changed > 0
          ? t("settings.backup.cmp.catsChanged", {
              backup: c.categories.backup,
              now: c.categories.now,
              changed: c.categories.changed,
            })
          : counts(c.categories),
    },
    { label: t("settings.backup.cmp.apiKeys"), value: keys },
    {
      label: t("settings.backup.cmp.historyLabel"),
      value: t("settings.backup.cmp.history", {
        backup: formatNumber(c.history.backup),
        now: formatNumber(c.history.now),
      }),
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
