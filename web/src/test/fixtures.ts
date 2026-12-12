import type { QueueJob, QueueSummary } from "../api/types.ts";

/** A queue entry as GET /api/v1/queue returns it. */
export const queueJob = (
  id: string,
  over: Partial<QueueJob> = {},
): QueueJob => ({
  id,
  name: `Show ${id}`,
  category: "tv",
  priority: 0,
  state: "queued",
  bytes: 1000,
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
  position: 0,
  bytes_done: 0,
  bytes_total: 1000,
  progress: 0,
  speed: 0,
  eta_seconds: null,
  stage: "",
  stage_progress: 0,
  files_total: 0,
  files_done: 0,
  needs_space_bytes: 0,
  ...over,
});

/** A page of the queue; positions follow the order given. */
export const queueList = (jobs: QueueJob[], total = jobs.length) => ({
  total,
  limit: 50,
  offset: 0,
  jobs: jobs.map((j, i) => ({ ...j, position: i })),
});

export const queueSummary = (
  over: Partial<QueueSummary> = {},
): QueueSummary => ({
  counts: {
    submitted: 0,
    fetching_nzb: 0,
    queued: 1,
    downloading: 1,
    verifying: 0,
    repairing: 0,
    extracting: 0,
    finalizing: 0,
    paused: 1,
    waiting_for_space: 0,
  },
  total: 3,
  bytes_total: 3000,
  bytes_remaining: 2000,
  bytes_blocked: 500,
  speed: 1024,
  eta_seconds: 120,
  finish_at: "2026-01-01T12:42:00Z",
  active_downloads: 1,
  active_postprocessing: 0,
  downloads_paused: false,
  next_blocked: null,
  ...over,
});

export const idleStatus = {
  downloads_paused: false,
  postprocessing_paused: false,
  bandwidth_limit: 0,
};
