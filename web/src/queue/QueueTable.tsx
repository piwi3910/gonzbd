import { factTexts } from "./JobRowFacts.tsx";
import { jobSpeed } from "../metrics/rates.ts";
import { Speed } from "../ui/SpeedUnit.tsx";
import { t } from "../i18n/index.ts";
import { protocolName } from "../statistics/model.ts";
import { useRef, useState } from "react";
import { QueueForecastBadge } from "../forecast/ForecastView.tsx";
import type { JobDuplicate, JobState, QueueJob } from "../api/types.ts";
import {
  Badge,
  Checkbox,
  DropdownMenu,
  Icon,
  IconButton,
  Meter,
  type MenuItem,
} from "../ds/index.ts";
import type { Progress } from "../events/stream.ts";
import {
  formatBytes,
  formatClock,
  formatEta,
  useSpeedMode,
} from "../format.ts";
import { hrefFor, navigate } from "../router.ts";
import { OwnerChip } from "../ui/owner.tsx";
import { ProtocolBadge } from "../ui/ProtocolBadge.tsx";
import { ProtocolChip } from "../v2/ProtocolChip.tsx";
import { pillLook } from "../v2/StatePill.tsx";
import { jobLimitItems, jobLimitText } from "./JobSpeedLimit.tsx";
import type { QueueActions } from "./useQueueActions.tsx";
import {
  ago,
  canPause,
  POST_STATES,
  PRIORITY_LABEL,
  PRIORITY_TONE,
  stateBadge,
} from "./model.ts";

export type Variant = "dashboard" | "queue";

interface Props {
  jobs: QueueJob[];
  variant: Variant;
  compact?: boolean;
  selected: Set<string>;
  onSelectedChange: (next: Set<string>) => void;
  /** Row the keyboard cursor is on. */
  cursor?: string | null;
  progress: Record<string, Progress>;
  actions: QueueActions;
  /** Rows can be dragged to a new place (only when shown in queue order). */
  sortable: boolean;
  caption: string;
  /** Show who owns each job: more than one person has jobs here (GONZBD-241). */
  showOwner?: boolean;
  /** The job shown in the detail pane (queue variant); its row is drawn active. */
  openId?: string | null;
  /** A row was activated (click on the row or on the name): the page opens it in the pane. */
  onOpen?: (job: QueueJob) => void;
}

const stageLabel = (s: JobState): string => {
  switch (s) {
    case "verifying":
      return t("queue.queueTable.stage.verify");
    case "repairing":
      return t("queue.queueTable.stage.repair");
    case "extracting":
      return t("queue.queueTable.stage.extract");
    default:
      return t("queue.queueTable.stage.finalize");
  }
};

/** What a row shows: the stream's numbers for a running job, else the API's. */
function figures(j: QueueJob, p: Progress | undefined) {
  const live = p && j.state === "downloading";
  const total =
    (live && p.bytesTotal > 0 ? p.bytesTotal : j.bytes_total) || j.bytes;
  const done = live ? p.bytesDone : j.bytes_done;
  return {
    done,
    total,
    speed: jobSpeed(live ? p : undefined, j),
    eta: live ? p.etaSeconds : (j.eta_seconds ?? 0),
    filesDone: live && p.filesTotal > 0 ? p.filesDone : j.files_done,
    filesTotal: live && p.filesTotal > 0 ? p.filesTotal : j.files_total,
    stageProgress:
      p?.stage && p.stage === j.stage ? p.stageProgress : j.stage_progress,
    // A debrid job whose service is still working (GONZBD-227): ready is the end of that.
    remote: live ? (p.remote ?? "") : (j.remote ?? ""),
    remotePercent: live ? (p.remotePercent ?? 0) : (j.remote_percent ?? 0),
  };
}

/** What a job held for propagation shows: when it starts, in the viewer's local time. */
export function propagationText(until?: string): string {
  const d = until ? new Date(until) : null;
  if (!d || Number.isNaN(d.getTime())) return t("queue.queueTable.propagation");
  return t("queue.queueTable.propagationUntil", { time: formatClock(d) });
}

/** What a job of a protocol the user switched off shows (GONZBD-308). */
export function protocolOffText(protocol: string | undefined): string {
  return t("queue.queueTable.protocolOff", {
    protocol: protocolName(protocol ?? "nzb"),
  });
}

