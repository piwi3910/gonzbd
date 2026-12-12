import { useEffect, useState } from "react";
import type { JobDetail } from "../api/types.ts";
import { Alert, Badge, PropertyList } from "../ds/index.ts";
import { formatBytes, formatDate } from "../format.ts";
import { getJobDetail } from "../queue/actions.ts";
import { STATE_LABEL } from "../queue/model.ts";
import { hrefFor } from "../router.ts";
import { LoadingBlock } from "../states/States.tsx";
import { PageHead } from "./PageHead.tsx";

/** One job: its properties and the state transitions the server recorded. */
export function JobPage({ id }: { id: string }) {
  const [detail, setDetail] = useState<JobDetail | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!id) return;
    let alive = true;
    getJobDetail(id).then(
      (d) => alive && setDetail(d),
      (e: unknown) =>
        alive &&
        setError(e instanceof Error ? e.message : "Could not load the job"),
    );
    return () => {
      alive = false;
    };
  }, [id]);

  if (!id)
    return (
      <>
        <PageHead eyebrow="Queue" title="Job" />
        <Alert tone="info">
          Pick a job from the <a href={hrefFor("queue")}>queue</a> or history to
          see it here.
        </Alert>
      </>
    );
  if (error)
    return (
      <Alert tone="bad" title="Could not load the job">
        {error}
      </Alert>
    );
  if (!detail)
    return <LoadingBlock label="Loading the job…" cards={0} rows={3} />;
  const { job, transitions } = detail;
  return (
    <>
      <PageHead
        eyebrow="Job"
        title={job.name}
        sub={
          <Badge
            tone={
              job.state === "failed"
                ? "bad"
                : job.state === "completed"
                  ? "good"
                  : "info"
            }
          >
            {STATE_LABEL[job.state]}
          </Badge>
        }
      />
      {job.explanation && (
        <Alert tone={job.state === "failed" ? "bad" : "info"}>
          {job.explanation}
        </Alert>
      )}
      <section className="az-card gz-panel" aria-labelledby="job-props">
        <h2 id="job-props" className="gz-panel__title">
          Properties
        </h2>
        <PropertyList
          items={[
            { label: "Category", value: job.category || "—" },
            { label: "Priority", value: String(job.priority) },
            { label: "Size", value: formatBytes(job.bytes), mono: true },
            { label: "Added", value: formatDate(job.created_at), mono: true },
            { label: "Updated", value: formatDate(job.updated_at), mono: true },
            { label: "Id", value: job.id, mono: true },
          ]}
        />
      </section>
      <section className="az-card gz-panel" aria-labelledby="job-trans">
        <h2 id="job-trans" className="gz-panel__title">
          Timeline
        </h2>
        {transitions.length === 0 && (
          <p className="gz-panel__sub">No transitions recorded.</p>
        )}
        {transitions.map((t, i) => (
          <div key={i} className="gz-row gz-recent">
            <span>
              {t.from || "new"} {"→"} {t.to}
              {t.explanation ? ` · ${t.explanation}` : ""}
            </span>
            <span className="gz-mono">{formatDate(t.at)}</span>
          </div>
        ))}
      </section>
    </>
  );
}
