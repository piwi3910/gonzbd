import { useState } from "react";
import { api } from "../api/client.ts";
import {
  Button,
  IconButton,
  Input,
  Modal,
  Select,
  Switch,
} from "../ds/index.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  ago,
  SCOPES,
  scopeCan,
  type ClientKey,
  type ClientScope,
} from "./users.ts";

interface Shown {
  name: string;
  key: string;
  rotated: boolean;
}

/** The key, once. Only a hash is stored, so closing this dialog loses it for good. */
function ShownKey({
  shown,
  push,
  onClose,
}: {
  shown: Shown;
  push: Push;
  onClose: () => void;
}) {
  async function copy() {
    try {
      await navigator.clipboard.writeText(shown.key);
      push({ tone: "good", title: "Key copied" });
    } catch {
      push({
        tone: "warn",
        title: "Could not copy",
        body: "Select the key and copy it by hand.",
      });
    }
  }
  return (
    <Modal
      title={
        shown.rotated ? `New key for ${shown.name}` : `Key for ${shown.name}`
      }
      description="Copy it now. It is shown only once; gonzbd keeps just a hash and cannot show it again."
      onClose={onClose}
      width={520}
      actions={
        <>
          <Button
            variant="secondary"
            size="sm"
            icon="copy"
            onClick={() => void copy()}
          >
            Copy key
          </Button>
          <Button size="sm" onClick={onClose}>
            Done
          </Button>
        </>
      }
    >
      <Input
        label="API key"
        mono
        readOnly
        value={shown.key}
        onFocus={(e) => e.target.select()}
        hint={
          shown.rotated
            ? "The old key stopped working. Give this one to the app."
            : "Give this key to the app as its SABnzbd API key."
        }
      />
    </Modal>
  );
}

