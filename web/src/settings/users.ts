// Types and wording for the Users and keys pane (GONZBD-138).

export type Role = "admin" | "viewer";

export interface UserRow {
  id: number;
  username: string;
  email: string;
  role: Role;
  totp: boolean;
  passkeys: number;
  createdAt: string;
  lastSeenAt: string | null;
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
  "full" | "add_only" | "read_only" | "own_jobs_only" | "metrics";

export interface ClientKey {
  id: string;
  name: string;
  scope: ClientScope;
  /** The visible start of the key, such as "sonarr-4f1c". */
  prefix: string;
  createdAt: string;
  lastUsedAt: string | null;
  lastClient: string;
  enabled: boolean;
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
    label: "Full access",
    can: "Full: add, queue, history, remove",
  },
  { value: "add_only", label: "Add only", can: "Add only" },
  { value: "read_only", label: "Read only", can: "Read only" },
  {
    value: "own_jobs_only",
    label: "Add and read its own jobs",
    can: "Add and read only",
  },
  {
    value: "metrics",
    label: "Metrics only (Prometheus)",
    can: "Reads /metrics only",
  },
];

export const scopeCan = (s: string) =>
  SCOPES.find((x) => x.value === s)?.can ?? s;

/** A time as the artboard shows it: "now", "14:02", "yesterday" or "2 d ago". */
export function ago(
  iso: string | null | undefined,
  now = new Date(),
  never = "never",
): string {
  if (!iso) return never;
  const t = new Date(iso);
  if (Number.isNaN(t.getTime())) return never;
  const secs = (now.getTime() - t.getTime()) / 1000;
  if (secs < 120) return "now";
  const day = (x: Date) =>
    new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const days = Math.round((day(now) - day(t)) / 86_400_000);
  if (days <= 0) {
    if (secs < 3600 * 3) return `${Math.floor(secs / 60)} min ago`;
    return t.toLocaleTimeString("en-GB", {
      hour: "2-digit",
      minute: "2-digit",
    });
  }
  if (days === 1) return "yesterday";
  return `${days} d ago`;
}

/** "Passkey · 2 devices", "Password + TOTP" or "Password". */
export function signInLabel(
  u: Pick<UserRow, "passkeys" | "totp"> & { tokenOnly?: boolean },
): string {
  if (u.tokenOnly) return "Token only";
  if (u.passkeys > 0)
    return `Passkey · ${u.passkeys} ${u.passkeys === 1 ? "device" : "devices"}`;
  return u.totp ? "Password + TOTP" : "Password";
}

/** "41 days ago" for the password row. */
export function changedLabel(iso: string | undefined, now = new Date()) {
  if (!iso) return "Never changed";
  const t = new Date(iso);
  if (Number.isNaN(t.getTime())) return "Never changed";
  const days = Math.floor((now.getTime() - t.getTime()) / 86_400_000);
  if (days <= 0) return "Changed today";
  return `Changed ${days} ${days === 1 ? "day" : "days"} ago`;
}
