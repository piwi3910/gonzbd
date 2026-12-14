import type { setup } from "../en/setup.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSetup = {} satisfies Record<keyof typeof setup, string>;
