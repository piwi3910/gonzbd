import type { format } from "../en/format.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plFormat = {
  "format.duration.dh": "{d} d {h} h",
  "format.duration.hm": "{h} h {m} min",
  "format.duration.ms": "{m} min {s} s",
  "format.duration.s": "{s} s",
} satisfies Record<keyof typeof format, string>;
