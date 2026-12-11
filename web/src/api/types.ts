// Shapes of the native API (api/openapi.yaml, internal/servers/http.go).

export type JobState =
  | "submitted"
  | "fetching_nzb"
  | "queued"
  | "downloading"
  | "verifying"
  | "repairing"
  | "extracting"
  | "finalizing"
  | "completed"
  | "paused"
  | "waiting_for_space"
  | "failed"
  | "cancelled";

export interface Job {
  id: string;
  name: string;
  category: string;
  priority: number;
  state: JobState;
  explanation?: string;
  bytes: number;
  created_at: string;
  updated_at: string;
}

export interface JobList {
  total: number;
  limit: number;
  offset: number;
  jobs: Job[];
}

export interface SubmitResult {
  ids: string[];
  jobs: Job[];
}

export interface Transition {
  from: string;
  to: string;
  explanation?: string;
  at: string;
}

export interface JobDetail {
  job: Job;
  transitions: Transition[];
}

export interface Category {
  name: string;
  dir: string;
  priority: number;
  post_process: number;
}

export interface StageLog {
  stage: string;
  attempt: number;
  started_at: string;
  finished_at?: string;
  ok: boolean;
  exit_code: number;
  outcome?: string;
  error?: string;
  log: string;
}

export interface JobLogs {
  job_id: string;
  output_path: string;
  stages: StageLog[];
}

export interface Retention {
  history_retention_days: number;
  history_retention_count: number;
}

export interface Status {
  downloads_paused: boolean;
  postprocessing_paused: boolean;
  bandwidth_limit: number;
}

export type Role = "primary" | "fallback";
export type QuotaPeriod = "none" | "daily" | "weekly" | "monthly";

export interface ServerEntry {
  id?: string;
  name: string;
  host: string;
  port: number;
  tls: boolean;
  username: string;
  password: string;
  max_conns: number;
  pipeline_depth: number;
  priority: number;
  role: Role;
  enabled: boolean;
  retention_days: number;
  account: string;
  account_max_conns: number;
  quota_bytes: number;
  quota_period: QuotaPeriod;
  quota_reset_day: number;
}

export interface ServerStats {
  server_id: string;
  bytes: number;
  articles_ok: number;
  articles_missing: number;
  articles_failed: number;
  active_connections: number;
  throughput_bytes_per_sec: number;
  quota_used: number;
  quota_bytes: number;
  next_reset: string;
  /** Present while the server is down: routed around after consecutive connection failures. */
  down?: ServerDown;
}

export interface ServerDown {
  since: string;
  next_retry: string;
  last_error: string;
  consecutive_failures: number;
}

export interface TuningDecision {
  at: string;
  from: number;
  to: number;
  kind: string;
  reason: string;
  goodput_bytes_per_sec: number;
  error_rate: number;
}

/** GET /api/v1/servers/{id}/tuning: connections the tuner uses, newest decision first. */
export interface ServerTuning {
  server_id: string;
  tuned: number;
  ceiling: number;
  override: number | null;
  state: string;
  goodput_bytes_per_sec: number;
  window_seconds: number;
  decisions: TuningDecision[];
}

export interface TestResult {
  ok: boolean;
  stage: string;
  message: string;
  detail?: string;
}
