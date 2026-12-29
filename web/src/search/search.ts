import { api } from "../api/client.ts";
import { t } from "../i18n/index.ts";

// Searching the indexers (GONZBD-202); the shapes of /api/v1/indexers/search.

export type SearchKind = "search" | "tv" | "movie";

export interface Hit {
  id: string;
  title: string;
  /** Absent is usenet. A torrent is added as a torrent job (Torznab, GONZBD-232). */
  protocol?: "usenet" | "torrent";
  /** The swarm of a torrent, when the indexer says it; peers are seeders and leechers together. */
  seeders?: number;
  peers?: number;
  /** nzb or torrent (GONZBD-316); the list shows both kinds together. */
  kind?: "nzb" | "torrent";
  age_seconds?: number;
  /** A torrent: whether the debrid account's service has it (GONZBD-317); unknown until a check answers. */
  cached?: "cached" | "not_cached" | "unknown";
  /** Grabs of an NZB or seeds of a torrent, when the indexer reports it. */
  popularity?: { kind: "grabs" | "seeds"; value: number };
  /** The last health check of this release, when one was made; never started by a search. */
  health?: { verdict: string; percent?: number; checked_at: string };
  size: number;
  grabs: number;
  files?: number;
  published?: string;
  indexers: { id: string; name: string }[];
  categories: { id?: number; name: string }[];
  details_url?: string;
  season?: string;
  episode?: string;
}

export interface IndexerOutcome {
  id: string;
  name: string;
  status: "ok" | "error" | "limit" | "skipped";
  count: number;
  error?: string;
  elapsed_ms: number;
  retry_at?: string;
  /** Why it did not answer (GONZBD-316), with the values to word it. */
  code?: string;
  params?: Record<string, string | number>;
}

export interface SearchResponse {
  results: Hit[];
  indexers: IndexerOutcome[];
  total: number;
}

/** Where the Search page asks: Gonzo's own indexers, or Prowlarr (GONZBD-245). */
export interface SearchSource {
  mode: "own" | "prowlarr";
  /** The name of the Prowlarr integration. */
  name?: string;
}

/** The indexers the results came from, once each, by name. */
export function resultIndexers(hits: Hit[]): { id: string; name: string }[] {
  const seen = new Map<string, string>();
  for (const h of hits)
    for (const i of h.indexers) if (!seen.has(i.id)) seen.set(i.id, i.name);
  return [...seen.entries()]
    .map(([id, name]) => ({ id, name }))
    .sort((a, b) => a.name.localeCompare(b.name));
}

export interface Query {
  kind: SearchKind;
  q: string;
  season: string;
  episode: string;
  tvdb: string;
  imdb: string;
}

export const EMPTY_QUERY: Query = {
  kind: "search",
  q: "",
  season: "",
  episode: "",
  tvdb: "",
  imdb: "",
};

/** The request address of a query; empty fields are left out. */
export function searchPath(q: Query): string {
  const p = new URLSearchParams({ type: q.kind });
  const set = (k: string, v: string) => {
    if (v.trim()) p.set(k, v.trim());
  };
  set("q", q.q);
  if (q.kind === "tv") {
    set("season", q.season);
    set("episode", q.episode);
    set("tvdbid", q.tvdb);
    set("imdbid", q.imdb);
  }
  if (q.kind === "movie") set("imdbid", q.imdb);
  return `/api/v1/indexers/search?${p.toString()}`;
}

/** True when the query has something to ask: text or an id. */
export const canSearch = (q: Query): boolean =>
  q.q.trim() !== "" ||
  (q.kind === "tv" && (q.tvdb.trim() !== "" || q.imdb.trim() !== "")) ||
  (q.kind === "movie" && q.imdb.trim() !== "");

export const search = (q: Query) => api<SearchResponse>(searchPath(q));

// ---- filters, applied to the results that came back ----

export interface Filters {
  /** A top-level category id as text, or "". */
  category: string;
  indexer: string;
  /** Days, or "" for any age. */
  age: string;
  /** Bytes as text, or "" for no bound. */
  minSize: string;
  maxSize: string;
}

export const NO_FILTERS: Filters = {
  category: "",
  indexer: "",
  age: "",
  minSize: "",
  maxSize: "",
};

export const AGES = [1, 3, 7, 30, 90, 365];
const MB = 1024 ** 2;
export const SIZES = [
  100 * MB,
  500 * MB,
  1024 * MB,
  5 * 1024 * MB,
  20 * 1024 * MB,
];

/** The top-level category of a category id: 5040 is in 5000. */
export const topOf = (id: number): number => Math.floor(id / 1000) * 1000;

/** The part of a category name before " > ": "TV > HD" is in "TV". */
export const topName = (name: string): string => name.split(" > ")[0] ?? name;

export function categoryOptions(hits: Hit[]): { id: number; name: string }[] {
  const seen = new Map<number, string>();
  for (const h of hits)
    for (const c of h.categories)
      if (c.id && !seen.has(topOf(c.id)))
        seen.set(topOf(c.id), topName(c.name));
  return [...seen.entries()]
    .map(([id, name]) => ({ id, name }))
    .sort((a, b) => a.name.localeCompare(b.name));
}

export function applyFilters(hits: Hit[], f: Filters, now = Date.now()): Hit[] {
  const cutoff = f.age ? now - Number(f.age) * 864e5 : 0;
  const min = f.minSize ? Number(f.minSize) : 0;
  const max = f.maxSize ? Number(f.maxSize) : 0;
  return hits.filter((h) => {
    if (f.indexer && !h.indexers.some((i) => i.id === f.indexer)) return false;
    if (
      f.category &&
      !h.categories.some((c) => c.id && topOf(c.id) === Number(f.category))
    )
      return false;
    if (min && h.size < min) return false;
    if (max && h.size > max) return false;
    if (cutoff && h.published && Date.parse(h.published) < cutoff) return false;
    return true;
  });
}

export type SortKey = "age" | "title" | "size" | "grabs" | "seeders";

/** True for a torrent result. */
export const isTorrent = (h: Hit): boolean => h.protocol === "torrent";

/** Orders by a column: asc is the order of the values, so newest first is not asc. */
export function sortHits(hits: Hit[], key: SortKey, asc: boolean): Hit[] {
  const val = (h: Hit): number | string =>
    key === "title"
      ? h.title.toLowerCase()
      : key === "size"
        ? h.size
        : key === "grabs"
          ? h.grabs
          : key === "seeders"
            ? // A usenet result has no swarm and sorts after a torrent whose swarm is unknown.
              (h.seeders ?? (isTorrent(h) ? 0 : -1))
            : h.published
              ? Date.parse(h.published)
              : 0;
  return [...hits].sort((a, b) => {
    const x = val(a);
    const y = val(b);
    const c = x < y ? -1 : x > y ? 1 : 0;
    return (asc ? c : -c) || a.title.localeCompare(b.title);
  });
}

/** "3 h", "2 d": how long ago a release was posted. */
export function ageText(iso: string | undefined, now = Date.now()): string {
  if (!iso) return "—";
  const ms = now - Date.parse(iso);
  if (!Number.isFinite(ms)) return "—";
  const h = ms / 36e5;
  if (h < 1)
    return t("search.age.minutes", { n: Math.max(1, Math.round(ms / 6e4)) });
  if (h < 48) return t("search.age.hours", { n: Math.round(h) });
  if (h < 24 * 365) return t("search.age.days", { n: Math.round(h / 24) });
  return t("search.age.years", { n: Math.round(h / 24 / 365) });
}
