import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ChangeEvent,
} from "react";
import { ApiError } from "../api/client.ts";
import type { Job, JobDetail } from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import type { Progress } from "../events/stream.ts";
import { formatBytes, formatDate, formatEta, formatSpeed } from "../format.ts";
import { ConfirmDialog } from "../ui/ConfirmDialog.tsx";
import {
  cancelJob,
  fetchFailed,
  fetchQueue,
  getJobDetail,
  moveJob,
  moveTarget,
  pauseJob,
  PRIORITIES,
  resumeJob,
  setPriority,
  uploadNzbs,
} from "./actions.ts";
import { applyJobUpdates, canPause, hasProblem, STATE_LABEL } from "./model.ts";

const PAGE = 50;
/** Safety net: the engine does not publish state changes (finished jobs) on the stream. */
const POLL_MS = 10000;

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

export function Queue() {
  const live = useLive();
  const [rows, setRows] = useState<Job[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [failed, setFailed] = useState<Job[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [cancelling, setCancelling] = useState<Job | null>(null);
  const [deleteData, setDeleteData] = useState(false);
  const [busyIds, setBusyIds] = useState<Set<string>>(new Set());
  const rowsRef = useRef(rows);
  useEffect(() => {
    rowsRef.current = rows;
  }, [rows]);
  const fileInput = useRef<HTMLInputElement>(null);

  const load = useCallback(async () => {
    try {
      const [q, f] = await Promise.all([
        fetchQueue(PAGE, offset),
        fetchFailed(10),
      ]);
      setRows(q.jobs ?? []);
      setTotal(q.total);
      setFailed(f.jobs ?? []);
      setError("");
    } catch (e) {
      if (!(e instanceof ApiError && e.status === 401)) setError(message(e));
    } finally {
      setLoaded(true);
    }
  }, [offset]);

  // Initial load, and again on hello / sequence gap.
  useEffect(() => {
    void load();
  }, [load, live.refetchTick]);

  useEffect(() => {
    const t = setInterval(() => void load(), POLL_MS);
    return () => clearInterval(t);
  }, [load]);

  // Job snapshots published by the API (other clients' pause, new uploads).
  const updates = live.stream.jobUpdates;
  useEffect(() => {
    if (updates.length === 0) return;
    const out = applyJobUpdates(rowsRef.current, updates);
    setRows(out.rows);
    if (out.refetch) void load();
  }, [live.batchTick, updates, load]);

  async function act(job: Job, fn: () => Promise<unknown>) {
    setBusyIds((s) => new Set(s).add(job.id));
    setError("");
    try {
      await fn();
    } catch (e) {
      setError(`${job.name}: ${message(e)}`);
    }
    await load();
    setBusyIds((s) => {
      const n = new Set(s);
      n.delete(job.id);
      return n;
    });
  }

  async function confirmCancel() {
    const job = cancelling;
    if (!job) return;
    setCancelling(null);
    await act(job, () => cancelJob(job.id, deleteData));
  }

  async function onFiles(e: ChangeEvent<HTMLInputElement>) {
    const files = [...(e.target.files ?? [])];
    e.target.value = "";
    if (files.length === 0) return;
    setError("");
    try {
      const res = await uploadNzbs(files);
      setNotice(
        `Added ${res.ids?.length ?? files.length} NZB${files.length === 1 ? "" : "s"} to the queue.`,
      );
      await load();
    } catch (err) {
      setError(`Upload failed: ${message(err)}`);
    }
  }

  const last = offset + rows.length;
  const pager = (label: string) => (
    <nav className="pager" aria-label={label}>
      <button
        type="button"
        disabled={offset === 0}
        onClick={() => setOffset(Math.max(0, offset - PAGE))}
      >
        Previous
      </button>
      <span>
        {offset + 1}&ndash;{last} of {total}
      </span>
      <button
        type="button"
        disabled={last >= total}
        onClick={() => setOffset(offset + PAGE)}
      >
        Next
      </button>
    </nav>
  );

  return (
    <>
      <div className="page-head">
        <h1>Queue</h1>
        <div>
          <input
            ref={fileInput}
            type="file"
            accept=".nzb,application/x-nzb,text/xml"
            multiple
            hidden
            onChange={(e) => void onFiles(e)}
            aria-label="NZB files"
          />
          <button
            type="button"
            className="primary"
            onClick={() => fileInput.current?.click()}
          >
            Upload NZB
          </button>
        </div>
      </div>
      {notice && (
        <p role="status" className="notice">
          {notice}
        </p>
      )}
      {error && (
        <p role="alert" className="error-banner">
          {error}
        </p>
      )}

      <section aria-labelledby="downloads-h">
        <h2 id="downloads-h">
          Downloads <span className="muted count">{total}</span>
        </h2>
        {/* Also above the list: a keyboard user would otherwise Tab through
            every action of 50 rows to reach it. */}
        {total > PAGE && pager("Queue pages")}
        {!loaded ? (
          <p role="status">Loading queue...</p>
        ) : rows.length === 0 ? (
          <p className="empty">
            The queue is empty. Upload an NZB or let Sonarr and Radarr add one.
          </p>
        ) : (
          <ul className="rows">
            {rows.map((j, i) => (
              <JobRow
                key={j.id}
                job={j}
                progress={live.stream.progress[j.id]}
                busy={busyIds.has(j.id)}
                isFirst={offset + i === 0}
                isLast={offset + i === total - 1}
                onPause={() =>
                  void act(j, () =>
                    j.state === "paused" ? resumeJob(j.id) : pauseJob(j.id),
                  )
                }
                onCancel={() => {
                  setDeleteData(false);
                  setCancelling(j);
                }}
                onMove={(where) =>
                  void act(j, () =>
                    moveJob(j.id, moveTarget(where, offset + i, total)),
                  )
                }
                onPriority={(p) => void act(j, () => setPriority(j.id, p))}
              />
            ))}
          </ul>
        )}
        {total > PAGE && pager("Queue pages (end of list)")}
      </section>

      {failed.length > 0 && (
        <section aria-labelledby="failed-h">
          <h2 id="failed-h">Recently failed</h2>
          <ul className="rows">
            {failed.map((j) => (
              <li key={j.id} className="job problem">
                <div className="job-main">
                  <h3 className="job-name">{j.name}</h3>
                  <span className="badge bad">{STATE_LABEL[j.state]}</span>
                  <span className="muted">{formatDate(j.updated_at)}</span>
                </div>
                <Explanation job={j} />
              </li>
            ))}
          </ul>
        </section>
      )}

      {cancelling && (
        <ConfirmDialog
          title="Cancel this download?"
          confirmLabel="Cancel download"
          onCancel={() => setCancelling(null)}
          onConfirm={() => void confirmCancel()}
        >
          <p>
            <strong>{cancelling.name}</strong> will be removed from the queue.
          </p>
          <label className="check">
            <input
              type="checkbox"
              checked={deleteData}
              onChange={(e) => setDeleteData(e.target.checked)}
            />
            Also delete the data downloaded so far
          </label>
        </ConfirmDialog>
      )}
    </>
  );
}

interface RowProps {
  job: Job;
  progress: Progress | undefined;
  busy: boolean;
  isFirst: boolean;
  isLast: boolean;
  onPause: () => void;
  onCancel: () => void;
  onMove: (where: "top" | "up" | "down" | "bottom") => void;
  onPriority: (p: number) => void;
}

function JobRow({
  job,
  progress,
  busy,
  isFirst,
  isLast,
  onPause,
  onCancel,
  onMove,
  onPriority,
}: RowProps) {
  const p = job.state === "downloading" ? progress : undefined;
  const pct =
    p && p.bytesTotal > 0
      ? Math.min(100, Math.round((p.bytesDone / p.bytesTotal) * 100))
      : 0;
  const priorities = PRIORITIES.some((x) => x.value === job.priority)
    ? PRIORITIES
    : [...PRIORITIES, { value: job.priority, label: String(job.priority) }];
  const paused = job.state === "paused";

  return (
    <li
      className={`job${hasProblem(job.state) ? " problem" : ""}`}
      aria-busy={busy}
    >
      <div className="job-main">
        <h3 className="job-name">{job.name}</h3>
        <span className={`badge${hasProblem(job.state) ? " bad" : ""}`}>
          {STATE_LABEL[job.state] ?? job.state}
        </span>
        {job.category && <span className="muted">{job.category}</span>}
      </div>
      <div className="job-progress">
        {p ? (
          <>
            <div
              className="bar"
              role="progressbar"
              aria-label={`Progress of ${job.name}`}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-valuenow={pct}
            >
              <span style={{ width: `${pct}%` }} />
            </div>
            <p className="stats">
              {formatBytes(p.bytesDone)} of {formatBytes(p.bytesTotal)} ({pct}%)
              {p.paused
                ? " · paused"
                : ` · ${formatSpeed(p.speed)} · ETA ${formatEta(p.etaSeconds)}`}
              <br />
              {p.articlesOk} articles ok
              {p.articlesMissing > 0 && `, ${p.articlesMissing} missing`}
              {p.articlesFailed > 0 && `, ${p.articlesFailed} failed`}
              {p.waiting && " · waiting for a server"}
            </p>
          </>
        ) : (
          <p className="stats">
            {job.bytes > 0 ? formatBytes(job.bytes) : "Size unknown"}
          </p>
        )}
      </div>
      <Explanation job={job} />
      <div className="job-actions">
        {(canPause(job.state) || paused) && (
          <button
            type="button"
            onClick={onPause}
            disabled={busy}
            aria-label={`${paused ? "Resume" : "Pause"} ${job.name}`}
          >
            {paused ? "Resume" : "Pause"}
          </button>
        )}
        <button
          type="button"
          onClick={onCancel}
          disabled={busy}
          aria-label={`Cancel ${job.name}`}
        >
          Cancel
        </button>
        <span className="group" role="group" aria-label={`Move ${job.name}`}>
          <button
            type="button"
            onClick={() => onMove("top")}
            disabled={busy || isFirst}
            aria-label={`Move ${job.name} to top`}
          >
            Top
          </button>
          <button
            type="button"
            onClick={() => onMove("up")}
            disabled={busy || isFirst}
            aria-label={`Move ${job.name} up`}
          >
            Up
          </button>
          <button
            type="button"
            onClick={() => onMove("down")}
            disabled={busy || isLast}
            aria-label={`Move ${job.name} down`}
          >
            Down
          </button>
          <button
            type="button"
            onClick={() => onMove("bottom")}
            disabled={busy || isLast}
            aria-label={`Move ${job.name} to bottom`}
          >
            Bottom
          </button>
        </span>
        <label className="inline">
          <span>
            Priority<span className="sr-only"> for {job.name}</span>
          </span>
          <select
            value={job.priority}
            disabled={busy}
            onChange={(e) => onPriority(Number(e.target.value))}
          >
            {priorities.map((x) => (
              <option key={x.value} value={x.value}>
                {x.label}
              </option>
            ))}
          </select>
        </label>
      </div>
    </li>
  );
}

/** Plain-language explanation for failed/blocked jobs, with transitions on demand. */
function Explanation({ job }: { job: Job }) {
  const [detail, setDetail] = useState<JobDetail | null>(null);
  const [err, setErr] = useState("");
  if (!hasProblem(job.state) && !job.explanation) return null;

  function onToggle(e: React.SyntheticEvent<HTMLDetailsElement>) {
    if (!e.currentTarget.open || detail) return;
    getJobDetail(job.id).then(setDetail, (x: unknown) => setErr(message(x)));
  }

  return (
    <div className="explanation">
      <p>{job.explanation || "No explanation was recorded for this job."}</p>
      <details onToggle={onToggle}>
        <summary>Technical details</summary>
        {err && <p role="alert">{err}</p>}
        {!detail && !err && <p>Loading...</p>}
        {detail && (
          <ol className="transitions">
            {detail.transitions.map((t, i) => (
              <li key={i}>
                <time dateTime={t.at}>{formatDate(t.at)}</time>{" "}
                {t.from || "start"} &rarr; {t.to}
                {t.explanation && (
                  <span className="muted"> &mdash; {t.explanation}</span>
                )}
              </li>
            ))}
          </ol>
        )}
      </details>
    </div>
  );
}
