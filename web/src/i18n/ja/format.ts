import type { format } from "../en/format.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaFormat = {
  "format.duration.dh": "{d}日{h}時間",
  "format.duration.hm": "{h}時間{m}分",
  "format.duration.ms": "{m}分{s}秒",
  "format.duration.s": "{s}秒",
} satisfies Record<keyof typeof format, string>;
