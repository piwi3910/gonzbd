import {
  formatBytes,
  formatFixed,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import type { SpeedTestResult } from "./health.ts";
import { ago } from "./model.ts";
import { speedErrorText, speedNoteText } from "./speedText.ts";

function Kv({ label, value }: { label: string; value: string }) {
  return (
    <div className="gz-kv">
      <span>{label}</span>
      <span className="gz-mono">{value}</span>
    </div>
  );
}

const stateText = (s: SpeedTestResult["state"]): string => {
  switch (s) {
    case "cancelled":
      return t("diagnostics.speed.state.cancelled");
    case "skipped":
      return t("diagnostics.speed.state.skipped");
    case "failed":
      return t("diagnostics.speed.state.failed");
    default:
      return t("diagnostics.speed.state.done");
  }
};

/**
 * The last result of a test of one protocol (the web address or a remote source): the speed in the unit
 * of the user's bytes/bits setting, what was read and how long it took, and, when it failed or measured
 * only part, the sentence of its code in the language in force.
 */
export function SpeedTestRow({
  result,
}: {
  result: SpeedTestResult | null | undefined;
}) {
  useSpeedMode();
  if (!result) return null;
  const when = result.finished_at
    ? t("diagnostics.speed.state.ago", {
        state: stateText(result.state),
        ago: ago(result.finished_at),
      })
    : stateText(result.state);
  const error = result.error_code
    ? (speedErrorText(result.error_code, result.error_params) ??
      result.error ??
      "")
    : "";
  const note = result.note_code
    ? (speedNoteText(result.note_code) ?? result.note ?? "")
    : "";
  const p = result.probe;
  return (
    <div className="gz-st__out" data-state={result.state}>
      {error && (
        <p role="alert" className="gz-dg-bad">
          {error}
        </p>
      )}
      {note && <p className="gz-dg-note">{note}</p>}
      {p?.target && (
        <Kv label={t("diagnostics.speed.kv.target")} value={p.target} />
      )}
      {result.bytes > 0 && (
        <>
          <Kv
            label={t("diagnostics.speed.kv.download")}
            value={formatSpeed(result.bytes_per_sec)}
          />
          <Kv
            label={t("diagnostics.speed.kv.transferred")}
            value={t(
              p?.capped
                ? "diagnostics.speed.kv.transferredCapped"
                : "diagnostics.speed.kv.transferredValue",
              {
                size: formatBytes(result.bytes),
                seconds: t("diagnostics.speed.seconds", {
                  seconds: formatFixed(result.seconds, 1),
                }),
              },
            )}
          />
        </>
      )}
      {p && p.first_byte_ms > 0 && (
        <Kv
          label={t("diagnostics.speed.kv.firstByte")}
          value={t("diagnostics.speed.kv.firstByteValue", {
            ms: p.first_byte_ms,
          })}
        />
      )}
      <p className="gz-dg-note">
        {result.paused_downloads
          ? t("diagnostics.speed.state.paused", { state: when })
          : when}
      </p>
    </div>
  );
}
