import { t } from "../i18n/index.ts";
import { useEffect, useMemo, useState } from "react";
import type { JobState, QueueJob } from "../api/types.ts";
import {
  Alert,
  Badge,
  Breadcrumbs,
  Button,
  DropdownMenu,
  IconButton,
  Meter,
  StatCard,
  Stepper,
  type MenuItem,
} from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import {
  formatBytes,
  formatClock,
  formatFixed,
  formatNumber,
  formatPercent,
  formatSpeed,
  localizeRates,
  useSpeedMode,
} from "../format.ts";
import { PRIORITIES } from "../queue/actions.ts";
import { jobLimitItems } from "../queue/JobSpeedLimit.tsx";
import {
  ago,
  canPause,
  PRIORITY_LABEL,
  stateBadge,
  STATE_LABEL,
} from "../queue/model.ts";
import { useQueueActions } from "../queue/useQueueActions.tsx";
import { hrefFor } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { LoadingBlock } from "../states/States.tsx";
import { patchJob, retryJob } from "./api.ts";
import { ArticleMapCard } from "./ArticleMapCard.tsx";
import { BytesCard } from "./BytesCard.tsx";
import { EditDialog } from "./EditDialog.tsx";
import { ForecastCard } from "../forecast/ForecastCard.tsx";
import { FilesCard } from "./FilesCard.tsx";
import { TorrentCard } from "./TorrentCard.tsx";
import { JobSourceCard } from "./JobSourceCard.tsx";
import { RetryChain } from "./RetryChain.tsx";
import { TorrentLiveCard } from "./TorrentLiveCard.tsx";
import { liveRows } from "./torrentLive.ts";
import { StreamCard } from "./StreamCard.tsx";
import {
  health,
  kindOf,
  SERVER_TONES,
  stageIndex,
  stageKeys,
  stageLabel,
  totalTrend,
} from "./model.ts";
import {
  DetailsCard,
  PasswordCard,
  PostProcessCard,
  StageLogCard,
  TimelineCard,
} from "./SidePanels.tsx";
import { FILES_ALL, FILES_PREVIEW, useJobData } from "./useJobData.ts";
import { PluginPanels } from "../plugins/PluginPanels.tsx";
import { ProtocolBadge } from "../ui/ProtocolBadge.tsx";
import "./job.css";

const NARROW = "(max-width: 600px)";

/** True on phone widths, where the design shows the compact job screen. */
function useNarrow(): boolean {
  const [narrow, setNarrow] = useState(
    () => window.matchMedia?.(NARROW).matches ?? false,
  );
  useEffect(() => {
    const mq = window.matchMedia?.(NARROW);
    if (!mq) return;
    const on = () => setNarrow(mq.matches);
    mq.addEventListener("change", on);
    return () => mq.removeEventListener("change", on);
  }, []);
  return narrow;
}

const FINISHED: JobState[] = ["completed", "failed", "cancelled"];
/** States a job cannot be edited or removed in. */
const LOCKED: JobState[] = [
  "completed",
  "cancelled",
  "verifying",
  "repairing",
  "extracting",
  "finalizing",
];

function split(text: string): [string, string] {
  const i = text.lastIndexOf(" ");
  return [text.slice(0, i), text.slice(i + 1)];
}

function etaParts(sec: number | null): [string, string] {
  if (sec == null || sec <= 0) return ["—", ""];
  if (sec < 60) return [String(Math.round(sec)), t("job.detail.eta.s")];
  if (sec < 3600)
    return [String(Math.round(sec / 60)), t("job.detail.eta.min")];
  return [formatFixed(sec / 3600, 1), t("job.detail.eta.h")];
}

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

