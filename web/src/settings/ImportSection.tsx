import { useEffect, useId, useState, type SyntheticEvent } from "react";
import { api, ApiError } from "../api/client.ts";
import { formatDate, formatSpeed } from "../format.ts";
import { errorText, type Outcome } from "./helpers.ts";
import { OutcomeLine, Section } from "./shared.tsx";

// Shapes of internal/sabimport (plan.go, importer.go).
interface Item {
  area: string;
  name?: string;
  setting: string;
  status: "supported" | "changed" | "unsupported";
  value?: string;
  target?: string;
  reason?: string;
}
interface ServerPlan {
  key: string;
  name: string;
  host: string;
  port: number;
  tls: boolean;
  username: string;
  password: string;
  importable: boolean;
  problem?: string;
  duplicate: boolean;
  duplicate_of?: string;
  selected: boolean;
}
interface CategoryPlan {
  name: string;
  dir: string;
  exists: boolean;
  selected: boolean;
}
interface KeyPlan {
  scope: string;
  value: string;
  present: boolean;
  conflict: boolean;
  selected: boolean;
}
interface PathPlan {
  setting: string;
  value: string;
  target: string;
  current?: string;
  conflict: boolean;
}
interface BandwidthPlan {
  raw: string;
  percent: number;
  bytes_per_second: number;
  current: number;
  conflict: boolean;
  selected: boolean;
}
interface Preview {
  token?: string;
  expires_at?: string;
  servers: ServerPlan[];
  categories: CategoryPlan[];
  api_keys: KeyPlan[];
  paths: PathPlan[];
  bandwidth?: BandwidthPlan;
  items: Item[];
  conflicts: { kind: string; subject: string; detail: string }[];
  warnings: string[];
  counts: { supported: number; unsupported: number; changed: number };
}
interface Applied {
  name: string;
  action: string;
  reason?: string;
}
interface Result {
  import_id: string;
  servers: Applied[];
  categories: Applied[];
  api_keys: Applied[];
  bandwidth?: Applied;
  server_checks: {
    name: string;
    host: string;
    port: number;
    ok: boolean;
    skipped?: boolean;
    stage?: string;
    message: string;
  }[];
  path_checks: {
    role: string;
    path: string;
    ok: boolean;
    skipped?: boolean;
    message: string;
  }[];
  rollback_available: boolean;
  warnings: string[];
}
interface Last {
  id: string;
  applied_at: string;
  rolled_back_at?: string;
  rollback_available: boolean;
}

const STATUS_LABEL = {
  supported: "Supported",
  changed: "Changed",
  unsupported: "Not imported",
} as const;

const arr = <T,>(v: T[] | null | undefined): T[] => v ?? [];

/** Go encodes empty lists as null; the view maps over all of them. */
function cleanPreview(p: Preview): Preview {
  return {
    ...p,
    servers: arr(p.servers),
    categories: arr(p.categories),
    api_keys: arr(p.api_keys),
    paths: arr(p.paths),
    items: arr(p.items),
    conflicts: arr(p.conflicts),
    warnings: arr(p.warnings),
  };
}

function cleanResult(r: Result): Result {
  return {
    ...r,
    servers: arr(r.servers),
    categories: arr(r.categories),
    api_keys: arr(r.api_keys),
    server_checks: arr(r.server_checks),
    path_checks: arr(r.path_checks),
    warnings: arr(r.warnings),
  };
}

type Step =
  | { kind: "upload" }
  | { kind: "preview"; preview: Preview }
  | { kind: "done"; result: Result };

