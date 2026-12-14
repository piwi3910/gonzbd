import { useRef, useState } from "react";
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
  formatEta,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { hrefFor, navigate } from "../router.ts";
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
}

const STAGE_LABEL: Partial<Record<JobState, string>> = {
  verifying: "Verify",
  repairing: "Repair",
  extracting: "Extract",
  finalizing: "Finalize",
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
    speed: live ? p.speed : j.speed,
    eta: live ? p.etaSeconds : (j.eta_seconds ?? 0),
    filesDone: live && p.filesTotal > 0 ? p.filesDone : j.files_done,
    filesTotal: live && p.filesTotal > 0 ? p.filesTotal : j.files_total,
    stageProgress:
      p?.stage && p.stage === j.stage ? p.stageProgress : j.stage_progress,
  };
}

/** What a job held for propagation shows: when it starts, in the viewer's local time. */
export function propagationText(until?: string): string {
  const t = until ? new Date(until) : null;
  if (!t || Number.isNaN(t.getTime())) return "Waiting for propagation";
  const hhmm = t.toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
  return `Waiting for propagation until ${hhmm}`;
}

/** What a duplicate shows under its name: how it was recognised and which job it duplicates. */
export function duplicateNote(d: JobDuplicate): {
  text: string;
  warn: boolean;
  title: string;
} {
  const how =
    d.reason === "hash"
      ? "same NZB"
      : d.reason === "name"
        ? "same name and size"
        : (d.detail ?? "same release");
  const what = d.backup
    ? "backup of"
    : d.action === "fail"
      ? "not downloaded, duplicate of"
      : "duplicate of";
  return {
    text: `${what} ${d.original_name}`,
    warn: d.action !== "allow",
    title: `${how}; ${
      {
        allow: "added as usual",
        pause: "paused until you decide",
        fail: "not downloaded",
        backup: "starts if the original fails",
      }[d.action]
    }`,
  };
}

