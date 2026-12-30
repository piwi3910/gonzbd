import type { format } from "../en/format.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esFormat = {
  "format.duration.dh": "{d} d {h} h",
  "format.duration.hm": "{h} h {m} min",
  "format.duration.ms": "{m} min {s} s",
  "format.duration.s": "{s} s",
  "format.speed.spoken.B": "bytes por segundo",
  "format.speed.spoken.KiB": "kibibytes por segundo",
  "format.speed.spoken.MiB": "mebibytes por segundo",
  "format.speed.spoken.GiB": "gibibytes por segundo",
  "format.speed.spoken.TiB": "tebibytes por segundo",
} satisfies Record<keyof typeof format, string>;
