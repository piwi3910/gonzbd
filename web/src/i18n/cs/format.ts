import type { format } from "../en/format.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csFormat = {
  "format.duration.dh": "{d} d {h} h",
  "format.duration.hm": "{h} h {m} min",
  "format.duration.ms": "{m} min {s} s",
  "format.duration.s": "{s} s",
  "format.speed.spoken.B": "bajtů za sekundu",
  "format.speed.spoken.KiB": "kibibajtů za sekundu",
  "format.speed.spoken.MiB": "mebibajtů za sekundu",
  "format.speed.spoken.GiB": "gibibajtů za sekundu",
  "format.speed.spoken.TiB": "tebibajtů za sekundu",
} satisfies Record<keyof typeof format, string>;
