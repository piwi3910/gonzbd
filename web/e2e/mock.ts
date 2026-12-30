import type { Page, Route } from "@playwright/test";
import { activityRoute } from "./activity-mock.ts";
import { createInstanceMock } from "./instance-mock.ts";
import { jobProgress, jobRoute, jobSettings } from "./job-mock.ts";
import { createHealthMock } from "./health-mock.ts";
import { createPrefsMock } from "./prefs-mock.ts";
import { hoursRoute, resetHoursMock } from "./hours-mock.ts";
import { resetScheduleMock, scheduleRoute } from "./schedule-mock.ts";
import { destinationsRoute } from "./destinations-mock.ts";
import { settingsRoute } from "./settings-mock.ts";
import { settings137Route } from "./settings137-mock.ts";
import {
  addForecast,
  forecastRoute,
  resetForecastMock,
} from "./forecast-mock.ts";
import { statsRoute } from "./stats-mock.ts";
import { sessionUser, usersRoute } from "./users-mock.ts";
import {
  ownerOrderState,
  quotaRoute,
  resetQuotaMock,
  setOwnerOrder,
} from "./quota-mock.ts";
import { indexersRoute, resetIndexersMock } from "./indexers-mock.ts";
import {
  passwordSourcesRoute,
  resetPasswordSourcesMock,
} from "./password-sources-mock.ts";
import { pluginsRoute, resetPluginsMock } from "./plugin-manager-mock.ts";
import { resetRssMock, rssRoute } from "./rss-mock.ts";
import { resetSortingMock, sortingRoute } from "./sorting-mock.ts";
import { resetWebhooksMock, webhooksRoute } from "./webhooks-mock.ts";

// Fixtures and an API mock for the browser tests. Everything under /api/ is
// answered here; an unexpected route fails loudly with 404.

export type SessionKind =
  "authenticated" | "signedOut" | "setup" | "viewer" | "user";

const job = (id: string, over: Record<string, unknown>) => ({
  id,
  name: `Example.Show.S01E0${id}.1080p.WEB-DL`,
  category: "tv",
  priority: 0,
  state: "queued",
  explanation: "",
  bytes: 4_500_000_000,
  created_at: "2026-05-01T10:00:00Z",
  updated_at: "2026-05-01T10:00:00Z",
  ...over,
});

