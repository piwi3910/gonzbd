import { t } from "../i18n/index.ts";
import { formatBytes } from "../format.ts";

/** GET and PUT /api/v1/storage/settings: what an admin changes at runtime. */
export interface StorageSettings {
  incomplete_dir: string;
  complete_dir: string;
  /** Pause intake below this much free space on the incomplete folder; 0 is off. */
  min_free_bytes: number;
  /** The same as a share of the volume (0 to 50); 0 is off. */
  min_free_percent: number;
  min_free_complete_bytes: number;
  reserve_factor: number;
  orphan_scan: boolean;
  orphan_cleanup: boolean;
  file_owner: string;
  file_mode: string;
  /** Minutes finished output may stay before it is marked "Not imported"; 0 is off. */
  unimported_after_minutes: number;
}

export interface StorageSettingsReply {
  settings: StorageSettings;
  defaults: StorageSettings;
  previous_incomplete: string[];
  ownership: { can_change_owner: boolean; note?: string; runs_as: string };
  orphans: {
    last_scan_at?: string;
    next_scan_at?: string;
    found: number;
    bytes: number;
  };
  warnings?: string[];
}

/** GET /api/v1/storage "intake": whether intake is held for lack of space. */
export interface StorageIntake {
  paused: boolean;
  waived: boolean;
  reason?: string;
  path?: string;
  role?: "incomplete" | "complete";
  free_bytes: number;
  total_bytes: number;
  used_percent: number;
  threshold_bytes: number;
  needed_bytes: number;
  orphan_bytes: number;
  orphan_count: number;
}

const UNIT: Record<string, number> = {
  "": 1,
  b: 1,
  k: 1024,
  kb: 1024,
  kib: 1024,
  m: 1024 ** 2,
  mb: 1024 ** 2,
  mib: 1024 ** 2,
  g: 1024 ** 3,
  gb: 1024 ** 3,
  gib: 1024 ** 3,
  t: 1024 ** 4,
  tb: 1024 ** 4,
  tib: 1024 ** 4,
};

export interface Threshold {
  bytes: number;
  percent: number;
}

/**
 * The words of a pause threshold: "8%" is a share of the volume, "20 GB" a
 * size (binary units, like every size in the app), "0" or "off" turns it off.
 * Null when the text is neither.
 */
export function parseThreshold(text: string): Threshold | null {
  const x = text.trim().toLowerCase();
  if (
    x === "" ||
    x === "off" ||
    x === "not set" ||
    x === t("settings.storageSettings.offWord")
  ) {
    return { bytes: 0, percent: 0 };
  }
  const pct = /^(\d+)\s*%$/.exec(x);
  if (pct) {
    const p = Number(pct[1]);
    return p >= 0 && p <= 50 ? { bytes: 0, percent: p } : null;
  }
  const size = /^(\d+(?:\.\d+)?)\s*([a-z]*)$/.exec(x);
  if (!size) return null;
  const factor = UNIT[size[2] ?? ""];
  if (factor === undefined) return null;
  return { bytes: Math.round(Number(size[1]) * factor), percent: 0 };
}

/** A threshold as the field shows it: "8%", "20.0 GB" or "Off". */
export function formatThreshold(s: Pick<Threshold, "bytes" | "percent">) {
  if (s.percent > 0) return `${s.percent}%`;
  if (s.bytes > 0) return formatBytes(s.bytes);
  return t("settings.storageSettings.off");
}

/** The reserve factor as the field shows it: "1.1 ×". */
export const formatFactor = (f: number) => `${Math.round(f * 100) / 100} ×`;

/** A reserve factor from "1.1", "1.1×" or "1.1 x"; null when it is not a number. */
export function parseFactor(text: string): number | null {
  const m = /^\s*(\d+(?:\.\d+)?)\s*[×x]?\s*$/i.exec(text);
  return m ? Number(m[1]) : null;
}
