import { useSyncExternalStore } from "react";
import { api } from "./api/client.ts";

// The instance name of Settings > General (GONZBD-154): it ends the tab title.

let name = "gonzbd";
const listeners = new Set<() => void>();

export function setInstanceName(n: string): void {
  const next = n.trim() || "gonzbd";
  if (next === name) return;
  name = next;
  listeners.forEach((l) => l());
}

/** The instance name, "gonzbd" until the server has answered. */
export function useInstanceName(): string {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => name,
  );
}

/** Reads the name once; a failure leaves the default. */
export function loadInstanceName(): void {
  api<{ instance_name?: string }>("/api/v1/settings/general").then(
    (g) => setInstanceName(g.instance_name ?? ""),
    () => undefined,
  );
}
