// Pure state machine for the /api/v1/events stream (internal/events). The
// hook in useEventStream.ts feeds it; keeping it pure makes the gap and
// refetch rules testable without a browser.

import type {
  Job,
  PeerCountries,
  QueueStage,
  QueueSummary,
  Status,
} from "../api/types.ts";
import type { ActivityEvent, LogEntry } from "../activity/model.ts";
import type { MetricsSummary } from "../diagnostics/types.ts";

/** Live progress of one running job (engine.Progress, topic "job"). */
export interface Progress {
  jobId: string;
  bytesDone: number;
  bytesTotal: number;
  speed: number;
  etaSeconds: number;
  articlesTotal: number;
  articlesOk: number;
  articlesMissing: number;
  articlesFailed: number;
  waiting: boolean;
  paused: boolean;
  stage: QueueStage;
  stageProgress: number;
  filesTotal: number;
  filesDone: number;
  /** Where a debrid job's item is at the service ("" otherwise) and how far it is, 0 to 100. */
  remote?: string;
  remotePercent?: number;
  /** Client clock (ms) when the update arrived, to expire stale entries. */
  at: number;
}

/** A server whose connections the tuner lowered (topic "tuner", internal/tuning Lowered). */
export interface TunerNotice {
  server_id: string;
  name: string;
  from: number;
  to: number;
  kind: string;
  reason: string;
  at: string;
}

export interface StreamState {
  /** Sequence of the last hello/batch seen; null before the first hello. */
  seq: number | null;
  progress: Record<string, Progress>;
  /** Job snapshots from the "jobs" topic in the latest batch. */
  jobUpdates: Job[];
  status: Status | null;
  /** Latest telemetry digest from the "metrics" topic (about every 2 s). */
  metrics: MetricsSummary | null;
  /** When `metrics` arrived (client clock, ms); 0 before the first digest. */
  metricsAt: number;
  /** Latest "queue.summary": counts, bytes remaining, ETA. */
  summary: QueueSummary | null;
  /** Rises on every "storage" or "schedule" event, so views can reload. */
  storageTick: number;
  scheduleTick: number;
  /** New activity entries from the "activity" topic in the latest batch. */
  activity: ActivityEvent[];
  /** Rises with every batch that carried activity entries. */
  activityTick: number;
  /** New log lines from the "log" topic in the latest batch. */
  logLines: LogEntry[];
  /** Rises with every batch that carried log lines. */
  logTick: number;
  /** Servers the tuner slowed down, from the "tuner" topic in the latest batch. */
  tuner: TunerNotice[];
  /** Rises with every batch that carried a tuner notice. */
  tunerTick: number;
  /** Rises with every batch that carried a "notifications" event (GONZBD-207). */
  notifyTick: number;
  /** Rises with every batch that carried an "integrations" event (GONZBD-211). */
  integrationsTick: number;
  /** Latest "torrents.peer_countries" body (GONZBD-334); null before the first one. */
  peerCountries: PeerCountries | null;
}

export type StreamEvent =
  | { type: "hello"; seq: number; gap: boolean }
  | {
      type: "batch";
      seq: number;
      items: { topic: string; key: string; data: unknown }[];
    };

export const initialStream: StreamState = {
  seq: null,
  progress: {},
  jobUpdates: [],
  status: null,
  metrics: null,
  metricsAt: 0,
  summary: null,
  storageTick: 0,
  scheduleTick: 0,
  activity: [],
  activityTick: 0,
  logLines: [],
  logTick: 0,
  tuner: [],
  tunerTick: 0,
  notifyTick: 0,
  integrationsTick: 0,
  peerCountries: null,
};

/** Progress older than this no longer counts towards the speed total. */
export const STALE_MS = 3000;

type Rec = Record<string, unknown>;

function num(d: Rec, ...keys: string[]): number {
  for (const k of keys) {
    const v = d[k];
    if (typeof v === "number" && Number.isFinite(v)) return v;
  }
  return 0;
}

