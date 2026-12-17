import { useEffect, useMemo, useState } from "react";
import { api } from "../api/client.ts";
import type { MetricsSeriesServers, ServerEntry } from "../api/types.ts";
import { Meter, SegmentedControl } from "../ds/index.ts";
import { StackedBars } from "../ds/bars.tsx";
import { useLive } from "../events/useEventStream.ts";
import { formatBytes, formatClock } from "../format.ts";
import { t } from "../i18n/index.ts";
import { RANGES, rangeSeconds } from "./hooks.ts";
import { pollMsFor } from "./liveSeries.ts";

/** Bucket width of the bars for a range: 1 min for an hour, 5 min for 6 h, 15 min for a day, an hour for a week, a day for a month. */
export const volumeStep = (windowSeconds: number) =>
  windowSeconds <= 3600
    ? 60
    : windowSeconds <= 6 * 3600
      ? 300
      : windowSeconds <= 86400
        ? 900
        : windowSeconds <= 7 * 86400
          ? 3600
          : 86400;

const stepText = (s: number) =>
  s < 3600
    ? t("dashboard.dashboard.step.min", { n: s / 60 })
    : s < 86400
      ? t("dashboard.dashboard.step.h", { n: s / 3600 })
      : t("dashboard.dashboard.step.d", { n: s / 86400 });

const when = (d: Date, step: number) =>
  step >= 3600
    ? `${d.toLocaleDateString(undefined, { day: "numeric", month: "short" })} ${formatClock(d)}`
    : formatClock(d);

/**
 * Downloaded volume per server over the range: the total of each server, its
 * share, and a stacked bar per bucket. Decoded bytes are what was actually
 * downloaded; the network figure is what crossed the wire. Gaps (the app was
 * not running) count as zero.
 */
export function ServerVolume({
  range,
  bare,
}: {
  range: string;
  bare?: boolean;
}) {
  const live = useLive();
  const win = rangeSeconds(range);
  const step = volumeStep(win);
  const [data, setData] = useState<MetricsSeriesServers | null>(null);
  const [names, setNames] = useState<Record<string, string>>({});
  const [error, setError] = useState(false);
  useEffect(() => {
    let alive = true;
    const load = () =>
      api<MetricsSeriesServers>(
        `/api/v1/metrics/series/servers?window=${win}s&step=${step}s`,
      ).then(
        (d) => {
          if (!alive) return;
          setData(d);
          setError(false);
        },
        () => alive && setError(true),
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
  useEffect(() => {
    api<ServerEntry[]>("/api/v1/servers").then(
      (list) =>
        setNames(
          Object.fromEntries(
            (Array.isArray(list) ? list : []).map((s) => [
              s.id ?? s.name,
              s.name,
            ]),
          ),
        ),
      () => undefined,
    );
  }, [live.refetchTick]);

  const rows = useMemo(
    () =>
      (data?.servers ?? [])
        .map((s) => ({ ...s, name: names[s.id] ?? s.id }))
        .sort((a, b) => b.decoded_bytes_total - a.decoded_bytes_total),
    [data, names],
  );
  const total = rows.reduce((a, r) => a + r.decoded_bytes_total, 0);
  const net = rows.reduce((a, r) => a + r.network_bytes_total, 0);
  const bars = useMemo(() => {
    if (!data) return [];
    const t0 = Date.parse(data.start);
    return Array.from({ length: data.points }, (_, i) => {
      const values = rows.map((r) => r.decoded_bytes[i] ?? 0);
      const at = when(
        new Date(t0 + i * data.step_seconds * 1000),
        data.step_seconds,
      );
      return {
        values,
        tip: rows
          .map((r, k) =>
            t("dashboard.dashboard.volume.tip", {
              time: at,
              name: r.name,
              size: formatBytes(values[k] ?? 0),
            }),
          )
          .join("\n"),
      };
    });
  }, [data, rows]);
  const labels = data
    ? [0, 1, 2, 3, 4].map((i) =>
        when(
          new Date(
            Date.parse(data.start) + (data.window_seconds * 1000 * i) / 4,
          ),
          data.step_seconds,
        ),
      )
    : [];

  return (
    <div className={bare ? "" : "gz-volume"} aria-labelledby="dash-volume">
      <h3 id="dash-volume" className="gz-panel__title">
        {t("dashboard.dashboard.volume.title")}
      </h3>
      <p className="gz-panel__sub">
        {t("dashboard.dashboard.volume.sub")} ·{" "}
        {t("dashboard.dashboard.volume.range", {
          range,
          step: stepText(step),
        })}
      </p>
      {error && !data ? (
        <p className="gz-none">{t("dashboard.dashboard.volume.error")}</p>
      ) : !data ? (
        <p className="gz-none">{t("dashboard.dashboard.volume.loading")}</p>
      ) : rows.length === 0 || total + net === 0 ? (
        <p className="gz-none">{t("dashboard.dashboard.volume.none")}</p>
      ) : (
        <>
          <StackedBars
            label={t("dashboard.dashboard.volume.chart")}
            bars={bars}
            labels={labels}
            height={120}
          />
          <table
            className="gz-volume__table"
            aria-label={t("dashboard.dashboard.volume.table")}
          >
            <thead>
              <tr>
                <th scope="col">{t("dashboard.dashboard.volume.server")}</th>
                <th scope="col">{t("dashboard.dashboard.volume.decoded")}</th>
                <th scope="col">{t("dashboard.dashboard.volume.network")}</th>
                <th scope="col">{t("dashboard.dashboard.volume.share")}</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r, i) => (
                <tr key={r.id}>
                  <th scope="row">
                    <span
                      aria-hidden="true"
                      className="gz-volume__dot"
                      style={{ background: `var(--az-chart-${(i % 6) + 1})` }}
                    />
                    {r.name}
                  </th>
                  <td className="gz-mono">
                    {formatBytes(r.decoded_bytes_total)}
                  </td>
                  <td className="gz-mono">
                    {formatBytes(r.network_bytes_total)}
                  </td>
                  <td>
                    <Meter
                      label={r.name}
                      size="md"
                      value={
                        total > 0 ? (r.decoded_bytes_total / total) * 100 : 0
                      }
                    />
                  </td>
                </tr>
              ))}
            </tbody>
            <tfoot>
              <tr>
                <th scope="row">{t("dashboard.dashboard.volume.total")}</th>
                <td className="gz-mono">{formatBytes(total)}</td>
                <td className="gz-mono">{formatBytes(net)}</td>
                <td />
              </tr>
            </tfoot>
          </table>
        </>
      )}
    </div>
  );
}

/** The Servers page's card: the same view with a range picker of its own. */
export function ServerVolumeCard() {
  const [range, setRange] = useState("24h");
  return (
    <section className="az-card gz-panel">
      <div className="gz-volume__range">
        <SegmentedControl
          options={RANGES.map((r) => r.value)}
          value={range}
          onChange={setRange}
          mono
          aria-label={t("dashboard.dashboard.timeRange")}
        />
      </div>
      <ServerVolume range={range} bare />
    </section>
  );
}
