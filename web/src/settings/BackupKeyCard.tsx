import { useState } from "react";
import { api, type SessionState } from "../api/client.ts";
import { Alert, Button, Input, Modal } from "../ds/index.ts";
import { saveFile } from "./backup.ts";
import { Box, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { reauthBody, ReauthFields } from "./SignInDialogs.tsx";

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
      await navigator.clipboard.writeText(shown.key);
      push({ tone: "good", title: "Backup key copied" });
    } catch {
      push({
        tone: "warn",
        title: "Could not copy",
        body: "Select the key and copy it by hand.",
      });
    }
  }

  if (shown)
    return (
      <Modal
        title="Backup key"
        description={`Key ID ${shown.key_id}`}
        onClose={onClose}
        width={560}
        actions={
          <>
            <Button variant="ghost" size="sm" onClick={onClose}>
              Close
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="file-down"
              onClick={() =>
                saveFile(
                  new Blob([`${shown.key}\n`], { type: "text/plain" }),
                  `gonzbd-backup-key-${shown.key_id}.txt`,
                )
              }
            >
              Download
            </Button>
            <Button size="sm" icon="copy" onClick={() => void copy()}>
              Copy
            </Button>
          </>
        }
      >
        <div className="gz-set-form">
          <Input
            label="Backup key"
            mono
            readOnly
            value={shown.key}
            onFocus={(e) => e.currentTarget.select()}
          />
          <Alert tone="warn" title="Keep a copy somewhere else">
            Store this key outside this server, in a password manager for
            example. Backups sealed with it cannot be restored on another
            machine, or after the state folder is lost, without it.
          </Alert>
        </div>
      </Modal>
    );

  return (
    <Modal
      title="Show the backup key"
      description="Sign in again to see the key that encrypts the secrets in your backups."
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            size="sm"
            icon="key-round"
            disabled={busy || !password || (needCode && code.length < 6)}
            onClick={() => void reveal()}
          >
            Show key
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
        title="Backup key"
        sub="Every backup holds the secrets, encrypted with this instance's backup key"
        actions={
          <Button
            size="sm"
            variant="secondary"
            icon="key-round"
            disabled={!id}
            onClick={() => setOpen(true)}
          >
            Show backup key
          </Button>
        }
      >
        <p className="gz-set-note">
          {id && (
            <>
              Key ID <span className="gz-mono">{id}</span>.{" "}
            </>
          )}
          Keep a copy of the key somewhere other than this server. Without it,
          the secrets in a backup cannot be restored on another machine, or
          after the state folder is lost. A backup sealed with a passphrase
          needs that passphrase instead.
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