function bool(d: Rec, ...keys: string[]): boolean {
  for (const k of keys) if (typeof d[k] === "boolean") return d[k];
  return false;
}

/**
 * Reads an engine progress payload. engine.Progress has no JSON tags yet, so
 * the keys are the Go field names and ETA is a Duration in nanoseconds; the
 * snake_case keys are accepted too so tagging the struct later is harmless.
 */
export function parseProgress(
  key: string,
  data: unknown,
  now: number,
): Progress | null {
  if (!data || typeof data !== "object") return null;
  const d = data as Rec;
  const id =
    typeof d.JobID === "string"
      ? d.JobID
      : typeof d.job_id === "string"
        ? d.job_id
        : key;
  const etaSeconds =
    "eta_seconds" in d ? num(d, "eta_seconds") : num(d, "ETA", "eta") / 1e9;
  return {
    jobId: id,
    bytesDone: num(d, "BytesDone", "bytes_done"),
    bytesTotal: num(d, "BytesTotal", "bytes_total"),
    speed: num(d, "Speed", "speed"),
    etaSeconds,
    articlesTotal: num(d, "ArticlesTotal", "articles_total"),
    articlesOk: num(d, "ArticlesOK", "articles_ok"),
    articlesMissing: num(d, "ArticlesMissing", "articles_missing"),
    articlesFailed: num(d, "ArticlesFailed", "articles_failed"),
    waiting: bool(d, "Waiting", "waiting"),
    paused: bool(d, "Paused", "paused"),
    stage: (typeof d.stage === "string" ? d.stage : "") as QueueStage,
    stageProgress: num(d, "stage_progress"),
    filesTotal: num(d, "files_total"),
    filesDone: num(d, "files_done"),
    remote: typeof d.remote === "string" ? d.remote : "",
    remotePercent: num(d, "remote_percent"),
    at: now,
  };
}

/**
 * Applies one event. `refetch` is true when the client can no longer trust its
 * copy of the queue: after every hello (first connect or reconnect) and when
 * the batch sequence jumps, because the server does not replay.
 */
