import type { RowFact } from "../api/types.ts";
import { formatNumber } from "../format.ts";
import { en } from "../i18n/en/index.ts";
import { t, type MessageKey } from "../i18n/index.ts";

const say = t as unknown as (
  key: string,
  params?: Record<string, string | number>,
) => string;

/** The services' own names: a brand is not translated. */
const SERVICES: Record<string, string> = {
  realdebrid: "Real-Debrid",
  alldebrid: "AllDebrid",
  premiumize: "Premiumize",
  torbox: "TorBox",
};

/**
 * One fact of a row as the text the row shows, from the catalogue in the
 * language in force (GONZBD-310). The server sends a code and its params, never
 * a sentence. A code this version does not know, or a fact whose params do
 * not fit, is null: the row leaves it out and stays whole.
 */
export function factText(f: RowFact): string | null {
  if (!f || typeof f.code !== "string") return null;
  // i18n: queue.facts.*
  const key = `queue.facts.${f.code}`;
  if (!(key in en)) return null;
  const p: Record<string, string | number> = {};
  for (const [k, v] of Object.entries(f.params ?? {})) {
    if (typeof v === "boolean") p[k] = v ? "yes" : "no";
    else if (k === "service" && typeof v === "string") p[k] = SERVICES[v] ?? v;
    else if (k === "percent" && typeof v === "number")
      p[k] = formatNumber(v, { maximumFractionDigits: 1 });
    else p[k] = v;
  }
  try {
    return say(key as MessageKey, p);
  } catch {
    return null;
  }
}

/** The texts of a row's facts, in order, without those that cannot be shown. */
export function factTexts(facts: RowFact[] | undefined | null): string[] {
  const out: string[] = [];
  for (const f of Array.isArray(facts) ? facts : []) {
    const text = factText(f);
    if (text) out.push(text);
  }
  return out;
}

/**
 * The facts of a row as a run of text for the line under its name: "2 servers
 * · 98.2% of articles". With `lead` it starts with a separator, for a line that
 * already has something before it.
 */
export function JobRowFacts({
  facts,
  lead = false,
}: {
  facts: RowFact[] | undefined | null;
  lead?: boolean;
}) {
  const texts = factTexts(facts);
  if (texts.length === 0) return null;
  return (
    <>
      {texts.map((x, i) => (
        <span key={i}>
          {i > 0 || lead ? " · " : ""}
          {x}
        </span>
      ))}
    </>
  );
}
