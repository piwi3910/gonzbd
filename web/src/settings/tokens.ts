// Types and wording for the personal API tokens (GONZBD-214).

export type TokenScope = "read" | "write" | "admin";

export interface ApiToken {
  id: string;
  name: string;
  /** The visible start of the token, such as "gzt_Ab3d". */
  prefix: string;
  scope: TokenScope;
  /** What the token may do now: its scope, or less when the user's role is lower. */
  effective: TokenScope;
  userId: number;
  username: string;
  createdAt: string;
  expiresAt: string | null;
  lastUsedAt: string | null;
  lastIp: string;
  expired: boolean;
}

export const TOKEN_SCOPES: {
  value: TokenScope;
  label: string;
  can: string;
}[] = [
  { value: "read", label: "Read", can: "Read only" },
  {
    value: "write",
    label: "Read and operate",
    can: "Read, add and control jobs",
  },
  {
    value: "admin",
    label: "Everything I can do",
    can: "Everything you can do",
  },
];

export const tokenCan = (s: string) =>
  TOKEN_SCOPES.find((x) => x.value === s)?.can ?? s;

export const EXPIRIES: { value: string; label: string; days: number }[] = [
  { value: "never", label: "Never", days: 0 },
  { value: "30", label: "In 30 days", days: 30 },
  { value: "90", label: "In 90 days", days: 90 },
  { value: "365", label: "In one year", days: 365 },
];

/** The expiry time for a choice of EXPIRIES, or null for "never". */
export function expiryAt(choice: string, now = new Date()): string | null {
  const days = EXPIRIES.find((x) => x.value === choice)?.days ?? 0;
  if (days <= 0) return null;
  return new Date(now.getTime() + days * 86_400_000).toISOString();
}

/** "Never" or the date a token ends. */
export function expiryLabel(iso: string | null | undefined): string {
  if (!iso) return "Never";
  const t = new Date(iso);
  if (Number.isNaN(t.getTime())) return "Never";
  return t.toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}
