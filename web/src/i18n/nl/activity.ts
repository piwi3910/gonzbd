import type { activity } from "../en/activity.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlActivity = {} satisfies Record<keyof typeof activity, string>;
