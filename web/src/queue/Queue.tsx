import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Category, Job, Status } from "../api/types.ts";
import {
  Alert,
  Button,
  Checkbox,
  DropdownMenu,
  EmptyState,
  Input,
  Modal,
  Pagination,
  SegmentedControl,
  Select,
  Switch,
  Tabs,
  type MenuItem,
} from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import {
  formatBytes,
  formatClock,
  formatDate,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { limitPresets } from "../shell/limit.tsx";
import { DEFAULT_UNIT, type SpeedMode } from "../settings/units.ts";
import { navigate } from "../router.ts";
import { pasteKey } from "../shell/incoming.ts";
import { useNextChange } from "../scheduler/hooks.ts";
import { nextRuleParts } from "../scheduler/model.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { PAUSE_PRESETS } from "../shell/pause.tsx";
import { EmptyQueue, LoadingBlock } from "../states/States.tsx";
import {
  fetchFailed,
  fetchStatus,
  moveJob,
  pauseForMinutes,
  putStatus,
} from "./actions.ts";
import { Explanation } from "./Explanation.tsx";
import { QueueDiskFull } from "./QueueDiskFull.tsx";
import { groupCount, statesOf, STATE_LABEL, type StateGroup } from "./model.ts";
import {
  fetchLineSpeed,
  fetchQueueOrder,
  importFolder,
  parseLimit,
  PLACEMENTS,
  putQueueOrder,
  smallText,
  type ImportFolderResult,
  type LineSpeed,
  type QueueOrder,
} from "./order.ts";
import { QueueTable } from "./QueueTable.tsx";
import { useQueueActions } from "./useQueueActions.tsx";
import { useQueueData } from "./useQueueData.ts";
import "./queue.css";
import { PathInput } from "../ui/PathInput.tsx";

const PAGE = 50;

const TABS: { id: string; label: string; groups: StateGroup[] }[] = [
  { id: "all", label: "All", groups: [] },
  { id: "downloading", label: "Downloading", groups: ["downloading"] },
  {
    id: "postprocessing",
    label: "Post-processing",
    groups: ["postprocessing"],
  },
  { id: "queued", label: "Queued", groups: ["queued"] },
  { id: "paused", label: "Paused", groups: ["paused"] },
  { id: "attention", label: "Needs attention", groups: ["attention"] },
];

const SORTS = [
  { value: "position", label: "Queue order" },
  { value: "-priority", label: "Priority, high first" },
  { value: "name", label: "Name, A to Z" },
  { value: "-size", label: "Size, largest first" },
  { value: "size", label: "Size, smallest first" },
  { value: "-added", label: "Newest first" },
  { value: "added", label: "Oldest first" },
  { value: "-progress", label: "Most complete first" },
  { value: "eta", label: "ETA, soonest first" },
];

/** The segments of the speed limit control: the presets of the chosen unit, the last one carrying the unit. */
function limitOptions(mode: SpeedMode) {
  const presets = limitPresets(mode);
  return [
    { value: "off", label: "Off" },
    ...presets.map((p, i) => ({
      value: String(p.bytes),
      label:
        i < presets.length - 1
          ? String(p.amount)
          : mode === "bits" && p.amount >= 1000
            ? `${p.amount / 1000} Gbit/s`
            : p.label,
    })),
    { value: "custom", label: "Custom" },
  ];
}

const hhmm = formatClock;

/** The next 06:00 local time, for the pause menu's "Until 06:00". */
function nextSix(now = new Date()): Date {
  const d = new Date(now);
  d.setHours(6, 0, 0, 0);
  if (d.getTime() <= now.getTime()) d.setDate(d.getDate() + 1);
  return d;
}

const typing = (t: EventTarget | null) => {
  const el = t as HTMLElement | null;
  return (
    !!el?.tagName &&
    (el.isContentEditable ||
      ["INPUT", "TEXTAREA", "SELECT", "BUTTON", "A"].includes(el.tagName))
  );
};

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

export function Queue() {
  const live = useLive();
  const [tab, setTab] = useState("all");
  const [search, setSearch] = useState("");
  const [q, setQ] = useState("");
  const [category, setCategory] = useState("");
  const [sort, setSort] = useState("position");
  const [compact, setCompact] = useState(false);
  const [page, setPage] = useState(1);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [cursor, setCursor] = useState<string | null>(null);
  const [categories, setCategories] = useState<Category[]>([]);
  const [status, setStatus] = useState<Status | null>(null);
  const [statusError, setStatusError] = useState("");
  const [customLimit, setCustomLimit] = useState("");
  const [limitError, setLimitError] = useState("");
  const [failed, setFailed] = useState<Job[]>([]);
  const [notice, setNotice] = useState("");
  const [order, setOrder] = useState<QueueOrder | null>(null);
  const [orderError, setOrderError] = useState("");
  const [line, setLine] = useState<LineSpeed | null>(null);
  const [importing, setImporting] = useState(false);

  // The search box feeds the query after a short pause in typing.
  useEffect(() => {
    const t = setTimeout(() => setQ(search.trim()), 250);
    return () => clearTimeout(t);
  }, [search]);
  useEffect(() => setPage(1), [tab, q, category, sort]);

  const groups = TABS.find((t) => t.id === tab)?.groups ?? [];
  const query = useMemo(
    () => ({
      limit: PAGE,
      offset: (page - 1) * PAGE,
      q: q || undefined,
      category: category || undefined,
      states: groups.length ? statesOf(groups) : undefined,
      sort,
    }),
    [page, q, category, sort, groups],
  );
  const { list, summary, error, loaded, reload } = useQueueData(query);
  const actions = useQueueActions(reload, () => setSelected(new Set()));
  const jobs = useMemo(() => list?.jobs ?? [], [list]);
  const total = list?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / PAGE));

  // Drop selections of jobs that left the queue.
  useEffect(() => {
    if (!list) return;
    setSelected((s) => {
      const ids = new Set(jobs.map((j) => j.id));
      const next = new Set([...s].filter((i) => ids.has(i)));
      return next.size === s.size ? s : next;
    });
  }, [list, jobs]);
  useEffect(() => {
    if (page > pageCount) setPage(pageCount);
  }, [page, pageCount]);

  useEffect(() => {
    api<{ categories: Category[] }>("/api/v1/categories").then(
      (c) => setCategories(c.categories ?? []),
      () => undefined,
    );
  }, []);

  const loadStatus = useCallback(() => {
    fetchStatus().then(setStatus, () => undefined);
  }, []);
  useEffect(loadStatus, [
    loadStatus,
    live.refetchTick,
    live.stream.scheduleTick,
  ]);
  const streamStatus = live.stream.status;
  useEffect(() => {
    if (streamStatus) setStatus(streamStatus);
  }, [streamStatus]);

  useEffect(() => {
    fetchQueueOrder().then(setOrder, () => undefined);
  }, []);
  // The measured line speed moves slowly; a status change is the moment to look again.
  const statusTick = status?.bandwidth_percent ?? -1;
  useEffect(() => {
    fetchLineSpeed().then(setLine, () => undefined);
  }, [statusTick, live.refetchTick, live.stream.scheduleTick]);

  async function changeOrder(update: Partial<QueueOrder>) {
    setOrderError("");
    try {
      setOrder(await putQueueOrder(update));
    } catch (e) {
      setOrderError(message(e));
    }
  }

  const loadFailed = useCallback(() => {
    fetchFailed(10).then(
      (f) => setFailed(f.jobs ?? []),
      () => undefined,
    );
  }, []);
  useEffect(loadFailed, [loadFailed, live.refetchTick, total]);

  async function changeStatus(update: Partial<Status>) {
    setStatusError("");
    try {
      setStatus(await putStatus(update));
    } catch (e) {
      setStatusError(message(e));
    }
  }

  const { next: nextRule, timezone: ruleZone } = useNextChange();
  const nextRuleText = nextRule ? nextRuleParts(nextRule, ruleZone) : null;
  const limit = status?.bandwidth_limit ?? 0;
  const limitPct = status?.bandwidth_percent ?? 0;
  const mode = useSpeedMode();
  const limits = limitOptions(mode);
  const preset =
    limitPct > 0
      ? "custom"
      : limit === 0
        ? "off"
        : limits.some((o) => o.value === String(limit))
          ? String(limit)
          : "custom";
  const [limitMode, setLimitMode] = useState<string | null>(null);
  const limitValue = limitMode ?? preset;
  useEffect(() => setLimitMode(null), [limit, limitPct]);

  function pickLimit(v: string) {
    setLimitError("");
    if (v === "custom") {
      setLimitMode("custom");
      return;
    }
    void changeStatus({ bandwidth_limit: v === "off" ? 0 : Number(v) });
  }
  function applyCustom() {
    const v = parseLimit(customLimit);
    if (!v) {
      setLimitError(
        `Enter a speed in ${DEFAULT_UNIT[mode]}, for example ${mode === "bits" ? 300 : 75}, or a percentage of the line speed, for example 60%`,
      );
      return;
    }
    setLimitError("");
    void changeStatus(
      "percent" in v
        ? { bandwidth_percent: v.percent }
        : { bandwidth_limit: v.bytes },
    );
  }

  const paused = status?.downloads_paused ?? false;
  const pauseItems: MenuItem[] = [
    { heading: "Pause" },
    paused
      ? {
          label: "Resume downloads",
          icon: "play",
          onSelect: () => void changeStatus({ downloads_paused: false }),
        }
      : {
          label: "Downloads only",
          icon: "pause",
          onSelect: () => void changeStatus({ downloads_paused: true }),
        },
    status?.postprocessing_paused
      ? {
          label: "Resume post-processing",
          icon: "play",
          onSelect: () => void changeStatus({ postprocessing_paused: false }),
        }
      : {
          label: "Post-processing only",
          icon: "wrench",
          onSelect: () => void changeStatus({ postprocessing_paused: true }),
        },
    {
      label: "Everything",
      icon: "circle-pause",
      onSelect: () =>
        void changeStatus({
          downloads_paused: true,
          postprocessing_paused: true,
        }),
    },
    { divider: true },
    { heading: "For" },
    ...PAUSE_PRESETS.map((p) => ({
      label: p.label,
      icon: "timer",
      kbd: p.kbd,
      onSelect: () =>
        void pauseForMinutes(p.minutes).then(setStatus, (e: unknown) =>
          setStatusError(message(e)),
        ),
    })),
    {
      label: `Until ${hhmm(nextSix())}`,
      icon: "moon",
      onSelect: () => {
        const mins = Math.ceil((nextSix().getTime() - Date.now()) / 60000);
        void pauseForMinutes(mins).then(setStatus, (e: unknown) =>
          setStatusError(message(e)),
        );
      },
    },
  ];

  const picked = jobs.filter((j) => selected.has(j.id));
  const ids = picked.map((j) => j.id);

  // Keyboard: J/K move a cursor, X selects, Space pauses, Delete removes, Enter opens.
  const keys = useRef<(e: KeyboardEvent) => void>(() => undefined);
  keys.current = (e) => {
    if (
      typing(e.target) &&
      !(e.target as HTMLElement).closest?.("tr[data-job]")
    )
      return;
    if ((e.target as HTMLElement)?.closest?.('[role="dialog"], [role="menu"]'))
      return;
    const mod = e.metaKey || e.ctrlKey;
    const k = e.key.length === 1 ? e.key.toLowerCase() : e.key;
    const idx = jobs.findIndex((j) => j.id === cursor);
    const cur = jobs[idx];
    const onControl = typing(e.target);
    if (mod && k === "a" && !onControl) {
      e.preventDefault();
      setSelected(new Set(jobs.map((j) => j.id)));
    } else if (mod && k === "ArrowUp" && ids.length) {
      e.preventDefault();
      void actions.bulk(ids, "move_top");
    } else if (
      e.altKey &&
      (k === "ArrowUp" || k === "ArrowDown") &&
      picked.length &&
      sort === "position"
    ) {
      e.preventDefault();
      const up = k === "ArrowUp";
      const ordered = [...picked].sort((a, b) =>
        up ? a.position - b.position : b.position - a.position,
      );
      void (async () => {
        for (const j of ordered) {
          const to = up ? j.position - 1 : j.position + 1;
          if (to >= 0 && to < total)
            await moveJob(j.id, to).catch(() => undefined);
        }
        await reload();
      })();
    } else if (e.metaKey || e.ctrlKey || e.altKey) {
      return;
    } else if (k === "j" || k === "k") {
      e.preventDefault();
      const next = Math.min(
        jobs.length - 1,
        Math.max(0, idx + (k === "j" ? 1 : idx < 0 ? 0 : -1)),
      );
      const job = jobs[next];
      if (job) {
        setCursor(job.id);
        document
          .querySelector(`tr[data-job="${CSS.escape(job.id)}"]`)
          ?.scrollIntoView?.({ block: "nearest" });
      }
    } else if (k === "x" && cur) {
      const n = new Set(selected);
      if (!n.delete(cur.id)) n.add(cur.id);
      setSelected(n);
    } else if (k === " " && !onControl && picked.length) {
      e.preventDefault();
      const allPaused = picked.every((j) => j.state === "paused");
      void actions.bulk(ids, allPaused ? "resume" : "pause");
    } else if (k === " " && !onControl && cur) {
      // Nothing selected: Space opens the row under the cursor, as in history.
      e.preventDefault();
      navigate("job", cur.id);
    } else if (
      (k === "Backspace" || k === "Delete") &&
      !onControl &&
      picked.length
    ) {
      e.preventDefault();
      actions.askRemove(picked);
    } else if (k === "Enter" && !onControl && cur) {
      navigate("job", cur.id);
    }
  };
  useEffect(() => {
    const on = (e: KeyboardEvent) => keys.current(e);
    window.addEventListener("keydown", on);
    return () => window.removeEventListener("keydown", on);
  }, []);

  const counts = summary?.counts;
  const tabs = TABS.map((t) => ({
    id: t.id,
    label: t.label,
    count:
      t.id === "all" ? (summary?.total ?? 0) : groupCount(counts, t.groups),
  }));
  const catOptions = [
    { value: "", label: "All categories" },
    ...categories.map((c) => ({ value: c.name, label: c.name })),
  ];
  const empty = loaded && !error && (summary?.total ?? total) === 0;
  const finish = summary?.finish_at ? hhmm(summary.finish_at) : null;
  const sub = summary
    ? `${summary.total} ${summary.total === 1 ? "job" : "jobs"} · ${formatBytes(summary.bytes_remaining)} remaining · ${summary.active_downloads} active · drag to reorder, or select to act on several`
    : "Loading the queue…";

  const bulkBar = (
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
        icon="pause"
        onClick={() => void actions.bulk(ids, "pause")}
      >
        Pause
      </Button>
      <Button
        variant="secondary"
        size="sm"
        icon="play"
        onClick={() => void actions.bulk(ids, "resume")}
      >
        Resume
      </Button>
      <DropdownMenu
        trigger={
          <Button
            variant="secondary"
            size="sm"
            icon="arrow-up-down"
            aria-haspopup="menu"
          >
            Priority
          </Button>
        }
        items={[-1, 0, 1, 2].map((p) => ({
          label: ["Low", "Normal", "High", "Force"][p + 1],
          onSelect: () => void actions.bulk(ids, "priority", { value: p }),
        }))}
      />
      <DropdownMenu
        trigger={
          <Button variant="secondary" size="sm" icon="tag" aria-haspopup="menu">
            Category
          </Button>
        }
        items={categories.map((c) => ({
          label: c.name,
          onSelect: () => void actions.bulk(ids, "category", { value: c.name }),
        }))}
      />
      <Button
        variant="secondary"
        size="sm"
        icon="chevrons-up"
        onClick={() => void actions.bulk(ids, "move_top")}
      >
        Move to top
      </Button>
      <Button
        variant="secondary"
        size="sm"
        icon="chevrons-down"
        onClick={() => void actions.bulk(ids, "move_bottom")}
      >
        Move to bottom
      </Button>
      <Button
        variant="danger"
        size="sm"
        icon="trash-2"
        onClick={() => actions.askRemove(picked)}
      >
        Remove
      </Button>
    </div>
  );

  return (
    <>
      <PageHead
        eyebrow="Download client"
        title="Queue"
        sub={sub}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="upload"
              onClick={() => setImporting(true)}
            >
              Import NZB folder
            </Button>
            <DropdownMenu
              align="end"
              trigger={
                <Button
                  variant="secondary"
                  size="sm"
                  icon="pause"
                  iconRight="chevron-down"
                  aria-haspopup="menu"
                >
                  Pause
                </Button>
              }
              items={pauseItems}
            />
            <Button size="sm" icon="plus" onClick={() => navigate("add")}>
              Add NZB
            </Button>
          </>
        }
      />
      {notice && <Alert tone="good" title={notice} />}
      {orderError && (
        <Alert tone="bad" title="Could not change the queue order">
          {orderError}
        </Alert>
      )}
      {statusError && (
        <Alert tone="bad" title="Could not change the setting">
          {statusError}
        </Alert>
      )}
      {error && (
        <Alert tone="bad" title="Could not load the queue">
          {error}
        </Alert>
      )}
      {summary?.next_blocked?.reason === "required_server_down" && (
        <Alert
          tone="warn"
          title="Downloads are paused: a required server is unreachable"
        >
          {summary.next_blocked.detail}
        </Alert>
      )}
      <QueueDiskFull onStatus={setStatus} />

      <div className="gz-cards3">
        <section className="az-card gz-panel" aria-labelledby="q-downloading">
          <div>
            <h2 id="q-downloading" className="gz-panel__title">
              Downloading
            </h2>
            <p className="gz-panel__sub">
              {status?.pause_until
                ? `Paused until ${hhmm(status.pause_until)}`
                : "Switch the two stages on or off"}
            </p>
          </div>
          <Switch
            label="Download new articles"
            hint="Paused jobs keep their place"
            labelPosition="end"
            checked={!paused}
            disabled={!status}
            onChange={(e) =>
              void changeStatus({ downloads_paused: !e.target.checked })
            }
          />
          <Switch
            label="Post-processing"
            hint="Verify, repair and extract"
            labelPosition="end"
            checked={!(status?.postprocessing_paused ?? false)}
            disabled={!status}
            onChange={(e) =>
              void changeStatus({ postprocessing_paused: !e.target.checked })
            }
          />
        </section>

        <section className="az-card gz-panel" aria-labelledby="q-limit">
          <div>
            <h2 id="q-limit" className="gz-panel__title">
              Speed limit
            </h2>
            <p className="gz-panel__sub">
              {status?.limit_until
                ? `Held until ${hhmm(status.limit_until)}, then the previous limit returns`
                : limitPct > 0
                  ? line?.measured
                    ? `Applies now: ${limitPct}% of the line speed, ${formatSpeed(limit)}`
                    : `${limitPct}% of the line speed; none is measured yet, so this does nothing for now`
                  : status?.limit_source === "rule"
                    ? "Set by a schedule rule; a change here overrides it until the next rule"
                    : limit > 0
                      ? `Applies now: ${formatSpeed(limit)}`
                      : "Applies now; no limit is set"}
            </p>
          </div>
          <SegmentedControl
            options={limits}
            value={limitValue}
            onChange={pickLimit}
            mono
            block
            aria-label="Speed limit"
          />
          {limitValue === "custom" && (
            <form
              className="gz-limit-form"
              onSubmit={(e) => {
                e.preventDefault();
                applyCustom();
              }}
            >
              <Input
                size="sm"
                mono
                label="Custom limit"
                placeholder={`e.g. ${mode === "bits" ? "300 Mbit/s" : "75 MiB/s"} or 60%`}
                hint={`Any ${DEFAULT_UNIT[mode]} value, or a % of the measured line speed`}
                error={limitError || undefined}
                value={customLimit}
                onChange={(e) => setCustomLimit(e.target.value)}
              />
              <Button size="sm" type="submit">
                Set limit
              </Button>
            </form>
          )}
          {nextRuleText && (
            <p className="gz-nextrule">
              {nextRule?.kind === "end" ? "Next change: " : "Next rule: "}
              <b>{nextRuleText.name}</b> {nextRuleText.rest}
            </p>
          )}
        </section>

        <section className="az-card gz-panel" aria-labelledby="q-order">
          <div>
            <h2 id="q-order" className="gz-panel__title">
              Queue order
            </h2>
            <p className="gz-panel__sub">How new jobs are placed</p>
          </div>
          <Select
            label="New jobs go"
            options={PLACEMENTS}
            value={order?.placement ?? "priority"}
            disabled={!order}
            onChange={(e) =>
              void changeOrder({
                placement: e.target.value as QueueOrder["placement"],
              })
            }
          />
          <Checkbox
            label={`Start small jobs first when they finish in under ${smallText(order?.small_seconds ?? 60)}`}
            checked={order?.small_first ?? false}
            disabled={!order}
            hint={
              order?.small_first && line && !line.measured
                ? "Waits for a measured line speed; none yet"
                : undefined
            }
            onChange={(e) =>
              void changeOrder({ small_first: e.target.checked })
            }
          />
        </section>
      </div>

      {!loaded && (
        <LoadingBlock label="Loading the queue…" cards={0} rows={5} />
      )}
      {loaded && empty && (
        <section className="az-card gz-panel">
          <EmptyQueue onAdd={() => navigate("add")} />
        </section>
      )}
      {loaded && !empty && (
        <section className="az-card gz-tablecard" aria-labelledby="downloads-h">
          <h2 id="downloads-h" className="sr-only">
            Downloads {summary?.total ?? total}
          </h2>
          <div className="gz-toolbar">
            <Tabs items={tabs} value={tab} onChange={setTab} />
            <div className="gz-filters">
              <div style={{ width: 220 }}>
                <Input
                  size="sm"
                  icon="search"
                  type="search"
                  placeholder="Name, category or job id"
                  aria-label="Search queue"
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
              <div style={{ width: 170 }}>
                <Select
                  size="sm"
                  options={SORTS}
                  aria-label="Sort by"
                  value={sort}
                  onChange={(e) => setSort(e.target.value)}
                />
              </div>
              <SegmentedControl
                options={[
                  { value: "comfy", icon: "rows-3", label: "Comfortable" },
                  { value: "compact", icon: "list", label: "Compact" },
                ]}
                value={compact ? "compact" : "comfy"}
                onChange={(v) => setCompact(v === "compact")}
                aria-label="Row density"
              />
            </div>
          </div>
          {/* Also above the table: a keyboard user would otherwise Tab through
              every action of 50 rows to reach the pager. */}
          {total > PAGE && (
            <div className="gz-pager-top">
              <Pagination
                page={page}
                pageCount={pageCount}
                total={total}
                pageSize={PAGE}
                onChange={setPage}
              />
            </div>
          )}
          {picked.length > 0 && bulkBar}
          {jobs.length === 0 ? (
            <p className="gz-none">No jobs match these filters.</p>
          ) : (
            <QueueTable
              jobs={jobs}
              variant="queue"
              compact={compact}
              selected={selected}
              onSelectedChange={setSelected}
              cursor={cursor}
              progress={live.stream.progress}
              actions={actions}
              sortable={sort === "position"}
              caption="Jobs in the queue"
            />
          )}
          <div className="gz-foot">
            <span>
              Totals:{" "}
              <b className="gz-mono">
                {formatBytes(summary?.bytes_remaining ?? 0)}
              </b>{" "}
              left ·{" "}
              <b className="gz-mono">{formatSpeed(summary?.speed ?? 0)}</b>
              {finish && (
                <>
                  {" "}
                  · all done around <b className="gz-mono">{finish}</b>
                </>
              )}
            </span>
            {total > PAGE && (
              <Pagination
                page={page}
                pageCount={pageCount}
                total={total}
                pageSize={PAGE}
                onChange={setPage}
              />
            )}
          </div>
        </section>
      )}

      <section className="az-card gz-dropzone" aria-label="Drop NZB files">
        <EmptyState
          icon="inbox"
          title="Drop NZB files anywhere"
          description={`Files dropped on any page go to this queue with their category guessed from the name. URLs pasted with ${pasteKey()} are fetched too.`}
        />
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
      <ImportFolderDialog
        open={importing}
        onClose={() => setImporting(false)}
        onDone={(r) => {
          setNotice(
            `Added ${r.added} ${r.added === 1 ? "NZB" : "NZBs"} from ${r.path}${r.failed > 0 ? `; ${r.failed} not added` : ""}.`,
          );
          void reload();
        }}
      />
      {actions.nodes}
    </>
  );
}

