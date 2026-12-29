import { Alert } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { tlsClassLabel } from "./verifyTls.ts";
import type { TlsClass } from "./instance.ts";

/**
 * The warning that stays visible in Settings, Network, while certificate verification is off for any class
 * of calls (GONZBD-345). It names the classes; nothing is shown while everything verifies.
 */
export function VerifyTlsWarning({ off }: { off: TlsClass[] }) {
  if (off.length === 0) return null;
  return (
    <Alert tone="warn" title={t("settings.verifyTls.warning.title")}>
      <span data-testid="verify-tls-warning">
        {t("settings.verifyTls.warning.body", {
          classes: off.map(tlsClassLabel).join(", "),
          count: off.length,
        })}
      </span>
    </Alert>
  );
}
