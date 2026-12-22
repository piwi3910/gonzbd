import type { format } from "../en/format.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruFormat = {
  "format.duration.dh": "{d} д {h} ч",
  "format.duration.hm": "{h} ч {m} мин",
  "format.duration.ms": "{m} мин {s} с",
  "format.duration.s": "{s} с",
} satisfies Record<keyof typeof format, string>;
