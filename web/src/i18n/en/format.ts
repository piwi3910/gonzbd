// Pieces of the formatted durations (web/src/format.ts). The numbers and dates
// themselves come from Intl for the language in force. Keys: format.<name>.
export const format = {
  "format.duration.dh": "{d}d {h}h",
  "format.duration.hm": "{h}h {m}m",
  "format.duration.ms": "{m}m {s}s",
  "format.duration.s": "{s}s",
} as const;
