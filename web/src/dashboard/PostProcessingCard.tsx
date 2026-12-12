import type { JobState, QueueJob } from "../api/types.ts";
import { Badge, Meter } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { hrefFor } from "../router.ts";

const STAGES: { state: JobState; label: string }[] = [
  { state: "verifying", label: "Verify" },
  { state: "repairing", label: "Repair" },
  { state: "extracting", label: "Extract" },
  { state: "finalizing", label: "Finalize" },
];

/** Where each post-processing job is: stage chips, workers busy and worker CPU. */
export function PostProcessingCard({ jobs }: { jobs: QueueJob[] }) {
  const live = useLive();
  const proc = live.stream.metrics?.process;
  const workers = jobs.filter(
    (j) => j.state === "repairing" || j.state === "extracting",
  ).length;
  const cpuMax = Math.max(100, (proc?.cpu_cores ?? 1) * 100);
  return (
    <section className="az-card gz-panel" aria-labelledby="dash-post">
      <h2 id="dash-post" className="gz-panel__title">
        Post-processing
      </h2>
      {jobs.length === 0 && (
        <p className="gz-panel__sub">
          Nothing is being verified, repaired or extracted.
        </p>
      )}
      {jobs.map((j) => {
        const cur = STAGES.findIndex((s) => s.state === j.state);
        const p = live.stream.progress[j.id];
        const frac = p?.stage && p.stage === j.stage ? p.stageProgress : j.stage_progress;
        return (
          <div key={j.id} className="gz-post">
            <a href={hrefFor("job", j.id)} className="gz-post__name">
              {j.name}
            </a>
            <div className="gz-post__chips">
              {STAGES.map((s, i) =>
                i < cur ? (
                  <Badge key={s.label} tone="good" icon="check">
                    {s.label}
                  </Badge>
                ) : i === cur ? (
                  <Badge key={s.label} tone="info" dot>
                    {frac > 0 ? `${s.label} ${Math.round(frac * 100)}%` : s.label}
                  </Badge>
                ) : (
                  <Badge key={s.label} tone="outline">
                    {s.label}
                  </Badge>
                ),
              )}
            </div>
          </div>
        );
      })}
      <div className="gz-post__foot gz-topline">
        <div className="gz-row" style={{ fontSize: 12 }}>
          <span>Workers busy</span>
          <span className="gz-mono">
            {workers} {workers === 1 ? "job" : "jobs"} repairing or extracting
          </span>
        </div>
        {proc && (
          <Meter
            value={Math.min(cpuMax, proc.worker_cpu_percent)}
            max={cpuMax}
            tone="auto"
            label="Worker CPU"
            valueLabel={`${Math.round(proc.worker_cpu_percent)}%`}
          />
        )}
      </div>
    </section>
  );
}
