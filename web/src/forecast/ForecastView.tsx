import { Badge, Icon } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import {
  CLASS_TONE,
  classLabel,
  reasonText,
  type Forecast,
  type ForecastReason,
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
