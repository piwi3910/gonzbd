import type { auth } from "../en/auth.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlAuth = {} satisfies Record<keyof typeof auth, string>;
