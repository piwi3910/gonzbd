import { decodedRate, networkRate, writeRate } from "../metrics/rates.ts";
import { useMemo, useState, type ReactNode } from "react";
import { apiUrl } from "../api/client.ts";
import type { MetricsSeries } from "../api/types.ts";
import {
  Alert,
  Button,
  ChartLegend,
  Icon,
  LineChart,
  Meter,
  SegmentedControl,
} from "../ds/index.ts";
import {
  formatBytes,
  formatFixed,
  formatSpeed,
  localizeRates,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { sourcesHref } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { ErrorAlert, LoadingBlock } from "../states/States.tsx";
import { Benchmark } from "./Benchmark.tsx";
import { DscpCard } from "./DscpCard.tsx";
import { HealthCard, SpeedTests } from "./Health.tsx";
import { useHealth } from "./health.ts";
import {
  useBenchmark,
  useGrafanaUrl,
  useStageCounts,
  useResources,
  useVerdict,
  WINDOWS,
  windowSeconds,
} from "./hooks.ts";
import {
  apiLabel,
  axisLabels,
  bytesPair,
  count,
  cores,
  cpuLimit,
  factText,
  ms,
  pct,
  resourceLines,
  secs,
  share,
  stageLabel,
  uptime,
} from "./model.ts";
import type { MetricsSummary, StageTotal, Verdict } from "./types.ts";
import { useMetrics } from "./useMetrics.ts";
import "./diagnostics.css";

function Kv({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="gz-kv">
      <span>{label}</span>
      <span className="gz-mono">{children}</span>
    </div>
  );
}

/** Diagnostics: the likely limit with its evidence, the pipeline, the process and the benchmark. */
export function Diagnostics() {
  useSpeedMode();
  const [range, setRange] = useState("5m");
  const { summary, history, error } = useMetrics();
  const verdict = useVerdict(range);
  const resources = useResources(range);
  const bench = useBenchmark();
  const grafana = useGrafanaUrl();
  const health = useHealth();

  return (
    <>
      <PageHead
        eyebrow={t("diagnostics.page.eyebrow")}
        title={t("diagnostics.page.title")}
        sub={t("diagnostics.page.sub")}
        actions={
          <>
            <SegmentedControl
              options={WINDOWS.map((w) => w.value)}
              value={range}
              onChange={setRange}
              mono
              aria-label={t("diagnostics.page.window.aria")}
            />
            {grafana ? (
              <a
                className="az-btn az-btn--ghost az-btn--sm"
                href={grafana}
                target="_blank"
                rel="noopener noreferrer"
              >
                <Icon name="external-link" size={13} />
                {t("diagnostics.page.grafana")}
              </a>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                icon="external-link"
                disabled
                title={t("diagnostics.page.grafana.none")}
              >
                {t("diagnostics.page.grafana")}
              </Button>
            )}
            <a
              className="az-btn az-btn--secondary az-btn--sm"
              href={apiUrl("/api/v1/diagnostics/bundle")}
              download
            >
              <Icon name="file-down" size={13} />
              {t("diagnostics.page.bundle")}
            </a>
            <Button
              variant="primary"
              size="sm"
              icon="gauge"
              disabled={!bench.available || bench.running || bench.starting}
              onClick={() => void bench.start()}
            >
              {t("diagnostics.page.run")}
            </Button>
          </>
        }
      />
      <VerdictAlert verdict={verdict.data} error={verdict.error} />
      <HealthCard
        report={health.data}
        error={health.error}
        refreshing={health.refreshing}
        available={health.available}
        onRefresh={() => void health.refresh()}
      />
      <DscpCard />
      {error && !summary && (
        <ErrorAlert title={t("diagnostics.page.loadError")}>{error}</ErrorAlert>
      )}
      {!summary ? (
        !error && (
          <LoadingBlock
            label={t("diagnostics.page.loading")}
            cards={4}
            rows={3}
          />
        )
      ) : (
        <Live
          s={summary}
          history={history}
          range={range}
          resources={resources.data}
          bench={bench}
        />
      )}
    </>
  );
}

function VerdictAlert({
  verdict,
  error,
}: {
  verdict: Verdict | null;
  error: string;
}) {
  const [open, setOpen] = useState(false);
  if (!verdict) {
    return error ? (
      <Alert tone="warn" title={t("diagnostics.verdict.error")}>
        {error}
      </Alert>
    ) : (
      <Alert
        tone="info"
        icon="sparkles"
        title={t("diagnostics.verdict.working")}
      />
    );
  }
  const named = verdict.cause !== "unknown";
  return (
    <>
      <Alert
        tone={named && verdict.cause !== "provider" ? "warn" : "info"}
        icon="sparkles"
        title={verdict.title}
        action={
          <Button
            variant="accent"
            size="sm"
            icon="sparkles"
            aria-expanded={open}
            aria-controls="dg-evidence"
            onClick={() => setOpen((o) => !o)}
          >
            {open
              ? t("diagnostics.verdict.hide")
              : t("diagnostics.verdict.show")}
          </Button>
        }
      >
        {localizeRates(verdict.summary)}
      </Alert>
      {(verdict.findings ?? []).map((f) => (
        <Alert key={f.code} tone="warn" icon="memory-stick" title={f.title}>
          {f.summary} {f.suggestion}
        </Alert>
      ))}
      {open && (
        <section
          id="dg-evidence"
          className="az-card gz-dg-panel"
          aria-label={t("diagnostics.verdict.evidence.aria")}
        >
          <div className="gz-dg-head">
            <div>
              <h2 className="gz-dg-title">
                {t("diagnostics.verdict.evidence")}
              </h2>
              <p className="gz-dg-sub">
                {t("diagnostics.verdict.samples", {
                  samples: verdict.samples,
                  label: verdict.confidence_label,
                  percent: Math.round(verdict.confidence * 100),
                })}
              </p>
            </div>
          </div>
          <div className="gz-dg-evgrid">
            {verdict.evidence.map((f) => (
              <div key={f.name} className="gz-kv gz-dg-ev">
                <span>
                  {f.label}
                  {f.note && <small>{localizeRates(f.note)}</small>}
                </span>
                <span className="gz-mono">{factText(f)}</span>
              </div>
            ))}
          </div>
          <ChartLegendScores scores={verdict.scores} />
        </section>
      )}
    </>
  );
}

const scoreLabels = (): Record<string, string> => ({
  provider: t("diagnostics.score.provider"),
  decode: t("diagnostics.score.decode"),
  disk: t("diagnostics.score.disk"),
  memory: t("diagnostics.score.memory"),
});

/** How close each stage is to its ceiling, 0 to 100. */
function ChartLegendScores({ scores }: { scores: Record<string, number> }) {
  return (
    <ChartLegend
      items={Object.entries(scoreLabels()).map(([k, label]) => ({
        label,
        value: `${Math.round((scores[k] ?? 0) * 100)}`,
      }))}
    />
  );
}

function Live({
  s,
  history,
  range,
  resources,
  bench,
}: {
  s: MetricsSummary;
  history: MetricsSummary[];
  range: string;
  resources: MetricsSeries | null;
  bench: ReturnType<typeof useBenchmark>;
}) {
  return (
    <>
      <PipelineCard s={s} />
      <div className="gz-dg-grid">
        <ProcessCard s={s} history={history} />
        <ResourcesCard s={s} range={range} series={resources} />
      </div>
      <ConnectionsCard s={s} />
      <div className="gz-dg-grid gz-dg-grid--3">
        <ApiCard s={s} />
        <Benchmark bench={bench} />
        <StagesCard s={s} />
      </div>
      <SpeedTests />
    </>
  );
}

function Stage({
  icon,
  name,
  value,
  sub,
  meter,
  meterValue,
  meterLabel,
}: {
  icon: string;
  name: string;
  value: string;
  sub: string;
  meter: number;
  meterValue: string;
  meterLabel: string;
}) {
  return (
    <div className="az-card gz-dg-stage">
      <span className="gz-dg-stage__name">
        <Icon name={icon} size={15} />
        {name}
      </span>
      <span className="gz-mono gz-dg-stage__value">{value}</span>
      <span className="gz-dg-stage__sub">{sub}</span>
      <Meter
        value={meter}
        tone="auto"
        label={meterLabel}
        valueLabel={meterValue}
      />
    </div>
  );
}

const Arrow = () => (
  <span className="gz-dg-arrow" aria-hidden="true">
    <Icon name="arrow-right" size={18} />
  </span>
);

export function PipelineCard({ s }: { s: MetricsSummary }) {
  useSpeedMode();
  const servers = (s.servers ?? []).filter((v) => v.enabled);
  const conns = servers.reduce((a, v) => a + v.active_connections, 0);
  const ceiling = servers.reduce((a, v) => a + v.connection_ceiling, 0);
  const depth = servers.reduce((a, v) => Math.max(a, v.pipeline_depth), 0);
  const inFlight = servers.reduce((a, v) => a + v.in_flight, 0);
  const l = s.local;
  const decodeShare = share(l.decode_cpu_percent, 100 * s.process.cpu_cores);
  const memShare = share(l.memory_in_use_bytes, l.memory_budget_bytes);
  const backlogShare = share(l.write_backlog_bytes, l.memory_budget_bytes);
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-pipe">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-pipe" className="gz-dg-title">
            {t("diagnostics.pipeline.title")}
          </h2>
          <p className="gz-dg-sub">{t("diagnostics.pipeline.sub")}</p>
        </div>
      </div>
      <div className="gz-dg-pipe">
        <Stage
          icon="network"
          name={t("diagnostics.pipeline.network")}
          value={formatSpeed(networkRate(s))}
          sub={t("diagnostics.pipeline.network.sub", {
            conns: count(conns),
            depth: count(depth),
            inFlight: count(inFlight),
          })}
          meter={share(conns, ceiling)}
          meterValue={pct(share(conns, ceiling))}
          meterLabel={t("diagnostics.pipeline.network.meter")}
        />
        <Arrow />
        <Stage
          icon="cpu"
          name={t("diagnostics.pipeline.decode")}
          value={formatSpeed(decodedRate(s))}
          sub={t("diagnostics.pipeline.decode.sub", {
            perSec: formatFixed(s.articles.per_sec, 0),
            cores: count(s.process.cpu_cores),
          })}
          meter={decodeShare}
          meterValue={pct(decodeShare)}
          meterLabel={t("diagnostics.pipeline.decode.meter")}
        />
        <Arrow />
        <Stage
          icon="memory-stick"
          name={t("diagnostics.pipeline.buffers")}
          value={formatBytes(l.memory_in_use_bytes)}
          sub={t("diagnostics.pipeline.buffers.sub", {
            budget: formatBytes(l.memory_budget_bytes),
            peak: formatBytes(l.write_backlog_peak_bytes),
          })}
          meter={memShare}
          meterValue={pct(memShare)}
          meterLabel={t("diagnostics.pipeline.buffers.meter")}
        />
        <Arrow />
        <Stage
          icon="hard-drive"
          name={t("diagnostics.pipeline.write")}
          value={formatSpeed(writeRate(s))}
          sub={t("diagnostics.pipeline.write.sub", {
            queue: count(l.write_queue_depth),
            latency: ms(l.write_latency_ms),
            backlog: formatBytes(l.write_backlog_bytes),
          })}
          meter={backlogShare}
          meterValue={pct(backlogShare)}
          meterLabel={t("diagnostics.pipeline.write.meter")}
        />
      </div>
      <p className="gz-dg-note" data-testid="budget-why">
        {budgetWhy(l)}
      </p>
    </section>
  );
}

