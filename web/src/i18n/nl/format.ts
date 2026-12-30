import type { format } from "../en/format.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlFormat = {
  "format.duration.dh": "{d}d {h}u",
  "format.duration.hm": "{h}u {m}m",
  "format.duration.ms": "{m}m {s}s",
  "format.duration.s": "{s}s",
  "format.speed.spoken.B": "bytes per seconde",
  "format.speed.spoken.KiB": "kibibytes per seconde",
  "format.speed.spoken.MiB": "mebibytes per seconde",
  "format.speed.spoken.GiB": "gibibytes per seconde",
  "format.speed.spoken.TiB": "tebibytes per seconde",
} satisfies Record<keyof typeof format, string>;
