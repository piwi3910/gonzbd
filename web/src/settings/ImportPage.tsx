import { useEffect, useId, useState, type SyntheticEvent } from "react";
import { api, ApiError } from "../api/client.ts";
import { Alert, Badge, Button, Stepper } from "../ds/index.ts";
import { formatDate } from "../format.ts";
import { navigate } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { Box } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  cleanPreview,
  type LastImport,
  type Preview,
  type Result,
} from "./import.ts";
import { ImportReview } from "./ImportReview.tsx";
import "./panes.css";

const STEPS = ["Upload sabnzbd.ini", "Review", "Map paths", "Apply"];

type Step =
  | { kind: "upload" }
  | { kind: "review"; preview: Preview }
  | { kind: "done"; result: Result };

function Upload({ onPreview }: { onPreview: (p: Preview) => void }) {
  const id = useId();
  const [file, setFile] = useState<File | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: SyntheticEvent) {
    e.preventDefault();
    if (!file) {
      setError("Choose your sabnzbd.ini file first.");
      return;
    }
    setError("");
    setBusy(true);
    try {
      const body = new FormData();
      body.append("file", file, file.name);
      onPreview(
        cleanPreview(
          await api<Preview>("/api/v1/import/sabnzbd/preview", {
            method: "POST",
            body,
          }),
        ),
      );
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Box
      pad
      title="Upload your configuration"
      sub="Brings over servers, categories, API keys, RSS feeds with their filters, sorters, folders and the speed limit from a sabnzbd.ini file. Your queue and history are not imported and no scripts are run."
    >
      <form
        className="gz-set-file"
        onSubmit={(e) => void submit(e)}
        aria-label="Upload sabnzbd.ini"
        noValidate
      >
        <label htmlFor={id} style={{ fontSize: 12 }}>
          SABnzbd config file (sabnzbd.ini)
        </label>
        <input
          id={id}
          type="file"
          accept=".ini,text/plain"
          aria-invalid={!!error}
          aria-describedby={error ? `${id}-err` : undefined}
          onChange={(e) => setFile(e.target.files?.[0] ?? null)}
        />
        <Button type="submit" size="sm" icon="eye" disabled={busy}>
          {busy ? "Reading…" : "Preview import"}
        </Button>
      </form>
      {error && (
        <p id={`${id}-err`} className="gz-set-err" role="alert">
          {error}
        </p>
      )}
    </Box>
  );
}

