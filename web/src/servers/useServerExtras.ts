import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type {
  Account,
  MetricsSeries,
  QuotaForecast,
  ServerEntry,
} from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";

export const SERIES_WINDOW_S = 3600;
export const SERIES_STEP_S = 300;
const SERIES_POLL_MS = 15000;
const FORECAST_POLL_MS = 30000;

/** Runs `load` now and then every `ms` while the page is visible. */
function usePoll(load: () => Promise<void>, ms: number, deps: unknown[]) {
  useEffect(() => {
    let alive = true;
    const run = () => {
      if (document.visibilityState === "hidden" || !alive) return;
      void load();
    };
    run();
    const t = setInterval(run, ms);
    document.addEventListener("visibilitychange", run);
    window.addEventListener("focus", run);
    return () => {
      alive = false;
      clearInterval(t);
      document.removeEventListener("visibilitychange", run);
      window.removeEventListener("focus", run);
    };
  }, deps);
}

/** Per server, the last hour of network speed for its sparkline. */
export function useServerSeries(
  ids: string[],
): Record<string, (number | null)[]> {
  const live = useLive();
  const [series, setSeries] = useState<Record<string, (number | null)[]>>({});
  const key = ids.join(",");
  usePoll(
    async () => {
      if (key === "") return;
      const list = key.split(",");
      const results = await Promise.allSettled(
        list.map((id) =>
          api<MetricsSeries>(
            `/api/v1/metrics/series?window=${SERIES_WINDOW_S}s&step=${SERIES_STEP_S}s&server=${encodeURIComponent(id)}`,
          ),
        ),
      );
      setSeries((prev) => {
        const next = { ...prev };
        results.forEach((r, i) => {
          if (r.status === "fulfilled")
            next[list[i]!] = r.value.network_bytes_per_sec ?? [];
        });
        return next;
      });
    },
    SERIES_POLL_MS,
    [key, live.refetchTick],
  );
  return series;
}

/** Quota forecasts of the servers that have a quota. */
export function useForecasts(
  servers: ServerEntry[],
): Record<string, QuotaForecast> {
  const [forecasts, setForecasts] = useState<Record<string, QuotaForecast>>({});
  const key = servers
    .filter((s) => s.id && s.quota_bytes > 0)
    .map((s) => s.id)
    .join(",");
  usePoll(
    async () => {
      if (key === "") return;
      const list = key.split(",");
      const results = await Promise.allSettled(
        list.map((id) =>
          api<QuotaForecast>(
            `/api/v1/servers/${encodeURIComponent(id)}/quota/forecast`,
          ),
        ),
      );
      setForecasts((prev) => {
        const next = { ...prev };
        results.forEach((r, i) => {
          if (r.status === "fulfilled") next[list[i]!] = r.value;
        });
        return next;
      });
    },
    FORECAST_POLL_MS,
    [key],
  );
  return forecasts;
}

/** The shared provider accounts, refreshed while the page is visible. */
export function useAccounts(): {
  accounts: Account[];
  reload: () => void;
} {
  const live = useLive();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [tick, setTick] = useState(0);
  const reload = useCallback(() => setTick((t) => t + 1), []);
  usePoll(
    async () => {
      try {
        const list = await api<Account[]>("/api/v1/accounts");
        setAccounts(Array.isArray(list) ? list : []);
      } catch {
        // The accounts card keeps what it has; the servers still work.
      }
    },
    5000,
    [tick, live.refetchTick],
  );
  return { accounts, reload };
}
