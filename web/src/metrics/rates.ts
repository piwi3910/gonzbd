// The one place that decides which number is "the speed". Every component that shows a rate reads it
// through a selector here and formats it with formatSpeed (format.ts, which follows the speed-unit
// preference), so one quantity cannot show two figures. A guard test (rates.guard.test.ts) fails when a
// component reads a raw rate field or formats a rate itself.
//
// The quantities:
//   decoded  what the engine decoded per second, all jobs ("Download speed" everywhere, "decoded")
//   network  what crossed the wire per second, all servers ("on the wire")
//   write    what the writers put on disk per second
//   server   one server's wire rate; job: one job's own speed (they differ from the totals)

import { useEffect, useState } from "react";
import type { MetricsSummary } from "../diagnostics/types.ts";
import {
  downloadSpeed,
  METRICS_STALE_MS,
  type StreamState,
} from "../events/stream.ts";
import { useLive } from "../events/useEventStream.ts";

// ---- from one telemetry digest (the same digest gives the same figures) ----

/** Decoded bytes per second of a digest. */
export const decodedRate = (m: MetricsSummary): number =>
  Math.max(0, m.decoded_bytes_per_sec);

/** Wire bytes per second of a digest. */
export const networkRate = (m: MetricsSummary): number =>
  Math.max(0, m.network_bytes_per_sec);

/** Bytes per second the writers put on disk, from a digest. */
export const writeRate = (m: MetricsSummary): number =>
  Math.max(0, m.local?.write_bytes_per_sec ?? 0);

// ---- from the live stream, with the freshness rule ----

const freshDigest = (s: StreamState, now: number): MetricsSummary | null =>
  s.metrics && now - s.metricsAt <= METRICS_STALE_MS ? s.metrics : null;

const idle = (s: StreamState): boolean =>
  !!(s.status?.downloads_paused || s.summary?.downloads_paused);

/** The download speed (decoded, all jobs): the digest, or the job sum when it is stale; 0 while paused. */
export const decodedSpeed = downloadSpeed;

/** The wire speed of all servers: the fresh digest's, else 0; 0 while paused. */
export function networkSpeed(s: StreamState, now: number): number {
  const m = freshDigest(s, now);
  return m && !idle(s) ? networkRate(m) : 0;
}

/** The write speed: the fresh digest's, else 0; 0 while paused. */
export function writeSpeed(s: StreamState, now: number): number {
  const m = freshDigest(s, now);
  return m && !idle(s) ? writeRate(m) : 0;
}

/**
 * One server's wire speed: the fresh digest's figure for it, else `fallback` (the server's statistics
 * endpoint), else 0.
 */
export function serverSpeed(
  s: StreamState,
  id: string,
  now: number,
  fallback?: number,
): number {
  const d = freshDigest(s, now)?.servers?.find((x) => x.id === id);
  return Math.max(0, d?.network_bytes_per_sec ?? fallback ?? 0);
}

/** One job's own speed: the live progress when there is one, else the job's last known speed. */
export const jobSpeed = (
  live: { speed: number } | undefined,
  job: { speed: number },
): number => (live ? live.speed : job.speed);

/** One protocol's decoded speed (GONZBD-281): the fresh digest's figure for it, else 0; 0 while paused. */
export function protocolSpeed(
  s: StreamState,
  protocol: string,
  now: number,
): number {
  const p = freshDigest(s, now)?.protocols?.find(
    (x) => x.protocol === protocol,
  );
  return p && !idle(s) ? Math.max(0, p.decoded_bytes_per_sec) : 0;
}

export interface Rates {
  decoded: number;
  network: number;
  write: number;
  server: (id: string, fallback?: number) => number;
  protocol: (protocol: string) => number;
}

/** The rates of the live stream, re-read every second so a stale digest ages out. */
export function useRates(): Rates {
  const { stream } = useLive();
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, []);
  return {
    decoded: decodedSpeed(stream, now),
    network: networkSpeed(stream, now),
    write: writeSpeed(stream, now),
    server: (id, fallback) => serverSpeed(stream, id, now, fallback),
    protocol: (protocol) => protocolSpeed(stream, protocol, now),
  };
}
