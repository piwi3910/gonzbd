// Shapes of the native API (api/openapi.yaml, internal/servers/http.go).

import type { QueueForecast } from "../forecast/model.ts";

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
  /** The job's own speed limit in bytes per second; 0 or absent is none. */
  speed_limit?: number;
  state: JobState;
  explanation?: string;
  /** Why a job Gonzo recorded as paused at intake is paused: start_paused (GONZBD-313). Absent otherwise. */
  paused_reason?: "start_paused" | "protocol_disabled" | "protocol_paused";
  /** For protocol_disabled and protocol_paused: the protocol that was switched off (GONZBD-308) or paused (GONZBD-311). */
  paused_params?: {
    protocol: "nzb" | "http" | "remote" | "debrid" | "torrent";
  };
  bytes: number;
  created_at: string;
  updated_at: string;
  /** The user that added the job; 0 is the system (GONZBD-ADR-20). Absent from an older server. */
  owner_id?: number;
  /** The username of owner_id, in the lists; absent for the system. */
  owner?: string;
  /** Where the job's data comes from (GONZBD-223); absent from an older server, which only has nzb. */
  source_kind?: Protocol;
}

/** One choice of the owner filter an admin or viewer sees. */
export interface JobOwner {
  /** The user's id; 0 is the system. */
  id: number;
  /** The username; empty for the system. */
  name: string;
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
  /** One per file and URL, and per NZB of an archive. */
  items?: { id: string; name: string; refused?: boolean; reason?: string }[];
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
  /** Settings and live numbers of the job detail screen; absent on older servers. */
  detail?: JobSettings;
}

/** The "detail" block of GET /api/v1/jobs/{id}. */
export interface JobSettings {
  output_dir: string;
  post_process: number;
  has_password: boolean;
  paused_until?: string;
  source: { kind: "upload" | "url"; client?: string };
  nzb_hash: string;
  incomplete_dir: string;
  output_path: string;
  space_needed_bytes: number;
  retries: number;
  /** The files and download order of a torrent job (GONZBD-228); absent for other kinds. */
  torrent?: TorrentInfo;
  /** Where a web file job downloads from and how it is going (GONZBD-277); absent for other kinds. */
  http?: HttpSourceInfo;
  /** Where a remote file job downloads from (GONZBD-277); absent for other kinds. */
  remote?: RemoteSourceInfo;
  /** Where a debrid job gets its files and how far the service is (GONZBD-277); absent for other kinds. */
  debrid?: DebridSourceInfo;
  /** An NZB job that went to TorBox's Usenet downloader (GONZBD-296): the route, why the own servers did not complete it and how far TorBox is. */
  torbox?: TorboxInfo;
  /** The route a torrent took and why (GONZBD-293); absent when there was no route decision. */
  route?: JobRoute;
  /** The failed job this one was added to replace, and the jobs added in place of it (GONZBD-320). */
  retry_of?: RetryLink | null;
  retried_as?: RetryLink[];
  /** Whether the job extracts while it downloads (its own setting, the category's or the default). */
  direct_unpack?: boolean;
  /** The job's own setting; null follows the category and the default. */
  direct_unpack_override?: boolean | null;
  /** Whether the SABnzbd history the clients poll lists the job once it is completed. */
  notify_on_completion?: boolean;
  progress: QueueJob;
}

export interface MirrorInfo {
  host: string;
  /** The mirror's address without credentials. */
  url: string;
  priority: number;
  state: "active" | "standby" | "dropped";
  /** Why a mirror was dropped. */
  reason?: string;
}

export type ChecksumState = "pending" | "verifying" | "verified" | "mismatch";

/** The "http" block of a web file job's detail: the address is redacted by the server. */
export interface HttpSourceInfo {
  url: string;
  host: string;
  filename?: string;
  /** The size the server stated; 0 while unknown. */
  size: number;
  /** Whether the server serves byte ranges; null until the first request was answered. */
  resume: boolean | null;
  /** The hosts that delivered a part of the file, kept once the job is over. */
  served_by?: string[];
  /** Requests that had to be tried again, over every run of the job. */
  retries?: number;
  /** The mirrors of a Metalink file; absent for a plain address. */
  mirrors?: MirrorInfo[];
  checksum?: { algorithm: string; value: string; state: ChecksumState };
  /** The running download; absent while the job does not run. */
  live?: { connections: number; retries: number };
}

/** The "remote" block of a remote file job's detail. */
export interface RemoteSourceInfo {
  /** The saved source's name; empty when it was deleted. */
  source: string;
  kind?: "ftp" | "sftp" | "webdav" | "s3";
  host?: string;
  /** The file or folder on the source; empty is the whole source. */
  path: string;
  delete_remote: boolean;
  files: number;
  files_done: number;
  bytes: number;
  bytes_done: number;
}

/** The "debrid" block of a debrid job's detail. */
export interface DebridSourceInfo {
  service?: string;
  service_label?: string;
  account?: string;
  /** The accounts the job left because they failed before its transfer started (GONZBD-295). */
  moved_from?: string[];
  input: "magnet" | "torrent" | "link";
  /** What the service last reported. */
  status: "queued" | "downloading" | "ready" | "";
  /** The service's progress converting the item, 0 to 100. */
  percent: number;
  remote_deleted: boolean;
  /** The links the service produced, as the files it serves. */
  files: { name: string; size: number; done: boolean }[];
  files_done: number;
}

/** The "torbox" block of an NZB job's detail (GONZBD-296). */
export interface TorboxInfo {
  /** fallback is the own servers first, always is TorBox only. */
  route: "fallback" | "always";
  account?: string;
  /** Why the own servers could not complete the job; absent for always. */
  own_failure?: string;
  own_reason?: string;
  /** What TorBox last reported. */
  status: "queued" | "downloading" | "ready" | "";
  percent: number;
  remote_deleted: boolean;
  files: { name: string; size: number; done: boolean }[];
  files_done: number;
}