/** Second line under the name: what the design puts after the category chip. */
function notes(j: QueueJob, variant: Variant, f: ReturnType<typeof figures>) {
  const out: { text: string; warn?: boolean; title?: string }[] = [];
  if (j.state === "waiting_for_space" && j.needs_space_bytes > 0) {
    out.push({
      text: `needs ${formatBytes(j.needs_space_bytes)} free`,
      warn: true,
    });
  }
  if (j.held_by) {
    out.push({
      text:
        j.held_by.kind === "low_disk"
          ? "waiting for disk space"
          : j.held_by.kind === "propagation"
            ? propagationText(j.held_by.until)
            : `held by ${j.held_by.rule_name ?? "a schedule rule"}`,
      warn: true,
      title: j.held_by.message,
    });
  }
  if (j.duplicate) out.push(duplicateNote(j.duplicate));
  const h = j.health;
  if (
    h &&
    h.missing > 0 &&
    (j.state === "downloading" || j.state === "queued")
  ) {
    out.push({
      text:
        h.recoverable >= h.missing
          ? `${h.missing} articles missing, par2 covers them`
          : `${h.missing} articles missing, par2 covers ${h.recoverable}`,
      warn: h.recoverable < h.missing,
    });
  }
  if (j.state === "downloading" && f.filesTotal > 0) {
    out.push({ text: `${f.filesDone} of ${f.filesTotal} files` });
  }
  if (variant === "dashboard") {
    if (j.priority !== 0)
      out.push({
        text: `${(PRIORITY_LABEL[j.priority] ?? "").toLowerCase()} priority`,
      });
  } else {
    const a = ago(j.created_at);
    if (a) out.push({ text: a === "now" ? "added just now" : `added ${a}` });
  }
  if (j.source?.kind === "url" && j.source.client)
    out.push({ text: `from ${j.source.client}` });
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
        label: "Open details",
        icon: "file-text",
        onSelect: () => navigate("job", j.id),
      },
    ];
    if (j.state === "paused")
      items.push({
        label: "Resume",
        icon: "play",
        onSelect: () => actions.resume(j),
      });
    else if (canPause(j.state))
      items.push({
        label: "Pause",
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
        label: "Force start",
        icon: "zap",
        onSelect: () => actions.force(j),
      });
    }
    items.push(
      { divider: true },
      {
        label: "Move to top",
        icon: "chevrons-up",
        onSelect: () => actions.moveTo(j, 0),
      },
      {
        label: "Move up",
        icon: "chevron-up",
        onSelect: () => actions.moveTo(j, Math.max(0, j.position - 1)),
      },
      {
        label: "Move down",
        icon: "chevron-down",
        onSelect: () => actions.moveTo(j, j.position + 1),
      },
      {
        label: "Move to bottom",
        icon: "chevrons-down",
        onSelect: () => void actions.bulk([j.id], "move_bottom"),
      },
      { divider: true },
      { heading: "Priority" },
      ...[-1, 0, 1, 2].map((p) => ({
        label: PRIORITY_LABEL[p],
        icon: j.priority === p ? "check" : undefined,
        onSelect: () => actions.priority(j, p),
      })),
      { divider: true },
      {
        label: "Remove…",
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
          label={`Resume ${name}`}
          onClick={() => actions.resume(j)}
        />
      );
    if (j.state === "waiting_for_space")
      return (
        <IconButton
          icon="play"
          label={`Force start ${name}`}
          onClick={() => actions.force(j)}
        />
      );
    if (POST_STATES.includes(j.state))
      return (
        <IconButton
          icon="file-text"
          label={`View log of ${name}`}
          onClick={() => navigate("job", j.id)}
        />
      );
    if (j.state === "downloading" || (isQueue && canPause(j.state)))
      return (
        <IconButton
          icon="pause"
          label={`Pause ${name}`}
          onClick={() => actions.pause(j)}
        />
      );
    if (!isQueue)
      return (
        <IconButton
          icon="chevrons-up"
          label={`Move ${name} to top`}
          onClick={() => actions.moveTo(j, 0)}
        />
      );
    return (
      <IconButton
        icon="pause"
        label={`Pause ${name}`}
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
                aria-label="Select all shown"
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
            <th scope="col" style={{ width: isQueue ? "30%" : "31%" }}>
              Name
            </th>
            {isQueue && (
              <th scope="col" style={{ width: "7%" }}>
                Priority
              </th>
            )}
            <th scope="col" style={{ width: isQueue ? "13%" : "12%" }}>
              Status
            </th>
            <th scope="col" style={{ width: isQueue ? "15%" : "18%" }}>
              Progress
            </th>
            <th
              scope="col"
              style={{ width: isQueue ? "10%" : "8%", textAlign: "right" }}
            >
              {isQueue ? "Downloaded" : "Size"}
            </th>
            <th
              scope="col"
              style={{ width: isQueue ? "8%" : "9%", textAlign: "right" }}
            >
              Speed
            </th>
            <th
              scope="col"
              style={{ width: isQueue ? "5%" : "7%", textAlign: "right" }}
            >
              ETA
            </th>
            <th
              scope="col"
              style={{ width: isQueue ? "8%" : "10%", textAlign: "right" }}
            >
              Actions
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
                    label: "Propagating",
                  }
                : stateBadge(j.state);
            const post = POST_STATES.includes(j.state);
            const staged = post && j.state !== "finalizing";
            const pct = post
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
              over === j.id && dragging !== j.id ? "gz-drop" : "",
            ]
              .filter(Boolean)
              .join(" ");
            return (
              <tr
                key={j.id}
                data-job={j.id}
                className={cls}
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
                    title={sortable ? "Drag to reorder" : undefined}
                  >
                    <Icon name="grip-vertical" size={14} />
                    <Checkbox
                      aria-label={`Select ${j.name}`}
                      checked={selected.has(j.id)}
                      onChange={() => undefined}
                      onClick={(e) => toggle(j, e.shiftKey)}
                    />
                  </span>
                </td>
                <td>
                  <a
                    href={hrefFor("job", j.id)}
                    className="az-table__primary gz-name"
                  >
                    {j.name}
                  </a>
                  <small>
                    {j.category && (
                      <span className="gz-chip">{j.category}</span>
                    )}
                    {n.map((x, i) => (
                      <span key={i}>
                        {i > 0 || j.category ? " · " : ""}
                        <span
                          className={x.warn ? "gz-warn" : undefined}
                          title={x.title}
                        >
                          {x.text}
                        </span>
                      </span>
                    ))}
                  </small>
                </td>
                {isQueue && (
                  <td>
                    <Badge tone={PRIORITY_TONE[j.priority] ?? "neutral"}>
                      {PRIORITY_LABEL[j.priority] ?? String(j.priority)}
                    </Badge>
                  </td>
                )}
                <td>
                  <Badge tone={badge.tone} dot={badge.dot} icon={badge.icon}>
                    {badge.label}
                  </Badge>
                </td>
                <td data-col="progress">
                  <Meter
                    value={pct}
                    tone={post ? "sky" : "mint"}
                    valueLabel={
                      post
                        ? `${STAGE_LABEL[j.state] ?? "Finalize"}${staged ? ` ${pct}%` : ""}`
                        : `${pct}%`
                    }
                    className="gz-progress"
                  />
                </td>
                <td className="gz-mono gz-num" data-col="size">
                  {isQueue && f.total > 0 && !post
                    ? `${formatBytes(f.done)} / ${formatBytes(f.total)}`
                    : f.total > 0
                      ? formatBytes(f.total)
                      : "—"}
                </td>
                <td className="gz-mono gz-num gz-strong" data-col="speed">
                  {f.speed > 0 && j.state === "downloading"
                    ? formatSpeed(f.speed)
                    : "—"}
                </td>
                <td className="gz-mono gz-num" data-col="eta">
                  {eta}
                </td>
                <td style={{ textAlign: "right" }}>
                  <span className="gz-actions-cell">
                    {primary(j)}
                    {isQueue && j.position > 0 && (
                      <IconButton
                        icon="chevrons-up"
                        label={`Move ${j.name} to top`}
                        onClick={() => actions.moveTo(j, 0)}
                      />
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
  );
}
