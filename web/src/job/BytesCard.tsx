import type { JobServers } from "../api/types.ts";
import { ChartLegend, LineChart, Meter } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { chartSeries, SERVER_COLORS, SERVER_TONES } from "./model.ts";

/** Where the bytes came from: the split by server and each server's speed over time. */
export function BytesCard({ data }: { data: JobServers | null }) {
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
          Where the bytes came from
        </h2>
      </div>
      {servers.length === 0 ? (
        <p className="gz-panel__sub">
          {data
            ? "No server has delivered anything for this job yet."
            : "Loading…"}
        </p>
      ) : (
        <>
          <Meter
            size="lg"
            label={`${formatBytes(total)} downloaded`}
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
              value: formatBytes(s.bytes),
            }))}
          />
          {series.length > 0 && (
            <LineChart
              height={120}
              label="Speed of each server for this job, in MiB per second"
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
