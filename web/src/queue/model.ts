import { t } from "../i18n/index.ts";
import type { Job, JobState } from "../api/types.ts";

const TERMINAL: JobState[] = ["completed", "failed", "cancelled"];

/**
 * Folds "jobs" topic snapshots into the visible rows. A snapshot for a job we
 * do not show, or one that left the queue, cannot be placed correctly (order,
 * paging), so it asks for a refetch instead.
 */
export function applyJobUpdates(
  rows: Job[],
  updates: Job[],
): { rows: Job[]; refetch: boolean } {
  let refetch = false;
  const byId = new Map(rows.map((r) => [r.id, r]));
  for (const u of updates) {
    if (!byId.has(u.id) || TERMINAL.includes(u.state)) refetch = true;
    else byId.set(u.id, u);
  }
  return { rows: rows.map((r) => byId.get(r.id) ?? r), refetch };
}

// The labels read the language when they are looked up, so they follow it.
export const STATE_LABEL: Record<JobState, string> = {
  get submitted() {
    return t("queue.state.submitted");
  },
  get fetching_nzb() {
    return t("queue.state.fetching_nzb");
  },
  get queued() {
    return t("queue.state.queued");
  },
  get downloading() {
    return t("queue.state.downloading");
  },
  get verifying() {
    return t("queue.state.verifying");
  },
  get repairing() {
    return t("queue.state.repairing");
  },
  get extracting() {
    return t("queue.state.extracting");
  },
  get finalizing() {
    return t("queue.state.finalizing");
  },
  get completed() {
    return t("queue.state.completed");
  },
  get paused() {
    return t("queue.state.paused");
  },
  get waiting_for_space() {
    return t("queue.state.waiting_for_space");
  },
  get failed() {
    return t("queue.state.failed");
  },
  get cancelled() {
    return t("queue.state.cancelled");
  },
};

export const canPause = (s: JobState) =>
  s === "queued" ||
  s === "downloading" ||
  s === "submitted" ||
  s === "fetching_nzb";

export const hasProblem = (s: JobState) =>
  s === "failed" || s === "waiting_for_space";

export type StateGroup =
  "downloading" | "postprocessing" | "queued" | "paused" | "attention";

export const GROUP_STATES: Record<StateGroup, JobState[]> = {
  downloading: ["downloading"],
  postprocessing: ["verifying", "repairing", "extracting", "finalizing"],
  queued: ["submitted", "fetching_nzb", "queued"],
  paused: ["paused"],
  attention: ["waiting_for_space"],
};

export const POST_STATES = GROUP_STATES.postprocessing;

/** Jobs in these groups, summed from the per-state counts of the queue summary. */
export function groupCount(
  counts: Record<string, number> | undefined,
  groups: StateGroup[],
): number {
  if (!counts) return 0;
  return groups
    .flatMap((g) => GROUP_STATES[g])
    .reduce((a, s) => a + (counts[s] ?? 0), 0);
}

export const statesOf = (groups: StateGroup[]): string[] =>
  groups.flatMap((g) => GROUP_STATES[g]);

export const PRIORITY_LABEL: Record<number, string> = {
  get [-1]() {
    return t("queue.priority.low");
  },
  get 0() {
    return t("queue.priority.normal");
  },
  get 1() {
    return t("queue.priority.high");
  },
  get 2() {
    return t("queue.priority.force");
  },
};
export const PRIORITY_TONE: Record<number, string> = {
  [-1]: "outline",
  0: "neutral",
  1: "warn",
  2: "bad",
};

/** Badge look of a job state, as in the design: tone, icon, dot, short label. */
export function stateBadge(s: JobState): {
  tone: string;
  icon?: string;
  dot?: boolean;
  label: string;
} {
  switch (s) {
    case "downloading":
      return { tone: "info", dot: true, label: t("queue.state.downloading") };
    case "verifying":
      return {
        tone: "info",
        icon: "shield-check",
        label: t("queue.state.verifying"),
      };
    case "repairing":
      return {
        tone: "info",
        icon: "wrench",
        label: t("queue.state.repairing"),
      };
    case "extracting":
      return {
        tone: "info",
        icon: "package-open",
        label: t("queue.state.extracting"),
      };
    case "finalizing":
      return { tone: "info", icon: "flag", label: t("queue.state.finalizing") };
    case "waiting_for_space":
      return {
        tone: "warn",
        icon: "hard-drive",
        label: t("queue.state.waitingForSpace"),
      };
    case "paused":
      return { tone: "outline", icon: "pause", label: t("queue.state.paused") };
    case "fetching_nzb":
      return {
        tone: "neutral",
        icon: "link",
        label: t("queue.state.fetching_nzb"),
      };
    case "submitted":
      return { tone: "neutral", label: t("queue.state.submitted") };
    case "queued":
      return { tone: "neutral", label: t("queue.state.queued") };
    case "completed":
      return {
        tone: "good",
        icon: "circle-check",
        label: t("queue.state.completed"),
      };
    case "failed":
      return { tone: "bad", icon: "circle-x", label: t("queue.state.failed") };
    default:
      return { tone: "neutral", label: STATE_LABEL[s] };
  }
}

/** "added 12 min ago" style age. */
export function ago(iso: string, now = Date.now()): string {
  const at = new Date(iso).getTime();
  if (Number.isNaN(at)) return "";
  const s = Math.max(0, Math.round((now - at) / 1000));
  if (s < 60) return t("queue.ago.now");
  const m = Math.round(s / 60);
  if (m < 60) return t("queue.ago.minutes", { n: m });
  const h = Math.round(m / 60);
  if (h < 48) return t("queue.ago.hours", { n: h });
  return t("queue.ago.days", { n: Math.round(h / 24) });
}
