import { useEffect, useMemo, useState } from "react";
import { SpeedUnit } from "../ui/SpeedUnit.tsx";
import { api } from "../api/client.ts";
import type { QueueJob, ServerEntry } from "../api/types.ts";
import { QueueForecastBadge } from "../forecast/ForecastView.tsx";
import {
  Alert,
  Badge,
  Button,
  Icon,
  Meter,
  SegmentedControl,
  Sparkline,
} from "../ds/index.ts";
import { incompleteVolume } from "../dashboard/StorageCard.tsx";
import {
  useCompletedToday,
  usePostJobs,
  useRecent,
  useSeries,
  useStatus,
  useStorage,
} from "../dashboard/hooks.ts";
import { useLive } from "../events/useEventStream.ts";
import { SECTIONS } from "../dashboard/sections.ts";
import { MobileProtocols, MobileSection } from "./MobileSections.tsx";
import { useRates } from "../metrics/rates.ts";
import { t } from "../i18n/index.ts";
import {
  formatBytes,
  formatClock,
  formatEta,
  formatSpeed,
  speedChartUnit,
  useSpeedMode,
} from "../format.ts";
import { fetchStatus, setDownloadsPaused } from "../queue/actions.ts";
import {
  groupCount,
  stateBadge,
  STATE_LABEL,
  statesOf,
  type StateGroup,
} from "../queue/model.ts";
import { useQueueActions } from "../queue/useQueueActions.tsx";
import { useQueueData } from "../queue/useQueueData.ts";
import { hrefFor, sourcesHref, navigate } from "../router.ts";
import { useServerStats } from "../servers/useServerStats.ts";
import { EmptyQueue, LoadingBlock } from "../states/States.tsx";
import "./mobile.css";

const ACTIVE: StateGroup[] = [
  "downloading",
  "postprocessing",
  "paused",
  "attention",
];
const QUEUED: StateGroup[] = ["queued"];

function split(text: string): [string, string] {
  const i = text.lastIndexOf(" ");
  return [text.slice(0, i), text.slice(i + 1)];
}

/** The line under a job's meter: speed and ETA, or why nothing moves. */
function jobLine(j: QueueJob): string {
  switch (j.state) {
    case "downloading":
      return [
        j.speed > 0 ? formatSpeed(j.speed) : null,
        j.eta_seconds ? formatEta(j.eta_seconds) : null,
      ]
        .filter(Boolean)
        .join(" · ");
    case "waiting_for_space":
      return j.needs_space_bytes > 0
        ? t("mobile.mobileDashboard.needs", {
            size: formatBytes(j.needs_space_bytes),
          })
        : t("mobile.mobileDashboard.waitingForSpace");
    case "paused":
      return t("mobile.mobileDashboard.pausedAt", {
        time: formatClock(j.updated_at),
      });
    case "queued":
    case "submitted":
    case "fetching_nzb":
      return j.eta_seconds ? formatEta(j.eta_seconds) : STATE_LABEL[j.state];
    default:
      return `${STATE_LABEL[j.state]}${j.eta_seconds ? " · " + formatEta(j.eta_seconds) : ""}`;
  }
}