/** "Import NZB folder": adds every NZB of a folder on the server. */
function ImportFolderDialog({
  open,
  onClose,
  onDone,
}: {
  open: boolean;
  onClose: () => void;
  onDone: (r: ImportFolderResult) => void;
}) {
  const [path, setPath] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [result, setResult] = useState<ImportFolderResult | null>(null);

  async function run() {
    setBusy(true);
    setError("");
    setResult(null);
    try {
      const r = await importFolder(path.trim());
      setResult(r);
      onDone(r);
    } catch (e) {
      setError(e instanceof ApiError && e.detail ? e.detail : message(e));
    } finally {
      setBusy(false);
    }
  }
  function close() {
    setResult(null);
    setError("");
    onClose();
  }

  return (
    <Modal
      open={open}
      title="Import NZB folder"
      description="Adds every NZB in a folder on the server. The files stay where they are, unless it is the watched folder."
      onClose={close}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={close}>
            {result ? "Close" : "Cancel"}
          </Button>
          <Button
            size="sm"
            icon="upload"
            disabled={busy || path.trim() === ""}
            onClick={() => void run()}
          >
            Import
          </Button>
        </>
      }
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (!busy && path.trim()) void run();
        }}
      >
        <PathInput
          label="Folder on the server"
          mono
          placeholder="/data/nzbs"
          value={path}
          error={error || undefined}
          hint="An absolute path the gonzbd process can read"
          onChange={(e) => setPath(e.target.value)}
        />
      </form>
      {result && (
        <Alert
          tone={result.failed > 0 ? "warn" : "good"}
          title={`Added ${result.added} ${result.added === 1 ? "NZB" : "NZBs"}${result.failed > 0 ? `, ${result.failed} not added` : ""}`}
        >
          {result.failures.length > 0 && (
            <ul className="gz-import-fails">
              {result.failures.map((f) => (
                <li key={f.file}>
                  <span className="gz-mono">{f.file}</span>: {f.reason}
                </li>
              ))}
            </ul>
          )}
        </Alert>
      )}
    </Modal>
  );
}