/** Whether the memory budget is automatic or fixed, and why it has its size. */
function budgetWhy(l: MetricsSummary["local"]): string {
  if (!l.memory_budget_auto) {
    return t("diagnostics.pipeline.budget.fixed", {
      budget: formatBytes(l.memory_budget_bytes),
    });
  }
  const wanted = formatBytes(l.memory_budget_wanted_bytes);
  const max = formatBytes(l.memory_budget_max_bytes);
  const limit =
    l.memory_limit_bytes > 0
      ? t("diagnostics.pipeline.budget.limit", {
          limit: formatBytes(l.memory_limit_bytes),
        })
      : t("diagnostics.pipeline.budget.limitUnknown");
  if (l.memory_budget_wanted_bytes > l.memory_budget_max_bytes) {
    return t("diagnostics.pipeline.budget.ceiling", { max, wanted, limit });
  }
  if (
    l.memory_budget_bytes <= 256 * 1_048_576 &&
    l.memory_budget_wanted_bytes < l.memory_budget_bytes
  ) {
    return t("diagnostics.pipeline.budget.floor", {
      budget: formatBytes(l.memory_budget_bytes),
      wanted,
      limit,
    });
  }
  return t("diagnostics.pipeline.budget.fit", {
    budget: formatBytes(l.memory_budget_bytes),
    wanted,
    max,
    limit,
  });
}

