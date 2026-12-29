import { t } from "../i18n/index.ts";
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { api, ApiError } from "../api/client.ts";
import { Button, IconButton, Input, Modal, SettingsRow } from "../ds/index.ts";
import { errorText, listFrom } from "./helpers.ts";
import type { Push } from "./common.tsx";
import { copyText } from "../clipboard";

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
    get label() {
      return t("settings.keys.main.label");
    },
    get what() {
      return t("settings.keys.main.what");
    },
    get aria() {
      return t("settings.keys.main.aria");
    },
  },
  nzb: {
    get label() {
      return t("settings.keys.nzb.label");
    },
    get what() {
      return t("settings.keys.nzb.what");
    },
    get aria() {
      return t("settings.keys.nzb.aria");
    },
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
        title: t("settings.keys.showFailed", { scope }),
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
      await copyText(key);
      push({ tone: "good", title: t("settings.keys.copied") });
    } catch {
      push({
        tone: "warn",
        title: t("settings.keys.copyFailed"),
        body: t("settings.keys.copyFailed.body"),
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
        title: t("settings.keys.regenerated", {
          label: KEY_SCOPES[scope]?.label ?? scope,
        }),
        body: t("settings.keys.regenerated.body"),
      });
      await load();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.keys.regenerateFailed"),
        body: errorText(e),
      });
    } finally {
      setRegenerating(null);
      setBusy(false);
    }
  }

  const dialog = regenerating ? (
    <Modal
      title={t("settings.keys.regenerate.title", {
        label: KEY_SCOPES[regenerating]?.label ?? regenerating,
      })}
      onClose={() => setRegenerating(null)}
      actions={
        <>
          <Button variant="ghost" onClick={() => setRegenerating(null)}>
            {t("common.cancel")}
          </Button>
          <Button
            variant="danger"
            icon="refresh-cw"
            disabled={busy}
            onClick={() => void regenerate()}
          >
            {t("settings.keys.regenerate.button")}
          </Button>
        </>
      }
    >
      {t("settings.keys.regenerate.body")}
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
  const label =
    info?.label ?? t("settings.keys.unknownLabel", { scope: k.scope });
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
            label={t("settings.keys.reveal", { name: info?.aria ?? label })}
            onClick={() => void state.reveal(k.scope)}
          />
        ) : (
          <IconButton
            icon="eye-off"
            label={t("settings.keys.hide", { name: info?.aria ?? label })}
            onClick={() => state.hide(k.scope)}
          />
        )}
        <IconButton
          icon="copy"
          label={t("settings.keys.copy", { name: info?.aria ?? label })}
          onClick={() => void state.copy(k.scope)}
        />
        <IconButton
          icon="refresh-cw"
          label={t("settings.keys.regenerate", {
            name: info?.aria ?? label,
          })}
          onClick={() => state.askRegenerate(k.scope)}
        />
      </span>
    </SettingsRow>
  );
}
