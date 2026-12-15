import { Badge, Icon } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import {
  CLASS_TONE,
  classLabel,
  reasonText,
  type Forecast,
  classShort,
  type ForecastReason,
  type QueueForecast,
} from "./model.ts";
import "./forecast.css";

const SEVERITY_ICON: Record<ForecastReason["severity"], string> = {
  info: "circle-check",
  warn: "triangle-alert",
  bad: "circle-x",
};

/** The class of a forecast as a badge. */
export function ForecastBadge({ forecast }: { forecast: Forecast }) {
  return (
    <Badge
      tone={CLASS_TONE[forecast.class]}
      icon={
        forecast.class === "likely"
          ? "circle-check"
          : forecast.class === "unknown"
            ? "circle-help"
            : "triangle-alert"
      }
    >
      {classLabel(forecast.class)}
    </Badge>
  );
}

/** The reasons of a forecast, worst first. */
export function ForecastReasons({
  forecast,
  name,
}: {
  forecast: Forecast;
  name: string;
}) {
  if (forecast.reasons.length === 0) return null;
  return (
    <ul
      className="gz-fc-reasons"
      aria-label={t("forecast.reasons.aria", { name })}
    >
      {forecast.reasons.map((r, i) => (
        <li
          key={`${r.code}-${i}`}
          className={`gz-fc-reason gz-fc-reason--${r.severity}`}
        >
          <Icon name={SEVERITY_ICON[r.severity]} size={12} />
          <span>{reasonText(r)}</span>
        </li>
      ))}
    </ul>
  );
}

/**
 * The forecast of a queued job in the queue list: a small badge for doubtful
 * and unlikely only (a likely job shows nothing, to keep the list quiet). The
 * first reason is its tooltip and, with the class, its accessible text.
 */
export function QueueForecastBadge({
  forecast,
}: {
  forecast: QueueForecast | null | undefined;
}) {
  if (
    !forecast ||
    (forecast.class !== "doubtful" && forecast.class !== "unlikely")
  )
    return null;
  const reason = forecast.reason ? reasonText(forecast.reason) : "";
  const label = t("forecast.queue.label", {
    class: classLabel(forecast.class),
    reason,
  });
  return (
    <span className="gz-fc-q" title={reason || classLabel(forecast.class)}>
      <span aria-hidden="true">
        <Badge tone={CLASS_TONE[forecast.class]} icon="triangle-alert">
          {classShort(forecast.class)}
        </Badge>
      </span>
      <span className="sr-only">{label}</span>
    </span>
  );
}
