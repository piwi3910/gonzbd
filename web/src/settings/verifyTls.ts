import { t } from "../i18n/index.ts";
import type { TlsClass } from "./instance.ts";

/** The classes of outbound calls whose certificate check can be switched off, in the order shown. */
export const TLS_CLASSES: TlsClass[] = ["indexers", "webhooks", "remote"];

export function tlsClassLabel(c: TlsClass): string {
  switch (c) {
    case "indexers":
      return t("settings.verifyTls.class.indexers");
    case "webhooks":
      return t("settings.verifyTls.class.webhooks");
    case "remote":
      return t("settings.verifyTls.class.remote");
  }
}

export function tlsClassHint(c: TlsClass): string {
  switch (c) {
    case "indexers":
      return t("settings.verifyTls.hint.indexers");
    case "webhooks":
      return t("settings.verifyTls.hint.webhooks");
    case "remote":
      return t("settings.verifyTls.hint.remote");
  }
}
