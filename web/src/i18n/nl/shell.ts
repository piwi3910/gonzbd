import type { shell } from "../en/shell.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlShell = {} satisfies Record<keyof typeof shell, string>;