/** What a job of a protocol the user paused shows (GONZBD-311). */
export function protocolPausedText(protocol: string | undefined): string {
  return t("queue.queueTable.protocolPaused", {
    protocol: protocolName(protocol ?? "nzb"),
  });
}

/** What a hold shows under the name: the reason in the language in force. */
export function heldText(
  h: NonNullable<QueueJob["held_by"]>,
  protocol?: string,
): string {
  switch (h.kind) {
    case "protocol_disabled":
      return protocolOffText(protocol);
    case "protocol_paused":
      return protocolPausedText(protocol);
    case "low_disk":
      return t("queue.queueTable.waitingForSpace");
    case "propagation":
      return propagationText(h.until);
    case "quota": {
      const d = h.until ? new Date(h.until) : null;
      if (d && !Number.isNaN(d.getTime()))
        return t("queue.queueTable.heldQuotaUntil", { time: formatClock(d) });
      return t("queue.queueTable.heldQuota");
    }
    case "user_limit":
      return t("queue.queueTable.heldUserLimit", {
        count: h.quota?.max_jobs ?? 1,
      });
    case "protocol_full":
      return t("queue.queueTable.heldProtocolFull", {
        protocol: h.params
          ? t(`statistics.protocol.name.${h.params.protocol}`)
          : "",
        limit: h.params?.limit ?? 0,
      });
    case "network":
      return t("queue.queueTable.heldNetwork", { reason: h.message });
    default:
      return t("queue.queueTable.heldBy", {
        rule: h.rule_name ?? t("queue.queueTable.aScheduleRule"),
      });
  }
}

/** What a duplicate shows under its name: how it was recognised and which job it duplicates. */
export function duplicateNote(d: JobDuplicate): {
  text: string;
  warn: boolean;
  title: string;
} {
  const how =
    d.reason === "hash"
      ? t("queue.queueTable.dup.sameNzb")
      : d.reason === "info_hash"
        ? t("queue.queueTable.dup.sameTorrent")
        : d.reason === "url"
          ? t("queue.queueTable.dup.sameAddress")
          : d.reason === "name"
            ? t("queue.queueTable.dup.sameName")
            : (d.detail ?? t("queue.queueTable.dup.sameRelease"));
  const name = d.original_name;
  const text = d.backup
    ? t("queue.queueTable.dup.backupOf", { name })
    : d.action === "fail"
      ? t("queue.queueTable.dup.notDownloadedDuplicateOf", { name })
      : t("queue.queueTable.dup.duplicateOf", { name });
  const outcome = {
    allow: t("queue.queueTable.dup.allow"),
    pause: t("queue.queueTable.dup.pause"),
    fail: t("queue.queueTable.dup.fail"),
    backup: t("queue.queueTable.dup.backup"),
  }[d.action];
  return {
    text,
    warn: d.action !== "allow",
    title: t("queue.queueTable.dup.title", { how, outcome }),
  };
}

