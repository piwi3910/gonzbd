import { useSyncExternalStore } from "react";
import { getLanguage, t } from "./i18n/index.ts";
import { DEFAULT_UNIT, factorOf, type SpeedMode } from "./settings/units.ts";

const UNITS = ["B", "KiB", "MiB", "GiB", "TiB"];

/** The Intl locale of the language the interface is in; every format below reads it. */
export const locale = (): string => getLanguage();

const nfCache = new Map<string, Intl.NumberFormat>();

/** A number in the language in force: "1,234.5" in English, "1.234,5" in Dutch. */
export function formatNumber(
  n: number,
  opts: Intl.NumberFormatOptions = {},
): string {
  const key = locale() + JSON.stringify(opts);
  let nf = nfCache.get(key);
  if (!nf) {
    nf = new Intl.NumberFormat(locale(), opts);
    nfCache.set(key, nf);
  }
  return nf.format(n);
}

/** A number with exactly `digits` decimals, in the language in force. */
export const formatFixed = (n: number, digits: number): string =>
  formatNumber(n, {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });

/** A share (0..1) as a percentage: "42%", or "42.5%" with one digit. */
export const formatPercent = (share: number, digits = 0): string =>
  formatNumber(share, {
    style: "percent",
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });

/** A size in bytes: "1.5 MiB" in English, "1,5 MiB" in Dutch (binary units, IEC symbols). */
export function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n < 0) return "0 B";
  let i = 0;
  let v = n;
  while (v >= 1024 && i < UNITS.length - 1) {
    v /= 1024;
    i++;
  }
  return `${i === 0 ? formatNumber(v) : formatFixed(v, v >= 100 ? 0 : 1)} ${UNITS[i]}`;
}

// The speed unit the person chose (Settings > General). A module value that
// formatSpeed reads, so every rate follows it; components that show a rate call
// useSpeedMode() so they draw again when it changes.
let speedMode: SpeedMode = "bytes";
const speedListeners = new Set<() => void>();

/** The speed unit in force: "bytes" (KiB/s, MiB/s) or "bits" (Kbit/s, Mbit/s). */
export const getSpeedMode = (): SpeedMode => speedMode;

/** Switches every speed display; the shell calls it from the user's preferences. */
export function setSpeedMode(m: SpeedMode): void {
  if (m === speedMode) return;
  speedMode = m;
  speedListeners.forEach((l) => l());
}

const subscribeSpeed = (l: () => void) => {
  speedListeners.add(l);
  return () => {
    speedListeners.delete(l);
  };
};

/** The speed unit in force, and a redraw of the component when it changes. */
export const useSpeedMode = (): SpeedMode =>
  useSyncExternalStore(subscribeSpeed, getSpeedMode, getSpeedMode);

const BIT_UNITS = ["bit", "Kbit", "Mbit", "Gbit", "Tbit"];

/** "12.5 MiB/s" in bytes mode, "100 Mbit/s" in bits mode (decimal: 1 Mbit/s = 1,000,000 bits/s). */
export function formatSpeed(bps: number, mode: SpeedMode = speedMode): string {
  if (mode === "bytes") return `${formatBytes(bps)}/s`;
  if (!Number.isFinite(bps) || bps < 0) return "0 bit/s";
  let i = 0;
  let v = bps * 8;
  while (v >= 1000 && i < BIT_UNITS.length - 1) {
    v /= 1000;
    i++;
  }
  return `${i === 0 ? formatNumber(Math.round(v)) : formatFixed(v, v >= 100 ? 0 : 1)} ${BIT_UNITS[i]}/s`;
}

const RATE_IN_TEXT = /(\d+(?:\.\d+)?)\s*(GiB|MiB|KiB|GB|MB|kB|KB|B)\/s/g;
const RATE_FACTOR: Record<string, number> = {
  GiB: 1024 ** 3,
  MiB: 1024 ** 2,
  KiB: 1024,
  GB: 1e9,
  MB: 1e6,
  kB: 1e3,
  KB: 1e3,
  B: 1,
};

/**
 * Prose written by the server ("Alpha is limited to 50.0 MiB/s") with its
 * rates in bits when that is the chosen unit; bytes stay as the server wrote
 * them. KiB, MiB and GiB are binary, the others decimal.
 */
export function localizeRates(
  text: string,
  mode: SpeedMode = speedMode,
): string {
  if (mode === "bytes") return text;
  return text.replace(RATE_IN_TEXT, (_, n: string, u: string) =>
    formatSpeed(Number(n) * (RATE_FACTOR[u] ?? 1), "bits"),
  );
}

const BYTE_SPOKEN: Record<string, string> = {
  B: "format.speed.spoken.B",
  KiB: "format.speed.spoken.KiB",
  MiB: "format.speed.spoken.MiB",
  GiB: "format.speed.spoken.GiB",
  TiB: "format.speed.spoken.TiB",
};
const BIT_SPOKEN: Record<string, string> = {
  bit: "bit",
  Kbit: "kilobit",
  Mbit: "megabit",
  Gbit: "gigabit",
  Tbit: "terabit",
};

