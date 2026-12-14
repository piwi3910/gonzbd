import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { MetricsSeries } from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { t } from "../i18n/index.ts";
import type {
  BenchMode,
  BenchmarkStatus,
  StageTotal,
  Verdict,
} from "./types.ts";

/** Windows of the screen; the series ring keeps 24 h. */
export const WINDOWS = [
  { value: "1m", seconds: 60 },
  { value: "5m", seconds: 300 },
  { value: "1h", seconds: 3600 },
  { value: "24h", seconds: 86400 },
] as const;
export type WindowValue = (typeof WINDOWS)[number]["value"];

export const windowSeconds = (v: string) =>
  WINDOWS.find((w) => w.value === v)?.seconds ?? 300;

/** About 60 points, in whole multiples of the sampler's 10 s slots. */
export const stepFor = (win: number) =>
  Math.max(10, Math.ceil(win / 60 / 10) * 10);

const POLL_MS = 10000;

interface Polled<T> {
  path: string;
  data: T | null;
  error: string;
}

function usePolled<T>(path: string): { data: T | null; error: string } {
  const live = useLive();
  const [state, setState] = useState<Polled<T>>({
    path,
    data: null,
    error: "",
  });
  useEffect(() => {
    let alive = true;
    const load = () =>
      api<T>(path).then(
        (d) => alive && setState({ path, data: d, error: "" }),
        (e: unknown) =>
          alive &&
          setState((s) => ({
            path,
            data: s.path === path ? s.data : null,
            error:
              e instanceof Error ? e.message : t("diagnostics.hooks.loadError"),
          })),
      );
    void load();
    const timer = setInterval(() => void load(), POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [path, live.refetchTick]);
  // Data of another window is not shown for this one.
  return state.path === path ? state : { data: null, error: "" };
}

/** The likely limit over the window, refreshed every few seconds. */
export function useVerdict(range: string) {
  return usePolled<Verdict>(
    `/api/v1/diagnostics/verdict?window=${windowSeconds(range)}s`,
  );
}

/**
 * The post-processing stage counts of the last 30 days (kept in the database,
 * so they survive restarts). `data` stays null when the route is absent.
 */
export function useStageCounts() {
  return usePolled<{ days: number; stages: StageTotal[] }>(
    "/api/v1/diagnostics/stages?days=30",
  );
}

/** The resource series of the window. */
export function useResources(range: string) {
  const win = windowSeconds(range);
  return usePolled<MetricsSeries>(
    `/api/v1/metrics/series?window=${win}s&step=${stepFor(win)}s`,
  );
}

const PATH = "/api/v1/diagnostics/benchmark";
export const BENCH_POLL_MS = 1500;

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

export interface BenchmarkControl {
  status: BenchmarkStatus | null;
  /** False once the routes answered 404: a build without the benchmark. */
  available: boolean;
  running: boolean;
  starting: boolean;
  error: string;
  start: (mode?: BenchMode) => Promise<void>;
}

/**
 * Starts the diagnostic benchmark (internal/diagnose) and follows it. The
 * routes may be absent in a build without the benchmark: a 404 means "not
 * available", not an error.
 */
export function useBenchmark(): BenchmarkControl {
  const [status, setStatus] = useState<BenchmarkStatus | null>(null);
  const [available, setAvailable] = useState(true);
  const [error, setError] = useState("");
  const [starting, setStarting] = useState(false);
  const stopped = useRef(false);

  const load = useCallback(async () => {
    try {
      const s = await api<BenchmarkStatus>(PATH);
      if (!stopped.current) {
        setStatus(s);
        setError("");
        setAvailable(true);
      }
    } catch (e) {
      if (stopped.current) return;
      if (e instanceof ApiError && e.status === 404) setAvailable(false);
      else setError(message(e));
    }
  }, []);

  useEffect(() => {
    stopped.current = false;
    // The state is set after the request resolves, not synchronously.
    // oxlint-disable-next-line react/set-state-in-effect
    void load();
    return () => {
      stopped.current = true;
    };
  }, [load]);

  const running = status?.state === "running";
  useEffect(() => {
    if (!running) return;
    const timer = setInterval(() => void load(), BENCH_POLL_MS);
    return () => clearInterval(timer);
  }, [running, load]);

  const start = useCallback(
    async (mode: BenchMode = "full") => {
      setStarting(true);
      setError("");
      try {
        await api(`${PATH}?mode=${mode}`, { method: "POST" });
        await load();
      } catch (e) {
        if (e instanceof ApiError && e.status === 404) setAvailable(false);
        else setError(message(e));
      } finally {
        setStarting(false);
      }
    },
    [load],
  );

  return { status, available, running, starting, error, start };
}

/**
 * The Grafana address an admin set in Settings, or "" while there is none (or
 * the setting cannot be read). It is read once: it changes rarely and is not
 * worth a poll.
 */
export function useGrafanaUrl(): string {
  const [url, setUrl] = useState("");
  useEffect(() => {
    let alive = true;
    api<{ grafana_url?: string }>("/api/v1/settings/metrics").then(
      (s) => alive && setUrl(s.grafana_url ?? ""),
      () => undefined,
    );
    return () => {
      alive = false;
    };
  }, []);
  return url;
}
