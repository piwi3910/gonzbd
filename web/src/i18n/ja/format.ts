import type { format } from "../en/format.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaFormat = {
  "format.duration.dh": "{d}日{h}時間",
  "format.duration.hm": "{h}時間{m}分",
  "format.duration.ms": "{m}分{s}秒",
  "format.duration.s": "{s}秒",
  "format.speed.spoken.B": "バイト毎秒",
  "format.speed.spoken.KiB": "キビバイト毎秒",
  "format.speed.spoken.MiB": "メビバイト毎秒",
  "format.speed.spoken.GiB": "ギビバイト毎秒",
  "format.speed.spoken.TiB": "テビバイト毎秒",
} satisfies Record<keyof typeof format, string>;
