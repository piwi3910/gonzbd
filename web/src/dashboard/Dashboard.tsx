import { useEffect, useMemo, useRef, useState } from "react";
import {
  Alert,
  Badge,
  Button,
  ChartLegend,
  DropdownMenu,
  IconButton,
  Input,
  LineChart,
  SegmentedControl,
  StatCard,
} from "../ds/index.ts";
import { Bottleneck } from "./Bottleneck.tsx";
import { HealthBadge } from "../diagnostics/Health.tsx";
import { useLive } from "../events/useEventStream.ts";
import {
  formatBytes,
  formatClock,
  formatEta,
  formatSpeed,
  speedChartUnit,
  useSpeedMode,
} from "../format.ts";
import {
  STATE_LABEL,
  groupCount,
  statesOf,
  type StateGroup,
} from "../queue/model.ts";
import { QueueTable } from "../queue/QueueTable.tsx";
import { useQueueActions } from "../queue/useQueueActions.tsx";
import { useQueueData } from "../queue/useQueueData.ts";
import "../queue/queue.css";
import { hrefFor, navigate } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { EmptyQueue, LoadingBlock } from "../states/States.tsx";
import {
  RANGES,
  rangeSeconds,
  RING_SECONDS,
  useCompletedToday,
  usePostJobs,
  useRecent,
  useSeries,
  useStatus,
  useStorage,
} from "./hooks.ts";
import { knownCards } from "../prefs/cards.ts";
import { usePrefs } from "../prefs/prefs.tsx";
import {
  ActivityCard,
  BottleneckCard,
  CategoriesCard,
  QuotaCard,
  ScheduleCard,
} from "./ExtraCards.tsx";
import { PostProcessingCard } from "./PostProcessingCard.tsx";
import { ServersCard } from "./ServersCard.tsx";
import { incompleteVolume, StorageCard } from "./StorageCard.tsx";
import "./dashboard.css";
import "./cards.css";

const ROWS = 8;

const TABS: { id: string; label: string; groups: StateGroup[] }[] = [
  { id: "all", label: "All", groups: [] },
  { id: "active", label: "Active", groups: ["downloading", "postprocessing"] },
  { id: "queued", label: "Queued", groups: ["queued"] },
  { id: "paused", label: "Paused", groups: ["paused"] },
  { id: "attention", label: "Attention", groups: ["attention"] },
];

const hhmm = formatClock;

function split(text: string): [string, string] {
  const i = text.lastIndexOf(" ");
  return [text.slice(0, i), text.slice(i + 1)];
}

const stepLabel = (s: number) =>
  s < 60
    ? `${s} s`
    : s < 3600
      ? `${Math.round(s / 60)} min`
      : `${Math.round(s / 3600)} h`;

const fill = (col: (number | null)[] | undefined, n: number): number[] => {
  const out: number[] = [];
  let prev = 0;
  for (let i = 0; i < n; i++) {
    const v = col?.[i];
    prev = typeof v === "number" ? v : prev;
    out.push(typeof v === "number" ? v : 0);
  }
  return out;
};

const TONE: Record<string, string> = {
  completed: "good",
  failed: "bad",
  cancelled: "outline",
};