/**
 * A speed unit as a screen reader should say it: "MiB/s" is "mebibytes per
 * second", "Mbit/s" is "megabits per second". Bit units come from Intl, in the
 * language in force; byte units are binary, which Intl has no names for, so
 * they come from the catalogues. A text that is no unit comes back as it is.
 */
export function speedUnitSpoken(unit: string): string {
  const prefix = unit.replace(/\/s$/, "");
  if (prefix in BYTE_SPOKEN)
    return t(BYTE_SPOKEN[prefix] as "format.speed.spoken.MiB");
  const bit = BIT_SPOKEN[prefix];
  if (!bit) return unit;
  const parts = new Intl.NumberFormat(locale(), {
    style: "unit",
    unit: `${bit}-per-second`,
    unitDisplay: "long",
  }).formatToParts(2);
  const name = parts
    .filter((p) => p.type === "unit" || p.type === "literal")
    .map((p) => p.value)
    .join("")
    .trim();
  return name || unit;
}

/** A speed as a screen reader says it: "12.5 mebibytes per second". */
export function formatSpeedSpoken(
  bps: number,
  mode: SpeedMode = speedMode,
): string {
  const text = formatSpeed(bps, mode);
  const i = text.lastIndexOf(" ");
  return `${text.slice(0, i)} ${speedUnitSpoken(text.slice(i + 1))}`;
}

/** The unit and size (bytes per second in one unit) charts plot rates in. */
export function speedChartUnit(mode: SpeedMode = speedMode): {
  unit: string;
  scale: number;
} {
  const unit = DEFAULT_UNIT[mode];
  return { unit, scale: factorOf(unit) };
}

/** A rate in bytes per second as a number in the chart unit, to one decimal: "95.4". */
export function formatSpeedNumber(
  bps: number,
  mode: SpeedMode = speedMode,
): string {
  return formatFixed(bps / speedChartUnit(mode).scale, 1);
}

const two = (n: number) => String(n).padStart(2, "0");

/** ETA from seconds: "4m 12s", "1h 03m", or an em dash when unknown. */
export function formatEta(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return "—";
  const s = Math.round(seconds);
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (h > 0) return t("format.duration.hm", { h, m: two(m) });
  if (m > 0) return t("format.duration.ms", { m, s: two(s % 60) });
  return t("format.duration.s", { s });
}

/** A date and time in the language in force and the time zone of the browser; an em dash when unknown. */
export function formatDate(iso: string): string {
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) || d.getFullYear() < 2000
    ? "—"
    : d.toLocaleString(locale());
}

/** A span in seconds as "3d 4h", "2h 05m", "4m 12s" or "9s"; an em dash when unknown. */
export function formatDuration(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return "—";
  const s = Math.round(seconds);
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return t("format.duration.dh", { d, h });
  if (h > 0) return t("format.duration.hm", { h, m: two(m) });
  if (m > 0) return t("format.duration.ms", { m, s: two(s % 60) });
  return t("format.duration.s", { s });
}

/** A clock time as "15:42", whatever the browser's locale prefers. */
export const formatClock = (d: Date | string): string =>
  new Date(d).toLocaleTimeString(locale(), {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });

/** The gap between two sentences: a space, none in Chinese and Japanese. */
export const sentenceGap = (): string => (/^(zh|ja)/.test(locale()) ? "" : " ");

/**
 * Sentences or phrases that sit side by side, trimmed and joined the way the
 * language writes them. Messages carry no leading or trailing space of their
 * own, because translators drop it.
 */
export function joinText(
  ...parts: (string | null | undefined | false)[]
): string {
  return parts
    .filter((p): p is string => !!p && p.trim() !== "")
    .map((p) => p.trim())
    .join(sentenceGap());
}

/** A day and month without the year ("10 Dec", "12月10日", "10 дек."), in the language in force. */
export const formatDayMonth = (d: Date | string): string =>
  new Date(d).toLocaleDateString(locale() === "en" ? "en-GB" : locale(), {
    day: "numeric",
    month: "short",
  });

/** A calendar date without the time ("Dec 14, 2026", "14 dec 2026"). */
export const formatDay = (d: Date | string): string =>
  new Date(d).toLocaleDateString(locale(), { dateStyle: "medium" });

/** An amount in a currency (ISO 4217), as "$1.24"; falls back to "1.24 XYZ" for a code the browser lacks. */
export function formatMoney(amount: number, currency?: string | null): string {
  try {
    return new Intl.NumberFormat(locale(), {
      style: "currency",
      currency: currency || "USD",
    }).format(amount);
  } catch {
    return `${amount.toFixed(2)} ${currency ?? ""}`.trim();
  }
}

/** A list as a sentence part: "a, b and c" in English, "a, b en c" in Dutch. */
export const formatList = (items: readonly string[]): string =>
  new Intl.ListFormat(locale(), { style: "long", type: "conjunction" }).format(
    items,
  );
