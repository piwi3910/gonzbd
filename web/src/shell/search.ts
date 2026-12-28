import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type { Protocol } from "../api/types.ts";
import { t } from "../i18n/index.ts";

// GET /api/v1/search (GONZBD-140): the server's ranked results for the
// command palette, merged with the palette's own client-side items.

export interface SearchResult {
  kind: "action" | "job" | "history" | "server" | "setting";
  id: string;
  title: string;
  hint?: string;
  icon?: string;
  /** The protocol of a job or history result. */
  source_kind?: Protocol;
  /** A hash route ("#/job/<id>"); empty for an action. */
  href?: string;
  score: number;
}

/** The palette group a result is listed under. */
export const groupLabel = (kind: SearchResult["kind"]): string =>
  ({
    action: t("shell.search.groupActions"),
    job: t("shell.search.groupJobs"),
    history: t("shell.search.groupHistory"),
    server: t("shell.search.groupServers"),
    setting: t("shell.search.groupSettings"),
  })[kind];

const DEBOUNCE_MS = 120;

/**
 * Asks the server for results while the palette is open, once the typing
 * pauses. The answer is kept with the query it belongs to; an answer to an
 * older query never replaces a newer one.
 */
export function useServerSearch(open: boolean): {
  query: (q: string) => void;
  answer: { q: string; results: SearchResult[] };
} {
  const [wanted, setWanted] = useState("");
  const [answer, setAnswer] = useState<{ q: string; results: SearchResult[] }>({
    q: "",
    results: [],
  });
  const latest = useRef(0);

  useEffect(() => {
    if (!open) {
      setWanted("");
      setAnswer({ q: "", results: [] });
    }
  }, [open]);

  useEffect(() => {
    const q = wanted.trim();
    if (!open || q === "") return;
    const n = ++latest.current;
    const t = setTimeout(() => {
      api<{ q: string; results: SearchResult[] }>(
        `/api/v1/search?q=${encodeURIComponent(q)}&limit=30`,
      ).then(
        (r) => {
          if (n === latest.current)
            setAnswer({
              q,
              results: Array.isArray(r.results) ? r.results : [],
            });
        },
        () => undefined, // the client-side items still answer
      );
    }, DEBOUNCE_MS);
    return () => clearTimeout(t);
  }, [open, wanted]);

  return { query: setWanted, answer };
}

/**
 * Puts the server's extra results after the client's, group by group: the
 * palette prints a heading whenever the group changes, so each group stays
 * together, in the order the groups first appear.
 */
export function mergeGroups<
  T extends { id?: string; label: string; group?: string },
>(client: T[], server: T[]): T[] {
  const seen = new Set(
    client.map((c) => c.id ?? `${c.group}:${c.label.toLowerCase()}`),
  );
  const extra = server.filter((s) => {
    const key = s.id ?? `${s.group}:${s.label.toLowerCase()}`;
    // An item the client already lists under another group is not repeated.
    const dup =
      seen.has(key) ||
      client.some((c) => c.label.toLowerCase() === s.label.toLowerCase());
    seen.add(key);
    return !dup;
  });
  const order: (string | undefined)[] = [];
  for (const it of [...client, ...extra])
    if (!order.includes(it.group)) order.push(it.group);
  const all = [...client, ...extra];
  return order.flatMap((g) => all.filter((it) => it.group === g));
}
