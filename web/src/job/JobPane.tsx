import { useState } from "react";
import type { JobState } from "../api/types.ts";
import { Alert, Badge, Button, IconButton, Meter, Tabs } from "../ds/index.ts";
import { ForecastCard } from "../forecast/ForecastCard.tsx";
import {
  formatBytes,
  formatClock,
  formatNumber,
  formatPercent,
  formatSpeed,
  localizeRates,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { jobLimitItems } from "../queue/JobSpeedLimit.tsx";
import { ago, canPause } from "../queue/model.ts";
import { useQueueActions } from "../queue/useQueueActions.tsx";
import { navigate } from "../router.ts";
import { LoadingBlock, Panel, ProtocolChip, StatePill } from "../v2/index.ts";
import { PluginPanels } from "../plugins/PluginPanels.tsx";
import { patchJob, retryJob } from "./api.ts";
import { ArticleMapCard } from "./ArticleMapCard.tsx";
import { BytesCard } from "./BytesCard.tsx";
import { EditDialog } from "./EditDialog.tsx";
import { FilesCard } from "./FilesCard.tsx";
import { JobSourceCard } from "./JobSourceCard.tsx";
import { health, kindOf, stageIndex, stageKeys, stageLabel } from "./model.ts";
import { RetryChain } from "./RetryChain.tsx";
import {
  DetailsCard,
  PasswordCard,
  PostProcessCard,
  StageLogCard,
  TimelineCard,
} from "./SidePanels.tsx";
import { StreamCard } from "./StreamCard.tsx";
import { TorrentCard } from "./TorrentCard.tsx";
import { TorrentLiveCard } from "./TorrentLiveCard.tsx";
import { ratioOf } from "./torrentLive.ts";
import { FILES_ALL, FILES_PREVIEW, useJobData } from "./useJobData.ts";
import { useMergedJob } from "./view.ts";
import "./job.css";

type Tab = "overview" | "files" | "log" | "edit";

const FINISHED: JobState[] = ["completed", "failed", "cancelled"];
/** States a job cannot be edited in. */
const LOCKED: JobState[] = [
  "completed",
  "cancelled",
  "verifying",
  "repairing",
  "extracting",
  "finalizing",
];

function etaText(sec: number | null): string {
  if (sec == null || sec <= 0) return "—";
  if (sec < 60) return `${Math.round(sec)} ${t("job.detail.eta.s")}`;
  if (sec < 3600) return `${Math.round(sec / 60)} ${t("job.detail.eta.min")}`;
  return `${(sec / 3600).toFixed(1)} ${t("job.detail.eta.h")}`;
}

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

/**
 * One job in the right-hand pane of Downloads: the same four blocks for every protocol (summary,
 * pipeline, the protocol's own block, details), then Files, Log and Edit as tabs. The full page
 * (#/job/<id>) keeps what does not fit here.
 */
export function JobPane({ id, onClose }: { id: string; onClose: () => void }) {
  useSpeedMode();
  const [tab, setTab] = useState<Tab>("overview");
  const [filter, setFilter] = useState("");
  const [expanded, setExpanded] = useState(false);
  const [editing, setEditing] = useState(false);
  const limit = expanded || filter.trim() ? FILES_ALL : FILES_PREVIEW;
  const data = useJobData(id, limit);
  const actions = useQueueActions(data.reload, onClose);
  const { notify } = actions;
  const { detail, explain, articles, servers, files, logs, forecast } = data;
  const job = detail?.job;
  const settings = detail?.detail;
  const qj = useMergedJob(id, job, settings, files?.total);

  async function act(run: () => Promise<unknown>, ok: string, fail: string) {
    try {
      const res = await run();
      const plan = (res as { retry?: { text?: string } } | undefined)?.retry
        ?.text;
      notify({ tone: "good", title: ok, body: plan });
    } catch (e) {
      notify({ tone: "bad", title: fail, body: message(e) });
    }
    await data.reload();
  }

  if (data.error && !detail)
    return (
      <Alert tone="bad" title={t("job.data.loadFailed")}>
        {data.error}
      </Alert>
    );
  if (!job || !qj)
    return <LoadingBlock label={t("job.detail.loading")} rows={3} />;

  const state = job.state;
  const busy = actions.busy.has(job.id);
  const editable = !LOCKED.includes(state);
  const kind = kindOf(job.source_kind);
  const torrent = kind === "torrent" ? settings?.torrent : undefined;
  const live = torrent?.live;
  const stage = stageIndex(state, detail?.transitions, kind, {
    seeding: torrent?.seeding?.state === "seeding",
    atService: !!settings?.debrid && settings.debrid.status !== "ready",
  });
  const pct = Math.round(qj.progress * 100);
  const keys = stageKeys(kind);
  const downloadStage = keys.indexOf("downloading");
  const h = health(articles?.totals);
  const filesTotal = files?.total ?? qj.files_total;

  // The four numbers: Down and ETA always, the other two are the protocol's most useful facts.
  const nums: { label: string; value: string }[] = [
    {
      label: t("job.pane.down"),
      value: qj.speed > 0 ? formatSpeed(qj.speed) : "—",
    },
    { label: t("queue.queueTable.eta"), value: etaText(qj.eta_seconds) },
  ];
  if (kind === "nzb")
    nums.push(
      {
        label: t("job.detail.health"),
        value: h === null ? "—" : formatPercent(h / 100, 2),
      },
      {
        label: t("job.detail.par2"),
        value: formatNumber(articles?.recovery_blocks ?? 0),
      },
    );
  else if (kind === "torrent")
    nums.push(
      {
        label: t("job.torrentLive.up"),
        value: live ? formatSpeed(live.upload_rate) : "—",
      },
      {
        label: t("job.torrentLive.ratio"),
        value: torrent ? ratioOf(torrent) : "—",
      },
    );
  else if (kind === "http")
    nums.push(
      {
        label: t("job.pane.mirrors"),
        value: formatNumber(settings?.http?.mirrors?.length ?? 0),
      },
      {
        label: t("job.pane.retries"),
        value: formatNumber(settings?.http?.retries ?? 0),
      },
    );
  else if (kind === "debrid")
    nums.push(
      {
        label: t("job.pane.links"),
        value: formatNumber(settings?.debrid?.files.length ?? 0),
      },
      {
        label: t("job.pane.service"),
        value:
          settings?.debrid?.service_label ?? settings?.debrid?.service ?? "—",
      },
    );
  else
    nums.push(
      {
        label: t("job.pane.tabFiles"),
        value: `${formatNumber(settings?.remote?.files_done ?? 0)} / ${formatNumber(settings?.remote?.files ?? filesTotal)}`,
      },
      {
        label: t("job.pane.retry"),
        value: formatNumber(settings?.retries ?? 0),
      },
    );

  const savePatch = (edit: Parameters<typeof patchJob>[1], ok: string) =>
    act(() => patchJob(job.id, edit), ok, t("job.detail.saveFailed"));

  const tabs = [
    { id: "overview", label: t("job.pane.tabOverview") },
    { id: "files", label: t("job.pane.tabFiles") },
    { id: "log", label: t("job.pane.tabLog") },
    { id: "edit", label: t("job.pane.tabEdit") },
  ];

  return (
    <div className="gz-jp">
      <div className="gz-jp__head">
        <div className="gz-jp__id">
          <span className="gz-jp__kinds">
            <ProtocolChip kind={job.source_kind} />
            {job.category && <span className="gz-chip">{job.category}</span>}
          </span>
          <h2 className="gz-jp__name" title={job.name}>
            {job.name}
          </h2>
        </div>
        <span className="gz-jp__acts">
          {state === "paused" ? (
            <IconButton
              icon="play"
              label={t("common.resume")}
              disabled={busy}
              onClick={() => actions.resume(qj)}
            />
          ) : canPause(state) ? (
            <IconButton
              icon="pause"
              label={t("common.pause")}
              disabled={busy}
              onClick={() => actions.pause(qj)}
            />
          ) : null}
          <IconButton
            icon="external-link"
            label={t("job.pane.openFull")}
            onClick={() => navigate("job", job.id)}
          />
          <IconButton icon="x" label={t("job.pane.close")} onClick={onClose} />
        </span>
      </div>
      <div className="gz-jp__summary">
        <div className="gz-jp__row">
          <StatePill state={state} />
          <span className="gz-mono">
            {t("job.detail.bytesOf", {
              done: formatBytes(qj.bytes_done),
              total: formatBytes(qj.bytes_total),
            })}
          </span>
        </div>
        <Meter size="lg" tone="mint" value={pct} aria-label={`${pct}%`} />
        <div className="gz-jp__nums">
          {nums.map((n) => (
            <div key={n.label}>
              <span>{n.label}</span>
              <b className="gz-mono">{n.value}</b>
            </div>
          ))}
        </div>
      </div>
      <Tabs items={tabs} value={tab} onChange={(v) => setTab(v as Tab)} />
      {tab === "overview" && (
        <>
          {explain && explain.limit !== "finished" && (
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
          <Panel title={t("job.pane.pipeline")}>
            <div className="gz-job-m__chips">
              {keys.map((key, i) => {
                const label = stageLabel(key);
                const tone =
                  i < stage ? "good" : i === stage ? "info" : "outline";
                return (
                  <Badge
                    key={key}
                    tone={tone}
                    icon={i < stage ? "check" : undefined}
                    dot={i === stage && state === "downloading"}
                  >
                    {i === downloadStage && i === stage
                      ? t("job.detail.downloadPct", { pct })
                      : i === stage &&
                          i > downloadStage &&
                          qj.stage_progress > 0
                        ? `${label} ${Math.round(qj.stage_progress * 100)}%`
                        : label}
                  </Badge>
                );
              })}
            </div>
          </Panel>
          {kind === "nzb" && (
            <>
              <ArticleMapCard
                map={articles}
                jobId={job.id}
                canCheck={state !== "submitted" && state !== "fetching_nzb"}
              />
              <BytesCard data={servers} />
            </>
          )}
          {torrent && <TorrentLiveCard torrent={torrent} />}
          <JobSourceCard kind={kind} settings={settings} />
          <RetryChain
            retryOf={settings?.retry_of}
            retriedAs={settings?.retried_as}
          />
          <Panel title={t("job.pane.details")}>
            <div className="gz-jp__kv">
              <div className="gz-kv">
                <span>{t("job.detail.addedLabel")}</span>
                <span>
                  {settings?.source.client
                    ? `${settings.source.client} · `
                    : ""}
                  {ago(job.created_at)} · {formatClock(job.created_at)}
                </span>
              </div>
              <div className="gz-kv">
                <span>{t("job.sidePanels.output")}</span>
                <span className="gz-mono gz-job-m__wrap">
                  {settings?.output_path || "—"}
                </span>
              </div>
            </div>
          </Panel>
          <PluginPanels slot="job-detail" context={{ job: job.id }} />
        </>
      )}
      {tab === "files" && (
        <>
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
              usenet={kind === "nzb"}
            />
          )}
        </>
      )}
      {tab === "log" && (
        <>
          <ForecastCard record={forecast} name={job.name} />
          <TimelineCard transitions={detail?.transitions ?? []} />
          <StageLogCard logs={logs} />
        </>
      )}
      {tab === "edit" && (
        <>
          <div className="gz-jp__editacts">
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
            {editable && state !== "failed" && (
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
            {!FINISHED.includes(state) && qj.position > 0 && (
              <Button
                variant="secondary"
                size="sm"
                icon="chevrons-up"
                disabled={busy}
                onClick={() => actions.moveTo(qj, 0)}
              >
                {t("queue.queueTable.moveTop")}
              </Button>
            )}
          </div>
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
        </>
      )}
      {actions.nodes}
      {editing && (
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
      )}
    </div>
  );
}
