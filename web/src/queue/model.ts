import type { Job, JobState } from "../api/types.ts";

const TERMINAL: JobState[] = ["completed", "failed", "cancelled"];

/**
 * Folds "jobs" topic snapshots into the visible rows. A snapshot for a job we
 * do not show, or one that left the queue, cannot be placed correctly (order,
 * paging), so it asks for a refetch instead.
 */
export function applyJobUpdates(rows: Job[], updates: Job[]): { rows: Job[]; refetch: boolean } {
  let refetch = false;
  const byId = new Map(rows.map((r) => [r.id, r]));
  for (const u of updates) {
    if (!byId.has(u.id) || TERMINAL.includes(u.state)) refetch = true;
    else byId.set(u.id, u);
  }
  return { rows: rows.map((r) => byId.get(r.id) ?? r), refetch };
}

export const STATE_LABEL: Record<JobState, string> = {
  submitted: "Submitted",
  fetching_nzb: "Fetching NZB",
  queued: "Queued",
  downloading: "Downloading",
  verifying: "Verifying",
  repairing: "Repairing",
  extracting: "Extracting",
  finalizing: "Finalizing",
  completed: "Completed",
  paused: "Paused",
  waiting_for_space: "Waiting for disk space",
  failed: "Failed",
  cancelled: "Cancelled",
};

export const canPause = (s: JobState) =>
  s === "queued" || s === "downloading" || s === "submitted" || s === "fetching_nzb";

export const hasProblem = (s: JobState) => s === "failed" || s === "waiting_for_space";
