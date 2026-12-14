import { t } from "../i18n/index.ts";
import { ApiError } from "../api/client.ts";

/** A plain-language message for any thrown value, with the server's detail when it has one. */
export function errorText(
  e: unknown,
  fallback = t("common.somethingWentWrong"),
): string {
  if (e instanceof ApiError)
    return e.detail ? `${e.message}: ${e.detail}` : e.message;
  return e instanceof Error ? e.message : fallback;
}

/** The field a validation error names, or "" when the error is not about one. */
export const errorField = (e: unknown): string =>
  e instanceof ApiError ? e.field : "";

/** The outcome of a section's last action, shown in a live region. */
export type Outcome = { kind: "ok" | "error"; text: string } | null;

/** Reads a list from either the documented object or a bare array. */
export function listFrom<T>(data: unknown, key: string): T[] {
  if (Array.isArray(data)) return data as T[];
  if (data && typeof data === "object") {
    const v = (data as Record<string, unknown>)[key];
    if (Array.isArray(v)) return v as T[];
  }
  return [];
}
