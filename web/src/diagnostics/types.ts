// Shapes of GET /api/v1/metrics and the "metrics" event topic
// (internal/metrics Summary) and of the diagnostic benchmark
// (GET/POST /api/v1/diagnostics/benchmark, internal/diagnose).

export interface ArticleSummary {
  ok: number;
  missing: number;
  failed: number;
  retries: number;
  per_sec: number;
  missing_per_sec: number;
}

export interface LocalSummary {
  decode_cpu_percent: number;
  /** What the writer put into files per second, counted per write. */
  write_bytes_per_sec: number;
  write_queue_depth: number;
  write_backlog_bytes: number;
  write_backlog_peak_bytes: number;
  memory_budget_bytes: number;
  memory_in_use_bytes: number;
  /** True when the budget is sized automatically (memory_budget 0). */
  memory_budget_auto: boolean;
  /** What the requests in flight call for; 0 for a fixed budget. */
  memory_budget_wanted_bytes: number;
  /** The most the automatic budget may be (its share of the memory limit). */
  memory_budget_max_bytes: number;
  /** The memory limit the ceiling follows; 0 = unknown. */
  memory_limit_bytes: number;
  write_latency_ms: number;
  checkpoint_latency_ms: number;
  active_downloads: number;
}

export interface ProcessSummary {
  cpu_percent: number;
  worker_cpu_percent: number;
  /** Worker processes running now (absent from older servers). */
  workers_live?: number;
  cpu_cores: number;
  resident_bytes: number;
  go_bytes: number;
  goroutines: number;
  cgroup: boolean;
  uptime_seconds?: number;
  cgroup_cpu_percent: number;
  cgroup_cpu_limit: number;
  cgroup_throttled_sec: number;
  cgroup_memory_bytes: number;
  cgroup_memory_max_bytes: number;
}

export interface ServerSummary {
  id: string;
  name: string;
  enabled: boolean;
  network_bytes_per_sec: number;
  decoded_bytes_per_sec: number;
  network_bytes_total: number;
  active_connections: number;
  idle_connections: number;
  connection_ceiling: number;
  pipeline_depth: number;
  in_flight: number;
  latency_ms: number;
  latency_mean_ms: number;
  latency_p95_ms: number;
  articles_ok: number;
  articles_missing: number;
  articles_failed: number;
  request_errors: number;
  request_reissues: number;
  missing_per_sec: number;
  requests_per_sec: number;
}

export interface StageSummary {
  stage: string;
  runs: number;
  failed: number;
  mean_seconds: number;
  slowest_bucket_seconds: number;
}

export interface APISummary {
  class: string;
  requests: number;
  mean_ms: number;
  p95_ms: number;
  recent_mean_ms: number;
}

export interface MetricsSummary {
  time: string;
  interval_seconds: number;
  decoded_bytes_per_sec: number;
  network_bytes_per_sec: number;
  decoded_bytes_total: number;
  network_bytes_total: number;
  articles: ArticleSummary;
  local: LocalSummary;
  process: ProcessSummary;
  servers: ServerSummary[] | null;
  /** The traffic split by protocol, the source kind of the jobs (GONZBD-223); absent from an older server. */
  protocols?: {
    protocol: string;
    network_bytes_per_sec: number;
    decoded_bytes_per_sec: number;
  }[];
  stages: StageSummary[] | null;
  api: APISummary[] | null;
  events: {
    clients: number;
    batches: number;
    mean_delay_ms: number;
    p95_delay_ms: number;
  };
}

export interface MetricsSnapshot {
  summary: MetricsSummary;
}

export interface Evidence {
  name: string;
  value: number | string;
  unit?: string;
  note?: string;
}

/** The benchmark modes (internal/diagnose). Only full names a bottleneck. */
export type BenchMode = "full" | "provider" | "disk" | "repair";

/** One post-processing stage over the last days (GET /api/v1/diagnostics/stages). */
export interface StageTotal {
  stage: string;
  runs: number;
  failed: number;
  mean_seconds: number;
  /** Publishes that copied across filesystems; set on finalize only. */
  cross_device_copies: number;
}

export interface BenchmarkStatus {
  state: string; // idle, running, done, failed (others are shown as they come)
  mode?: BenchMode;
  started_at?: string;
  finished_at?: string;
  error?: string;
  verdict?: { cause: string; confidence: number | string; uncertainty: string };
  evidence?: Evidence[];
  measurements?: Measurements;
}

interface Estimate {
  bytes_per_sec: number;
  samples: number;
}

/** What the benchmark measured (internal/diagnose Measurements), as far as the screen reads it. */
export interface Measurements {
  network?: {
    raw?: Estimate;
    servers?: {
      id: string;
      name: string;
      connections: number;
      bytes_per_sec: number;
    }[];
  };
  decode?: { multi_core?: Estimate; cores?: number };
  storage?: { write_sync?: Estimate; dir?: string };
  repair?: {
    data_bytes: number;
    bad_slices: number;
    threads: number;
    kernel: string;
    verify_sec: number;
    repair_sec: number;
    bytes_per_sec: number;
  };
  seconds?: number;
}

/** GET /api/v1/diagnostics/verdict (internal/diagnose Bottleneck). */
export type LimitCause = "provider" | "decode" | "disk" | "memory" | "unknown";

export interface VerdictFact {
  name: string;
  label: string;
  value: number;
  unit: "percent" | "bytes_per_sec" | "bytes" | "ms" | "count";
  note?: string;
}

/** A specific observation next to the verdict, with what to do about it. */
export interface VerdictFinding {
  code: string;
  title: string;
  summary: string;
  suggestion: string;
  evidence: VerdictFact[];
}

export interface Verdict {
  cause: LimitCause;
  confidence: number;
  confidence_label: "high" | "medium" | "low";
  title: string;
  summary: string;
  idle: boolean;
  window_seconds: number;
  samples: number;
  scores: Record<string, number>;
  evidence: VerdictFact[];
  findings?: VerdictFinding[];
}
