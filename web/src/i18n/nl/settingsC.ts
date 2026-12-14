import type { settingsC } from "../en/settingsC.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSettingsC = {} satisfies Record<keyof typeof settingsC, string>;
