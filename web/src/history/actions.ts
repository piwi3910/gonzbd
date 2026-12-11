import { api } from "../api/client.ts";
import type {
  Category,
  Job,
  JobDetail,
  JobList,
  JobLogs,
  Retention,
} from "../api/types.ts";

export interface HistoryQuery {
  q: string;
  state: "" | "completed" | "failed" | "cancelled";
  category: string;
  from: string; // YYYY-MM-DD or ""
  to: string;
  limit: number;
  offset: number;
}

export function historyUrl(f: HistoryQuery): string {
  const p = new URLSearchParams();
  if (f.q) p.set("q", f.q);
  if (f.state) p.set("state", f.state);
  if (f.category) p.set("category", f.category);
  if (f.from) p.set("from", f.from);
  if (f.to) p.set("to", f.to);
  p.set("limit", String(f.limit));
  p.set("offset", String(f.offset));
  return `/api/v1/history?${p.toString()}`;
}

export const fetchHistory = (f: HistoryQuery) => api<JobList>(historyUrl(f));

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
