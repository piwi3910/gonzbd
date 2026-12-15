import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { rangeBounds, type RangeValue } from "../statistics/model.ts";

export type ProviderBandKey =
  "lt_1d" | "lt_7d" | "lt_30d" | "lt_1y" | "lt_3y" | "older";

export interface ProviderBand {
  band: string;
  found: number;
  missing: number;
  errors: number;
  success_rate: number | null;
  fill_lookups: number;
  unique: number;
}

export interface ProviderStat {
  server_id: string;
  name: string;
  fallback: boolean;
  configured: boolean;
  enabled: boolean;
  unique_share: number;
  suggest_drop: boolean;
  total: ProviderBand;
  bands: ProviderBand[];
}

/** GET /api/v1/stats/providers */
export interface ProvidersResult {
  from: string;
  to: string;
  bands: ProviderBandKey[];
  articles: number;
  min_samples: number;
  thresholds: {
    min_fill_lookups: number;
    min_articles: number;
    share_below: number;
  };
  servers: ProviderStat[];
}

export interface AccuracyCell {
  class: "likely" | "doubtful" | "unlikely" | "unknown";
  completed: number;
  failed: number;
  cancelled: number;
  pending: number;
}

/** GET /api/v1/stats/forecast-accuracy */
export interface Accuracy {
  from: string;
  to: string;
  ended: number;
  likely_completed: number | null;
  unlikely_failed: number | null;
  confusion: AccuracyCell[];
  series: {
    day: string;
    completed: Record<string, number>;
    failed: Record<string, number>;
  }[];
}

/**
 * The provider and forecast panels of the Statistics screen. They load next to
 * the rest and a failure leaves them out instead of failing the page.
 */
export function useForecastStats(range: RangeValue): {
  providers: ProvidersResult | null;
  accuracy: Accuracy | null;
} {
  const [state, setState] = useState<{
    providers: ProvidersResult | null;
    accuracy: Accuracy | null;
  }>({ providers: null, accuracy: null });
  useEffect(() => {
    let alive = true;
    const { from, to } = rangeBounds(range);
    const q = `from=${from}&to=${to}`;
    const soft = <T>(p: Promise<T>) => p.catch(() => null);
    void Promise.all([
      soft(api<ProvidersResult>(`/api/v1/stats/providers?${q}`)),
      soft(api<Accuracy>(`/api/v1/stats/forecast-accuracy?${q}`)),
    ]).then(([providers, accuracy]) => {
      if (alive) setState({ providers, accuracy });
    });
    return () => {
      alive = false;
    };
  }, [range]);
  return state;
}