/** Home screen: live speed, throughput, servers, queue, post-processing and storage. */
export function Dashboard() {
  const mode = useSpeedMode();
  const chart = speedChartUnit(mode);
  const live = useLive();
  const { prefs, loaded: prefsLoaded, save } = usePrefs();
  const [range, setRange] = useState(prefs.time_range);
  // The saved time range applies once, when the preferences arrive.
  const rangeSynced = useRef(false);
  useEffect(() => {
    if (prefsLoaded && !rangeSynced.current) {
      rangeSynced.current = true;
      setRange(prefs.time_range);
    }
  }, [prefsLoaded, prefs.time_range]);
  const [tab, setTab] = useState("all");
  const [search, setSearch] = useState("");
  const [q, setQ] = useState("");
  const [selected, setSelected] = useState<Set<string>>(new Set());

  useEffect(() => {
    const t = setTimeout(() => setQ(search.trim()), 250);
    return () => clearTimeout(t);
  }, [search]);

  const groups = TABS.find((t) => t.id === tab)?.groups ?? [];
  const query = useMemo(
    () => ({
      limit: ROWS,
      offset: 0,
      q: q || undefined,
      states: groups.length ? statesOf(groups) : undefined,
    }),
    [q, groups],
  );
  const { list, summary, error, loaded, reload } = useQueueData(query);
  const actions = useQueueActions(reload, () => setSelected(new Set()));
  const { series } = useSeries(range);
  const { info, forecast, reload: reloadStorage } = useStorage();
  const today = useCompletedToday();
  const recent = useRecent(5);
  const post = usePostJobs();
  const status = useStatus();

  const jobs = list?.jobs ?? [];
  useEffect(() => {
    if (!list) return;
    setSelected((s) => {
      const ids = new Set(list.jobs.map((j) => j.id));
      const next = new Set([...s].filter((i) => ids.has(i)));
      return next.size === s.size ? s : next;
    });
  }, [list]);

  // ---- numbers ----
  const metrics = live.stream.metrics;
  const decoded = metrics?.decoded_bytes_per_sec ?? summary?.speed ?? 0;
  const network = metrics?.network_bytes_per_sec ?? 0;
  const servers = metrics?.servers ?? [];
  const conns = servers.reduce((a, s) => a + s.active_connections, 0);
  const ceiling = servers.reduce(
    (a, s) => a + (s.enabled ? s.connection_ceiling : 0),
    0,
  );
  const counts = summary?.counts;
  const articles = metrics?.articles;
  const total = articles ? articles.ok + articles.missing + articles.failed : 0;
  const missingPct =
    articles && total > 0 ? (articles.missing / total) * 100 : null;
  const [speedNum, speedUnit] = split(formatSpeed(decoded));
  const [remNum, remUnit] = split(formatBytes(summary?.bytes_remaining ?? 0));

  // ---- the chart ----
  const n = series?.points ?? 0;
  const net = fill(series?.network_bytes_per_sec, n).map(
    (v) => v / chart.scale,
  );
  const dec = fill(series?.decoded_bytes_per_sec, n).map(
    (v) => v / chart.scale,
  );
  const conSeries = fill(series?.connections, n);
  const limit = status?.bandwidth_limit ?? 0;
  const sampled = (series?.network_bytes_per_sec ?? []).filter(
    (v) => typeof v === "number",
  ) as number[];
  const peak = sampled.length ? Math.max(...sampled) : 0;
  const avg = sampled.length
    ? sampled.reduce((a, b) => a + b, 0) / sampled.length
    : 0;
  const downloaded = (
    (series?.decoded_bytes_per_sec ?? []).filter(
      (v) => typeof v === "number",
    ) as number[]
  ).reduce((a, b) => a + b * (series?.step_seconds ?? 0), 0);
  const win = series?.window_seconds ?? rangeSeconds(range);
  const labels = series
    ? [0, 1, 2, 3, 4].map((i) =>
        hhmm(
          new Date(
            new Date(series.start).getTime() +
              (series.window_seconds * 1000 * i) / 4,
          ),
        ),
      )
    : [];
  const clamped = range === "7d";
  const rangeText = clamped
    ? "last 24 h (the telemetry ring keeps 24 h, so 7 d shows its full length)"
    : `last ${RANGES.find((r) => r.value === range)
        ?.value.replace("m", " min")
        .replace("h", " h")}`;

  // ---- storage alert ----
  const sv = info?.volumes.find((v) => v.roles.includes("incomplete"));
  const fv = incompleteVolume(forecast);
  const dir = info?.dirs.find((d) => d.role === "incomplete");
  const alert =
    sv && (sv.intake_paused || fv?.crosses_at) ? (
      <Alert
        tone={sv.intake_paused ? "bad" : "warn"}
        title={
          sv.intake_paused
            ? "Downloads paused: the incomplete volume is low on space"
            : "The incomplete volume is projected to run low"
        }
        action={
          <Button
            variant="secondary"
            size="sm"
            onClick={() => navigate("settings-storage")}
          >
            Review storage
          </Button>
        }
      >
        {dir?.path ?? "The incomplete directory"} has{" "}
        {formatBytes(sv.free_bytes ?? 0)} free. Intake pauses below{" "}
        {formatBytes(sv.pause_threshold_bytes)}; the queue needs up to{" "}
        {formatBytes(sv.projected_need_bytes)} on this volume at one time.
        {!sv.intake_paused && fv?.crosses_at
          ? ` At the current speed it crosses that line around ${hhmm(fv.crosses_at)}.`
          : ""}
      </Alert>
    ) : null;

  const picked = jobs.filter((j) => selected.has(j.id));
  const ids = picked.map((j) => j.id);
  const tabs = TABS.map((t) => ({
    value: t.id,
    label: `${t.label} ${t.id === "all" ? (summary?.total ?? 0) : groupCount(counts, t.groups)}`,
  }));
  const empty = loaded && !error && (summary?.total ?? 0) === 0;
  const finish = summary?.finish_at ? hhmm(summary.finish_at) : null;
  const sub = summary
    ? `${summary.total} ${summary.total === 1 ? "job" : "jobs"} in queue · ${formatBytes(summary.bytes_remaining)} remaining${finish ? " · finishes around " : ""}`
    : "Loading the queue…";

  const failedNote = recent.find((j) => j.state === "failed" && j.explanation);

  // ---- the cards, by id; the layout of the preferences decides which show ----
  const render: Record<string, () => React.ReactNode> = {
    speed: () => (
      <StatCard
        label="Download speed"
        value={speedNum}
        unit={speedUnit}
        icon="arrow-down"
        sub={
          network > 0
            ? `decoded · ${formatSpeed(network)} on the wire`
            : "decoded"
        }
        trend={n > 1 ? dec.slice(-30) : undefined}
      />
    ),
    remaining: () => (
      <StatCard
        label="Remaining"
        value={remNum}
        unit={remUnit}
        icon="hourglass"
        sub={
          summary?.downloads_paused
            ? "downloads are paused"
            : summary?.eta_seconds
              ? `ETA ${formatEta(summary.eta_seconds)} at current speed`
              : "no ETA while nothing downloads"
        }
      />
    ),
    connections: () => (
      <StatCard
        label="Connections"
        value={conns}
        unit={ceiling > 0 ? `/ ${ceiling}` : undefined}
        icon="network"
        sub={
          servers.length
            ? `across ${servers.filter((s) => s.active_connections > 0).length || servers.length} ${servers.length === 1 ? "server" : "servers"}`
            : "no data yet"
        }
        trend={n > 1 ? conSeries.slice(-30) : undefined}
        trendColor="var(--az-brand-sky)"
      />
    ),
    running: () => (
      <StatCard
        label="Post-processing"
        value={summary?.active_postprocessing ?? 0}
        unit="running"
        icon="wrench"
        sub={
          [
            ["verifying", "verifying"],
            ["repairing", "repairing"],
            ["extracting", "extracting"],
            ["finalizing", "finalizing"],
          ]
            .filter(([s]) => (counts?.[s!] ?? 0) > 0)
            .map(([s, l]) => `${counts?.[s!]} ${l}`)
            .join(" · ") || "verify, repair, extract"
        }
      />
    ),
    completed: () => (
      <StatCard
        label="Completed today"
        value={today ? today.count : "—"}
        unit={today ? (today.count === 1 ? "job" : "jobs") : undefined}
        icon="circle-check"
        delta={
          today
            ? {
                value: `${today.count >= today.yesterday ? "+" : "−"}${Math.abs(today.count - today.yesterday)} vs. yesterday`,
                direction: today.count >= today.yesterday ? "up" : "down",
              }
            : undefined
        }
        sub={today ? formatBytes(today.bytes) : undefined}
      />
    ),
    health: () => (
      <StatCard
        label="Article health"
        value={missingPct == null ? "—" : (100 - missingPct).toFixed(2)}
        unit={missingPct == null ? undefined : "%"}
        icon="shield-check"
        sub={
          missingPct == null
            ? "no articles yet"
            : `${missingPct.toFixed(2)}% missing${articles && articles.failed > 0 ? `, ${articles.failed} failed` : ""}`
        }
      />
    ),
    throughput: () => (
      <section className="az-card gz-panel" aria-labelledby="dash-throughput">
        <div className="gz-panel__head">
          <div>
            <h2 id="dash-throughput" className="gz-panel__title">
              Throughput
            </h2>
            <p className="gz-panel__sub">
              {chart.unit}, {rangeText}
              {series ? `, ${stepLabel(series.step_seconds)} buckets` : ""}
            </p>
          </div>
          <ChartLegend
            items={[
              { label: "Network", value: (network / chart.scale).toFixed(1) },
              { label: "Decoded", value: (decoded / chart.scale).toFixed(1) },
              ...(limit > 0
                ? [
                    {
                      label: "Limit",
                      color: "var(--az-faint)",
                      value: String(Math.round(limit / chart.scale)),
                    },
                  ]
                : []),
            ]}
          />
        </div>
        {series && n > 1 ? (
          <LineChart
            label={`Network and decoded throughput, ${rangeText}`}
            series={[
              { data: net },
              { data: dec },
              ...(limit > 0
                ? [
                    {
                      data: net.map(() => limit / chart.scale),
                      color: "var(--az-faint)",
                    },
                  ]
                : []),
            ]}
            labels={labels}
            height={200}
          />
        ) : (
          <p className="gz-none">
            {series ? "No samples yet." : "Loading the chart…"}
          </p>
        )}
        <div className="gz-chartfoot">
          <span>
            Peak <b className="gz-mono">{formatSpeed(peak)}</b>
          </span>
          <span>
            Average <b className="gz-mono">{formatSpeed(avg)}</b>
          </span>
          <span>
            Downloaded <b className="gz-mono">{formatBytes(downloaded)}</b>
          </span>
          <Bottleneck />
          {clamped && win >= RING_SECONDS && (
            <span>History is kept for 24 h</span>
          )}
        </div>
      </section>
    ),
    servers: () => <ServersCard />,
    queue: () => (
      <section className="az-card gz-tablecard" aria-labelledby="dash-queue">
        <div className="gz-dashhead">
          <div className="gz-dashhead__title">
            <h2 id="dash-queue" className="gz-panel__title">
              Queue
            </h2>
            <SegmentedControl
              options={tabs}
              value={tab}
              onChange={setTab}
              aria-label="Filter queue"
            />
          </div>
          <div className="gz-filters" style={{ padding: 0 }}>
            <div style={{ width: 220 }}>
              <Input
                size="sm"
                icon="search"
                type="search"
                placeholder="Filter by name or category"
                aria-label="Filter queue"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
            </div>
            <Button
              variant="secondary"
              size="sm"
              icon="pause"
              disabled={ids.length === 0}
              onClick={() => void actions.bulk(ids, "pause")}
            >
              Pause
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="chevrons-up"
              disabled={ids.length === 0}
              onClick={() => void actions.bulk(ids, "move_top")}
            >
              Move to top
            </Button>
            <DropdownMenu
              align="end"
              trigger={
                <IconButton
                  icon="ellipsis"
                  label="More bulk actions"
                  aria-haspopup="menu"
                  disabled={ids.length === 0}
                />
              }
              items={[
                {
                  label: "Resume",
                  icon: "play",
                  onSelect: () => void actions.bulk(ids, "resume"),
                },
                {
                  label: "Move to bottom",
                  icon: "chevrons-down",
                  onSelect: () => void actions.bulk(ids, "move_bottom"),
                },
                { divider: true },
                {
                  label: "Remove…",
                  icon: "trash-2",
                  danger: true,
                  onSelect: () => actions.askRemove(picked),
                },
              ]}
            />
          </div>
        </div>
        {empty ? (
          <div style={{ padding: 20 }}>
            <EmptyQueue onAdd={() => navigate("add")} />
          </div>
        ) : jobs.length === 0 ? (
          <p className="gz-none">No jobs match this filter.</p>
        ) : (
          <QueueTable
            jobs={jobs}
            variant="dashboard"
            selected={selected}
            onSelectedChange={setSelected}
            progress={live.stream.progress}
            actions={actions}
            sortable={tab === "all" && !q}
            caption="Jobs in the queue"
          />
        )}
        <div className="gz-foot">
          <span>
            {picked.length > 0 ? `${picked.length} selected · ` : ""}
            drag rows to reorder
          </span>
          <a href={hrefFor("queue")}>Open full queue ({summary?.total ?? 0})</a>
        </div>
      </section>
    ),
    postprocessing: () => <PostProcessingCard jobs={post} />,
    recent: () => (
      <section className="az-card gz-panel" aria-labelledby="dash-recent">
        <div className="gz-row">
          <h2 id="dash-recent" className="gz-panel__title">
            Recently finished
          </h2>
          <a href={hrefFor("history")}>History</a>
        </div>
        {recent.length === 0 && (
          <p className="gz-panel__sub">Nothing has finished yet.</p>
        )}
        <div>
          {recent.map((j) => (
            <div key={j.id} className="gz-row gz-recent">
              <a href={hrefFor("job", j.id)} className="gz-ellipsis">
                {j.name}
              </a>
              <Badge
                tone={TONE[j.state] ?? "neutral"}
                icon={
                  j.state === "completed"
                    ? "circle-check"
                    : j.state === "failed"
                      ? "circle-x"
                      : undefined
                }
              >
                {STATE_LABEL[j.state]}
              </Badge>
            </div>
          ))}
        </div>
        {failedNote && (
          <p className="gz-panel__sub" style={{ fontSize: 11 }}>
            {failedNote.name}: {failedNote.explanation}
          </p>
        )}
      </section>
    ),
    storage: () => (
      <StorageCard info={info} forecast={forecast} onChanged={reloadStorage} />
    ),
    schedule: () => <ScheduleCard />,
    categories: () => <CategoriesCard />,
    activity: () => <ActivityCard />,
    bottleneck: () => <BottleneckCard />,
    quota: () => <QuotaCard />,
  };
  const layout = knownCards(prefs.dashboard.cards).filter((c) => !c.hidden);

  return (
    <>
      <PageHead
        eyebrow="Download client"
        title="Dashboard"
        sub={
          <>
            {sub}
            {finish && <span className="gz-mono">{finish}</span>}
          </>
        }
        actions={
          <>
            <HealthBadge />
            <SegmentedControl
              options={RANGES.map((r) => r.value)}
              value={range}
              onChange={(v) => {
                setRange(v);
                void save({ time_range: v }).catch(() => undefined);
              }}
              mono
              aria-label="Time range"
            />
            <Button
              variant="secondary"
              size="sm"
              icon="layers"
              onClick={() => navigate("customize")}
            >
              Customize
            </Button>
          </>
        }
      />
      {error && (
        <Alert tone="bad" title="Could not load the dashboard">
          {error}
        </Alert>
      )}
      {alert}
      {!loaded && !error && (
        <LoadingBlock label="Loading the dashboard…" cards={6} rows={0} />
      )}
      {loaded && (
        <div className="gz-cards">
          {layout.map((c) => (
            <div
              key={c.id}
              className={`gz-card gz-card--${c.width}`}
              data-card={c.id}
            >
              {render[c.id]?.()}
            </div>
          ))}
        </div>
      )}
      {actions.nodes}
    </>
  );
}