/** One file of a torrent job: its place in the torrent, and the bytes in verified pieces. */
export interface TorrentFile {
  index: number;
  path: string;
  size: number;
  selected: boolean;
  done: number;
  /** "skip" is a file that is not selected. */
  priority: FilePriority;
}

export type FilePriority = "skip" | "low" | "normal" | "high";

export interface TorrentInfo {
  info_hash: string;
  sequential: boolean;
  /** Bytes per second the torrent uploads at most; 0 is no limit of its own. */
  upload_limit: number;
  /** Peers the torrent connects to at most; 0 is no limit of its own. */
  max_peers: number;
  files: TorrentFile[];
  /** The upload of a finished torrent (GONZBD-229); absent for a job that never seeded. */
  seeding?: Seeding;
  /** What the torrent does now; absent while it is not in the client (queued, paused, finished). */
  live?: TorrentLive;
}

/** The live numbers of a torrent in the client; they move with the queue's refresh. */
export interface TorrentLive {
  peers: number;
  /** The connected peers that have every piece. */
  seeds: number;
  /** Bytes per second. */
  download_rate: number;
  upload_rate: number;
  downloaded_bytes: number;
  uploaded_bytes: number;
  ratio: number;
  /** Full copies the connected peers hold together. */
  availability: number;
  pieces: number;
  pieces_done: number;
  /** Per cell the percentage of its selected pieces that is verified; -1 for a cell without any. */
  piece_map: number[];
}

export type TrackerStatus = "working" | "updating" | "not_contacted" | "error";

/** One tracker of a torrent job; the address is redacted by the server. */
export interface Tracker {
  id: string;
  url: string;
  tier: number;
  status: TrackerStatus;
  message?: string;
  /** Peers the last announce returned; null before one worked. */
  peers: number | null;
  /** What the tracker answered to the last announce that worked (0 when it does not say); null before one did. */
  seeds: number | null;
  leeches: number | null;
}

export interface TrackerList {
  trackers: Tracker[];
  /** False while the torrent is not in the client (queued or paused). */
  running: boolean;
}

/** The seeding of a finished torrent job: its own files keep uploading until a limit or the user ends it. */
export interface Seeding {
  state: "seeding" | "done";
  /** Why it ended: a limit, the user, the job's removal or its missing files; absent while it seeds. */
  reason?: "ratio" | "time" | "user" | "removed" | "missing";
  uploaded_bytes: number;
  size_bytes: number;
  ratio: number;
  /** Seconds since the publish, or until it ended. */
  seconds: number;
  /** The time it actually seeded, without the time it was held or Gonzo was stopped. */
  seed_seconds: number;
  started_at: string;
  ended_at: string | null;
  peers: number;
  /** The limits that apply now; 0 is none. */
  ratio_limit: number;
  minutes_limit: number;
}

export interface SeedingJob {
  id: string;
  name: string;
  category: string;
  seeding: Seeding;
}

/** The torrents in the client summed: those that seed and those that still download. */
export interface SeedingTotals {
  torrents: number;
  seeding: number;
  peers: number;
  uploaded_bytes: number;
  /** Size of the torrents that seed plus what the others downloaded so far. */
  size_bytes: number;
  /** uploaded / size; null while there is no data. */
  ratio: number | null;
}

export interface SeedingList {
  total: number;
  jobs: SeedingJob[];
  totals?: SeedingTotals;
}

export type FileStatus =
  "done" | "downloading" | "queued" | "held_back" | "missing";

export interface JobFile {
  name: string;
  size: number;
  bytes_done: number;
  segments: number;
  segments_done: number;
  missing_articles: number;
  status: FileStatus;
  is_par2: boolean;
  held_back: boolean;
}

export interface JobFiles {
  job_id: string;
  live: boolean;
  total: number;
  offset: number;
  limit: number;
  files: JobFile[];
}

export interface ArticleCell {
  done: number;
  in_flight: number;
  missing_recoverable: number;
  missing: number;
  pending: number;
}

export interface ArticleMap {
  job_id: string;
  live: boolean;
  total_articles: number;
  buckets: number;
  per_bucket: number;
  totals: ArticleCell;
  cells: ArticleCell[];
  recovery_blocks: number;
  worst_files: { name: string; missing: number }[];
}

export interface JobServer {
  id: string;
  name: string;
  bytes: number;
  articles: number;
  missing: number;
  share: number;
  /** The bytes' cost on this server's block price; null without one. */
  cost: number | null;
  currency?: string;
  series: { t: number; bps: number }[];
  /** Replies this server gave for the job that were not a success. */
  replies?: ServerReply[];
  /** The endpoints of a server with several addresses, to name a reply's endpoint. */
  endpoints?: { id: string; label: string }[];
}

export interface JobServers {
  job_id: string;
  live: boolean;
  total_bytes: number;
  /** The job's cost over the servers with a block price; null when none. */
  cost: number | null;
  currency?: string;
  servers: JobServer[];
}

export interface JobExplanation {
  job_id: string;
  state: JobState;
  speed: number;
  share_of_bandwidth: number | null;
  limit: string;
  title: string;
  summary: string;
  evidence: { key: string; label: string; value: number; unit: string }[];
}

export interface Healthcheck {
  job_id: string;
  sampled: number;
  servers: {
    id: string;
    name: string;
    sampled: number;
    present: number;
    missing: number;
    error?: string;
  }[];
  predicted_completeness: number | null;
  predicted_missing: number;
  par2_blocks: number;
  par2_coverage: number;
  verdict: "healthy" | "repairable" | "likely_to_fail" | "unknown";
  detail: string;
}

