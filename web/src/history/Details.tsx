import { useEffect, useState, type ReactNode } from "react";
import { ApiError } from "../api/client.ts";
import type { HistoryJob, JobDetail, JobLogs } from "../api/types.ts";
import {
  Alert,
  Button,
  Callout,
  Drawer,
  Meter,
  PropertyList,
} from "../ds/index.ts";
import { formatBytes, formatDate, formatMoney } from "../format.ts";
import { fetchJobDetail, fetchJobLogs, reprocessJob } from "./actions.ts";
import {
  downloadedText,
  FAILURE_TITLE,
  finishedText,
  OUTCOME_BADGE,
  STAGE_LABEL,
  tookText,
} from "./model.ts";

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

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
  const badge = OUTCOME_BADGE[job.outcome];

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
        text: "Post-processing started again from the downloaded files. Follow it in the queue.",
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
      ? `${STAGE_LABEL[f.stage]} · attempt ${Math.max(...attempts.map((a) => a.attempt))} of ${attempts.length}`
      : STAGE_LABEL[f.stage]
    : "";
  const took = [
    job.download_seconds > 0 && `${tookText(job.download_seconds)} download`,
    job.postprocess_seconds > 0 &&
      `${tookText(job.postprocess_seconds)} post-process`,
  ]
    .filter(Boolean)
    .join(" · ");
  const props: { label: string; value: ReactNode; mono?: boolean }[] = [
    { label: "Job id", value: job.id, mono: true },
    ...(f ? [{ label: "Stage", value: stage }] : []),
    ...(job.downloaded_bytes > 0 && job.bytes > 0
      ? [
          {
            label: "Downloaded",
            value: downloadedText(job.downloaded_bytes, job.bytes),
          },
        ]
      : []),
    ...(f && job.kept
      ? [
          {
            label: "Kept files",
            mono: true,
            value: (
              <>
                {job.kept.dir}
                <br />
                <small>
                  {job.kept.files.toLocaleString()}{" "}
                  {job.kept.files === 1 ? "file" : "files"} ·{" "}
                  {formatBytes(job.kept.bytes)}
                  {job.kept.truncated ? " or more" : ""}
                </small>
              </>
            ),
          },
        ]
      : []),
    { label: "Size", value: job.bytes > 0 ? formatBytes(job.bytes) : "—" },
    ...(took ? [{ label: "Took", value: took }] : []),
    ...(job.cost != null
      ? [{ label: "Cost", value: formatMoney(job.cost, job.currency) }]
      : []),
    { label: "Added", value: formatDate(job.created_at) },
    { label: "Finished", value: formatDate(job.updated_at) },
    ...(job.archived ? [{ label: "Archive", value: "In the archive" }] : []),
    ...(job.output_path
      ? [{ label: "Output", value: job.output_path, mono: true }]
      : []),
    ...(job.reported_to
      ? [
          {
            label: "Added by",
            value:
              job.state === "cancelled"
                ? job.reported_to
                : `${job.reported_to} · status ${job.state === "failed" ? "Failed" : "Completed"}`,
          },
        ]
      : []),
  ];

  const description = f
    ? `Failed at ${STAGE_LABEL[f.stage].toLowerCase()} · ${clock(job.updated_at)}`
    : `${badge.label} · ${finishedText(job.updated_at)}`;
  const transitions = detail?.transitions ?? [];

  const footer = f ? (
    <>
      <Button
        variant="ghost"
        size="sm"
        icon="trash-2"
        onClick={() => onRemove(job, true)}
      >
        Delete files
      </Button>
      <Button
        variant="secondary"
        size="sm"
        icon="circle-check"
        onClick={() => onMarkCompleted(job)}
      >
        Mark as completed
      </Button>
      <Button
        variant="secondary"
        size="sm"
        icon="wrench"
        disabled={busy}
        onClick={() => void rerun()}
      >
        Retry post-processing
      </Button>
      <Button size="sm" icon="rotate-ccw" onClick={() => onRetry(job)}>
        Retry download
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
        Delete files
      </Button>
      <Button
        variant="secondary"
        size="sm"
        onClick={() => onRemove(job, false)}
      >
        Remove from history
      </Button>
    </>
  );

  return (
    <Drawer
      inline
      title={job.name}
      description={description}
      width="100%"
      onClose={onClose}
      footer={footer}
    >
      {f && (
        <Alert tone="bad" title={FAILURE_TITLE[f.code]}>
          {f.reason || "No explanation was recorded for this job."}
          {f.short_blocks > 0 &&
            ` par2 is still short by ${f.short_blocks.toLocaleString()} ${f.short_blocks === 1 ? "block" : "blocks"}.`}
        </Alert>
      )}
      {job.marked_completed && (
        <Alert tone="info" title="Marked as completed by hand">
          This job failed and was marked completed. Its files were left where
          they are and no completion was announced.
        </Alert>
      )}
      {!f && !job.marked_completed && job.explanation && (
        <Alert tone={job.state === "completed" ? "good" : "info"}>
          {job.explanation}
        </Alert>
      )}
      {retry?.kind === "ok" && <Alert tone="good" title={retry.text} />}
      {retry?.kind === "refused" && (
        <Alert tone="warn" title="Cannot run post-processing again">
          {retry.text} Retry the download instead, or add the NZB again.
        </Alert>
      )}
      {retry?.kind === "error" && <Alert tone="bad" title={retry.text} />}

      <PropertyList items={props} />

      {f && f.missing_by_server.length > 0 && (
        <>
          <h3 className="gz-drawer-h">Missing by server</h3>
          {f.missing_by_server.map((m) => (
            <Meter
              key={m.server}
              value={m.percent}
              tone="bad"
              label={m.server}
              valueLabel={`${m.percent.toFixed(1)}% missing`}
            />
          ))}
        </>
      )}

      {f && (
        <Callout kind="note" title="What happens next">
          {job.reported_to
            ? `${job.reported_to} sees the failure on its next poll and can look for another release. `
            : ""}
          {job.downloaded_bytes > 0 && job.kept
            ? `Retrying here re-uses the ${formatBytes(job.downloaded_bytes)} already downloaded.`
            : "Retrying here queues the job again; files kept from the failed run are re-used."}
        </Callout>
      )}

      <h3 className="gz-drawer-h">Stage logs</h3>
      {err && <Alert tone="bad" title={err} />}
      {!err && !logs && <p className="gz-drawer-note">Loading…</p>}
      {logs && logs.stages.length === 0 && (
        <p className="gz-drawer-note">No post-processing ran for this job.</p>
      )}
      {logs?.stages.map((s, i) => (
        <details key={i} className="gz-stage-log">
          <summary>
            {s.stage}, attempt {s.attempt}:{" "}
            {s.ok ? "succeeded" : s.finished_at ? "failed" : "did not finish"}
          </summary>
          {s.error && <p className="gz-stage-log__err">{s.error}</p>}
          {s.outcome && <p className="gz-drawer-note">Outcome: {s.outcome}</p>}
          <pre
            tabIndex={0}
            aria-label={`Log of ${s.stage}, attempt ${s.attempt}`}
          >
            {s.log || "(no output)"}
          </pre>
        </details>
      ))}

      {transitions.length > 0 && (
        <details className="gz-stage-log">
          <summary>State changes</summary>
          <ol className="gz-transitions" aria-label="State changes">
            {transitions.map((t, i) => (
              <li key={i}>
                <time dateTime={t.at}>{formatDate(t.at)}</time>{" "}
                {t.from || "start"} &rarr; {t.to}
                {t.explanation && (
                  <span className="gz-drawer-note">
                    {" "}
                    &mdash; {t.explanation}
                  </span>
                )}
              </li>
            ))}
          </ol>
        </details>
      )}
    </Drawer>
  );
}
