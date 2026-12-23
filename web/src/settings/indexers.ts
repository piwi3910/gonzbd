import { t } from "../i18n/index.ts";

// Newznab indexers (GONZBD-201); the shapes of /api/v1/indexers.

export interface IndexerSearchType {
  available: boolean;
  params: string[];
}

export interface IndexerCategory {
  id: number;
  name: string;
  parent?: number;
}

export interface IndexerCaps {
  title?: string;
  limit_max: number;
  limit_default: number;
  retention_days?: number;
  search: IndexerSearchType;
  tv: IndexerSearchType;
  movie: IndexerSearchType;
  categories: IndexerCategory[];
  read_at?: string;
}

export interface Indexer {
  id: string;
  name: string;
  /** "newznab" lists usenet releases, "torznab" torrents (GONZBD-232). */
  type: "newznab" | "torznab";
  url: string;
  /** "********" when a key is stored, else "". */
  api_key: string;
  /** The enabled category ids; empty searches all of them. */
  categories: number[];
  limit_hour: number;
  limit_day: number;
  enabled: boolean;
  /** "prowlarr" for an indexer imported or synced from Prowlarr. */
  source: string;
  /** A Prowlarr integration's sync owns its name, address and key. */
  managed?: boolean;
  managed_by?: string;
  /** Why the sync switched it off, for example "removed in Prowlarr". */
  disabled_reason?: string;
  caps: IndexerCaps | null;
  last_status: "" | "ok" | "error";
  last_error?: string;
  last_request_at?: string;
  used_hour: number;
  used_day: number;
}

export interface IndexerTest {
  ok: boolean;
  error?: string;
  caps?: IndexerCaps;
  indexer?: Indexer;
}

export interface ProwlarrIndexer {
  id: number;
  name: string;
  enabled: boolean;
  implementation: string;
  protocol: "usenet" | "torrent";
  imported: boolean;
}

/** What the masked key reads as in a form. */
export const MASKED = "********";

/** "50 per hour, 500 per day", or "No limit". */
export function limitsText(i: { limit_hour: number; limit_day: number }) {
  const parts: string[] = [];
  if (i.limit_hour > 0)
    parts.push(t("settings.indexers.limit.hour", { n: i.limit_hour }));
  if (i.limit_day > 0)
    parts.push(t("settings.indexers.limit.day", { n: i.limit_day }));
  return parts.length > 0
    ? parts.join(", ")
    : t("settings.indexers.limit.none");
}

/** The search functions of caps as "search (q), tvsearch (q, season, ep)", in the order of the spec. */
export function searchTypes(
  c: IndexerCaps,
): { name: string; type: IndexerSearchType }[] {
  return [
    { name: "search", type: c.search },
    { name: "tvsearch", type: c.tv },
    { name: "movie", type: c.movie },
  ];
}

/** The top-level categories of caps with their sub-categories. */
export function categoryGroups(
  c: IndexerCaps,
): { parent: IndexerCategory; children: IndexerCategory[] }[] {
  const tops = c.categories.filter((x) => !x.parent);
  return tops.map((parent) => ({
    parent,
    children: c.categories.filter((x) => x.parent === parent.id),
  }));
}
