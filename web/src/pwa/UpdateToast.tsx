import { useState, type ReactNode } from "react";
import { Button, Toast } from "../ds/index.ts";
import { applyUpdate, useUpdateAvailable } from "./update.ts";

/** The "update available, reload" toast: shown while a new release waits. */
export function useUpdateToast(): ReactNode {
  const available = useUpdateAvailable();
  const [dismissed, setDismissed] = useState(false);
  if (!available || dismissed) return null;
  return (
    <Toast
      key="update"
      tone="info"
      title="Update available"
      onClose={() => setDismissed(true)}
      action={
        <Button variant="ghost" size="sm" onClick={() => applyUpdate()}>
          Reload
        </Button>
      }
    >
      A new version of gonzbd is ready. Reload to use it; downloads keep
      running.
    </Toast>
  );
}
