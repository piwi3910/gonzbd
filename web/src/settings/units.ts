/** Speed units a person types a bandwidth limit in. */
export const SPEED_UNITS = [
  { label: "KiB/s", factor: 1024 },
  { label: "MiB/s", factor: 1024 * 1024 },
] as const;

export type SpeedUnit = (typeof SPEED_UNITS)[number]["label"];

const factorOf = (u: SpeedUnit) =>
  SPEED_UNITS.find((x) => x.label === u)!.factor;

/** Splits bytes per second into the largest unit that divides it evenly. */
export function splitSpeed(bytes: number): { amount: string; unit: SpeedUnit } {
  if (bytes > 0 && bytes % factorOf("MiB/s") === 0)
    return { amount: String(bytes / factorOf("MiB/s")), unit: "MiB/s" };
  if (bytes > 0)
    return {
      amount: String(Math.round((bytes / 1024) * 100) / 100),
      unit: "KiB/s",
    };
  return { amount: "0", unit: "MiB/s" };
}

/** Bytes per second for an amount and unit, or null when the amount is not a number of 0 or more. */
export function joinSpeed(amount: string, unit: SpeedUnit): number | null {
  const t = amount.trim();
  if (!/^\d+(\.\d+)?$/.test(t)) return null;
  return Math.round(Number(t) * factorOf(unit));
}
