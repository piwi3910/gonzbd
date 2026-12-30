import { formatSpeed, speedUnitSpoken, useSpeedMode } from "../format.ts";

/**
 * A speed unit ("MiB/s", "Mbit/s") that is drawn short and read in full: a
 * screen reader says "mebibytes per second", not "mib slash s".
 */
export function SpeedUnit({ unit }: { unit: string }) {
  return (
    <span className="gz-speedtext">
      <span aria-hidden="true">{unit}</span>
      <span className="sr-only">{speedUnitSpoken(unit)}</span>
    </span>
  );
}

/** A speed in bytes per second in the chosen unit, drawn short and read in full. */
export function Speed({ bps }: { bps: number }) {
  const mode = useSpeedMode();
  const text = formatSpeed(bps, mode);
  const i = text.lastIndexOf(" ");
  return (
    <span className="gz-speedtext">
      <span aria-hidden="true">{text}</span>
      <span className="sr-only">
        {text.slice(0, i)} {speedUnitSpoken(text.slice(i + 1))}
      </span>
    </span>
  );
}