/** Second line under the name: what the design puts after the category chip. */
function notes(j: QueueJob, variant: Variant, f: ReturnType<typeof figures>) {
  const out: { text: string; warn?: boolean; title?: string }[] = [];
  // What the protocol knows of the job (servers, seeds, mirrors, ...), worded from the server's codes.
  for (const text of factTexts(j.facts)) out.push({ text });
  if (j.state === "waiting_for_space" && j.needs_space_bytes > 0) {
    out.push({
      text: t("queue.queueTable.needsSpace", {
        size: formatBytes(j.needs_space_bytes),
      }),
      warn: true,
    });
  }
  if (j.state === "paused" && j.paused_reason === "start_paused") {
    out.push({ text: t("queue.queueTable.startPaused") });
  }
  if (j.state === "paused" && j.paused_reason === "protocol_disabled") {
    out.push({
      text: protocolOffText(j.paused_params?.protocol ?? j.source_kind),
    });
  }
  if (j.state === "paused" && j.paused_reason === "protocol_paused") {
    out.push({
      text: protocolPausedText(j.paused_params?.protocol ?? j.source_kind),
    });
  }
  if (j.held_by) {
    out.push({
      text: heldText(j.held_by, j.source_kind),
      warn: true,
      title: j.held_by.message,
    });
  }
  if (j.order && j.state === "queued") {
    out.push({
      text: t("queue.queueTable.order.chip", { rank: j.order.rank }),
      title:
        j.order.why === "force"
          ? t("queue.queueTable.order.force")
          : j.order.why === "turn"
            ? t("queue.queueTable.order.turn", {
                rank: j.order.rank,
                weight: j.order.weight ?? 1,
              })
            : t("queue.queueTable.order.queue", { rank: j.order.rank }),
    });
  }
  if (j.duplicate) out.push(duplicateNote(j.duplicate));
  if (!POST_STATES.includes(j.state) && jobLimitText(j.speed_limit))
    out.push({ text: jobLimitText(j.speed_limit) });
  const h = j.health;
  if (
    h &&
    h.missing > 0 &&
    (j.state === "downloading" || j.state === "queued")
  ) {
    out.push({
      text:
        h.recoverable >= h.missing
          ? t("queue.queueTable.missingCovered", { count: h.missing })
          : t("queue.queueTable.missingPartly", {
              count: h.missing,
              covered: h.recoverable,
            }),
      warn: h.recoverable < h.missing,
    });
  }
  if (j.state === "downloading" && f.filesTotal > 0) {
    out.push({
      text: t("queue.queueTable.filesOf", {
        done: f.filesDone,
        count: f.filesTotal,
      }),
    });
  }
  if (variant === "dashboard") {
    if (j.priority !== 0)
      out.push({
        text: t("queue.queueTable.priorityNote", {
          level: (PRIORITY_LABEL[j.priority] ?? "").toLowerCase(),
        }),
      });
  } else {
    const a = ago(j.created_at);
    if (a)
      out.push({
        text:
          a === t("queue.ago.now")
            ? t("queue.queueTable.addedNow")
            : t("queue.queueTable.added", { ago: a }),
      });
  }
  if (j.source?.kind === "url" && j.source.client)
    out.push({
      text: t("queue.queueTable.from", { client: j.source.client }),
    });
  return out;
}

