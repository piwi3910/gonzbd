import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { useLive } from "../events/useEventStream.ts";
import { t } from "../i18n/index.ts";
import type { MetricsSnapshot, MetricsSummary } from "./types.ts";

/** Samples kept for the charts: 90 x 2 s is the last three minutes. */
export const HISTORY = 90;
/** Without a pushed sample for this long the view polls instead. */
export const FALLBACK_AFTER_MS = 6000;

export interface MetricsView {
  summary: MetricsSummary | null;
  history: MetricsSummary[];
  error: string;
}

/**
 * The live metrics digest: one fetch for the first paint, then the "metrics"
 * topic of the event stream (about every two seconds). If the stream is quiet
 * (reconnecting, or a proxy that buffers it) the view falls back to polling
 * the snapshot route so it never freezes silently.
 */
export function useMetrics(): MetricsView {
  const pushed = useLive().stream.metrics;
  const [fetched, setFetched] = useState<MetricsSummary | null>(null);
  const [history, setHistory] = useState<MetricsSummary[]>([]);
  const [error, setError] = useState("");
  const lastPush = useRef(0);
  const lastTime = useRef("");

  const take = useCallback((s: MetricsSummary) => {
    if (s.time === lastTime.current) return;
    lastTime.current = s.time;
    setHistory((h) => [...h, s].slice(-HISTORY));
  }, []);

  useEffect(() => {
    let cancelled = false;
    const load = async () => {
      if (document.visibilityState === "hidden") return;
      try {
        const snap = await api<MetricsSnapshot>("/api/v1/metrics");
        if (cancelled) return;
        setFetched(snap.summary);
        setError("");
        if (Date.now() - lastPush.current > FALLBACK_AFTER_MS)
          take(snap.summary);
      } catch (e) {
        if (!cancelled)
          setError(
            e instanceof Error
              ? e.message
              : t("diagnostics.useMetrics.loadError"),
          );
      }
    };
    void load();
    const timer = setInterval(() => {
      if (Date.now() - lastPush.current > FALLBACK_AFTER_MS) void load();
    }, FALLBACK_AFTER_MS);
    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [take]);

  useEffect(() => {
    if (!pushed) return;
    lastPush.current = Date.now();
    take(pushed);
  }, [pushed, take]);

  // History holds both pushed and polled samples, so the newest one wins.
  return {
    summary: history[history.length - 1] ?? pushed ?? fetched,
    history,
    error,
  };
}
