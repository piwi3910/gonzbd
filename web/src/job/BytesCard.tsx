import { t } from "../i18n/index.ts";
import type { JobServers } from "../api/types.ts";
import { ChartLegend, LineChart, Meter } from "../ds/index.ts";
import {
  formatBytes,
  formatMoney,
  speedChartUnit,
  speedUnitSpoken,
  useSpeedMode,
} from "../format.ts";
import { RepliesBlock } from "../servers/RepliesBlock.tsx";
import { chartSeries, SERVER_COLORS, SERVER_TONES } from "./model.ts";

/** Where the bytes came from: the split by server and each server's speed over time. */
export function BytesCard({ data }: { data: JobServers | null }) {
  const mode = useSpeedMode();
  const servers = data?.servers ?? [];
  const total = data?.total_bytes ?? 0;
  const { data: series, labels } = chartSeries(servers);
  const split = servers
    .map((s) => `${s.name} ${Math.round(s.share * 100)}%`)
    .join(" · ");
  return (
    <section className="az-card gz-panel" aria-labelledby="job-bytes">
      <div className="gz-panel__head">
        <h2 id="job-bytes" className="gz-panel__title">
          {t("job.bytes.title")}
        </h2>
      </div>
      {servers.length === 0 ? (
        <p className="gz-panel__sub">
          {data ? t("job.bytes.none") : t("common.loading")}
        </p>
      ) : (
        <>
          <Meter
            size="lg"
            label={t("job.bytes.downloaded", { size: formatBytes(total) })}
            valueLabel={split}
            segments={servers.map((s, i) => ({
              value: s.share * 100,
              tone: SERVER_TONES[i % SERVER_TONES.length],
            }))}
          />
          <ChartLegend
            items={servers.map((s, i) => ({
              label: s.name,
              color: SERVER_COLORS[i % SERVER_COLORS.length],
              value:
                s.cost != null
                  ? `${formatBytes(s.bytes)} · ${formatMoney(s.cost, s.currency)}`
                  : formatBytes(s.bytes),
            }))}
          />
          {servers.map((s) => (
            <RepliesBlock
              key={s.id}
              replies={s.replies}
              name={s.name}
              endpoints={s.endpoints}
            />
          ))}
          {data?.cost != null && (
            <p className="gz-panel__sub" data-testid="job-cost">
              {t("job.bytes.cost")}{" "}
              <span className="gz-mono">
                {formatMoney(data.cost, data.currency)}
              </span>{" "}
              {t("job.bytes.costNote")}
            </p>
          )}
          {series.length > 0 && (
            <LineChart
              height={120}
              label={t("job.bytes.chart", {
                unit: speedUnitSpoken(speedChartUnit(mode).unit),
              })}
              labels={labels}
              series={series.map((d, i) => ({
                data: d,
                color: SERVER_COLORS[i % SERVER_COLORS.length],
              }))}
            />
          )}
        </>
      )}
    </section>
  );
}
