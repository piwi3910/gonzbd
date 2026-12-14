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
  formatSpeed,
  localizeRates,
  useSpeedMode,
} from "../format.ts";
import { hrefFor } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { ErrorAlert, LoadingBlock } from "../states/States.tsx";
import { Benchmark } from "./Benchmark.tsx";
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
  API_LABEL,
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

const SUB =
  "Live evidence for where time goes. Values are measured; unknown values show as —";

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
        eyebrow="System"
        title="Diagnostics"
        sub={SUB}
        actions={
          <>
            <SegmentedControl
              options={WINDOWS.map((w) => w.value)}
              value={range}
              onChange={setRange}
              mono
              aria-label="Window"
            />
            {grafana ? (
              <a
                className="az-btn az-btn--ghost az-btn--sm"
                href={grafana}
                target="_blank"
                rel="noopener noreferrer"
              >
                <Icon name="external-link" size={13} />
                Open in Grafana
              </a>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                icon="external-link"
                disabled
                title="No Grafana address is set. Add one under Settings, Webhooks and app, Metrics."
              >
                Open in Grafana
              </Button>
            )}
            <a
              className="az-btn az-btn--secondary az-btn--sm"
              href={apiUrl("/api/v1/diagnostics/bundle")}
              download
            >
              <Icon name="file-down" size={13} />
              Download support bundle
            </a>
            <Button
              variant="primary"
              size="sm"
              icon="gauge"
              disabled={!bench.available || bench.running || bench.starting}
              onClick={() => void bench.start()}
            >
              Run benchmark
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
      {error && !summary && (
        <ErrorAlert title="Could not load the measurements">{error}</ErrorAlert>
      )}
      {!summary ? (
        !error && (
          <LoadingBlock label="Loading measurements…" cards={4} rows={3} />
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
      <Alert tone="warn" title="The likely limit could not be worked out">
        {error}
      </Alert>
    ) : (
      <Alert
        tone="info"
        icon="sparkles"
        title="Working out the likely limit…"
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
            {open ? "Hide evidence" : "Show evidence"}
          </Button>
        }
      >
        {localizeRates(verdict.summary)}
      </Alert>
      {open && (
        <section
          id="dg-evidence"
          className="az-card gz-dg-panel"
          aria-label="Evidence behind the verdict"
        >
          <div className="gz-dg-head">
            <div>
              <h2 className="gz-dg-title">Evidence</h2>
              <p className="gz-dg-sub">
                {verdict.samples} samples in the window · confidence{" "}
                {verdict.confidence_label} (
                {Math.round(verdict.confidence * 100)}%)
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

const SCORE_LABEL: Record<string, string> = {
  provider: "Provider",
  decode: "Decode",
  disk: "Disk",
  memory: "Memory",
};

/** How close each stage is to its ceiling, 0 to 100. */
function ChartLegendScores({ scores }: { scores: Record<string, number> }) {
  return (
    <ChartLegend
      items={Object.entries(SCORE_LABEL).map(([k, label]) => ({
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

function PipelineCard({ s }: { s: MetricsSummary }) {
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
            Pipeline
          </h2>
          <p className="gz-dg-sub">
            Each stage&apos;s throughput and how busy it is; the busiest stage
            sets the pace
          </p>
        </div>
      </div>
      <div className="gz-dg-pipe">
        <Stage
          icon="network"
          name="Network"
          value={formatSpeed(s.network_bytes_per_sec)}
          sub={`${count(conns)} conns · ${count(depth)} deep · ${count(inFlight)} in flight`}
          meter={share(conns, ceiling)}
          meterValue={pct(share(conns, ceiling))}
          meterLabel="Provider capacity used"
        />
        <Arrow />
        <Stage
          icon="cpu"
          name="yEnc decode"
          value={formatSpeed(s.decoded_bytes_per_sec)}
          sub={`${s.articles.per_sec.toFixed(0)} articles/s · ${count(s.process.cpu_cores)} cores`}
          meter={decodeShare}
          meterValue={pct(decodeShare)}
          meterLabel="Decode CPU"
        />
        <Arrow />
        <Stage
          icon="memory-stick"
          name="Buffers"
          value={formatBytes(l.memory_in_use_bytes)}
          sub={`of ${formatBytes(l.memory_budget_bytes)} budget · backlog peak ${formatBytes(l.write_backlog_peak_bytes)}`}
          meter={memShare}
          meterValue={pct(memShare)}
          meterLabel="Memory budget"
        />
        <Arrow />
        <Stage
          icon="hard-drive"
          name="Write"
          value={formatSpeed(l.write_bytes_per_sec ?? 0)}
          sub={`queue ${count(l.write_queue_depth)} · write ${ms(l.write_latency_ms)} · backlog ${formatBytes(l.write_backlog_bytes)}`}
          meter={backlogShare}
          meterValue={pct(backlogShare)}
          meterLabel="Write backlog"
        />
      </div>
    </section>
  );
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
          Process
        </h2>
      </div>
      <Meter
        value={share(p.cpu_percent, 100 * limit)}
        tone="auto"
        label="CPU · gonzbd"
        valueLabel={`${cores(p.cpu_percent)} of ${limit} cores`}
      />
      <Meter
        value={share(p.worker_cpu_percent, 100 * limit)}
        tone="auto"
        label="CPU · workers (par2, unrar)"
        valueLabel={`${cores(p.worker_cpu_percent)} of ${limit} cores`}
      />
      {p.cgroup && p.cgroup_memory_max_bytes > 0 ? (
        <Meter
          value={share(p.cgroup_memory_bytes, p.cgroup_memory_max_bytes)}
          tone="auto"
          label="Memory · container"
          valueLabel={bytesPair(
            p.cgroup_memory_bytes,
            p.cgroup_memory_max_bytes,
          )}
        />
      ) : (
        <Kv label="Memory · process">
          {formatBytes(p.resident_bytes)}
          {p.cgroup ? " (no container limit)" : " (no cgroup v2)"}
        </Kv>
      )}
      {p.cgroup ? (
        <Meter
          value={share(throttled, spanSec)}
          tone="auto"
          label="CPU throttled"
          valueLabel={`${secs(throttled)} in window`}
        />
      ) : (
        <Kv label="CPU throttled">not available (no cgroup v2)</Kv>
      )}
      <div>
        <Kv label="Go heap">{formatBytes(p.go_bytes)}</Kv>
        <Kv label="Goroutines">{count(p.goroutines)}</Kv>
        <Kv label="Checkpoint latency">{ms(s.local.checkpoint_latency_ms)}</Kv>
        <Kv label="Uptime">{uptime(p.uptime_seconds ?? 0)}</Kv>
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
  const text = win >= 3600 ? `${win / 3600} h` : `${win / 60} min`;
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-res">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-res" className="gz-dg-title">
            Resources over time
          </h2>
          <p className="gz-dg-sub">% of limit, last {text}</p>
        </div>
      </div>
      {series && series.points > 1 ? (
        <>
          <LineChart
            label={`Resource use as a percent of its limit, last ${text}`}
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
            <p className="gz-dg-sub">
              Memory is not drawn: the container has no memory limit.
            </p>
          )}
        </>
      ) : (
        <p className="gz-dg-note">
          {series ? "No samples yet." : "Loading the chart…"}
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
          Connections by server
        </h2>
        <p className="gz-dg-sub">active / idle / ceiling</p>
      </div>
      {rows.length === 0 ? (
        <p className="gz-dg-none">No servers are configured yet.</p>
      ) : (
        <div
          className="gz-dg-scroll"
          role="region"
          aria-label="Per-server connection measurements"
          tabIndex={0}
        >
          <table className="az-table gz-dg-t">
            <thead>
              <tr>
                <th scope="col" style={{ width: "18%" }}>
                  Server
                </th>
                <th scope="col" style={{ width: "14%" }}>
                  Conns
                </th>
                <th scope="col" className="az-table--right">
                  Depth
                </th>
                <th scope="col" className="az-table--right">
                  In flight
                </th>
                <th scope="col" className="az-table--right">
                  Latency
                </th>
                <th scope="col" className="az-table--right">
                  p95
                </th>
                <th scope="col" className="az-table--right">
                  Req/s
                </th>
                <th scope="col" className="az-table--right">
                  Errors
                </th>
                <th scope="col" className="az-table--right">
                  Missing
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
                        href={hrefFor("servers")}
                      >
                        {v.name}
                      </a>
                      {!v.enabled && <small>disabled</small>}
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
                        ? `${((v.articles_missing / seen) * 100).toFixed(2)}%`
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

function ApiCard({ s }: { s: MetricsSummary }) {
  const api = s.api ?? [];
  return (
    <section className="az-card gz-dg-tablecard" aria-labelledby="dg-api">
      <div className="gz-dg-tablehead">
        <h2 id="dg-api" className="gz-dg-title">
          API under load
        </h2>
      </div>
      <div
        className="gz-dg-scroll"
        role="region"
        aria-label="API response times"
        tabIndex={0}
      >
        <table className="az-table gz-dg-t">
          <thead>
            <tr>
              <th scope="col" style={{ width: "34%" }}>
                Class
              </th>
              <th scope="col" className="az-table--right">
                Requests
              </th>
              <th scope="col" className="az-table--right">
                Mean
              </th>
              <th scope="col" className="az-table--right">
                p95
              </th>
            </tr>
          </thead>
          <tbody>
            {api.map((a) => (
              <tr key={a.class}>
                <td>{API_LABEL[a.class] ?? stageLabel(a.class)}</td>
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
              <td>Event stream</td>
              <td className="az-table--right gz-mono gz-dg-cell">
                {s.events.clients > 0 ? "live" : "idle"}
              </td>
              <td className="az-table--right gz-mono gz-dg-cell">
                freshness{" "}
                {secs(s.events.mean_delay_ms / 1000).replace(/^0 s$/, "< 1 s")}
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
function stageRow(st: StageTotal): string {
  const name = stageLabel(st.stage);
  if (st.stage === "finalize")
    return `${name} · cross-device copies ${count(st.cross_device_copies)}`;
  return `${name} · ${count(st.runs)} runs${st.failed > 0 ? `, ${count(st.failed)} failed` : ""}`;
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
              Post-processing stages
            </h2>
            <p className="gz-dg-sub">Last {lasting.days} days</p>
          </div>
        </div>
        {lasting.stages.length === 0 ? (
          <p className="gz-dg-note">
            No post-processing has run in the last {lasting.days} days.
          </p>
        ) : (
          <div>
            {lasting.stages.map((st) => (
              <Kv key={st.stage} label={stageRow(st)}>
                mean {secs(st.mean_seconds)}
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
            Post-processing stages
          </h2>
          <p className="gz-dg-sub">Since gonzbd started</p>
        </div>
      </div>
      {stages.length === 0 ? (
        <p className="gz-dg-note">
          No post-processing has run since gonzbd started.
        </p>
      ) : (
        <div>
          {stages.map((st) => (
            <Kv
              key={st.stage}
              label={`${stageLabel(st.stage)} · ${count(st.runs)} runs${st.failed > 0 ? `, ${count(st.failed)} failed` : ""}`}
            >
              mean {secs(st.mean_seconds)}
            </Kv>
          ))}
        </div>
      )}
    </section>
  );
}
