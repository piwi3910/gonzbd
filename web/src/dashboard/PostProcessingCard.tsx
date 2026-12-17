import type { JobState, QueueJob } from "../api/types.ts";
import { cores } from "../diagnostics/model.ts";
import { Badge, Meter } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
import { hrefFor } from "../router.ts";

const STAGES = (): { state: JobState; label: string }[] => [
  { state: "verifying", label: t("dashboard.post.verify") },
  { state: "repairing", label: t("dashboard.post.repair") },
  { state: "extracting", label: t("dashboard.post.extract") },
  { state: "finalizing", label: t("dashboard.post.finalize") },
];

/** Where each post-processing job is: stage chips, workers busy and worker CPU. */
export function PostProcessingCard({ jobs }: { jobs: QueueJob[] }) {
  const live = useLive();
  const stages = STAGES();
  const proc = live.stream.metrics?.process;
  // Count the processes when the server reports them, so a worker that
  // outlived its job shows; older servers give the jobs in those stages.
  const workers =
    proc?.workers_live ??
    jobs.filter((j) => j.state === "repairing" || j.state === "extracting")
      .length;
  const cpuMax = Math.max(100, (proc?.cpu_cores ?? 1) * 100);
  return (
    <section className="az-card gz-panel" aria-labelledby="dash-post">
      <h2 id="dash-post" className="gz-panel__title">
        {t("dashboard.post.title")}
      </h2>
      {jobs.length === 0 && (
        <p className="gz-panel__sub">{t("dashboard.post.empty")}</p>
      )}
      {jobs.map((j) => {
        const cur = stages.findIndex((s) => s.state === j.state);
        const p = live.stream.progress[j.id];
        const frac =
          p?.stage && p.stage === j.stage ? p.stageProgress : j.stage_progress;
        return (
          <div key={j.id} className="gz-post">
            <a href={hrefFor("job", j.id)} className="gz-post__name">
              {j.name}
            </a>
            <div className="gz-post__chips">
              {stages.map((s, i) =>
                i < cur ? (
                  <Badge key={s.label} tone="good" icon="check">
                    {s.label}
                  </Badge>
                ) : i === cur ? (
                  <Badge key={s.label} tone="info" dot>
                    {frac > 0
                      ? t("dashboard.post.stagePercent", {
                          label: s.label,
                          percent: formatNumber(Math.round(frac * 100)),
                        })
                      : s.label}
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
          <span>{t("dashboard.post.workersBusy")}</span>
          <span className="gz-mono">
            {t("dashboard.post.workersJobs", { count: workers })}
          </span>
        </div>
        {proc && (
          <Meter
            value={Math.min(cpuMax, proc.worker_cpu_percent)}
            max={cpuMax}
            tone="auto"
            label={t("dashboard.post.workerCpu")}
            valueLabel={t("dashboard.post.workerCpuValue", {
              percent: formatNumber(Math.round(proc.worker_cpu_percent)),
              cores: cores(proc.worker_cpu_percent),
            })}
          />
        )}
      </div>
    </section>
  );
}