function ResultView({
  result,
  busy,
  onRollback,
}: {
  result: Result;
  busy: boolean;
  onRollback: () => void;
}) {
  const rows = [
    ...result.servers.map((a) => ({ kind: "Server", ...a })),
    ...result.categories.map((a) => ({ kind: "Category", ...a })),
    ...result.api_keys.map((a) => ({ kind: "API key", ...a })),
    ...(result.feeds ?? []).map((a) => ({ kind: "RSS feed", ...a })),
    ...(result.sorters ?? []).map((a) => ({ kind: "Sorter", ...a })),
    ...(result.folders ?? []).map((a) => ({ kind: "Folder", ...a })),
    ...(result.bandwidth ? [{ kind: "Speed limit", ...result.bandwidth }] : []),
  ];
  return (
    <>
      <Alert tone="good" title="Import finished.">
        {result.backup
          ? `A backup named ${result.backup} was made first. `
          : ""}
        Change the host in the apps that use the API to this one so they use
        gonzbd.
      </Alert>
      <Box plain title="What was imported">
        <div
          className="gz-set-box__scroll"
          tabIndex={0}
          role="region"
          aria-label="What was imported"
        >
          <table
            className="az-table gz-t gz-set-table"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">What was imported</caption>
            <thead>
              <tr>
                <th scope="col">Item</th>
                <th scope="col">Name</th>
                <th scope="col">Outcome</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={`${r.kind}-${r.name}`}>
                  <td>{r.kind}</td>
                  <td>{r.name}</td>
                  <td>
                    <Badge tone={r.action === "skipped" ? "outline" : "good"}>
                      {r.action}
                    </Badge>
                    {r.reason && <small>{r.reason}</small>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Box>
      {result.server_checks.length > 0 && (
        <Box pad title="Server connection checks">
          {result.server_checks.map((c) => (
            <div className="gz-set-kv" key={c.name}>
              <span>
                {c.name} ({c.host}:{c.port})
              </span>
              <span className={c.ok || c.skipped ? "" : "gz-set-err"}>
                {c.ok ? "Connected. " : c.skipped ? "Skipped. " : "Failed. "}
                {c.message}
              </span>
            </div>
          ))}
        </Box>
      )}
      {result.path_checks.length > 0 && (
        <Box pad title="Folder checks">
          {result.path_checks.map((c) => (
            <div className="gz-set-kv" key={c.role}>
              <span className="gz-mono">{c.path}</span>
              <span className={c.ok || c.skipped ? "" : "gz-set-err"}>
                {c.ok ? "Ok. " : c.skipped ? "Skipped. " : "Problem. "}
                {c.message}
              </span>
            </div>
          ))}
        </Box>
      )}
      {result.warnings.map((w) => (
        <Alert key={w} tone="warn">
          {w}
        </Alert>
      ))}
      <div className="az-card gz-set-endbar">
        <span className="gz-set-note">
          Undo from Settings › Backup and import any time.
        </span>
        <span style={{ display: "flex", gap: 8 }}>
          {result.rollback_available && (
            <Button
              variant="secondary"
              size="sm"
              icon="rotate-ccw"
              disabled={busy}
              onClick={onRollback}
            >
              Roll back this import
            </Button>
          )}
          <Button
            size="sm"
            icon="check"
            onClick={() => navigate("settings", "backup")}
          >
            Done
          </Button>
        </span>
      </div>
    </>
  );
}

/** The SABnzbd import wizard: upload, review and decide, apply. */
export function ImportPage() {
  const [step, setStep] = useState<Step>({ kind: "upload" });
  const [last, setLast] = useState<LastImport | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [unavailable, setUnavailable] = useState(false);

  async function loadLast() {
    try {
      const r = await api<{ last: LastImport | null }>(
        "/api/v1/import/sabnzbd",
      );
      setLast(r.last);
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setUnavailable(true);
    }
  }
  useEffect(() => {
    void loadLast();
  }, []);

  async function rollback(id: string) {
    setBusy(true);
    setError("");
    try {
      await api("/api/v1/import/sabnzbd/rollback", {
        method: "POST",
        body: { id },
      });
      setStep({ kind: "upload" });
      await loadLast();
    } catch (e) {
      setError(`Could not roll back: ${errorText(e)}`);
    } finally {
      setBusy(false);
    }
  }

  function drop(p: Preview) {
    if (p.token)
      void api("/api/v1/import/sabnzbd/cancel", {
        method: "POST",
        body: { token: p.token },
      }).catch(() => undefined);
  }

  const current = step.kind === "upload" ? 0 : step.kind === "review" ? 1 : 4;
  return (
    <>
      <PageHead
        eyebrow="Configuration"
        title="Import from SABnzbd"
        sub="Nothing is saved until you apply. A rollback copy of your current settings is kept."
        actions={
          <Button
            variant="ghost"
            size="sm"
            icon="x"
            onClick={() => {
              if (step.kind === "review") drop(step.preview);
              navigate("settings", "backup");
            }}
          >
            Cancel import
          </Button>
        }
      />
      <div className="gz-set-body">
        <section className="az-card gz-set-box__pad" aria-label="Progress">
          <Stepper steps={STEPS} current={current} />
        </section>
        {unavailable && (
          <Alert tone="warn" title="Import is not available">
            SABnzbd import is not available on this server.
          </Alert>
        )}
        {error && (
          <Alert tone="bad" title="Something went wrong">
            {error}
          </Alert>
        )}
        {step.kind === "upload" && (
          <>
            <Upload
              onPreview={(p) => setStep({ kind: "review", preview: p })}
            />
            {last && !last.rolled_back_at && (
              <Box
                pad
                title="Last import"
                sub={`Applied ${formatDate(last.applied_at)}.`}
              >
                {last.rollback_available ? (
                  <div>
                    <Button
                      variant="secondary"
                      size="sm"
                      icon="rotate-ccw"
                      disabled={busy}
                      onClick={() => void rollback(last.id)}
                    >
                      Roll back this import
                    </Button>
                  </div>
                ) : (
                  <p className="gz-set-note">
                    It can no longer be rolled back because settings changed
                    afterwards.
                  </p>
                )}
              </Box>
            )}
          </>
        )}
        {step.kind === "review" && (
          <ImportReview
            preview={step.preview}
            onBack={() => {
              drop(step.preview);
              setStep({ kind: "upload" });
            }}
            onApplied={(result) => {
              setStep({ kind: "done", result });
              void loadLast();
            }}
          />
        )}
        {step.kind === "done" && (
          <ResultView
            result={step.result}
            busy={busy}
            onRollback={() => void rollback(step.result.import_id)}
          />
        )}
      </div>
    </>
  );
}