function ProcessCard({
  s,
  history,
}: {
  s: MetricsSummary;
  history: MetricsSummary[];
}) {
  const p = s.process;
  const limit = cpuLimit(s);
  // Throttled seconds are a running total; the window is the samples this page holds.
  const first = history[0];
  const spanSec = first
    ? Math.max(
        1,
        (new Date(s.time).getTime() - new Date(first.time).getTime()) / 1000,
      )
    : 0;
  const throttled = first
    ? Math.max(0, p.cgroup_throttled_sec - first.process.cgroup_throttled_sec)
    : 0;
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-proc">
      <div className="gz-dg-head">
        <h2 id="dg-proc" className="gz-dg-title">
          {t("diagnostics.process.title")}
        </h2>
      </div>
      <Meter
        value={share(p.cpu_percent, 100 * limit)}
        tone="auto"
        label={t("diagnostics.process.cpu")}
        valueLabel={t("diagnostics.process.cores", {
          used: cores(p.cpu_percent),
          limit,
        })}
      />
      <Meter
        value={share(p.worker_cpu_percent, 100 * limit)}
        tone="auto"
        label={t("diagnostics.process.workers")}
        valueLabel={t("diagnostics.process.cores", {
          used: cores(p.worker_cpu_percent),
          limit,
        })}
      />
      {p.cgroup && p.cgroup_memory_max_bytes > 0 ? (
        <Meter
          value={share(p.cgroup_memory_bytes, p.cgroup_memory_max_bytes)}
          tone="auto"
          label={t("diagnostics.process.memoryContainer")}
          valueLabel={bytesPair(
            p.cgroup_memory_bytes,
            p.cgroup_memory_max_bytes,
          )}
        />
      ) : (
        <Kv label={t("diagnostics.process.memoryProcess")}>
          {formatBytes(p.resident_bytes)}{" "}
          {p.cgroup
            ? t("diagnostics.process.noLimit")
            : t("diagnostics.process.noCgroup")}
        </Kv>
      )}
      {p.cgroup ? (
        <Meter
          value={share(throttled, spanSec)}
          tone="auto"
          label={t("diagnostics.process.throttled")}
          valueLabel={t("diagnostics.process.inWindow", {
            time: secs(throttled),
          })}
        />
      ) : (
        <Kv label={t("diagnostics.process.throttled")}>
          {t("diagnostics.process.throttled.na")}
        </Kv>
      )}
      <div>
        <Kv label={t("diagnostics.process.heap")}>{formatBytes(p.go_bytes)}</Kv>
        <Kv label={t("diagnostics.process.goroutines")}>
          {count(p.goroutines)}
        </Kv>
        <Kv label={t("diagnostics.process.checkpoint")}>
          {ms(s.local.checkpoint_latency_ms)}
        </Kv>
        <Kv label={t("diagnostics.process.uptime")}>
          {uptime(p.uptime_seconds ?? 0)}
        </Kv>
      </div>
    </section>
  );
}

