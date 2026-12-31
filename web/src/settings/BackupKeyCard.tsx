import { t } from "../i18n/index.ts";
import { useState } from "react";
import { api } from "../api/client.ts";
import { Alert, Button, Input, Modal } from "../ds/index.ts";
import { saveFile } from "./backup.ts";
import { type Push } from "./common.tsx";
import { V2Box as Box } from "./V2Box.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { copyText } from "../clipboard";

interface Revealed {
  key_id: string;
  key: string;
}

/**
 * Shows the backup key with Copy and Download. The key lives in this
 * dialog's state only: closing it forgets it.
 */
function KeyDialog({
  shown,
  push,
  onClose,
}: {
  shown: Revealed;
  push: Push;
  onClose: () => void;
}) {
  async function copy() {
    try {
      await copyText(shown.key);
      push({ tone: "good", title: t("settings.backupKeyCard.copied") });
    } catch {
      push({
        tone: "warn",
        title: t("settings.backupKeyCard.couldNotCopy"),
        body: t("settings.backupKeyCard.copyByHand"),
      });
    }
  }

  return (
    <Modal
      title={t("settings.backupKeyCard.title")}
      description={t("settings.backupKeyCard.keyId", { id: shown.key_id })}
      onClose={onClose}
      width={560}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.close")}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            icon="file-down"
            onClick={() =>
              saveFile(
                new Blob([`${shown.key}\n`], { type: "text/plain" }),
                `gonzo-backup-key-${shown.key_id}.txt`,
              )
            }
          >
            {t("settings.backupKeyCard.download")}
          </Button>
          <Button size="sm" icon="copy" onClick={() => void copy()}>
            {t("common.copy")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label={t("settings.backupKeyCard.title")}
          mono
          readOnly
          value={shown.key}
          onFocus={(e) => e.currentTarget.select()}
        />
        <Alert tone="warn" title={t("settings.backupKeyCard.keepCopy")}>
          {t("settings.backupKeyCard.keepCopy.body")}
        </Alert>
      </div>
    </Modal>
  );
}

/** The instance backup key: named here, shown to the signed-in admin on request. */
export function BackupKeyCard({ push }: { push: Push }) {
  const auto = useLoad<{ key_id?: string }>("/api/v1/settings/backup");
  const [shown, setShown] = useState<Revealed | null>(null);
  const [busy, setBusy] = useState(false);

  async function reveal() {
    setBusy(true);
    try {
      setShown(await api<Revealed>("/api/v1/backups/key", { method: "POST" }));
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.backupKeyCard.couldNotShow"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }
  const id = auto.data?.key_id;
  return (
    <>
      <Box
        pad
        title={t("settings.backupKeyCard.title")}
        sub={t("settings.backupKeyCard.sub")}
        actions={
          <Button
            size="sm"
            variant="secondary"
            icon="key-round"
            disabled={!id || busy}
            onClick={() => void reveal()}
          >
            {t("settings.backupKeyCard.showButton")}
          </Button>
        }
      >
        <p className="gz-set-note">
          {id && (
            <>
              {t("settings.backupKeyCard.keyIdNote")}{" "}
              <span className="gz-mono">{id}</span>.{" "}
            </>
          )}
          {t("settings.backupKeyCard.note")}
        </p>
      </Box>
      {shown && (
        <KeyDialog shown={shown} push={push} onClose={() => setShown(null)} />
      )}
    </>
  );
}