export function ImportSection() {
  const [step, setStep] = useState<Step>({ kind: "upload" });
  const [last, setLast] = useState<Last | null>(null);
  const [outcome, setOutcome] = useState<Outcome>(null);
  const [busy, setBusy] = useState(false);
  const [unavailable, setUnavailable] = useState(false);

  async function loadLast() {
    try {
      const r = await api<{ last: Last | null }>("/api/v1/import/sabnzbd");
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
    setOutcome(null);
    try {
      await api("/api/v1/import/sabnzbd/rollback", {
        method: "POST",
        body: { id },
      });
      setOutcome({
        kind: "ok",
        text: "The import was rolled back. Servers, categories, API keys and the bandwidth limit are as they were before.",
      });
      setStep({ kind: "upload" });
      await loadLast();
    } catch (e) {
      setOutcome({
        kind: "error",
        text: `Could not roll back: ${errorText(e)}`,
      });
    } finally {
      setBusy(false);
    }
  }

  if (unavailable)
    return (
      <Section id="import" title="Import from SABnzbd">
        <p className="empty">SABnzbd import is not available on this server.</p>
      </Section>
    );

  return (
    <Section id="import" title="Import from SABnzbd">
      <p className="hint">
        Brings over servers, categories, API keys and the speed limit from a
        sabnzbd.ini file. Nothing changes until you have seen the preview and
        chosen what to import. Your queue and history are not imported and no
        scripts are run.
      </p>
      <OutcomeLine outcome={outcome} />
      {step.kind === "upload" && (
        <>
          <Upload
            onPreview={(p) => {
              setOutcome(null);
              setStep({ kind: "preview", preview: p });
            }}
          />
          {last && !last.rolled_back_at && (
            <div className="panel">
              <h3>Last import</h3>
              <p>Applied {formatDate(last.applied_at)}.</p>
              {last.rollback_available ? (
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => void rollback(last.id)}
                >
                  Roll back this import
                </button>
              ) : (
                <p className="muted">
                  It can no longer be rolled back because settings changed
                  afterwards.
                </p>
              )}
            </div>
          )}
        </>
      )}
      {step.kind === "preview" && (
        <PreviewStep
          preview={step.preview}
          onCancel={() => {
            if (step.preview.token)
              void api("/api/v1/import/sabnzbd/cancel", {
                method: "POST",
                body: { token: step.preview.token },
              }).catch(() => undefined);
            setStep({ kind: "upload" });
          }}
          onApplied={(result) => {
            setStep({ kind: "done", result });
            void loadLast();
          }}
        />
      )}
      {step.kind === "done" && (
        <ResultStep
          result={step.result}
          busy={busy}
          onRollback={() => void rollback(step.result.import_id)}
          onDone={() => setStep({ kind: "upload" })}
        />
      )}
    </Section>
  );
}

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
    <form
      className="settings-form"
      onSubmit={(e) => void submit(e)}
      aria-label="Upload sabnzbd.ini"
      noValidate
    >
      <h3>1. Upload your configuration</h3>
      <div className="field">
        <label htmlFor={id}>SABnzbd config file (sabnzbd.ini)</label>
        <input
          id={id}
          type="file"
          accept=".ini,text/plain"
          aria-invalid={!!error}
          aria-describedby={error ? `${id}-err` : undefined}
          onChange={(e) => setFile(e.target.files?.[0] ?? null)}
        />
        {error && (
          <p id={`${id}-err`} className="field-error" role="alert">
            {error}
          </p>
        )}
      </div>
      <div className="form-actions">
        <button type="submit" className="primary" disabled={busy}>
          {busy ? "Reading..." : "Preview import"}
        </button>
      </div>
    </form>
  );
}

