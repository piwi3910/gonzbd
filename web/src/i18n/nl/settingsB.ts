import type { settingsB } from "../en/settingsB.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSettingsB = {} satisfies Record<keyof typeof settingsB, string>;
