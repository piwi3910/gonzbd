import { useSyncExternalStore } from "react";
import { DEFAULT_UNIT, factorOf, type SpeedMode } from "./settings/units.ts";

const UNITS = ["B", "KiB", "MiB", "GiB", "TiB"];

export function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n < 0) return "0 B";
  let i = 0;
  let v = n;
  while (v >= 1024 && i < UNITS.length - 1) {
    v /= 1024;
    i++;
  }
  return `${i === 0 ? v : v.toFixed(v >= 100 ? 0 : 1)} ${UNITS[i]}`;
}

// The speed unit the person chose (Settings > Appearance). A module value that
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
  return `${i === 0 ? Math.round(v) : v.toFixed(v >= 100 ? 0 : 1)} ${BIT_UNITS[i]}/s`;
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
  return (bps / speedChartUnit(mode).scale).toFixed(1);
}

/** ETA from seconds: "4m 12s", "1h 03m", or an em dash when unknown. */
export function formatEta(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return "—";
  const s = Math.round(seconds);
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (h > 0) return `${h}h ${String(m).padStart(2, "0")}m`;
  if (m > 0) return `${m}m ${String(s % 60).padStart(2, "0")}s`;
  return `${s}s`;
}

export function formatDate(iso: string): string {
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) || d.getFullYear() < 2000
    ? "—"
    : d.toLocaleString();
}

/** A span in seconds as "3d 4h", "2h 05m", "4m 12s" or "9s"; an em dash when unknown. */
export function formatDuration(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return "—";
  const s = Math.round(seconds);
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}d ${h}h`;
  if (h > 0) return `${h}h ${String(m).padStart(2, "0")}m`;
  if (m > 0) return `${m}m ${String(s % 60).padStart(2, "0")}s`;
  return `${s}s`;
}

/** A clock time as "15:42", whatever the browser's locale prefers. */
export const formatClock = (d: Date | string): string =>
  new Date(d).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });

/** An amount in a currency (ISO 4217), as "$1.24"; falls back to "1.24 XYZ" for a code the browser lacks. */
export function formatMoney(amount: number, currency?: string | null): string {
  try {
    return new Intl.NumberFormat("en-US", {
      style: "currency",
      currency: currency || "USD",
    }).format(amount);
  } catch {
    return `${amount.toFixed(2)} ${currency ?? ""}`.trim();
  }
}
