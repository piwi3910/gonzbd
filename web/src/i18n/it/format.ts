import type { format } from "../en/format.ts";

// Italian. Typed against the English keys: a key missing here fails tsc.
export const itFormat = {
  "format.duration.dh": "{d}g {h}h",
  "format.duration.hm": "{h}h {m}m",
  "format.duration.ms": "{m}m {s}s",
  "format.duration.s": "{s}s",
} satisfies Record<keyof typeof format, string>;