export function QueueTable({
  jobs,
  variant,
  compact,
  selected,
  onSelectedChange,
  cursor,
  progress,
  actions,
  sortable,
  caption,
  showOwner = false,
  openId = null,
  onOpen,
}: Props) {
  useSpeedMode();
  const last = useRef<string | null>(null);
  const [dragging, setDragging] = useState<string | null>(null);
  const [over, setOver] = useState<string | null>(null);
  const isQueue = variant === "queue";
  const allSelected = jobs.length > 0 && jobs.every((j) => selected.has(j.id));

  function toggle(j: QueueJob, shift: boolean) {
    const next = new Set(selected);
    if (shift && last.current) {
      const a = jobs.findIndex((x) => x.id === last.current);
      const b = jobs.findIndex((x) => x.id === j.id);
      if (a >= 0 && b >= 0) {
        const [lo, hi] = a < b ? [a, b] : [b, a];
        for (const x of jobs.slice(lo, hi + 1)) next.add(x.id);
        onSelectedChange(next);
        return;
      }
    }
    if (next.has(j.id)) next.delete(j.id);
    else next.add(j.id);
    last.current = j.id;
    onSelectedChange(next);
  }

  function menu(j: QueueJob): MenuItem[] {
    const items: MenuItem[] = [
      {
        label: t("queue.queueTable.openDetails"),
        icon: "panel-right-open",
        onSelect: () => (onOpen ? onOpen(j) : navigate("job", j.id)),
      },
      ...(onOpen
        ? [
            {
              label: t("queue.queueTable.openFullPage"),
              icon: "external-link",
              onSelect: () => navigate("job", j.id),
            },
          ]
        : []),
    ];
    if (j.state === "paused")
      items.push({
        label: t("common.resume"),
        icon: "play",
        onSelect: () => actions.resume(j),
      });
    else if (canPause(j.state))
      items.push({
        label: t("common.pause"),
        icon: "pause",
        onSelect: () => actions.pause(j),
      });
    if (
      j.state !== "downloading" &&
      (j.state === "queued" ||
        j.state === "waiting_for_space" ||
        j.state === "paused")
    ) {
      items.push({
        label: t("queue.queueTable.forceStart"),
        icon: "zap",
        onSelect: () => actions.force(j),
      });
    }
    items.push(
      { divider: true },
      {
        label: t("queue.queueTable.moveTop"),
        icon: "chevrons-up",
        onSelect: () => actions.moveTo(j, 0),
      },
      {
        label: t("queue.queueTable.moveUp"),
        icon: "chevron-up",
        onSelect: () => actions.moveTo(j, Math.max(0, j.position - 1)),
      },
      {
        label: t("queue.queueTable.moveDown"),
        icon: "chevron-down",
        onSelect: () => actions.moveTo(j, j.position + 1),
      },
      {
        label: t("queue.queueTable.moveBottom"),
        icon: "chevrons-down",
        onSelect: () => void actions.bulk([j.id], "move_bottom"),
      },
      { divider: true },
      { heading: t("queue.queueTable.priority") },
      ...[-1, 0, 1, 2].map((p) => ({
        label: PRIORITY_LABEL[p],
        icon: j.priority === p ? "check" : undefined,
        onSelect: () => actions.priority(j, p),
      })),
      ...(POST_STATES.includes(j.state)
        ? []
        : [
            { divider: true },
            ...jobLimitItems(j.speed_limit, {
              set: (bytes) => actions.speedLimit(j, bytes),
              custom: () => actions.askSpeedLimit(j),
            }),
          ]),
      { divider: true },
      {
        label: t("queue.queueTable.removeMenu"),
        icon: "trash-2",
        danger: true,
        onSelect: () => actions.askRemove([j]),
      },
    );
    return items;
  }

  function primary(j: QueueJob) {
    const name = j.name;
    if (j.state === "paused")
      return (
        <IconButton
          icon="play"
          label={t("queue.queueTable.resumeJob", { name })}
          onClick={() => actions.resume(j)}
        />
      );
    if (j.state === "waiting_for_space")
      return (
        <IconButton
          icon="play"
          label={t("queue.queueTable.forceJob", { name })}
          onClick={() => actions.force(j)}
        />
      );
    if (POST_STATES.includes(j.state))
      return (
        <IconButton
          icon="file-text"
          label={t("queue.queueTable.viewLog", { name })}
          onClick={() => (onOpen ? onOpen(j) : navigate("job", j.id))}
        />
      );
    if (j.state === "downloading" || (isQueue && canPause(j.state)))
      return (
        <IconButton
          icon="pause"
          label={t("queue.queueTable.pauseJob", { name })}
          onClick={() => actions.pause(j)}
        />
      );
    if (!isQueue)
      return (
        <IconButton
          icon="chevrons-up"
          label={t("queue.queueTable.moveJobTop", { name })}
          onClick={() => actions.moveTo(j, 0)}
        />
      );
    return (
      <IconButton
        icon="pause"
        label={t("queue.queueTable.pauseJob", { name })}
        onClick={() => actions.pause(j)}
      />
    );
  }

  return (
    <div className="gz-scroll">
      <table
        className={`az-table ${isQueue ? "gz-t" : "gz-q"}${compact ? " gz-t--compact" : ""}`}
        style={{ width: "100%" }}
      >
        <caption className="sr-only">{caption}</caption>
        <thead>
          <tr>
            <th scope="col" style={{ width: isQueue ? "4%" : "5%" }}>
              <Checkbox
                aria-label={t("queue.queueTable.selectAll")}
                checked={allSelected}
                indeterminate={
                  !allSelected && jobs.some((j) => selected.has(j.id))
                }
                onChange={() =>
                  onSelectedChange(
                    allSelected ? new Set() : new Set(jobs.map((j) => j.id)),
                  )
                }
              />
            </th>
            <th scope="col" style={{ width: isQueue ? "26%" : "31%" }}>
              {t("common.name")}
            </th>
            <th scope="col" style={{ width: isQueue ? "11%" : "12%" }}>
              {t("common.status")}
            </th>
            <th scope="col" style={{ width: isQueue ? "14%" : "18%" }}>
              {t("queue.queueTable.progress")}
            </th>
            {!isQueue && (
              <th scope="col" style={{ width: "8%", textAlign: "right" }}>
                {t("queue.queueTable.size")}
              </th>
            )}
            <th
              scope="col"
              style={{ width: isQueue ? "9%" : "9%", textAlign: "right" }}
            >
              {t("queue.queueTable.speed")}
            </th>
            {isQueue && (
              <th scope="col" data-col="details" style={{ width: "20%" }}>
                {t("queue.queueTable.details")}
              </th>
            )}
            <th
              scope="col"
              style={{ width: isQueue ? "6%" : "7%", textAlign: "right" }}
            >
              {t("queue.queueTable.eta")}
            </th>
            <th
              scope="col"
              style={{ width: isQueue ? "9%" : "10%", textAlign: "right" }}
            >
              {t("queue.queueTable.actions")}
            </th>
          </tr>
        </thead>
        <tbody>
          {jobs.map((j) => {
            const p = progress[j.id];
            const f = figures(j, p);
            const badge =
              j.held_by?.kind === "propagation"
                ? {
                    tone: "warn",
                    icon: "hourglass",
                    dot: false,
                    label: t("queue.queueTable.propagating"),
                  }
                : stateBadge(j.state);
            const pillBadge =
              j.held_by?.kind === "propagation" ? badge : pillLook(j.state);
            const post = POST_STATES.includes(j.state);
            const staged = post && j.state !== "finalizing";
            const atService =
              j.state === "downloading" &&
              (f.remote === "queued" || f.remote === "downloading");
            const pct = atService
              ? Math.min(100, Math.round(f.remotePercent))
              : post
                ? staged
                  ? Math.round(f.stageProgress * 100)
                  : 100
                : f.total > 0
                  ? Math.min(100, Math.round((f.done / f.total) * 100))
                  : 0;
            const n = notes(j, variant, f);
            const eta = post ? "—" : f.speed > 0 ? formatEta(f.eta) : "—";
            const cls = [
              "az-table__row--click",
              selected.has(j.id) ? "gz-selected" : "",
              cursor === j.id ? "gz-cursor" : "",
              openId === j.id ? "gz-open" : "",
              over === j.id && dragging !== j.id ? "gz-drop" : "",
            ]
              .filter(Boolean)
              .join(" ");
            return (
              <tr
                key={j.id}
                data-job={j.id}
                className={cls}
                aria-selected={isQueue ? openId === j.id : undefined}
                onClick={
                  onOpen
                    ? (e) => {
                        // A click on a control of the row (checkbox, button, menu, link) does its own thing.
                        if (
                          (e.target as HTMLElement).closest(
                            "button, a, input, label, [role=menu]",
                          )
                        )
                          return;
                        onOpen(j);
                      }
                    : undefined
                }
                aria-busy={actions.busy.has(j.id)}
                draggable={sortable}
                onDragStart={(e) => {
                  setDragging(j.id);
                  e.dataTransfer.effectAllowed = "move";
                  e.dataTransfer.setData("text/plain", j.id);
                }}
                onDragOver={(e) => {
                  if (!dragging) return;
                  e.preventDefault();
                  if (over !== j.id) setOver(j.id);
                }}
                onDragEnd={() => {
                  setDragging(null);
                  setOver(null);
                }}
                onDrop={(e) => {
                  e.preventDefault();
                  const id = dragging;
                  setDragging(null);
                  setOver(null);
                  const moved = jobs.find((x) => x.id === id);
                  if (moved && moved.id !== j.id)
                    actions.moveTo(moved, j.position);
                }}
              >
                <td>
                  <span
                    className="gz-grip"
                    title={
                      sortable ? t("queue.queueTable.dragToReorder") : undefined
                    }
                  >
                    <Icon name="grip-vertical" size={14} />
                    <Checkbox
                      aria-label={t("queue.queueTable.select", {
                        name: j.name,
                      })}
                      checked={selected.has(j.id)}
                      onChange={() => undefined}
                      onClick={(e) => toggle(j, e.shiftKey)}
                    />
                  </span>
                </td>
                <td>
                  {isQueue ? (
                    <span className="gz2-nm">
                      <ProtocolChip kind={j.source_kind} iconOnly />
                      <a
                        href={hrefFor("queue", j.id)}
                        className="az-table__primary gz-name"
                        onClick={(e) => {
                          if (onOpen && !e.metaKey && !e.ctrlKey) {
                            e.preventDefault();
                            onOpen(j);
                          }
                        }}
                      >
                        {j.name}
                      </a>
                    </span>
                  ) : (
                    <a
                      href={hrefFor("job", j.id)}
                      className="az-table__primary gz-name"
                    >
                      {j.name}
                    </a>
                  )}
                  {isQueue ? (
                    <small>
                      <QueueForecastBadge forecast={j.forecast} />
                      {j.category && (
                        <span className="gz-chip">{j.category}</span>
                      )}
                      {showOwner && <OwnerChip job={j} />}
                    </small>
                  ) : (
                    <small>
                      <ProtocolBadge kind={j.source_kind} />{" "}
                      <QueueForecastBadge forecast={j.forecast} />
                      {j.category && (
                        <span className="gz-chip">{j.category}</span>
                      )}
                      {showOwner && <OwnerChip job={j} />}
                      {n.map((x, i) => (
                        <span key={i}>
                          {i > 0 || j.category || showOwner ? " · " : ""}
                          <span
                            className={x.warn ? "gz-warn" : undefined}
                            title={x.title}
                          >
                            {x.text}
                          </span>
                        </span>
                      ))}
                    </small>
                  )}
                </td>
                <td>
                  {isQueue ? (
                    <span className="gz2-pill" data-state={j.state}>
                      <Badge
                        tone={pillBadge.tone}
                        dot={pillBadge.dot}
                        icon={pillBadge.icon}
                      >
                        {pillBadge.label}
                      </Badge>
                    </span>
                  ) : (
                    <Badge tone={badge.tone} dot={badge.dot} icon={badge.icon}>
                      {badge.label}
                    </Badge>
                  )}
                </td>
                <td data-col="progress">
                  <Meter
                    value={pct}
                    tone={post ? "sky" : "mint"}
                    valueLabel={
                      atService
                        ? f.remote === "queued"
                          ? t("queue.queueTable.remote.queued")
                          : t("queue.queueTable.remote.downloading", { pct })
                        : post
                          ? staged
                            ? t("queue.queueTable.stagePct", {
                                stage: stageLabel(j.state),
                                pct,
                              })
                            : stageLabel(j.state)
                          : `${pct}%`
                    }
                    className="gz-progress"
                  />
                  {isQueue && f.total > 0 && !post && (
                    <span className="gz2-sub gz-mono">
                      {formatBytes(f.done)} / {formatBytes(f.total)}
                    </span>
                  )}
                </td>
                {!isQueue && (
                  <td className="gz-mono gz-num" data-col="size">
                    {f.total > 0 ? formatBytes(f.total) : "—"}
                  </td>
                )}
                <td className="gz-mono gz-num gz-strong" data-col="speed">
                  {f.speed > 0 && j.state === "downloading" ? (
                    <Speed bps={f.speed} />
                  ) : (
                    "—"
                  )}
                  {isQueue && (j.upload_speed ?? 0) > 0 && (
                    <span
                      className="gz2-up"
                      title={t("queue.queueTable.upload")}
                    >
                      <Icon name="arrow-up" size={11} />
                      <Speed bps={j.upload_speed ?? 0} />
                    </span>
                  )}
                </td>
                {isQueue && (
                  <td className="gz2-details" data-col="details">
                    {n.map((x, i) => (
                      <span key={i}>
                        {i > 0 ? " · " : ""}
                        <span
                          className={x.warn ? "gz-warn" : undefined}
                          title={x.title}
                        >
                          {x.text}
                        </span>
                      </span>
                    ))}
                    {j.priority !== 0 && (
                      <>
                        {n.length > 0 ? " · " : ""}
                        <Badge tone={PRIORITY_TONE[j.priority] ?? "neutral"}>
                          {PRIORITY_LABEL[j.priority] ?? String(j.priority)}
                        </Badge>
                      </>
                    )}
                  </td>
                )}
                <td className="gz-mono gz-num" data-col="eta">
                  {eta}
                </td>
                <td style={{ textAlign: "right" }}>
                  <span className="gz-actions-cell">
                    {primary(j)}
                    {isQueue && j.position > 0 && (
                      <IconButton
                        icon="chevrons-up"
                        label={t("queue.queueTable.moveJobTop", {
                          name: j.name,
                        })}
                        onClick={() => actions.moveTo(j, 0)}
                      />
                    )}
                    <DropdownMenu
                      align="end"
                      trigger={
                        <IconButton
                          icon="ellipsis"
                          label={t("queue.queueTable.moreActions", {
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
  );
}
