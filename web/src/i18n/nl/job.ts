import type { job } from "../en/job.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlJob = {} satisfies Record<keyof typeof job, string>;
