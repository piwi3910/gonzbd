import type { history } from "../en/history.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlHistory = {} satisfies Record<keyof typeof history, string>;