function ResourcesCard({
  s,
  range,
  series,
}: {
  s: MetricsSummary;
  range: string;
  series: MetricsSeries | null;
}) {
  const memMax = s.process.cgroup ? s.process.cgroup_memory_max_bytes : 0;
  const lines = useMemo(
    () => (series ? resourceLines(series, cpuLimit(s), memMax) : []),
    [series, s, memMax],
  );
  const labels = useMemo(() => (series ? axisLabels(series) : []), [series]);
  const win = windowSeconds(range);
  const text =
    win >= 3600
      ? t("diagnostics.resources.hours", { n: win / 3600 })
      : t("diagnostics.resources.minutes", { n: win / 60 });
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-res">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-res" className="gz-dg-title">
            {t("diagnostics.resources.title")}
          </h2>
          <p className="gz-dg-sub">
            {t("diagnostics.resources.sub", { window: text })}
          </p>
        </div>
      </div>
      {series && series.points > 1 ? (
        <>
          <LineChart
            label={t("diagnostics.resources.chart", { window: text })}
            series={lines.map((l) => ({ data: l.data }))}
            labels={labels}
            height={170}
            area={false}
          />
          <ChartLegend
            items={lines.map((l) => ({
              label: l.name,
              value: l.latest == null ? "—" : `${Math.round(l.latest)}%`,
            }))}
          />
          {s.process.cgroup_memory_max_bytes <= 0 && (
            <p className="gz-dg-sub">{t("diagnostics.resources.noMemory")}</p>
          )}
        </>
      ) : (
        <p className="gz-dg-note">
          {series
            ? t("diagnostics.resources.empty")
            : t("diagnostics.resources.loading")}
        </p>
      )}
    </section>
  );
}

