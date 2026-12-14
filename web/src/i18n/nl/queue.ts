import type { queue } from "../en/queue.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlQueue = {} satisfies Record<keyof typeof queue, string>;
