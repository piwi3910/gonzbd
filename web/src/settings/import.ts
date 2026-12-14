// Shapes of internal/sabimport (plan.go, importer.go) as the import page uses them.
import { t } from "../i18n/index.ts";

export interface Item {
  area: string;
  name?: string;
  setting: string;
  status: "supported" | "changed" | "unsupported";
  value?: string;
  target?: string;
  reason?: string;
}

export interface ServerPlan {
  key: string;
  name: string;
  host: string;
  port: number;
  tls: boolean;
  username: string;
  max_conns?: number;
  priority?: number;
  role?: string;
  importable: boolean;
  problem?: string;
  duplicate: boolean;
  duplicate_of?: string;
  selected: boolean;
  status?: "new" | "duplicate" | "changes";
  changes?: string[];
  existing_name?: string;
}

export interface CategoryPlan {
  name: string;
  dir: string;
  priority?: number;
  exists: boolean;
  selected: boolean;
  status?: "new" | "same" | "changes";
  changes?: string[];
}

export interface KeyPlan {
  scope: string;
  value: string;
  present: boolean;
  conflict: boolean;
  selected: boolean;
  status?: "new" | "same" | "changes";
}

export interface PathPlan {
  setting: string;
  value: string;
  target: string;
  current?: string;
  conflict: boolean;
}

export interface PathSuggestion {
  from: string;
  role: "incomplete" | "complete" | "watch" | "category";
  name?: string;
  suggested: string;
  reason?: string;
}

export interface BandwidthPlan {
  raw: string;
  percent: number;
  bytes_per_second: number;
  current: number;
  conflict: boolean;
  selected: boolean;
}

/** One RSS feed address of the file as it would be imported (GONZBD-190). */
export interface FeedPlan {
  key: string;
  name: string;
  /** Redacted: every query value is hidden. */
  url: string;
  interval_minutes: number;
  category: string;
  priority: number | null;
  enabled: boolean;
  rules: { action: string; title?: string }[] | null;
  not_imported: string[] | null;
  selected: boolean;
  status: "new" | "duplicate";
  existing_name?: string;
}

/** One SABnzbd sorter as it would be imported (GONZBD-191). */
export interface SorterPlan {
  key: string;
  name: string;
  format: string;
  categories: string[] | null;
  types: string[] | null;
  min_size: number;
  multipart_label: string;
  enabled: boolean;
  not_imported: string[] | null;
  selected: boolean;
  status: "new" | "duplicate";
  existing_name?: string;
  importable: boolean;
  problem?: string;
}

export interface UnsupportedGroup {
  label: string;
  count: number;
  reason: string;
}

export interface Preview {
  token?: string;
  expires_at?: string;
  servers: ServerPlan[];
  categories: CategoryPlan[];
  api_keys: KeyPlan[];
  feeds: FeedPlan[];
  sorters?: SorterPlan[];
  paths: PathPlan[];
  bandwidth?: BandwidthPlan;
  items: Item[];
  conflicts: { kind: string; subject: string; detail: string }[];
  warnings: string[];
  counts: { supported: number; unsupported: number; changed: number };
  unsupported_groups: UnsupportedGroup[];
  path_suggestions: PathSuggestion[];
}

export interface Applied {
  name: string;
  action: string;
  reason?: string;
}

export interface Result {
  import_id: string;
  backup?: string;
  servers: Applied[];
  categories: Applied[];
  api_keys: Applied[];
  feeds?: Applied[];
  sorters?: Applied[];
  bandwidth?: Applied;
  /** The incomplete and complete folder: updated, unchanged or skipped with the reason. */
  folders?: Applied[];
  server_checks: {
    name: string;
    host: string;
    port: number;
    ok: boolean;
    skipped?: boolean;
    stage?: string;
    message: string;
  }[];
  path_checks: {
    role: string;
    path: string;
    ok: boolean;
    skipped?: boolean;
    message: string;
  }[];
  rollback_available: boolean;
  warnings: string[];
}

export interface LastImport {
  id: string;
  applied_at: string;
  rolled_back_at?: string;
  rollback_available: boolean;
}

export type Action = "skip" | "replace" | "add_second";

const arr = <T>(v: T[] | null | undefined): T[] => v ?? [];

/** Go encodes empty lists as null; the page maps over all of them. */
export function cleanPreview(p: Preview): Preview {
  return {
    ...p,
    servers: arr(p.servers),
    categories: arr(p.categories),
    api_keys: arr(p.api_keys),
    feeds: arr(p.feeds),
    sorters: arr(p.sorters),
    paths: arr(p.paths),
    items: arr(p.items),
    conflicts: arr(p.conflicts),
    warnings: arr(p.warnings),
    unsupported_groups: arr(p.unsupported_groups),
    path_suggestions: arr(p.path_suggestions),
  };
}

export function cleanResult(r: Result): Result {
  return {
    ...r,
    servers: arr(r.servers),
    categories: arr(r.categories),
    api_keys: arr(r.api_keys),
    feeds: arr(r.feeds),
    sorters: arr(r.sorters),
    folders: arr(r.folders),
    server_checks: arr(r.server_checks),
    path_checks: arr(r.path_checks),
    warnings: arr(r.warnings),
  };
}

export const serverStatus = (s: ServerPlan): "new" | "duplicate" | "changes" =>
  s.status ?? (s.duplicate ? "duplicate" : "new");

export const categoryStatus = (c: CategoryPlan): "new" | "same" | "changes" =>
  c.status ?? (c.exists ? "changes" : "new");

export const keyStatus = (k: KeyPlan): "new" | "same" | "changes" =>
  k.status ?? (k.conflict ? "changes" : k.present ? "same" : "new");

/** The row this page adds itself, or the one the server sends under its English label. */
const isQueueAndHistory = (r: UnsupportedGroup) =>
  /queue and history/i.test(r.label) ||
  r.label === t("settings.import.queueAndHistory");

/** The rows of the "Not imported" card: the server's groups, or the unsupported items grouped by area. */
export function unsupportedRows(p: Preview): UnsupportedGroup[] {
  const rows =
    p.unsupported_groups.length > 0
      ? [...p.unsupported_groups]
      : Object.values(
          p.items
            .filter((i) => i.status === "unsupported")
            .reduce<Record<string, UnsupportedGroup>>((acc, i) => {
              const g = acc[i.area] ?? {
                label: i.area[0]?.toUpperCase() + i.area.slice(1),
                count: 0,
                reason: i.reason ?? "",
              };
              g.count++;
              acc[i.area] = g;
              return acc;
            }, {}),
        );
  if (!rows.some(isQueueAndHistory))
    rows.push({
      label: t("settings.import.queueAndHistory"),
      count: 0,
      reason: t("settings.import.neverMigrated"),
    });
  return rows;
}

/** "Scripts, RSS, sorting, 2 more" for the card of unsupported settings. */
export function unsupportedSummary(rows: UnsupportedGroup[]): string {
  const real = rows.filter((r) => r.count > 0 || !isQueueAndHistory(r));
  const head = real.slice(0, 3).map((r) => r.label.split(/[ (]/)[0]!);
  const rest = real.length - head.length;
  return rest > 0
    ? t("settings.import.summaryMore", { list: head.join(", "), count: rest })
    : head.join(", ");
}
