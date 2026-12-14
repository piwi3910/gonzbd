import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type {
  StatsCategories,
  StatsCost,
  StatsDurations,
  StatsFailures,
  StatsHeatmap,
  StatsSummary,
  StatsVolume,
} from "../api/types.ts";
import { t } from "../i18n/index.ts";
import { dayString, rangeBounds, type RangeValue } from "./model.ts";

/** Rollups change slowly; the screen refreshes them about once a minute. */
const POLL_MS = 60000;

export interface StatsData {
  summary: StatsSummary;
  volume: StatsVolume;
  heatmap: StatsHeatmap;
  durations: StatsDurations;
  failures: StatsFailures;
  categories: StatsCategories;
  cost: StatsCost;
}

const q = (from: string, to: string) => `from=${from}&to=${to}`;

/** Loads every panel of the Statistics screen for the chosen range. */
export function useStatistics(range: RangeValue): {
  data: StatsData | null;
  error: string;
  reload: () => void;
} {
  const [data, setData] = useState<StatsData | null>(null);
  const [error, setError] = useState("");
  const [tick, setTick] = useState(0);
  const reload = useCallback(() => setTick((t) => t + 1), []);
  useEffect(() => {
    let alive = true;
    const load = async () => {
      const { from, to, bucket } = rangeBounds(range);
      const now = new Date();
      const month = dayString(new Date(now.getFullYear(), now.getMonth(), 1));
      try {
        const [
          summary,
          volume,
          heatmap,
          durations,
          failures,
          categories,
          cost,
        ] = await Promise.all([
          api<StatsSummary>(`/api/v1/stats/summary?${q(from, to)}`),
          api<StatsVolume>(
            `/api/v1/stats/volume?${q(from, to)}&bucket=${bucket}&by=server`,
          ),
          api<StatsHeatmap>(`/api/v1/stats/heatmap?${q(from, to)}`),
          api<StatsDurations>(`/api/v1/stats/durations?${q(from, to)}`),
          api<StatsFailures>(`/api/v1/stats/failures?${q(from, to)}`),
          api<StatsCategories>(`/api/v1/stats/categories?${q(from, to)}`),
          api<StatsCost>(`/api/v1/stats/cost?${q(month, dayString(now))}`),
        ]);
        if (!alive) return;
        setData({
          summary,
          volume,
          heatmap,
          durations,
          failures,
          categories,
          cost,
        });
        setError("");
      } catch (e) {
        if (alive)
          setError(
            e instanceof Error ? e.message : t("statistics.hooks.loadError"),
          );
      }
    };
    void load();
    const timer = setInterval(() => void load(), POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [range, tick]);
  return { data, error, reload };
}

/** The volume split by category, loaded once the chart is switched to it. */
export function useCategoryVolume(
  range: RangeValue,
  enabled: boolean,
): StatsVolume | null {
  const [vol, setVol] = useState<StatsVolume | null>(null);
  useEffect(() => {
    if (!enabled) return;
    let alive = true;
    const { from, to, bucket } = rangeBounds(range);
    api<StatsVolume>(
      `/api/v1/stats/volume?${q(from, to)}&bucket=${bucket}&by=category`,
    ).then(
      (v) => alive && setVol(v),
      () => alive && setVol(null),
    );
    return () => {
      alive = false;
    };
  }, [range, enabled]);
  return enabled ? vol : null;
}
