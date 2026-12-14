import { useState, type ReactNode } from "react";
import { Button, Toast } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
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
      title={t("shell.update.title")}
      onClose={() => setDismissed(true)}
      action={
        <Button variant="ghost" size="sm" onClick={() => applyUpdate()}>
          {t("shell.update.reload")}
        </Button>
      }
    >
      {t("shell.update.body")}
    </Toast>
  );
}