// The queue entries carry the live progress fields of GET /api/v1/queue.
const withProgress = (
  j: ReturnType<typeof job>,
  position: number,
  over: Record<string, unknown> = {},
) => ({
  ...j,
  position,
  bytes_done: 0,
  bytes_total: j.bytes,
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

export const queueJobs = [
  withProgress(job("1", { state: "downloading", source_kind: "nzb" }), 0, {
    bytes_done: 1_800_000_000,
    progress: 0.4,
    speed: 41_943_040,
    eta_seconds: 64,
    stage: "download",
    files_total: 96,
    files_done: 38,
    health: { ok: 2560, missing: 14, recoverable: 14 },
  }),
  withProgress(
    job("2", { state: "paused", priority: 1, source_kind: "torrent" }),
    1,
    {
      bytes_done: 900_000_000,
      progress: 0.2,
      // GONZBD-203: the forecast in the queue list, for doubtful and unlikely jobs only.
      forecast: {
        class: "unlikely",
        reason: { code: "par2_none", severity: "bad" },
      },
    },
  ),
  withProgress(
    job("3", { state: "queued", category: "movies", source_kind: "debrid" }),
    2,
    {
      forecast: {
        class: "doubtful",
        reason: {
          code: "par2_short",
          severity: "bad",
          params: { coverage_pct: 8, missing_pct: 12 },
        },
      },
    },
  ),
  withProgress(
    job("4", {
      state: "waiting_for_space",
      source_kind: "http",
      explanation:
        "There is not enough free disk space in the incomplete folder. Free some space and the download continues.",
    }),
    3,
    { needs_space_bytes: 31_000_000_000 },
  ),
  withProgress(job("5", { state: "repairing", source_kind: "remote" }), 4, {
    bytes_done: 4_500_000_000,
    progress: 1,
    stage: "repair",
    stage_progress: 0.64,
  }),
];

export const queueSummary = {
  counts: {
    submitted: 0,
    fetching_nzb: 0,
    queued: 1,
    downloading: 1,
    verifying: 0,
    repairing: 1,
    extracting: 0,
    finalizing: 0,
    paused: 1,
    waiting_for_space: 1,
  },
  total: 5,
  bytes_total: 22_500_000_000,
  bytes_remaining: 15_000_000_000,
  bytes_blocked: 5_400_000_000,
  speed: 41_943_040,
  eta_seconds: 357,
  finish_at: "2026-05-01T12:06:00Z",
  active_downloads: 1,
  active_postprocessing: 1,
  downloads_paused: false,
  next_blocked: null,
};

const GIB = 1024 ** 3;

export const storageInfo = {
  dirs: [
    {
      role: "incomplete",
      path: "/downloads/incomplete",
      min_free_bytes: 41 * GIB,
      free_bytes: 61 * GIB,
      total_bytes: 512 * GIB,
      volume: "incomplete",
      projected_need_bytes: 186 * GIB,
      pause_threshold_bytes: 41 * GIB,
    },
    {
      role: "complete",
      path: "/downloads/complete",
      min_free_bytes: 0,
      free_bytes: 3000 * GIB,
      total_bytes: 8192 * GIB,
      volume: "complete",
      projected_need_bytes: 0,
      pause_threshold_bytes: 0,
    },
    {
      role: "state",
      path: "/config",
      min_free_bytes: 0,
      free_bytes: 17 * GIB,
      total_bytes: 20 * GIB,
      volume: "state",
      projected_need_bytes: 0,
      pause_threshold_bytes: 0,
    },
  ],
  volumes: [
    {
      id: "incomplete",
      roles: ["incomplete"],
      free_bytes: 61 * GIB,
      pause_threshold_bytes: 41 * GIB,
      projected_need_bytes: 186 * GIB,
      intake_paused: false,
    },
  ],
};

/** GET /api/v1/storage/settings (GONZBD-153): the values of the SettingsStorage artboard. */
export const storageSettings = {
  settings: {
    incomplete_dir: "/downloads/incomplete",
    complete_dir: "/downloads/complete",
    min_free_bytes: 0,
    min_free_percent: 8,
    min_free_complete_bytes: GIB,
    reserve_factor: 1.1,
    orphan_scan: true,
    orphan_cleanup: false,
    file_owner: "1000:1000",
    file_mode: "0664",
    unimported_after_minutes: 120,
  },
  defaults: {
    incomplete_dir: "/downloads/incomplete",
    complete_dir: "/downloads/complete",
    min_free_bytes: GIB,
    min_free_percent: 0,
    min_free_complete_bytes: GIB,
    reserve_factor: 1.1,
    orphan_scan: false,
    orphan_cleanup: false,
    file_owner: "",
    file_mode: "",
    unimported_after_minutes: 120,
  },
  previous_incomplete: [],
  ownership: { can_change_owner: true, runs_as: "1000:1000" },
  orphans: { found: 0, bytes: 0 },
};

/** The intake state of GET /api/v1/storage while a folder is nearly full (States artboard). */
export const intakePaused = {
  paused: true,
  waived: false,
  path: "/downloads/incomplete",
  role: "incomplete",
  free_bytes: 40 * GIB,
  total_bytes: 512 * GIB,
  used_percent: 92,
  threshold_bytes: 61 * GIB,
  needed_bytes: 41 * GIB,
  orphan_bytes: 18 * GIB,
  orphan_count: 2,
};

export const storageForecast = {
  start: "2026-05-01T12:00:00Z",
  step_seconds: 60,
  horizon_seconds: 5400,
  speed_bytes_per_sec: 41_943_040,
  volumes: [
    {
      ...storageInfo.volumes[0],
      free_series: [61, 55, 49, 44, 47, 58, 66, 72, 80, 88].map((g) => g * GIB),
      crosses_at: "2026-05-01T12:30:00Z",
    },
  ],
};

const MIB = 1024 * 1024;
const wave = [
  62, 70, 74, 81, 79, 86, 90, 88, 92, 97, 94, 89, 85, 87, 91, 88, 86, 84, 86,
  87,
];
export const metricsSeries = {
  start: "2026-05-01T11:00:00Z",
  window_seconds: 3600,
  step_seconds: 180,
  points: wave.length,
  network_bytes_per_sec: wave.map((v) => v * MIB),
  decoded_bytes_per_sec: wave.map((v) => Math.round(v * 0.968 * MIB)),
  connections: wave.map((v) => Math.round(v * 1.2)),
  // Resource columns of the Diagnostics chart: percent of one core, resident bytes, write backlog.
  cpu_percent: wave.map((v) => Math.round(v * 1.6)),
  worker_cpu_percent: wave.map((v, i) => (i < 6 ? 8 : Math.round(v * 0.7))),
  memory_bytes: wave.map((v) => Math.round((0.9 + v / 400) * 1024 * MIB)),
  write_backlog_bytes: wave.map((v) => Math.round(v * 0.12 * MIB)),
};

/** GET /api/v1/diagnostics/verdict. */
export const verdictBody = {
  cause: "provider",
  confidence: 0.62,
  confidence_label: "medium",
  title: "Likely limit: provider throughput",
  summary:
    "Connections are 92% used while decode CPU sits at 31% and the write backlog is 1% of the memory budget. Local decoding and storage have headroom, so the provider side limits the rate. Evidence is medium (5 min window).",
  idle: false,
  window_seconds: 300,
  samples: 30,
  scores: { provider: 0.62, decode: 0.1, disk: 0, memory: 0 },
  findings: [
    {
      code: "budget_limited",
      title: "The buffer budget limits the download",
      summary:
        "Buffers are 99% full while only 49% of the connections are in use. The automatic budget is at its ceiling of 1.0 GiB (a share of the memory limit of 4.0 GiB), and the requests in flight call for 1.5 GiB.",
      suggestion:
        "Raise the container's memory limit so the automatic budget can grow, or set memory_budget (GONZO_MEMORY_BUDGET) to a fixed size of at least 1.5 GiB if the container has the memory to spare.",
      evidence: [],
    },
  ],
  evidence: [
    {
      name: "network",
      label: "Network",
      value: 91_000_000,
      unit: "bytes_per_sec",
      note: "mean over the window",
    },
    {
      name: "connections_active",
      label: "Active connections",
      value: 103,
      unit: "count",
      note: "mean over the window",
    },
    {
      name: "decode_cpu",
      label: "Decode CPU",
      value: 31,
      unit: "percent",
      note: "share of all cores, latest sample",
    },
    {
      name: "write_latency",
      label: "Write latency",
      value: 3,
      unit: "ms",
      note: "mean, latest sample",
    },
  ],
};

export const orphans = [
  {
    path: "/downloads/incomplete/old-job",
    role: "incomplete",
    kind: "dir",
    bytes: 2 * GIB,
    reason: "no job owns this directory",
  },
  {
    path: "/tmp/.gonzo-stage-3",
    role: "temp",
    kind: "dir",
    bytes: 512 * 1024 ** 2,
    reason: "left behind by an interrupted publish",
  },
];

export const failedJobs = [
  job("9", {
    state: "failed",
    name: "Another.Show.S02E05.720p",
    explanation:
      "Too many articles are missing on your servers, so the files cannot be repaired.",
    updated_at: "2026-05-01T09:00:00Z",
  }),
];

export const completedJobs = [
  job("20", {
    state: "completed",
    name: "Finished.Movie.2025.2160p",
    category: "movies",
    updated_at: "2026-05-01T11:00:00Z",
  }),
  job("21", {
    state: "cancelled",
    name: "Cancelled.Show.S01E01",
    updated_at: "2026-05-01T10:30:00Z",
  }),
];

// History rows add the outcome, timings, output path and failure details of
// GET /api/v1/history on top of the job fields.
export const historyRows = [
  {
    ...completedJobs[0]!,
    outcome: "completed",
    source_kind: "torrent",
    download_seconds: 540,
    postprocess_seconds: 122,
    output_path: "/data/complete/movies/Finished.Movie.2025.2160p",
    failure: null,
    reported_to: "Radarr",
    cost: null,
    // What its servers delivered: a little less than the size.
    downloaded_bytes: 4_410_000_000,
    // GONZBD-261: its folder is still in place and no app picked it up.
    not_imported: true,
  },
  {
    ...failedJobs[0]!,
    bytes: 9_448_928_051,
    source_kind: "nzb",
    outcome: "failed",
    download_seconds: 375,
    postprocess_seconds: 0,
    output_path: "",
    reported_to: "Sonarr",
    cost: null,
    // 8.6 of 8.8 GiB had arrived and the files are still in the incomplete folder.
    downloaded_bytes: 9_234_179_072,
    kept: {
      dir: "/downloads/incomplete/job_01JF8PN2B9QX",
      files: 41,
      bytes: 9_234_179_072,
    },
    failure: {
      stage: "repair",
      reason:
        "Too many articles are missing on your servers, so the files cannot be repaired.",
      code: "repair_insufficient",
      detail: {
        code: "repair.insufficient",
        params: { bad: 1214, available: 1000, short: 214 },
        text: "1214 blocks are damaged or missing but only 1000 recovery blocks exist",
      },
      short_blocks: 214,
      missing_by_server: [
        { server: "Primary provider", missing: 31, total: 1000, percent: 3.1 },
        { server: "Backup block", missing: 34, total: 1000, percent: 3.4 },
      ],
    },
  },
  {
    ...completedJobs[1]!,
    outcome: "cancelled",
    source_kind: "http",
    download_seconds: 0,
    postprocess_seconds: 0,
    output_path: "",
    failure: null,
    reported_to: "",
    downloaded_bytes: 0,
  },
];

// The history archive (GONZBD-189): jobs older than the archive age. The
// list returns these for archived=true and leaves them out otherwise.
export const archivedRows = [
  {
    ...completedJobs[0]!,
    id: "job_archived_1",
    name: "Old.Show.S01E01.1080p",
    category: "tv",
    outcome: "completed",
    download_seconds: 612,
    postprocess_seconds: 95,
    output_path: "/data/complete/tv/Old.Show.S01E01.1080p",
    failure: null,
    reported_to: "Sonarr",
    cost: null,
    downloaded_bytes: 2_100_000_000,
    archived: true,
    updated_at: "2026-09-02T18:20:00Z",
  },
  {
    ...failedJobs[0]!,
    id: "job_archived_2",
    name: "Old.Film.2019.720p",
    category: "movies",
    bytes: 4_300_000_000,
    outcome: "failed",
    download_seconds: 120,
    postprocess_seconds: 0,
    output_path: "",
    reported_to: "Radarr",
    cost: null,
    downloaded_bytes: 1_000_000_000,
    failure: {
      stage: "download",
      reason: "41 of 5200 articles are missing on all servers.",
      code: "articles_missing",
      short_blocks: 0,
      missing_by_server: [],
    },
    archived: true,
    updated_at: "2026-08-14T07:05:00Z",
  },
];

export const archiveSummary = {
  ...{
    completed: 1,
    failed: 1,
    cancelled: 0,
    total: 2,
    repaired: 0,
    success_rate: 50,
    median_done_seconds: 707,
    median_download_seconds: 612,
    median_postprocess_seconds: 95,
    bytes_delivered: 2_100_000_000,
    bytes_per_day: 0,
    previous: null,
    daily: [],
  },
};

export const historySummary = {
  completed: 1261,
  failed: 23,
  cancelled: 4,
  total: 1288,
  repaired: 12,
  success_rate: 98.2,
  median_done_seconds: 840,
  median_download_seconds: 540,
  median_postprocess_seconds: 300,
  bytes_delivered: 10_774_000_000_000,
  bytes_per_day: 350_000_000_000,
  previous: { completed: 1200, failed: 32, cancelled: 3 },
  daily: [38, 41, 44, 40, 46, 39, 42, 45, 48, 48].map((completed, i) => ({
    day: `2026-12-0${i + 1 > 9 ? 9 : i + 1}`,
    completed,
    failed: i % 3,
  })),
};

export const categories = [
  { name: "tv", dir: "tv", priority: 0, post_process: 3 },
  { name: "movies", dir: "movies", priority: 0, post_process: 3 },
];

export const servers = [
  {
    id: "s1",
    name: "Primary provider",
    host: "news.provider.example",
    port: 563,
    tls: true,
    username: "user",
    password: "********",
    max_conns: 30,
    pipeline_depth: 4,
    priority: 0,
    role: "primary",
    enabled: true,
    retention_days: 4000,
    account_id: "a1",
    account: "acme",
    account_max_conns: 40,
    quota_bytes: 1_099_511_627_776,
    quota_period: "monthly",
    quota_reset_day: 1,
    cost: { amount: 9, currency: "USD", per: "month" },
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-01-01T00:00:00Z",
  },
  {
    id: "s2",
    name: "Backup block",
    host: "backup.example.net",
    port: 119,
    tls: false,
    username: "",
    password: "",
    max_conns: 8,
    pipeline_depth: 1,
    priority: 5,
    role: "fallback",
    enabled: true,
    retention_days: 0,
    account_id: "",
    account: "",
    account_max_conns: 0,
    quota_bytes: 500 * GIB,
    quota_period: "block",
    quota_reset_day: 0,
    cost: { amount: 15.5, currency: "USD", per: "block" },
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-01-01T00:00:00Z",
  },
];

export const accounts = [
  { id: "a1", name: "acme", max_conns: 40, members: ["s1"], in_use: 28 },
];

const tuning = (id: string) => ({
  server_id: id,
  tuned: 24,
  ceiling: 30,
  override: null,
  mode: "auto",
  state: "holding",
  goodput_bytes_per_sec: 52_428_800,
  window_seconds: 60,
  decisions: [
    {
      at: "2026-05-01T12:04:10Z",
      from: 24,
      to: 24,
      kind: "probe",
      reason: "Goodput flat within 2% over 60 s",
      goodput_bytes_per_sec: 52_428_800,
      error_rate: 0,
    },
    {
      at: "2026-05-01T12:03:10Z",
      from: 20,
      to: 24,
      kind: "ramp",
      reason: "+4 conns raised goodput 6.8%",
      goodput_bytes_per_sec: 50_331_648,
      error_rate: 0,
    },
    {
      at: "2026-05-01T12:01:10Z",
      from: 28,
      to: 20,
      kind: "backoff",
      reason: "Error rate 2.1% above 1% limit",
      goodput_bytes_per_sec: 41_943_040,
      error_rate: 0.021,
    },
  ],
});

const forecast = (id: string) => ({
  server_id: id,
  quota_bytes: id === "s1" ? 1_099_511_627_776 : 500 * GIB,
  quota_period: id === "s1" ? "monthly" : "block",
  used_bytes: id === "s1" ? 300_000_000_000 : 412 * GIB,
  remaining_bytes: id === "s1" ? 799_511_627_776 : 88 * GIB,
  daily_rate_bytes: 10 * GIB,
  days_left: id === "s1" ? 74.5 : 8.8,
  run_out_date: id === "s1" ? "2026-07-20" : "2026-05-10",
  next_reset: id === "s1" ? "2026-06-01T00:00:00Z" : null,
  resets_before_run_out: id === "s1",
});

const stats = (id: string) => ({
  server_id: id,
  bytes: 123_456_789_012,
  articles_ok: 1_234_567,
  articles_missing: 321,
  articles_failed: 12,
  active_connections: id === "s1" ? 28 : 0,
  throughput_bytes_per_sec: id === "s1" ? 52_428_800 : 0,
  quota_used: id === "s1" ? 300_000_000_000 : 412 * GIB,
  quota_bytes: id === "s1" ? 1_099_511_627_776 : 500 * GIB,
  next_reset: "2026-06-01T00:00:00Z",
  latency_p95_ms: id === "s1" ? 38 : 0,
  bytes_today: id === "s1" ? 12_345_678_901 : 0,
  missing_rate: id === "s1" ? 0.0004 : 0,
  recovered_articles: id === "s1" ? 8 : 0,
  ...(id === "s2"
    ? {
        down: {
          since: "2026-05-01T10:00:00Z",
          next_retry: "2099-01-01T00:00:00Z",
          last_error: "dial tcp: connection refused",
          consecutive_failures: 7,
        },
      }
    : {}),
});

const progress = {
  JobID: "1",
  BytesDone: 1_800_000_000,
  BytesTotal: 4_500_000_000,
  DecodedBytes: 1_700_000_000,
  Speed: 41_943_040,
  ArticlesTotal: 6400,
  ArticlesOK: 2560,
  ArticlesMissing: 14,
  ArticlesFailed: 2,
  ETA: 64_000_000_000,
  Waiting: false,
  Paused: false,
};

export const metricsSummary = {
  time: "2026-05-01T12:00:00Z",
  interval_seconds: 2,
  decoded_bytes_per_sec: 41_943_040,
  network_bytes_per_sec: 44_040_192,
  decoded_bytes_total: 52_428_800_000,
  network_bytes_total: 55_000_000_000,
  articles: {
    ok: 120000,
    missing: 321,
    failed: 12,
    retries: 40,
    per_sec: 110.5,
    missing_per_sec: 0.5,
  },
  local: {
    decode_cpu_percent: 38.5,
    write_bytes_per_sec: 36 * MIB,
    write_queue_depth: 3,
    write_backlog_bytes: 1_800_000,
    write_backlog_peak_bytes: 9_000_000,
    memory_budget_bytes: 268_435_456,
    memory_in_use_bytes: 31_457_280,
    memory_budget_auto: true,
    memory_budget_wanted_bytes: 104_857_600,
    memory_budget_max_bytes: 536_870_912,
    memory_limit_bytes: 2_147_483_648,
    write_latency_ms: 0.4,
    checkpoint_latency_ms: 3.2,
    active_downloads: 1,
  },
  process: {
    cpu_percent: 85,
    worker_cpu_percent: 0,
    cpu_cores: 8,
    resident_bytes: 150_000_000,
    go_bytes: 120_000_000,
    goroutines: 90,
    cgroup: true,
    cgroup_cpu_percent: 92,
    cgroup_cpu_limit: 4,
    cgroup_throttled_sec: 1.5,
    uptime_seconds: 6 * 86400 + 4 * 3600,
    cgroup_memory_bytes: 400_000_000,
    cgroup_memory_max_bytes: 2_147_483_648,
  },
  servers: [
    {
      id: "s1",
      name: "Primary provider",
      enabled: true,
      network_bytes_per_sec: 44_040_192,
      decoded_bytes_per_sec: 41_943_040,
      network_bytes_total: 55_000_000_000,
      active_connections: 28,
      idle_connections: 2,
      connection_ceiling: 30,
      pipeline_depth: 4,
      in_flight: 90,
      latency_ms: 38,
      latency_mean_ms: 41,
      latency_p95_ms: 100,
      articles_ok: 120000,
      articles_missing: 321,
      articles_failed: 12,
      request_errors: 3,
      request_reissues: 1,
      missing_per_sec: 0.5,
      requests_per_sec: 110,
    },
    {
      id: "s2",
      name: "Backup block",
      enabled: false,
      network_bytes_per_sec: 0,
      decoded_bytes_per_sec: 0,
      network_bytes_total: 0,
      active_connections: 0,
      idle_connections: 0,
      connection_ceiling: 8,
      pipeline_depth: 1,
      in_flight: 0,
      latency_ms: 0,
      latency_mean_ms: 0,
      latency_p95_ms: 0,
      articles_ok: 0,
      articles_missing: 0,
      articles_failed: 0,
      request_errors: 0,
      request_reissues: 0,
      missing_per_sec: 0,
      requests_per_sec: 0,
    },
  ],
  stages: [
    {
      stage: "verify",
      runs: 12,
      failed: 0,
      mean_seconds: 4.2,
      slowest_bucket_seconds: 15,
    },
    {
      stage: "extract",
      runs: 10,
      failed: 1,
      mean_seconds: 38,
      slowest_bucket_seconds: 300,
    },
  ],
  api: [
    {
      class: "native_api",
      requests: 900,
      mean_ms: 2.1,
      p95_ms: 10,
      recent_mean_ms: 1.8,
    },
    {
      class: "sabnzbd_api",
      requests: 300,
      mean_ms: 3.5,
      p95_ms: 25,
      recent_mean_ms: 0,
    },
  ],
  events: { clients: 1, batches: 5000, mean_delay_ms: 120, p95_delay_ms: 250 },
};

export const benchmarkReport = {
  state: "done",
  started_at: "2026-05-01T12:00:00Z",
  finished_at: "2026-05-01T12:00:20Z",
  verdict: {
    cause: "network_limited",
    confidence: 0.7,
    uncertainty:
      "Only one server was tested, so a provider-side per-connection cap cannot be told apart from a slow link.",
  },
  evidence: [
    {
      name: "network_throughput",
      value: 41.9,
      unit: "MB/s",
      note: "Bytes received per second from the server under test.",
    },
    {
      name: "decode_headroom",
      value: 1850,
      unit: "MB/s",
      note: "How fast this machine can decode with no network.",
    },
    {
      name: "storage_write",
      value: 920,
      unit: "MB/s",
      note: "Sequential write speed of the incomplete folder.",
    },
  ],
  measurements: {
    network: {
      raw: { bytes_per_sec: 100 * MIB, samples: 24 },
      servers: [
        {
          id: "s1",
          name: "Alpha EU",
          connections: 60,
          bytes_per_sec: 100 * MIB,
        },
      ],
    },
    decode: {
      multi_core: { bytes_per_sec: 1850 * MIB, samples: 24 },
      cores: 4,
    },
    storage: {
      write_sync: { bytes_per_sec: 612 * MIB, samples: 24 },
      dir: "/downloads/incomplete",
    },
  },
};

export interface Recorded {
  method: string;
  path: string;
  search: string;
  body: string | null;
}

const json = (route: Route, body: unknown, status = 200) =>
  route.fulfill({
    status,
    contentType: "application/json",
    body: JSON.stringify(body),
  });

/** Installs the API mock. Returns the list of state-changing requests seen. */
export async function mockApi(
  page: Page,
  kind: SessionKind = "authenticated",
): Promise<Recorded[]> {
  const writes: Recorded[] = [];
  resetScheduleMock();
  resetQuotaMock();
  resetHoursMock();
  resetForecastMock();
  resetWebhooksMock();
  resetRssMock();
  resetIndexersMock();
  resetPasswordSourcesMock();
  resetPluginsMock();
  resetSortingMock();
  const prefsRoute = createPrefsMock(); // GONZBD-140
  const healthRoute = createHealthMock(); // GONZBD-195
  const instanceRoute = createInstanceMock(); // GONZBD-154
  // The folders of the folder browser (GET and POST /api/v1/fs/dirs), per test.
  const fsTree: Record<string, string[]> = {
    "/": ["backups", "data", "downloads", "lost+found", "var"],
    "/downloads": ["incomplete"],
    "/downloads/incomplete": [],
    "/data": ["media", "usenet"],
    "/data/media": ["movies", "tv"],
    "/data/usenet": ["complete", "incomplete"],
    "/data/usenet/complete": ["movies", "software", "tv"],
    "/data/usenet/incomplete": [],
    "/data/usenet/complete/movies": [],
    "/data/usenet/complete/software": [],
    "/data/usenet/complete/tv": [],
  };
  await page.route("**/api/**", async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    const path = url.pathname;
    const method = req.method();
    if (method !== "GET") {
      writes.push({ method, path, search: url.search, body: req.postData() });
    }
    const allowances = quotaRoute(method, path, req.postData());
    if (allowances) return json(route, allowances.body, allowances.status);
    const people = usersRoute(method, path);
    if (people) return json(route, people.body, people.status);
    const dests = destinationsRoute(method, path, req.postData());
    if (dests) return json(route, dests.body, dests.status);
    const panes = settings137Route(method, path, req.postData());
    if (panes) return json(route, panes.body, panes.status);
    const pwSources = passwordSourcesRoute(method, path, req.postData());
    if (pwSources) return json(route, pwSources.body, pwSources.status);
    const hooks = webhooksRoute(method, path, req.postData());
    if (hooks) return json(route, hooks.body, hooks.status);
    const feedsReply = rssRoute(method, path, req.postData());
    if (feedsReply) return json(route, feedsReply.body, feedsReply.status);
    const indexed = indexersRoute(method, path, req.postData());
    if (indexed) return json(route, indexed.body, indexed.status);
    const plugged = pluginsRoute(method, path);
    if (plugged) return json(route, plugged.body, plugged.status);
    const sorted = sortingRoute(method, path, req.postData());
    if (sorted) return json(route, sorted.body, sorted.status);
    const instance = instanceRoute(method, path, req.postData());
    if (instance) return json(route, instance.body, instance.status);
    const healthReply = healthRoute(method, path, req.postData());
    if (healthReply) return json(route, healthReply.body, healthReply.status);
    const prefsReply = prefsRoute(method, path, url, req.postData());
    if (prefsReply) return json(route, prefsReply.body, prefsReply.status);
    switch (`${method} ${path}`) {
      case "GET /api/v1/auth/session":
        return json(route, {
          authenticated:
            kind === "authenticated" || kind === "viewer" || kind === "user",
          setupRequired: kind === "setup",
          username:
            kind === "authenticated"
              ? "Pascal"
              : kind === "viewer"
                ? "Lhams"
                : kind === "user"
                  ? "Alice"
                  : "",
          csrfToken:
            kind === "authenticated" || kind === "viewer" || kind === "user"
              ? "csrf-token"
              : "",
          ...sessionUser,
          ...(kind === "viewer" ? { role: "viewer", userId: 2 } : {}),
          ...(kind === "user" ? { role: "user", userId: 4 } : {}),
          ...(kind === "signedOut" || kind === "setup"
            ? { role: "", userId: 0 }
            : {}),
        });
      case "GET /api/v1/queue": {
        const wanted = url.searchParams.get("state")?.split(",");
        const text = (url.searchParams.get("q") ?? "").toLowerCase();
        const kind = url.searchParams.get("kind");
        const jobs = queueJobs
          .filter((j) => !wanted || wanted.includes(j.state))
          .filter((j) => !text || j.name.toLowerCase().includes(text))
          .filter((j) => !kind || j.source_kind === kind);
        return json(route, {
          total: jobs.length,
          limit: 50,
          offset: 0,
          jobs,
          owners: [],
          kinds: ["nzb", "http", "remote", "debrid", "torrent"],
        });
      }
      case "GET /api/v1/queue/summary":
        return json(route, queueSummary);
      // GONZBD-334: the live peers by country.
      case "GET /api/v1/torrents/peers/countries":
        return json(route, {
          countries: [
            { country: "BE", peers: 12, up_bps: 2048, down_bps: 4096 },
            { country: "DE", peers: 5, up_bps: 0, down_bps: 1024 },
            { country: "", peers: 2, up_bps: 0, down_bps: 0 },
          ],
          attribution: {
            available: true,
            source: "DB-IP",
            source_url: "https://db-ip.com",
            licence: "CC BY 4.0",
            built: "2026-12",
          },
        });
      // GONZBD-229: finished torrents that still upload; none in the standard data.
      case "GET /api/v1/seeding":
        return json(route, { total: 0, jobs: [] });
      // GONZBD-281: the queue by protocol, counted from the queue of the standard data.
      case "GET /api/v1/queue/protocols": {
        const kinds = ["nzb", "http", "remote", "debrid", "torrent"];
        return json(route, {
          protocols: kinds
            .map((k) => ({
              k,
              js: queueJobs.filter((j) => j.source_kind === k),
            }))
            .filter((x) => x.js.length > 0)
            .map(({ k, js }) => ({
              protocol: k,
              counts: Object.fromEntries(
                [
                  "submitted",
                  "fetching_nzb",
                  "queued",
                  "downloading",
                  "verifying",
                  "repairing",
                  "extracting",
                  "finalizing",
                  "paused",
                  "waiting_for_space",
                ].map((st) => [st, js.filter((j) => j.state === st).length]),
              ),
              total: js.length,
              bytes_total: js.reduce((a, j) => a + j.bytes, 0),
              active_downloads: js.filter((j) => j.state === "downloading")
                .length,
              active_postprocessing: js.filter((j) =>
                ["verifying", "repairing", "extracting", "finalizing"].includes(
                  j.state,
                ),
              ).length,
            })),
        });
      }
      // GONZBD-157: the Queue order card, the measured line speed and the folder import.
      case "GET /api/v1/queue/order":
        return json(route, {
          placement: "priority",
          small_first: true,
          small_seconds: 60,
          owner_order: ownerOrderState(),
        });
      case "PUT /api/v1/queue/order": {
        const put = JSON.parse(req.postData() ?? "{}") as {
          owner_order?: string;
        };
        setOwnerOrder(put.owner_order);
        return json(route, {
          ...put,
          small_first: true,
          small_seconds: 60,
          owner_order: ownerOrderState(),
        });
      }
      case "GET /api/v1/line-speed":
        return json(route, {
          bytes_per_sec: 100 * 1024 * 1024,
          measured: true,
          samples: 12,
          small_bytes: 6 * 1024 * 1024 * 1024,
        });
      case "POST /api/v1/queue/import-folder": {
        const { path: folder } = JSON.parse(req.postData() ?? "{}") as {
          path: string;
        };
        if (!folder.startsWith("/"))
          return json(
            route,
            {
              error: "cannot import this folder",
              detail: "use an absolute path, such as /data/nzbs",
              field: "path",
            },
            400,
          );
        return json(route, {
          path: folder,
          added: 3,
          failed: 1,
          moved: false,
          failures: [{ file: "broken.nzb", reason: "unsupported NZB" }],
        });
      }
      case "POST /api/v1/jobs/bulk": {
        const body = JSON.parse(req.postData() ?? "{}") as {
          ids: string[];
          action: string;
        };
        return json(route, {
          action: body.action,
          ok: body.ids.length,
          failed: 0,
          results: body.ids.map((id) => ({ id, ok: true })),
        });
      }
      case "GET /api/v1/fs/dirs": {
        // The folder browser: a small fixed tree, the nearest known folder
        // for a path that is not in it.
        let at = new URL(req.url()).searchParams.get("path") ?? "";
        while (at && at !== "/" && !(at in fsTree)) {
          at = at.slice(0, at.lastIndexOf("/")) || "/";
        }
        if (!(at in fsTree)) at = "/data/usenet/complete";
        const asked = new URL(req.url()).searchParams.get("path") ?? "";
        return json(route, {
          path: at,
          parent: at === "/" ? "" : at.slice(0, at.lastIndexOf("/")) || "/",
          fallback: asked !== at,
          dirs: fsTree[at]!.map((name) => ({
            name,
            readable: name !== "lost+found",
            writable: name !== "lost+found" && name !== "backups",
          })),
          truncated: false,
          writable: true,
          free_bytes: 3.1e12,
          roots: [
            { label: "Complete", path: "/data/usenet/complete" },
            { label: "Incomplete", path: "/data/usenet/incomplete" },
            { label: "Root", path: "/" },
          ],
        });
      }
      case "POST /api/v1/fs/dirs": {
        const body = JSON.parse(req.postData() ?? "{}") as {
          path: string;
          name: string;
        };
        const made = `${body.path === "/" ? "" : body.path}/${body.name}`;
        fsTree[made] = [];
        (fsTree[body.path] ??= []).push(body.name);
        return json(route, { path: made }, 201);
      }
      case "GET /api/v1/storage/forecast":
        return json(route, storageForecast);
      case "GET /api/v1/storage/settings":
      case "PUT /api/v1/storage/settings":
        return json(route, storageSettings);
      case "POST /api/v1/storage/intake/resume":
        return json(route, { ...intakePaused, paused: false, waived: true });
      case "POST /api/v1/storage/cleanup": {
        const body = JSON.parse(req.postData() ?? "{}") as {
          dry_run?: boolean;
          paths?: string[];
        };
        return body.dry_run === false
          ? json(route, {
              dry_run: false,
              orphans: [],
              total_bytes: 0,
              removed: orphans.filter((o) => body.paths?.includes(o.path)),
              freed_bytes: 2 * GIB,
            })
          : json(route, {
              dry_run: true,
              orphans,
              total_bytes: 2 * GIB + 512 * 1024 ** 2,
            });
      }
      case "GET /api/v1/metrics/series":
        return json(route, metricsSeries);
      case "GET /api/v1/metrics/series/protocols":
        return json(route, {
          start: metricsSeries.start,
          window_seconds: metricsSeries.window_seconds,
          step_seconds: metricsSeries.step_seconds,
          points: 2,
          protocols: [
            ["nzb", 38 * GIB],
            ["torrent", 9 * GIB],
            ["debrid", 3 * GIB],
          ].map(([protocol, bytes]) => ({
            protocol,
            network_bytes_per_sec: [],
            decoded_bytes_per_sec: [],
            decoded_bytes: [],
            network_bytes: [],
            decoded_bytes_total: bytes,
            network_bytes_total: bytes,
          })),
        });
      case "GET /api/v1/metrics/series/servers":
        return json(route, {
          start: metricsSeries.start,
          window_seconds: metricsSeries.window_seconds,
          step_seconds: metricsSeries.step_seconds,
          points: 2,
          servers: [],
          decoded_bytes: [],
          network_bytes: [],
          decoded_bytes_total: 0,
          network_bytes_total: 0,
        });
      case "GET /api/v1/history": {
        const only =
          url.searchParams.get("outcome") ?? url.searchParams.get("state");
        const code = url.searchParams.get("code");
        const archived = url.searchParams.get("archived") === "true";
        const notImported = url.searchParams.get("not_imported") === "true";
        const q = (url.searchParams.get("q") ?? "").toLowerCase();
        const kind = url.searchParams.get("kind");
        const jobs = (archived ? archivedRows : historyRows).filter(
          (j) =>
            (!only || j.state === only) &&
            (!code || j.failure?.code === code) &&
            (!notImported || "not_imported" in j) &&
            (!q || j.name.toLowerCase().includes(q)) &&
            (!kind || j.source_kind === kind),
        );
        return json(route, {
          total: jobs.length,
          limit: 50,
          offset: 0,
          jobs,
          kinds: ["nzb", "http", "torrent"],
        });
      }
      case "GET /api/v1/history/summary":
        return json(
          route,
          url.searchParams.get("archived") === "true"
            ? archiveSummary
            : historySummary,
        );
      case "DELETE /api/v1/history": {
        const body = JSON.parse(req.postData() ?? "{}") as { ids?: string[] };
        return json(route, {
          deleted: body.ids?.length ?? historySummary.failed,
          files_removed: 0,
          failed: [],
        });
      }
      case "GET /api/v1/categories":
        return json(route, { categories });
      case "GET /api/v1/history/retention":
        return json(route, {
          history_retention_days: 0,
          history_retention_count: 0,
          history_keep_failed: true,
          history_archive_days: 30,
          history_keep_deleted: true,
        });
      case "POST /api/v1/jobs/check-health": {
        // One answer per file, then per URL: "bad" is no NZB, "dup" has no
        // figure, the first file is the artboard's 99.8%, the rest 99.1%. A URL
        // with "unreachable" cannot be fetched.
        const body = req.postData() ?? "";
        const names = [...body.matchAll(/filename="([^"]+)"/g)].map(
          (m) => m[1]!,
        );
        const urls = [...body.matchAll(/name="url"\r?\n\r?\n([^\r\n]+)/g)].map(
          (m) => m[1]!,
        );
        return json(route, {
          items: [...names, ...urls].map((n, i) => {
            const down = i >= names.length && n.includes("unreachable");
            const bad = n.includes("bad") || down;
            return {
              index: i,
              filename: i < names.length ? n : undefined,
              checked: !bad,
              health: bad ? null : i === 0 ? 99.8 : 99.1,
              verdict: bad ? "unknown" : "healthy",
              sampled: 12,
              par2_blocks: 100,
              servers: [],
              forecast: bad ? null : addForecast(i),
              ...(down
                ? {
                    error:
                      "Could not fetch the NZB: the server answered 404 Not Found",
                  }
                : n.includes("bad")
                  ? { error: "not an NZB document" }
                  : {}),
            };
          }),
        });
      }
      case "GET /api/v1/jobs/9/logs":
        return json(route, {
          job_id: "9",
          output_path: "",
          stages: [
            {
              stage: "repair",
              attempt: 1,
              started_at: "2026-05-01T08:50:00Z",
              finished_at: "2026-05-01T09:00:00Z",
              ok: false,
              exit_code: 2,
              error: "exit status 2",
              log: "Repair is not possible.\nYou need 12 more recovery blocks.",
            },
          ],
        });
      case "GET /api/v1/jobs/20":
        return json(route, { job: completedJobs[0], transitions: [] });
      case "GET /api/v1/jobs/20/logs":
        return json(route, {
          job_id: "20",
          output_path: "/data/complete/movies/Finished.Movie.2025.2160p",
          stages: [],
        });
      case "POST /api/v1/jobs/9/postprocess":
        return json(
          route,
          {
            error: "nothing to post-process",
            detail: "the job's downloaded files are gone; submit it again",
          },
          409,
        );
      case "POST /api/v1/jobs/links": {
        // GONZBD-254: per line, "dup" is a copy that is refused, "bad" is not
        // an NZB, a magnet link or .torrent is not supported yet, the rest is added.
        const text = String(
          (JSON.parse(req.postData() ?? "{}") as { text?: string }).text ?? "",
        );
        const lines = text
          .split(/\r?\n/)
          .map((l, i) => ({ l: l.trim(), line: i + 1 }))
          .filter((x) => x.l !== "" && !x.l.startsWith("#"));
        const items = lines.map(({ l, line }, i) => {
          if (/^magnet:|\.torrent$/i.test(l))
            return {
              line,
              url: l,
              status: "unsupported",
              reason: "not supported yet",
            };
          if (l.includes("bad"))
            return {
              line,
              url: l,
              status: "invalid",
              reason: "the response is not a supported NZB",
            };
          if (l.includes("dup"))
            return {
              line,
              url: l,
              status: "duplicate",
              reason: "Duplicate of Spring.Blender.Studio.4K",
              existing_id: "nzo_9",
              existing_name: "Spring.Blender.Studio.4K",
              duplicate_action: "refuse",
            };
          return {
            line,
            url: l,
            status: "added",
            id: "nzo_l" + i,
            name: "Link.Job." + (i + 1),
          };
        });
        const ids = items.flatMap((x) => ("id" in x ? [x.id as string] : []));
        const count = (s: string) => items.filter((x) => x.status === s).length;
        return json(route, {
          items,
          added: count("added"),
          duplicates: count("duplicate"),
          invalid: count("invalid"),
          unsupported: count("unsupported"),
          ids,
          max: 100,
        });
      }
      case "POST /api/v1/jobs/check-duplicates": {
        // Answers per file name: "bad" is not an NZB, "dup" was downloaded
        // today, a name with S01E01 is guessed as tv, the rest as movies.
        const body = req.postData() ?? "";
        const names = [
          ...[...body.matchAll(/filename="([^"]+)"/g)].map((m) => m[1]!),
          ...[...body.matchAll(/name="url"\r\n\r\n([^\r]+)/g)].map(
            (m) => m[1]!,
          ),
        ];
        const finished = new Date();
        finished.setHours(13, 57, 0, 0);
        return json(route, {
          items: names.map((n, i) => {
            const name = n.replace(/\.nzb$/i, "");
            const base = { index: i, filename: n, name, hash: "h" + i };
            if (n.includes("bad"))
              return {
                ...base,
                name: "",
                bytes: 0,
                hash: "",
                category_guess: "",
                matches: [],
                error: "unsupported NZB: " + n + ": not an NZB document",
              };
            return {
              ...base,
              bytes: n.includes("dup") ? 388 * 1024 : 412 * 1024,
              category_guess: /S\d\dE\d\d/.test(n) ? "tv" : "movies",
              matches: n.includes("dup")
                ? [
                    {
                      by: "hash",
                      job: {
                        id: "nzo_9",
                        name,
                        category: "movies",
                        state: "completed",
                        bytes: 388 * 1024,
                        where: "history",
                        finished_at: finished.toISOString(),
                      },
                    },
                  ]
                : [],
            };
          }),
        });
      }
      case "POST /api/v1/jobs":
        return json(route, { ids: ["nzo_1"], jobs: [], items: [] }, 201);
      case "GET /api/v1/status":
        return json(route, {
          downloads_paused: false,
          postprocessing_paused: false,
          bandwidth_limit: 52_428_800,
          speed: {
            limits: {
              global: 52_428_800,
              usenet: 20_971_520,
              direct: 0,
              http: 0,
              remote: 0,
              debrid: 0,
              torrent: 8_388_608,
              torrent_up: 2_097_152,
            },
            alt: {
              global: 5_242_880,
              usenet: 0,
              direct: 0,
              http: 0,
              remote: 0,
              debrid: 0,
              torrent: 1_048_576,
              torrent_up: 0,
            },
            alt_active: false,
            effective: {
              global: 52_428_800,
              usenet: 20_971_520,
              direct: 52_428_800,
              http: 52_428_800,
              remote: 52_428_800,
              debrid: 52_428_800,
              torrent: 8_388_608,
              torrent_up: 2_097_152,
            },
          },
        });
      // GONZBD-280: the state of every protocol in use; a VPN that is down and a refused debrid token.
      case "GET /api/v1/protocols/health":
        return json(route, {
          usenet: { total: 2, enabled: 2, up: 1 },
          bittorrent: {
            mode: "interface",
            state: "down",
            reason: "interface wg0 is down",
            indexers: 1,
          },
          debrid: { total: 2, valid: 1, invalid: 1, untested: 0 },
          remote_sources: {
            total: 1,
            reachable: 1,
            unreachable: 0,
            untested: 0,
          },
          web_sites: { sites: 3 },
        });
      case "GET /api/v1/servers":
        return json(route, servers);
      case "POST /api/v1/servers":
        return json(route, { ...servers[1], id: "s3" }, 201);
      case "POST /api/v1/servers/test":
        return json(route, {
          ok: true,
          stage: "ok",
          message:
            "Connected to news.provider.example on port 563 and signed in",
          latency_ms: 212,
          tls_version: "TLS 1.3",
          cert_expires: "2099-08-01T00:00:00Z",
          retention_days: null,
          ip_version: "auto",
          address_family: "IPv6",
          address: "2001:db8::25",
          proxy: "socks5://proxy.lan:1080",
        });
      case "GET /api/v1/accounts":
        return json(route, accounts);
      case "GET /api/v1/jobs/9":
        return json(route, {
          job: failedJobs[0],
          transitions: [
            {
              from: "downloading",
              to: "repairing",
              at: "2026-05-01T08:50:00Z",
            },
            {
              from: "repairing",
              to: "failed",
              explanation: "par2: not enough recovery blocks",
              at: "2026-05-01T09:00:00Z",
            },
          ],
          detail: {
            ...jobSettings("9", { has_password: false, retries: 1 }),
            progress: jobProgress("9", {
              state: "failed",
              name: failedJobs[0]!.name,
              speed: 0,
              eta_seconds: null,
              explanation: failedJobs[0]!.explanation,
            }),
          },
        });
      case "GET /api/v1/metrics":
        return json(route, { summary: metricsSummary, families: [] });
      case "GET /api/v1/diagnostics/verdict":
        return json(route, verdictBody);
      case "GET /api/v1/diagnostics/benchmark":
        return json(route, benchmarkReport);
      case "GET /api/v1/diagnostics/stages":
        return json(route, {
          days: 30,
          stages: [
            {
              stage: "verify",
              runs: 1284,
              failed: 0,
              mean_seconds: 38,
              cross_device_copies: 0,
            },
            {
              stage: "repair",
              runs: 131,
              failed: 4,
              mean_seconds: 130,
              cross_device_copies: 0,
            },
            {
              stage: "extract",
              runs: 1102,
              failed: 7,
              mean_seconds: 62,
              cross_device_copies: 0,
            },
            {
              stage: "finalize",
              runs: 1090,
              failed: 0,
              mean_seconds: 4,
              cross_device_copies: 12,
            },
          ],
        });
      case "POST /api/v1/diagnostics/benchmark":
        return json(route, { ...benchmarkReport, state: "running" }, 202);
      case "GET /api/v1/events":
        // A finite body: the stream "ends" right after, so the UI shows its reconnect state.
        // retry keeps the browser's own reconnect out of the way.
        return route.fulfill({
          status: 200,
          contentType: "text/event-stream",
          body:
            'retry: 600000\n\nevent: hello\ndata: {"seq":0,"gap":false}\n\n' +
            `id: 1\nevent: batch\ndata: ${JSON.stringify({
              seq: 1,
              items: [
                { topic: "job", key: "1", data: progress },
                { topic: "metrics", key: "summary", data: metricsSummary },
              ],
            })}\n\n`,
        });
    }
    const forecasted = forecastRoute(method, path, url, req.postData());
    if (forecasted) return json(route, forecasted.body, forecasted.status);
    if (method === "GET" && path.startsWith("/api/v1/stats/")) {
      const body = statsRoute(url);
      if (body) return json(route, body);
    }
    const hours = hoursRoute(method, path, req.postData());
    if (hours) return json(route, hours.body, hours.status);
    const sched = scheduleRoute(method, path, req.postData());
    if (sched) return json(route, sched.body, sched.status);
    const activity = activityRoute(method, url, req.postData());
    if (activity) return json(route, activity.body, activity.status);
    const settings = settingsRoute(method, path, req.postData());
    if (settings) return json(route, settings.body, settings.status);
    const jobView = jobRoute(method, path, req.postData());
    if (jobView) return json(route, jobView.body, jobView.status);
    if (method === "POST" && /^\/api\/v1\/servers\/[^/]+\/test$/.test(path)) {
      return json(route, {
        ok: true,
        stage: "ok",
        message: "Connected to news.provider.example on port 563 and signed in",
        latency_ms: 212,
        tls_version: "TLS 1.3",
        cert_expires: "2099-08-01T00:00:00Z",
        retention_days: null,
        ip_version: "auto",
        address_family: "IPv4",
        address: "203.0.113.7",
        proxy: "",
      });
    }
    if (method === "GET" && /^\/api\/v1\/servers\/[^/]+\/tuning$/.test(path)) {
      const id = path.split("/")[4]!;
      return id === "s1"
        ? json(route, tuning(id))
        : json(route, { error: "this server is not being tuned" }, 404);
    }
    if (
      method === "GET" &&
      /^\/api\/v1\/servers\/[^/]+\/quota\/forecast$/.test(path)
    ) {
      return json(route, forecast(path.split("/")[4]!));
    }
    if (method === "GET" && /^\/api\/v1\/servers\/[^/]+\/stats$/.test(path)) {
      return json(route, stats(path.split("/")[4]!));
    }
    if (method === "POST" && /^\/api\/v1\/jobs\/[^/]+\/force$/.test(path)) {
      // A job that waits for space cannot be forced past the hard floor.
      return json(
        route,
        {
          error: "free space is below the hard floor",
          reason: "disk_hard_floor",
        },
        409,
      );
    }
    if (
      method === "POST" &&
      /^\/api\/v1\/jobs\/[^/]+\/(pause|resume|cancel)$/.test(path)
    ) {
      return json(route, queueJobs[0]);
    }
    if (method === "PATCH" && /^\/api\/v1\/jobs\/[^/]+$/.test(path))
      return json(route, queueJobs[0]);
    if (method === "PUT" && path === "/api/v1/status") {
      return json(route, {
        downloads_paused: true,
        postprocessing_paused: false,
        bandwidth_limit: 52_428_800,
      });
    }
    return json(route, { error: `unmocked ${method} ${path}` }, 404);
  });
  return writes;
}
