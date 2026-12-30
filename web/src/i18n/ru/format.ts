import type { format } from "../en/format.ts";

// Russian. Typed against the English keys: a key missing here fails tsc.
export const ruFormat = {
  "format.duration.dh": "{d} д {h} ч",
  "format.duration.hm": "{h} ч {m} мин",
  "format.duration.ms": "{m} мин {s} с",
  "format.duration.s": "{s} с",
  "format.speed.spoken.B": "байт в секунду",
  "format.speed.spoken.KiB": "кибибайт в секунду",
  "format.speed.spoken.MiB": "мебибайт в секунду",
  "format.speed.spoken.GiB": "гибибайт в секунду",
  "format.speed.spoken.TiB": "тебибайт в секунду",
} satisfies Record<keyof typeof format, string>;
