import type { add } from "../en/add.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlAdd = {} satisfies Record<keyof typeof add, string>;
