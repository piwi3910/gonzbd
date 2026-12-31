import { useEffect, useMemo, useRef, useState } from "react";
import { SpeedUnit } from "../ui/SpeedUnit.tsx";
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
} from "../ds/index.ts";
import { StatCard } from "./Stat.tsx";
import { PageHeader, useDensity } from "../v2/index.ts";
import { Bottleneck } from "./Bottleneck.tsx";
import { HealthBadge } from "../diagnostics/Health.tsx";
import { useLive } from "../events/useEventStream.ts";
import { useRates } from "../metrics/rates.ts";
import {
  formatBytes,
  formatClock,
  formatEta,
  formatFixed,
  formatNumber,
  formatSpeed,
  speedUnitSpoken,
  speedChartUnit,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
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
import { hrefFor, navigate, useRoute } from "../router.ts";
import { EmptyQueue, LoadingBlock } from "../states/States.tsx";
import {
  RANGES,
  useCompletedToday,
  usePostJobs,
  useRecent,
  useSeries,
  useStatus,
  useStorage,
} from "./hooks.ts";
import { usePrefs, type CardPlacement } from "../prefs/prefs.tsx";
import { LayoutEditor, PlacedCard } from "./CardEditor.tsx";
import {
  ActivityCard,
  BottleneckCard,
  CategoriesCard,
  QuotaCard,
  ScheduleCard,
} from "./ExtraCards.tsx";
import {
  DiscoverFeedCard,
  discoverShown,
  useDiscoverFeed,
} from "./DiscoverFeedCard.tsx";
import { PeersMapCard, usePeerCountries } from "./PeersMapCard.tsx";
import { PostProcessingCard } from "./PostProcessingCard.tsx";
import { ServersCard } from "./ServersCard.tsx";
import {
  DebridConversionsCard,
  DebridUsageCard,
  DownloadsCard,
  TorrentPeersCard,
  TorrentRatioCard,
  TorrentSeedingCard,
  TorrentUploadCard,
  WebSourcesCard,
  WebTransfersCard,
} from "./ProtocolCards.tsx";
import { ProtocolSection } from "./ProtocolSection.tsx";
import { ProtocolVolume } from "./ProtocolVolume.tsx";
import {
  sectionOfCard,
  sectionRoutes,
  SECTIONS,
  type SectionId,
} from "./sections.ts";
import { ServerVolume } from "./ServerVolume.tsx";
import { useProtocolHealth } from "../protocols/health.tsx";
import { incompleteVolume, StorageCard } from "./StorageCard.tsx";
import { PluginPanels } from "../plugins/PluginPanels.tsx";
import "./dashboard.css";
import "./cards.css";

/** Rows of the queue card: fewer at the compact density, so the Overview fits one screen. */
const rowsFor = (d: string) => (d === "compact" ? 5 : 8);

const TABS = (): { id: string; label: string; groups: StateGroup[] }[] => [
  { id: "all", label: t("dashboard.dashboard.tab.all"), groups: [] },
  {
    id: "active",
    label: t("dashboard.dashboard.tab.active"),
    groups: ["downloading", "postprocessing"],
  },
  {
    id: "queued",
    label: t("dashboard.dashboard.tab.queued"),
    groups: ["queued"],
  },
  {
    id: "paused",
    label: t("dashboard.dashboard.tab.paused"),
    groups: ["paused"],
  },
  {
    id: "attention",
    label: t("dashboard.dashboard.tab.attention"),
    groups: ["attention"],
  },
];

const hhmm = formatClock;

/** An axis label: the time of day for a window of a day or less, the date and hour beyond. */
const axisLabel = (d: Date, windowSeconds: number) =>
  windowSeconds <= 86400
    ? hhmm(d)
    : `${d.toLocaleDateString(undefined, { day: "numeric", month: "short" })} ${hhmm(d)}`;

function split(text: string): [string, string] {
  const i = text.lastIndexOf(" ");
  return [text.slice(0, i), text.slice(i + 1)];
}

const stepLabel = (s: number) =>
  s < 60
    ? t("dashboard.dashboard.step.s", { n: s })
    : s < 3600
      ? t("dashboard.dashboard.step.min", { n: Math.round(s / 60) })
      : s < 86400
        ? t("dashboard.dashboard.step.h", { n: Math.round(s / 3600) })
        : t("dashboard.dashboard.step.d", { n: Math.round(s / 86400) });

/** "last 15 min", "last 6 h": the picker's value ("15m", "6h") in words. */
const lastText = (value: string) => {
  const m = /^(\d+)([mhd])$/.exec(value);
  const n = Number(m?.[1] ?? 1);
  return m?.[2] === "m"
    ? t("dashboard.dashboard.last.min", { n })
    : m?.[2] === "d"
      ? t("dashboard.dashboard.last.d", { n })
      : t("dashboard.dashboard.last.h", { n });
};

/** A column padded to n points. A gap (the app was not running) stays null, so the chart breaks the line there instead of dropping to zero. */
const fill = (
  col: (number | null)[] | undefined,
  n: number,
): (number | null)[] => {
  const out: (number | null)[] = [];
  for (let i = 0; i < n; i++) {
    const v = col?.[i];
    out.push(typeof v === "number" ? v : null);
  }
  return out;
};

const scaled = (col: (number | null)[], scale: number) =>
  col.map((v) => (v == null ? null : v / scale));

const TONE: Record<string, string> = {
  completed: "good",
  failed: "bad",
  cancelled: "outline",
};

/** Home screen: live speed, throughput, servers, queue, post-processing and storage. */
/** The cards that are one number with a line under it: they keep their own height in a row with a tall panel. */
const STAT_CARDS = new Set([
  "speed",
  "remaining",
  "running",
  "completed",
  "health",
  "connections",
  "torrent-peers",
  "torrent-upload",
  "torrent-ratio",
  "torrent-seeding",
  "debrid-conversions",
  "debrid-usage",
  "web-transfers",
  "web-sources",
]);

export function Dashboard() {
  const mode = useSpeedMode();
  const density = useDensity();
  const rows = rowsFor(density);
  const chart = speedChartUnit(mode);
  const live = useLive();
  const { prefs, loaded: prefsLoaded, save } = usePrefs();
  const health = useProtocolHealth();
  // The Discover feed card asks the server only when a layout holds it (GONZBD-331).
  const wantsDiscover = [
    prefs.dashboard.cards,
    ...Object.values(prefs.dashboard.layouts ?? {}),
  ].some((l) => l?.some((c) => c.id === "discover-feed" && !c.hidden));
  const discover = useDiscoverFeed(wantsDiscover);
  // The Peers by country card asks the server only when a layout holds it (GONZBD-335).
  const wantsPeers = [
    prefs.dashboard.cards,
    ...Object.values(prefs.dashboard.layouts ?? {}),
  ].some((l) => l?.some((c) => c.id === "peers-map" && !c.hidden));
  const peers = usePeerCountries(wantsPeers);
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
    const timer = setTimeout(() => setQ(search.trim()), 250);
    return () => clearTimeout(timer);
  }, [search]);

  const tabDefs = TABS();
  const groups = tabDefs.find((d) => d.id === tab)?.groups ?? [];
  const query = useMemo(
    () => ({
      limit: rows,
      offset: 0,
      q: q || undefined,
      states: groups.length ? statesOf(groups) : undefined,
    }),
    [q, groups, rows],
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
  const rates = useRates();
  const decoded = rates.decoded;
  const network = rates.network;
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
  const net = scaled(fill(series?.network_bytes_per_sec, n), chart.scale);
  const dec = scaled(fill(series?.decoded_bytes_per_sec, n), chart.scale);
  const limit = status?.bandwidth_limit ?? 0;
  const sampled = (series?.network_bytes_per_sec ?? []).filter(
    (v) => typeof v === "number",
  ) as number[];
  const peak = sampled.length ? Math.max(...sampled) : 0;
  const avg = sampled.length
    ? sampled.reduce((a, b) => a + b, 0) / sampled.length
    : 0;
  // The exact byte total of the window when the server sends it; the rates
  // times the step otherwise.
  const downloaded =
    series?.decoded_bytes_total ??
    (
      (series?.decoded_bytes_per_sec ?? []).filter(
        (v) => typeof v === "number",
      ) as number[]
    ).reduce((a, b) => a + b * (series?.step_seconds ?? 0), 0);
  const labels = series
    ? [0, 1, 2, 3, 4].map((i) =>
        axisLabel(
          new Date(
            new Date(series.start).getTime() +
              (series.window_seconds * 1000 * i) / 4,
          ),
          series.window_seconds,
        ),
      )
    : [];
  const rangeText = lastText(
    RANGES.find((r) => r.value === range)?.value ?? range,
  );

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
            ? t("dashboard.dashboard.alert.paused")
            : t("dashboard.dashboard.alert.low")
        }
        action={
          <Button
            variant="secondary"
            size="sm"
            onClick={() => navigate("settings-storage")}
          >
            {t("dashboard.dashboard.alert.review")}
          </Button>
        }
      >
        {t("dashboard.dashboard.alert.body", {
          dir: dir?.path ?? t("dashboard.dashboard.alert.dir"),
          free: formatBytes(sv.free_bytes ?? 0),
          threshold: formatBytes(sv.pause_threshold_bytes),
          need: formatBytes(sv.projected_need_bytes),
        })}
        {!sv.intake_paused && fv?.crosses_at
          ? t("dashboard.dashboard.alert.cross", { time: hhmm(fv.crosses_at) })
          : ""}
      </Alert>
    ) : null;

  const picked = jobs.filter((j) => selected.has(j.id));
  const ids = picked.map((j) => j.id);
  const tabs = tabDefs.map((d) => ({
    value: d.id,
    label: t("dashboard.dashboard.tab.count", {
      label: d.label,
      count:
        d.id === "all" ? (summary?.total ?? 0) : groupCount(counts, d.groups),
    }),
  }));
  const empty = loaded && !error && (summary?.total ?? 0) === 0;
  const finish = summary?.finish_at ? hhmm(summary.finish_at) : null;
  const sub = summary
    ? t(finish ? "dashboard.dashboard.subFinish" : "dashboard.dashboard.sub", {
        count: summary.total,
        size: formatBytes(summary.bytes_remaining),
      })
    : t("dashboard.dashboard.loadingQueue");

  const failedNote = recent.find((j) => j.state === "failed" && j.explanation);

  // ---- the cards, by id; the layout of the preferences decides which show ----
  const render: Record<string, () => React.ReactNode> = {
    speed: () => (
      <StatCard
        label={t("dashboard.dashboard.speed")}
        value={speedNum}
        unit={<SpeedUnit unit={speedUnit} />}
        icon="arrow-down"
        sub={
          network > 0
            ? t("dashboard.dashboard.speedWire", {
                speed: formatSpeed(network),
              })
            : t("dashboard.dashboard.decoded")
        }
      />
    ),
    remaining: () => (
      <StatCard
        label={t("dashboard.dashboard.remaining")}
        value={remNum}
        unit={remUnit}
        icon="hourglass"
        sub={
          summary?.downloads_paused
            ? t("dashboard.dashboard.paused")
            : summary?.eta_seconds
              ? t("dashboard.dashboard.eta", {
                  eta: formatEta(summary.eta_seconds),
                })
              : t("dashboard.dashboard.noEta")
        }
      />
    ),
    connections: () => (
      <StatCard
        label={t("dashboard.dashboard.connections")}
        value={conns}
        unit={ceiling > 0 ? `/ ${ceiling}` : undefined}
        icon="network"
        sub={
          servers.length
            ? t("dashboard.dashboard.across", {
                n:
                  servers.filter((s) => s.active_connections > 0).length ||
                  servers.length,
                total: servers.length,
              })
            : t("dashboard.dashboard.noData")
        }
      />
    ),
    running: () => (
      <StatCard
        label={t("dashboard.post.title")}
        value={summary?.active_postprocessing ?? 0}
        unit={t("dashboard.dashboard.running")}
        icon="wrench"
        sub={
          [
            ["verifying", t("dashboard.dashboard.running.verifying")],
            ["repairing", t("dashboard.dashboard.running.repairing")],
            ["extracting", t("dashboard.dashboard.running.extracting")],
            ["finalizing", t("dashboard.dashboard.running.finalizing")],
          ]
            .filter(([s]) => (counts?.[s!] ?? 0) > 0)
            .map(([s, l]) => `${formatNumber(counts?.[s!] ?? 0)} ${l}`)
            .join(" · ") || t("dashboard.dashboard.running.none")
        }
      />
    ),
    completed: () => (
      <StatCard
        label={t("dashboard.dashboard.completedToday")}
        value={today ? today.count : "—"}
        unit={
          today
            ? t("dashboard.dashboard.jobUnit", { count: today.count })
            : undefined
        }
        icon="circle-check"
        sub={
          today
            ? `${formatBytes(today.bytes)} · ${t(
                "dashboard.dashboard.vsYesterday",
                {
                  delta: `${today.count >= today.yesterday ? "+" : "−"}${formatNumber(Math.abs(today.count - today.yesterday))}`,
                },
              )}`
            : undefined
        }
      />
    ),
    health: () => (
      <StatCard
        label={t("dashboard.dashboard.health")}
        value={missingPct == null ? "—" : formatFixed(100 - missingPct, 2)}
        unit={missingPct == null ? undefined : "%"}
        icon="shield-check"
        sub={
          missingPct == null
            ? t("dashboard.dashboard.noArticles")
            : articles && articles.failed > 0
              ? t("dashboard.dashboard.missingFailed", {
                  rate: formatFixed(missingPct, 2),
                  count: articles.failed,
                })
              : t("dashboard.dashboard.missing", {
                  rate: formatFixed(missingPct, 2),
                })
        }
      />
    ),
    throughput: () => (
      <section className="az-card gz-panel" aria-labelledby="dash-throughput">
        <div className="gz-panel__head">
          <div>
            <h2 id="dash-throughput" className="gz-panel__title">
              {t("dashboard.dashboard.throughput")}
            </h2>
            <p className="gz-panel__sub">
              {series
                ? t("dashboard.dashboard.throughputSubSteps", {
                    unit: chart.unit,
                    range: rangeText,
                    step: stepLabel(series.step_seconds),
                  })
                : t("dashboard.dashboard.throughputSub", {
                    unit: chart.unit,
                    range: rangeText,
                  })}
            </p>
          </div>
          <ChartLegend
            items={[
              {
                label: t("dashboard.dashboard.network"),
                value: formatFixed(network / chart.scale, 1),
              },
              {
                label: t("dashboard.dashboard.decodedLabel"),
                value: formatFixed(decoded / chart.scale, 1),
              },
              ...(limit > 0
                ? [
                    {
                      label: t("dashboard.dashboard.limit"),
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
            label={t("dashboard.dashboard.chartLabel", {
              unit: speedUnitSpoken(chart.unit),
              range: rangeText,
            })}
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
            height={density === "compact" ? 96 : 170}
          />
        ) : (
          <p className="gz-none">
            {series
              ? t("dashboard.dashboard.noSamples")
              : t("dashboard.dashboard.loadingChart")}
          </p>
        )}
        <div className="gz-chartfoot">
          <span>
            {t("dashboard.dashboard.peak")}{" "}
            <b className="gz-mono">{formatSpeed(peak)}</b>
          </span>
          <span>
            {t("dashboard.dashboard.average")}{" "}
            <b className="gz-mono">{formatSpeed(avg)}</b>
          </span>
          <span>
            {t("dashboard.dashboard.downloaded")}{" "}
            <b className="gz-mono">{formatBytes(downloaded)}</b>
          </span>
          <Bottleneck />
        </div>
      </section>
    ),
    downloads: () => <DownloadsCard />,
    "protocol-volume": () => <ProtocolVolume range={range} card />,
    "server-volume": () => (
      <section className="az-card gz-panel" aria-labelledby="dash-volume">
        <ServerVolume range={range} bare />
      </section>
    ),
    "torrent-peers": () => <TorrentPeersCard />,
    "torrent-upload": () => <TorrentUploadCard />,
    "torrent-ratio": () => <TorrentRatioCard />,
    "torrent-seeding": () => <TorrentSeedingCard />,
    "debrid-conversions": () => <DebridConversionsCard />,
    "debrid-usage": () => <DebridUsageCard range={range} />,
    "web-transfers": () => <WebTransfersCard />,
    "web-sources": () => <WebSourcesCard />,
    servers: () => <ServersCard />,
    queue: () => (
      <section className="az-card gz-tablecard" aria-labelledby="dash-queue">
        <div className="gz-dashhead">
          <div className="gz-dashhead__title">
            <h2 id="dash-queue" className="gz-panel__title">
              {t("dashboard.dashboard.queue")}
            </h2>
            <SegmentedControl
              options={tabs}
              value={tab}
              onChange={setTab}
              aria-label={t("dashboard.dashboard.filter.aria")}
            />
          </div>
          <div className="gz-filters" style={{ padding: 0 }}>
            <div style={{ width: 220 }}>
              <Input
                size="sm"
                icon="search"
                type="search"
                placeholder={t("dashboard.dashboard.filter.placeholder")}
                aria-label={t("dashboard.dashboard.filter.aria")}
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
              {t("common.pause")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="chevrons-up"
              disabled={ids.length === 0}
              onClick={() => void actions.bulk(ids, "move_top")}
            >
              {t("dashboard.dashboard.moveTop")}
            </Button>
            <DropdownMenu
              align="end"
              trigger={
                <IconButton
                  icon="ellipsis"
                  label={t("dashboard.dashboard.moreBulk")}
                  aria-haspopup="menu"
                  disabled={ids.length === 0}
                />
              }
              items={[
                {
                  label: t("common.resume"),
                  icon: "play",
                  onSelect: () => void actions.bulk(ids, "resume"),
                },
                {
                  label: t("dashboard.dashboard.moveBottom"),
                  icon: "chevrons-down",
                  onSelect: () => void actions.bulk(ids, "move_bottom"),
                },
                { divider: true },
                {
                  label: t("dashboard.dashboard.remove"),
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
          <p className="gz-none">{t("dashboard.dashboard.noMatch")}</p>
        ) : (
          <QueueTable
            jobs={jobs}
            variant="dashboard"
            selected={selected}
            onSelectedChange={setSelected}
            progress={live.stream.progress}
            actions={actions}
            sortable={tab === "all" && !q}
            caption={t("dashboard.dashboard.caption")}
          />
        )}
        <div className="gz-foot">
          <span>
            {picked.length > 0
              ? t("dashboard.dashboard.selected", { count: picked.length })
              : ""}
            {t("dashboard.dashboard.drag")}
          </span>
          <a href={hrefFor("queue")}>
            {t("dashboard.dashboard.openQueue", {
              count: summary?.total ?? 0,
            })}
          </a>
        </div>
      </section>
    ),
    postprocessing: () => <PostProcessingCard jobs={post} />,
    recent: () => (
      <section className="az-card gz-panel" aria-labelledby="dash-recent">
        <div className="gz-row">
          <h2 id="dash-recent" className="gz-panel__title">
            {t("dashboard.dashboard.recent")}
          </h2>
          <a href={hrefFor("history")}>{t("dashboard.dashboard.history")}</a>
        </div>
        {recent.length === 0 && (
          <p className="gz-panel__sub">
            {t("dashboard.dashboard.nothingFinished")}
          </p>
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
          <p className="gz-panel__sub">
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
    "discover-feed": () => (
      <DiscoverFeedCard state={discover.state} onRetry={discover.reload} />
    ),
    "peers-map": () => (
      <PeersMapCard state={peers.state} onRetry={peers.reload} />
    ),
  };
  const editing = useRoute() === "customize";
  const sectionRoutesOf = (id: SectionId) => sectionRoutes(id, health);
  /** Whether the cards of a group show on the dashboard: the neutral ones always, a section when its protocol is in use. */
  const inUse = (group: string) =>
    group === "neutral" || sectionRoutesOf(group as SectionId).length > 0;
  const place = (c: CardPlacement) => (
    <PlacedCard
      key={c.id}
      id={c.id}
      width={c.width}
      stat={STAT_CARDS.has(c.id)}
    >
      {render[c.id]?.()}
    </PlacedCard>
  );

  return (
    <>
      <PageHeader
        crumbs={[
          { label: "Gonzo", href: "#/overview" },
          { label: t("dashboard.dashboard.title") },
        ]}
        title={t("dashboard.dashboard.title")}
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
              aria-label={t("dashboard.dashboard.timeRange")}
            />
            {!editing && (
              <Button
                variant="secondary"
                size="sm"
                icon="layers"
                onClick={() => navigate("customize")}
              >
                {t("dashboard.dashboard.customize")}
              </Button>
            )}
          </>
        }
      />
      {error && (
        <Alert tone="bad" title={t("dashboard.dashboard.loadError")}>
          {error}
        </Alert>
      )}
      {alert}
      {!loaded && !error && (
        <LoadingBlock
          label={t("dashboard.dashboard.loading")}
          cards={6}
          rows={0}
        />
      )}
      <LayoutEditor inUse={inUse}>
        {({ cards, editing: on }) => {
          // The Discover feed card is ignored while no indexer and no RSS feed exists, except in Customize.
          const layout = cards.filter(
            (c) =>
              !c.hidden &&
              (c.id !== "discover-feed" || on || discoverShown(discover.state)),
          );
          // The protocol-neutral cards come first, then a section for each protocol in use with its own cards.
          const neutral = layout.filter((c) => !sectionOfCard(c.id));
          const sections = SECTIONS.map((def) => ({
            def,
            routes: sectionRoutesOf(def.id),
            cards: layout.filter((c) => sectionOfCard(c.id)?.id === def.id),
          })).filter((s) => s.routes.length > 0 && s.cards.length > 0);
          return (
            <>
              {loaded && (neutral.length > 0 || on) && (
                <div className="gz-cards" data-group="neutral">
                  {neutral.map(place)}
                </div>
              )}
              {loaded &&
                sections.map((s) => (
                  <ProtocolSection key={s.def.id} def={s.def} routes={s.routes}>
                    <div className="gz-cards" data-group={s.def.id}>
                      {s.cards.map(place)}
                    </div>
                  </ProtocolSection>
                ))}
            </>
          );
        }}
      </LayoutEditor>
      {loaded && (
        <div className="gz-plugin-dash">
          <PluginPanels slot="dashboard" />
        </div>
      )}
      {actions.nodes}
    </>
  );
}
