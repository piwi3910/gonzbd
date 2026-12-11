import {
  useCallback,
  useEffect,
  useId,
  useRef,
  useState,
  type ChangeEvent,
} from "react";
import { ApiError } from "../api/client.ts";
import type {
  Category,
  Job,
  JobDetail,
  JobLogs,
  Retention,
} from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { formatBytes, formatDate, formatDuration } from "../format.ts";
import { STATE_LABEL } from "../queue/model.ts";
import { Drawer } from "../ui/Drawer.tsx";
import {
  fetchCategories,
  fetchHistory,
  fetchJobDetail,
  fetchJobLogs,
  fetchRetention,
  reprocessJob,
  saveRetention,
  type HistoryQuery,
} from "./actions.ts";

const PAGE = 50;
const SEARCH_DEBOUNCE_MS = 250;
/** Finished jobs arrive in bursts; one reload covers a burst. */
const LIVE_RELOAD_MS = 500;
const FINISHED = new Set(["completed", "failed", "cancelled"]);

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

const initial: HistoryQuery = {
  q: "",
  state: "",
  category: "",
  from: "",
  to: "",
  limit: PAGE,
  offset: 0,
};

export function History() {
  const [filters, setFilters] = useState<HistoryQuery>(initial);
  const [searchText, setSearchText] = useState("");
  const [rows, setRows] = useState<Job[]>([]);
  const [total, setTotal] = useState(0);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [categories, setCategories] = useState<Category[]>([]);
  const [open, setOpen] = useState<Job | null>(null);
  const latest = useRef(0);
  const ids = {
    q: useId(),
    state: useId(),
    cat: useId(),
    from: useId(),
    to: useId(),
  };

  const load = useCallback(async (f: HistoryQuery) => {
    const mine = ++latest.current;
    try {
      const page = await fetchHistory(f);
      if (mine !== latest.current) return; // a newer query is in flight
      setRows(page.jobs ?? []);
      setTotal(page.total);
      setError("");
    } catch (e) {
      if (
        mine === latest.current &&
        !(e instanceof ApiError && e.status === 401)
      )
        setError(message(e));
    } finally {
      if (mine === latest.current) setLoaded(true);
    }
  }, []);

  useEffect(() => {
    void load(filters);
  }, [load, filters]);

  // Live: a job that finishes while the page is open appears without a reload,
  // and everything missed during a stream interruption is fetched again.
  const live = useLive();
  const filtersRef = useRef(filters);
  useEffect(() => {
    filtersRef.current = filters;
  }, [filters]);
  const seenTick = useRef(live.refetchTick);
  const finishedKey = live.stream.jobUpdates.some((j) => FINISHED.has(j.state))
    ? live.batchTick
    : -1;
  const reload = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => {
    const resumed = seenTick.current !== live.refetchTick;
    seenTick.current = live.refetchTick;
    if ((!resumed && finishedKey < 0) || reload.current) return;
    // A burst of finished jobs is one reload. The timer must outlive the next
    // batch (which no longer carries the finished job), so it is not cleared
    // when this effect re-runs.
    reload.current = setTimeout(() => {
      reload.current = undefined;
      void load(filtersRef.current);
    }, LIVE_RELOAD_MS);
  }, [live.refetchTick, finishedKey, load]);
  useEffect(() => () => clearTimeout(reload.current), []);

  useEffect(() => {
    fetchCategories().then(
      (c) => setCategories(c ?? []),
      () => undefined,
    );
  }, []);

  // Typing waits for a pause before it queries; every other filter applies at once.
  useEffect(() => {
    if (searchText === filters.q) return;
    const t = setTimeout(
      () => setFilters((f) => ({ ...f, q: searchText, offset: 0 })),
      SEARCH_DEBOUNCE_MS,
    );
    return () => clearTimeout(t);
  }, [searchText, filters.q]);

  const set =
    (k: "state" | "category" | "from" | "to") =>
    (e: ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
      setFilters(
        (f) => ({ ...f, [k]: e.target.value, offset: 0 }) as HistoryQuery,
      );

  const filtered =
    filters.q ||
    filters.state ||
    filters.category ||
    filters.from ||
    filters.to;
  const last = filters.offset + rows.length;

  function clear() {
    setSearchText("");
    setFilters(initial);
  }

  return (
    <>
      <div className="page-head">
        <h1>History</h1>
      </div>

      <form
        className="filters"
        role="search"
        aria-label="Filter history"
        onSubmit={(e) => e.preventDefault()}
      >
        <div className="field">
          <label htmlFor={ids.q}>Search by name</label>
          <input
            id={ids.q}
            type="search"
            value={searchText}
            onChange={(e) => setSearchText(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor={ids.state}>Outcome</label>
          <select id={ids.state} value={filters.state} onChange={set("state")}>
            <option value="">All</option>
            <option value="completed">Completed</option>
            <option value="failed">Failed</option>
            <option value="cancelled">Cancelled</option>
          </select>
        </div>
        <div className="field">
          <label htmlFor={ids.cat}>Category</label>
          <select
            id={ids.cat}
            value={filters.category}
            onChange={set("category")}
          >
            <option value="">All</option>
            {categories.map((c) => (
              <option key={c.name} value={c.name}>
                {c.name}
              </option>
            ))}
          </select>
        </div>
        <div className="field">
          <label htmlFor={ids.from}>Finished from</label>
          <input
            id={ids.from}
            type="date"
            value={filters.from}
            max={filters.to || undefined}
            onChange={set("from")}
          />
        </div>
        <div className="field">
          <label htmlFor={ids.to}>Finished until</label>
          <input
            id={ids.to}
            type="date"
            value={filters.to}
            min={filters.from || undefined}
            onChange={set("to")}
          />
        </div>
        {filtered && (
          <div className="field">
            <button type="button" onClick={clear}>
              Clear filters
            </button>
          </div>
        )}
      </form>

      {error && (
        <p role="alert" className="error-banner">
          {error}
        </p>
      )}

      <section aria-labelledby="results-h">
        <h2 id="results-h">
          Finished jobs{" "}
          <span className="muted count">{total.toLocaleString()}</span>
        </h2>
        {!loaded ? (
          <p role="status">Loading history...</p>
        ) : rows.length === 0 ? (
          <p className="empty">
            {filtered
              ? "No finished jobs match these filters."
              : "Nothing has finished yet."}
          </p>
        ) : (
          <ul className="rows" aria-label="Finished jobs">
            {rows.map((j) => (
              <li
                key={j.id}
                className={`job${j.state === "failed" ? " problem" : ""}`}
              >
                <div className="job-main">
                  <h3 className="job-name">{j.name}</h3>
                  <span
                    className={`badge${j.state === "failed" ? " bad" : ""}`}
                  >
                    {STATE_LABEL[j.state] ?? j.state}
                  </span>
                  {j.category && <span className="muted">{j.category}</span>}
                </div>
                <p className="stats">
                  {j.bytes > 0 ? formatBytes(j.bytes) : "Size unknown"} &middot;
                  finished{" "}
                  <time dateTime={j.updated_at}>
                    {formatDate(j.updated_at)}
                  </time>
                </p>
                <div className="job-actions">
                  <button
                    type="button"
                    onClick={() => setOpen(j)}
                    aria-label={`Details for ${j.name}`}
                  >
                    Details
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}
        {total > PAGE && (
          <nav className="pager" aria-label="History pages">
            <button
              type="button"
              disabled={filters.offset === 0}
              onClick={() =>
                setFilters((f) => ({
                  ...f,
                  offset: Math.max(0, f.offset - PAGE),
                }))
              }
            >
              Previous
            </button>
            <span>
              {filters.offset + 1}&ndash;{last} of {total.toLocaleString()}
            </span>
            <button
              type="button"
              disabled={last >= total}
              onClick={() =>
                setFilters((f) => ({ ...f, offset: f.offset + PAGE }))
              }
            >
              Next
            </button>
          </nav>
        )}
      </section>

      <RetentionSettings />

      {open && (
        <Drawer title={open.name} onClose={() => setOpen(null)}>
          <JobDetails
            job={open}
            onChanged={() => {
              void load(filters);
            }}
          />
        </Drawer>
      )}
    </>
  );
}

/** Wording for the job's outcome when the server recorded none. */
function outcomeText(job: Job): string {
  if (job.explanation) return job.explanation;
  if (job.state === "completed") return "Completed without problems.";
  if (job.state === "cancelled") return "Cancelled.";
  return "No explanation was recorded for this job.";
}

function JobDetails({ job, onChanged }: { job: Job; onChanged: () => void }) {
  const [detail, setDetail] = useState<JobDetail | null>(null);
  const [logs, setLogs] = useState<JobLogs | null>(null);
  const [err, setErr] = useState("");
  const [retry, setRetry] = useState<{
    kind: "ok" | "refused" | "error";
    text: string;
  } | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let live = true;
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

  const transitions = detail?.transitions ?? [];
  return (
    <>
      <section aria-labelledby="outcome-h">
        <h3 id="outcome-h">Outcome</h3>
        <p>
          <span className={`badge${job.state === "failed" ? " bad" : ""}`}>
            {STATE_LABEL[job.state] ?? job.state}
          </span>{" "}
          {outcomeText(job)}
        </p>
        {job.state === "failed" && (
          <>
            <button
              type="button"
              className="primary"
              disabled={busy}
              onClick={() => void rerun()}
            >
              Run post-processing again
            </button>
            {retry?.kind === "ok" && (
              <p role="status" className="notice">
                {retry.text}
              </p>
            )}
            {retry?.kind === "refused" && (
              <div role="alert" className="error-banner">
                <p>Cannot run post-processing again: {retry.text}</p>
                <p>
                  Downloading it again is not possible from history.{" "}
                  <a href="#/add">Add the NZB again</a> to start a fresh
                  download.
                </p>
              </div>
            )}
            {retry?.kind === "error" && (
              <p role="alert" className="error-banner">
                {retry.text}
              </p>
            )}
          </>
        )}
      </section>

      <section aria-labelledby="timing-h">
        <h3 id="timing-h">Timings</h3>
        <dl className="counters">
          <dt>Added</dt>
          <dd>{formatDate(job.created_at)}</dd>
          <dt>Finished</dt>
          <dd>{formatDate(job.updated_at)}</dd>
          <dt>Total time</dt>
          <dd>
            {formatDuration(
              (Date.parse(job.updated_at) - Date.parse(job.created_at)) / 1000,
            )}
          </dd>
        </dl>
        {transitions.length > 0 && (
          <ol className="transitions" aria-label="State changes">
            {transitions.map((t, i) => (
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
      </section>

      <section aria-labelledby="output-h">
        <h3 id="output-h">Output</h3>
        {logs ? (
          logs.output_path ? (
            <p>
              <code className="path">{logs.output_path}</code>
            </p>
          ) : (
            <p className="muted">No output was published for this job.</p>
          )
        ) : (
          !err && <p role="status">Loading...</p>
        )}
      </section>

      <section aria-labelledby="logs-h">
        <h3 id="logs-h">Stage logs</h3>
        {err && (
          <p role="alert" className="error-banner">
            {err}
          </p>
        )}
        {logs && logs.stages.length === 0 && (
          <p className="muted">No post-processing ran for this job.</p>
        )}
        {logs?.stages.map((s, i) => (
          <details key={i} className="stage-log">
            <summary>
              {s.stage}, attempt {s.attempt}:{" "}
              {s.ok ? "succeeded" : s.finished_at ? "failed" : "did not finish"}
            </summary>
            {s.error && <p className="bad-text">{s.error}</p>}
            {s.outcome && <p className="muted">Outcome: {s.outcome}</p>}
            <pre
              tabIndex={0}
              aria-label={`Log of ${s.stage}, attempt ${s.attempt}`}
            >
              {s.log || "(no output)"}
            </pre>
          </details>
        ))}
      </section>
    </>
  );
}

function RetentionSettings() {
  const [value, setValue] = useState<{ days: string; count: string } | null>(
    null,
  );
  const [note, setNote] = useState("");
  const [err, setErr] = useState("");
  const ids = { days: useId(), count: useId() };

  useEffect(() => {
    fetchRetention().then(
      (r) =>
        setValue({
          days: String(r.history_retention_days),
          count: String(r.history_retention_count),
        }),
      () => undefined, // an older server has no retention settings; hide the form
    );
  }, []);
  if (!value) return null;

  async function save() {
    if (!value) return;
    const body: Retention = {
      history_retention_days: Number(value.days),
      history_retention_count: Number(value.count),
    };
    setNote("");
    setErr("");
    if (
      ![body.history_retention_days, body.history_retention_count].every(
        (n) => Number.isInteger(n) && n >= 0,
      )
    ) {
      setErr("Enter whole numbers, 0 or more.");
      return;
    }
    try {
      await saveRetention(body);
      setNote("Retention saved.");
    } catch (e) {
      setErr(message(e));
    }
  }

  return (
    <details className="retention">
      <summary>History retention</summary>
      <p className="hint">
        Old entries are removed from this list automatically. Downloaded files
        in your complete folder are never deleted. 0 keeps everything.
      </p>
      <div className="filters">
        <div className="field">
          <label htmlFor={ids.days}>Keep entries for (days)</label>
          <input
            id={ids.days}
            type="text"
            inputMode="numeric"
            value={value.days}
            onChange={(e) => setValue({ ...value, days: e.target.value })}
          />
        </div>
        <div className="field">
          <label htmlFor={ids.count}>Keep at most (entries)</label>
          <input
            id={ids.count}
            type="text"
            inputMode="numeric"
            value={value.count}
            onChange={(e) => setValue({ ...value, count: e.target.value })}
          />
        </div>
        <div className="field">
          <button type="button" onClick={() => void save()}>
            Save retention
          </button>
        </div>
      </div>
      {note && (
        <p role="status" className="notice">
          {note}
        </p>
      )}
      {err && (
        <p role="alert" className="field-error">
          {err}
        </p>
      )}
    </details>
  );
}
