import { t } from "../i18n/index.ts";
import { useState } from "react";
import { Button, Input, Modal } from "../ds/index.ts";
import { MIN_PASSPHRASE } from "./backup.ts";

/** Asks for a passphrase to seal the secrets of one backup with, in place of the backup key. */
export function PassphraseDialog({
  onCancel,
  onConfirm,
}: {
  onCancel: () => void;
  onConfirm: (passphrase: string) => void;
}) {
  const [one, setOne] = useState("");
  const [two, setTwo] = useState("");
  const [error, setError] = useState("");
  function confirm() {
    if (one.length < MIN_PASSPHRASE)
      setError(
        t("settings.backupPane.passphrase.tooShort", { min: MIN_PASSPHRASE }),
      );
    else if (one !== two)
      setError(t("settings.backupPane.passphrase.mismatch"));
    else onConfirm(one);
  }
  return (
    <Modal
      title={t("settings.backupPane.passphrase.title")}
      onClose={onCancel}
      actions={
        <>
          <Button variant="ghost" onClick={onCancel}>
            {t("common.cancel")}
          </Button>
          <Button icon="archive" onClick={confirm}>
            {t("settings.backupPane.passphrase.confirm")}
          </Button>
        </>
      }
    >
      <p className="gz-set-note">{t("settings.backupPane.passphrase.note")}</p>
      <div className="gz-set-stack">
        <Input
          type="password"
          autoComplete="new-password"
          aria-label={t("settings.backupPane.passphrase")}
          placeholder={t("settings.backupPane.passphrase")}
          value={one}
          onChange={(e) => setOne(e.target.value)}
        />
        <Input
          type="password"
          autoComplete="new-password"
          aria-label={t("settings.backupPane.passphrase.repeat")}
          placeholder={t("settings.backupPane.passphrase.repeat")}
          value={two}
          error={error || undefined}
          onChange={(e) => setTwo(e.target.value)}
        />
      </div>
    </Modal>
  );
}