/** The phone dashboard (MobileDashboard artboard): the essentials and the queue. */
export function MobileDashboard() {
  useSpeedMode();
  const live = useLive();
  const [tab, setTab] = useState("active");
  const groups = tab === "queued" ? QUEUED : ACTIVE;
  const query = useMemo(
    () => ({ limit: 30, offset: 0, states: statesOf(groups) }),
    [groups],
  );
  const { list, summary, error, loaded, reload } = useQueueData(query);
  const actions = useQueueActions(reload);
  const { series } = useSeries("15m");
  const { info, forecast } = useStorage();
  const today = useCompletedToday();
  const recent = useRecent(8);
  const post = usePostJobs();
  const status = useStatus();
  // A choice made here holds until the server's own value changes.
  const [choice, setChoice] = useState<{
    value: boolean;
    base?: boolean;
  } | null>(null);
  const serverPaused = status?.downloads_paused;
  const isPaused =
    choice && choice.base === serverPaused
      ? choice.value
      : (serverPaused ?? false);

  const [servers, setServers] = useState<ServerEntry[]>([]);
  useEffect(() => {
    api<ServerEntry[]>("/api/v1/servers").then(
      (s) => setServers(Array.isArray(s) ? s : []),
      () => undefined,
    );
  }, [live.refetchTick]);
  const enabled = servers.filter((s) => s.enabled && s.id);
  const stats = useServerStats(enabled.map((s) => s.id as string));
  const downServers = enabled.filter((s) => stats[s.id as string]?.down);
  const upCount = enabled.length - downServers.length;

  async function togglePause() {
    const next = !isPaused;
    setChoice({ value: next, base: serverPaused });
    try {
      await setDownloadsPaused(next);
    } catch {
      setChoice(null);
      void fetchStatus().then(() => undefined);
    }
  }

  const decoded = useRates().decoded;
  const [speedNum, speedUnit] = split(formatSpeed(decoded));
  const left = summary?.bytes_remaining ?? 0;
  const finish = summary?.finish_at ? formatClock(summary.finish_at) : null;
  const spark = (series?.decoded_bytes_per_sec ?? [])
    .filter((v): v is number => typeof v === "number")
    .slice(-30)
    .map((v) => v / speedChartUnit().scale);

  const sv = info?.volumes.find((v) => v.roles.includes("incomplete"));
  const fv = incompleteVolume(forecast);
  const total = info?.dirs.find((d) => d.role === "incomplete")?.total_bytes;
  const usedPct =
    sv && total
      ? Math.round(((total - (sv.free_bytes ?? 0)) / total) * 100)
      : null;

  const jobs = list?.jobs ?? [];
  const counts = summary?.counts;
  const tabs = [
    {
      value: "active",
      label: t("mobile.mobileDashboard.tabActive", {
        count: groupCount(counts, ACTIVE),
      }),
    },
    {
      value: "queued",
      label: t("mobile.mobileDashboard.tabQueued", {
        count: groupCount(counts, QUEUED),
      }),
    },
    { value: "done", label: t("mobile.mobileDashboard.tabDone") },
  ];
  const failedToday = recent.filter((j) => j.state === "failed").length;
  const empty = loaded && !error && (summary?.total ?? 0) === 0;
  void post;

  const [drag, setDrag] = useState<string | null>(null);
  function dropAt(j: QueueJob, x: number, y: number) {
    setDrag(null);
    const el = document
      .elementFromPoint(x, y)
      ?.closest<HTMLElement>("[data-jobid]");
    const target = jobs.find((x) => x.id === el?.dataset.jobid);
    if (target && target.id !== j.id) actions.moveTo(j, target.position);
  }

  return (
    <div className="gz-md">
      <section
        className="az-card gz-md__hero"
        aria-label={t("mobile.mobileDashboard.heroAria")}
      >
        <span className="az-eyebrow">
          {isPaused
            ? t("mobile.mobileDashboard.paused")
            : t("mobile.mobileDashboard.downloading")}
        </span>
        <span className="gz-md__speed">
          {speedNum}
          <span className="gz-md__unit">
            <SpeedUnit unit={speedUnit} />
          </span>
        </span>
        <span className="gz-md__sub">
          {finish ? (
            <>
              {t("mobile.mobileDashboard.leftDoneAround", {
                size: formatBytes(left),
              })}{" "}
              <span className="gz-mono">{finish}</span>
            </>
          ) : (
            t("mobile.mobileDashboard.left", { size: formatBytes(left) })
          )}
        </span>
        <Sparkline data={spark} height={44} />
        <div className="gz-md__pair">
          <Button
            variant="secondary"
            icon={isPaused ? "play" : "pause"}
            onClick={() => void togglePause()}
            disabled={!status}
          >
            {isPaused
              ? t("mobile.mobileDashboard.resumeAll")
              : t("mobile.mobileDashboard.pauseAll")}
          </Button>
          <Button icon="plus" onClick={() => navigate("add")}>
            {t("mobile.mobileDashboard.addNzb")}
          </Button>
        </div>
      </section>

      {error && (
        <Alert tone="bad" title={t("mobile.mobileDashboard.loadError")}>
          {error}
        </Alert>
      )}
      {sv && (sv.intake_paused || fv?.crosses_at) && (
        <Alert
          tone={sv.intake_paused ? "bad" : "warn"}
          title={
            usedPct != null
              ? t("mobile.mobileDashboard.volumeAt", { percent: usedPct })
              : t("mobile.mobileDashboard.volumeLow")
          }
        >
          {sv.intake_paused
            ? t("mobile.mobileDashboard.downloadsPaused")
            : t("mobile.mobileDashboard.intakePausesBelow", {
                size: formatBytes(sv.pause_threshold_bytes),
              })}
        </Alert>
      )}

      <MobileProtocols />

      <a className="az-card gz-md__stat" href={hrefFor("history")}>
        <span className="az-eyebrow">{t("mobile.mobileDashboard.today")}</span>
        <span className="gz-md__big">
          {today
            ? t("mobile.mobileDashboard.done", { count: today.count })
            : "—"}
        </span>
        <span className="gz-md__muted">
          {failedToday > 0
            ? t("mobile.mobileDashboard.failedBefore", {
                count: failedToday,
                size: today ? formatBytes(today.bytes) : "",
              })
            : today
              ? formatBytes(today.bytes)
              : ""}
        </span>
      </a>

      {SECTIONS.map((def) => (
        <MobileSection key={def.id} def={def}>
          {def.id === "usenet" && (
            <a className="gz-md__servers" href={sourcesHref("usenet")}>
              <span className="az-eyebrow">
                {t("mobile.mobileDashboard.servers")}
              </span>
              <b className="gz-md__big">
                {enabled.length === 0
                  ? t("common.none")
                  : t("mobile.mobileDashboard.serversUp", {
                      up: upCount,
                      total: enabled.length,
                    })}
              </b>
              {downServers[0] && (
                <span className="gz-md__bad">
                  {downServers[0].name}:{" "}
                  {stats[downServers[0].id as string]?.down?.last_error ||
                    t("mobile.mobileDashboard.unreachable")}
                </span>
              )}
            </a>
          )}
        </MobileSection>
      ))}

      <div className="gz-row gz-md__qhead">
        <h2 className="gz-md__h2">{t("app.route.queue")}</h2>
        <a href={hrefFor("queue")}>
          {t("mobile.mobileDashboard.seeAll", { count: summary?.total ?? 0 })}
        </a>
      </div>
      <SegmentedControl
        options={tabs}
        value={tab}
        onChange={setTab}
        block
        aria-label={t("mobile.mobileDashboard.filterQueue")}
      />
      {tab !== "done" && jobs.length > 1 && (
        <p className="gz-md__hint">
          <Icon name="grip-vertical" size={13} />
          {t("mobile.mobileDashboard.dragHint")}
        </p>
      )}
      {!loaded && !error && (
        <LoadingBlock
          label={t("mobile.mobileDashboard.loadingQueue")}
          cards={0}
          rows={3}
        />
      )}
      {loaded && tab === "done" && (
        <div className="gz-md__list">
          {recent.length === 0 && (
            <p className="gz-md__muted">
              {t("mobile.mobileDashboard.nothingFinished")}
            </p>
          )}
          {recent.map((j) => {
            const b = stateBadge(j.state);
            return (
              <a
                key={j.id}
                className="az-card gz-md__job gz-md__job--link"
                href={hrefFor("job", j.id)}
              >
                <span className="gz-md__body">
                  <span className="gz-md__top">
                    <b className="gz-md__name">{j.name}</b>
                    <Badge tone={b.tone} icon={b.icon}>
                      {b.label}
                    </Badge>
                  </span>
                  <span className="gz-md__muted">{formatBytes(j.bytes)}</span>
                </span>
              </a>
            );
          })}
        </div>
      )}
      {loaded && tab !== "done" && empty && (
        <EmptyQueue onAdd={() => navigate("add")} />
      )}
      {loaded && tab !== "done" && !empty && jobs.length === 0 && (
        <p className="gz-md__muted">{t("mobile.mobileDashboard.noJobs")}</p>
      )}
      {tab !== "done" && (
        <div className="gz-md__list">
          {jobs.map((j) => {
            const b = stateBadge(j.state);
            const pct = Math.round(j.progress * 100);
            return (
              <div
                key={j.id}
                data-jobid={j.id}
                className={
                  "az-card gz-md__job" + (drag === j.id ? " is-dragging" : "")
                }
              >
                <a className="gz-md__body" href={hrefFor("job", j.id)}>
                  <span className="gz-md__top">
                    <b className="gz-md__name">{j.name}</b>
                    <span className="gz-md__badges">
                      <QueueForecastBadge forecast={j.forecast} />
                      <Badge tone={b.tone} dot={b.dot} icon={b.icon}>
                        {b.label}
                      </Badge>
                    </span>
                  </span>
                  <Meter
                    value={pct}
                    tone={
                      [
                        "verifying",
                        "repairing",
                        "extracting",
                        "finalizing",
                      ].includes(j.state)
                        ? "sky"
                        : "mint"
                    }
                    label={jobLine(j)}
                    valueLabel={`${pct}%`}
                  />
                </a>
                <span
                  className="gz-md__handle"
                  role="img"
                  aria-label={t("mobile.mobileDashboard.dragAria")}
                  title={t("mobile.mobileDashboard.dragTitle")}
                  onPointerDown={(e) => {
                    e.currentTarget.setPointerCapture(e.pointerId);
                    setDrag(j.id);
                  }}
                  onPointerUp={(e) => dropAt(j, e.clientX, e.clientY)}
                  onPointerCancel={() => setDrag(null)}
                >
                  <Icon name="grip-vertical" size={16} />
                </span>
              </div>
            );
          })}
        </div>
      )}
      {actions.nodes}
    </div>
  );
}
