import { t } from "../i18n/index.ts";
import { ForecastBadge, ForecastReasons } from "./ForecastView.tsx";
import type { ForecastRecord } from "./model.ts";
import "./forecast.css";

/**
 * The completion forecast of a job: the badge, the reasons, and once the job
 * has ended, what happened. It is made in the background after the job is
 * added, so the card appears a moment later.
 */
export function ForecastCard({
  record,
  name,
}: {
  record: ForecastRecord | null;
  name: string;
}) {
  if (!record) return null;
  return (
    <section className="az-card gz-panel" aria-labelledby="job-forecast">
      <div className="gz-panel__head">
        <div>
          <h2 id="job-forecast" className="gz-panel__title">
            {t("forecast.card.title")}
          </h2>
          <p className="gz-panel__sub">{t("forecast.card.sub")}</p>
        </div>
      </div>
      <div className="gz-fc-card">
        <div>
          <ForecastBadge forecast={record} />
        </div>
        <ForecastReasons forecast={record} name={name} />
        {/* i18n: forecast.outcome.* */}
        {record.outcome && (
          <p className="gz-fc-note">
            {t("forecast.card.outcome", {
              what: t(`forecast.outcome.${record.outcome}`),
            })}
          </p>
        )}
        <p className="gz-fc-note">{t("forecast.note")}</p>
      </div>
    </section>
  );
}
