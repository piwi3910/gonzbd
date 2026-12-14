import type { servers } from "../en/servers.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlServers = {} satisfies Record<keyof typeof servers, string>;
