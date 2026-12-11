import { useState } from "react";
import { apiDownload, ApiError } from "../api/client.ts";
import { errorText, type Outcome } from "./helpers.ts";
import { OutcomeLine, Section } from "./shared.tsx";

/** Saves the blob through a temporary link, the way a download button does. */
function saveFile(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export function BackupSection() {
  const [busy, setBusy] = useState(false);
  const [outcome, setOutcome] = useState<Outcome>(null);

  async function download() {
    setBusy(true);
    setOutcome(null);
    try {
      const { blob, filename } = await apiDownload("/api/v1/backup");
      saveFile(blob, filename);
      setOutcome({ kind: "ok", text: `Backup downloaded as ${filename}.` });
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setOutcome({
          kind: "error",
          text: "Backups are not available on this server yet.",
        });
      else
        setOutcome({
          kind: "error",
          text: `The backup failed: ${errorText(e)}`,
        });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Section id="backup" title="Backup">
      <p className="hint">
        Downloads a consistent copy of your settings, servers, categories, queue
        and history. It does not include downloaded files. The backup contains
        your server passwords and API keys, so keep it somewhere private.
      </p>
      <div className="form-actions">
        <button
          type="button"
          className="primary"
          disabled={busy}
          onClick={() => void download()}
        >
          {busy ? "Preparing backup..." : "Download backup"}
        </button>
      </div>
      <OutcomeLine outcome={outcome} />
    </Section>
  );
}
