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

export const STATE_LABEL: Record<JobState, string> = {
  submitted: "Submitted",
  fetching_nzb: "Fetching NZB",
  queued: "Queued",
  downloading: "Downloading",
  verifying: "Verifying",
  repairing: "Repairing",
  extracting: "Extracting",
  finalizing: "Finalizing",
  completed: "Completed",
  paused: "Paused",
  waiting_for_space: "Waiting for disk space",
  failed: "Failed",
  cancelled: "Cancelled",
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
  [-1]: "Low",
  0: "Normal",
  1: "High",
  2: "Force",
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
      return { tone: "info", dot: true, label: "Downloading" };
    case "verifying":
      return { tone: "info", icon: "shield-check", label: "Verifying" };
    case "repairing":
      return { tone: "info", icon: "wrench", label: "Repairing" };
    case "extracting":
      return { tone: "info", icon: "package-open", label: "Extracting" };
    case "finalizing":
      return { tone: "info", icon: "flag", label: "Finalizing" };
    case "waiting_for_space":
      return { tone: "warn", icon: "hard-drive", label: "Waiting for space" };
    case "paused":
      return { tone: "outline", icon: "pause", label: "Paused" };
    case "fetching_nzb":
      return { tone: "neutral", icon: "link", label: "Fetching NZB" };
    case "submitted":
      return { tone: "neutral", label: "Submitted" };
    case "queued":
      return { tone: "neutral", label: "Queued" };
    case "completed":
      return { tone: "good", icon: "circle-check", label: "Completed" };
    case "failed":
      return { tone: "bad", icon: "circle-x", label: "Failed" };
    default:
      return { tone: "neutral", label: STATE_LABEL[s] };
  }
}

/** "added 12 min ago" style age. */
export function ago(iso: string, now = Date.now()): string {
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return "";
  const s = Math.max(0, Math.round((now - t) / 1000));
  if (s < 60) return "now";
  const m = Math.round(s / 60);
  if (m < 60) return `${m} min ago`;
  const h = Math.round(m / 60);
  if (h < 48) return `${h} h ago`;
  return `${Math.round(h / 24)} d ago`;
}
