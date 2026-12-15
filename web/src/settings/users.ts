import { t } from "../i18n/index.ts";
import { formatClock } from "../format.ts";
// Types and wording for the Users pane (GONZBD-138).

export type Role = "admin" | "user" | "viewer";

export interface UserRow {
  id: number;
  username: string;
  email: string;
  role: Role;
  totp: boolean;
  passkeys: number;
  createdAt: string;
  lastSeenAt: string | null;
  /** The categories a user of the user role may add jobs to ("*" is the default); empty for the others. */
  allowedCategories?: string[];
  /** A kiosk: a viewer that signs in with a token link and has no password. */
  tokenOnly?: boolean;
  /** False once the token of a kiosk was revoked. */
  hasToken?: boolean;
  lastSignInAt?: string | null;
}

/** What creating or rotating a kiosk's token returns; the token is shown once. */
export interface KioskToken extends UserRow {
  token: string;
  signInPath: string;
}

export type ClientScope =
  | "full"
  | "add_only"
  | "read_only"
  | "own_jobs_only"
  | "metrics"
  | "mcp"
  | "stream"
  | "widget";

export interface ClientKey {
  id: string;
  name: string;
  scope: ClientScope;
  /** The visible start of the key, such as "tv-4f1c". */
  prefix: string;
  createdAt: string;
  lastUsedAt: string | null;
  lastClient: string;
  enabled: boolean;
  /** The user the key belongs to (GONZBD-ADR-20); 0 or absent for a global key. */
  ownerId?: number;
  owner?: string;
}

export interface SessionRow {
  id: string;
  device: string;
  ip: string;
  createdAt: string;
  lastSeenAt: string;
  current: boolean;
  remember: boolean;
}

export const SCOPES: { value: ClientScope; label: string; can: string }[] = [
  {
    value: "full",
    get label() {
      return t("settings.users.scope.full.label");
    },
    get can() {
      return t("settings.users.scope.full.can");
    },
  },
  {
    value: "add_only",
    get label() {
      return t("settings.users.scope.addOnly.label");
    },
    get can() {
      return t("settings.users.scope.addOnly.can");
    },
  },
  {
    value: "read_only",
    get label() {
      return t("settings.users.scope.readOnly.label");
    },
    get can() {
      return t("settings.users.scope.readOnly.can");
    },
  },
  {
    value: "own_jobs_only",
    get label() {
      return t("settings.users.scope.ownJobs.label");
    },
    get can() {
      return t("settings.users.scope.ownJobs.can");
    },
  },
  {
    value: "metrics",
    get label() {
      return t("settings.users.scope.metrics.label");
    },
    get can() {
      return t("settings.users.scope.metrics.can");
    },
  },
  {
    value: "mcp",
    get label() {
      return t("settings.users.scope.mcp.label");
    },
    get can() {
      return t("settings.users.scope.mcp.can");
    },
  },
  {
    value: "stream",
    get label() {
      return t("settings.users.scope.stream.label");
    },
    get can() {
      return t("settings.users.scope.stream.can");
    },
  },
  {
    value: "widget",
    get label() {
      return t("settings.users.scope.widget.label");
    },
    get can() {
      return t("settings.users.scope.widget.can");
    },
  },
];

export const scopeCan = (s: string) =>
  SCOPES.find((x) => x.value === s)?.can ?? s;

/** A time as the artboard shows it: "now", "14:02", "yesterday" or "2 d ago". */
export function ago(
  iso: string | null | undefined,
  now = new Date(),
  never = t("settings.users.ago.never"),
): string {
  if (!iso) return never;
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return never;
  const secs = (now.getTime() - d.getTime()) / 1000;
  if (secs < 120) return t("settings.users.ago.now");
  const day = (x: Date) =>
    new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const days = Math.round((day(now) - day(d)) / 86_400_000);
  if (days <= 0) {
    if (secs < 3600 * 3) {
      return t("settings.users.ago.minutes", { n: Math.floor(secs / 60) });
    }
    return formatClock(d);
  }
  if (days === 1) return t("settings.users.ago.yesterday");
  return t("settings.users.ago.days", { n: days });
}

/** "Passkey · 2 devices", "Password + TOTP" or "Password". */
export function signInLabel(
  u: Pick<UserRow, "passkeys" | "totp"> & { tokenOnly?: boolean },
): string {
  if (u.tokenOnly) return t("settings.users.signIn.tokenOnly");
  if (u.passkeys > 0) {
    return t("settings.users.signIn.passkey", { count: u.passkeys });
  }
  return u.totp
    ? t("settings.users.signIn.passwordTotp")
    : t("settings.users.signIn.password");
}

/** "41 days ago" for the password row. */
export function changedLabel(iso: string | undefined, now = new Date()) {
  if (!iso) return t("settings.users.changed.never");
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return t("settings.users.changed.never");
  const days = Math.floor((now.getTime() - d.getTime()) / 86_400_000);
  if (days <= 0) return t("settings.users.changed.today");
  return t("settings.users.changed.days", { count: days });
}
