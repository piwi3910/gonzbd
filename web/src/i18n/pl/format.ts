import type { format } from "../en/format.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plFormat = {
  "format.duration.dh": "{d} d {h} h",
  "format.duration.hm": "{h} h {m} min",
  "format.duration.ms": "{m} min {s} s",
  "format.duration.s": "{s} s",
  "format.speed.spoken.B": "bajtów na sekundę",
  "format.speed.spoken.KiB": "kibibajtów na sekundę",
  "format.speed.spoken.MiB": "mebibajtów na sekundę",
  "format.speed.spoken.GiB": "gibibajtów na sekundę",
  "format.speed.spoken.TiB": "tebibajtów na sekundę",
} satisfies Record<keyof typeof format, string>;
