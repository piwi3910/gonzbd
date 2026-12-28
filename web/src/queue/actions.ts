import { t } from "../i18n/index.ts";
import { api } from "../api/client.ts";
import type {
  BulkAction,
  BulkResponse,
  Job,
  JobDetail,
  JobList,
  QueueJob,
  QueueList,
  QueueSummary,
  Status,
  SubmitResult,
} from "../api/types.ts";

// One function per queue operation, each a single API call. The views refetch
// afterwards so the shown state is what the server holds, not a guess.

const jobPath = (id: string) => `/api/v1/jobs/${encodeURIComponent(id)}`;

export const pauseJob = (id: string) =>
  api<Job>(`${jobPath(id)}/pause`, { method: "POST" });
export const resumeJob = (id: string) =>
  api<Job>(`${jobPath(id)}/resume`, { method: "POST" });

export const cancelJob = (id: string, deleteData: boolean) =>
  api<Job>(`${jobPath(id)}/cancel?delete_data=${deleteData}`, {
    method: "POST",
  });

/** Moves the job to a zero-based queue position. */
export const moveJob = (id: string, position: number) =>
  api<Job>(jobPath(id), { method: "PATCH", body: { position } });

export const setPriority = (id: string, priority: number) =>
  api<Job>(jobPath(id), { method: "PATCH", body: { priority } });

/** Limits one job's speed in bytes per second; 0 removes the limit. */
export const setSpeedLimit = (id: string, bytesPerSec: number) =>
  api<Job>(jobPath(id), {
    method: "PATCH",
    body: { speed_limit: bytesPerSec },
  });

export const getJobDetail = (id: string) => api<JobDetail>(jobPath(id));

export const fetchQueue = (limit: number, offset: number) =>
  api<QueueList>(`/api/v1/queue?limit=${limit}&offset=${offset}`);

export interface QueueQuery {
  limit: number;
  offset: number;
  q?: string;
  category?: string;
  states?: string[];
  /** Sort key with a leading "-" for descending. */
  sort?: string;
  /** Only the jobs of one owner: a user's id, or "system" (an admin's filter). */
  owner?: string;
  /** Only the jobs of one protocol (a source kind). */
  kind?: string;
}

export function fetchQueueList(query: QueueQuery) {
  const p = new URLSearchParams({
    limit: String(query.limit),
    offset: String(query.offset),
  });
  if (query.q) p.set("q", query.q);
  if (query.category) p.set("category", query.category);
  if (query.owner) p.set("owner", query.owner);
  if (query.kind) p.set("kind", query.kind);
  if (query.states?.length) p.set("state", query.states.join(","));
  if (query.sort && query.sort !== "position") p.set("sort", query.sort);
  return api<QueueList>(`/api/v1/queue?${p}`);
}

export const fetchSummary = () => api<QueueSummary>("/api/v1/queue/summary");

/** One action for many jobs in one transaction; per-job failures are in the result. */
export const bulkJobs = (
  ids: string[],
  action: BulkAction,
  extra: { value?: number | string; delete_data?: boolean } = {},
) =>
  api<BulkResponse>("/api/v1/jobs/bulk", {
    method: "POST",
    body: { ids, action, ...extra },
  });

/** Starts a job now. A 409 carries the reason in the error message. */
export const forceJob = (id: string) =>
  api<QueueJob>(`${jobPath(id)}/force`, { method: "POST" });

export const putStatus = (update: Partial<Status>) =>
  api<Status>("/api/v1/status", { method: "PUT", body: update });

/** Pauses downloads until `minutes` from now, or until resumed when 0. */
export const pauseForMinutes = (minutes: number) =>
  putStatus(
    minutes > 0
      ? {
          downloads_paused: true,
          pause_until: new Date(Date.now() + minutes * 60_000).toISOString(),
        }
      : { downloads_paused: true },
  );

export const fetchFailed = (limit: number) =>
  api<JobList>(`/api/v1/history?state=failed&limit=${limit}`);

export function uploadNzbs(files: File[]) {
  const form = new FormData();
  for (const f of files) form.append("nzb", f, f.name);
  return api<SubmitResult>("/api/v1/jobs", { method: "POST", body: form });
}

export const fetchStatus = () => api<Status>("/api/v1/status");

export const setDownloadsPaused = (paused: boolean) =>
  api<Status>("/api/v1/status", {
    method: "PUT",
    body: { downloads_paused: paused },
  });

/** Target positions for the four move buttons. */
export function moveTarget(
  where: "top" | "up" | "down" | "bottom",
  index: number,
  total: number,
): number {
  switch (where) {
    case "top":
      return 0;
    case "up":
      return Math.max(0, index - 1);
    case "down":
      return Math.min(total - 1, index + 1);
    case "bottom":
      return Math.max(0, total - 1);
  }
}

export const PRIORITIES = [
  {
    value: -1,
    get label() {
      return t("queue.priority.low");
    },
  },
  {
    value: 0,
    get label() {
      return t("queue.priority.normal");
    },
  },
  {
    value: 1,
    get label() {
      return t("queue.priority.high");
    },
  },
  {
    value: 2,
    get label() {
      return t("queue.priority.force");
    },
  },
];