export interface Category {
  name: string;
  dir: string;
  priority: number;
  post_process: number;
  /** Position in the list; earlier categories win when a name matches several. */
  order?: number;
  /** Bytes per second this category may use together; 0 is no cap. */
  speed_cap?: number;
  /** Null follows the post-processing default. */
  direct_unpack?: boolean | null;
  /** Null follows the post-processing default. */
  deobfuscate?: boolean | null;
  /** Null follows the post-processing default. */
  remove_samples?: boolean | null;
  /** Null follows the post-processing default. */
  hardlink?: boolean | null;
  match_patterns?: string[];
  /** Other names, with * and ?, that an indexer or an app may submit for this category. */
  aliases?: string[];
  start_before_lower?: boolean;
  /** What happens to a job whose archive no password opens; empty follows the global default. */
  encrypted_action?: "" | "continue" | "pause" | "fail";
  /** What happens to a job that duplicates another one; empty follows the global default. */
  duplicate_action?: "" | "refuse" | "allow" | "pause" | "fail" | "backup";
  /**
   * The debrid account the category's torrents and magnet links go to: an account id, "" to follow the
   * default category's choice, "none" for no account (GONZBD-227).
   */
  debrid_account?: string;
  /**
   * How the category's NZBs use TorBox's Usenet downloader (GONZBD-296): "" follows the default category
   * (off on the default), else off, fallback (when the own servers cannot complete a job, or none is set
   * up) or always. torbox_account is the TorBox account, "" for the category's own or the first one.
   */
  torbox_usenet?: "" | "off" | "fallback" | "always";
  torbox_account?: string;
  /**
   * The group of debrid accounts in priority order (GONZBD-295): a new job goes to the first healthy
   * account with a free slot, and a job whose account fails before its transfer starts moves to the
   * next one. A single account is a group of one; debrid_account is its first member.
   */
  debrid_accounts?: string[];
  /**
   * The ordered routes tried for a torrent of the category that goes to a debrid account, and for one the
   * cache check cannot place; empty follows the default list (GONZBD-293).
   */
  debrid_routes?: RouteStep[];
  debrid_unknown_routes?: RouteStep[];
  /**
   * The ratio and the minutes after the publish at which the category's finished torrents stop seeding
   * (GONZBD-229). null follows the global setting; 0 is no limit of that kind.
   */
  seed_ratio?: number | null;
  seed_minutes?: number | null;
}

/** One step of the ordered route list of a torrent that goes to a debrid account (GONZBD-293). */
export type RouteStep =
  "debrid_cached" | "torrent" | "debrid_uncached" | "refuse";

/**
 * The other end of a retry (GONZBD-320): for a job added by the cross-protocol retry the failed job it
 * replaces, for the failed job the job added in its place. `code` says how the retry came about and
 * `params` carry the values for its text; a deleted job is still named.
 */
export interface RetryLink {
  job_id: string;
  name: string;
  source_kind: string;
  deleted: boolean;
  code: string;
  params: { from_kind?: string; to_kind?: string; release?: string };
}

/** The route a torrent took and why (GONZBD-293), in the job's detail and the history. */
export interface JobRoute {
  route: "debrid" | "torrent";
  cache?: "cached" | "not_cached" | "unknown";
  reason_code?:
    | "cache_off"
    | "chosen"
    | "cached"
    | "not_cached"
    | "no_check"
    | "check_failed"
    | "no_hash"
    | "torrent_unavailable"
    | "torrent_path_down"
    | "rule_direct"
    | "rule"
    | "uncached_wait_expired";
  /** The reason in English. */
  reason?: string;
  /** The debrid service's name. */
  service?: string;
  /** The routing rule that picked the route (GONZBD-294); absent when none did. */
  rule_id?: string;
  rule_name?: string;
}

/** The kinds of download a routing rule can match (GONZBD-294). */
export type RuleKind = "torrent_file" | "magnet" | "hoster_link";

/** One routing rule for debrid (GONZBD-294). */
export interface DebridRule {
  id?: string;
  name: string;
  enabled: boolean;
  match?: {
    categories?: string[];
    min_size?: number;
    max_size?: number;
    indexers?: string[];
    trackers?: string[];
    kinds?: RuleKind[];
  };
  only_when_cached?: boolean;
  direct?: boolean;
  accounts?: string[];
  routes?: RouteStep[];
  uncached_max_wait?: number;
}

export interface DebridRules {
  rules: DebridRule[];
  uncached_max_wait: number;
}

/** Where a sample download goes under the routing rules (GONZBD-294). */
export interface DebridRuleTest {
  source: "rule" | "category" | "none";
  rule: DebridRule | null;
  position: number;
  category: string;
  direct: boolean;
  accounts: string[];
  routes: string[];
  unknown_routes: string[];
  outcomes: {
    cache?: "cached" | "not_cached" | "unknown";
    route: "debrid" | "torrent" | "refuse";
    reason_code: string;
    wait?: number;
  }[];
}

/** A debrid account (GONZBD-227); the token is always the mask. */
export interface DebridAccount {
  id: string;
  name: string;
  service: string;
  token: string;
  /** How many jobs may run at the account at once; 0 sets no limit of Gonzo's. */
  slots?: number;
  created_at: string;
  health?: DebridHealth;
}

