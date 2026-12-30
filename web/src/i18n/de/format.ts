import type { format } from "../en/format.ts";

// German. Typed against the English keys: a key missing here fails tsc.
export const deFormat = {
  "format.duration.dh": "{d} T {h} Std.",
  "format.duration.hm": "{h} Std. {m} Min.",
  "format.duration.ms": "{m} Min. {s} Sek.",
  "format.duration.s": "{s} Sek.",
  "format.speed.spoken.B": "Byte pro Sekunde",
  "format.speed.spoken.KiB": "Kibibyte pro Sekunde",
  "format.speed.spoken.MiB": "Mebibyte pro Sekunde",
  "format.speed.spoken.GiB": "Gibibyte pro Sekunde",
  "format.speed.spoken.TiB": "Tebibyte pro Sekunde",
} satisfies Record<keyof typeof format, string>;