/** One job: stages, why it runs at its speed, article map, files, settings and logs. */
export function JobDetail({ id }: { id: string }) {
  useSpeedMode();
  const live = useLive();
  const narrow = useNarrow();
  const [filter, setFilter] = useState("");
  const [expanded, setExpanded] = useState(false);
  const [editing, setEditing] = useState(false);
  const limit = expanded || filter.trim() ? FILES_ALL : FILES_PREVIEW;
  const data = useJobData(id, limit);
  const actions = useQueueActions(data.reload, () => {
    window.location.hash = hrefFor("queue");
  });
  const { notify } = actions;

  const { detail, explain, articles, servers, files, logs, forecast } = data;
  const job = detail?.job;
  const settings = detail?.detail;

  // The stream's numbers for a running job are fresher than the last fetch.
  const prog = live.stream.progress[id];
  const qj: QueueJob | null = useMemo(() => {
    if (!job) return null;
    const base: QueueJob = settings?.progress ?? {
      ...job,
      position: 0,
      bytes_done: 0,
      bytes_total: job.bytes,
      progress: 0,
      speed: 0,
      eta_seconds: null,
      stage: "",
      stage_progress: 0,
      files_total: files?.total ?? 0,
      files_done: 0,
      needs_space_bytes: 0,
    };
    const merged: QueueJob = { ...base, ...job };
    if (prog && job.state === "downloading" && Date.now() - prog.at < 5000) {
      merged.bytes_done = prog.bytesDone;
      merged.bytes_total = prog.bytesTotal || merged.bytes_total;
      merged.speed = prog.speed;
      merged.eta_seconds = prog.speed > 0 ? prog.etaSeconds : null;
      merged.files_done = prog.filesDone;
      merged.files_total = prog.filesTotal || merged.files_total;
    }
    // Verify, repair and extract report how far they are on the stream.
    if (prog?.stage && prog.stage === merged.stage)
      merged.stage_progress = prog.stageProgress;
    if (merged.bytes_total > 0)
      merged.progress = Math.min(merged.bytes_done / merged.bytes_total, 1);
    return merged;
  }, [job, settings, prog, files?.total]);

  async function act(
    run: () => Promise<unknown>,
    ok: string,
    fail: string,
  ): Promise<void> {
    try {
      const res = await run();
      // A download retry says what it will do: articles kept and fetched, or a full download.
      const plan = (res as { retry?: { text?: string } } | undefined)?.retry
        ?.text;
      notify({ tone: "good", title: ok, body: plan });
    } catch (e) {
      notify({ tone: "bad", title: fail, body: message(e) });
    }
    await data.reload();
  }

  if (!id)
    return (
      <>
        <PageHead
          eyebrow={t("queue.queue.title")}
          title={t("job.detail.title")}
        />
        <Alert tone="info">
          {t("job.detail.pickBefore")}{" "}
          <a href={hrefFor("queue")}>{t("job.detail.pickQueue")}</a>{" "}
          {t("job.detail.pickAfter")}
        </Alert>
      </>
    );
  if (data.error && !detail)
    return (
      <Alert tone="bad" title={t("job.data.loadFailed")}>
        {data.error}
        {" · "}
        <a href={hrefFor("queue")}>{t("job.detail.backToQueue")}</a>
      </Alert>
    );
  if (!job || !qj)
    return <LoadingBlock label={t("job.detail.loading")} cards={0} rows={3} />;

  const state = job.state;
  const badge = stateBadge(state);
  const busy = actions.busy.has(job.id);
  const editable = !LOCKED.includes(state);
  const finished = FINISHED.includes(state);
  const removable = editable && state !== "failed";
  const kind = kindOf(job.source_kind);
  const usenet = kind === "nzb";
  const torrent = kind === "torrent" ? settings?.torrent : undefined;
  const stage = stageIndex(state, detail?.transitions, kind, {
    seeding: torrent?.seeding?.state === "seeding",
    atService: !!settings?.debrid && settings.debrid.status !== "ready",
  });
  const pct = Math.round(qj.progress * 100);
  const filesTotal = files?.total ?? qj.files_total;
  const source = settings?.source;
  const by =
    source?.kind === "url" && source.client
      ? ` ${t("job.detail.by", { client: source.client })}`
      : "";
  const [speedValue, speedUnit] = split(formatSpeed(qj.speed));
  const [etaValue, etaUnit] = etaParts(qj.eta_seconds);
  const share = explain?.share_of_bandwidth;
  const h = health(articles?.totals);
  const lost = articles
    ? articles.totals.missing + articles.totals.missing_recoverable
    : 0;

  const keys = stageKeys(kind);
  const stageLabels = keys.map(stageLabel);
  const steps = keys.map((key, i) => {
    const label = stageLabels[i]!;
    let description: string | undefined;
    if (key === "queued") description = formatClock(job.created_at);
    if (key === "service" && settings?.debrid)
      description =
        stage > i ? "100%" : `${Math.round(settings.debrid.percent)}%`;
    if (key === "fetched")
      description = filesTotal
        ? t("job.detail.files", { count: filesTotal })
        : undefined;
    if (
      key === "downloading" &&
      state !== "submitted" &&
      state !== "fetching_nzb"
    )
      description =
        state === "paused"
          ? t("job.detail.pausedPct", { pct })
          : stage > i
            ? "100%"
            : `${pct}%`;
    // The running verify, repair, check or extract shows how far it is.
    if (
      i === stage &&
      (key === "verify" ||
        key === "repair" ||
        key === "check" ||
        key === "extract") &&
      qj.stage_progress > 0
    )
      description = `${Math.round(qj.stage_progress * 100)}%`;
    return { label, description };
  });
  const downloadStage = keys.indexOf("downloading");

  const moveTop = () => actions.moveTo(qj, 0);
  const pauseOrResume =
    state === "paused" ? (
      <Button
        variant="secondary"
        size="sm"
        icon="play"
        disabled={busy}
        onClick={() => actions.resume(qj)}
      >
        {t("common.resume")}
      </Button>
    ) : canPause(state) ? (
      <Button
        variant="secondary"
        size="sm"
        icon="pause"
        disabled={busy}
        onClick={() => actions.pause(qj)}
      >
        {t("common.pause")}
      </Button>
    ) : null;
  const inQueue =
    !finished &&
    state !== "verifying" &&
    state !== "repairing" &&
    state !== "extracting" &&
    state !== "finalizing";

  const header = (
    <>
      {pauseOrResume}
      {inQueue && (
        <Button
          variant="secondary"
          size="sm"
          icon="chevrons-up"
          disabled={busy || qj.position === 0}
          onClick={moveTop}
        >
          {t("queue.queueTable.moveTop")}
        </Button>
      )}
      {state === "failed" && (
        <>
          <Button
            variant="secondary"
            size="sm"
            icon="rotate-cw"
            disabled={busy}
            onClick={() =>
              void act(
                () => retryJob(job.id, "download"),
                t("job.detail.retryQueued"),
                t("job.detail.retryFailed"),
              )
            }
          >
            {t("job.detail.retryDownload")}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            icon="wrench"
            disabled={busy}
            onClick={() =>
              void act(
                () => retryJob(job.id, "postprocess"),
                t("job.detail.retryPostQueued"),
                t("job.detail.retryPostFailed"),
              )
            }
          >
            {t("job.detail.retryPost")}
          </Button>
        </>
      )}
      {editable && (
        <Button
          variant="secondary"
          size="sm"
          icon="sliders-horizontal"
          onClick={() => setEditing(true)}
        >
          {t("common.edit")}
        </Button>
      )}
      {removable && (
        <Button
          variant="danger"
          size="sm"
          icon="trash-2"
          disabled={busy}
          onClick={() => actions.askRemove([qj])}
        >
          {t("common.remove")}
        </Button>
      )}
    </>
  );

  const savePatch = (edit: Parameters<typeof patchJob>[1], ok: string) =>
    act(() => patchJob(job.id, edit), ok, t("job.detail.saveFailed"));

  const dialog = editing && (
    <EditDialog
      job={job}
      outputDir={settings?.output_dir ?? ""}
      pausedUntil={settings?.paused_until}
      canPause={canPause(state) || state === "paused"}
      onClose={() => setEditing(false)}
      onSaved={async (m) => {
        notify({ tone: "good", title: m });
        await data.reload();
      }}
    />
  );

  if (narrow) {
    const priorityItems: MenuItem[] = PRIORITIES.map((p) => ({
      label: p.label,
      icon: p.value === job.priority ? "check" : undefined,
      onSelect: () => actions.priority(qj, p.value),
    }));
    const limitItems: MenuItem[] = jobLimitItems(job.speed_limit, {
      set: (bytes) => actions.speedLimit(qj, bytes),
      custom: () => actions.askSpeedLimit(qj),
    });
    const moreItems: MenuItem[] = [
      ...(editable
        ? [
            {
              label: t("job.edit.title"),
              icon: "sliders-horizontal",
              onSelect: () => setEditing(true),
            },
          ]
        : []),
      ...(state === "failed"
        ? [
            {
              label: t("job.detail.retryDownload"),
              icon: "rotate-cw",
              onSelect: () =>
                void act(
                  () => retryJob(job.id, "download"),
                  t("job.detail.retryQueued"),
                  t("job.detail.retryFailed"),
                ),
            },
            {
              label: t("job.detail.retryPost"),
              icon: "wrench",
              onSelect: () =>
                void act(
                  () => retryJob(job.id, "postprocess"),
                  t("job.detail.retryPostQueued"),
                  t("job.detail.retryPostFailed"),
                ),
            },
          ]
        : []),
    ];
    return (
      <div className="gz-job-m">
        <div className="gz-row">
          <a className="gz-job-m__back" href={hrefFor("queue")}>
            <i className="icon-arrow-left az-icon" aria-hidden="true" />
            {t("queue.queue.title")}
          </a>
          {moreItems.length > 0 && (
            <DropdownMenu
              align="end"
              trigger={
                <IconButton
                  icon="ellipsis"
                  label={t("job.detail.moreActions")}
                />
              }
              items={moreItems}
            />
          )}
        </div>
        <div className="gz-job-m__head">
          {job.category && (
            <span className="gz-chip gz-job-m__chip">{job.category}</span>
          )}
          <h1 className="gz-job-m__title">{job.name}</h1>
          <span className="gz-job-m__sub">
            <ProtocolBadge kind={job.source_kind} />{" "}
            {source?.client || t("job.detail.upload")} ·{" "}
            {t("queue.queueTable.priorityNote", {
              level: (PRIORITY_LABEL[job.priority] ?? "").toLowerCase(),
            })}{" "}
            · {t("job.detail.files", { count: filesTotal })}
          </span>
        </div>
        {explain && explain.limit !== "finished" && (
          <Alert
            tone={state === "waiting_for_space" ? "warn" : "info"}
            icon="gauge"
            title={localizeRates(explain.title)}
          >
            {localizeRates(explain.summary)}
          </Alert>
        )}
        <section className="az-card gz-job-m__card">
          <div className="gz-row">
            <span className="gz-job-m__pct">{pct}%</span>
            <Badge tone={badge.tone} dot={badge.dot} icon={badge.icon}>
              {badge.label}
            </Badge>
          </div>
          <Meter
            size="lg"
            tone="mint"
            value={pct}
            label={t("job.detail.bytesOf", {
              done: formatBytes(qj.bytes_done),
              total: formatBytes(qj.bytes_total),
            })}
            valueLabel={qj.speed > 0 ? formatSpeed(qj.speed) : undefined}
          />
          <div className="gz-job-m__facts">
            <div>
              <span className="az-eyebrow">{t("queue.queueTable.eta")}</span>
              <div className="gz-mono">
                {etaValue === "—" ? "—" : `${etaValue} ${etaUnit}`}
              </div>
            </div>
            {usenet && (
              <>
                <div>
                  <span className="az-eyebrow">{t("job.detail.health")}</span>
                  <div className="gz-mono">
                    {h === null ? "—" : formatPercent(h / 100, 2)}
                  </div>
                </div>
                <div>
                  <span className="az-eyebrow">{t("job.detail.par2")}</span>
                  <div className="gz-mono">
                    {formatNumber(articles?.recovery_blocks ?? 0)}
                  </div>
                </div>
              </>
            )}
          </div>
        </section>
        <section className="az-card gz-job-m__stages">
          <span className="az-eyebrow">{t("job.detail.stages")}</span>
          <div className="gz-job-m__chips">
            {stageLabels.slice(0, usenet ? 6 : undefined).map((label, i) => {
              const tone =
                i < stage ? "good" : i === stage ? "info" : "outline";
              return (
                <Badge
                  key={label}
                  tone={tone}
                  icon={i < stage ? "check" : undefined}
                  dot={i === stage && state === "downloading"}
                >
                  {i === downloadStage && i === stage
                    ? t("job.detail.downloadPct", { pct })
                    : i === stage && i > downloadStage && qj.stage_progress > 0
                      ? `${label} ${Math.round(qj.stage_progress * 100)}%`
                      : label}
                </Badge>
              );
            })}
          </div>
        </section>
        <div className="gz-job-m__actions">
          {pauseOrResume &&
            (state === "paused" ? (
              <Button
                variant="secondary"
                icon="play"
                disabled={busy}
                onClick={() => actions.resume(qj)}
              >
                {t("common.resume")}
              </Button>
            ) : (
              <Button
                variant="secondary"
                icon="pause"
                disabled={busy}
                onClick={() => actions.pause(qj)}
              >
                {t("common.pause")}
              </Button>
            ))}
          {inQueue && (
            <Button
              variant="secondary"
              icon="chevrons-up"
              disabled={busy || qj.position === 0}
              onClick={moveTop}
            >
              {t("queue.queueTable.moveTop")}
            </Button>
          )}
          {editable && (
            <DropdownMenu
              trigger={
                <Button variant="secondary" icon="arrow-up-down" block>
                  {t("queue.queueTable.priority")}
                </Button>
              }
              items={priorityItems}
            />
          )}
          {editable && (
            <DropdownMenu
              trigger={
                <Button variant="secondary" icon="gauge" block>
                  {t("queue.jobLimit.heading")}
                </Button>
              }
              items={limitItems}
            />
          )}
          {removable && (
            <Button
              variant="danger"
              icon="trash-2"
              disabled={busy}
              onClick={() => actions.askRemove([qj])}
            >
              {t("common.remove")}
            </Button>
          )}
        </div>
        {torrent && (
          <section className="az-card gz-job-m__kv">
            {torrent.live ? (
              liveRows(torrent, torrent.live).map((r) => (
                <div key={r.label} className="gz-kv">
                  <span>{r.label}</span>
                  <span className="gz-mono">{r.value}</span>
                </div>
              ))
            ) : (
              <span className="gz-job-m__sub">{t("job.torrentLive.idle")}</span>
            )}
          </section>
        )}
        <JobSourceCard kind={kind} settings={settings} />
        <RetryChain
          retryOf={settings?.retry_of}
          retriedAs={settings?.retried_as}
        />
        {usenet && (
          <section className="az-card gz-job-m__stages">
            <span className="az-eyebrow">{t("job.detail.servers")}</span>
            {servers && servers.servers.length > 0 ? (
              <Meter
                label={t("job.detail.bytesByServer")}
                valueLabel={
                  servers.servers
                    .map((s) => Math.round(s.share * 100))
                    .join(" · ") + "%"
                }
                segments={servers.servers.map((s, i) => ({
                  value: s.share * 100,
                  tone: SERVER_TONES[i % SERVER_TONES.length],
                }))}
              />
            ) : (
              <span className="gz-job-m__sub">{t("job.detail.noServer")}</span>
            )}
          </section>
        )}
        <section className="az-card gz-job-m__kv">
          <div className="gz-kv">
            <span>{t("job.sidePanels.jobId")}</span>
            <span className="gz-mono">{job.id}</span>
          </div>
          <div className="gz-kv">
            <span>{t("job.sidePanels.output")}</span>
            <span className="gz-mono gz-job-m__wrap">
              {settings?.output_path || "—"}
            </span>
          </div>
          <div className="gz-kv">
            <span>{t("job.detail.password")}</span>
            <span className="gz-mono">
              {settings?.has_password ? "••••••••" : "—"}
            </span>
          </div>
          <div className="gz-kv">
            <span>{t("job.detail.addedLabel")}</span>
            <span>{ago(job.created_at)}</span>
          </div>
        </section>
        {actions.nodes}
        {dialog}
      </div>
    );
  }

  return (
    <>
      <Breadcrumbs
        items={[
          { label: t("queue.queue.title"), href: hrefFor("queue") },
          job.name,
        ]}
      />
      <PageHead
        eyebrow={`${t("job.detail.title")}${job.category ? ` · ${job.category}` : ""}`}
        title={job.name}
        sub={
          <>
            <ProtocolBadge kind={job.source_kind} />{" "}
            <span className="gz-mono">{job.id}</span> ·{" "}
            {t("job.detail.added", { ago: ago(job.created_at) })}
            {by} · {t("job.detail.files", { count: filesTotal })} ·{" "}
            {formatBytes(job.bytes)}
          </>
        }
        actions={header}
      />
      <section className="az-card gz-panel" aria-label={t("job.detail.stages")}>
        <Stepper steps={steps} current={Math.min(stage, stageLabels.length)} />
      </section>
      {explain && (
        <Alert
          tone={
            state === "failed"
              ? "bad"
              : state === "waiting_for_space"
                ? "warn"
                : "info"
          }
          icon="gauge"
          title={localizeRates(explain.title)}
        >
          {localizeRates(explain.summary)}
        </Alert>
      )}
      <div className="gz-job-cols">
        <div className="gz-job-main">
          <div className="gz-job-stats">
            <StatCard
              label={t("queue.queueTable.progress")}
              value={String(pct)}
              unit="%"
              icon="download"
              sub={t("job.detail.bytesOf", {
                done: formatBytes(qj.bytes_done),
                total: formatBytes(qj.bytes_total),
              })}
            />
            <StatCard
              label={t("queue.queueTable.speed")}
              value={speedValue}
              unit={speedUnit}
              icon="arrow-down"
              sub={
                share != null
                  ? t("job.detail.shareOfBandwidth", {
                      pct: Math.round(share * 100),
                    })
                  : STATE_LABEL[state]
              }
              trend={
                usenet && servers ? totalTrend(servers.servers) : undefined
              }
            />
            <StatCard
              label={t("queue.queueTable.eta")}
              value={etaValue}
              unit={etaUnit}
              icon="hourglass"
              sub={
                qj.eta_seconds
                  ? t("job.detail.doneAbout", {
                      time: formatClock(
                        new Date(Date.now() + qj.eta_seconds * 1000),
                      ),
                    })
                  : state === "downloading"
                    ? t("job.detail.waitingForSpeed")
                    : STATE_LABEL[state]
              }
            />
            {usenet && (
              <StatCard
                label={t("job.detail.articleHealth")}
                value={h === null ? "—" : formatFixed(h, 2)}
                unit={h === null ? "" : "%"}
                icon="shield-check"
                sub={
                  articles
                    ? t("job.detail.missingAndBlocks", {
                        lost,
                        blocks: articles.recovery_blocks,
                      })
                    : t("job.detail.checking")
                }
              />
            )}
            {torrent && (
              <StatCard
                label={t("job.torrentLive.peers")}
                value={torrent.live ? formatNumber(torrent.live.peers) : "—"}
                icon="users"
                sub={
                  torrent.live
                    ? t("job.torrentLive.seedsCount", {
                        seeds: formatNumber(torrent.live.seeds),
                      })
                    : STATE_LABEL[state]
                }
              />
            )}
          </div>
          {usenet && (
            <ArticleMapCard
              map={articles}
              jobId={job.id}
              canCheck={state !== "submitted" && state !== "fetching_nzb"}
            />
          )}
          {usenet && <BytesCard data={servers} />}
          {torrent && <TorrentLiveCard torrent={torrent} />}
          <JobSourceCard kind={kind} settings={settings} />
          <RetryChain
            retryOf={settings?.retry_of}
            retriedAs={settings?.retried_as}
          />
          <StreamCard jobId={job.id} state={state} notify={notify} />
          {torrent ? (
            <TorrentCard
              jobId={job.id}
              state={state}
              torrent={torrent}
              speedLimit={job.speed_limit ?? 0}
              notify={notify}
              onChanged={data.reload}
            />
          ) : (
            <FilesCard
              files={files}
              expanded={expanded}
              onExpand={() => setExpanded(true)}
              filter={filter}
              onFilter={setFilter}
              usenet={usenet}
            />
          )}
        </div>
        <div className="gz-job-side">
          <DetailsCard
            id={job.id}
            category={job.category}
            priority={job.priority}
            settings={settings}
            kind={kind}
            speedLimit={job.speed_limit ?? 0}
            limitItems={
              editable
                ? jobLimitItems(job.speed_limit, {
                    set: (bytes) => actions.speedLimit(qj, bytes),
                    custom: () => actions.askSpeedLimit(qj),
                  })
                : undefined
            }
          />
          <PasswordCard
            jobId={job.id}
            hasPassword={settings?.has_password ?? false}
            editable={editable}
            onSave={async (password) => {
              await patchJob(job.id, { password });
              notify({ tone: "good", title: t("job.detail.passwordSaved") });
              await data.reload();
            }}
          />
          <PostProcessCard
            level={settings?.post_process ?? 3}
            editable={editable && !!settings}
            onChange={(level) =>
              void savePatch(
                { post_process: level },
                t("job.detail.postUpdated"),
              )
            }
            directUnpack={settings?.direct_unpack}
            onDirectUnpack={(on) =>
              void savePatch(
                { direct_unpack: on },
                t("job.detail.directUpdated"),
              )
            }
            notify={settings?.notify_on_completion}
            canNotify={!!settings}
            onNotify={(on) =>
              void savePatch(
                { notify_on_completion: on },
                on ? t("job.detail.notifyOn") : t("job.detail.notifyOff"),
              )
            }
            client={settings?.source.client}
            kind={kind}
          />
          <ForecastCard record={forecast} name={job.name} />
          <TimelineCard transitions={detail?.transitions ?? []} />
          <StageLogCard logs={logs} />
          <PluginPanels slot="job-detail" context={{ job: job.id }} />
        </div>
      </div>
      {actions.nodes}
      {dialog}
    </>
  );
}
