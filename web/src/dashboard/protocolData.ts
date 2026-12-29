import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type {
  MetricsSeriesProtocols,
  QueueList,
  QueueProtocol,
  SeedingList,
} from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { rangeSeconds } from "./hooks.ts";
import { pollMsFor } from "./liveSeries.ts";
import { volumeStep } from "./ServerVolume.tsx";

const QUEUE_POLL_MS = 5000;
const SEEDING_POLL_MS = 10000;

/** The queue split by protocol (GET /api/v1/queue/protocols); empty until it loads and on an older server. */
export function useQueueProtocols(): QueueProtocol[] {
  const live = useLive();
  const [list, setList] = useState<QueueProtocol[]>([]);
  const total = live.stream.summary?.total;
  const active = live.stream.summary?.active_downloads;
  useEffect(() => {
    let alive = true;
    const load = () =>
      api<{ protocols: QueueProtocol[] }>("/api/v1/queue/protocols").then(
        (r) => alive && setList(r.protocols ?? []),
        () => alive && setList([]),
      );
    void load();
    const timer = setInterval(() => void load(), QUEUE_POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [live.refetchTick, total, active]);
  return list;
}

/** The jobs a debrid service works on, with where each is at the service. */
export function useDebridJobs(enabled: boolean): QueueList["jobs"] {
  const live = useLive();
  const [jobs, setJobs] = useState<QueueList["jobs"]>([]);
  useEffect(() => {
    if (!enabled) return;
    let alive = true;
    const load = () =>
      api<QueueList>("/api/v1/queue?kind=debrid&limit=100").then(
        (r) => alive && setJobs(r.jobs ?? []),
        () => alive && setJobs([]),
      );
    void load();
    const timer = setInterval(() => void load(), QUEUE_POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [enabled, live.refetchTick, live.stream.summary?.total]);
  return jobs;
}

export interface TorrentTotals {
  /** Torrents in the client, downloading or seeding. */
  jobs: number;
  /** The ones of them that seed. */
  seeding: number;
  peers: number;
  uploadedBytes: number;
  sizeBytes: number;
  /** uploaded / size over every torrent with data; null when there is none. */
  ratio: number | null;
  /** Bytes per second uploaded between the last two polls; null until there are two. */
  uploadPerSecond: number | null;
}

/** What the torrents give back, downloading ones included, from GET /api/v1/seeding; null until it loads. */
export function useSeedingTotals(enabled: boolean): TorrentTotals | null {
  const live = useLive();
  const [totals, setTotals] = useState<TorrentTotals | null>(null);
  const last = useRef<{ at: number; uploaded: number } | null>(null);
  useEffect(() => {
    if (!enabled) return;
    let alive = true;
    const load = () =>
      api<SeedingList>("/api/v1/seeding").then(
        (r) => {
          if (!alive) return;
          const seeding = (r.jobs ?? []).filter(
            (j) => j.seeding.state === "seeding",
          );
          // A server without the totals still answers for the torrents that seed.
          const t = r.totals ?? {
            torrents: seeding.length,
            seeding: seeding.length,
            peers: seeding.reduce((a, j) => a + j.seeding.peers, 0),
            uploaded_bytes: seeding.reduce(
              (a, j) => a + j.seeding.uploaded_bytes,
              0,
            ),
            size_bytes: seeding.reduce((a, j) => a + j.seeding.size_bytes, 0),
            ratio: null,
          };
          const uploaded = t.uploaded_bytes;
          const now = Date.now();
          const prev = last.current;
          last.current = { at: now, uploaded };
          setTotals({
            jobs: t.torrents,
            seeding: t.seeding,
            peers: t.peers,
            uploadedBytes: uploaded,
            sizeBytes: t.size_bytes,
            ratio:
              t.ratio ?? (t.size_bytes > 0 ? uploaded / t.size_bytes : null),
            uploadPerSecond:
              prev && now > prev.at
                ? Math.max(0, uploaded - prev.uploaded) /
                  ((now - prev.at) / 1000)
                : null,
          });
        },
        () => alive && setTotals(null),
      );
    void load();
    const timer = setInterval(() => void load(), SEEDING_POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [enabled, live.refetchTick]);
  return totals;
}

/** The speed and the volume of the range split by protocol; null while it loads and on a server with no such series. */
export function useProtocolSeries(
  range: string,
): MetricsSeriesProtocols | null {
  const live = useLive();
  const win = rangeSeconds(range);
  const step = volumeStep(win);
  const [data, setData] = useState<MetricsSeriesProtocols | null>(null);
  useEffect(() => {
    let alive = true;
    const load = () =>
      api<MetricsSeriesProtocols>(
        `/api/v1/metrics/series/protocols?window=${win}s&step=${step}s`,
      ).then(
        (d) => alive && setData(d),
        () => alive && setData(null),
      );
    const wake = () => {
      if (document.visibilityState !== "hidden") void load();
    };
    void load();
    const timer = setInterval(() => void load(), pollMsFor(win));
    document.addEventListener("visibilitychange", wake);
    return () => {
      alive = false;
      clearInterval(timer);
      document.removeEventListener("visibilitychange", wake);
    };
  }, [win, step, live.refetchTick]);
  return data;
}
