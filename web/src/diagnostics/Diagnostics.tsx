import type { ReactNode } from "react";
import { formatBytes, formatSpeed } from "../format.ts";
import { Benchmark } from "./Benchmark.tsx";
import { Sparkline } from "./Sparkline.tsx";
import type { MetricsSummary } from "./types.ts";
import { useMetrics } from "./useMetrics.ts";

const pct = (n: number) => `${n >= 100 ? n.toFixed(0) : n.toFixed(1)}%`;
const ms = (n: number) =>
  n <= 0 ? "—" : n < 10 ? `${n.toFixed(1)} ms` : `${Math.round(n)} ms`;
const secs = (n: number) =>
  n <= 0
    ? "—"
    : n < 1
      ? `${Math.round(n * 1000)} ms`
      : n < 120
        ? `${n.toFixed(1)} s`
        : `${(n / 60).toFixed(1)} min`;
const count = (n: number) => Math.round(n).toLocaleString();
const words = (s: string) => s.replace(/[_-]+/g, " ");

function Stat({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <dt>{label}</dt>
      <dd>{children}</dd>
    </div>
  );
}

export function Diagnostics() {
  const { summary, history, error } = useMetrics();
  return (
    <>
      <div className="page-head">
        <h1>Diagnostics</h1>
      </div>
      {error && !summary && (
        <p role="alert" className="error-banner">
          {error}
        </p>
      )}
      {!summary ? (
        <p role="status">Loading measurements...</p>
      ) : (
        <Live s={summary} history={history} />
      )}
      <Benchmark />
    </>
  );
}

