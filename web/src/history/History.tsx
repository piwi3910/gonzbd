import { useEffect, useMemo, useState } from "react";
import type {
  Category,
  HistoryJob,
  Retention as RetentionLimits,
} from "../api/types.ts";
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  DateRangePicker,
  DropdownMenu,
  EmptyState,
  Icon,
  IconButton,
  Input,
  Modal,
  Pagination,
  SegmentedControl,
  Select,
  StatCard,
  Tabs,
  type DateRange,
  type MenuItem,
} from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { LoadingBlock } from "../states/States.tsx";
import { useToasts } from "../ui/toasts.tsx";
import {
  archiveJobs,
  deleteHistory,
  exportUrl,
  fetchCategories,
  markCompletedJobs,
  retryJobs,
  unarchiveJobs,
  type HistoryFilter,
  type FailureCode,
  type Outcome,
} from "./actions.ts";
import { Details } from "./Details.tsx";
import {
  bytesParts,
  dayLabel,
  downloadedText,
  durationParts,
  FAILURE_CODES,
  FAILURE_TITLE,
  finishedText,
  lastDays,
  OUTCOME_BADGE,
  outputText,
  rangeBounds,
  shortDuration,
  startOfDay,
  tookOf,
  tookText,
} from "./model.ts";
import { Retention } from "./Retention.tsx";
import { useRowKeys } from "../shell/useRowKeys.ts";
import { useHistoryData } from "./useHistoryData.ts";
import "../queue/queue.css";
import "./history.css";

const PAGE = 10;
const SEARCH_DEBOUNCE_MS = 250;
const DEFAULT_DAYS = 30;

const TABS: { id: Outcome | "all"; label: string }[] = [
  { id: "all", label: "All" },
  { id: "completed", label: "Completed" },
  { id: "failed", label: "Failed" },
  { id: "cancelled", label: "Cancelled" },
];

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

const spanDays = (r: DateRange) =>
  Math.round(
    (startOfDay(r.to ?? r.from).getTime() - startOfDay(r.from).getTime()) /
      864e5,
  ) + 1;

type View = "history" | "archive";

interface Marking {
  jobs: HistoryJob[];
}

interface Removal {
  /** The rows to remove: ids, or every match of a filter. */
  target: { ids: string[] } | { filter: Partial<HistoryFilter> };
  title: string;
  text: string;
  deleteFiles: boolean;
}

type SortKey = "name" | "outcome" | "size" | "finished";
const HEADS: {
  key: SortKey | null;
  label: string;
  align?: "right";
  width?: string;
}[] = [
  { key: "name", label: "Name", width: "30%" },
  { key: "outcome", label: "Outcome" },
  { key: "size", label: "Size", align: "right" },
  { key: "finished", label: "Finished" },
  { key: null, label: "Took", align: "right" },
  { key: null, label: "Output", width: "22%" },
];

