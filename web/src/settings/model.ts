import type { Category } from "../api/types.ts";

export const DEFAULT_CATEGORY = "*";

export const PRIORITIES = [
  { value: "2", label: "Force" },
  { value: "1", label: "High" },
  { value: "0", label: "Normal" },
  { value: "-1", label: "Low" },
];

export const priorityLabel = (p: number) =>
  PRIORITIES.find((x) => x.value === String(p))?.label ?? String(p);

export const priorityTone = (p: number) =>
  p >= 2 ? "info" : p === 1 ? "warn" : p < 0 ? "outline" : "neutral";

/** Post-processing choices in the order of the artboard's select. */
export const PP_CHOICES = [
  { value: "2", label: "Repair and extract" },
  { value: "3", label: "Repair, extract, delete archives" },
  { value: "1", label: "Repair only" },
  { value: "0", label: "Download only" },
];

const PP_SHORT = [
  "Download only",
  "Repair only",
  "Repair, extract",
  "Repair, extract, delete",
];
export const ppShort = (n: number) => PP_SHORT[n] ?? String(n);

const MIB = 1024 * 1024;

/** "50 MB/s" for a cap in bytes per second; "No limit" for 0. */
export function formatCap(bytes: number): string {
  if (!bytes) return "No limit";
  if (bytes % (1024 * MIB) === 0) return `${bytes / (1024 * MIB)} GB/s`;
  if (bytes % MIB === 0) return `${bytes / MIB} MB/s`;
  if (bytes % 1024 === 0) return `${bytes / 1024} KB/s`;
  return `${Math.round((bytes / MIB) * 100) / 100} MB/s`;
}

/**
 * Bytes per second from what a person types: "50 MB/s", "512 kb", "2 GiB/s",
 * or a bare number of MB/s. Empty means no cap (0). Null when unreadable.
 * Units are binary (1 MB = 1024 KB), like every other speed in the app.
 */
export function parseCap(text: string): number | null {
  const t = text.trim();
  if (t === "" || /^(no limit|none)$/i.test(t)) return 0;
  const m = /^(\d+(?:\.\d+)?)\s*([kmg])?i?b?(?:\/s)?$/i.exec(t);
  if (!m) return null;
  const unit = (m[2] ?? "m").toLowerCase();
  const f = unit === "k" ? 1024 : unit === "g" ? 1024 * MIB : MIB;
  return Math.round(Number(m[1]) * f);
}

/** Categories as the API sends them, with the newer fields filled in. */
export function fullCategory(c: Category): Required<Category> {
  return {
    ...c,
    order: c.order ?? 0,
    speed_cap: c.speed_cap ?? 0,
    direct_unpack: c.direct_unpack ?? null,
    deobfuscate: c.deobfuscate ?? null,
    remove_samples: c.remove_samples ?? null,
    match_patterns: c.match_patterns ?? [],
    start_before_lower: c.start_before_lower ?? false,
    encrypted_action: c.encrypted_action ?? "",
  };
}

/** The names with one moved from index `from` to index `to`. */
export function reorder(names: string[], from: number, to: number): string[] {
  if (to < 0 || to >= names.length || from === to) return names;
  const out = [...names];
  const [moved] = out.splice(from, 1);
  if (moved === undefined) return names;
  out.splice(to, 0, moved);
  return out;
}
