import type { dashboard } from "../en/dashboard.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlDashboard = {} satisfies Record<keyof typeof dashboard, string>;