function ConnectionsCard({ s }: { s: MetricsSummary }) {
  const rows = s.servers ?? [];
  return (
    <section className="az-card gz-dg-tablecard" aria-labelledby="dg-conns">
      <div className="gz-dg-tablehead">
        <h2 id="dg-conns" className="gz-dg-title">
          {t("diagnostics.connections.title")}
        </h2>
        <p className="gz-dg-sub">{t("diagnostics.connections.sub")}</p>
      </div>
      {rows.length === 0 ? (
        <p className="gz-dg-none">{t("diagnostics.connections.none")}</p>
      ) : (
        <div
          className="gz-dg-scroll"
          role="region"
          aria-label={t("diagnostics.connections.aria")}
          tabIndex={0}
        >
          <table className="az-table gz-dg-t">
            <thead>
              <tr>
                <th scope="col" style={{ width: "18%" }}>
                  {t("diagnostics.connections.col.server")}
                </th>
                <th scope="col" style={{ width: "14%" }}>
                  {t("diagnostics.connections.col.conns")}
                </th>
                <th scope="col" className="az-table--right">
                  {t("diagnostics.connections.col.depth")}
                </th>
                <th scope="col" className="az-table--right">
                  {t("diagnostics.connections.col.inFlight")}
                </th>
                <th scope="col" className="az-table--right">
                  {t("diagnostics.connections.col.latency")}
                </th>
                <th scope="col" className="az-table--right">
                  {t("diagnostics.connections.col.p95")}
                </th>
                <th scope="col" className="az-table--right">
                  {t("diagnostics.connections.col.reqs")}
                </th>
                <th scope="col" className="az-table--right">
                  {t("diagnostics.connections.col.errors")}
                </th>
                <th scope="col" className="az-table--right">
                  {t("diagnostics.connections.col.missing")}
                </th>
              </tr>
            </thead>
            <tbody>
              {rows.map((v) => {
                const seen = v.articles_ok + v.articles_missing;
                const used = v.active_connections + v.idle_connections > 0;
                return (
                  <tr key={v.id}>
                    <td>
                      <a
                        className="az-table__primary gz-dg-link"
                        href={sourcesHref("usenet")}
                      >
                        {v.name}
                      </a>
                      {!v.enabled && (
                        <small>{t("diagnostics.connections.disabled")}</small>
                      )}
                    </td>
                    <td>
                      <span className="gz-mono gz-dg-cell">
                        {count(v.active_connections)} /{" "}
                        {count(v.idle_connections)} /{" "}
                        {count(v.connection_ceiling)}
                      </span>
                    </td>
                    <td className="az-table--right gz-mono gz-dg-cell">
                      {used ? count(v.pipeline_depth) : "—"}
                    </td>
                    <td className="az-table--right gz-mono gz-dg-cell">
                      {count(v.in_flight)}
                    </td>
                    <td className="az-table--right gz-mono gz-dg-cell">
                      {ms(v.latency_ms)}
                    </td>
                    <td className="az-table--right gz-mono gz-dg-cell">
                      {ms(v.latency_p95_ms)}
                    </td>
                    <td className="az-table--right gz-mono gz-dg-cell">
                      {count(v.requests_per_sec)}
                    </td>
                    <td className="az-table--right gz-mono gz-dg-cell">
                      {count(v.request_errors + v.request_reissues)}
                    </td>
                    <td className="az-table--right gz-mono gz-dg-cell">
                      {seen > 0
                        ? `${formatFixed((v.articles_missing / seen) * 100, 2)}%`
                        : "—"}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}

/** The mean delay of the event stream: "< 1 s" while it rounds to nothing. */
const freshness = (seconds: number): string =>
  Number.isFinite(seconds) && seconds >= 0 && Math.round(seconds) === 0
    ? t("diagnostics.api.freshness.under")
    : secs(seconds);

function ApiCard({ s }: { s: MetricsSummary }) {
  const api = s.api ?? [];
  return (
    <section className="az-card gz-dg-tablecard" aria-labelledby="dg-api">
      <div className="gz-dg-tablehead">
        <h2 id="dg-api" className="gz-dg-title">
          {t("diagnostics.api.title")}
        </h2>
      </div>
      <div
        className="gz-dg-scroll"
        role="region"
        aria-label={t("diagnostics.api.aria")}
        tabIndex={0}
      >
        <table className="az-table gz-dg-t">
          <thead>
            <tr>
              <th scope="col" style={{ width: "34%" }}>
                {t("diagnostics.api.col.class")}
              </th>
              <th scope="col" className="az-table--right">
                {t("diagnostics.api.col.requests")}
              </th>
              <th scope="col" className="az-table--right">
                {t("diagnostics.api.col.mean")}
              </th>
              <th scope="col" className="az-table--right">
                {t("diagnostics.connections.col.p95")}
              </th>
            </tr>
          </thead>
          <tbody>
            {api.map((a) => (
              <tr key={a.class}>
                <td>{apiLabel(a.class) ?? stageLabel(a.class)}</td>
                <td className="az-table--right gz-mono gz-dg-cell">
                  {count(a.requests)}
                </td>
                <td className="az-table--right gz-mono gz-dg-cell">
                  {ms(a.recent_mean_ms || a.mean_ms)}
                </td>
                <td className="az-table--right gz-mono gz-dg-cell">
                  {ms(a.p95_ms)}
                </td>
              </tr>
            ))}
            <tr>
              <td>{t("diagnostics.api.events")}</td>
              <td className="az-table--right gz-mono gz-dg-cell">
                {s.events.clients > 0
                  ? t("diagnostics.api.events.live")
                  : t("diagnostics.api.events.idle")}
              </td>
              <td className="az-table--right gz-mono gz-dg-cell">
                {t("diagnostics.api.freshness", {
                  delay: freshness(s.events.mean_delay_ms / 1000),
                })}
              </td>
              <td className="az-table--right gz-mono gz-dg-cell">
                {ms(s.events.p95_delay_ms)}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  );
}

/** The row text of a stage over the last 30 days; finalize shows its cross-device copies instead of a run count. */
function stageRuns(st: Pick<StageTotal, "stage" | "runs" | "failed">): string {
  const name = stageLabel(st.stage);
  return st.failed > 0
    ? t("diagnostics.stages.runsFailed", {
        name,
        runs: st.runs,
        failed: st.failed,
      })
    : t("diagnostics.stages.runs", { name, runs: st.runs });
}

function stageRow(st: StageTotal): string {
  const name = stageLabel(st.stage);
  if (st.stage === "finalize")
    return t("diagnostics.stages.copies", {
      name,
      count: count(st.cross_device_copies),
    });
  return stageRuns(st);
}

function StagesCard({ s }: { s: MetricsSummary }) {
  // The counts of the last 30 days are stored; the digest counts since the
  // start and is what shows when the route is not there.
  const lasting = useStageCounts().data;
  if (lasting) {
    return (
      <section className="az-card gz-dg-panel" aria-labelledby="dg-stages">
        <div className="gz-dg-head">
          <div>
            <h2 id="dg-stages" className="gz-dg-title">
              {t("diagnostics.stages.title")}
            </h2>
            <p className="gz-dg-sub">
              {t("diagnostics.stages.last", { days: lasting.days })}
            </p>
          </div>
        </div>
        {lasting.stages.length === 0 ? (
          <p className="gz-dg-note">
            {t("diagnostics.stages.none", { days: lasting.days })}
          </p>
        ) : (
          <div>
            {lasting.stages.map((st) => (
              <Kv key={st.stage} label={stageRow(st)}>
                {t("diagnostics.stages.mean", { time: secs(st.mean_seconds) })}
              </Kv>
            ))}
          </div>
        )}
      </section>
    );
  }
  const stages = s.stages ?? [];
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-stages">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-stages" className="gz-dg-title">
            {t("diagnostics.stages.title")}
          </h2>
          <p className="gz-dg-sub">{t("diagnostics.stages.since")}</p>
        </div>
      </div>
      {stages.length === 0 ? (
        <p className="gz-dg-note">{t("diagnostics.stages.noneSince")}</p>
      ) : (
        <div>
          {stages.map((st) => (
            <Kv key={st.stage} label={stageRuns(st)}>
              {t("diagnostics.stages.mean", { time: secs(st.mean_seconds) })}
            </Kv>
          ))}
        </div>
      )}
    </section>
  );
}