export function reduceStream(
  s: StreamState,
  ev: StreamEvent,
  now: number,
): { state: StreamState; refetch: boolean } {
  if (ev.type === "hello") {
    return {
      state: {
        ...s,
        seq: ev.seq,
        jobUpdates: [],
        activity: [],
        logLines: [],
        tuner: [],
      },
      refetch: true,
    };
  }
  const gap = s.seq !== null && ev.seq !== s.seq + 1;
  const progress = { ...s.progress };
  const jobUpdates: Job[] = [];
  let status = s.status;
  let metrics = s.metrics;
  let metricsAt = s.metricsAt;
  let summary = s.summary;
  let storageTick = s.storageTick;
  let scheduleTick = s.scheduleTick;
  const activity: ActivityEvent[] = [];
  const logLines: LogEntry[] = [];
  const tuner: TunerNotice[] = [];
  let peerCountries = s.peerCountries;
  let notified = false;
  let integrated = false;
  for (const it of ev.items) {
    if (it.topic === "job") {
      const p = parseProgress(it.key, it.data, now);
      if (p) progress[it.key] = p;
    } else if (it.topic === "jobs" && it.data && typeof it.data === "object") {
      jobUpdates.push(it.data as Job);
    } else if (
      it.topic === "status" &&
      it.data &&
      typeof it.data === "object"
    ) {
      status = it.data as Status;
    } else if (
      it.topic === "metrics" &&
      it.data &&
      typeof it.data === "object"
    ) {
      metrics = it.data as MetricsSummary;
      metricsAt = now;
    } else if (
      it.topic === "queue.summary" &&
      it.data &&
      typeof it.data === "object"
    ) {
      summary = it.data as QueueSummary;
    } else if (it.topic === "storage") {
      storageTick++;
    } else if (it.topic === "schedule") {
      scheduleTick++;
    } else if (
      it.topic === "activity" &&
      it.data &&
      typeof it.data === "object"
    ) {
      activity.push(it.data as ActivityEvent);
    } else if (
      it.topic === "tuner" &&
      it.data &&
      typeof it.data === "object" &&
      typeof (it.data as Rec).server_id === "string"
    ) {
      const d = it.data as Rec;
      tuner.push({
        server_id: d.server_id as string,
        name: typeof d.name === "string" ? d.name : (d.server_id as string),
        from: num(d, "from"),
        to: num(d, "to"),
        kind: typeof d.kind === "string" ? d.kind : "",
        reason: typeof d.reason === "string" ? d.reason : "",
        at: typeof d.at === "string" ? d.at : "",
      });
    } else if (
      it.topic === "torrents.peer_countries" &&
      it.data &&
      typeof it.data === "object" &&
      Array.isArray((it.data as Rec).countries)
    ) {
      peerCountries = it.data as PeerCountries;
    } else if (it.topic === "notifications") {
      notified = true;
    } else if (it.topic === "integrations") {
      integrated = true;
    } else if (it.topic === "log" && it.data && typeof it.data === "object") {
      const lines = (it.data as { lines?: unknown }).lines;
      if (Array.isArray(lines)) logLines.push(...(lines as LogEntry[]));
    }
  }
  return {
    state: {
      seq: ev.seq,
      progress,
      jobUpdates,
      status,
      metrics,
      metricsAt,
      summary,
      storageTick,
      scheduleTick,
      activity,
      activityTick: s.activityTick + (activity.length > 0 ? 1 : 0),
      logLines,
      logTick: s.logTick + (logLines.length > 0 ? 1 : 0),
      tuner,
      tunerTick: s.tunerTick + (tuner.length > 0 ? 1 : 0),
      notifyTick: s.notifyTick + (notified ? 1 : 0),
      integrationsTick: s.integrationsTick + (integrated ? 1 : 0),
      peerCountries,
    },
    refetch: gap,
  };
}

/** Progress entries received recently enough to still be running. */
export function liveProgress(s: StreamState, now: number): Progress[] {
  return liveOf(s.progress, now);
}

const liveOf = (progress: Record<string, Progress>, now: number): Progress[] =>
  Object.values(progress).filter((p) => now - p.at <= STALE_MS);

/** Combined speed of the live jobs among `progress`, in bytes per second. */
export const speedOf = (
  progress: Record<string, Progress>,
  now: number,
): number =>
  liveOf(progress, now).reduce((sum, p) => sum + (p.paused ? 0 : p.speed), 0);

/** A telemetry digest older than this is not used for the speed (it comes every 2 s). */
export const METRICS_STALE_MS = 6000;

/** The telemetry digest and when it arrived. */
export type Digest = Pick<StreamState, "metrics" | "metricsAt">;

/**
 * The download speed in bytes per second: the engine-wide decoded rate of the
 * latest telemetry digest (all jobs, the figure the charts draw), or, when no
 * digest arrived in the last 6 s, the sum of the live job speeds.
 */
export function speedFrom(
  progress: Record<string, Progress>,
  digest: Digest,
  now: number,
): number {
  const m = digest.metrics;
  if (m && now - digest.metricsAt <= METRICS_STALE_MS) {
    return Math.max(0, m.decoded_bytes_per_sec);
  }
  return speedOf(progress, now);
}

/**
 * The one figure for "the download speed": the tab title, the top bar, the
 * Dashboard and the queue header all read it, so they cannot disagree. It is 0
 * while downloads are paused.
 */
export function downloadSpeed(s: StreamState, now: number): number {
  if (s.status?.downloads_paused || s.summary?.downloads_paused) return 0;
  return speedFrom(s.progress, s, now);
}

/** Reconnect delay after the nth consecutive failure: 1s, 2s, 4s ... 15s. */
export function backoffMs(attempt: number): number {
  return Math.min(15000, 1000 * 2 ** Math.max(0, attempt - 1));
}
