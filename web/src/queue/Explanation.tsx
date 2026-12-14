import { t } from "../i18n/index.ts";
import { useState } from "react";
import type { Job, JobDetail } from "../api/types.ts";
import { formatDate } from "../format.ts";
import { getJobDetail } from "./actions.ts";
import { hasProblem } from "./model.ts";

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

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
      <p>{job.explanation || t("queue.explanation.none")}</p>
      <details onToggle={onToggle}>
        <summary>{t("queue.explanation.technical")}</summary>
        {err && <p role="alert">{err}</p>}
        {!detail && !err && <p>{t("queue.explanation.loading")}</p>}
        {detail && (
          <ol className="transitions">
            {detail.transitions.map((tr, i) => (
              <li key={i}>
                <time dateTime={tr.at}>{formatDate(tr.at)}</time>{" "}
                {tr.from || t("queue.explanation.start")} &rarr; {tr.to}
                {tr.explanation && (
                  <span className="muted"> &mdash; {tr.explanation}</span>
                )}
              </li>
            ))}
          </ol>
        )}
      </details>
    </div>
  );
}
