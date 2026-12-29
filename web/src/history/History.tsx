import { factTexts, JobRowFacts } from "../queue/JobRowFacts.tsx";
import { isUserRole, useSession } from "../auth/session.ts";
import { OwnerChip, ownerChoices, ownerOptions } from "../ui/owner.tsx";
import { ProtocolBadge } from "../ui/ProtocolBadge.tsx";
import { ProtocolFilter } from "../ui/ProtocolFilter.tsx";
import { useHashParam } from "../router.ts";
import { asProtocol } from "../ui/protocols.ts";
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
import { formatBytes, formatFixed, formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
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
  failureTitle,
  finishedText,
  lastDays,
  outcomeBadge,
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
import { copyText } from "../clipboard";

const PAGE = 10;
const SEARCH_DEBOUNCE_MS = 250;
const DEFAULT_DAYS = 30;

const TABS = (): { id: Outcome | "all"; label: string }[] => [
  { id: "all", label: t("history.page.tab.all") },
  { id: "completed", label: t("history.model.outcome.completed") },
  { id: "failed", label: t("history.model.outcome.failed") },
  { id: "cancelled", label: t("history.model.outcome.cancelled") },
];

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

/** "the archive" or "history": where a removal takes the jobs from. */
const sourceOf = (archive: boolean) => (archive ? "archive" : "history");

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
const HEADS = (): {
  key: SortKey | null;
  label: string;
  align?: "right";
  width?: string;
}[] => [
  { key: "name", label: t("common.name"), width: "30%" },
  { key: "outcome", label: t("history.page.col.outcome") },
  { key: "size", label: t("history.page.col.size"), align: "right" },
  { key: "finished", label: t("history.page.col.finished") },
  { key: null, label: t("history.page.col.took"), align: "right" },
  { key: null, label: t("history.page.col.output"), width: "22%" },
];

export function History() {
  const { push, node: toasts } = useToasts();
  // The retention of the history is the admin's (GONZBD-ADR-20).
  const limited = isUserRole(useSession());
  const [view, setView] = useState<View>("history");
  const archive = view === "archive";
  const [tab, setTab] = useState<Outcome | "all">("all");
  const [search, setSearch] = useState("");
  const [q, setQ] = useState("");
  const [category, setCategory] = useState("");
  const [owner, setOwner] = useState("");
  // The protocol filter is in the address ("#/history?kind=torrent"), so a reload keeps it.
  const [kindParam, setKind] = useHashParam("kind");
  const kind = asProtocol(kindParam);
  const [code, setCode] = useState<FailureCode>("");
  // The Storage settings link here with ?not_imported=1.
  const [notImported, setNotImported] = useState(() =>
    /[?&]not_imported=(1|true)\b/.test(window.location.hash),
  );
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
    const timer = setTimeout(() => setQ(search.trim()), SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [search, q]);
  useEffect(
    () => setPage(1),
    [view, tab, q, category, owner, kind, code, notImported, range, sort],
  );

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
      owner,
      kind,
      code,
      notImported,
      archived: archive,
      ...bounds,
    }),
    [q, tab, category, owner, kind, code, notImported, bounds, archive],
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
  const filtered = !!(
    q ||
    category ||
    kind ||
    code ||
    notImported ||
    tab !== "all"
  );

  async function retry(js: HistoryJob[]) {
    const ids = js.filter((j) => j.state === "failed").map((j) => j.id);
    if (ids.length === 0) return;
    try {
      const res = await retryJobs(ids);
      if (res.failed > 0) {
        push({
          tone: "warn",
          title: t("history.page.retryPartial", {
            failed: res.failed,
            total: ids.length,
          }),
          body: res.results.find((r) => !r.ok)?.error,
        });
      }
      if (res.ok > 0)
        push({
          tone: "good",
          title: t("history.page.retried", { count: res.ok }),
          body: t("history.page.retriedBody"),
        });
    } catch (e) {
      push({
        tone: "bad",
        title: t("history.page.retryError"),
        body: message(e),
      });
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
          title: t("history.page.markPartial", {
            failed: res.failed,
            total: ids.length,
          }),
          body: res.results.find((r) => !r.ok)?.error,
        });
      if (res.ok > 0)
        push({
          tone: "good",
          title: t("history.page.marked", { count: res.ok }),
          body: t("history.page.markedBody"),
        });
    } catch (e) {
      push({
        tone: "bad",
        title: t("history.page.markError"),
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
          title: t("history.page.movePartial", {
            failed: res.failed,
            total: ids.length,
          }),
          body: res.results.find((r) => !r.ok)?.error,
        });
      if (res.ok > 0)
        push({
          tone: "good",
          title: toArchive
            ? t("history.page.movedToArchive", { count: res.ok })
            : t("history.page.movedBack", { count: res.ok }),
        });
    } catch (e) {
      push({
        tone: "bad",
        title: t("history.page.moveError"),
        body: message(e),
      });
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
        title: t("history.page.removed", {
          count: res.deleted,
          source: sourceOf(archive),
        }),
        body:
          res.failed.length > 0
            ? t("history.page.removeKept", {
                count: res.failed.length,
                error: res.failed[0]?.error ?? "",
              })
            : res.files_removed > 0
              ? t("history.page.removeFilesDeleted", {
                  count: res.files_removed,
                })
              : t("history.page.removeFilesKept"),
      });
      setOpen((o) =>
        o && "ids" in removal.target && removal.target.ids.includes(o.id)
          ? null
          : o,
      );
      setSelected(new Set());
    } catch (e) {
      push({
        tone: "bad",
        title: t("history.page.removeError"),
        body: message(e),
      });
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
          ? t("history.page.askRemoveOne", { source: sourceOf(archive) })
          : t("history.page.askRemoveMany", {
              count: js.length,
              source: sourceOf(archive),
            }),
      text:
        js.length === 1
          ? js[0]!.name
          : t("history.page.askRemoveManyText", {
              count: js.length,
              source: sourceOf(archive),
            }),
      deleteFiles,
    });
  }

  function askClearFailed() {
    const n = summary?.failed ?? 0;
    setRemoval({
      target: {
        filter: { ...filter, code: "", outcome: "failed" },
      },
      title: t("history.page.clearFailedTitle", { count: n }),
      text: t(
        kind
          ? "history.page.clearFailedTextProtocol"
          : q || category
            ? "history.page.clearFailedTextFiltered"
            : "history.page.clearFailedText",
        { range: rangeText(applied) },
      ),
      deleteFiles: false,
    });
  }

  function copyPath(j: HistoryJob) {
    void copyText(j.output_path).then(
      () =>
        push({
          tone: "good",
          title: t("history.page.pathCopied"),
          body: j.output_path,
        }),
      () =>
        push({
          tone: "warn",
          title: t("history.page.pathCopyFailed"),
          body: j.output_path,
        }),
    );
  }

  function menu(j: HistoryJob): MenuItem[] {
    const items: MenuItem[] = [
      {
        label: t("history.page.menu.openDetails"),
        icon: "file-text",
        onSelect: () => setOpen(j),
      },
    ];
    if (j.state === "failed")
      items.push({
        label: t("history.page.menu.retryDownload"),
        icon: "rotate-ccw",
        onSelect: () => void retry([j]),
      });
    if (j.state === "failed")
      items.push({
        label: t("history.page.menu.markCompleted"),
        icon: "circle-check",
        onSelect: () => setMarking({ jobs: [j] }),
      });
    items.push(
      j.archived
        ? {
            label: t("history.page.menu.moveBack"),
            icon: "history",
            onSelect: () => void moveArchive([j], false),
          }
        : {
            label: t("history.page.menu.moveToArchive"),
            icon: "archive",
            onSelect: () => void moveArchive([j], true),
          },
    );
    if (j.output_path)
      items.push({
        label: t("history.page.menu.copyPath"),
        icon: "copy",
        onSelect: () => copyPath(j),
      });
    items.push(
      { divider: true },
      {
        label: t("history.page.menu.removeFromHistory"),
        icon: "trash-2",
        onSelect: () => askRemove([j], false),
      },
      {
        label: t("history.page.menu.deleteAndRemove"),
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
  const showOwner = ownerChoices(list?.owners).length > 0;
  const catOptions = [
    { value: "", label: t("history.page.allCategories") },
    ...categories.map((c) => ({ value: c.name, label: c.name })),
  ];
  const codeOptions = [
    { value: "", label: t("history.page.anyReason") },
    ...FAILURE_CODES.map((c) => ({ value: c, label: failureTitle(c) })),
  ];
  const importOptions = [
    { value: "", label: t("history.page.import.any") },
    { value: "not_imported", label: t("history.page.import.notImported") },
  ];
  const tabs = TABS().map((tab) => ({
    ...tab,
    count:
      tab.id === "all"
        ? (summary?.total ?? 0)
        : (summary?.[tab.id as "completed" | "failed" | "cancelled"] ?? 0),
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
        eyebrow={t("history.page.eyebrow")}
        title={t("history.page.title")}
        sub={
          summary
            ? archive
              ? t("history.page.subArchive", { count: summary.total })
              : t("history.page.subHistory", {
                  count: summary.total,
                  range: rangeText(applied),
                })
            : t("history.page.loading")
        }
        actions={
          <>
            <SegmentedControl
              aria-label={t("history.page.view.aria")}
              value={view}
              onChange={(v) => {
                setView(v as View);
                setSelected(new Set());
                setOpen(null);
              }}
              options={[
                { value: "history", label: t("history.page.title") },
                { value: "archive", label: t("history.page.view.archive") },
              ]}
            />
            {!archive && <DateRangePicker value={range} onChange={setRange} />}
            <a
              className="az-btn az-btn--secondary az-btn--sm"
              href={exportUrl({ ...filter, sort })}
              download="gonzo-history.csv"
            >
              <Icon name="file-down" size={13} />
              {t("history.page.exportCsv")}
            </a>
            {!archive && (
              <Button
                variant="secondary"
                size="sm"
                icon="trash-2"
                disabled={failed === 0}
                onClick={askClearFailed}
              >
                {t("history.page.clearFailed")}
              </Button>
            )}
          </>
        }
      />
      {archive && limits?.history_keep_deleted === false && (
        <Alert tone="info" title={t("history.page.archiveOffTitle")}>
          {t("history.page.archiveOffBody")}
          {(limits.history_archive_days ?? 0) === 0
            ? t("history.page.archiveOffNoAge")
            : t("history.page.archiveOffAge", {
                days: limits.history_archive_days ?? 0,
              })}
        </Alert>
      )}
      {error && (
        <Alert tone="bad" title={t("history.page.loadError")}>
          {error}
        </Alert>
      )}

      <div className="gz-cards4">
        <StatCard
          label={t("history.model.outcome.completed")}
          value={formatNumber(summary?.completed ?? 0)}
          icon="circle-check"
          sub={
            summary && summary.completed + summary.failed > 0
              ? t("history.page.success", {
                  rate: formatFixed(summary.success_rate, 1),
                })
              : t("history.page.noFinished")
          }
          trend={trend.length > 1 ? trend : undefined}
        />
        <StatCard
          label={t("history.model.outcome.failed")}
          value={formatNumber(failed)}
          icon="circle-x"
          delta={
            prev
              ? {
                  value: `${failed - prev.failed > 0 ? "+" : failed === prev.failed ? "±" : "−"}${formatNumber(Math.abs(failed - prev.failed))}`,
                  direction: failed > prev.failed ? "down" : "up",
                }
              : undefined
          }
          sub={
            prev
              ? t("history.page.vsPrevious", { days })
              : t("history.page.inRange")
          }
        />
        <StatCard
          label={t("history.page.median")}
          value={median.value}
          unit={median.unit}
          icon="timer"
          sub={
            summary && summary.completed > 0
              ? t("history.page.medianSub", {
                  download: shortDuration(summary.median_download_seconds),
                  post: shortDuration(summary.median_postprocess_seconds),
                })
              : t("history.page.noCompleted")
          }
        />
        <StatCard
          label={t("history.page.delivered")}
          value={delivered.value}
          unit={delivered.unit}
          icon="hard-drive"
          sub={
            summary && summary.bytes_per_day > 0
              ? t("history.page.perDay", {
                  size: formatBytes(summary.bytes_per_day),
                })
              : t("history.page.completedJobs")
          }
        />
      </div>

      <div className="gz-histcols">
        <div className="gz-histmain">
          {!loaded && (
            <LoadingBlock
              label={t("history.page.loading")}
              cards={0}
              rows={5}
            />
          )}
          {empty && (
            <section className="az-card gz-panel">
              <EmptyState
                icon="history"
                title={
                  archive
                    ? t("history.page.emptyArchiveTitle")
                    : t("history.page.emptyTitle")
                }
                description={
                  archive
                    ? t("history.page.emptyArchiveBody")
                    : t("history.page.emptyBody")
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
                {archive
                  ? t("history.page.archivedJobs")
                  : t("history.page.finishedJobs")}{" "}
                {formatNumber(summary?.total ?? total)}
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
                        archive
                          ? t("history.page.searchArchive")
                          : t("history.page.searchHistory")
                      }
                      aria-label={
                        archive
                          ? t("history.page.searchArchive")
                          : t("history.page.searchHistory")
                      }
                      value={search}
                      onChange={(e) => setSearch(e.target.value)}
                    />
                  </div>
                  <div style={{ width: 140 }}>
                    <Select
                      size="sm"
                      options={catOptions}
                      aria-label={t("history.page.category.aria")}
                      value={category}
                      onChange={(e) => setCategory(e.target.value)}
                    />
                  </div>
                  {ownerChoices(list?.owners).length > 0 && (
                    <div style={{ width: 140 }}>
                      <Select
                        size="sm"
                        options={ownerOptions(list?.owners)}
                        aria-label={t("common.owner.filter")}
                        value={owner}
                        onChange={(e) => setOwner(e.target.value)}
                      />
                    </div>
                  )}
                  <ProtocolFilter value={kind} onChange={setKind} />
                  <div style={{ width: 190 }}>
                    <Select
                      size="sm"
                      options={codeOptions}
                      aria-label={t("history.page.failureReason.aria")}
                      value={code}
                      onChange={(e) => setCode(e.target.value as FailureCode)}
                    />
                  </div>
                  <div style={{ width: 150 }}>
                    <Select
                      size="sm"
                      options={importOptions}
                      aria-label={t("history.page.import.aria")}
                      value={notImported ? "not_imported" : ""}
                      onChange={(e) =>
                        setNotImported(e.target.value === "not_imported")
                      }
                    />
                  </div>
                </div>
              </div>
              {picked.length > 0 && (
                <div
                  className="gz-bulk"
                  role="toolbar"
                  aria-label={t("history.page.bulk.aria")}
                >
                  <b>{t("history.page.selected", { count: picked.length })}</b>
                  <span style={{ flex: "1 1 auto" }} />
                  <Button
                    variant="secondary"
                    size="sm"
                    icon="rotate-ccw"
                    disabled={pickedFailed.length === 0}
                    title={
                      pickedFailed.length === 0
                        ? t("history.page.onlyFailedRetry")
                        : undefined
                    }
                    onClick={() => void retry(pickedFailed)}
                  >
                    {pickedFailed.length > 0
                      ? t("history.page.retryCount", {
                          count: pickedFailed.length,
                        })
                      : t("common.retry")}
                  </Button>
                  {!archive && (
                    <Button
                      variant="secondary"
                      size="sm"
                      icon="circle-check"
                      disabled={pickedFailed.length === 0}
                      title={
                        pickedFailed.length === 0
                          ? t("history.page.onlyFailedMark")
                          : undefined
                      }
                      onClick={() => setMarking({ jobs: pickedFailed })}
                    >
                      {pickedFailed.length > 0
                        ? t("history.page.markCount", {
                            count: pickedFailed.length,
                          })
                        : t("history.page.mark")}
                    </Button>
                  )}
                  <Button
                    variant="secondary"
                    size="sm"
                    icon={archive ? "history" : "archive"}
                    onClick={() => void moveArchive(picked, !archive)}
                  >
                    {archive
                      ? t("history.page.menu.moveBack")
                      : t("history.page.menu.moveToArchive")}
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    icon="trash-2"
                    onClick={() => askRemove(picked, false)}
                  >
                    {archive
                      ? t("history.page.removeFromArchive")
                      : t("history.page.removeFromHistory")}
                  </Button>
                  <Button
                    variant="danger"
                    size="sm"
                    icon="trash-2"
                    onClick={() => askRemove(picked, true)}
                  >
                    {t("history.page.deleteFiles")}
                  </Button>
                </div>
              )}
              {jobs.length === 0 ? (
                <p className="gz-none">
                  {filtered || summary?.total
                    ? t("history.page.noMatch")
                    : archive
                      ? t("history.page.nothingArchived")
                      : t("history.page.nothingInRange")}
                </p>
              ) : (
                <div className="gz-scroll">
                  <table
                    className="az-table gz-t gz-histtable"
                    style={{ width: "100%" }}
                  >
                    <caption className="sr-only">
                      {t("history.page.finishedJobs")}
                    </caption>
                    <thead>
                      <tr>
                        <th scope="col" style={{ width: "4%" }}>
                          <Checkbox
                            aria-label={t("history.page.selectAll")}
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
                        {HEADS().map((h) => (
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
                          <span className="sr-only">
                            {t("history.page.col.actions")}
                          </span>
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {jobs.map((j) => {
                        const b = outcomeBadge(j.outcome);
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
                                aria-label={t("history.page.select", {
                                  name: j.name,
                                })}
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
                                <ProtocolBadge kind={j.source_kind} />{" "}
                                {j.category && (
                                  <span className="gz-chip">{j.category}</span>
                                )}
                                {showOwner && <OwnerChip job={j} />}
                                <JobRowFacts
                                  facts={j.facts}
                                  lead={!!j.category || showOwner}
                                />
                                {j.marked_completed && (
                                  <>
                                    {j.category ||
                                    showOwner ||
                                    factTexts(j.facts).length > 0
                                      ? " · "
                                      : ""}
                                    {t("history.page.markedByHand")}
                                  </>
                                )}
                                {j.state === "failed" && j.reported_to && (
                                  <>
                                    {j.category ||
                                    showOwner ||
                                    factTexts(j.facts).length > 0
                                      ? " · "
                                      : ""}
                                    {t("history.page.notified", {
                                      app: j.reported_to,
                                    })}
                                  </>
                                )}
                              </small>
                            </td>
                            <td>
                              <Badge tone={b.tone} icon={b.icon}>
                                {b.label}
                              </Badge>
                              {j.not_imported && (
                                <div
                                  style={{ marginTop: 4 }}
                                  title={t("history.page.notImportedHint", {
                                    path: j.output_path,
                                  })}
                                >
                                  <Badge tone="warn" icon="folder-x">
                                    {t("history.page.notImportedBadge", {
                                      size: formatBytes(j.bytes),
                                    })}
                                  </Badge>
                                </div>
                              )}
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
                                    label={t("history.page.retryRow", {
                                      name: j.name,
                                    })}
                                    onClick={() => void retry([j])}
                                  />
                                ) : (
                                  j.output_path && (
                                    <IconButton
                                      icon="folder-open"
                                      label={t("history.page.copyPathRow", {
                                        name: j.name,
                                      })}
                                      onClick={() => copyPath(j)}
                                    />
                                  )
                                )}
                                <DropdownMenu
                                  align="end"
                                  trigger={
                                    <IconButton
                                      icon="ellipsis"
                                      label={t("history.page.moreActions", {
                                        name: j.name,
                                      })}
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
          {!limited && <Retention onChange={setLimits} />}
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
                {t("history.page.keep")}
              </Button>
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                disabled={removing}
                onClick={() => void confirmRemoval()}
              >
                {removal.deleteFiles
                  ? t("history.page.deleteAndRemove")
                  : t("history.page.removeFromHistory")}
              </Button>
            </>
          }
        >
          <p style={{ margin: "0 0 14px", fontSize: 13 }}>{removal.text}</p>
          <Checkbox
            label={t("history.page.alsoDelete")}
            hint={t("history.page.alsoDelete.hint")}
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
              ? t("history.page.markTitleOne")
              : t("history.page.markTitleMany", {
                  count: marking.jobs.length,
                })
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
                {t("history.page.keepFailed")}
              </Button>
              <Button
                size="sm"
                icon="circle-check"
                onClick={() => void markCompleted(marking.jobs)}
              >
                {t("history.details.markCompleted")}
              </Button>
            </>
          }
        >
          <p style={{ margin: "0 0 10px", fontSize: 13 }}>
            {marking.jobs.length === 1
              ? marking.jobs[0]!.name
              : t("history.page.markJobs", { count: marking.jobs.length })}
          </p>
          <p style={{ margin: 0, fontSize: 13 }}>
            {t("history.page.markBody")}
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
    return days === 1
      ? t("history.page.range.today")
      : t("history.page.range.lastDays", { days });
  return days === 1
    ? dayLabel(r.from)
    : t("history.page.range.span", {
        from: dayLabel(r.from),
        to: dayLabel(to),
      });
}
