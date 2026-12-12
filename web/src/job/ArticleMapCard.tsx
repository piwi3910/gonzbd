import { useState } from "react";
import type { ArticleMap, Healthcheck } from "../api/types.ts";
import { Alert, Button, ChartLegend } from "../ds/index.ts";
import { runHealthcheck } from "./api.ts";
import { cellTitle, cellTone } from "./model.ts";

const LEGEND = [
  { label: "Done", color: "var(--az-brand-mint)" },
  { label: "In flight", color: "var(--az-sky-light)" },
  { label: "Missing, recoverable", color: "var(--az-warn)" },
  { label: "Missing", color: "var(--az-bad)" },
  { label: "Pending", color: "var(--az-track)" },
];

const VERDICT: Record<
  Healthcheck["verdict"],
  { tone: "good" | "warn" | "bad" | "info"; title: string }
> = {
  healthy: { tone: "good", title: "Health check: complete on the servers" },
  repairable: { tone: "warn", title: "Health check: repairable with PAR2" },
  likely_to_fail: { tone: "bad", title: "Health check: likely to fail" },
  unknown: { tone: "info", title: "Health check: no answer" },
};

const pct = (v: number, digits = 1) => `${(v * 100).toFixed(digits)}%`;

/** What the numbers of the map say, in a sentence. */
export function mapNote(m: ArticleMap): string {
  const lost = m.totals.missing + m.totals.missing_recoverable;
  if (m.total_articles === 0) return "The articles are not known yet.";
  if (lost === 0) return "No article is missing so far.";
  const where = m.worst_files.map((f) => f.name).join(", ");
  return (
    `Missing articles cluster in ${where}. ${lost.toLocaleString()} missing; ` +
    `${m.totals.missing_recoverable.toLocaleString()} are recoverable from par2 ` +
    `(${m.recovery_blocks.toLocaleString()} blocks available).`
  );
}

/** The article map: one cell per bucket of articles, in file order. */
export function ArticleMapCard({
  map,
  jobId,
  canCheck,
}: {
  map: ArticleMap | null;
  jobId: string;
  /** The job has an NZB to sample (not while it is being fetched). */
  canCheck: boolean;
}) {
  const [check, setCheck] = useState<Healthcheck | null>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");

  async function run() {
    setBusy(true);
    setErr("");
    try {
      setCheck(await runHealthcheck(jobId));
    } catch (e) {
      setErr(e instanceof Error ? e.message : "The health check failed");
    } finally {
      setBusy(false);
    }
  }

  const v = check ? VERDICT[check.verdict] : null;
  return (
    <section className="az-card gz-panel" aria-labelledby="job-map">
      <div className="gz-panel__head">
        <div>
          <h2 id="job-map" className="gz-panel__title">
            Article map
          </h2>
          <p className="gz-panel__sub">
            {map && map.total_articles > 0
              ? `Each cell is ${map.per_bucket.toLocaleString()} article${map.per_bucket === 1 ? "" : "s"} of ${map.total_articles.toLocaleString()}, in file order`
              : "Each cell is a group of articles, in file order"}
          </p>
        </div>
        <div className="gz-job-maphead">
          <ChartLegend items={LEGEND} />
          <Button
            variant="secondary"
            size="sm"
            icon="stethoscope"
            disabled={busy || !canCheck}
            onClick={() => void run()}
          >
            {busy ? "Checking…" : "Check health"}
          </Button>
        </div>
      </div>
      <div
        className="gz-job-map"
        role="img"
        aria-label={
          map
            ? `Article map: ${map.totals.done} of ${map.total_articles} articles done, ${map.totals.missing + map.totals.missing_recoverable} missing`
            : "Article map"
        }
      >
        {(map?.cells ?? []).map((c, i) => (
          <span
            key={i}
            className={`gz-job-cell gz-job-cell--${cellTone(c)}`}
            title={cellTitle(c)}
          />
        ))}
      </div>
      <p className="gz-panel__sub gz-job-note">
        {map ? mapNote(map) : "Loading the article map…"}
      </p>
      {err && <Alert tone="bad">{err}</Alert>}
      {check && v && (
        <Alert tone={v.tone} title={v.title} icon="stethoscope">
          {check.detail}
          {check.predicted_completeness !== null &&
            ` Predicted completeness ${pct(check.predicted_completeness)}, PAR2 coverage ${pct(check.par2_coverage, 0)} (${check.par2_blocks.toLocaleString()} blocks), from ${check.sampled} sampled articles.`}
          {check.servers.length > 0 && (
            <>
              {" "}
              {check.servers
                .map((s) =>
                  s.error
                    ? `${s.name}: ${s.error}`
                    : `${s.name} has ${s.present} of ${s.sampled}`,
                )
                .join("; ")}
              .
            </>
          )}
        </Alert>
      )}
    </section>
  );
}
