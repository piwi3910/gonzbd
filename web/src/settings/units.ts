/** How speeds are shown and typed: bytes (KiB/s, MiB/s) or bits (Kbit/s, Mbit/s). */
export type SpeedMode = "bytes" | "bits";

export interface SpeedUnitDef {
  label: string;
  /** Bytes per second in one of this unit. Bits are decimal: 1 Mbit/s = 1,000,000 bits/s. */
  factor: number;
}

/** Speed units of each mode, smallest first. */
export const SPEED_UNITS_OF: Record<SpeedMode, readonly SpeedUnitDef[]> = {
  bytes: [
    { label: "KiB/s", factor: 1024 },
    { label: "MiB/s", factor: 1024 ** 2 },
    { label: "GiB/s", factor: 1024 ** 3 },
  ],
  bits: [
    { label: "Kbit/s", factor: 125 },
    { label: "Mbit/s", factor: 125_000 },
    { label: "Gbit/s", factor: 125_000_000 },
  ],
};

/** The unit a bare number is read in, and the one charts and presets use. */
export const DEFAULT_UNIT: Record<SpeedMode, string> = {
  bytes: "MiB/s",
  bits: "Mbit/s",
};

/** A sample speed in the unit of a mode ("40 MiB/s", "300 Mbit/s"), for placeholders and hints. */
export const speedExample = (mode: SpeedMode, bytesAmount = 40): string =>
  `${mode === "bits" ? 300 : bytesAmount} ${DEFAULT_UNIT[mode]}`;

export type SpeedUnit = string;

/** The units to offer in a unit select for a mode. */
export const speedUnitLabels = (mode: SpeedMode): string[] =>
  SPEED_UNITS_OF[mode].map((u) => u.label);

/** The byte units. */
export const SPEED_UNITS = SPEED_UNITS_OF.bytes;

/** The mode a unit label belongs to. */
export const modeOfUnit = (unit: string): SpeedMode =>
  unit.includes("bit") ? "bits" : "bytes";

/** Bytes per second in one `unit`. */
export function factorOf(unit: string): number {
  const all = [...SPEED_UNITS_OF.bytes, ...SPEED_UNITS_OF.bits];
  return all.find((x) => x.label === unit)?.factor ?? 1024 ** 2;
}

/** Bytes per second in the default unit of a mode (1 MiB/s or 1 Mbit/s). */
export const defaultFactor = (mode: SpeedMode): number =>
  factorOf(DEFAULT_UNIT[mode]);

/** An amount with up to two decimals and no trailing zeros: "7.5", "40". */
export function trimAmount(v: number): string {
  return String(Math.round(v * 100) / 100);
}

/**
 * Splits bytes per second into the largest unit of the mode that divides it
 * evenly; when none does, the largest unit it reaches with up to two decimals.
 */
export function splitSpeed(
  bytes: number,
  mode: SpeedMode = "bytes",
): { amount: string; unit: SpeedUnit } {
  const units = SPEED_UNITS_OF[mode];
  const dflt = DEFAULT_UNIT[mode];
  if (!(bytes > 0)) return { amount: "0", unit: dflt };
  const even = [...units].reverse().find((u) => bytes % u.factor === 0);
  if (even) return { amount: String(bytes / even.factor), unit: even.label };
  const reached = [...units].reverse().find((u) => bytes >= u.factor);
  const u = reached ?? units[0]!;
  return { amount: trimAmount(bytes / u.factor), unit: u.label };
}

/** Bytes per second for an amount and unit, or null when the amount is not a number of 0 or more. */
export function joinSpeed(amount: string, unit: SpeedUnit): number | null {
  const t = amount.trim();
  if (!/^\d+(\.\d+)?$/.test(t)) return null;
  return Math.round(Number(t) * factorOf(unit));
}

/**
 * Bytes per second from what a person types: a bare number in the default unit
 * of the mode ("300"), or a number with a unit: "300 Mbit/s", "300mbps",
 * "40 MB/s", "40MiB". A lower case b is bits and a capital B bytes; kilo,
 * mega and giga are 1024 for bytes (as everywhere in the app) and 1000 for
 * bits. Null when the text is not a speed.
 */
export function parseSpeed(text: string, mode: SpeedMode): number | null {
  const m = /^\s*(\d+(?:\.\d+)?)\s*([A-Za-z/]*)\s*$/.exec(text);
  if (!m) return null;
  const n = Number(m[1]);
  const raw = m[2]!;
  if (raw === "") return Math.round(n * defaultFactor(mode));
  const perSecond = /(?:\/s|ps)$/i.exec(raw);
  const s = raw.replace(/(?:\/s|ps)$/i, "");
  const u = /^([kKmMgG])(i?)(b|B|bit|bits|byte|bytes)$/i.exec(s);
  if (!u) return null;
  const idx = "kmg".indexOf(u[1]!.toLowerCase());
  const word = u[3]!;
  // "bit", "bits" and "mbps" are bits, "B", "MiB" and "byte" are bytes; a
  // lower case "b" alone ("512 kb", "40 mb/s") follows the chosen mode.
  const bits =
    /^bits?$/i.test(word) ||
    (word === "b" &&
      !u[2] &&
      (mode === "bits" || perSecond?.[0].toLowerCase() === "ps"));
  if (bits && u[2]) return null; // "Mibit" is not a unit
  const def = (bits ? SPEED_UNITS_OF.bits : SPEED_UNITS_OF.bytes)[idx]!;
  return Math.round(n * def.factor);
}