function PreviewStep({
  preview,
  onCancel,
  onApplied,
}: {
  preview: Preview;
  onCancel: () => void;
  onApplied: (r: Result) => void;
}) {
  const [servers, setServers] = useState(
    () => new Set(preview.servers.filter((s) => s.selected).map((s) => s.key)),
  );
  const [cats, setCats] = useState(
    () =>
      new Set(preview.categories.filter((c) => c.selected).map((c) => c.name)),
  );
  const [replaceKeys, setReplaceKeys] = useState(() =>
    preview.api_keys.some((k) => k.selected && k.conflict),
  );
  const [bandwidth, setBandwidth] = useState(
    () => preview.bandwidth?.selected ?? false,
  );
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const toggle = (
    set: Set<string>,
    setter: (s: Set<string>) => void,
    key: string,
  ) => {
    const next = new Set(set);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    setter(next);
  };

  async function apply() {
    setBusy(true);
    setError("");
    try {
      const result = await api<Result>("/api/v1/import/sabnzbd/apply", {
        method: "POST",
        body: {
          token: preview.token,
          servers: [...servers],
          categories: [...cats],
          replace_api_keys: replaceKeys,
          bandwidth: preview.bandwidth ? bandwidth : undefined,
        },
      });
      onApplied(cleanResult(result));
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  const chosen =
    servers.size + cats.size + (replaceKeys ? 1 : 0) + (bandwidth ? 1 : 0);
  const pathWarning = preview.paths.length > 0;

  return (
    <div className="import-preview">
      <h3>2. Review and choose</h3>
      <p role="status" className="counts-line">
        {preview.counts.supported} settings supported, {preview.counts.changed}{" "}
        changed, {preview.counts.unsupported} not imported.
      </p>
      {preview.warnings.length > 0 && (
        <ul className="notice warning-list" aria-label="Warnings">
          {preview.warnings.map((w) => (
            <li key={w}>{w}</li>
          ))}
        </ul>
      )}
      {preview.conflicts.length > 0 && (
        <div className="panel">
          <h4>Conflicts to look at</h4>
          <ul>
            {preview.conflicts.map((c) => (
              <li key={`${c.kind}-${c.subject}`}>
                <strong>{c.subject}</strong>: {c.detail}
              </li>
            ))}
          </ul>
        </div>
      )}

      {preview.servers.length > 0 && (
        <table className="settings-table">
          <caption>Servers</caption>
          <thead>
            <tr>
              <th scope="col">Import</th>
              <th scope="col">Server</th>
              <th scope="col">Account</th>
              <th scope="col">Notes</th>
            </tr>
          </thead>
          <tbody>
            {preview.servers.map((s) => (
              <tr key={s.key}>
                <td>
                  <input
                    type="checkbox"
                    aria-label={`Import server ${s.name || s.host}`}
                    checked={servers.has(s.key)}
                    disabled={!s.importable}
                    onChange={() => toggle(servers, setServers, s.key)}
                  />
                </td>
                <th scope="row">
                  {s.name || s.host}
                  <span className="muted block">
                    {s.host}:{s.port} {s.tls ? "(TLS)" : "(no TLS)"}
                  </span>
                </th>
                <td>
                  {s.username || "none"}
                  <span className="muted block">
                    Password {s.password || "not set"}
                  </span>
                </td>
                <td>
                  {!s.importable && (
                    <span className="bad-text">
                      {s.problem ?? "cannot be imported"}
                    </span>
                  )}
                  {s.duplicate && (
                    <span className="block">
                      Replaces the existing server{" "}
                      {s.duplicate_of ?? "with the same host"}.
                    </span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {preview.categories.length > 0 && (
        <table className="settings-table">
          <caption>Categories</caption>
          <thead>
            <tr>
              <th scope="col">Import</th>
              <th scope="col">Category</th>
              <th scope="col">Folder</th>
              <th scope="col">Notes</th>
            </tr>
          </thead>
          <tbody>
            {preview.categories.map((c) => (
              <tr key={c.name}>
                <td>
                  <input
                    type="checkbox"
                    aria-label={`Import category ${c.name}`}
                    checked={cats.has(c.name)}
                    onChange={() => toggle(cats, setCats, c.name)}
                  />
                </td>
                <th scope="row">{c.name}</th>
                <td className="path">{c.dir || "(complete folder)"}</td>
                <td>
                  {c.exists ? "Replaces the category of the same name." : ""}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {preview.api_keys.some((k) => k.present) && (
        <div className="panel">
          <h4>API keys</h4>
          <ul>
            {preview.api_keys
              .filter((k) => k.present)
              .map((k) => (
                <li key={k.scope}>
                  {k.scope === "nzb" ? "NZB key" : "Main key"}{" "}
                  <code className="secret">{k.value}</code>
                  {k.conflict
                    ? " differs from the key in use."
                    : " matches the key in use."}
                </li>
              ))}
          </ul>
          {preview.api_keys.some((k) => k.conflict) && (
            <label className="check">
              <input
                type="checkbox"
                checked={replaceKeys}
                onChange={(e) => setReplaceKeys(e.target.checked)}
              />
              Replace the API keys in use with the imported ones (Sonarr and
              Radarr keep working only if you update them)
            </label>
          )}
          <p className="hint">
            Keys are shown masked: only the last characters are visible.
          </p>
        </div>
      )}

      {preview.bandwidth && (
        <div className="panel">
          <h4>Speed limit</h4>
          <p>
            SABnzbd limit {preview.bandwidth.raw || "none"} becomes{" "}
            {preview.bandwidth.bytes_per_second > 0
              ? formatSpeed(preview.bandwidth.bytes_per_second)
              : "no limit"}
            {preview.bandwidth.conflict && (
              <>
                {" "}
                (currently{" "}
                {preview.bandwidth.current > 0
                  ? formatSpeed(preview.bandwidth.current)
                  : "no limit"}
                )
              </>
            )}
            .
          </p>
          <label className="check">
            <input
              type="checkbox"
              checked={bandwidth}
              onChange={(e) => setBandwidth(e.target.checked)}
            />
            Apply the speed limit
          </label>
        </div>
      )}

      {pathWarning && (
        <div className="panel">
          <h4>Folders (not applied)</h4>
          <p className="hint">
            Folders come from the container configuration, so they are not
            changed. A path from SABnzbd only means something here when the same
            location is mounted into gonzbd and into Sonarr and Radarr at the
            same path.
          </p>
          <ul>
            {preview.paths.map((p) => (
              <li key={p.setting} className="path">
                {p.setting}: {p.value}
                {p.conflict && p.current ? ` (gonzbd uses ${p.current})` : ""}
              </li>
            ))}
          </ul>
        </div>
      )}

      <details className="panel">
        <summary>All settings in the file ({preview.items.length})</summary>
        <table className="settings-table">
          <caption className="sr-only">
            Every SABnzbd setting and what happens to it
          </caption>
          <thead>
            <tr>
              <th scope="col">Setting</th>
              <th scope="col">Result</th>
              <th scope="col">Detail</th>
            </tr>
          </thead>
          <tbody>
            {preview.items.map((it, i) => (
              <tr key={`${it.area}-${it.name}-${it.setting}-${i}`}>
                <th scope="row">
                  {it.name ? `${it.name}: ` : ""}
                  {it.setting}
                </th>
                <td>
                  <span className={`badge status-${it.status}`}>
                    {STATUS_LABEL[it.status]}
                  </span>
                </td>
                <td>
                  {it.value && <span className="block">{it.value}</span>}
                  {it.target && (
                    <span className="muted block">{it.target}</span>
                  )}
                  {it.reason && (
                    <span className="muted block">{it.reason}</span>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>

      {error && (
        <p role="alert" className="bad-text">
          {error}
        </p>
      )}
      <div className="form-actions">
        <button
          type="button"
          className="primary"
          disabled={busy || chosen === 0}
          onClick={() => void apply()}
        >
          {busy ? "Importing..." : "Import selected"}
        </button>
        <button type="button" onClick={onCancel}>
          Cancel
        </button>
      </div>
      {chosen === 0 && (
        <p className="hint">Choose at least one thing to import.</p>
      )}
    </div>
  );
}

function ResultStep({
  result,
  busy,
  onRollback,
  onDone,
}: {
  result: Result;
  busy: boolean;
  onRollback: () => void;
  onDone: () => void;
}) {
  const rows = [
    ...result.servers.map((a) => ({ kind: "Server", ...a })),
    ...result.categories.map((a) => ({ kind: "Category", ...a })),
    ...result.api_keys.map((a) => ({ kind: "API key", ...a })),
    ...(result.bandwidth ? [{ kind: "Speed limit", ...result.bandwidth }] : []),
  ];
  return (
    <div className="import-result">
      <h3>3. Result</h3>
      <p role="status" className="ok-text">
        Import finished.
      </p>
      <table className="settings-table">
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
              <th scope="row">{r.kind}</th>
              <td>{r.name}</td>
              <td>
                {r.action}
                {r.reason && <span className="muted block">{r.reason}</span>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      {result.server_checks.length > 0 && (
        <div className="panel">
          <h4>Server connection checks</h4>
          <ul>
            {result.server_checks.map((c) => (
              <li key={c.name} className={c.ok || c.skipped ? "" : "bad-text"}>
                {c.name} ({c.host}:{c.port}):{" "}
                {c.ok ? "connected. " : c.skipped ? "skipped. " : "failed. "}
                {c.message}
              </li>
            ))}
          </ul>
        </div>
      )}
      {result.path_checks.length > 0 && (
        <div className="panel">
          <h4>Folder checks</h4>
          <ul>
            {result.path_checks.map((c) => (
              <li key={c.role} className={c.ok || c.skipped ? "" : "bad-text"}>
                <span className="path">{c.path}</span>:{" "}
                {c.ok ? "ok. " : c.skipped ? "skipped. " : "problem. "}
                {c.message}
              </li>
            ))}
          </ul>
        </div>
      )}
      {result.warnings.length > 0 && (
        <ul className="notice warning-list" aria-label="Warnings">
          {result.warnings.map((w) => (
            <li key={w}>{w}</li>
          ))}
        </ul>
      )}
      <div className="form-actions">
        {result.rollback_available && (
          <button type="button" disabled={busy} onClick={onRollback}>
            Roll back this import
          </button>
        )}
        <button type="button" className="primary" onClick={onDone}>
          Done
        </button>
      </div>
    </div>
  );
}
