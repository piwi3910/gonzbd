import { api } from "../api/client.ts";
import type { Job, JobDetail, JobList, Status, SubmitResult } from "../api/types.ts";

// One function per queue operation, each a single API call. The views refetch
// afterwards so the shown state is what the server holds, not a guess.

const jobPath = (id: string) => `/api/v1/jobs/${encodeURIComponent(id)}`;

export const pauseJob = (id: string) => api<Job>(`${jobPath(id)}/pause`, { method: "POST" });
export const resumeJob = (id: string) => api<Job>(`${jobPath(id)}/resume`, { method: "POST" });

export const cancelJob = (id: string, deleteData: boolean) =>
  api<Job>(`${jobPath(id)}/cancel?delete_data=${deleteData}`, { method: "POST" });

/** Moves the job to a zero-based queue position. */
export const moveJob = (id: string, position: number) =>
  api<Job>(jobPath(id), { method: "PATCH", body: { position } });

export const setPriority = (id: string, priority: number) =>
  api<Job>(jobPath(id), { method: "PATCH", body: { priority } });

export const getJobDetail = (id: string) => api<JobDetail>(jobPath(id));

export const fetchQueue = (limit: number, offset: number) =>
  api<JobList>(`/api/v1/queue?limit=${limit}&offset=${offset}`);

export const fetchFailed = (limit: number) =>
  api<JobList>(`/api/v1/history?state=failed&limit=${limit}`);

export function uploadNzbs(files: File[]) {
  const form = new FormData();
  for (const f of files) form.append("nzb", f, f.name);
  return api<SubmitResult>("/api/v1/jobs", { method: "POST", body: form });
}

export const fetchStatus = () => api<Status>("/api/v1/status");

export const setDownloadsPaused = (paused: boolean) =>
  api<Status>("/api/v1/status", { method: "PUT", body: { downloads_paused: paused } });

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
  { value: -1, label: "Low" },
  { value: 0, label: "Normal" },
  { value: 1, label: "High" },
  { value: 2, label: "Force" },
];