/** What is known of a debrid account right now (GONZBD-295). */
export interface DebridHealth {
  state:
    "ok" | "unknown" | "refused" | "expired" | "down" | "rate_limited" | "full";
  token: "valid" | "refused" | "unknown";
  username?: string;
  premium?: boolean;
  premium_expires_at?: string;
  premium_days_left?: number;
  premium_expiring: boolean;
  slots_in_use: number;
  slots: number;
  backoff_until?: string;
  checked_at?: string;
  recent_errors: { at: string; message: string }[];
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

/**
 * The precise reason a job failed (GONZBD-206): a stable code from the closed
 * set in docs/troubleshooting.md, its parameters and the English text.
 */
export interface FailureReason {
  code: string;
  params: Record<string, string | number | boolean>;
  text: string;
}

/** What a failed job's row adds: where it stopped and why. */
export interface HistoryFailure {
  /** The precise reason; absent from a server that predates reason codes. */
  detail?: FailureReason | null;
  stage: "fetch" | "download" | "verify" | "repair" | "extract" | "publish";
  reason: string;
  code:
    | "articles_missing"
    | "repair_insufficient"
    | "password_required"
    | "encrypted_no_password"
    | "unwanted_extension"
    | "no_space"
    | "fetch_failed"
    | "verify_failed"
    | "extract_failed"
    | "publish_failed"
    | "interrupted"
    | "past_retention"
    | "failed";
  /** PAR2 blocks still missing after every recovery block the NZB offers. */
  short_blocks: number;
  missing_by_server: {
    server: string;
    missing: number;
    total: number;
    percent: number;
  }[];
}

/** A row of GET /api/v1/history. */
export interface HistoryJob extends Job {
  /** The row's secondary line as data, per protocol; empty when it has none. */
  facts?: RowFact[];
  outcome: "completed" | "repaired" | "failed" | "cancelled";
  download_seconds: number;
  postprocess_seconds: number;
  output_path: string;
  failure: HistoryFailure | null;
  /** The SABnzbd-API client that added the job; empty when unknown. */
  reported_to: string;
  /** The route a torrent took and why (GONZBD-293); absent when there was no route decision. */
  route?: JobRoute;
  /** The failed job this one was added to replace, and the jobs added in place of it (GONZBD-320). */
  retry_of?: RetryLink | null;
  retried_as?: RetryLink[];
  /** What the job's bytes cost on servers with a block price; null without one. */
  cost: number | null;
  currency?: string;
  /** For a failed job: how much of its data had arrived; 0 for other jobs. */
  downloaded_bytes: number;
  /** Set when the job duplicated another one. */
  duplicate?: JobDuplicate | null;
  /** The job is in the history archive. */
  archived?: boolean;
  /** A failed job the user marked completed by hand: it did not finish downloading. */
  marked_completed?: boolean;
  /** The output folder is still in place after the set time and no app picked it up. */
  not_imported?: boolean;
  /** A torrent that finished seeding: bytes uploaded and the ratio (GONZBD-323). */
  uploaded_bytes?: number;
  ratio?: number;
  /** For a failed job: the files it left in its incomplete folder. */
  kept?: {
    dir: string;
    files: number;
    bytes: number;
    truncated?: boolean;
  } | null;
}

export interface HistoryList {
  total: number;
  limit: number;
  offset: number;
  jobs: HistoryJob[];
  /** The owners of the jobs, for the owner filter; empty for an account of the user role. */
  owners?: JobOwner[];
  /** The protocols the filter offers: those with jobs, Usenet and those set up (GONZBD-275). */
  kinds?: Protocol[];
}

/** GET /api/v1/history/summary. */
export interface HistorySummary {
  completed: number;
  failed: number;
  cancelled: number;
  total: number;
  repaired: number;
  success_rate: number;
  median_done_seconds: number;
  median_download_seconds: number;
  median_postprocess_seconds: number;
  bytes_delivered: number;
  bytes_per_day: number;
  previous: { completed: number; failed: number; cancelled: number } | null;
  daily: { day: string; completed: number; failed: number }[];
}

export interface HistoryDeleteResult {
  deleted: number;
  files_removed: number;
  failed: { id: string; error: string }[];
}

export interface Retention {
  history_retention_days: number;
  history_retention_count: number;
  /** Keep failed jobs until they are retried or removed. */
  history_keep_failed?: boolean;
  /** Finished jobs older than this many days move to the archive; 0 never. */
  history_archive_days?: number;
  /** A delete through the SABnzbd API archives the job instead of removing it; on when absent. */
  history_keep_deleted?: boolean;
}

/** A limit per target in bytes per second; 0 is none (GONZBD-251). */
export interface SpeedValues {
  global: number;
  usenet: number;
  /** Web files, remote files and debrid together: a ceiling over the next three. */
  direct: number;
  /** Web files alone (GONZBD-306). */
  http: number;
  remote: number;
  debrid: number;
  torrent: number;
  torrent_up: number;
}

/** The target of a speed limit. */
export type SpeedTarget = keyof SpeedValues;

/** GET and PUT /api/v1/settings/speed-limits, and `speed` of the status. */
export interface SpeedLimits {
  limits: SpeedValues;
  alt: SpeedValues;
  alt_active: boolean;
  /** What applies now: the alternative values while they are on, no protocol limit above the global one. */
  effective: SpeedValues;
  /** Where each effective limit comes from: manual, rule, alt or none (GONZBD-306). */
  effective_source?: Record<SpeedTarget, "manual" | "rule" | "alt" | "none">;
}

export interface Status {
  downloads_paused: boolean;
  postprocessing_paused: boolean;
  bandwidth_limit: number;
  /** The limit as a percent of the measured line speed, when it was given as one; 0 or absent otherwise. */
  bandwidth_percent?: number;
  /** When a timed pause ends; absent when none runs. */
  pause_until?: string;
  /** When a timed bandwidth limit lifts; absent when none runs. */
  limit_until?: string;
  limit_source?: "manual" | "rule";
  /** The limits per protocol and the alternative speeds; absent from an older server. */
  speed?: SpeedLimits;
  /** The protocols paused one by one (GONZBD-311); the global pause is downloads_paused. */
  paused_protocols?: ("nzb" | "http" | "remote" | "debrid" | "torrent")[];
  /** When the timed pause of a protocol ends; a protocol without an end is absent. */
  protocol_pause_until?: Record<string, string>;
  /** True while uploading is paused (GONZBD-312); the global pause is downloads_paused. */
  seeding_paused?: boolean;
}

export type QueueStage =
  "" | "download" | "verify" | "repair" | "extract" | "finalize";

/**
 * One fact of a row's secondary line (GONZBD-310): a code and its params, which
 * are numbers and identifiers, never text. The web app words it from the
 * catalogue and ignores a code it does not know.
 */
export interface RowFact {
  code: string;
  params: Record<string, number | string>;
}

/** A job of GET /api/v1/queue: the job with its live progress. */
export interface QueueJob extends Job {
  /** The row's secondary line as data, per protocol; empty when it has none. */
  facts?: RowFact[];
  position: number;
  bytes_done: number;
  bytes_total: number;
  progress: number;
  speed: number;
  eta_seconds: number | null;
  stage: QueueStage;
  stage_progress: number;
  files_total: number;
  files_done: number;
  /** Where a debrid job's item is at the service while it works: queued, downloading or ready. */
  remote?: "queued" | "downloading" | "ready";
  /** How far the debrid service is, 0 to 100. */
  remote_percent?: number;
  health?: { ok: number; missing: number; recoverable: number };
  needs_space_bytes: number;
  server_bytes?: Record<string, number>;
  source?: { kind: "upload" | "url"; client?: string };
  /** What keeps the job from downloading; null when nothing does. */
  held_by?: JobHold | null;
  /** Where a queued job stands in the start order while the queue order is by user in turn (GONZBD-253). */
  order?: JobOrder | null;
  /** Set when the job duplicates another one: why, what was done and which job. */
  duplicate?: JobDuplicate | null;
  /** The completion forecast in brief: its class and first reason; null while none was made. */
  forecast?: QueueForecast | null;
  /** A torrent job's upload side; the rows of other jobs omit these (GONZBD-309). */
  upload_speed?: number;
  uploaded_bytes?: number;
  ratio?: number;
  ratio_limit?: number | null;
  minutes_limit?: number | null;
}

/** The place of a queued job in the order jobs start in, and why. */
export interface JobOrder {
  rank: number;
  why: "force" | "turn" | "queue";
  weight?: number;
}

/** A job that duplicates another one, and what was done about it. */
export interface JobDuplicate {
  /**
   * hash: the same NZB; info_hash: the same torrent; url: the same web or remote address; name: the
   * same name and size; smart: the same movie or episode.
   */
  reason: "hash" | "info_hash" | "url" | "name" | "smart";
  /** What matched ("Some Show S02E05"). */
  detail?: string;
  action: "allow" | "pause" | "fail" | "backup";
  /** True while the job waits as a backup of the original. */
  backup: boolean;
  original_id: string;
  original_name: string;
}

/** A schedule rule scoped to the job's category, too little free space, or a post younger than the propagation delay. */
export interface JobHold {
  kind:
    | "schedule_rule"
    | "low_disk"
    | "propagation"
    | "quota"
    | "user_limit"
    | "network"
    | "protocol_disabled"
    | "protocol_paused"
    | "protocol_full";
  /** For protocol_disabled, protocol_paused (protocol) and protocol_full (protocol and limit of jobs downloading at once, GONZBD-307). */
  code?: string;
  params?: {
    protocol: "nzb" | "http" | "remote" | "debrid" | "torrent";
    limit?: number;
  };
  /** For propagation: when the hold ends and the job may start; for quota, when the allowance renews. */
  until?: string;
  /** The allowance behind a quota or user_limit hold (GONZBD-242). */
  quota?: {
    period: "day" | "week" | "month";
    bytes: number;
    used: number;
    max_jobs: number;
  };
  rule_id?: string;
  rule_name?: string;
  categories?: string[];
  message: string;
}

export interface QueueList {
  total: number;
  limit: number;
  offset: number;
  jobs: QueueJob[];
  /** The owners of the jobs, for the owner filter; empty for an account of the user role. */
  owners?: JobOwner[];
  /** The protocols the filter offers: those with jobs, Usenet and those set up (GONZBD-275). */
  kinds?: Protocol[];
}

/** One protocol of GET /api/v1/queue/protocols: its jobs in the queue (GONZBD-281). */
export interface QueueProtocol {
  protocol: Protocol;
  /** Jobs per queue state; every state is present. */
  counts: Record<string, number>;
  total: number;
  bytes_total: number;
  active_downloads: number;
  active_postprocessing: number;
}

export interface QueueSummary {
  counts: Record<string, number>;
  total: number;
  bytes_total: number;
  bytes_remaining: number;
  bytes_blocked: number;
  speed: number;
  eta_seconds: number | null;
  finish_at: string | null;
  active_downloads: number;
  active_postprocessing: number;
  downloads_paused: boolean;
  /** The protocols paused one by one (GONZBD-311); the tab status and the live summary carry it. */
  paused_protocols?: ("nzb" | "http" | "remote" | "debrid" | "torrent")[];
  next_blocked: {
    job_id: string;
    name: string;
    state: string;
    reason: "waiting_for_space" | "downloads_paused" | "required_server_down";
    detail: string;
    until?: string;
  } | null;
}

export type BulkAction =
  | "pause"
  | "resume"
  | "cancel"
  | "priority"
  | "category"
  | "move_top"
  | "move_bottom"
  | "retry";

export interface BulkResponse {
  action: string;
  ok: number;
  failed: number;
  results: { id: string; ok: boolean; error?: string; reason?: string }[];
}

export interface StorageDir {
  role: "state" | "temp" | "incomplete" | "complete";
  path: string;
  min_free_bytes: number;
  free_bytes?: number;
  total_bytes?: number;
  error?: string;
  volume: string;
  projected_need_bytes: number;
  pause_threshold_bytes: number;
}

export interface StorageVolume {
  id: string;
  roles: string[];
  free_bytes?: number;
  pause_threshold_bytes: number;
  projected_need_bytes: number;
  intake_paused: boolean;
}

export interface StorageInfo {
  dirs: StorageDir[];
  volumes: StorageVolume[];
  /** Finished output no app picked up: the jobs and the sum of their sizes. */
  unimported?: { jobs: number; bytes: number };
}

export interface ForecastVolume {
  id: string;
  roles: string[];
  free_bytes?: number;
  pause_threshold_bytes: number;
  projected_need_bytes: number;
  free_series: number[];
  intake_paused: boolean;
  crosses_at: string | null;
}

export interface StorageForecast {
  start: string;
  step_seconds: number;
  horizon_seconds: number;
  speed_bytes_per_sec: number;
  volumes: ForecastVolume[];
}

export interface StorageOrphan {
  path: string;
  role: string;
  kind: "dir" | "file" | "symlink";
  bytes: number;
  reason: string;
}

export interface StorageCleanup {
  dry_run: boolean;
  orphans: StorageOrphan[];
  total_bytes: number;
  removed?: StorageOrphan[];
  freed_bytes?: number;
  skipped?: { path: string; reason: string }[];
  errors?: string[];
}

/** GET /api/v1/metrics/series: parallel columns, null is a gap. */
export interface MetricsSeries {
  start: string;
  window_seconds: number;
  step_seconds: number;
  points: number;
  server?: string;
  network_bytes_per_sec?: (number | null)[];
  decoded_bytes_per_sec?: (number | null)[];
  connections?: (number | null)[];
  cpu_percent?: (number | null)[];
  worker_cpu_percent?: (number | null)[];
  memory_bytes?: (number | null)[];
  write_backlog_bytes?: (number | null)[];
  latency_ms?: (number | null)[];
  /** Bytes of each step (exact sums) and their totals over the window. */
  decoded_bytes?: (number | null)[];
  network_bytes?: (number | null)[];
  decoded_bytes_total?: number;
  network_bytes_total?: number;
}

/** GET /api/v1/metrics/series/servers: the bytes of every server per step. */
export interface MetricsSeriesServers {
  start: string;
  window_seconds: number;
  step_seconds: number;
  points: number;
  servers: {
    id: string;
    decoded_bytes: (number | null)[];
    network_bytes: (number | null)[];
    decoded_bytes_total: number;
    network_bytes_total: number;
  }[];
  decoded_bytes: (number | null)[];
  network_bytes: (number | null)[];
  decoded_bytes_total: number;
  network_bytes_total: number;
}

/** GET /api/v1/metrics/series/protocols: speed and bytes of every protocol per step (GONZBD-223). */
export interface MetricsSeriesProtocols {
  start: string;
  window_seconds: number;
  step_seconds: number;
  points: number;
  protocols: {
    protocol: Protocol;
    network_bytes_per_sec: (number | null)[];
    decoded_bytes_per_sec: (number | null)[];
    decoded_bytes: (number | null)[];
    network_bytes: (number | null)[];
    decoded_bytes_total: number;
    network_bytes_total: number;
  }[];
}

export type Role = "primary" | "fallback";
export type QuotaPeriod = "none" | "daily" | "weekly" | "monthly" | "block";

/** What a server costs: per quota block (paid once) or per month. */
export interface ServerCost {
  amount: number;
  currency: string;
  per: "block" | "month";
}

export type IpVersion = "auto" | "ipv4" | "ipv6";

/** One address of a server: the same account reached another way (GONZBD-247). */
export interface ServerEndpoint {
  /** Stable id; a write without one names a new endpoint. */
  id?: string;
  host: string;
  port: number;
  tls: boolean;
  /** What the user calls it, for example EU or US. */
  label?: string;
}

/** How a server's endpoints share its connections. */
export type EndpointMode = "failover" | "balance";

export interface ServerEntry {
  id?: string;
  name: string;
  /** The primary (first) endpoint's host, port and tls. */
  host: string;
  port: number;
  tls: boolean;
  /** The addresses in order of preference; the first is the primary. */
  endpoints?: ServerEndpoint[];
  endpoint_mode?: EndpointMode;
  /** Let the adaptive tuner reorder the endpoints. On when absent. */
  endpoint_tuning?: boolean;
  /** The endpoints hold different articles, so a missing one is asked on the others too. */
  endpoint_distinct_spools?: boolean;
  username: string;
  password: string;
  max_conns: number;
  pipeline_depth: number;
  priority: number;
  role: Role;
  enabled: boolean;
  retention_days: number;
  /** Never ask this server for an article older than its retention. Off when absent. */
  skip_past_retention?: boolean;
  /** Downloads pause while the server is unreachable. Off when absent. */
  required?: boolean;
  /** Skipped for a back-off after repeated connection failures. Off when absent. */
  optional?: boolean;
  /** Entries with the same group are one provider: a missing article is not asked of the others. */
  provider_group?: string;
  /** The address family used to reach the server. Automatic when absent. */
  ip_version?: IpVersion;
  /** This server's own SOCKS5 proxy, password masked; empty uses the global news server proxy. */
  proxy?: string;
  /** The shared provider account the entry belongs to; empty when it has its own. */
  account_id?: string;
  account: string;
  account_max_conns: number;
  quota_bytes: number;
  quota_period: QuotaPeriod;
  quota_reset_day: number;
  cost?: ServerCost | null;
}

/** GET /api/v1/accounts: servers on one provider account share its allowance. */
export interface Account {
  id?: string;
  name: string;
  max_conns: number;
  members: string[];
  in_use?: number;
}

/** GET /api/v1/servers/{id}/quota/forecast */
export interface QuotaForecast {
  server_id: string;
  quota_bytes: number;
  quota_period: string;
  used_bytes: number;
  remaining_bytes: number;
  daily_rate_bytes: number;
  days_left: number | null;
  run_out_date: string | null;
  next_reset: string | null;
  resets_before_run_out: boolean;
}

/** One distinct reply a server gave that was not a success, aggregated. */
export interface ServerReply {
  /** The NNTP code; 0 for a failure of the connection itself. */
  code: number;
  kind: "not_found" | "removed" | "error" | "connection";
  /** For kind connection: timeout, reset, refused, tls, dns, eof or other. */
  class?: string;
  text: string;
  count_hour: number;
  count_total: number;
  first_seen: string;
  last_seen: string;
  last_job_id?: string;
  /** The id of the endpoint of the server that gave the reply; absent for a single address. */
  endpoint?: string;
}

/** What one endpoint of a server did, and its health (GONZBD-247). */
export interface EndpointStats {
  id: string;
  label: string;
  host: string;
  port: number;
  tls: boolean;
  position: number;
  /** Takes new requests now: the first healthy one in failover, every healthy one in balance. */
  using: boolean;
  healthy: boolean;
  down?: {
    since: string;
    next_probe: string;
    last_error: string;
    consecutive_failures: number;
    probes_ok: number;
    flaps: number;
  };
  connections: number;
  bytes: number;
  articles_ok: number;
  articles_missing: number;
  articles_failed: number;
  latency_p95_ms: number;
  probe_ms: number;
  weight: number;
  /** Pipelining of this address: the depth set, the depth in use and why it is lower. */
  pipeline?: PipelineStatus;
  replies: ServerReply[];
  errors_hour: number;
}

/** One reordering of a server's endpoints by the tuner, with the numbers behind it. */
export interface EndpointDecision {
  id: number;
  at: string;
  kind: "endpoint_order";
  reason: string;
  order_before: string[];
  order_after: string[];
  figures: {
    id: string;
    label: string;
    requests: number;
    error_rate: number;
    speed_bytes_per_sec: number;
    downs: number;
    down_seconds: number;
  }[];
  undone: boolean;
}

/** GET /api/v1/servers/{id}/endpoints/tuning */
export interface EndpointTuning {
  enabled: boolean;
  order: string[];
  decisions: EndpointDecision[];
  can_undo: boolean;
}

export type HoursMode = "off" | "suggest" | "apply";

/** The numbers behind a weekday and hour (0 is Monday). */
export interface HoursFigures {
  weekday: number;
  hour: number;
  observations: number;
  requests: number;
  speed_bps: number;
  fail_rate: number;
  typical_speed_bps: number;
  typical_fail_rate: number;
  slow_observations: number;
  fail_observations: number;
}

export interface HoursCell extends HoursFigures {
  bad: boolean;
  kind?: "slow" | "failing" | "slow_failing";
  reason?: string;
}

export interface HoursDecision {
  id: number;
  at: string;
  kind: "hour_lower" | "hour_hold" | "hour_restore";
  weekday: number;
  hour: number;
  reason: string;
  figures: HoursFigures;
  undone: boolean;
}

/** GET /api/v1/servers/{id}/hours */
export interface ServerHours {
  mode: HoursMode;
  allow_hold: boolean;
  /** The schedule's time zone: the zone of the weekdays and hours. */
  zone: string;
  enough_data: boolean;
  not_enough_reason?: string;
  data_days: number;
  observations: number;
  typical_speed_bps: number;
  typical_fail_rate: number;
  cells: HoursCell[];
  now: {
    weekday: number;
    hour: number;
    bad: boolean;
    action?: "lower" | "hold";
    applied: boolean;
    blocked?: string;
  };
  decisions: HoursDecision[];
  can_undo: boolean;
}

export interface ServerStats {
  server_id: string;
  replies?: ServerReply[];
  /** Which endpoint served what; absent for a server with a single address. */
  endpoints?: EndpointStats[];
  endpoint_mode?: EndpointMode;
  /** Many error or connection replies lately; takedowns and not-found do not count. */
  erroring?: boolean;
  errors_hour?: number;
  bytes: number;
  articles_ok: number;
  articles_missing: number;
  articles_failed: number;
  active_connections: number;
  throughput_bytes_per_sec: number;
  quota_used: number;
  quota_bytes: number;
  next_reset: string;
  latency_p95_ms?: number;
  bytes_today?: number;
  missing_rate?: number;
  recovered_articles?: number;
  /** Present while the server is down: routed around after consecutive connection failures. */
  down?: ServerDown;
}

export interface ServerDown {
  since: string;
  next_retry: string;
  last_error: string;
  consecutive_failures: number;
  /** An optional server in its back-off: nothing is asked of it until next_retry. */
  skipped?: boolean;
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
  mode?: "auto" | "pin";
  state: string;
  goodput_bytes_per_sec: number;
  window_seconds: number;
  decisions: TuningDecision[];
}

export interface PipelineStatus {
  configured: number;
  effective: number;
  supported: boolean;
  reason?: string;
  since?: string;
}

export interface PipeliningTest {
  supported: boolean;
  configured: number;
  depth_used: number;
  detail: string;
  summary: string;
}

export interface TestResult {
  ok: boolean;
  stage: string;
  message: string;
  detail?: string;
  latency_ms?: number;
  tls_version?: string;
  cert_expires?: string;
  /** Always null for now: NNTP servers do not report their retention. */
  retention_days?: number | null;
  /** The address family setting the test ran with. */
  ip_version?: IpVersion;
  /** The family the connection used; absent when a proxy did not say. */
  address_family?: "IPv4" | "IPv6";
  address?: string;
  /** The SOCKS5 proxy the test went through, without credentials; empty when direct. */
  proxy?: string;
  /** Whether the server takes pipelined requests; present when its pipeline depth is above 1. */
  pipelining?: PipeliningTest;
  /** The result for every endpoint, in order of preference; the fields above are the first's. */
  endpoints?: EndpointTestResult[];
}

export interface EndpointTestResult extends TestResult {
  id?: string;
  label: string;
  host: string;
  port: number;
  tls: boolean;
}

// ---- GET /api/v1/stats/* (GONZBD-133) ----

export interface StatsSummary {
  from: string;
  to: string;
  bytes: number;
  previous_bytes: number;
  jobs: number;
  succeeded: number;
  failed: number;
  /** Chains that failed and were recovered by a retry in another protocol; counted once, not in succeeded or failed (GONZBD-320). */
  recovered?: number;
  success_rate: number | null;
  avg_mbps: number | null;
  repaired: number;
  /** Jobs a PAR2 repair saved in the range, each job once (GONZBD-326). */
  repairs_saved: number;
  /** What those jobs downloaded, in bytes. */
  repaired_bytes: number;
  articles: number;
  fallback_articles: number;
  fallback_bytes: number;
  fallback_share: number | null;
  /** Bytes uploaded in the range (GONZBD-323). */
  uploaded_bytes: number;
}

export interface StatsSeries {
  key: string;
  label: string;
  fallback?: boolean;
  values: number[];
  /** Share of answered article requests reported missing, per bucket; by server only. */
  missing_rate?: (number | null)[];
  missing_rate_total?: number | null;
  total: number;
}

export interface StatsVolume {
  from: string;
  to: string;
  bucket: "day" | "week" | "month";
  by: "server" | "category" | "protocol";
  buckets: string[];
  totals: number[];
  series: StatsSeries[];
}

export interface StatsHeatmap {
  from: string;
  to: string;
  /** MB/s, Monday first, 24 hours each; null where nothing was downloading. */
  cells: (number | null)[][];
  max_mbps: number;
  mean_mbps: number | null;
  samples: number;
}

export interface StatsDurations {
  total: number;
  buckets: { min_minutes: number; max_minutes: number | null; jobs: number }[];
}

export interface StatsFailures {
  total: number;
  reasons: { reason: string; jobs: number }[];
}

export interface StatsCategory {
  category: string;
  label: string;
  bytes: number;
  share: number;
  jobs: number;
  succeeded: number;
  failed: number;
  recovered?: number;
  success_rate: number | null;
}

/** The source kinds of a job (GONZBD-ADR-19): the protocols the statistics are split by. */
export type Protocol = "nzb" | "http" | "torrent" | "remote" | "debrid";

/** One protocol of GET /api/v1/stats/protocols. */
export interface StatsProtocol {
  protocol: Protocol;
  bytes: number;
  jobs: number;
  succeeded: number;
  failed: number;
  success_rate: number | null;
  /** Bytes the protocol uploaded; 0 for all but torrent (GONZBD-323). */
  uploaded_bytes: number;
  /** Mean ratio of the seeds that ended in the range; null without one. */
  avg_ratio: number | null;
  /** Seeds that ended in the range because the ratio or the time limit was reached. */
  goal_met_count: number;
  /** Mean time the seeds that ended in the range actually seeded; null without one. */
  avg_seed_seconds: number | null;
}

export interface StatsProtocols {
  from: string;
  to: string;
  protocols: StatsProtocol[];
  /** Torrents sent to a debrid service that it already had; the rate leaves unknown checks out and is null without an answered check. */
  cache_hits: number;
  cache_checks: number;
  cache_unknown: number;
  cache_rate: number | null;
}

export interface StatsCategories {
  categories: StatsCategory[];
}

export interface StatsCost {
  available: boolean;
  note?: string;
  currency: string | null;
  total_cost: number | null;
  /** The most expensive job of the range; null when no job used a block-priced server. */
  top_job: {
    id: string;
    name: string;
    cost: number;
    currency: string;
    bytes: number;
  } | null;
  /** How to lower block use, from the measured lookups on fallback servers. */
  block_advice: {
    kind: "raise_connections" | "check_server";
    server_id: string;
    name: string;
    share: number;
    lookups: number;
    pushed: number;
    connections: number;
    suggested_connections: number;
    message: string;
  } | null;
  servers: {
    server_id: string;
    name: string;
    fallback: boolean;
    bytes: number;
    cost: number | null;
    currency?: string;
    per?: "block" | "month";
  }[];
  months: { month: string; bytes: number; cost: number | null }[];
  quota: {
    server_id: string;
    name: string;
    fallback: boolean;
    quota_bytes: number;
    used_bytes: number;
    daily_rate_bytes: number;
    days_left: number | null;
    runs_out: string | null;
    next_reset?: string;
  }[];
}

/** GET /api/v1/dashboard/discover (GONZBD-331). */
export interface DiscoverItem {
  kind: "nzb" | "torrent";
  title: string;
  /** Bytes, 0 when the feed does not say. */
  size: number;
  /** The name of the feed the item came from. */
  indexer: string;
  feed_id: string;
  at: string;
  age_seconds: number;
}

export interface DiscoverFeed {
  /** An indexer or an RSS feed that is on exists. */
  available: boolean;
  limit: number;
  items: DiscoverItem[];
}

/** GET /api/v1/torrents/peers/countries and the stream topic "torrents.peer_countries" (GONZBD-334). */
export interface PeerCountries {
  /** Most peers first; `country` is an ISO 3166-1 code, empty for peers that could not be placed. */
  countries: {
    country: string;
    peers: number;
    up_bps: number;
    down_bps: number;
  }[];
  attribution: {
    available: boolean;
    source: string;
    source_url: string;
    licence: string;
    built?: string;
  };
}
