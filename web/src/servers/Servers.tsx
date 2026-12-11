import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type {
  ServerDown,
  ServerEntry,
  ServerStats,
  TestResult,
} from "../api/types.ts";
import {
  formatBytes,
  formatDate,
  formatDuration,
  formatSpeed,
} from "../format.ts";
import { ConfirmDialog } from "../ui/ConfirmDialog.tsx";
import { ServerForm, TestOutcome } from "./ServerForm.tsx";
import { Tuning } from "./Tuning.tsx";
import { useServerStats } from "./useServerStats.ts";
import { useServerTuning } from "./useServerTuning.ts";

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

export function Servers() {
  const [servers, setServers] = useState<ServerEntry[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [editing, setEditing] = useState<ServerEntry | "new" | null>(null);
  const [deleting, setDeleting] = useState<ServerEntry | null>(null);
  const [tests, setTests] = useState<
    Record<string, TestResult | "pending" | string>
  >({});
  const addButton = useRef<HTMLButtonElement>(null);

  const load = useCallback(async () => {
    try {
      setServers(await api<ServerEntry[]>("/api/v1/servers"));
      setError("");
    } catch (e) {
      setError(message(e));
    } finally {
      setLoaded(true);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const ids = servers.map((s) => s.id ?? "").filter(Boolean);
  const stats = useServerStats(ids);
  const { tuning, apply } = useServerTuning(ids);

  async function remove(s: ServerEntry) {
    setDeleting(null);
    try {
      await api(`/api/v1/servers/${encodeURIComponent(s.id ?? "")}`, {
        method: "DELETE",
      });
      await load();
    } catch (e) {
      setError(`Could not delete ${s.name}: ${message(e)}`);
    }
  }

  async function test(s: ServerEntry) {
    const id = s.id ?? "";
    setTests((t) => ({ ...t, [id]: "pending" }));
    try {
      const r = await api<TestResult>(
        `/api/v1/servers/${encodeURIComponent(id)}/test`,
        { method: "POST" },
      );
      setTests((t) => ({ ...t, [id]: r }));
    } catch (e) {
      setTests((t) => ({ ...t, [id]: message(e) }));
    }
  }

  function closeForm() {
    setEditing(null);
    setTimeout(() => addButton.current?.focus(), 0);
  }

  return (
    <>
      <div className="page-head">
        <h1>Servers</h1>
        <button
          ref={addButton}
          type="button"
          className="primary"
          onClick={() => setEditing("new")}
        >
          Add server
        </button>
      </div>
      {error && (
        <p role="alert" className="error-banner">
          {error}
        </p>
      )}

      {editing && (
        <ServerForm
          key={editing === "new" ? "new" : editing.id}
          server={editing === "new" ? null : editing}
          onCancel={closeForm}
          onSaved={() => {
            closeForm();
            void load();
          }}
        />
      )}

      <section aria-labelledby="servers-h">
        <h2 id="servers-h">
          Configured servers{" "}
          <span className="muted count">{servers.length}</span>
        </h2>
        {!loaded ? (
          <p role="status">Loading servers...</p>
        ) : servers.length === 0 ? (
          <p className="empty">
            No servers yet. Add your Usenet provider to start downloading.
          </p>
        ) : (
          <ul className="rows">
            {servers.map((s) => {
              const st = stats[s.id ?? ""];
              const t = tests[s.id ?? ""];
              return (
                <li key={s.id} className="server">
                  <div className="job-main">
                    <h3 className="job-name">{s.name || s.host}</h3>
                    <span className="badge">{s.role}</span>
                    {!s.enabled && <span className="badge bad">disabled</span>}
                    {st?.down && <span className="badge bad">Down</span>}
                    <span className="muted">
                      {s.host}:{s.port} {s.tls ? "(TLS)" : "(no TLS)"}
                    </span>
                  </div>
                  <p className="stats">
                    Up to {s.max_conns} connections &middot; priority{" "}
                    {s.priority}
                    {s.account &&
                      ` · account ${s.account} (shared limit ${s.account_max_conns})`}
                  </p>
                  {st?.down && <DownNotice down={st.down} />}
                  <Counters st={st} />
                  {tuning[s.id ?? ""] && (
                    <Tuning
                      id={s.id ?? ""}
                      name={s.name || s.host}
                      tuning={tuning[s.id ?? ""]!}
                      onChange={apply}
                    />
                  )}
                  <div className="job-actions">
                    <button
                      type="button"
                      onClick={() => setEditing(s)}
                      aria-label={`Edit ${s.name || s.host}`}
                    >
                      Edit
                    </button>
                    <button
                      type="button"
                      onClick={() => void test(s)}
                      disabled={t === "pending"}
                      aria-label={`Test connection to ${s.name || s.host}`}
                    >
                      Test connection
                    </button>
                    <button
                      type="button"
                      onClick={() => setDeleting(s)}
                      aria-label={`Delete ${s.name || s.host}`}
                    >
                      Delete
                    </button>
                  </div>
                  <div role="status" className="test-result">
                    {t === "pending" && <p>Testing...</p>}
                    {typeof t === "string" && t !== "pending" && (
                      <p className="bad-text">{t}</p>
                    )}
                    {t && typeof t === "object" && <TestOutcome r={t} />}
                  </div>
                </li>
              );
            })}
          </ul>
        )}
      </section>

      {deleting && (
        <ConfirmDialog
          title="Delete this server?"
          confirmLabel="Delete server"
          onCancel={() => setDeleting(null)}
          onConfirm={() => void remove(deleting)}
        >
          <p>
            <strong>{deleting.name || deleting.host}</strong> will be removed.
            Jobs already downloaded are not affected.
          </p>
        </ConfirmDialog>
      )}
    </>
  );
}

function Counters({ st }: { st: ServerStats | undefined }) {
  if (!st) return <p className="stats muted">Counters load in a moment...</p>;
  return (
    <dl className="counters">
      <div>
        <dt>Speed</dt>
        <dd>{formatSpeed(st.throughput_bytes_per_sec)}</dd>
      </div>
      <div>
        <dt>Downloaded</dt>
        <dd>{formatBytes(st.bytes)}</dd>
      </div>
      <div>
        <dt>Connections</dt>
        <dd>{st.active_connections}</dd>
      </div>
      <div>
        <dt>Articles ok</dt>
        <dd>{st.articles_ok}</dd>
      </div>
      <div>
        <dt>Missing</dt>
        <dd>{st.articles_missing}</dd>
      </div>
      <div>
        <dt>Failed</dt>
        <dd>{st.articles_failed}</dd>
      </div>
      {st.quota_bytes > 0 && (
        <div>
          <dt>Quota</dt>
          <dd>
            {formatBytes(st.quota_used)} of {formatBytes(st.quota_bytes)}
            <span className="muted">
              {" "}
              &middot; resets {formatDate(st.next_reset)}
            </span>
          </dd>
        </div>
      )}
    </dl>
  );
}

/** Why a server is down and when the engine tries it again. */
function DownNotice({ down }: { down: ServerDown }) {
  const secs = Math.ceil(
    (new Date(down.next_retry).getTime() - Date.now()) / 1000,
  );
  const retry =
    Number.isNaN(secs) || secs <= 0
      ? "retrying now"
      : `retrying in ${formatDuration(secs)} (at ${new Date(down.next_retry).toLocaleTimeString()})`;
  return (
    <p className="stats bad-text server-down">
      Unreachable since {formatDate(down.since)}
      {down.last_error && `: ${down.last_error}`} &middot; {retry}
    </p>
  );
}
