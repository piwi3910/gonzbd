import type { format } from "../en/format.ts";

// Chinese (Simplified). Typed against the English keys: a key missing here fails tsc.
export const zhCNFormat = {
  "format.duration.dh": "{d}天 {h}小时",
  "format.duration.hm": "{h}小时 {m}分",
  "format.duration.ms": "{m}分 {s}秒",
  "format.duration.s": "{s}秒",
} satisfies Record<keyof typeof format, string>;
