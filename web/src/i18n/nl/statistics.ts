import type { statistics } from "../en/statistics.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlStatistics = {} satisfies Record<
  keyof typeof statistics,
  string
>;
