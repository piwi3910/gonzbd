import { api } from "../api/client.ts";
import type {
  ArticleMap,
  Healthcheck,
  Job,
  JobExplanation,
  JobFiles,
  JobLogs,
  JobServers,
} from "../api/types.ts";

// One function per call of the job detail screen.

const jobPath = (id: string) => `/api/v1/jobs/${encodeURIComponent(id)}`;

export const fetchFiles = (id: string, limit: number, offset = 0) =>
  api<JobFiles>(`${jobPath(id)}/files?limit=${limit}&offset=${offset}`);

export const fetchArticles = (id: string, buckets: number) =>
  api<ArticleMap>(`${jobPath(id)}/articles?buckets=${buckets}`);

export const fetchJobServers = (id: string) =>
  api<JobServers>(`${jobPath(id)}/servers`);

export const fetchExplain = (id: string) =>
  api<JobExplanation>(`${jobPath(id)}/explain`);

export const fetchLogTail = (id: string, lines: number) =>
  api<JobLogs>(`${jobPath(id)}/logs?tail=${lines}`);

/** The fields PATCH /jobs/{id} changes besides priority and position. */
export interface JobEdit {
  name?: string;
  category?: string;
  password?: string;
  post_process?: number;
  output_dir?: string;
  priority?: number;
  /** An ISO time to pause until, or null to clear the timer. */
  paused_until?: string | null;
  /** Extract while downloading for this job; null follows the category and the default. */
  direct_unpack?: boolean | null;
  /** List the job as completed in the history the SABnzbd clients poll. */
  notify_on_completion?: boolean;
}

export const patchJob = (id: string, edit: JobEdit) =>
  api<Job>(jobPath(id), { method: "PATCH", body: edit });

/** Returns the archive password; the server writes an audit entry. */
export const revealPassword = (id: string) =>
  api<{ job_id: string; password: string }>(`${jobPath(id)}/password/reveal`);

/** What a download retry does (GONZBD-212): articles kept, fetched again, or a full download. */
export interface RetryPlan {
  mode: "resume" | "full";
  articles_total: number;
  articles_kept: number;
  articles_download: number;
  /** The plan in one sentence. */
  text: string;
}

/** A retry's answer: the job, and the plan when the server could read it. */
export type RetryAnswer = Job & { retry?: RetryPlan };

export const retryJob = (id: string, mode: "download" | "postprocess") =>
  api<RetryAnswer>(`${jobPath(id)}/retry`, { method: "POST", body: { mode } });

export const runHealthcheck = (id: string) =>
  api<Healthcheck>(`${jobPath(id)}/healthcheck`, { method: "POST" });
