import { useEffect, useMemo, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type { Job, JobList, JobState } from "../api/types.ts";
import {
  Alert,
  Badge,
  Button,
  ChartLegend,
  LineChart,
  Meter,
  StatCard,
} from "../ds/index.ts";
import { liveProgress, totalSpeed } from "../events/stream.ts";
import { useLive } from "../events/useEventStream.ts";
import { formatBytes, formatSpeed } from "../format.ts";
import { fetchQueue } from "../queue/actions.ts";
import { STATE_LABEL } from "../queue/model.ts";
import { hrefFor, navigate } from "../router.ts";
import { EmptyQueue, LoadingBlock } from "../states/States.tsx";
import { PageHead } from "./PageHead.tsx";

const SAMPLES = 60;
const SAMPLE_MS = 2000;

const TONE: Partial<Record<JobState, string>> = {
  downloading: "info",
  verifying: "info",
  repairing: "info",
  extracting: "info",
  finalizing: "info",
  waiting_for_space: "warn",
  failed: "bad",
  completed: "good",
  paused: "outline",
};

const POST_STATES: JobState[] = [
  "verifying",
  "repairing",
  "extracting",
  "finalizing",
];

function split(text: string): [string, string] {
  const i = text.lastIndexOf(" ");
  return [text.slice(0, i), text.slice(i + 1)];
}

/** Home screen: live speed, queue, servers and recent history from the real feeds. */
export function Dashboard() {
  const live = useLive();
  const [queue, setQueue] = useState<JobList | null>(null);
  const [done, setDone] = useState<Job[]>([]);
  const [error, setError] = useState("");
  const [samples, setSamples] = useState<number[]>([]);
  const stream = useRef(live.stream);

  useEffect(() => {
    stream.current = live.stream;
  });

  useEffect(() => {
    let alive = true;
    Promise.all([
      fetchQueue(50, 0),
      api<JobList>("/api/v1/history?limit=5"),
    ]).then(
      ([q, h]) => {
        if (!alive) return;
        setQueue(q);
        setDone(h.jobs);
        setError("");
      },
      (e: unknown) =>
        alive &&
        setError(
          e instanceof Error ? e.message : "Could not load the dashboard",
        ),
    );
    return () => {
      alive = false;
    };
  }, [live.refetchTick]);

  // A rolling window of the download speed feeds the throughput chart.
  useEffect(() => {
    const t = setInterval(() => {
      const v = totalSpeed(stream.current, Date.now());
      setSamples((s) => [...s.slice(-(SAMPLES - 1)), v]);
    }, SAMPLE_MS);
    return () => clearInterval(t);
  }, []);

  const now = Date.now();
  const speed = totalSpeed(live.stream, now);
  const remaining = liveProgress(live.stream, now).reduce(
    (a, p) => a + Math.max(0, p.bytesTotal - p.bytesDone),
    0,
  );
  const jobs = queue?.jobs ?? [];
  const metrics = live.stream.metrics;
  const servers = metrics?.servers ?? [];
  const conns = servers.reduce((a, s) => a + s.active_connections, 0);
  const ceiling = servers.reduce(
    (a, s) => a + (s.enabled ? s.connection_ceiling : 0),
    0,
  );
  const postCount = jobs.filter((j) => POST_STATES.includes(j.state)).length;
  const waiting = jobs.filter((j) => j.state === "waiting_for_space");
  const articles = metrics?.articles;
  const healthy =
    articles && articles.ok + articles.missing > 0
      ? (articles.ok / (articles.ok + articles.missing + articles.failed)) * 100
      : null;
  const peak = useMemo(() => Math.max(0, ...samples), [samples]);
  const MB = 1024 * 1024;
  const [speedNum, speedUnit] = split(formatSpeed(speed));
  const [remNum, remUnit] = split(formatBytes(remaining));

  return (
    <>
      <PageHead
        eyebrow="Download client"
        title="Dashboard"
        actions={
          <Button
            variant="secondary"
            size="sm"
            icon="layers"
            onClick={() => navigate("customize")}
          >
            Customize
          </Button>
        }
        sub={
          queue
            ? `${queue.total} ${queue.total === 1 ? "job" : "jobs"} in queue`
            : "Loading the queue…"
        }
      />
      {error && (
        <Alert tone="bad" title="Could not load the dashboard">
          {error}
        </Alert>
      )}
      {waiting.length > 0 && (
        <Alert
          tone="warn"
          title={`${waiting.length} ${waiting.length === 1 ? "job is" : "jobs are"} waiting for disk space`}
        >
          {waiting[0]?.explanation ??
            "Free some space and the downloads continue."}{" "}
          <a href={hrefFor("settings-storage")}>Review storage</a>
        </Alert>
      )}
      {!queue && !error && (
        <LoadingBlock label="Loading the dashboard…" rows={0} />
      )}
      {queue && (
        <>
          <div className="gz-stats">
            <StatCard
              label="Download speed"
              value={speedNum}
              unit={speedUnit}
              icon="arrow-down"
              trend={samples.length > 1 ? samples : undefined}
            />
            <StatCard
              label="Remaining"
              value={remNum}
              unit={remUnit}
              icon="hourglass"
              sub="of jobs downloading now"
            />
            <StatCard
              label="Connections"
              value={conns}
              unit={ceiling > 0 ? `/ ${ceiling}` : undefined}
              icon="network"
              sub={
                servers.length
                  ? `across ${servers.length} ${servers.length === 1 ? "server" : "servers"}`
                  : "no data yet"
              }
            />
            <StatCard
              label="Post-processing"
              value={postCount}
              unit="running"
              icon="wrench"
              sub="verify, repair, extract"
            />
            <StatCard
              label="Article health"
              value={healthy == null ? "—" : healthy.toFixed(2)}
              unit={healthy == null ? undefined : "%"}
              icon="shield-check"
              sub={
                articles
                  ? `${articles.missing} missing, ${articles.failed} failed`
                  : "no data yet"
              }
            />
          </div>

          <div className="gz-grid2">
            <section
              className="az-card gz-panel"
              aria-labelledby="dash-throughput"
            >
              <div className="gz-panel__head">
                <div>
                  <h2 id="dash-throughput" className="gz-panel__title">
                    Throughput
                  </h2>
                  <p className="gz-panel__sub">
                    MiB/s, last {Math.round((SAMPLES * SAMPLE_MS) / 60000)} min
                  </p>
                </div>
                <ChartLegend
                  items={[
                    {
                      label: "Network",
                      value: formatSpeed(metrics?.network_bytes_per_sec ?? 0),
                    },
                    {
                      label: "Decoded",
                      value: formatSpeed(metrics?.decoded_bytes_per_sec ?? 0),
                    },
                  ]}
                />
              </div>
              <LineChart
                label="Download speed over the last minutes"
                series={[
                  {
                    data:
                      samples.length > 1 ? samples.map((v) => v / MB) : [0, 0],
                  },
                ]}
                height={180}
                format={(v) => String(v)}
              />
              <p className="gz-panel__sub">
                Peak <span className="gz-mono">{formatSpeed(peak)}</span>
              </p>
            </section>

            <section
              className="az-card gz-panel"
              aria-labelledby="dash-servers"
            >
              <div className="gz-panel__head">
                <h2 id="dash-servers" className="gz-panel__title">
                  Servers
                </h2>
                <a href={hrefFor("servers")}>Manage</a>
              </div>
              {servers.length === 0 && (
                <p className="gz-panel__sub">No server activity yet.</p>
              )}
              {servers.map((s) => (
                <div key={s.id} className="gz-server">
                  <div className="gz-row">
                    <span>
                      {s.name} {!s.enabled && <Badge>Disabled</Badge>}
                    </span>
                    <span className="gz-mono">
                      {formatSpeed(s.network_bytes_per_sec)}
                    </span>
                  </div>
                  <Meter
                    value={s.active_connections}
                    max={Math.max(1, s.connection_ceiling)}
                    tone="sky-light"
                    label={`${s.name} connections`}
                    valueLabel={`${s.active_connections} of ${s.connection_ceiling}`}
                  />
                </div>
              ))}
            </section>
          </div>

          <section className="az-card gz-panel" aria-labelledby="dash-queue">
            <div className="gz-panel__head">
              <h2 id="dash-queue" className="gz-panel__title">
                Queue
              </h2>
              <a href={hrefFor("queue")}>Open full queue ({queue.total})</a>
            </div>
            {jobs.length === 0 ? (
              <EmptyQueue
                onAdd={() => (window.location.hash = hrefFor("add"))}
              />
            ) : (
              <div className="az-table-wrap">
                <table className="az-table gz-q">
                  <caption className="sr-only">Jobs in the queue</caption>
                  <thead>
                    <tr>
                      <th scope="col">Name</th>
                      <th scope="col">Status</th>
                      <th scope="col">Size</th>
                    </tr>
                  </thead>
                  <tbody>
                    {jobs.slice(0, 8).map((j) => (
                      <tr key={j.id}>
                        <td className="az-table__primary">
                          <a href={hrefFor("job", j.id)}>{j.name}</a>
                          {j.category && (
                            <span className="gz-chip">{j.category}</span>
                          )}
                        </td>
                        <td>
                          <Badge
                            tone={TONE[j.state] ?? "neutral"}
                            dot={j.state === "downloading"}
                          >
                            {STATE_LABEL[j.state]}
                          </Badge>
                        </td>
                        <td className="az-table__mono">
                          {formatBytes(j.bytes)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          <section className="az-card gz-panel" aria-labelledby="dash-recent">
            <div className="gz-panel__head">
              <h2 id="dash-recent" className="gz-panel__title">
                Recently finished
              </h2>
              <a href={hrefFor("history")}>History</a>
            </div>
            {done.length === 0 && (
              <p className="gz-panel__sub">Nothing has finished yet.</p>
            )}
            {done.map((j) => (
              <div key={j.id} className="gz-row gz-recent">
                <span>{j.name}</span>
                <Badge tone={TONE[j.state] ?? "neutral"}>
                  {STATE_LABEL[j.state]}
                </Badge>
              </div>
            ))}
          </section>
        </>
      )}
    </>
  );
}
