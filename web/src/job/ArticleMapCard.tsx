import { t } from "../i18n/index.ts";
import { useState } from "react";
import type { ArticleMap, Healthcheck } from "../api/types.ts";
import { Alert, Button, ChartLegend } from "../ds/index.ts";
import { formatPercent } from "../format.ts";
import { runHealthcheck } from "./api.ts";
import { cellTitle, cellTone, healthDetail, healthTitle } from "./model.ts";

const legend = () => [
  { label: t("job.articleMap.legend.done"), color: "var(--az-brand-mint)" },
  { label: t("job.articleMap.legend.inFlight"), color: "var(--az-sky-light)" },
  {
    label: t("job.articleMap.legend.missingRecoverable"),
    color: "var(--az-warn)",
  },
  { label: t("job.articleMap.legend.missing"), color: "var(--az-bad)" },
  { label: t("job.articleMap.legend.pending"), color: "var(--az-track)" },
];

const VERDICT_TONE: Record<
  Healthcheck["verdict"],
  "good" | "warn" | "bad" | "info"
> = {
  healthy: "good",
  repairable: "warn",
  likely_to_fail: "bad",
  unknown: "info",
};

/** What the numbers of the map say, in a sentence. */
export function mapNote(m: ArticleMap): string {
  const lost = m.totals.missing + m.totals.missing_recoverable;
  if (m.total_articles === 0) return t("job.articleMap.unknown");
  if (lost === 0) return t("job.articleMap.noneMissing");
  const where = m.worst_files.map((f) => f.name).join(", ");
  return t("job.articleMap.cluster", {
    where,
    lost,
    recoverable: m.totals.missing_recoverable,
    blocks: m.recovery_blocks,
  });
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
      setErr(e instanceof Error ? e.message : t("job.articleMap.checkFailed"));
    } finally {
      setBusy(false);
    }
  }

  const tone = check ? (VERDICT_TONE[check.verdict] ?? "info") : null;
  return (
    <section className="az-card gz-panel" aria-labelledby="job-map">
      <div className="gz-panel__head">
        <div>
          <h2 id="job-map" className="gz-panel__title">
            {t("job.articleMap.title")}
          </h2>
          <p className="gz-panel__sub">
            {map && map.total_articles > 0
              ? t("job.articleMap.sub", {
                  perBucket: map.per_bucket,
                  total: map.total_articles,
                })
              : t("job.articleMap.subGroup")}
          </p>
        </div>
        <div className="gz-job-maphead">
          <ChartLegend items={legend()} />
          <Button
            variant="secondary"
            size="sm"
            icon="stethoscope"
            disabled={busy || !canCheck}
            onClick={() => void run()}
          >
            {busy ? t("job.articleMap.checking") : t("job.articleMap.check")}
          </Button>
        </div>
      </div>
      <div
        className="gz-job-map"
        role="img"
        aria-label={
          map
            ? t("job.articleMap.aria", {
                done: String(map.totals.done),
                total: String(map.total_articles),
                lost: String(
                  map.totals.missing + map.totals.missing_recoverable,
                ),
              })
            : t("job.articleMap.title")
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
        {map ? mapNote(map) : t("job.articleMap.loading")}
      </p>
      {err && <Alert tone="bad">{err}</Alert>}
      {check && tone && (
        <Alert
          tone={tone}
          title={healthTitle(check.verdict)}
          icon="stethoscope"
        >
          {healthDetail(check)}
          {check.predicted_completeness !== null &&
            ` ${t("job.articleMap.predicted", {
              completeness: formatPercent(check.predicted_completeness, 1),
              coverage: formatPercent(check.par2_coverage, 0),
              blocks: check.par2_blocks,
              sampled: check.sampled,
            })}`}
          {check.servers.length > 0 && (
            <>
              {" "}
              {check.servers
                .map((s) =>
                  s.error
                    ? `${s.name}: ${s.error}`
                    : t("job.articleMap.serverHas", {
                        name: s.name,
                        present: s.present,
                        sampled: s.sampled,
                      }),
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
