import type { format } from "../en/format.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frFormat = {
  "format.duration.dh": "{d} j {h} h",
  "format.duration.hm": "{h} h {m} min",
  "format.duration.ms": "{m} min {s} s",
  "format.duration.s": "{s} s",
  "format.speed.spoken.B": "octets par seconde",
  "format.speed.spoken.KiB": "kibioctets par seconde",
  "format.speed.spoken.MiB": "mébioctets par seconde",
  "format.speed.spoken.GiB": "gibioctets par seconde",
  "format.speed.spoken.TiB": "tébioctets par seconde",
} satisfies Record<keyof typeof format, string>;
