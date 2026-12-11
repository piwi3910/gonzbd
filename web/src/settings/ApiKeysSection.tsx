import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { ConfirmDialog } from "../ui/ConfirmDialog.tsx";
import { errorText, listFrom, type Outcome } from "./helpers.ts";
import { OutcomeLine, Section } from "./shared.tsx";

export interface KeyInfo {
  scope: string;
  /** The key with all but its last characters hidden. */
  masked: string;
}

const SCOPES: Record<string, { label: string; what: string }> = {
  main: {
    label: "Main API key",
    what: "Full access to the API. Give it to Sonarr, Radarr and other tools that manage downloads.",
  },
  nzb: {
    label: "NZB API key",
    what: "Can only add NZB files. Safer to hand to indexers and bookmarklets.",
  },
};

/** Accepts the key list as an array or wrapped in an object. */
function normalize(data: unknown): KeyInfo[] {
  const raw = listFrom<Record<string, unknown>>(data, "keys");
  const items =
    raw.length > 0 ? raw : listFrom<Record<string, unknown>>(data, "api_keys");
  return items.map((k) => ({
    scope: String(k.scope ?? ""),
    masked: String(k.masked ?? k.key ?? k.value ?? k.preview ?? ""),
  }));
}

const revealed = (d: unknown): string => {
  const o = (d ?? {}) as Record<string, unknown>;
  return String(o.key ?? o.value ?? "");
};

const keyPath = (scope: string, action: string) =>
  `/api/v1/apikeys/${encodeURIComponent(scope)}/${action}`;

export function ApiKeysSection() {
  const [keys, setKeys] = useState<KeyInfo[] | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [shown, setShown] = useState<Record<string, string>>({});
  const [regenerating, setRegenerating] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [outcome, setOutcome] = useState<Outcome>(null);

  const load = useCallback(async () => {
    try {
      setKeys(normalize(await api("/api/v1/apikeys")));
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setUnavailable(true);
      else setOutcome({ kind: "error", text: errorText(e) });
    }
  }, []);
  useEffect(() => {
    void load();
  }, [load]);

  async function reveal(scope: string) {
    setOutcome(null);
    try {
      const key = revealed(await api(keyPath(scope, "reveal")));
      setShown((s) => ({ ...s, [scope]: key }));
    } catch (e) {
      setOutcome({
        kind: "error",
        text: `Could not show the ${scope} key: ${errorText(e)}`,
      });
    }
  }

  const hide = (scope: string) =>
    setShown((s) => {
      const rest = { ...s };
      delete rest[scope];
      return rest;
    });

  async function regenerate() {
    const scope = regenerating;
    if (!scope) return;
    setBusy(true);
    try {
      await api(keyPath(scope, "regenerate"), { method: "POST" });
      hide(scope);
      setRegenerating(null);
      setOutcome({
        kind: "ok",
        text: `The ${SCOPES[scope]?.label ?? scope} was regenerated. Update every tool that used the old one.`,
      });
      await load();
    } catch (e) {
      setRegenerating(null);
      setOutcome({
        kind: "error",
        text: `Could not regenerate the key: ${errorText(e)}`,
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Section id="api-keys" title="API keys">
      <p className="hint">
        Keys are hidden on screen so a glance at your screen does not leak them.
        That is masking, not encryption: anyone signed in to this page can
        reveal them, and they are stored as plain text in the database.
      </p>
      <OutcomeLine outcome={outcome} />
      {unavailable && (
        <p className="empty">
          API key management is not available on this server yet.
        </p>
      )}
      {!keys && !unavailable && <p role="status">Loading API keys...</p>}
      {keys && keys.length === 0 && <p className="empty">No API keys yet.</p>}
      {keys && keys.length > 0 && (
        <ul className="rows">
          {keys.map((k) => {
            const info = SCOPES[k.scope];
            const open = shown[k.scope];
            return (
              <li key={k.scope} className="panel key-row">
                <div className="job-main">
                  <h3 className="job-name">
                    {info?.label ?? `${k.scope} key`}
                  </h3>
                  <span className="badge">scope: {k.scope}</span>
                </div>
                {info && <p className="muted">{info.what}</p>}
                <p>
                  <span className="sr-only">{info?.label ?? k.scope}: </span>
                  <code className="secret" data-testid={`key-${k.scope}`}>
                    {open ?? k.masked}
                  </code>
                </p>
                <div className="job-actions">
                  {open === undefined ? (
                    <button
                      type="button"
                      aria-label={`Show key (${k.scope})`}
                      onClick={() => void reveal(k.scope)}
                    >
                      Show key
                    </button>
                  ) : (
                    <button
                      type="button"
                      aria-label={`Hide key (${k.scope})`}
                      onClick={() => hide(k.scope)}
                    >
                      Hide key
                    </button>
                  )}
                  <button
                    type="button"
                    aria-label={`Regenerate (${k.scope})`}
                    onClick={() => setRegenerating(k.scope)}
                  >
                    Regenerate
                  </button>
                </div>
              </li>
            );
          })}
        </ul>
      )}
      {regenerating && (
        <ConfirmDialog
          title={`Regenerate the ${SCOPES[regenerating]?.label ?? regenerating}?`}
          confirmLabel="Regenerate key"
          busy={busy}
          onCancel={() => setRegenerating(null)}
          onConfirm={() => void regenerate()}
        >
          <p>
            The current key stops working at once. Sonarr, Radarr and any other
            tool using it must be given the new key.
          </p>
        </ConfirmDialog>
      )}
    </Section>
  );
}
