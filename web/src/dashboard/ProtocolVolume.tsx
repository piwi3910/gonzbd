import { useEffect, useMemo, useState } from "react";
import { api } from "../api/client.ts";
import type { MetricsSeriesProtocols } from "../api/types.ts";
import { Meter } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { formatBytes, formatSpeed, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { protocolName } from "../statistics/model.ts";
import { rangeSeconds } from "./hooks.ts";
import { pollMsFor } from "./liveSeries.ts";
import { volumeStep } from "./ServerVolume.tsx";

// A series column of the chart data (keyof of the protocol entry), not a digest read.
const DECODED_COL =
  "decoded_bytes_per_sec" as const satisfies keyof MetricsSeriesProtocols["protocols"][number];

/** The mean of the steps that hold a sample; 0 when none does. */
const mean = (xs: (number | null)[]) => {
  const v = xs.filter((x): x is number => x != null);
  return v.length === 0 ? 0 : v.reduce((a, b) => a + b, 0) / v.length;
};

/**
 * The speed and the volume of the range split by protocol, the source kind of the jobs (GONZBD-223):
 * Usenet is all there is today, every other protocol adds a row. Nothing is shown while it loads or
 * when the server has no such series, so an older server shows what it did before.
 */
export function ProtocolVolume({ range }: { range: string }) {
  useSpeedMode();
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
  const rows = useMemo(
    () =>
      (data?.protocols ?? []).map((p) => ({
        ...p,
        name: protocolName(p.protocol),
        speed: mean(p[DECODED_COL]),
      })),
    [data],
  );
  const total = rows.reduce((a, r) => a + r.decoded_bytes_total, 0);
  if (!data || total === 0) return null;
  return (
    <div className="gz-volume" aria-labelledby="dash-protocols">
      <h3 id="dash-protocols" className="gz-panel__title">
        {t("statistics.protocol.title")}
      </h3>
      <table
        className="gz-volume__table"
        aria-label={t("dashboard.dashboard.protocols.table")}
      >
        <thead>
          <tr>
            <th scope="col">{t("statistics.protocol.col.protocol")}</th>
            <th scope="col">{t("dashboard.dashboard.average")}</th>
            <th scope="col">{t("dashboard.dashboard.volume.decoded")}</th>
            <th scope="col">{t("dashboard.dashboard.volume.share")}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r, i) => (
            <tr key={r.protocol}>
              <th scope="row">
                <span
                  aria-hidden="true"
                  className="gz-volume__dot"
                  style={{ background: `var(--az-chart-${(i % 6) + 1})` }}
                />
                {r.name}
              </th>
              <td className="gz-mono">{formatSpeed(r.speed)}</td>
              <td className="gz-mono">{formatBytes(r.decoded_bytes_total)}</td>
              <td>
                <Meter
                  label={r.name}
                  size="md"
                  value={(r.decoded_bytes_total / total) * 100}
                />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