function NewKey({
  onClose,
  onDone,
}: {
  onClose: () => void;
  onDone: (k: ClientKey & { key: string }) => void;
}) {
  const [name, setName] = useState("");
  const [scope, setScope] = useState<ClientScope>("own_jobs_only");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function save() {
    if (!name.trim()) return setError("Name the app that will use this key");
    setBusy(true);
    setError("");
    try {
      onDone(
        await api<ClientKey & { key: string }>("/api/v1/apikeys", {
          method: "POST",
          body: { name: name.trim(), scope },
        }),
      );
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title="New key"
      description="One key per app, so each can be switched off or rotated on its own."
      onClose={onClose}
      width={460}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            Create key
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label="App"
          placeholder="Media manager"
          autoComplete="off"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label="Can"
          options={SCOPES.map((s) => ({ value: s.value, label: s.label }))}
          value={scope}
          onChange={(e) => setScope(e.target.value as ClientScope)}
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

/**
 * API keys per app. The artboard's per-row Copy button is left out on purpose:
 * only a hash of each key is stored, so a key can be copied only when it is made or rotated.
 */
export function ClientKeysBox({ push }: { push: Push }) {
  const list = useLoad<{ clients: ClientKey[] }>("/api/v1/apikeys");
  const [adding, setAdding] = useState(false);
  const [shown, setShown] = useState<Shown | null>(null);
  const [rotating, setRotating] = useState<ClientKey | null>(null);
  const [revoking, setRevoking] = useState<ClientKey | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const clients = list.data?.clients ?? [];

  async function toggle(k: ClientKey, enabled: boolean) {
    try {
      await api(`/api/v1/apikeys/${encodeURIComponent(k.id)}`, {
        method: "PATCH",
        body: { enabled },
      });
    } catch (e) {
      push({
        tone: "bad",
        title: `Could not ${enabled ? "enable" : "disable"} ${k.name}`,
        body: errorText(e),
      });
    }
    list.reload();
  }

  async function act(
    k: ClientKey,
    action: "rotate" | "revoke",
  ): Promise<ClientKey & { key?: string }> {
    return api(`/api/v1/apikeys/${encodeURIComponent(k.id)}/${action}`, {
      method: "POST",
    });
  }

  async function rotate() {
    if (!rotating) return;
    setBusy(true);
    setError("");
    try {
      const r = await act(rotating, "rotate");
      setShown({ name: rotating.name, key: r.key ?? "", rotated: true });
      setRotating(null);
      list.reload();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function revoke() {
    if (!revoking) return;
    setBusy(true);
    setError("");
    try {
      await act(revoking, "revoke");
      push({ tone: "good", title: `The key for ${revoking.name} was revoked` });
      setRevoking(null);
      list.reload();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <Box
        title="API keys per app"
        sub="One key per client, so one app can never remove what another added. Each key only sees and changes its own jobs unless it has full access."
        actions={
          <Button size="sm" icon="plus" onClick={() => setAdding(true)}>
            New key
          </Button>
        }
      >
        {list.loading || list.error ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={list.loading}
              error={list.error}
              onRetry={list.reload}
              what="the API keys"
            />
          </div>
        ) : clients.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            No per-app keys yet. New key makes the first one.
          </p>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label="API keys per app"
          >
            <table
              className="az-table gz-t gz-set-table gz-set-table--fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">API keys per app</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "20%" }}>
                    App
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    Key
                  </th>
                  <th scope="col" style={{ width: "26%" }}>
                    Can
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    Last used
                  </th>
                  <th scope="col" style={{ width: "6%" }}>
                    On
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "12%" }}>
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {clients.map((k) => (
                  <tr key={k.id} className="az-table__row--click">
                    <td>
                      <span className="az-table__primary">{k.name}</span>
                    </td>
                    <td>
                      <span className="gz-mono" style={{ fontSize: 12 }}>
                        {k.prefix}…
                      </span>
                    </td>
                    <td>
                      <span style={{ fontSize: 12 }}>{scopeCan(k.scope)}</span>
                    </td>
                    <td>
                      <span style={{ fontSize: 12, color: "var(--az-muted)" }}>
                        {k.lastUsedAt
                          ? [k.lastClient, ago(k.lastUsedAt)]
                              .filter(Boolean)
                              .join(" · ")
                          : "never used"}
                      </span>
                    </td>
                    <td>
                      <Switch
                        aria-label={`Enable ${k.name}`}
                        checked={k.enabled}
                        onChange={(e) => void toggle(k, e.target.checked)}
                      />
                    </td>
                    <td className="gz-right">
                      <span className="gz-set-btnrow">
                        <IconButton
                          icon="refresh-cw"
                          label={`Rotate ${k.name}`}
                          onClick={() => {
                            setError("");
                            setRotating(k);
                          }}
                        />
                        <IconButton
                          icon="trash-2"
                          label={`Revoke ${k.name}`}
                          onClick={() => {
                            setError("");
                            setRevoking(k);
                          }}
                        />
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Box>

      {adding && (
        <NewKey
          onClose={() => setAdding(false)}
          onDone={(k) => {
            setAdding(false);
            setShown({ name: k.name, key: k.key, rotated: false });
            list.reload();
          }}
        />
      )}
      {shown && (
        <ShownKey shown={shown} push={push} onClose={() => setShown(null)} />
      )}
      {rotating && (
        <Modal
          title={`Rotate the key for ${rotating.name}?`}
          onClose={() => setRotating(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setRotating(null)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                icon="refresh-cw"
                disabled={busy}
                onClick={() => void rotate()}
              >
                Rotate key
              </Button>
            </>
          }
        >
          The current key stops working at once. {rotating.name} must be given
          the new one.
          {error && (
            <p className="gz-set-err" role="alert">
              {error}
            </p>
          )}
        </Modal>
      )}
      {revoking && (
        <Modal
          title={`Revoke the key for ${revoking.name}?`}
          onClose={() => setRevoking(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setRevoking(null)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                disabled={busy}
                onClick={() => void revoke()}
              >
                Revoke key
              </Button>
            </>
          }
        >
          The key stops working at once and cannot be brought back; make a new
          key if {revoking.name} needs access again.
          {error && (
            <p className="gz-set-err" role="alert">
              {error}
            </p>
          )}
        </Modal>
      )}
    </>
  );
}
