import { useEffect, useState, type ReactNode } from "react";
import { ApiError } from "../api/client.ts";
import type { HistoryJob, JobDetail, JobLogs, Protocol } from "../api/types.ts";
import {
  Alert,
  Button,
  Callout,
  Drawer,
  Meter,
  PropertyList,
} from "../ds/index.ts";
import {
  formatBytes,
  formatDate,
  formatFixed,
  formatMoney,
  locale,
} from "../format.ts";
import { joinText } from "../format.ts";
import { t } from "../i18n/index.ts";
import { PluginPanels } from "../plugins/PluginPanels.tsx";
import { ProtocolBadge } from "../ui/ProtocolBadge.tsx";
import { fetchJobDetail, fetchJobLogs, reprocessJob } from "./actions.ts";
import {
  downloadedText,
  failureTitle,
  finishedText,
  outcomeBadge,
  reasonText,
  rerunRefusal,
  retryHint,
  stageLabel,
  tookText,
} from "./model.ts";
import { kindRows } from "./kindRows.tsx";
import { retryRows } from "../job/RetryChain.tsx";
import { routeRows } from "../job/sourceText.ts";

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

const clock = (iso: string) =>
  finishedText(iso).replace(/^.* (\d\d:\d\d)$/, "$1");

interface Props {
  job: HistoryJob;
  onClose: () => void;
  /** Queues the failed job again (the page reports the result). */
  onRetry: (job: HistoryJob) => void;
  /** Opens the confirmation for marking the failed job completed by hand. */
  onMarkCompleted: (job: HistoryJob) => void;
  /** Opens the confirmation for removing the job from history. */
  onRemove: (job: HistoryJob, deleteFiles: boolean) => void;
  /** Reload the list after post-processing was started again. */
  onChanged: () => void;
}

