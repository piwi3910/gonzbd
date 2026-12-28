import { api, apiUrl } from "../api/client.ts";
import type {
  BulkResponse,
  Category,
  HistoryDeleteResult,
  HistoryJob,
  HistoryList,
  HistorySummary,
  Job,
  JobDetail,
  JobLogs,
  Retention,
} from "../api/types.ts";

export type Outcome = "" | "completed" | "failed" | "cancelled";

/** A failure reason code a failed job can be filtered by; "" is any. */
export type FailureCode = "" | NonNullable<HistoryJob["failure"]>["code"];

/** What the list, the summary and the export share. */
export interface HistoryFilter {
  q: string;
  outcome: Outcome;
  category: string;
  /** Only failed jobs recorded with this reason code; "" is any. */
  code: FailureCode;
  /** Instants (RFC 3339) bounding when jobs finished; "" is open. */
  from: string;
  to: string;
  /** List the archive instead of the history. */
  archived?: boolean;
  /** Only completed jobs marked "Not imported". */
  notImported?: boolean;
  /** Only the jobs of one owner: a user's id, or "system" (an admin's filter). */
  owner?: string;
  /** Only the jobs of one protocol (a source kind); "" is all. */
  kind?: string;
}

export interface HistoryQuery extends HistoryFilter {
  /** Sort key with a leading "-" for descending; "" is newest first. */
  sort: string;
  limit: number;
  offset: number;
}

function params(f: HistoryFilter, withOutcome = true): URLSearchParams {
  const p = new URLSearchParams();
  if (f.q) p.set("q", f.q);
  if (withOutcome && f.outcome) p.set("outcome", f.outcome);
  if (withOutcome && f.code) p.set("code", f.code);
  if (f.category) p.set("category", f.category);
  if (f.from) p.set("from", f.from);
  if (f.to) p.set("to", f.to);
  if (f.archived) p.set("archived", "true");
  if (f.owner) p.set("owner", f.owner);
  if (f.kind) p.set("kind", f.kind);
  if (f.notImported) p.set("not_imported", "true");
  return p;
}

export function historyUrl(f: HistoryQuery): string {
  const p = params(f);
  if (f.sort) p.set("sort", f.sort);
  p.set("limit", String(f.limit));
  p.set("offset", String(f.offset));
  return `/api/v1/history?${p.toString()}`;
}

export const fetchHistory = (f: HistoryQuery) =>
  api<HistoryList>(historyUrl(f));

/** The summary ignores the outcome and the failure reason: the tabs show every outcome's count. */
export const fetchHistorySummary = (f: HistoryFilter) =>
  api<HistorySummary>(`/api/v1/history/summary?${params(f, false)}`);

/** Where the CSV download of the same filters lives (the session cookie authorises it). */
export function exportUrl(f: HistoryFilter & { sort: string }): string {
  const p = params(f);
  if (f.sort) p.set("sort", f.sort);
  return apiUrl(`/api/v1/history/export.csv?${p}`);
}

/** Removes rows by id or by filter; files go too only when deleteFiles is true. */
export const deleteHistory = (
  target: { ids: string[] } | { filter: Partial<HistoryFilter> },
  deleteFiles: boolean,
) =>
  api<HistoryDeleteResult>("/api/v1/history", {
    method: "DELETE",
    // The server takes the kinds of a filter as a list.
    body: {
      ...("filter" in target
        ? {
            filter: {
              ...target.filter,
              kind: target.filter.kind ? [target.filter.kind] : undefined,
            },
          }
        : target),
      delete_files: deleteFiles,
    },
  });

/** Queues failed jobs again; files kept from the failed run are re-used. */
export const retryJobs = (ids: string[]) =>
  api<BulkResponse>("/api/v1/jobs/bulk", {
    method: "POST",
    body: { ids, action: "retry" },
  });

const bulk = (action: string) => (ids: string[]) =>
  api<BulkResponse>("/api/v1/jobs/bulk", {
    method: "POST",
    body: { ids, action },
  });

/** Turns failed jobs into completed ones by hand; their files stay where they are. */
export const markCompletedJobs = bulk("mark_completed");
/** Moves finished jobs into the archive, and back. */
export const archiveJobs = bulk("archive");
export const unarchiveJobs = bulk("unarchive");

// The API answers {categories: [...]}.
export const fetchCategories = () =>
  api<{ categories: Category[] }>("/api/v1/categories").then(
    (r) => r.categories ?? [],
  );

const jobPath = (id: string) => `/api/v1/jobs/${encodeURIComponent(id)}`;

export const fetchJobDetail = (id: string) => api<JobDetail>(jobPath(id));
export const fetchJobLogs = (id: string) => api<JobLogs>(`${jobPath(id)}/logs`);

/** Re-runs post-processing from the retained files; only failed jobs qualify. */
export const reprocessJob = (id: string) =>
  api<Job>(`${jobPath(id)}/postprocess`, { method: "POST" });

export const fetchRetention = () => api<Retention>("/api/v1/history/retention");
export const saveRetention = (r: Retention) =>
  api<Retention>("/api/v1/history/retention", { method: "PUT", body: r });
