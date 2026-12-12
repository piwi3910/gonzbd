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
  write_queue_depth: number;
  write_backlog_bytes: number;
  write_backlog_peak_bytes: number;
  memory_budget_bytes: number;
  memory_in_use_bytes: number;
  write_latency_ms: number;
  checkpoint_latency_ms: number;
  active_downloads: number;
}

export interface ProcessSummary {
  cpu_percent: number;
  worker_cpu_percent: number;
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

export interface BenchmarkStatus {
  state: string; // idle, running, done, failed (others are shown as they come)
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
}
