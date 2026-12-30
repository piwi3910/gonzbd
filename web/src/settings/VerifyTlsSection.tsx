import { useState } from "react";
import { api } from "../api/client.ts";
import { Button, SettingsRow, SettingsSection, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import type { NetworkSettings, TlsClass } from "./instance.ts";
import { TLS_CLASSES, tlsClassHint, tlsClassLabel } from "./verifyTls.ts";
import { VerifyTlsWarning } from "./VerifyTlsWarning.tsx";

const ALL_ON: Record<TlsClass, boolean> = {
  indexers: true,
  webhooks: true,
  remote: true,
};

/**
 * Certificate verification per class of outbound calls, Settings -> Network (GONZBD-345). Everything
 * verifies by default. Turning a class off needs the confirmation here, which the server asks for too;
 * debrid, the update check, plugin installs and backup destinations always verify and are not listed.
 */
export function VerifyTlsSection({
  data,
  onSaved,
  push,
}: {
  data: NetworkSettings;
  onSaved: (n: NetworkSettings) => void;
  push: Push;
}) {
  // What the person changed since the last save; the saved state shows through for the rest.
  const [edit, setEdit] = useState<Partial<Record<TlsClass, boolean>>>({});
  const saved: Record<TlsClass, boolean> = {
    ...ALL_ON,
    ...data.verify_tls, // absent from a server older than this setting
  };
  const verify: Record<TlsClass, boolean> = { ...saved, ...edit };
  const [confirm, setConfirm] = useState(false);
  const [busy, setBusy] = useState(false);

  const turningOff = TLS_CLASSES.filter((c) => saved[c] && !verify[c]);
  const changed = TLS_CLASSES.some((c) => saved[c] !== verify[c]);

  async function save() {
    setBusy(true);
    try {
      const next = await api<NetworkSettings>("/api/v1/settings/network", {
        method: "PUT",
        body: {
          verify_tls: verify,
          ...(turningOff.length > 0 ? { confirm_unverified_tls: true } : {}),
        },
      });
      setConfirm(false);
      setEdit({});
      onSaved(next);
      push({ tone: "good", title: t("settings.verifyTls.saved") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <VerifyTlsWarning off={data.unverified_tls ?? []} />
      <SettingsSection
        title={t("settings.verifyTls.title")}
        description={t("settings.verifyTls.description")}
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy || !changed || (turningOff.length > 0 && !confirm)}
            onClick={() => void save()}
          >
            {t("settings.verifyTls.save")}
          </Button>
        }
        footerNote={t("settings.verifyTls.footerNote")}
      >
        {TLS_CLASSES.map((c) => (
          <SettingsRow
            key={c}
            label={tlsClassLabel(c)}
            description={tlsClassHint(c)}
          >
            <Switch
              aria-label={tlsClassLabel(c)}
              checked={verify[c]}
              onChange={(e) => {
                setConfirm(false);
                setEdit((cur) => ({ ...cur, [c]: e.target.checked }));
              }}
            />
          </SettingsRow>
        ))}
        {turningOff.length > 0 && (
          <SettingsRow
            label={t("settings.verifyTls.confirm")}
            description={t("settings.verifyTls.confirm.hint", {
              classes: turningOff.map(tlsClassLabel).join(", "),
            })}
          >
            <Switch
              aria-label={t("settings.verifyTls.confirm")}
              checked={confirm}
              onChange={(e) => setConfirm(e.target.checked)}
            />
          </SettingsRow>
        )}
      </SettingsSection>
    </>
  );
}
