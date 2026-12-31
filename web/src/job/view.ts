import { useMemo } from "react";
import type { Job, JobSettings, QueueJob } from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";

/**
 * The job as the screens show it: the detail's progress block with the job on top, and for a
 * running job the stream's numbers, which are fresher than the last fetch. Shared by the full
 * page and the pane of Downloads.
 */
export function useMergedJob(
  id: string,
  job: Job | undefined,
  settings: JobSettings | undefined,
  filesTotal: number | undefined,
): QueueJob | null {
  const live = useLive();
  const prog = live.stream.progress[id];
  return useMemo(() => {
    if (!job) return null;
    const base: QueueJob = settings?.progress ?? {
      ...job,
      position: 0,
      bytes_done: 0,
      bytes_total: job.bytes,
      progress: 0,
      speed: 0,
      eta_seconds: null,
      stage: "",
      stage_progress: 0,
      files_total: filesTotal ?? 0,
      files_done: 0,
      needs_space_bytes: 0,
    };
    const merged: QueueJob = { ...base, ...job };
    if (prog && job.state === "downloading" && Date.now() - prog.at < 5000) {
      merged.bytes_done = prog.bytesDone;
      merged.bytes_total = prog.bytesTotal || merged.bytes_total;
      merged.speed = prog.speed;
      merged.eta_seconds = prog.speed > 0 ? prog.etaSeconds : null;
      merged.files_done = prog.filesDone;
      merged.files_total = prog.filesTotal || merged.files_total;
    }
    // Verify, repair and extract report how far they are on the stream.
    if (prog?.stage && prog.stage === merged.stage)
      merged.stage_progress = prog.stageProgress;
    if (merged.bytes_total > 0)
      merged.progress = Math.min(merged.bytes_done / merged.bytes_total, 1);
    return merged;
  }, [job, settings, prog, filesTotal]);
}
