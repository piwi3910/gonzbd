import { t } from "../i18n/index.ts";
import { locale } from "../format.ts";
// Types and wording for the personal API tokens (GONZBD-214).

export type TokenScope = "stream" | "read" | "write" | "admin";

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
  {
    value: "stream",
    get label() {
      return t("settings.tokens.scope.stream.label");
    },
    get can() {
      return t("settings.tokens.scope.stream.can");
    },
  },
  {
    value: "read",
    get label() {
      return t("settings.tokens.scope.read.label");
    },
    get can() {
      return t("settings.tokens.scope.read.can");
    },
  },
  {
    value: "write",
    get label() {
      return t("settings.tokens.scope.write.label");
    },
    get can() {
      return t("settings.tokens.scope.write.can");
    },
  },
  {
    value: "admin",
    get label() {
      return t("settings.tokens.scope.admin.label");
    },
    get can() {
      return t("settings.tokens.scope.admin.can");
    },
  },
];

export const tokenCan = (s: string) =>
  TOKEN_SCOPES.find((x) => x.value === s)?.can ?? s;

export const EXPIRIES: { value: string; label: string; days: number }[] = [
  {
    value: "never",
    get label() {
      return t("settings.tokens.expiry.never");
    },
    days: 0,
  },
  {
    value: "30",
    get label() {
      return t("settings.tokens.expiry.30");
    },
    days: 30,
  },
  {
    value: "90",
    get label() {
      return t("settings.tokens.expiry.90");
    },
    days: 90,
  },
  {
    value: "365",
    get label() {
      return t("settings.tokens.expiry.365");
    },
    days: 365,
  },
];

/** The expiry time for a choice of EXPIRIES, or null for "never". */
export function expiryAt(choice: string, now = new Date()): string | null {
  const days = EXPIRIES.find((x) => x.value === choice)?.days ?? 0;
  if (days <= 0) return null;
  return new Date(now.getTime() + days * 86_400_000).toISOString();
}

/** "Never" or the date a token ends. */
export function expiryLabel(iso: string | null | undefined): string {
  if (!iso) return t("settings.tokens.expiry.never");
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return t("settings.tokens.expiry.never");
  // English keeps the day-first form this label always had.
  return d.toLocaleDateString(locale() === "en" ? "en-GB" : locale(), {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}
