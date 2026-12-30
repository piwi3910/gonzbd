import { useMemo, useState, type ReactNode } from "react";
import { SpeedUnit } from "../ui/SpeedUnit.tsx";
import type {
  StatsCategory,
  StatsCost,
  StatsHeatmap,
  StatsProtocol,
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
  formatFixed,
  formatMoney,
  formatNumber,
  formatPercent,
  formatSpeed,
  locale,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { rich } from "../dashboard/rich.tsx";
import { AccuracyPanel, ProviderPanel } from "../forecast/StatsPanels.tsx";
import { useForecastStats } from "../forecast/statsApi.ts";
import { useProtocolHealth } from "../protocols/health.tsx";
import { protocolInUse } from "../protocols/inUse.ts";
import { sourcesHref } from "../router.ts";
import { Icon } from "../ds/index.ts";

/** avg_mbps and mean_mbps are decimal megabytes per second. */
const MBPS = 1e6;
import { PageHead } from "../shell/PageHead.tsx";
import { ErrorAlert, LoadingBlock } from "../states/States.tsx";
import { UserUseCard } from "./UserUse.tsx";
import { useProtocolStats, useSplitVolume, useStatistics } from "./hooks.ts";
import {
  axisLabels,
  bucketLabel,
  durationLabel,
  fillGaps,
  limitSeries,
  longDate,
  protocolName,
  RANGES,
  rangeSpan,
  reasonInfo,
  splitUnit,
  volumeCsv,
  type RangeValue,
} from "./model.ts";
import "./statistics.css";

/** Monday to Sunday, short, in the language in force (2024-01-01 was a Monday). */
const weekdays = () =>
  Array.from({ length: 7 }, (_, i) =>
    new Date(2024, 0, 1 + i).toLocaleDateString(locale(), {
      weekday: "short",
    }),
  );
const HOUR_LABELS = ["00", "06", "12", "18", "23"];

const pct = (v: number, digits = 1) => formatPercent(v, digits);
const count = (n: number) => formatNumber(n);

/** The missing-rate chart reads fractions as hundredths of a thousandth so tick labels keep their decimals. */
const RATE_SCALE = 1e5;
const rateTick = (v: number) => {
  const p = v / 1000;
  return `${p >= 1 ? formatFixed(p, 1) : formatFixed(p, 2)}%`;
};

const money = formatMoney;

/** What the volume chart is split by. */
type VolumeBy = "server" | "category" | "protocol";

/** Long-term statistics from the daily rollups. */
export function Statistics() {
  const [range, setRange] = useState<RangeValue>("30d");
  // The volume is split by protocol first: Usenet servers are one protocol's detail (GONZBD-282).
  const [by, setBy] = useState<VolumeBy>("protocol");
  const usenet = protocolInUse(useProtocolHealth(), "nzb");
  const { data, error, reload } = useStatistics(range);
  const splitVolume = useSplitVolume(range, by === "server" ? null : by);
  const protocols = useProtocolStats(range);
  const { providers, accuracy } = useForecastStats(range);

  const csv = () => {
    const v = by !== "server" && splitVolume ? splitVolume : data?.volume;
    if (!v) return;
    const url = URL.createObjectURL(
      new Blob([volumeCsv(v)], { type: "text/csv" }),
    );
    const a = document.createElement("a");
    a.href = url;
    a.download = `gonzo-volume-${v.by}-${v.from}-${v.to}.csv`;
    document.body.append(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  };

  return (
    <>
      <PageHead
        eyebrow={t("statistics.page.eyebrow")}
        title={t("statistics.page.title")}
        sub={t("statistics.page.sub")}
        actions={
          <>
            <SegmentedControl
              options={RANGES.map((r) => ({
                value: r.value,
                label:
                  r.value === "All" ? t("statistics.page.range.all") : r.value,
              }))}
              value={range}
              onChange={(v) => setRange(v as RangeValue)}
              mono
              aria-label={t("statistics.page.range.aria")}
            />
            <Button
              variant="secondary"
              size="sm"
              icon="file-down"
              onClick={csv}
              disabled={!data}
            >
              {t("statistics.page.export")}
            </Button>
          </>
        }
      />
      {error && !data && (
        <ErrorAlert
          title={t("statistics.page.loadError")}
          action={
            <Button size="sm" variant="secondary" onClick={reload}>
              {t("common.retry")}
            </Button>
          }
        >
          {error}
        </ErrorAlert>
      )}
      {!data && !error && (
        <LoadingBlock label={t("statistics.page.loading")} cards={5} rows={4} />
      )}
      {data && (
        <>
          <Cards summary={data.summary} range={range} />
          <div className="gz-st-grid gz-st-grid--wide">
            <VolumeCard
              volume={
                by !== "server" && splitVolume ? splitVolume : data.volume
              }
              by={by}
              onBy={setBy}
              loading={by !== "server" && !splitVolume}
              server={usenet}
            />
            {protocols && <ProtocolCard rows={protocols.protocols} />}
          </div>
          <div className="gz-st-grid gz-st-grid--wide">
            <CategoryCard rows={data.categories.categories} />
            <HeatCard heat={data.heatmap} />
          </div>
          <div className="gz-st-grid gz-st-grid--wide">
            <DurationCard
              buckets={data.durations.buckets}
              total={data.durations.total}
            />
            <FailureCard
              reasons={data.failures.reasons}
              total={data.failures.total}
            />
          </div>
          <UserUseCard range={range} />
          {accuracy && <AccuracyPanel data={accuracy} />}
          {usenet && (
            <UsenetSection
              summary={data.summary}
              volume={data.volume}
              cost={data.cost}
              providers={providers}
            />
          )}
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
  const span = rangeSpan(range);
  const change =
    s.previous_bytes > 0
      ? (s.bytes - s.previous_bytes) / s.previous_bytes
      : null;
  return (
    <div className="gz-st-cards">
      <StatCard
        label={t("statistics.cards.downloaded")}
        value={bytes}
        unit={bytesUnit}
        icon="cloud-download"
        delta={
          change == null
            ? undefined
            : {
                value: `${change >= 0 ? "+" : "−"}${formatFixed(Math.abs(change * 100), 0)}%`,
                direction: change >= 0 ? "up" : "down",
              }
        }
        sub={
          change == null
            ? t("statistics.cards.fromCounters")
            : t("statistics.cards.vsPrevious", { span })
        }
      />
      <StatCard
        label={t("statistics.cards.jobsFinished")}
        value={count(s.jobs)}
        icon="circle-check"
        sub={
          s.success_rate == null
            ? t("statistics.cards.noneInRange")
            : s.recovered
              ? t("statistics.cards.succeededRecovered", {
                  rate: pct(s.success_rate),
                  recovered: s.recovered,
                })
              : t("statistics.cards.succeeded", { rate: pct(s.success_rate) })
        }
      />
      <StatCard
        label={t("statistics.cards.avgSpeed")}
        value={avgNum}
        unit={avgUnit ? <SpeedUnit unit={avgUnit} /> : undefined}
        icon="gauge"
        sub={
          s.avg_mbps == null
            ? t("statistics.cards.noSamples")
            : t("statistics.cards.whileDownloading")
        }
      />
    </div>
  );
}

/**
 * What only Usenet has (GONZBD-282): the jobs repair saves, the articles a fallback server delivers, the
 * missing articles per server, the block quota and the provider detail. Nothing of it is about the
 * other protocols, so it is a section of its own, shown when Usenet is in use.
 */
function UsenetSection({
  summary: s,
  volume,
  cost,
  providers,
}: {
  summary: StatsSummary;
  volume: StatsVolume;
  cost: StatsCost;
  providers: ReturnType<typeof useForecastStats>["providers"];
}) {
  const share = s.fallback_share;
  return (
    <section
      className="gz-st-section"
      aria-labelledby="stats-usenet"
      data-section="usenet"
    >
      <h2 id="stats-usenet" className="gz-st-sectiontitle">
        <Icon name="newspaper" size={16} />
        <a href={sourcesHref("usenet")}>{t("app.route.usenet")}</a>
      </h2>
      <div className="gz-st-cards">
        <StatCard
          label={t("statistics.cards.savedByRepair")}
          value={count(s.repaired)}
          unit={t("statistics.cards.jobsUnit")}
          icon="wrench"
          sub={t("statistics.cards.wouldHaveFailed")}
        />
        <StatCard
          label={t("statistics.cards.fallbackUsed")}
          value={share == null ? "—" : formatFixed(share * 100, 2)}
          unit={share == null ? undefined : "%"}
          icon="layers"
          sub={
            share == null
              ? t("statistics.cards.noArticles")
              : t("statistics.cards.fallbackShare", {
                  size: formatBytes(s.fallback_bytes),
                })
          }
        />
      </div>
      <div className="gz-st-grid">
        <MissingCard volume={volume} />
        <QuotaCard cost={cost} />
      </div>
      {providers && <ProviderPanel data={providers} />}
    </section>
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
  server,
}: {
  volume: StatsVolume;
  by: VolumeBy;
  onBy: (v: VolumeBy) => void;
  loading: boolean;
  /** Offer the split by Usenet server: only while Usenet is in use. */
  server: boolean;
}) {
  const series = useMemo(
    () =>
      limitSeries(
        volume.by === "protocol"
          ? volume.series.map((s) => ({ ...s, label: protocolName(s.key) }))
          : volume.series,
      ),
    [volume.series, volume.by],
  );
  const bars = volume.buckets.map((b, i) => ({
    tip: t(
      volume.bucket === "week"
        ? "statistics.volume.tipWeek"
        : "statistics.volume.tip",
      {
        label: bucketLabel(b, volume.bucket),
        size: formatBytes(volume.totals[i] ?? 0),
      },
    ),
    values: series.map((s) => s.values[i] ?? 0),
  }));
  const empty = volume.totals.every((t) => t === 0);
  return (
    <Panel
      id="stats-volume"
      title={t("statistics.volume.title")}
      sub={t("statistics.volume.sub", { per: volume.bucket, by })}
      actions={
        <>
          <SegmentedControl
            options={[
              { value: "protocol", label: t("statistics.volume.protocol") },
              { value: "category", label: t("statistics.volume.category") },
              ...(server
                ? [{ value: "server", label: t("statistics.volume.server") }]
                : []),
            ]}
            value={by}
            onChange={(v) => onBy(v as VolumeBy)}
            aria-label={t("statistics.volume.splitAria")}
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
        <Empty>{t("statistics.volume.loadingSplit")}</Empty>
      ) : empty ? (
        <Empty>{t("statistics.volume.empty")}</Empty>
      ) : (
        <StackedBars
          bars={bars}
          labels={axisLabels(volume.buckets, volume.bucket)}
          label={t("statistics.volume.aria", {
            per: volume.bucket,
            by,
            series: series
              .map((s) => `${s.label} ${formatBytes(s.total)}`)
              .join(", "),
          })}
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
      title={t("statistics.missing.title")}
      sub={t("statistics.missing.sub")}
    >
      {any ? (
        <>
          <LineChart
            series={chart}
            labels={axisLabels(volume.buckets, volume.bucket)}
            height={160}
            area={false}
            format={rateTick}
            label={t("statistics.missing.aria")}
          />
          <ChartLegend
            items={servers.map((s, i) => ({
              label: s.label,
              value:
                s.missing_rate_total == null
                  ? "—"
                  : `${formatFixed(s.missing_rate_total * 100, 2)}%`,
              color: `var(--az-chart-${(i % 6) + 1})`,
            }))}
          />
        </>
      ) : (
        <Empty>{t("statistics.missing.empty")}</Empty>
      )}
    </Panel>
  );
}

function CategoryCard({ rows }: { rows: StatsCategory[] }) {
  return (
    <section className="az-card gz-st-table" aria-labelledby="stats-categories">
      <div className="gz-st-tablehead">
        <h2 id="stats-categories" className="gz-st-title">
          {t("statistics.category.title")}
        </h2>
      </div>
      <div style={{ overflowX: "auto" }}>
        <table className="az-table gz-st-t">
          <thead>
            <tr>
              <th scope="col" style={{ width: "20%" }}>
                {t("statistics.category.col.category")}
              </th>
              <th scope="col" style={{ width: "38%" }}>
                {t("statistics.category.col.share")}
              </th>
              <th scope="col" style={{ width: "14%", textAlign: "right" }}>
                {t("statistics.category.col.volume")}
              </th>
              <th scope="col" style={{ width: "12%", textAlign: "right" }}>
                {t("statistics.category.col.jobs")}
              </th>
              <th scope="col" style={{ width: "16%", textAlign: "right" }}>
                {t("statistics.category.col.success")}
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 && (
              <tr>
                <td colSpan={5}>
                  <Empty>{t("statistics.category.empty")}</Empty>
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

/** Bytes and jobs per protocol, the source kind of the jobs (GONZBD-223). */
function ProtocolCard({ rows }: { rows: StatsProtocol[] }) {
  const total = rows.reduce((n, r) => n + r.bytes, 0);
  return (
    <section className="az-card gz-st-table" aria-labelledby="stats-protocols">
      <div className="gz-st-tablehead">
        <h2 id="stats-protocols" className="gz-st-title">
          {t("statistics.protocol.title")}
        </h2>
      </div>
      <div style={{ overflowX: "auto" }}>
        <table className="az-table gz-st-t">
          <thead>
            <tr>
              <th scope="col" style={{ width: "20%" }}>
                {t("statistics.protocol.col.protocol")}
              </th>
              <th scope="col" style={{ width: "38%" }}>
                {t("statistics.category.col.share")}
              </th>
              <th scope="col" style={{ width: "14%", textAlign: "right" }}>
                {t("statistics.category.col.volume")}
              </th>
              <th scope="col" style={{ width: "12%", textAlign: "right" }}>
                {t("statistics.category.col.jobs")}
              </th>
              <th scope="col" style={{ width: "16%", textAlign: "right" }}>
                {t("statistics.category.col.success")}
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => {
              const share = total > 0 ? r.bytes / total : 0;
              return (
                <tr key={r.protocol}>
                  <td>
                    <span className="gz-chip gz-st-chip">
                      {protocolName(r.protocol)}
                    </span>
                  </td>
                  <td>
                    <Meter
                      value={share * 100}
                      tone="mint"
                      label={undefined}
                      valueLabel={`${Math.round(share * 100)}%`}
                    />
                  </td>
                  <td className="gz-st-num">{formatBytes(r.bytes)}</td>
                  <td className="gz-st-num">{count(r.jobs)}</td>
                  <td className="gz-st-num">
                    {r.success_rate == null ? "—" : pct(r.success_rate)}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </section>
  );
}

function HeatCard({ heat: h }: { heat: StatsHeatmap }) {
  useSpeedMode();
  const days = weekdays();
  return (
    <Panel
      id="stats-heat"
      title={t("statistics.heat.title")}
      sub={t("statistics.heat.sub")}
    >
      {h.samples === 0 ? (
        <Empty>{t("statistics.heat.empty")}</Empty>
      ) : (
        <Heatmap
          rows={days}
          cells={h.cells}
          labels={HOUR_LABELS}
          tip={(r, c, v) =>
            t("statistics.heat.tip", {
              day: days[r] ?? "",
              hour: String(c).padStart(2, "0"),
              value:
                v == null ? t("statistics.heat.idle") : formatSpeed(v * MBPS),
            })
          }
          label={
            h.mean_mbps == null
              ? t("statistics.heat.aria")
              : t("statistics.heat.ariaOverall", {
                  speed: formatSpeed(h.mean_mbps * MBPS),
                })
          }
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
      title={t("statistics.duration.title")}
      sub={t("statistics.duration.sub")}
    >
      {total === 0 ? (
        <Empty>{t("statistics.duration.empty")}</Empty>
      ) : (
        <Histogram
          bars={buckets.map((b) => ({
            label: durationLabel(b.min_minutes, b.max_minutes),
            value: b.jobs,
          }))}
          label={t("statistics.duration.aria")}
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
      title={t("statistics.failure.title")}
      sub={t("statistics.failure.sub", { count: total })}
    >
      {total === 0 && <Empty>{t("statistics.failure.empty")}</Empty>}
      {reasons.map((r) => {
        const info = reasonInfo(r.reason);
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
      title={t("statistics.quota.title")}
      sub={
        q
          ? t("statistics.quota.sub", { name: q.name })
          : t("statistics.quota.subNone")
      }
    >
      {!q ? (
        <Empty>{t("statistics.quota.empty")}</Empty>
      ) : (
        <>
          <Meter
            value={(q.used_bytes / q.quota_bytes) * 100}
            tone="auto"
            size="lg"
            label={t("statistics.quota.used", {
              used: formatBytes(q.used_bytes),
              total: formatBytes(q.quota_bytes),
            })}
            valueLabel={`${Math.round((q.used_bytes / q.quota_bytes) * 100)}%`}
          />
          <p className="gz-st-text">
            {q.days_left == null || q.runs_out == null
              ? t("statistics.quota.noTraffic")
              : rich((p) => t("statistics.quota.lasts", p), {
                  rate: (
                    <span className="gz-mono">
                      {formatBytes(q.daily_rate_bytes)}
                    </span>
                  ),
                  days: (
                    <b>
                      {t("statistics.quota.days", {
                        count: Math.round(q.days_left),
                      })}
                    </b>
                  ),
                  date: <span className="gz-mono">{longDate(q.runs_out)}</span>,
                })}{" "}
            {priced &&
              (cost.top_job
                ? rich((p) => t("statistics.quota.pricedTop", p), {
                    amount: (
                      <span className="gz-mono">
                        {money(fallbackCost, cost.currency)}
                      </span>
                    ),
                    job: (
                      <a
                        href={`#/job/${cost.top_job.id}`}
                        title={cost.top_job.name}
                      >
                        {t("statistics.quota.topJob")}
                      </a>
                    ),
                    jobCost: (
                      <span className="gz-mono">
                        {money(cost.top_job.cost, cost.top_job.currency)}
                      </span>
                    ),
                  })
                : rich((p) => t("statistics.quota.priced", p), {
                    amount: (
                      <span className="gz-mono">
                        {money(fallbackCost, cost.currency)}
                      </span>
                    ),
                  }))}
          </p>
        </>
      )}
      {cost.block_advice && (
        <Callout kind="tip" title={t("statistics.quota.blockTip")}>
          {cost.block_advice.message}
        </Callout>
      )}
      {cost.note && !cost.available && (
        <Callout kind="note" title={t("statistics.quota.noCost")}>
          {t("statistics.quota.noCostBody")}
        </Callout>
      )}
    </Panel>
  );
}
