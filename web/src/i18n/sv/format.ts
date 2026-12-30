import type { format } from "../en/format.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svFormat = {
  "format.duration.dh": "{d}d {h}h",
  "format.duration.hm": "{h}h {m}m",
  "format.duration.ms": "{m}m {s}s",
  "format.duration.s": "{s}s",
  "format.speed.spoken.B": "byte per sekund",
  "format.speed.spoken.KiB": "kibibyte per sekund",
  "format.speed.spoken.MiB": "mebibyte per sekund",
  "format.speed.spoken.GiB": "gibibyte per sekund",
  "format.speed.spoken.TiB": "tebibyte per sekund",
} satisfies Record<keyof typeof format, string>;
