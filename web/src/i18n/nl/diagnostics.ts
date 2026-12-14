import type { diagnostics } from "../en/diagnostics.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlDiagnostics = {} satisfies Record<
  keyof typeof diagnostics,
  string
>;
