import { useMemo, useState, type ReactNode } from "react";
import type {
  StatsCategory,
  StatsCost,
  StatsHeatmap,
  StatsSeries,
  StatsSummary,
  StatsVolume,
} from "../api/types.ts";
import {
  Button,
  Callout,
  ChartLegend,
  Heatmap,
  Histogram,
  LineChart,
  Meter,
  SegmentedControl,
  StackedBars,
  StatCard,
} from "../ds/index.ts";
import {
  formatBytes,
  formatMoney,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";

/** avg_mbps and mean_mbps are decimal megabytes per second. */
const MBPS = 1e6;
import { PageHead } from "../shell/PageHead.tsx";
import { ErrorAlert, LoadingBlock } from "../states/States.tsx";
import { useCategoryVolume, useStatistics } from "./hooks.ts";
import {
  axisLabels,
  bucketLabel,
  durationLabel,
  fillGaps,
  limitSeries,
  longDate,
  RANGES,
  REASONS,
  splitUnit,
  volumeCsv,
  type RangeValue,
} from "./model.ts";
import "./statistics.css";

const WEEKDAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"];
const HOUR_LABELS = ["00", "06", "12", "18", "23"];
const PER = { day: "day", week: "week", month: "month" };

const pct = (v: number, digits = 1) => `${(v * 100).toFixed(digits)}%`;
const count = (n: number) => n.toLocaleString("en-US");

/** The missing-rate chart reads fractions as hundredths of a thousandth so tick labels keep their decimals. */
const RATE_SCALE = 1e5;
const rateTick = (v: number) => {
  const p = v / 1000;
  return `${p >= 1 ? p.toFixed(1) : p.toFixed(2)}%`;
};

const money = formatMoney;

/** Long-term statistics from the daily rollups. */
export function Statistics() {
  const [range, setRange] = useState<RangeValue>("30d");
  const [by, setBy] = useState<"server" | "category">("server");
  const { data, error, reload } = useStatistics(range);
  const catVolume = useCategoryVolume(range, by === "category");

  const csv = () => {
    const v = by === "category" && catVolume ? catVolume : data?.volume;
    if (!v) return;
    const url = URL.createObjectURL(
      new Blob([volumeCsv(v)], { type: "text/csv" }),
    );
    const a = document.createElement("a");
    a.href = url;
    a.download = `gonzbd-volume-${v.by}-${v.from}-${v.to}.csv`;
    document.body.append(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  };

  return (
    <>
      <PageHead
        eyebrow="Insights"
        title="Statistics"
        sub="What gonzbd has done for you, measured from job records and server counters"
        actions={
          <>
            <SegmentedControl
              options={RANGES.map((r) => r.value)}
              value={range}
              onChange={(v) => setRange(v as RangeValue)}
              mono
              aria-label="Range"
            />
            <Button
              variant="secondary"
              size="sm"
              icon="file-down"
              onClick={csv}
              disabled={!data}
            >
              Export
            </Button>
          </>
        }
      />
      {error && !data && (
        <ErrorAlert
          title="Could not load the statistics"
          action={
            <Button size="sm" variant="secondary" onClick={reload}>
              Retry
            </Button>
          }
        >
          {error}
        </ErrorAlert>
      )}
      {!data && !error && (
        <LoadingBlock label="Loading statistics…" cards={5} rows={4} />
      )}
      {data && (
        <>
          <Cards summary={data.summary} range={range} />
          <div className="gz-st-grid gz-st-grid--wide">
            <VolumeCard
              volume={by === "category" && catVolume ? catVolume : data.volume}
              by={by}
              onBy={setBy}
              loading={by === "category" && !catVolume}
            />
            <MissingCard volume={data.volume} />
          </div>
          <div className="gz-st-grid gz-st-grid--wide">
            <CategoryCard rows={data.categories.categories} />
            <HeatCard heat={data.heatmap} />
          </div>
          <div className="gz-st-grid">
            <DurationCard
              buckets={data.durations.buckets}
              total={data.durations.total}
            />
            <FailureCard
              reasons={data.failures.reasons}
              total={data.failures.total}
            />
            <QuotaCard cost={data.cost} />
          </div>
        </>
      )}
    </>
  );
}

function Cards({
  summary: s,
  range,
}: {
  summary: StatsSummary;
  range: RangeValue;
}) {
  useSpeedMode();
  const [bytes, bytesUnit] = splitUnit(formatBytes(s.bytes));
  const [avgNum, avgUnit] =
    s.avg_mbps == null
      ? ["—", undefined]
      : splitUnit(formatSpeed(s.avg_mbps * MBPS));
  const span = RANGES.find((r) => r.value === range)?.label;
  const change =
    s.previous_bytes > 0
      ? (s.bytes - s.previous_bytes) / s.previous_bytes
      : null;
  const share = s.fallback_share;
  return (
    <div className="gz-st-cards">
      <StatCard
        label="Downloaded"
        value={bytes}
        unit={bytesUnit}
        icon="cloud-download"
        delta={
          change == null
            ? undefined
            : {
                value: `${change >= 0 ? "+" : "−"}${Math.abs(change * 100).toFixed(0)}%`,
                direction: change >= 0 ? "up" : "down",
              }
        }
        sub={
          change == null ? "from the servers' counters" : `vs. previous ${span}`
        }
      />
      <StatCard
        label="Jobs finished"
        value={count(s.jobs)}
        icon="circle-check"
        sub={
          s.success_rate == null
            ? "none in this range"
            : `${pct(s.success_rate)} succeeded`
        }
      />
      <StatCard
        label="Average speed"
        value={avgNum}
        unit={avgUnit}
        icon="gauge"
        sub={
          s.avg_mbps == null ? "no downloads sampled yet" : "while downloading"
        }
      />
      <StatCard
        label="Saved by repair"
        value={count(s.repaired)}
        unit="jobs"
        icon="wrench"
        sub="would have failed without par2"
      />
      <StatCard
        label="Fallback used"
        value={share == null ? "—" : (share * 100).toFixed(2)}
        unit={share == null ? undefined : "%"}
        icon="layers"
        sub={
          share == null
            ? "no articles counted yet"
            : `of articles, ${formatBytes(s.fallback_bytes)} from fallback servers`
        }
      />
    </div>
  );
}

function Panel({
  title,
  sub,
  actions,
  children,
  id,
}: {
  title: string;
  sub?: string;
  actions?: ReactNode;
  children: ReactNode;
  id: string;
}) {
  return (
    <section className="az-card gz-st-panel" aria-labelledby={id}>
      <div className="gz-st-head">
        <div>
          <h2 id={id} className="gz-st-title">
            {title}
          </h2>
          {sub && <p className="gz-st-sub">{sub}</p>}
        </div>
        {actions && <div className="gz-st-actions">{actions}</div>}
      </div>
      {children}
    </section>
  );
}

const Empty = ({ children }: { children: ReactNode }) => (
  <p className="gz-st-empty">{children}</p>
);

function VolumeCard({
  volume,
  by,
  onBy,
  loading,
}: {
  volume: StatsVolume;
  by: "server" | "category";
  onBy: (v: "server" | "category") => void;
  loading: boolean;
}) {
  const series = useMemo(() => limitSeries(volume.series), [volume.series]);
  const bars = volume.buckets.map((b, i) => ({
    tip: `${bucketLabel(b, volume.bucket)}${volume.bucket === "week" ? " (week)" : ""}: ${formatBytes(volume.totals[i] ?? 0)}`,
    values: series.map((s) => s.values[i] ?? 0),
  }));
  const empty = volume.totals.every((t) => t === 0);
  return (
    <Panel
      id="stats-volume"
      title="Daily volume"
      sub={`Volume per ${PER[volume.bucket]}, by ${by}`}
      actions={
        <>
          <SegmentedControl
            options={[
              { value: "server", label: "Server" },
              { value: "category", label: "Category" },
            ]}
            value={by}
            onChange={(v) => onBy(v as "server" | "category")}
            aria-label="Split volume by"
          />
          <ChartLegend
            items={series.map((s, i) => ({
              label: s.label,
              color: `var(--az-chart-${(i % 6) + 1})`,
            }))}
          />
        </>
      }
    >
      {loading ? (
        <Empty>Loading the split…</Empty>
      ) : empty ? (
        <Empty>Nothing was downloaded in this range.</Empty>
      ) : (
        <StackedBars
          bars={bars}
          labels={axisLabels(volume.buckets, volume.bucket)}
          label={`Volume per ${PER[volume.bucket]} by ${by}, ${series.map((s) => `${s.label} ${formatBytes(s.total)}`).join(", ")}`}
        />
      )}
    </Panel>
  );
}

function MissingCard({ volume }: { volume: StatsVolume }) {
  const servers: StatsSeries[] = volume.series.filter((s) => s.missing_rate);
  const chart = servers.map((s, i) => ({
    data: fillGaps(s.missing_rate!).map((v) => v * RATE_SCALE),
    color: `var(--az-chart-${(i % 6) + 1})`,
  }));
  const any = servers.some((s) => s.missing_rate!.some((v) => v != null));
  return (
    <Panel
      id="stats-missing"
      title="Missing articles by server"
      sub="% of requested articles, daily"
    >
      {any ? (
        <>
          <LineChart
            series={chart}
            labels={axisLabels(volume.buckets, volume.bucket)}
            height={160}
            area={false}
            format={rateTick}
            label="Share of requested articles reported missing, by server"
          />
          <ChartLegend
            items={servers.map((s, i) => ({
              label: s.label,
              value:
                s.missing_rate_total == null
                  ? "—"
                  : `${(s.missing_rate_total * 100).toFixed(2)}%`,
              color: `var(--az-chart-${(i % 6) + 1})`,
            }))}
          />
        </>
      ) : (
        <Empty>No article results have been counted in this range yet.</Empty>
      )}
    </Panel>
  );
}

function CategoryCard({ rows }: { rows: StatsCategory[] }) {
  return (
    <section className="az-card gz-st-table" aria-labelledby="stats-categories">
      <div className="gz-st-tablehead">
        <h2 id="stats-categories" className="gz-st-title">
          By category
        </h2>
      </div>
      <div style={{ overflowX: "auto" }}>
        <table className="az-table gz-st-t">
          <thead>
            <tr>
              <th scope="col" style={{ width: "20%" }}>
                Category
              </th>
              <th scope="col" style={{ width: "38%" }}>
                Share of bytes
              </th>
              <th scope="col" style={{ width: "14%", textAlign: "right" }}>
                Volume
              </th>
              <th scope="col" style={{ width: "12%", textAlign: "right" }}>
                Jobs
              </th>
              <th scope="col" style={{ width: "16%", textAlign: "right" }}>
                Success
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 && (
              <tr>
                <td colSpan={5}>
                  <Empty>No jobs finished in this range.</Empty>
                </td>
              </tr>
            )}
            {rows.map((c) => (
              <tr key={c.category || "\u0000"}>
                <td>
                  <span className="gz-chip gz-st-chip">{c.label}</span>
                </td>
                <td>
                  <Meter
                    value={c.share * 100}
                    tone="mint"
                    label={undefined}
                    valueLabel={`${Math.round(c.share * 100)}%`}
                  />
                </td>
                <td className="gz-st-num">{formatBytes(c.bytes)}</td>
                <td className="gz-st-num">{count(c.jobs)}</td>
                <td className="gz-st-num">
                  {c.success_rate == null ? "—" : pct(c.success_rate)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}

function HeatCard({ heat: h }: { heat: StatsHeatmap }) {
  useSpeedMode();
  return (
    <Panel
      id="stats-heat"
      title="When downloads run"
      sub="Average speed by hour of day and weekday"
    >
      {h.samples === 0 ? (
        <Empty>
          No speed samples in this range. They are collected while downloads
          run.
        </Empty>
      ) : (
        <Heatmap
          rows={WEEKDAYS}
          cells={h.cells}
          labels={HOUR_LABELS}
          tip={(r, c, v) =>
            `${WEEKDAYS[r]} ${String(c).padStart(2, "0")}:00 · ${v == null ? "idle" : formatSpeed(v * MBPS)}`
          }
          label={`Average speed by weekday and hour${h.mean_mbps == null ? "" : `, ${formatSpeed(h.mean_mbps * MBPS)} overall`}`}
        />
      )}
    </Panel>
  );
}

function DurationCard({
  buckets,
  total,
}: {
  buckets: { min_minutes: number; max_minutes: number | null; jobs: number }[];
  total: number;
}) {
  return (
    <Panel
      id="stats-duration"
      title="Time to done"
      sub="Jobs by total minutes from queue to output"
    >
      {total === 0 ? (
        <Empty>No jobs completed in this range.</Empty>
      ) : (
        <Histogram
          bars={buckets.map((b) => ({
            label: durationLabel(b.min_minutes, b.max_minutes),
            value: b.jobs,
          }))}
          label="Completed jobs by minutes from queue to output"
        />
      )}
    </Panel>
  );
}

function FailureCard({
  reasons,
  total,
}: {
  reasons: { reason: string; jobs: number }[];
  total: number;
}) {
  return (
    <Panel
      id="stats-failures"
      title="Why jobs failed"
      sub={`${count(total)} ${total === 1 ? "failure" : "failures"} in range`}
    >
      {total === 0 && (
        <Empty>No job failed or was cancelled in this range.</Empty>
      )}
      {reasons.map((r) => {
        const info = REASONS[r.reason] ?? {
          label: r.reason,
          tone: "warn" as const,
        };
        return (
          <Meter
            key={r.reason}
            value={(r.jobs / Math.max(1, total)) * 100}
            tone={info.tone}
            label={info.label}
            valueLabel={String(r.jobs)}
          />
        );
      })}
    </Panel>
  );
}

function QuotaCard({ cost }: { cost: StatsCost }) {
  const q = cost.quota.find((x) => x.fallback) ?? cost.quota[0];
  const fallbackCost = cost.servers
    .filter((s) => s.fallback && s.cost != null)
    .reduce((a, s) => a + (s.cost ?? 0), 0);
  const priced =
    cost.available && cost.servers.some((s) => s.fallback && s.cost != null);
  return (
    <Panel
      id="stats-quota"
      title="Quota forecast"
      sub={
        q ? `${q.name} at its rate of the last 7 days` : "Servers with a quota"
      }
    >
      {!q ? (
        <Empty>
          No server has a quota. Set one on a server to see when it runs out.
        </Empty>
      ) : (
        <>
          <Meter
            value={(q.used_bytes / q.quota_bytes) * 100}
            tone="auto"
            size="lg"
            label={`${formatBytes(q.used_bytes)} of ${formatBytes(q.quota_bytes)} used`}
            valueLabel={`${Math.round((q.used_bytes / q.quota_bytes) * 100)}%`}
          />
          <p className="gz-st-text">
            {q.days_left == null || q.runs_out == null ? (
              <>
                No traffic in the last 7 days, so there is nothing to forecast.
              </>
            ) : (
              <>
                At{" "}
                <span className="gz-mono">
                  {formatBytes(q.daily_rate_bytes)}
                </span>{" "}
                a day the quota lasts about{" "}
                <b>{Math.round(q.days_left)} days</b>, until around{" "}
                <span className="gz-mono">{longDate(q.runs_out)}</span>.
              </>
            )}{" "}
            {priced && (
              <>
                Fallback cost this month:{" "}
                <span className="gz-mono">
                  {money(fallbackCost, cost.currency)}
                </span>
                {cost.top_job ? (
                  <>
                    ;{" "}
                    <a
                      href={`#/job/${cost.top_job.id}`}
                      title={cost.top_job.name}
                    >
                      most expensive job
                    </a>{" "}
                    <span className="gz-mono">
                      {money(cost.top_job.cost, cost.top_job.currency)}
                    </span>
                  </>
                ) : null}
                .
              </>
            )}
          </p>
        </>
      )}
      {cost.block_advice && (
        <Callout kind="tip" title="Lower block use">
          {cost.block_advice.message}
        </Callout>
      )}
      {cost.note && !cost.available && (
        <Callout kind="note" title="No cost yet">
          Gonzbd records the bytes each server delivers every day, so the cost
          appears here as soon as a server has a price.
        </Callout>
      )}
    </Panel>
  );
}