/** How a job ended: the failure with its per-server numbers, the figures and the stage logs. */
export function Details({
  job,
  onClose,
  onRetry,
  onMarkCompleted,
  onRemove,
  onChanged,
}: Props) {
  const [detail, setDetail] = useState<JobDetail | null>(null);
  const [logs, setLogs] = useState<JobLogs | null>(null);
  const [err, setErr] = useState("");
  const [retry, setRetry] = useState<{
    kind: "ok" | "refused" | "error";
    text: string;
  } | null>(null);
  const [busy, setBusy] = useState(false);
  const f = job.failure;
  const kind: Protocol = job.source_kind ?? "nzb";
  const badge = outcomeBadge(job.outcome);

  useEffect(() => {
    let live = true;
    setDetail(null);
    setLogs(null);
    setErr("");
    setRetry(null);
    Promise.all([fetchJobDetail(job.id), fetchJobLogs(job.id)]).then(
      ([d, l]) => {
        if (!live) return;
        setDetail(d);
        setLogs(l);
      },
      (e: unknown) => live && setErr(message(e)),
    );
    return () => {
      live = false;
    };
  }, [job.id]);

  async function rerun() {
    setBusy(true);
    setRetry(null);
    try {
      await reprocessJob(job.id);
      setRetry({
        kind: "ok",
        text: t("history.details.rerunStarted"),
      });
      onChanged();
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        setRetry({ kind: "refused", text: e.detail || e.message });
      } else {
        setRetry({ kind: "error", text: message(e) });
      }
    } finally {
      setBusy(false);
    }
  }

  const attempts = f
    ? (logs?.stages ?? []).filter((s) => s.stage === f.stage)
    : [];
  const stage = f
    ? attempts.length > 0
      ? t("history.details.stageAttempt", {
          stage: stageLabel(f.stage, kind),
          attempt: Math.max(...attempts.map((a) => a.attempt)),
          total: attempts.length,
        })
      : stageLabel(f.stage, kind)
    : "";
  const took = [
    job.download_seconds > 0 &&
      t("history.details.tookDownload", {
        time: tookText(job.download_seconds),
      }),
    job.postprocess_seconds > 0 &&
      t("history.details.tookPostprocess", {
        time: tookText(job.postprocess_seconds),
      }),
  ]
    .filter(Boolean)
    .join(" · ");
  const props: { label: string; value: ReactNode; mono?: boolean }[] = [
    { label: t("history.details.jobId"), value: job.id, mono: true },
    ...(f ? [{ label: t("history.details.stage"), value: stage }] : []),
    ...(job.downloaded_bytes > 0 && job.bytes > 0
      ? [
          {
            label: t("history.details.downloaded"),
            value: downloadedText(job.downloaded_bytes, job.bytes),
          },
        ]
      : []),
    ...(f && job.kept
      ? [
          {
            label: t("history.details.keptFiles"),
            mono: true,
            value: (
              <>
                {job.kept.dir}
                <br />
                <small>
                  {t(
                    job.kept.truncated
                      ? "history.details.keptCountMore"
                      : "history.details.keptCount",
                    {
                      count: job.kept.files,
                      size: formatBytes(job.kept.bytes),
                    },
                  )}
                </small>
              </>
            ),
          },
        ]
      : []),
    {
      label: t("history.details.size"),
      value: job.bytes > 0 ? formatBytes(job.bytes) : "—",
    },
    ...(took ? [{ label: t("history.details.took"), value: took }] : []),
    ...(job.cost != null
      ? [
          {
            label: t("history.details.cost"),
            value: formatMoney(job.cost, job.currency),
          },
        ]
      : []),
    { label: t("history.details.added"), value: formatDate(job.created_at) },
    { label: t("history.details.finished"), value: formatDate(job.updated_at) },
    ...kindRows(kind, detail?.detail),
    ...routeRows(detail?.detail?.route ?? job.route),
    ...retryRows(
      detail?.detail?.retry_of ?? job.retry_of,
      detail?.detail?.retried_as ?? job.retried_as,
    ),
    ...(job.archived
      ? [
          {
            label: t("history.details.archive"),
            value: t("history.details.inArchive"),
          },
        ]
      : []),
    ...(job.output_path
      ? [
          {
            label: t("history.details.output"),
            value: job.output_path,
            mono: true,
          },
        ]
      : []),
    ...(job.reported_to
      ? [
          {
            label: t("history.details.addedBy"),
            value:
              job.state === "cancelled"
                ? job.reported_to
                : t("history.details.addedByStatus", {
                    app: job.reported_to,
                    status:
                      job.state === "failed"
                        ? t("history.model.outcome.failed")
                        : t("history.model.outcome.completed"),
                  }),
          },
        ]
      : []),
  ];

  const description = f
    ? t("history.details.failedAt", {
        stage: stageLabel(f.stage, kind).toLocaleLowerCase(locale()),
        time: clock(job.updated_at),
      })
    : t("history.details.outcomeAt", {
        outcome: badge.label,
        time: finishedText(job.updated_at),
      });
  const transitions = detail?.transitions ?? [];

  const footer = f ? (
    <>
      <Button
        variant="ghost"
        size="sm"
        icon="trash-2"
        onClick={() => onRemove(job, true)}
      >
        {t("history.details.deleteFiles")}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        icon="circle-check"
        onClick={() => onMarkCompleted(job)}
      >
        {t("history.details.markCompleted")}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        icon="wrench"
        disabled={busy}
        onClick={() => void rerun()}
      >
        {t("history.details.retryPostprocess")}
      </Button>
      <Button size="sm" icon="rotate-ccw" onClick={() => onRetry(job)}>
        {t("history.details.retryDownload")}
      </Button>
    </>
  ) : (
    <>
      <Button
        variant="ghost"
        size="sm"
        icon="trash-2"
        onClick={() => onRemove(job, true)}
      >
        {t("history.details.deleteFiles")}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        onClick={() => onRemove(job, false)}
      >
        {t("history.details.removeFromHistory")}
      </Button>
    </>
  );

  return (
    <Drawer
      inline
      title={job.name}
      description={
        <>
          <ProtocolBadge kind={job.source_kind} /> {description}
        </>
      }
      width="100%"
      onClose={onClose}
      footer={footer}
    >
      {f && (
        <Alert tone="bad" title={failureTitle(f.code, kind)}>
          {f.detail && (
            <p className="gz-failure-reason" data-reason={f.detail.code}>
              {reasonText(f.detail)} <code>{f.detail.code}</code>
            </p>
          )}
          {joinText(
            f.reason || t("history.details.noExplanation"),
            kind === "nzb" &&
              f.short_blocks > 0 &&
              t("history.details.shortBlocks", { count: f.short_blocks }),
          )}
        </Alert>
      )}
      {job.not_imported && (
        <Alert tone="warn" title={t("history.details.notImportedTitle")}>
          {t("history.details.notImportedBody", { path: job.output_path })}
        </Alert>
      )}
      {job.marked_completed && (
        <Alert tone="info" title={t("history.details.markedTitle")}>
          {t("history.details.markedBody")}
        </Alert>
      )}
      {!f && !job.marked_completed && job.explanation && (
        <Alert tone={job.state === "completed" ? "good" : "info"}>
          {job.explanation}
        </Alert>
      )}
      {retry?.kind === "ok" && <Alert tone="good" title={retry.text} />}
      {retry?.kind === "refused" && (
        <Alert tone="warn" title={t("history.details.cannotRerun")}>
          {rerunRefusal(kind, retry.text)}
        </Alert>
      )}
      {retry?.kind === "error" && <Alert tone="bad" title={retry.text} />}

      <PropertyList items={props} />

      {f && kind === "nzb" && f.missing_by_server.length > 0 && (
        <>
          <h3 className="gz-drawer-h">
            {t("history.details.missingByServer")}
          </h3>
          {f.missing_by_server.map((m) => (
            <Meter
              key={m.server}
              value={m.percent}
              tone="bad"
              label={m.server}
              valueLabel={t("history.details.missingPercent", {
                percent: formatFixed(m.percent, 1),
              })}
            />
          ))}
        </>
      )}

      {f && (
        <Callout kind="note" title={t("history.details.whatNext")}>
          {job.reported_to
            ? t("history.details.appSeesFailure", { app: job.reported_to })
            : ""}
          {retryHint(kind)}
          {job.downloaded_bytes > 0 && job.kept
            ? t("history.details.retryReuses", {
                size: formatBytes(job.downloaded_bytes),
              })
            : t("history.details.retryQueues")}
        </Callout>
      )}

      <h3 className="gz-drawer-h">{t("history.details.stageLogs")}</h3>
      {err && <Alert tone="bad" title={err} />}
      {!err && !logs && <p className="gz-drawer-note">{t("common.loading")}</p>}
      {logs && logs.stages.length === 0 && (
        <p className="gz-drawer-note">{t("history.details.noPostprocess")}</p>
      )}
      {logs?.stages.map((s, i) => (
        <details key={i} className="gz-stage-log">
          <summary>
            {t("history.details.stageSummary", {
              stage: s.stage,
              attempt: s.attempt,
              result: s.ok
                ? t("history.details.stageOk")
                : s.finished_at
                  ? t("history.details.stageFailed")
                  : t("history.details.stageUnfinished"),
            })}
          </summary>
          {s.error && <p className="gz-stage-log__err">{s.error}</p>}
          {s.outcome && (
            <p className="gz-drawer-note">
              {t("history.details.stageOutcome", { outcome: s.outcome })}
            </p>
          )}
          <pre
            tabIndex={0}
            aria-label={t("history.details.logAria", {
              stage: s.stage,
              attempt: s.attempt,
            })}
          >
            {s.log || t("history.details.noOutput")}
          </pre>
        </details>
      ))}

      {transitions.length > 0 && (
        <details className="gz-stage-log">
          <summary>{t("history.details.stateChanges")}</summary>
          <ol
            className="gz-transitions"
            aria-label={t("history.details.stateChanges")}
          >
            {transitions.map((tr, i) => (
              <li key={i}>
                <time dateTime={tr.at}>{formatDate(tr.at)}</time>{" "}
                {tr.from || t("history.details.start")} &rarr; {tr.to}
                {tr.explanation && (
                  <span className="gz-drawer-note">
                    {" "}
                    &mdash; {tr.explanation}
                  </span>
                )}
              </li>
            ))}
          </ol>
        </details>
      )}
      <PluginPanels slot="history-detail" context={{ job: job.id }} />
    </Drawer>
  );
}