export function History() {
  const { push, node: toasts } = useToasts();
  const [view, setView] = useState<View>("history");
  const archive = view === "archive";
  const [tab, setTab] = useState<Outcome | "all">("all");
  const [search, setSearch] = useState("");
  const [q, setQ] = useState("");
  const [category, setCategory] = useState("");
  const [code, setCode] = useState<FailureCode>("");
  const [range, setRange] = useState<DateRange>(() => lastDays(DEFAULT_DAYS));
  const [sort, setSort] = useState("");
  const [page, setPage] = useState(1);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [open, setOpen] = useState<HistoryJob | null>(null);
  const [cursor, setCursor] = useState<string | null>(null);
  const [categories, setCategories] = useState<Category[]>([]);
  const [removal, setRemoval] = useState<Removal | null>(null);
  const [removing, setRemoving] = useState(false);
  const [marking, setMarking] = useState<Marking | null>(null);
  const [limits, setLimits] = useState<RetentionLimits | null>(null);

  // The search box feeds the query after a short pause in typing.
  useEffect(() => {
    if (search.trim() === q) return;
    const t = setTimeout(() => setQ(search.trim()), SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(t);
  }, [search, q]);
  useEffect(() => setPage(1), [view, tab, q, category, code, range, sort]);

  // A range still being picked (one end chosen) waits for its second end.
  const [applied, setApplied] = useState(range);
  useEffect(() => {
    if (range.to) setApplied(range);
  }, [range]);
  // The archive holds old jobs, so the date range does not narrow it.
  const bounds = useMemo(
    () => (archive ? { from: "", to: "" } : rangeBounds(applied)),
    [applied, archive],
  );

  const filter: HistoryFilter = useMemo(
    () => ({
      q,
      outcome: tab === "all" ? "" : tab,
      category,
      code,
      archived: archive,
      ...bounds,
    }),
    [q, tab, category, code, bounds, archive],
  );
  const query = useMemo(
    () => ({ ...filter, sort, limit: PAGE, offset: (page - 1) * PAGE }),
    [filter, sort, page],
  );
  const { list, summary, error, loaded, reload } = useHistoryData(query);
  const jobs = useMemo(() => list?.jobs ?? [], [list]);
  const total = list?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / PAGE));
  useEffect(() => {
    if (page > pageCount) setPage(pageCount);
  }, [page, pageCount]);

  useEffect(() => {
    fetchCategories().then(setCategories, () => undefined);
  }, []);

  // Keep the open drawer current, and drop selections that left the page.
  useEffect(() => {
    if (!list) return;
    setOpen((o) => (o ? (list.jobs.find((j) => j.id === o.id) ?? o) : o));
    setSelected((s) => {
      const ids = new Set(list.jobs.map((j) => j.id));
      const next = new Set([...s].filter((i) => ids.has(i)));
      return next.size === s.size ? s : next;
    });
  }, [list]);

  // J and K move the cursor, X selects its row, Space (or Enter) opens it.
  const ids = useMemo(() => jobs.map((j) => j.id), [jobs]);
  useRowKeys({
    ids,
    cursor,
    setCursor,
    toggle: (id) =>
      setSelected((s) => {
        const n = new Set(s);
        if (!n.delete(id)) n.add(id);
        return n;
      }),
    open: (id) => {
      const j = jobs.find((x) => x.id === id);
      if (j) setOpen(j);
    },
  });
  useEffect(() => {
    if (cursor !== null && !ids.includes(cursor)) setCursor(null);
  }, [ids, cursor]);

  const picked = jobs.filter((j) => selected.has(j.id));
  const pickedFailed = picked.filter((j) => j.state === "failed");
  const allSelected = jobs.length > 0 && jobs.every((j) => selected.has(j.id));
  const filtered = !!(q || category || code || tab !== "all");

  async function retry(js: HistoryJob[]) {
    const ids = js.filter((j) => j.state === "failed").map((j) => j.id);
    if (ids.length === 0) return;
    try {
      const res = await retryJobs(ids);
      if (res.failed > 0) {
        push({
          tone: "warn",
          title: `${res.failed} of ${ids.length} ${ids.length === 1 ? "job was" : "jobs were"} not retried`,
          body: res.results.find((r) => !r.ok)?.error,
        });
      }
      if (res.ok > 0)
        push({
          tone: "good",
          title: `${res.ok} ${res.ok === 1 ? "job" : "jobs"} queued again`,
          body: "Follow them in the queue.",
        });
    } catch (e) {
      push({ tone: "bad", title: "Could not retry", body: message(e) });
    }
    setSelected(new Set());
    await reload();
  }

  async function markCompleted(js: HistoryJob[]) {
    const ids = js.filter((j) => j.state === "failed").map((j) => j.id);
    setMarking(null);
    if (ids.length === 0) return;
    try {
      const res = await markCompletedJobs(ids);
      if (res.failed > 0)
        push({
          tone: "warn",
          title: `${res.failed} of ${ids.length} ${ids.length === 1 ? "job was" : "jobs were"} not marked`,
          body: res.results.find((r) => !r.ok)?.error,
        });
      if (res.ok > 0)
        push({
          tone: "good",
          title: `${res.ok} ${res.ok === 1 ? "job" : "jobs"} marked as completed`,
          body: "Files were left where they are. No completion was announced.",
        });
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not mark as completed",
        body: message(e),
      });
    }
    setSelected(new Set());
    await reload();
  }

  async function moveArchive(js: HistoryJob[], toArchive: boolean) {
    const ids = js.map((j) => j.id);
    if (ids.length === 0) return;
    try {
      const res = await (toArchive ? archiveJobs(ids) : unarchiveJobs(ids));
      if (res.failed > 0)
        push({
          tone: "warn",
          title: `${res.failed} of ${ids.length} ${ids.length === 1 ? "job was" : "jobs were"} not moved`,
          body: res.results.find((r) => !r.ok)?.error,
        });
      if (res.ok > 0)
        push({
          tone: "good",
          title: toArchive
            ? `${res.ok} ${res.ok === 1 ? "job" : "jobs"} moved to the archive`
            : `${res.ok} ${res.ok === 1 ? "job" : "jobs"} moved back to history`,
        });
    } catch (e) {
      push({ tone: "bad", title: "Could not move", body: message(e) });
    }
    setSelected(new Set());
    await reload();
  }

  async function confirmRemoval() {
    if (!removal) return;
    setRemoving(true);
    try {
      const res = await deleteHistory(removal.target, removal.deleteFiles);
      push({
        tone: res.failed.length > 0 ? "warn" : "good",
        title: `Removed ${res.deleted} ${res.deleted === 1 ? "job" : "jobs"} from ${archive ? "the archive" : "history"}`,
        body:
          res.failed.length > 0
            ? `${res.failed.length} kept because their files could not be deleted: ${res.failed[0]?.error}`
            : res.files_removed > 0
              ? `Deleted files of ${res.files_removed} ${res.files_removed === 1 ? "job" : "jobs"}.`
              : "Files on disk were left alone.",
      });
      setOpen((o) =>
        o && "ids" in removal.target && removal.target.ids.includes(o.id)
          ? null
          : o,
      );
      setSelected(new Set());
    } catch (e) {
      push({ tone: "bad", title: "Could not remove", body: message(e) });
    }
    setRemoval(null);
    setRemoving(false);
    await reload();
  }

  function askRemove(js: HistoryJob[], deleteFiles: boolean) {
    setRemoval({
      target: { ids: js.map((j) => j.id) },
      title:
        js.length === 1
          ? `Remove this job from ${archive ? "the archive" : "history"}?`
          : `Remove ${js.length} jobs from ${archive ? "the archive" : "history"}?`,
      text:
        js.length === 1
          ? js[0]!.name
          : `${js.length} jobs will be removed from ${archive ? "the archive" : "history"}.`,
      deleteFiles,
    });
  }

  function askClearFailed() {
    const n = summary?.failed ?? 0;
    setRemoval({
      target: {
        filter: { ...filter, code: "", outcome: "failed" },
      },
      title: `Remove ${n} failed ${n === 1 ? "job" : "jobs"} from history?`,
      text: `Every failed job in ${rangeText(applied)}${q || category ? " matching the search and category" : ""} is removed from history.`,
      deleteFiles: false,
    });
  }

  function copyPath(j: HistoryJob) {
    void navigator.clipboard?.writeText(j.output_path).then(
      () =>
        push({
          tone: "good",
          title: "Output path copied",
          body: j.output_path,
        }),
      () =>
        push({
          tone: "warn",
          title: "Could not copy the path",
          body: j.output_path,
        }),
    );
  }

  function menu(j: HistoryJob): MenuItem[] {
    const items: MenuItem[] = [
      { label: "Open details", icon: "file-text", onSelect: () => setOpen(j) },
    ];
    if (j.state === "failed")
      items.push({
        label: "Retry download",
        icon: "rotate-ccw",
        onSelect: () => void retry([j]),
      });
    if (j.state === "failed")
      items.push({
        label: "Mark as completed…",
        icon: "circle-check",
        onSelect: () => setMarking({ jobs: [j] }),
      });
    items.push(
      j.archived
        ? {
            label: "Move back to history",
            icon: "history",
            onSelect: () => void moveArchive([j], false),
          }
        : {
            label: "Move to archive",
            icon: "archive",
            onSelect: () => void moveArchive([j], true),
          },
    );
    if (j.output_path)
      items.push({
        label: "Copy output path",
        icon: "copy",
        onSelect: () => copyPath(j),
      });
    items.push(
      { divider: true },
      {
        label: "Remove from history…",
        icon: "trash-2",
        onSelect: () => askRemove([j], false),
      },
      {
        label: "Delete files and remove…",
        icon: "trash-2",
        danger: true,
        onSelect: () => askRemove([j], true),
      },
    );
    return items;
  }

  const failed = summary?.failed ?? 0;
  const prev = summary?.previous;
  const days = spanDays(applied);
  const median = durationParts(summary?.median_done_seconds ?? 0);
  const delivered = bytesParts(summary?.bytes_delivered ?? 0);
  const trend = (summary?.daily ?? []).map((d) => d.completed);
  const catOptions = [
    { value: "", label: "All categories" },
    ...categories.map((c) => ({ value: c.name, label: c.name })),
  ];
  const codeOptions = [
    { value: "", label: "Any failure reason" },
    ...FAILURE_CODES.map((c) => ({ value: c, label: FAILURE_TITLE[c] })),
  ];
  const tabs = TABS.map((t) => ({
    ...t,
    count:
      t.id === "all"
        ? (summary?.total ?? 0)
        : (summary?.[t.id as "completed" | "failed" | "cancelled"] ?? 0),
  }));
  const empty =
    loaded && !error && (summary?.total ?? total) === 0 && !q && !category;
  // Newest first is the default order; the other columns start ascending.
  const sortOrder = (key: SortKey) =>
    key === "finished" ? ["", "finished"] : ["", key, `-${key}`];
  const ariaSort = (key: SortKey | null) => {
    if (!key) return undefined;
    if (key === "finished" && sort === "") return "descending" as const;
    if (sort.replace(/^-/, "") !== key) return undefined;
    return sort.startsWith("-")
      ? ("descending" as const)
      : ("ascending" as const);
  };
  function sortBy(key: SortKey) {
    const order = sortOrder(key);
    const at = order.indexOf(sort);
    setSort(order[(at + 1) % order.length] ?? "");
  }

  return (
    <>
      <PageHead
        eyebrow="Download client"
        title="History"
        sub={
          summary
            ? archive
              ? `${summary.total.toLocaleString()} archived ${summary.total === 1 ? "job" : "jobs"} · left out of the SABnzbd API history · outputs stay on disk`
              : `${summary.total.toLocaleString()} ${summary.total === 1 ? "job" : "jobs"} in ${rangeText(applied)} · outputs stay on disk when history is removed`
            : "Loading the history…"
        }
        actions={
          <>
            <SegmentedControl
              aria-label="View"
              value={view}
              onChange={(v) => {
                setView(v as View);
                setSelected(new Set());
                setOpen(null);
              }}
              options={[
                { value: "history", label: "History" },
                { value: "archive", label: "Archive" },
              ]}
            />
            {!archive && <DateRangePicker value={range} onChange={setRange} />}
            <a
              className="az-btn az-btn--secondary az-btn--sm"
              href={exportUrl({ ...filter, sort })}
              download="gonzbd-history.csv"
            >
              <Icon name="file-down" size={13} />
              Export CSV
            </a>
            {!archive && (
              <Button
                variant="secondary"
                size="sm"
                icon="trash-2"
                disabled={failed === 0}
                onClick={askClearFailed}
              >
                Clear failed
              </Button>
            )}
          </>
        }
      />
      {archive && limits?.history_keep_deleted === false && (
        <Alert tone="info" title="Archiving of deleted jobs is off">
          A delete through the SABnzbd API removes jobs for good.
          {(limits.history_archive_days ?? 0) === 0
            ? " No archive age is set either, so only jobs you move here by hand are archived."
            : ` Only jobs older than ${limits.history_archive_days} days, or moved here by hand, reach the archive.`}
        </Alert>
      )}
      {error && (
        <Alert tone="bad" title="Could not load the history">
          {error}
        </Alert>
      )}

      <div className="gz-cards4">
        <StatCard
          label="Completed"
          value={(summary?.completed ?? 0).toLocaleString()}
          icon="circle-check"
          sub={
            summary && summary.completed + summary.failed > 0
              ? `${summary.success_rate.toFixed(1)}% success`
              : "no finished downloads yet"
          }
          trend={trend.length > 1 ? trend : undefined}
        />
        <StatCard
          label="Failed"
          value={failed.toLocaleString()}
          icon="circle-x"
          delta={
            prev
              ? {
                  value: `${failed - prev.failed > 0 ? "+" : failed === prev.failed ? "±" : "−"}${Math.abs(failed - prev.failed)}`,
                  direction: failed > prev.failed ? "down" : "up",
                }
              : undefined
          }
          sub={
            prev
              ? `vs. previous ${days} ${days === 1 ? "day" : "days"}`
              : "in this range"
          }
        />
        <StatCard
          label="Median time to done"
          value={median.value}
          unit={median.unit}
          icon="timer"
          sub={
            summary && summary.completed > 0
              ? `download ${shortDuration(summary.median_download_seconds)} · post-process ${shortDuration(summary.median_postprocess_seconds)}`
              : "no completed jobs"
          }
        />
        <StatCard
          label="Data delivered"
          value={delivered.value}
          unit={delivered.unit}
          icon="hard-drive"
          sub={
            summary && summary.bytes_per_day > 0
              ? `${formatBytes(summary.bytes_per_day)} a day`
              : "completed jobs"
          }
        />
      </div>

      <div className="gz-histcols">
        <div className="gz-histmain">
          {!loaded && (
            <LoadingBlock label="Loading the history…" cards={0} rows={5} />
          )}
          {empty && (
            <section className="az-card gz-panel">
              <EmptyState
                icon="history"
                title={
                  archive ? "The archive is empty" : "Nothing has finished yet"
                }
                description={
                  archive
                    ? "Finished jobs older than the archive age move here. Set the age under Archive after, or move a job by hand."
                    : "Finished downloads, failures and cancellations show up here."
                }
              />
            </section>
          )}
          {loaded && !empty && (
            <section
              className="az-card gz-tablecard"
              aria-labelledby="history-h"
            >
              <h2 id="history-h" className="sr-only">
                {archive ? "Archived jobs" : "Finished jobs"}{" "}
                {(summary?.total ?? total).toLocaleString()}
              </h2>
              <div className="gz-toolbar">
                <Tabs
                  items={tabs}
                  value={tab}
                  onChange={(id) => setTab(id as Outcome | "all")}
                />
                <div className="gz-filters">
                  <div style={{ width: 220 }}>
                    <Input
                      size="sm"
                      icon="search"
                      type="search"
                      placeholder={
                        archive ? "Search the archive" : "Search history"
                      }
                      aria-label={
                        archive ? "Search the archive" : "Search history"
                      }
                      value={search}
                      onChange={(e) => setSearch(e.target.value)}
                    />
                  </div>
                  <div style={{ width: 140 }}>
                    <Select
                      size="sm"
                      options={catOptions}
                      aria-label="Category"
                      value={category}
                      onChange={(e) => setCategory(e.target.value)}
                    />
                  </div>
                  <div style={{ width: 190 }}>
                    <Select
                      size="sm"
                      options={codeOptions}
                      aria-label="Failure reason"
                      value={code}
                      onChange={(e) => setCode(e.target.value as FailureCode)}
                    />
                  </div>
                </div>
              </div>
              {picked.length > 0 && (
                <div
                  className="gz-bulk"
                  role="toolbar"
                  aria-label="Actions for the selected jobs"
                >
                  <b>{picked.length} selected</b>
                  <span style={{ flex: "1 1 auto" }} />
                  <Button
                    variant="secondary"
                    size="sm"
                    icon="rotate-ccw"
                    disabled={pickedFailed.length === 0}
                    title={
                      pickedFailed.length === 0
                        ? "Only failed jobs can be retried"
                        : undefined
                    }
                    onClick={() => void retry(pickedFailed)}
                  >
                    Retry
                    {pickedFailed.length > 0 ? ` ${pickedFailed.length}` : ""}
                  </Button>
                  {!archive && (
                    <Button
                      variant="secondary"
                      size="sm"
                      icon="circle-check"
                      disabled={pickedFailed.length === 0}
                      title={
                        pickedFailed.length === 0
                          ? "Only failed jobs can be marked as completed"
                          : undefined
                      }
                      onClick={() => setMarking({ jobs: pickedFailed })}
                    >
                      Mark completed
                      {pickedFailed.length > 0 ? ` ${pickedFailed.length}` : ""}
                    </Button>
                  )}
                  <Button
                    variant="secondary"
                    size="sm"
                    icon={archive ? "history" : "archive"}
                    onClick={() => void moveArchive(picked, !archive)}
                  >
                    {archive ? "Move back to history" : "Move to archive"}
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    icon="trash-2"
                    onClick={() => askRemove(picked, false)}
                  >
                    {archive ? "Remove from archive" : "Remove from history"}
                  </Button>
                  <Button
                    variant="danger"
                    size="sm"
                    icon="trash-2"
                    onClick={() => askRemove(picked, true)}
                  >
                    Delete files
                  </Button>
                </div>
              )}
              {jobs.length === 0 ? (
                <p className="gz-none">
                  {filtered || summary?.total
                    ? "No finished jobs match these filters."
                    : archive
                      ? "Nothing is archived."
                      : "Nothing finished in this date range."}
                </p>
              ) : (
                <div className="gz-scroll">
                  <table
                    className="az-table gz-t gz-histtable"
                    style={{ width: "100%" }}
                  >
                    <caption className="sr-only">Finished jobs</caption>
                    <thead>
                      <tr>
                        <th scope="col" style={{ width: "4%" }}>
                          <Checkbox
                            aria-label="Select all shown"
                            checked={allSelected}
                            indeterminate={!allSelected && picked.length > 0}
                            onChange={() =>
                              setSelected(
                                allSelected
                                  ? new Set()
                                  : new Set(jobs.map((j) => j.id)),
                              )
                            }
                          />
                        </th>
                        {HEADS.map((h) => (
                          <th
                            key={h.label}
                            scope="col"
                            style={{ textAlign: h.align, width: h.width }}
                            aria-sort={ariaSort(h.key)}
                          >
                            {h.key ? (
                              <button
                                type="button"
                                className="gz-sorthead"
                                onClick={() => sortBy(h.key!)}
                              >
                                {h.label}
                                {ariaSort(h.key) && (
                                  <Icon
                                    name={
                                      ariaSort(h.key) === "descending"
                                        ? "arrow-down"
                                        : "arrow-up"
                                    }
                                    size={11}
                                  />
                                )}
                              </button>
                            ) : (
                              h.label
                            )}
                          </th>
                        ))}
                        <th scope="col" style={{ textAlign: "right" }}>
                          <span className="sr-only">Actions</span>
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {jobs.map((j) => {
                        const b = OUTCOME_BADGE[j.outcome];
                        return (
                          <tr
                            key={j.id}
                            data-job={j.id}
                            className={
                              "az-table__row--click" +
                              (selected.has(j.id) ? " gz-selected" : "") +
                              (cursor === j.id ? " gz-cursor" : "") +
                              (open?.id === j.id ? " gz-open" : "")
                            }
                            onClick={(e) => {
                              if (
                                (e.target as HTMLElement).closest(
                                  "button, a, label, input, [role=menu]",
                                )
                              )
                                return;
                              setCursor(j.id);
                              setOpen(j);
                            }}
                          >
                            <td>
                              <Checkbox
                                aria-label={`Select ${j.name}`}
                                checked={selected.has(j.id)}
                                onChange={() =>
                                  setSelected((s) => {
                                    const n = new Set(s);
                                    if (!n.delete(j.id)) n.add(j.id);
                                    return n;
                                  })
                                }
                              />
                            </td>
                            <td>
                              <button
                                type="button"
                                className="az-table__primary gz-namebtn"
                                onClick={() => setOpen(j)}
                              >
                                {j.name}
                              </button>
                              <small>
                                {j.category && (
                                  <span className="gz-chip">{j.category}</span>
                                )}
                                {j.marked_completed && (
                                  <>
                                    {j.category ? " · " : ""}
                                    marked as completed by hand
                                  </>
                                )}
                                {j.state === "failed" && j.reported_to && (
                                  <>
                                    {j.category ? " · " : ""}
                                    {j.reported_to} notified
                                  </>
                                )}
                              </small>
                            </td>
                            <td>
                              <Badge tone={b.tone} icon={b.icon}>
                                {b.label}
                              </Badge>
                            </td>
                            <td className="gz-mono gz-num">
                              {j.bytes <= 0
                                ? "—"
                                : j.downloaded_bytes > 0
                                  ? downloadedText(j.downloaded_bytes, j.bytes)
                                  : formatBytes(j.bytes)}
                            </td>
                            <td className="gz-mono gz-num gz-left">
                              {finishedText(j.updated_at)}
                            </td>
                            <td className="gz-mono gz-num">
                              {j.state === "cancelled"
                                ? "—"
                                : tookText(tookOf(j))}
                            </td>
                            <td className="gz-mono gz-output">
                              {outputText(j)}
                            </td>
                            <td style={{ textAlign: "right" }}>
                              <span className="gz-actions-cell">
                                {j.state === "failed" ? (
                                  <IconButton
                                    icon="rotate-ccw"
                                    label={`Retry ${j.name}`}
                                    onClick={() => void retry([j])}
                                  />
                                ) : (
                                  j.output_path && (
                                    <IconButton
                                      icon="folder-open"
                                      label={`Copy output path of ${j.name}`}
                                      onClick={() => copyPath(j)}
                                    />
                                  )
                                )}
                                <DropdownMenu
                                  align="end"
                                  trigger={
                                    <IconButton
                                      icon="ellipsis"
                                      label={`More actions for ${j.name}`}
                                      aria-haspopup="menu"
                                    />
                                  }
                                  items={menu(j)}
                                />
                              </span>
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              )}
              {total > 0 && (
                <div className="gz-histfoot">
                  <Pagination
                    page={page}
                    pageCount={pageCount}
                    total={total}
                    pageSize={PAGE}
                    onChange={setPage}
                  />
                </div>
              )}
            </section>
          )}
        </div>
        <div className="gz-histside">
          {open && (
            <Details
              job={open}
              onClose={() => setOpen(null)}
              onRetry={(j) => void retry([j])}
              onMarkCompleted={(j) => setMarking({ jobs: [j] })}
              onRemove={(j, files) => askRemove([j], files)}
              onChanged={() => void reload()}
            />
          )}
          <Retention onChange={setLimits} />
        </div>
      </div>

      {removal && (
        <Modal
          title={removal.title}
          onClose={() => setRemoval(null)}
          width={460}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setRemoval(null)}
              >
                Keep
              </Button>
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                disabled={removing}
                onClick={() => void confirmRemoval()}
              >
                {removal.deleteFiles
                  ? "Delete files and remove"
                  : "Remove from history"}
              </Button>
            </>
          }
        >
          <p style={{ margin: "0 0 14px", fontSize: 13 }}>{removal.text}</p>
          <Checkbox
            label="Also delete the files on disk"
            hint="The job's published output and its incomplete folder. Nothing else is touched."
            checked={removal.deleteFiles}
            onChange={(e) =>
              setRemoval({ ...removal, deleteFiles: e.target.checked })
            }
          />
        </Modal>
      )}
      {marking && (
        <Modal
          title={
            marking.jobs.length === 1
              ? "Mark this failed job as completed?"
              : `Mark ${marking.jobs.length} failed jobs as completed?`
          }
          onClose={() => setMarking(null)}
          width={460}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setMarking(null)}
              >
                Keep as failed
              </Button>
              <Button
                size="sm"
                icon="circle-check"
                onClick={() => void markCompleted(marking.jobs)}
              >
                Mark as completed
              </Button>
            </>
          }
        >
          <p style={{ margin: "0 0 10px", fontSize: 13 }}>
            {marking.jobs.length === 1
              ? marking.jobs[0]!.name
              : `${marking.jobs.length} jobs`}
          </p>
          <p style={{ margin: 0, fontSize: 13 }}>
            The job is reported as completed to the app that added it. Its files
            stay where they are and nothing is moved or deleted. No completion
            notification or integration action runs, since the download did not
            finish. The change is recorded in the audit log.
          </p>
        </Modal>
      )}
      {toasts}
    </>
  );
}

/** "the last 30 days" when the range ends today, else "12 Nov to 10 Dec". */
function rangeText(r: DateRange): string {
  const to = r.to ?? r.from;
  const days = spanDays(r);
  if (startOfDay(to).getTime() === startOfDay(new Date()).getTime())
    return days === 1 ? "today" : `the last ${days} days`;
  return days === 1
    ? dayLabel(r.from)
    : `${dayLabel(r.from)} to ${dayLabel(to)}`;
}
