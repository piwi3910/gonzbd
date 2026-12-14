import type { scheduler } from "../en/scheduler.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlScheduler = {} satisfies Record<keyof typeof scheduler, string>;
