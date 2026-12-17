// What the browser tab, the favicon and the app badge say about the queue:
// derived from the queue summary and the live job progress the shell already
// holds, so nothing here asks the server for more.

import type { QueueStage, QueueSummary } from "../api/types.ts";
import {
  speedFrom,
  STALE_MS,
  type Digest,
  type Progress,
} from "../events/stream.ts";
import { formatPercent, formatSpeed } from "../format.ts";
import { t } from "../i18n/index.ts";
import { groupCount, STATE_LABEL } from "../queue/model.ts";

type Stage = "verifying" | "repairing" | "extracting" | "finalizing";

export type TabStatus =
  | { kind: "idle" }
  | {
      kind: "downloading";
      /** Bytes per second; 0 when no job reports a speed yet. */
      speed: number;
      /** Jobs downloading or waiting to. */
      queued: number;
      /** Overall progress of the queue, 0..100, or null when unknown. */
      percent: number | null;
    }
  | { kind: "paused"; queued: number }
  | { kind: "processing"; stage: Stage; percent: number | null };

export const IDLE: TabStatus = { kind: "idle" };

const STAGE_OF: Partial<Record<QueueStage, Stage>> = {
  verify: "verifying",
  repair: "repairing",
  extract: "extracting",
  finalize: "finalizing",
};

const POST: Stage[] = ["verifying", "repairing", "extracting", "finalizing"];

const clampPercent = (share: number): number =>
  Math.max(0, Math.min(100, Math.floor(share * 100)));

/** The state of the queue as the tab shows it. `now` ages out stale progress and digest. */
export function deriveStatus(
  summary: QueueSummary | null,
  progress: Record<string, Progress>,
  now: number,
  digest: Digest = { metrics: null, metricsAt: 0 },
): TabStatus {
  if (!summary) return IDLE;
  const counts = summary.counts;
  const queued = groupCount(counts, ["downloading", "queued"]);
  const processing = groupCount(counts, ["postprocessing"]);
  const live = Object.values(progress).filter((p) => now - p.at <= STALE_MS);
  if (queued > 0 && summary.downloads_paused) return { kind: "paused", queued };
  if (queued > 0) {
    const speed = speedFrom(progress, digest, now);
    const percent =
      summary.bytes_total > 0
        ? clampPercent(1 - summary.bytes_remaining / summary.bytes_total)
        : null;
    return { kind: "downloading", speed: Math.max(0, speed), queued, percent };
  }
  if (processing > 0) {
    const running = live.find((p) => STAGE_OF[p.stage]);
    const stage =
      (running && STAGE_OF[running.stage]) ??
      POST.find((s) => (counts[s] ?? 0) > 0) ??
      "extracting";
    return {
      kind: "processing",
      stage,
      percent: running ? clampPercent(running.stageProgress) : null,
    };
  }
  return IDLE;
}

/** The text put before the page title, or "" when the tab says nothing extra. */
export function statusPrefix(s: TabStatus): string {
  switch (s.kind) {
    case "idle":
      return "";
    case "paused":
      return `⏸ ${t("tabstatus.paused")} · ${t("tabstatus.queued", { count: s.queued })}`;
    case "processing":
      return (
        `⚙ ${STATE_LABEL[s.stage]}` +
        (s.percent == null ? "" : ` ${formatPercent(s.percent / 100)}`)
      );
    case "downloading": {
      const parts = [
        ...(s.speed > 0 ? [formatSpeed(s.speed)] : []),
        t("tabstatus.queued", { count: s.queued }),
        ...(s.percent == null ? [] : [formatPercent(s.percent / 100)]),
      ];
      return `↓ ${parts.join(" · ")}`;
    }
  }
}

/** The page title with the status in front of it. */
export const composeTitle = (base: string, s: TabStatus): string => {
  const prefix = statusPrefix(s);
  return prefix ? `${prefix} — ${base}` : base;
};

/** The number on the app icon: jobs downloading, waiting or being processed. */
export function badgeCount(summary: QueueSummary | null): number {
  if (!summary) return 0;
  return groupCount(summary.counts, [
    "downloading",
    "queued",
    "postprocessing",
  ]);
}
