import type { format } from "../en/format.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deFormat = {
  "format.duration.dh": "{d} T {h} Std.",
  "format.duration.hm": "{h} Std. {m} Min.",
  "format.duration.ms": "{m} Min. {s} Sek.",
  "format.duration.s": "{s} Sek.",
} satisfies Record<keyof typeof format, string>;
