import { t } from "../i18n/index.ts";
import { useState } from "react";
import { api, type SessionState } from "../api/client.ts";
import { Alert, Button, Input, Modal } from "../ds/index.ts";
import { saveFile } from "./backup.ts";
import { Box, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { reauthBody, ReauthFields } from "./SignInDialogs.tsx";
import { copyText } from "../clipboard";

interface Revealed {
  key_id: string;
  key: string;
}

/**
 * Asks the admin to sign in again, then shows the backup key with Copy and
 * Download. The key lives in this dialog's state only: closing it forgets it.
 */
function KeyDialog({
  needCode,
  push,
  onClose,
}: {
  needCode: boolean;
  push: Push;
  onClose: () => void;
}) {
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [shown, setShown] = useState<Revealed | null>(null);

  async function reveal() {
    setBusy(true);
    setError("");
    try {
      setShown(
        await api<Revealed>("/api/v1/backups/key", {
          method: "POST",
          body: reauthBody(password, code, needCode),
        }),
      );
      setPassword("");
      setCode("");
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function copy() {
    if (!shown) return;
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

  if (shown)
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

  return (
    <Modal
      title={t("settings.backupKeyCard.show.title")}
      description={t("settings.backupKeyCard.show.description")}
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="key-round"
            disabled={busy || !password || (needCode && code.length < 6)}
            onClick={() => void reveal()}
          >
            {t("settings.backupKeyCard.show")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <ReauthFields
          password={password}
          setPassword={setPassword}
          code={code}
          setCode={setCode}
          needCode={needCode}
        />
        {error && (
          <p className="gz-set-err" role="alert">
            {error}
          </p>
        )}
      </div>
    </Modal>
  );
}

/** The instance backup key: named here, shown only after signing in again. */
export function BackupKeyCard({ push }: { push: Push }) {
  const auto = useLoad<{ key_id?: string }>("/api/v1/settings/backup");
  const me = useLoad<SessionState>("/api/v1/auth/session");
  const [open, setOpen] = useState(false);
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
            disabled={!id}
            onClick={() => setOpen(true)}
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
      {open && (
        <KeyDialog
          needCode={me.data?.totp === true}
          push={push}
          onClose={() => setOpen(false)}
        />
      )}
    </>
  );
}
