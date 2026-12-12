import type { CommandItem } from "../ds/index.ts";

// Client-side ranking for the command palette. Lower rank value = better.
// Prefix of the label beats a word prefix, which beats a substring, which
// beats an in-order subsequence; matches in hint/keywords rank below labels.

const norm = (s: string) => s.toLowerCase().replace(/[._-]+/g, " ");

function subsequence(hay: string, needle: string): boolean {
  let i = 0;
  for (const ch of hay)
    if (ch === needle[i] && ++i === needle.length) return true;
  return needle.length === 0;
}

/** Score of one text against a query; null when it does not match. */
export function matchScore(text: string, query: string): number | null {
  const h = norm(text);
  const q = norm(query).trim();
  if (q === "") return 0;
  if (h === q) return 0;
  if (h.startsWith(q)) return 1;
  const words = h.split(/\s+/);
  const at = words.findIndex((w) => w.startsWith(q));
  if (at >= 0) return 2 + at * 0.01;
  const sub = h.indexOf(q);
  if (sub >= 0) return 3 + sub * 0.001;
  // Every query word is a prefix of some word: "pau all" finds "Pause all".
  const qw = q.split(/\s+/);
  if (qw.length > 1 && qw.every((w) => words.some((x) => x.startsWith(w))))
    return 4;
  if (subsequence(h.replace(/\s+/g, ""), q.replace(/\s+/g, ""))) return 5;
  return null;
}

/** Ranks items for a query; with an empty query the input order is kept. */
export function rankItems<T extends CommandItem>(
  items: T[],
  query: string,
): T[] {
  if (query.trim() === "") return items;
  const scored: { item: T; score: number; i: number }[] = [];
  items.forEach((item, i) => {
    const label = matchScore(item.label, query);
    const rest = matchScore(`${item.hint ?? ""} ${item.keywords ?? ""}`, query);
    const best = Math.min(
      label ?? Infinity,
      rest === null ? Infinity : rest + 10,
    );
    if (best !== Infinity) scored.push({ item, score: best, i });
  });
  scored.sort((a, b) => a.score - b.score || a.i - b.i);
  // The palette prints a heading whenever the group changes, so keep each
  // group together, ordered by its best match.
  const order: (string | undefined)[] = [];
  for (const s of scored)
    if (!order.includes(s.item.group)) order.push(s.item.group);
  return order.flatMap((g) =>
    scored.filter((s) => s.item.group === g).map((s) => s.item),
  );
}
