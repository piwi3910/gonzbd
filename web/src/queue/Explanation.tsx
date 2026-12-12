import { useState } from "react";
import type { Job, JobDetail } from "../api/types.ts";
import { formatDate } from "../format.ts";
import { getJobDetail } from "./actions.ts";
import { hasProblem } from "./model.ts";

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

/** Plain-language explanation for failed/blocked jobs, with transitions on demand. */
export function Explanation({ job }: { job: Job }) {
  const [detail, setDetail] = useState<JobDetail | null>(null);
  const [err, setErr] = useState("");
  if (!hasProblem(job.state) && !job.explanation) return null;

  function onToggle(e: React.SyntheticEvent<HTMLDetailsElement>) {
    if (!e.currentTarget.open || detail) return;
    getJobDetail(job.id).then(setDetail, (x: unknown) => setErr(message(x)));
  }

  return (
    <div className="explanation">
      <p>{job.explanation || "No explanation was recorded for this job."}</p>
      <details onToggle={onToggle}>
        <summary>Technical details</summary>
        {err && <p role="alert">{err}</p>}
        {!detail && !err && <p>Loading...</p>}
        {detail && (
          <ol className="transitions">
            {detail.transitions.map((t, i) => (
              <li key={i}>
                <time dateTime={t.at}>{formatDate(t.at)}</time>{" "}
                {t.from || "start"} &rarr; {t.to}
                {t.explanation && (
                  <span className="muted"> &mdash; {t.explanation}</span>
                )}
              </li>
            ))}
          </ol>
        )}
      </details>
    </div>
  );
}
