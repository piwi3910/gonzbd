import { t, type MessageKey } from "../i18n/index.ts";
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
  type MenuItem,
} from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { useRates } from "../metrics/rates.ts";
import {
  formatBytes,
  formatClock,
  formatDate,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { limitPresets } from "../shell/limit.tsx";
import {
  DEFAULT_UNIT,
  SPEED_UNITS_OF,
  speedExample,
  type SpeedMode,
} from "../settings/units.ts";
import { hrefFor, navigate, useHashParam, useLocation } from "../router.ts";
import { pasteKey } from "../shell/incoming.ts";
import { useNextChange } from "../scheduler/hooks.ts";
import { nextRuleParts } from "../scheduler/model.ts";
import { PAUSE_PRESETS } from "../shell/pause.tsx";
import {
  fetchFailed,
  fetchStatus,
  moveJob,
  pauseForMinutes,
  putStatus,
} from "./actions.ts";
import { Explanation } from "./Explanation.tsx";
import { QueueDiskFull } from "./QueueDiskFull.tsx";
import {
  groupCount,
  PRIORITY_LABEL,
  statesOf,
  STATE_LABEL,
  type StateGroup,
} from "./model.ts";
import {
  fetchLineSpeed,
  fetchQueueOrder,
  importFolder,
  parseLimit,
  OWNER_ORDERS,
  PLACEMENTS,
  putQueueOrder,
  smallText,
  type ImportFolderResult,
  type LineSpeed,
  type QueueOrder,
} from "./order.ts";
import { isUserRole, useSession } from "../auth/session.ts";
import { ownerChoices, ownerOptions } from "../ui/owner.tsx";
import { asProtocol } from "../ui/protocols.ts";
import { PROTOCOLS } from "../ui/protocols.ts";
import { protocolName } from "../statistics/model.ts";
import { JobPane } from "../job/JobPane.tsx";
import {
  EmptyBlock,
  ErrorBlock,
  FilterBar,
  LoadingBlock,
  KIND_ICON,
  PageHeader,
  SplitView,
} from "../v2/index.ts";
import { QueueTable } from "./QueueTable.tsx";
import { SeedingTable, useSeeding } from "./Seeding.tsx";
import { useQueueActions } from "./useQueueActions.tsx";
import { useQueueData } from "./useQueueData.ts";
import "./queue.css";
import { PathInput } from "../ui/PathInput.tsx";

const PAGE = 50;

/** Keys of the tab and sort labels: texts without arguments, so t() takes them as they are. */
type TabKey = Extract<MessageKey, `queue.queue.tab.${string}`>;
type SortKey = Extract<MessageKey, `queue.queue.sort.${string}`>;

/** The tabs; the label is a key, read when the tabs are drawn. */
const TABS: { id: string; label: TabKey; groups: StateGroup[] }[] = [
  { id: "all", label: "queue.queue.tab.all", groups: [] },
  {
    id: "downloading",
    label: "queue.queue.tab.downloading",
    groups: ["downloading"],
  },
  {
    id: "postprocessing",
    label: "queue.queue.tab.postprocessing",
    groups: ["postprocessing"],
  },
  { id: "queued", label: "queue.queue.tab.queued", groups: ["queued"] },
  { id: "paused", label: "queue.queue.tab.paused", groups: ["paused"] },
  {
    id: "attention",
    label: "queue.queue.tab.attention",
    groups: ["attention"],
  },
];

const SORTS: { value: string; label: SortKey }[] = [
  { value: "position", label: "queue.queue.sort.position" },
  { value: "-priority", label: "queue.queue.sort.priority" },
  { value: "name", label: "queue.queue.sort.name" },
  { value: "-size", label: "queue.queue.sort.sizeDesc" },
  { value: "size", label: "queue.queue.sort.sizeAsc" },
  { value: "-added", label: "queue.queue.sort.newest" },
  { value: "added", label: "queue.queue.sort.oldest" },
  { value: "-progress", label: "queue.queue.sort.progress" },
  { value: "eta", label: "queue.queue.sort.eta" },
];

/** The segments of the speed limit control: the presets of the chosen unit, the last one carrying the unit. */
function limitOptions(mode: SpeedMode) {
  const presets = limitPresets(mode);
  return [
    { value: "off", label: t("common.off") },
    ...presets.map((p, i) => ({
      value: String(p.bytes),
      label:
        i < presets.length - 1
          ? String(p.amount)
          : mode === "bits" && p.amount >= 1000
            ? `${p.amount / 1000} ${SPEED_UNITS_OF.bits[2].label}`
            : p.label,
    })),
    { value: "custom", label: t("queue.queue.limit.custom") },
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

const typing = (target: EventTarget | null) => {
  const el = target as HTMLElement | null;
  return (
    !!el?.tagName &&
    (el.isContentEditable ||
      ["INPUT", "TEXTAREA", "SELECT", "BUTTON", "A"].includes(el.tagName))
  );
};

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

export function Queue() {
  const live = useLive();
  const totalSpeed = useRates().decoded;
  // An account of the user role has its own jobs only: the settings of the whole downloader
  // (pause, speed limit, queue order, the server's folders) are the admin's (GONZBD-ADR-20).
  const limited = isUserRole(useSession());
  const [tab, setTab] = useState("all");
  const [search, setSearch] = useState("");
  const [q, setQ] = useState("");
  const [category, setCategory] = useState("");
  const [owner, setOwner] = useState("");
  // The protocol filter is in the address ("#/downloads?kind=torrent"), so a reload keeps it.
  const [kindParam, setKind] = useHashParam("kind");
  const kind = asProtocol(kindParam);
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
  // The queue's own settings (stages, speed limit, order) sit behind one button.
  const [controls, setControls] = useState(false);
  // "#/downloads/<job id>" shows that job in the pane at the right.
  const loc = useLocation();
  const openId = loc.route === "queue" ? loc.param : "";

  // The search box feeds the query after a short pause in typing.
  useEffect(() => {
    const timer = setTimeout(() => setQ(search.trim()), 250);
    return () => clearTimeout(timer);
  }, [search]);
  useEffect(() => setPage(1), [tab, q, category, owner, kind, sort]);

  const groups = TABS.find((x) => x.id === tab)?.groups ?? [];
  const query = useMemo(
    () => ({
      limit: PAGE,
      offset: (page - 1) * PAGE,
      q: q || undefined,
      category: category || undefined,
      owner: owner || undefined,
      kind: kind || undefined,
      states: groups.length ? statesOf(groups) : undefined,
      sort,
    }),
    [page, q, category, owner, kind, sort, groups],
  );
  const { list, summary, error, loaded, reload } = useQueueData(query);
  // Finished torrents that still upload are completed jobs: they are listed apart from the queue (GONZBD-229).
  const seeding = useSeeding();
  const seedingCount = seeding.list?.total ?? 0;
  const actions = useQueueActions(reload, () => setSelected(new Set()));
  const jobs = useMemo(() => list?.jobs ?? [], [list]);
  const total = list?.total ?? 0;
  const pageCount = Math.max(1, Math.ceil(total / PAGE));
  /** The pane of a job; the filters in the address stay. */
  const openJob = useCallback((id: string) => {
    const q = window.location.hash.indexOf("?");
    window.location.hash =
      hrefFor("queue", id) + (q < 0 ? "" : window.location.hash.slice(q));
  }, []);
  const closeJob = useCallback(() => openJob(""), [openJob]);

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
    if (!limited) fetchQueueOrder().then(setOrder, () => undefined);
  }, [limited]);
  // The measured line speed moves slowly; a status change is the moment to look again.
  const statusTick = status?.bandwidth_percent ?? -1;
  useEffect(() => {
    if (!limited) fetchLineSpeed().then(setLine, () => undefined);
  }, [limited, statusTick, live.refetchTick, live.stream.scheduleTick]);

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

  const { next: nextRule, timezone: ruleZone } = useNextChange(!limited);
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
        t("queue.queue.limit.invalid", {
          unit: DEFAULT_UNIT[mode],
          example: mode === "bits" ? "300" : "75",
        }),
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
    { heading: t("common.pause") },
    paused
      ? {
          label: t("queue.queue.pause.resumeDownloads"),
          icon: "play",
          onSelect: () => void changeStatus({ downloads_paused: false }),
        }
      : {
          label: t("queue.queue.pause.downloadsOnly"),
          icon: "pause",
          onSelect: () => void changeStatus({ downloads_paused: true }),
        },
    status?.postprocessing_paused
      ? {
          label: t("queue.queue.pause.resumePost"),
          icon: "play",
          onSelect: () => void changeStatus({ postprocessing_paused: false }),
        }
      : {
          label: t("queue.queue.pause.postOnly"),
          icon: "wrench",
          onSelect: () => void changeStatus({ postprocessing_paused: true }),
        },
    {
      label: t("queue.queue.pause.everything"),
      icon: "circle-pause",
      onSelect: () =>
        void changeStatus({
          downloads_paused: true,
          postprocessing_paused: true,
        }),
    },
    { divider: true },
    { heading: t("queue.queue.pause.for") },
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
      label: t("queue.queue.pause.until", { time: hhmm(nextSix()) }),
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
    } else if (k === "Escape" && openId && !onControl) {
      closeJob();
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
      openJob(cur.id);
    } else if (
      (k === "Backspace" || k === "Delete") &&
      !onControl &&
      picked.length
    ) {
      e.preventDefault();
      actions.askRemove(picked);
    } else if (k === "Enter" && !onControl && cur) {
      openJob(cur.id);
    }
  };
  useEffect(() => {
    const on = (e: KeyboardEvent) => keys.current(e);
    window.addEventListener("keydown", on);
    return () => window.removeEventListener("keydown", on);
  }, []);

  const counts = summary?.counts;
  const tabs = TABS.map((x) => ({
    id: x.id,
    label: t(x.label),
    count:
      x.id === "all" ? (summary?.total ?? 0) : groupCount(counts, x.groups),
  }));
  if (seedingCount > 0 || tab === "seeding")
    tabs.push({
      id: "seeding",
      label: t("queue.queue.tab.seeding"),
      count: seedingCount,
    });
  const catOptions = [
    { value: "", label: t("queue.queue.allCategories") },
    ...categories.map((c) => ({ value: c.name, label: c.name })),
  ];
  const empty =
    loaded && !error && (summary?.total ?? total) === 0 && seedingCount === 0;
  const finish = summary?.finish_at ? hhmm(summary.finish_at) : null;
  const sub = summary
    ? t("queue.queue.sub", {
        count: summary.total,
        size: formatBytes(summary.bytes_remaining),
        active: summary.active_downloads,
      })
    : t("queue.queue.loading");

  const bulkBar = (
    <div
      className="gz-bulk"
      role="toolbar"
      aria-label={t("queue.queue.bulk.aria")}
    >
      <b>{t("queue.queue.bulk.selected", { count: picked.length })}</b>
      <span style={{ flex: "1 1 auto" }} />
      <Button
        variant="secondary"
        size="sm"
        icon="pause"
        onClick={() => void actions.bulk(ids, "pause")}
      >
        {t("common.pause")}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        icon="play"
        onClick={() => void actions.bulk(ids, "resume")}
      >
        {t("common.resume")}
      </Button>
      <DropdownMenu
        trigger={
          <Button
            variant="secondary"
            size="sm"
            icon="arrow-up-down"
            aria-haspopup="menu"
          >
            {t("queue.queueTable.priority")}
          </Button>
        }
        items={[-1, 0, 1, 2].map((p) => ({
          label: PRIORITY_LABEL[p],
          onSelect: () => void actions.bulk(ids, "priority", { value: p }),
        }))}
      />
      <DropdownMenu
        trigger={
          <Button variant="secondary" size="sm" icon="tag" aria-haspopup="menu">
            {t("queue.queue.bulk.category")}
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
        {t("queue.queueTable.moveTop")}
      </Button>
      <Button
        variant="secondary"
        size="sm"
        icon="chevrons-down"
        onClick={() => void actions.bulk(ids, "move_bottom")}
      >
        {t("queue.queueTable.moveBottom")}
      </Button>
      <Button
        variant="danger"
        size="sm"
        icon="trash-2"
        onClick={() => actions.askRemove(picked)}
      >
        {t("common.remove")}
      </Button>
    </div>
  );

  return (
    <>
      <PageHeader
        crumbs={[
          { label: "Gonzo", href: "#/overview" },
          { label: t("app.route.queue") },
        ]}
        title={t("queue.queue.title")}
        sub={sub}
        actions={
          <>
            {!limited && (
              <Button
                variant="secondary"
                size="sm"
                icon="sliders-horizontal"
                aria-expanded={controls}
                aria-controls="queue-controls"
                onClick={() => setControls((c) => !c)}
              >
                {t("queue.queue.controls")}
              </Button>
            )}
            {!limited && (
              <Button
                variant="secondary"
                size="sm"
                icon="upload"
                onClick={() => setImporting(true)}
              >
                {t("queue.queue.importFolder")}
              </Button>
            )}
            {!limited && (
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
                    {t("common.pause")}
                  </Button>
                }
                items={pauseItems}
              />
            )}
            <Button size="sm" icon="plus" onClick={() => navigate("add")}>
              {t("queue.queue.addNzb")}
            </Button>
          </>
        }
      />
      {notice && <Alert tone="good" title={notice} />}
      {orderError && (
        <Alert tone="bad" title={t("queue.queue.orderError")}>
          {orderError}
        </Alert>
      )}
      {statusError && (
        <Alert tone="bad" title={t("queue.queue.settingError")}>
          {statusError}
        </Alert>
      )}
      {error && (
        <ErrorBlock
          title={t("queue.data.loadFailed")}
          onRetry={() => void reload()}
        />
      )}
      {summary?.next_blocked?.reason === "required_server_down" && (
        <Alert tone="warn" title={t("queue.queue.requiredServerDown")}>
          {summary.next_blocked.detail}
        </Alert>
      )}
      {!limited && <QueueDiskFull onStatus={setStatus} />}

      <div
        id="queue-controls"
        className="gz-cards3"
        hidden={limited || !controls}
      >
        <section className="az-card gz-panel" aria-labelledby="q-downloading">
          <div>
            <h2 id="q-downloading" className="gz-panel__title">
              {t("queue.state.downloading")}
            </h2>
            <p className="gz-panel__sub">
              {status?.pause_until
                ? t("queue.queue.pausedUntil", {
                    time: hhmm(status.pause_until),
                  })
                : t("queue.queue.switchStages")}
            </p>
          </div>
          <Switch
            label={t("queue.queue.downloadNew")}
            hint={t("queue.queue.downloadNew.hint")}
            labelPosition="end"
            checked={!paused}
            disabled={!status}
            onChange={(e) =>
              void changeStatus({ downloads_paused: !e.target.checked })
            }
          />
          <Switch
            label={t("queue.queue.tab.postprocessing")}
            hint={t("queue.queue.post.hint")}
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
              {t("queue.queue.limit.title")}
            </h2>
            <p className="gz-panel__sub">
              {status?.limit_until
                ? t("queue.queue.limit.heldUntil", {
                    time: hhmm(status.limit_until),
                  })
                : limitPct > 0
                  ? line?.measured
                    ? t("queue.queue.limit.appliesPct", {
                        pct: limitPct,
                        speed: formatSpeed(limit),
                      })
                    : t("queue.queue.limit.pctUnmeasured", { pct: limitPct })
                  : status?.limit_source === "rule"
                    ? t("queue.queue.limit.byRule")
                    : limit > 0
                      ? t("queue.queue.limit.applies", {
                          speed: formatSpeed(limit),
                        })
                      : t("queue.queue.limit.none")}
            </p>
          </div>
          <SegmentedControl
            options={limits}
            value={limitValue}
            onChange={pickLimit}
            mono
            block
            aria-label={t("queue.queue.limit.title")}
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
                label={t("queue.queue.limit.customLabel")}
                placeholder={t("queue.queue.limit.placeholder", {
                  example: speedExample(mode, 75),
                })}
                hint={t("queue.queue.limit.hint", { unit: DEFAULT_UNIT[mode] })}
                error={limitError || undefined}
                value={customLimit}
                onChange={(e) => setCustomLimit(e.target.value)}
              />
              <Button size="sm" type="submit">
                {t("queue.queue.limit.set")}
              </Button>
            </form>
          )}
          {nextRuleText && (
            <p className="gz-nextrule">
              {nextRule?.kind === "end"
                ? t("queue.queue.nextChange")
                : t("queue.queue.nextRule")}{" "}
              <b>{nextRuleText.name}</b> {nextRuleText.rest}
            </p>
          )}
        </section>

        <section className="az-card gz-panel" aria-labelledby="q-order">
          <div>
            <h2 id="q-order" className="gz-panel__title">
              {t("queue.queue.sort.position")}
            </h2>
            <p className="gz-panel__sub">{t("queue.queue.order.sub")}</p>
          </div>
          <Select
            label={t("queue.queue.order.newJobsGo")}
            options={PLACEMENTS}
            value={order?.placement ?? "priority"}
            disabled={!order}
            onChange={(e) =>
              void changeOrder({
                placement: e.target.value as QueueOrder["placement"],
              })
            }
          />
          <Select
            label={t("queue.queue.order.between")}
            options={OWNER_ORDERS}
            value={order?.owner_order ?? "position"}
            disabled={!order}
            hint={t("queue.queue.order.betweenHint")}
            onChange={(e) =>
              void changeOrder({
                owner_order: e.target.value as QueueOrder["owner_order"],
              })
            }
          />
          <Checkbox
            label={t("queue.queue.order.smallFirst", {
              time: smallText(order?.small_seconds ?? 60),
            })}
            checked={order?.small_first ?? false}
            disabled={!order}
            hint={
              order?.small_first && line && !line.measured
                ? t("queue.queue.order.smallHint")
                : undefined
            }
            onChange={(e) =>
              void changeOrder({ small_first: e.target.checked })
            }
          />
        </section>
      </div>

      {!loaded && <LoadingBlock label={t("queue.queue.loading")} rows={5} />}
      {loaded && empty && (
        <section className="az-card gz-panel">
          <EmptyBlock
            icon="inbox"
            title={t("states.states.emptyQueueTitle")}
            description={t("states.states.emptyQueueBody")}
            action={
              <Button icon="plus" onClick={() => navigate("add")}>
                {t("states.states.addNzb")}
              </Button>
            }
          />
        </section>
      )}
      {loaded && !empty && (
        <SplitView
          detailLabel={t("queue.queue.paneLabel")}
          detail={
            openId ? (
              <div
                onKeyDown={(e) => {
                  if (e.key === "Escape") closeJob();
                }}
              >
                <JobPane key={openId} id={openId} onClose={closeJob} />
              </div>
            ) : null
          }
          list={
            <section
              className="az-card gz-tablecard"
              aria-labelledby="downloads-h"
            >
              <h2 id="downloads-h" className="sr-only">
                {t("queue.queue.downloadsCount", {
                  count: summary?.total ?? total,
                })}
              </h2>
              <div className="gz-toolbar gz2-queuebar">
                <div className="gz2-queuebar__row">
                  <FilterBar
                    label={t("statistics.protocol.col.protocol")}
                    value={kind || "all"}
                    onChange={(v) => setKind(v === "all" ? "" : v)}
                    options={[
                      { value: "all", label: t("common.protocol.all") },
                      ...PROTOCOLS.map((p) => ({
                        value: p,
                        label: protocolName(p),
                        icon: KIND_ICON[p],
                      })),
                    ]}
                  />
                  <div className="gz-filters">
                    <div style={{ width: 200 }}>
                      <Input
                        size="sm"
                        icon="search"
                        type="search"
                        placeholder={t("queue.queue.search.placeholder")}
                        aria-label={t("queue.queue.search.aria")}
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                      />
                    </div>
                    <div style={{ width: 140 }}>
                      <Select
                        size="sm"
                        options={catOptions}
                        aria-label={t("queue.queue.bulk.category")}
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
                    <div style={{ width: 170 }}>
                      <Select
                        size="sm"
                        options={SORTS.map((o) => ({
                          value: o.value,
                          label: t(o.label),
                        }))}
                        aria-label={t("queue.queue.sortBy")}
                        value={sort}
                        onChange={(e) => setSort(e.target.value)}
                      />
                    </div>
                    <SegmentedControl
                      options={[
                        {
                          value: "comfy",
                          icon: "rows-3",
                          label: t("queue.queue.density.comfortable"),
                        },
                        {
                          value: "compact",
                          icon: "list",
                          label: t("queue.queue.density.compact"),
                        },
                      ]}
                      value={compact ? "compact" : "comfy"}
                      onChange={(v) => setCompact(v === "compact")}
                      aria-label={t("queue.queue.density.aria")}
                    />
                  </div>
                </div>
                <FilterBar
                  label={t("common.status")}
                  value={tab}
                  onChange={setTab}
                  options={tabs.map((x) => ({
                    value: x.id,
                    label: x.label,
                    count: x.count,
                  }))}
                />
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
              {tab === "seeding" ? (
                <SeedingTable jobs={seeding.list?.jobs ?? []} />
              ) : jobs.length === 0 ? (
                <p className="gz-none">{t("queue.queue.noMatch")}</p>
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
                  caption={t("queue.queue.caption")}
                  showOwner={ownerChoices(list?.owners).length > 0}
                  openId={openId || null}
                  onOpen={(j) => openJob(j.id)}
                />
              )}
              <div className="gz-foot">
                <span>
                  {t("queue.queue.totals")}{" "}
                  <b className="gz-mono">
                    {formatBytes(summary?.bytes_remaining ?? 0)}
                  </b>{" "}
                  {t("queue.queue.left")} ·{" "}
                  <b className="gz-mono">{formatSpeed(totalSpeed)}</b>
                  {finish && (
                    <>
                      {" "}
                      · {t("queue.queue.doneAround")}{" "}
                      <b className="gz-mono">{finish}</b>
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
          }
        />
      )}

      <section
        className="az-card gz-dropzone"
        aria-label={t("queue.queue.drop.aria")}
      >
        <EmptyState
          icon="inbox"
          title={t("queue.queue.drop.title")}
          description={t("queue.queue.drop.description", {
            key: pasteKey(),
          })}
        />
      </section>

      {failed.length > 0 && (
        <section aria-labelledby="failed-h">
          <h2 id="failed-h">{t("queue.queue.recentlyFailed")}</h2>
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
            r.failed > 0
              ? t("queue.importFolder.noticeFailed", {
                  count: r.added,
                  path: r.path,
                  failed: r.failed,
                })
              : t("queue.importFolder.notice", {
                  count: r.added,
                  path: r.path,
                }),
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
      title={t("queue.queue.importFolder")}
      description={t("queue.importFolder.description")}
      onClose={close}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={close}>
            {result ? t("common.close") : t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="upload"
            disabled={busy || path.trim() === ""}
            onClick={() => void run()}
          >
            {t("queue.importFolder.import")}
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
          label={t("queue.importFolder.folder")}
          mono
          placeholder="/data/nzbs"
          value={path}
          error={error || undefined}
          hint={t("queue.importFolder.folder.hint")}
          onChange={(e) => setPath(e.target.value)}
        />
      </form>
      {result && (
        <Alert
          tone={result.failed > 0 ? "warn" : "good"}
          title={
            result.failed > 0
              ? t("queue.importFolder.resultFailed", {
                  count: result.added,
                  failed: result.failed,
                })
              : t("queue.importFolder.result", { count: result.added })
          }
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
