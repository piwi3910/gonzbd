import { t } from "../i18n/index.ts";
import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import {
  Button,
  IconButton,
  Input,
  Modal,
  Select,
  Switch,
} from "../ds/index.ts";
import { LoadState, type Push } from "./common.tsx";
import { V2Box as Box } from "./V2Box.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  ago,
  SCOPES,
  scopeCan,
  type ClientKey,
  type ClientScope,
  type UserRow,
} from "./users.ts";
import { copyText } from "../clipboard";

/** The scopes a key a user owns can have: the ones that act on jobs. */
const OWNED_SCOPES: ClientScope[] = [
  "add_only",
  "read_only",
  "own_jobs_only",
  "mcp",
  "stream",
  "widget",
];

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
      await copyText(shown.key);
      push({ tone: "good", title: t("settings.clientKeysBox.copied") });
    } catch {
      push({
        tone: "warn",
        title: t("settings.clientKeysBox.couldNotCopy"),
        body: t("settings.clientKeysBox.copyByHand"),
      });
    }
  }
  return (
    <Modal
      title={
        shown.rotated
          ? t("settings.clientKeysBox.newKeyFor", { name: shown.name })
          : t("settings.clientKeysBox.keyFor", { name: shown.name })
      }
      description={t("settings.clientKeysBox.shownOnce")}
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
            {t("settings.clientKeysBox.copyKey")}
          </Button>
          <Button size="sm" onClick={onClose}>
            {t("common.done")}
          </Button>
        </>
      }
    >
      <Input
        label={t("settings.clientKeysBox.apiKey")}
        mono
        readOnly
        value={shown.key}
        onFocus={(e) => e.target.select()}
        hint={
          shown.rotated
            ? t("settings.clientKeysBox.rotatedHint")
            : t("settings.clientKeysBox.newHint")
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
  // A key can belong to a user of the user role (GONZBD-ADR-20): its jobs are that user's.
  const [owner, setOwner] = useState("");
  const [users, setUsers] = useState<UserRow[]>([]);
  useEffect(() => {
    let off = false;
    api<{ users: UserRow[] }>("/api/v1/users").then(
      (r) => {
        if (!off) setUsers((r.users ?? []).filter((u) => u.role === "user"));
      },
      () => undefined,
    );
    return () => {
      off = true;
    };
  }, []);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const scopes = owner
    ? SCOPES.filter((s) => OWNED_SCOPES.includes(s.value))
    : SCOPES;

  async function save() {
    if (!name.trim()) return setError(t("settings.clientKeysBox.nameRequired"));
    setBusy(true);
    setError("");
    try {
      onDone(
        await api<ClientKey & { key: string }>("/api/v1/apikeys", {
          method: "POST",
          body: {
            name: name.trim(),
            scope: scopes.some((s) => s.value === scope) ? scope : "add_only",
            ownerId: owner ? Number(owner) : undefined,
          },
        }),
      );
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={t("settings.clientKeysBox.new.title")}
      description={t("settings.clientKeysBox.new.description")}
      onClose={onClose}
      width={460}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            {t("settings.clientKeysBox.create")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label={t("settings.clientKeysBox.app")}
          placeholder={t("settings.clientKeysBox.app.placeholder")}
          autoComplete="off"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        {users.length > 0 && (
          <Select
            label={t("settings.clientKeysBox.owner")}
            options={[
              { value: "", label: t("settings.clientKeysBox.owner.none") },
              ...users.map((u) => ({ value: String(u.id), label: u.username })),
            ]}
            value={owner}
            hint={
              owner
                ? t("settings.clientKeysBox.owner.hint")
                : t("settings.clientKeysBox.owner.noneHint")
            }
            onChange={(e) => setOwner(e.target.value)}
          />
        )}
        <Select
          label={t("settings.clientKeysBox.can")}
          options={scopes.map((s) => ({ value: s.value, label: s.label }))}
          value={scopes.some((s) => s.value === scope) ? scope : "add_only"}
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
        title: enabled
          ? t("settings.clientKeysBox.couldNotEnable", { name: k.name })
          : t("settings.clientKeysBox.couldNotDisable", { name: k.name }),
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
      push({
        tone: "good",
        title: t("settings.clientKeysBox.revokedToast", {
          name: revoking.name,
        }),
      });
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
        title={t("settings.clientKeysBox.title")}
        sub={t("settings.clientKeysBox.sub")}
        actions={
          <Button size="sm" icon="plus" onClick={() => setAdding(true)}>
            {t("settings.clientKeysBox.newKey")}
          </Button>
        }
      >
        {list.loading || list.error ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={list.loading}
              error={list.error}
              onRetry={list.reload}
              what={t("settings.clientKeysBox.what")}
            />
          </div>
        ) : clients.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            {t("settings.clientKeysBox.empty")}
          </p>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label={t("settings.clientKeysBox.title")}
          >
            <table
              className="az-table gz-t gz-set-table gz-set-table--fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.clientKeysBox.title")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "20%" }}>
                    {t("settings.clientKeysBox.col.app")}
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    {t("settings.clientKeysBox.col.key")}
                  </th>
                  <th scope="col" style={{ width: "26%" }}>
                    {t("settings.clientKeysBox.col.can")}
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    {t("settings.clientKeysBox.col.lastUsed")}
                  </th>
                  <th scope="col" style={{ width: "6%" }}>
                    {t("settings.clientKeysBox.col.on")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "12%" }}>
                    <span className="sr-only">
                      {t("settings.clientKeysBox.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {clients.map((k) => (
                  <tr key={k.id} className="az-table__row--click">
                    <td>
                      <span className="az-table__primary">{k.name}</span>
                      {k.owner && (
                        <small>
                          {t("settings.clientKeysBox.ownedBy", {
                            name: k.owner,
                          })}
                        </small>
                      )}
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
                          : t("settings.clientKeysBox.neverUsed")}
                      </span>
                    </td>
                    <td>
                      <Switch
                        aria-label={t("settings.clientKeysBox.enable", {
                          name: k.name,
                        })}
                        checked={k.enabled}
                        onChange={(e) => void toggle(k, e.target.checked)}
                      />
                    </td>
                    <td className="gz-right">
                      <span className="gz-set-btnrow">
                        <IconButton
                          icon="refresh-cw"
                          label={t("settings.clientKeysBox.rotate", {
                            name: k.name,
                          })}
                          onClick={() => {
                            setError("");
                            setRotating(k);
                          }}
                        />
                        <IconButton
                          icon="trash-2"
                          label={t("settings.clientKeysBox.revoke", {
                            name: k.name,
                          })}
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
          title={t("settings.clientKeysBox.rotateTitle", {
            name: rotating.name,
          })}
          onClose={() => setRotating(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setRotating(null)}>
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                icon="refresh-cw"
                disabled={busy}
                onClick={() => void rotate()}
              >
                {t("settings.clientKeysBox.rotateButton")}
              </Button>
            </>
          }
        >
          {t("settings.clientKeysBox.rotateBody", { name: rotating.name })}
          {error && (
            <p className="gz-set-err" role="alert">
              {error}
            </p>
          )}
        </Modal>
      )}
      {revoking && (
        <Modal
          title={t("settings.clientKeysBox.revokeTitle", {
            name: revoking.name,
          })}
          onClose={() => setRevoking(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setRevoking(null)}>
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                disabled={busy}
                onClick={() => void revoke()}
              >
                {t("settings.clientKeysBox.revokeButton")}
              </Button>
            </>
          }
        >
          {t("settings.clientKeysBox.revokeBody", { name: revoking.name })}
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
