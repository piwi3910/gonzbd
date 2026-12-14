import { useVerdict } from "../diagnostics/hooks.ts";
import { limitLabel } from "../diagnostics/model.ts";
import { localizeRates, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { hrefFor } from "../router.ts";

/** The "Bottleneck" line under the throughput chart: the verdict endpoint's likely limit, linking to Diagnostics. */
export function Bottleneck() {
  useSpeedMode();
  const { data } = useVerdict("5m");
  if (!data) return null;
  const confidence =
    data.cause === "unknown" ? "" : ` (${data.confidence_label})`;
  return (
    <span>
      {t("dashboard.bottleneck.label")}{" "}
      <a
        className="gz-bottleneck"
        href={hrefFor("diagnostics")}
        title={localizeRates(data.summary)}
      >
        <b>{limitLabel(data)}</b>
      </a>
      {confidence}
    </span>
  );
}
