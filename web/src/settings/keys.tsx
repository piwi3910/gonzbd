import { useCallback, useEffect, useState, type ReactNode } from "react";
import { api, ApiError } from "../api/client.ts";
import { Button, IconButton, Input, Modal, SettingsRow } from "../ds/index.ts";
import { errorText, listFrom } from "./helpers.ts";
import type { Push } from "./common.tsx";

export interface KeyInfo {
  scope: string;
  /** The key with all but its last characters hidden. */
  masked: string;
}

export const KEY_SCOPES: Record<
  string,
  { label: string; what: string; aria: string }
> = {
  main: {
    label: "SABnzbd API key",
    what: "Full access: queue, history, add, remove",
    aria: "API key",
  },
  nzb: {
    label: "NZB key",
    what: "Add only; safe for indexers and browser extensions",
    aria: "NZB key",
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

const keyPath = (scope: string, action: string) =>
  `/api/v1/apikeys/${encodeURIComponent(scope)}/${action}`;

export interface KeysState {
  keys: KeyInfo[] | null;
  /** True when the server has no key management at all. */
  unavailable: boolean;
  error: string;
  shown: Record<string, string>;
  reveal: (scope: string) => Promise<void>;
  hide: (scope: string) => void;
  copy: (scope: string) => Promise<void>;
  askRegenerate: (scope: string) => void;
  /** The regenerate confirmation, to render once next to the rows. */
  dialog: ReactNode;
}

/** The API keys and what can be done to them, shared by the panes that list them. */
export function useKeys(push: Push): KeysState {
  const [keys, setKeys] = useState<KeyInfo[] | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [error, setError] = useState("");
  const [shown, setShown] = useState<Record<string, string>>({});
  const [regenerating, setRegenerating] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      setKeys(normalize(await api("/api/v1/apikeys")));
      setError("");
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setUnavailable(true);
      else setError(errorText(e));
    }
  }, []);
  useEffect(() => {
    void load();
  }, [load]);

  const hide = (scope: string) =>
    setShown((s) => {
      const rest = { ...s };
      delete rest[scope];
      return rest;
    });

  async function revealed(scope: string): Promise<string | null> {
    try {
      const d = (await api(keyPath(scope, "reveal"))) as Record<
        string,
        unknown
      >;
      return String(d.key ?? d.value ?? "");
    } catch (e) {
      push({
        tone: "bad",
        title: `Could not show the ${scope} key`,
        body: errorText(e),
      });
      return null;
    }
  }

  async function reveal(scope: string) {
    const key = await revealed(scope);
    if (key !== null) setShown((s) => ({ ...s, [scope]: key }));
  }

  async function copy(scope: string) {
    const key = shown[scope] ?? (await revealed(scope));
    if (key === null) return;
    try {
      await navigator.clipboard.writeText(key);
      push({ tone: "good", title: "Key copied" });
    } catch {
      push({
        tone: "warn",
        title: "Could not copy",
        body: "Show the key and copy it by hand.",
      });
    }
  }

  async function regenerate() {
    const scope = regenerating;
    if (!scope) return;
    setBusy(true);
    try {
      await api(keyPath(scope, "regenerate"), { method: "POST" });
      hide(scope);
      push({
        tone: "good",
        title: `The ${KEY_SCOPES[scope]?.label ?? scope} was regenerated`,
        body: "Update every tool that used the old one.",
      });
      await load();
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not regenerate the key",
        body: errorText(e),
      });
    } finally {
      setRegenerating(null);
      setBusy(false);
    }
  }

  const dialog = regenerating ? (
    <Modal
      title={`Regenerate the ${KEY_SCOPES[regenerating]?.label ?? regenerating}?`}
      onClose={() => setRegenerating(null)}
      actions={
        <>
          <Button variant="ghost" onClick={() => setRegenerating(null)}>
            Cancel
          </Button>
          <Button
            variant="danger"
            icon="refresh-cw"
            disabled={busy}
            onClick={() => void regenerate()}
          >
            Regenerate key
          </Button>
        </>
      }
    >
      The current key stops working at once. Your media managers and any other
      tool using it must be given the new key.
    </Modal>
  ) : null;

  return {
    keys,
    unavailable,
    error,
    shown,
    reveal,
    hide,
    copy,
    askRegenerate: setRegenerating,
    dialog,
  };
}

/** One key as a settings row: masked field, reveal, copy and regenerate. */
export function KeyRow({ k, state }: { k: KeyInfo; state: KeysState }) {
  const info = KEY_SCOPES[k.scope];
  const open = state.shown[k.scope];
  const label = info?.label ?? `${k.scope} key`;
  return (
    <SettingsRow label={label} description={info?.what}>
      <span className="gz-set-keyrow">
        <div>
          <Input
            size="sm"
            mono
            readOnly
            type={open === undefined ? "password" : "text"}
            value={open ?? k.masked}
            aria-label={info?.aria ?? label}
            data-testid={`key-${k.scope}`}
          />
        </div>
        {open === undefined ? (
          <IconButton
            icon="eye"
            label={`Reveal ${info?.aria ?? label}`}
            onClick={() => void state.reveal(k.scope)}
          />
        ) : (
          <IconButton
            icon="eye-off"
            label={`Hide ${info?.aria ?? label}`}
            onClick={() => state.hide(k.scope)}
          />
        )}
        <IconButton
          icon="copy"
          label={`Copy ${info?.aria ?? label}`}
          onClick={() => void state.copy(k.scope)}
        />
        <IconButton
          icon="refresh-cw"
          label={`Regenerate ${info?.aria ?? label}`}
          onClick={() => state.askRegenerate(k.scope)}
        />
      </span>
    </SettingsRow>
  );
}