function Live({
  s,
  history,
}: {
  s: MetricsSummary;
  history: MetricsSummary[];
}) {
  const idle = s.decoded_bytes_per_sec === 0 && s.network_bytes_per_sec === 0;
  const servers = s.servers ?? [];
  const stages = s.stages ?? [];
  const api = s.api ?? [];
  const p = s.process;
  const l = s.local;
  return (
    <>
      <section aria-labelledby="tp-h" className="panel">
        <h2 id="tp-h">Throughput</h2>
        <dl className="counters">
          <Stat label="Decoded (useful data)">
            {formatSpeed(s.decoded_bytes_per_sec)}
          </Stat>
          <Stat label="Network (received)">
            {formatSpeed(s.network_bytes_per_sec)}
          </Stat>
          <Stat label="Decoded total">
            {formatBytes(s.decoded_bytes_total)}
          </Stat>
          <Stat label="Network total">
            {formatBytes(s.network_bytes_total)}
          </Stat>
          <Stat label="Articles per second">
            {s.articles.per_sec.toFixed(1)}
          </Stat>
          <Stat label="Missing / failed / retried">
            {count(s.articles.missing)} / {count(s.articles.failed)} /{" "}
            {count(s.articles.retries)}
          </Stat>
        </dl>
        <Sparkline
          label={`Decoded ${formatSpeed(s.decoded_bytes_per_sec)} and network ${formatSpeed(s.network_bytes_per_sec)}, last ${history.length} samples`}
          series={[
            {
              name: "Network",
              values: history.map((h) => h.network_bytes_per_sec),
              color: "var(--chart-2)",
              dash: "5 3",
            },
            {
              name: "Decoded",
              values: history.map((h) => h.decoded_bytes_per_sec),
              color: "var(--chart-1)",
            },
          ]}
        />
        <p className="legend muted">
          <span className="key solid" aria-hidden="true" /> Decoded
          <span className="key dashed" aria-hidden="true" /> Network. Network is
          what arrives from your providers; decoded is what is written to disk.
          {idle && " Nothing is downloading right now."}
        </p>
      </section>

      <section aria-labelledby="local-h" className="panel">
        <h2 id="local-h">Local pipeline</h2>
        <dl className="counters">
          <Stat label="Decode CPU">
            {pct(l.decode_cpu_percent)} of one core
          </Stat>
          <Stat label="Write backlog">
            {formatBytes(l.write_backlog_bytes)}
          </Stat>
          <Stat label="Waiting for write">
            {count(l.write_queue_depth)} articles
          </Stat>
          <Stat label="Backlog peak">
            {formatBytes(l.write_backlog_peak_bytes)}
          </Stat>
          <Stat label="Memory budget used">
            {formatBytes(l.memory_in_use_bytes)} of{" "}
            {formatBytes(l.memory_budget_bytes)}
          </Stat>
          <Stat label="Write latency">{ms(l.write_latency_ms)}</Stat>
          <Stat label="Checkpoint latency">{ms(l.checkpoint_latency_ms)}</Stat>
          <Stat label="Active downloads">{count(l.active_downloads)}</Stat>
        </dl>
        <Sparkline
          label={`Write backlog ${formatBytes(l.write_backlog_bytes)}, last ${history.length} samples`}
          series={[
            {
              name: "Backlog",
              values: history.map((h) => h.local.write_backlog_bytes),
              color: "var(--chart-1)",
            },
          ]}
        />
      </section>

      <section aria-labelledby="proc-h" className="panel">
        <h2 id="proc-h">CPU and memory</h2>
        <dl className="counters">
          <Stat label="gonzbd CPU">{pct(p.cpu_percent)} of one core</Stat>
          <Stat label="Repair and extract CPU">
            {pct(p.worker_cpu_percent)} of one core
          </Stat>
          <Stat label="Memory (resident)">{formatBytes(p.resident_bytes)}</Stat>
          <Stat label="Go runtime memory">{formatBytes(p.go_bytes)}</Stat>
          <Stat label="CPU cores">{p.cpu_cores}</Stat>
          {p.cgroup ? (
            <>
              <Stat label="Container CPU">
                {pct(p.cgroup_cpu_percent)}
                {p.cgroup_cpu_limit > 0 &&
                  ` of ${p.cgroup_cpu_limit} allowed cores`}
              </Stat>
              <Stat label="Container memory">
                {formatBytes(p.cgroup_memory_bytes)}
                {p.cgroup_memory_max_bytes > 0 &&
                  ` of ${formatBytes(p.cgroup_memory_max_bytes)}`}
              </Stat>
              <Stat label="CPU throttled">{secs(p.cgroup_throttled_sec)}</Stat>
            </>
          ) : (
            <Stat label="Container limits">not available (no cgroup v2)</Stat>
          )}
        </dl>
        <Sparkline
          label={`gonzbd CPU ${pct(p.cpu_percent)} of one core, last ${history.length} samples`}
          series={[
            {
              name: "CPU",
              values: history.map((h) => h.process.cpu_percent),
              color: "var(--chart-1)",
            },
          ]}
        />
      </section>

      <section aria-labelledby="srv-h" className="panel">
        <h2 id="srv-h">
          Servers <span className="muted count">{servers.length}</span>
        </h2>
        {servers.length === 0 ? (
          <p className="empty">No servers are configured yet.</p>
        ) : (
          <div
            className="table-scroll"
            role="region"
            aria-label="Per-server measurements"
            tabIndex={0}
          >
            <table>
              <thead>
                <tr>
                  <th scope="col">Server</th>
                  <th scope="col">Network</th>
                  <th scope="col">Connections</th>
                  <th scope="col">Pipeline</th>
                  <th scope="col">Latency</th>
                  <th scope="col">Articles</th>
                  <th scope="col">Missing</th>
                  <th scope="col">Failed</th>
                  <th scope="col">Request errors</th>
                </tr>
              </thead>
              <tbody>
                {servers.map((v) => (
                  <tr key={v.id}>
                    <th scope="row">
                      {v.name}
                      {!v.enabled && (
                        <span className="badge bad">disabled</span>
                      )}
                    </th>
                    <td className="num">
                      {formatSpeed(v.network_bytes_per_sec)}
                    </td>
                    <td className="num">
                      {v.active_connections} active, {v.idle_connections} idle
                      of {v.connection_ceiling}
                    </td>
                    <td className="num">
                      {v.in_flight} of depth {v.pipeline_depth}
                    </td>
                    <td
                      className="num"
                      title={`mean ${ms(v.latency_mean_ms)}, 95th percentile up to ${ms(v.latency_p95_ms)}`}
                    >
                      {ms(v.latency_ms)}
                    </td>
                    <td className="num">{count(v.articles_ok)}</td>
                    <td className="num">{count(v.articles_missing)}</td>
                    <td className="num">{count(v.articles_failed)}</td>
                    <td className="num">
                      {count(v.request_reissues + v.request_errors)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section aria-labelledby="stage-h" className="panel">
        <h2 id="stage-h">Verification, repair and extraction</h2>
        {stages.length === 0 ? (
          <p className="empty">
            No post-processing has run since gonzbd started.
          </p>
        ) : (
          <div
            className="table-scroll"
            role="region"
            aria-label="Stage timings"
            tabIndex={0}
          >
            <table>
              <thead>
                <tr>
                  <th scope="col">Stage</th>
                  <th scope="col">Runs</th>
                  <th scope="col">Failed</th>
                  <th scope="col">Average</th>
                  <th scope="col">Slowest (upper bound)</th>
                </tr>
              </thead>
              <tbody>
                {stages.map((st) => (
                  <tr key={st.stage}>
                    <th scope="row">{words(st.stage)}</th>
                    <td className="num">{count(st.runs)}</td>
                    <td className="num">{count(st.failed)}</td>
                    <td className="num">{secs(st.mean_seconds)}</td>
                    <td className="num">{secs(st.slowest_bucket_seconds)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section aria-labelledby="resp-h" className="panel">
        <h2 id="resp-h">Interface responsiveness</h2>
        <dl className="counters">
          {api.map((a) => (
            <Stat key={a.class} label={`${words(a.class)} response`}>
              {ms(a.recent_mean_ms || a.mean_ms)}{" "}
              <span className="muted">(95th up to {ms(a.p95_ms)})</span>
            </Stat>
          ))}
          <Stat label="Live update delay">
            {ms(s.events.mean_delay_ms)}{" "}
            <span className="muted">
              (95th up to {ms(s.events.p95_delay_ms)})
            </span>
          </Stat>
          <Stat label="Connected clients">{count(s.events.clients)}</Stat>
        </dl>
      </section>
    </>
  );
}
