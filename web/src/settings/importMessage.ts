import { en } from "../i18n/en/index.ts";
import { t } from "../i18n/index.ts";

/**
 * A message of the settings import (GONZBD-336): the server sends a code and
 * parameters, never prose, and the interface words it here.
 */
export type ImportMessage = {
  code: string;
  params?: Record<string, unknown>;
};

/**
 * The translated text of an import message, with the server's parameters. A
 * list parameter (the differing fields) is joined with commas. A code this
 * interface does not know (a newer server) shows the code itself.
 */
export function importMessageText(m: ImportMessage): string {
  // i18n: importMsg.*
  const key = `importMsg.${m.code.replace(/^import\./, "")}` as const;
  if (!(key in en)) return m.code;
  const params: Record<string, string | number> = {};
  for (const [k, v] of Object.entries(m.params ?? {})) {
    if (typeof v === "number" || typeof v === "string") params[k] = v;
    else if (Array.isArray(v)) params[k] = v.join(", ");
  }
  // The key is checked above and its parameters come from the server, so the
  // per-key argument types of t() cannot apply.
  return (t as (k: string, p: Record<string, string | number>) => string)(
    key,
    params,
  );
}
