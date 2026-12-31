import { t } from "../i18n/index.ts";
import { DataTable } from "../v2/index.ts";
import { useEffect, useState } from "react";
import { api, type SessionState } from "../api/client.ts";
import {
  Badge,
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
import { ago } from "./users.ts";
import {
  EXPIRIES,
  expiryAt,
  expiryLabel,
  TOKEN_SCOPES,
  tokenCan,
  type ApiToken,
  type TokenScope,
} from "./tokens.ts";
import { copyText } from "../clipboard";

interface Shown {
  name: string;
  token: string;
}

const curlExample = (token: string) =>
  `curl -H "Authorization: Bearer ${token}" ${window.location.origin}/api/v1/queue`;

/** The token, once. Only a hash is stored, so closing this dialog loses it for good. */
function ShownToken({
  shown,
  push,
  onClose,
}: {
  shown: Shown;
  push: Push;
  onClose: () => void;
}) {
  async function copy(text: string, what: string, lower: string) {
    try {
      await copyText(text);
      push({
        tone: "good",
        title: t("settings.apiTokensBox.copied", { what }),
      });
    } catch {
      push({
        tone: "warn",
        title: t("settings.apiTokensBox.couldNotCopy"),
        body: t("settings.apiTokensBox.copyByHand", { what: lower }),
      });
    }
  }
  return (
    <Modal
      title={t("settings.apiTokensBox.tokenTitle", { name: shown.name })}
      description={t("settings.apiTokensBox.shownOnce")}
      onClose={onClose}
      width={560}
      actions={
        <>
          <Button
            variant="secondary"
            size="sm"
            icon="copy"
            onClick={() =>
              void copy(
                shown.token,
                t("settings.apiTokensBox.whatToken"),
                t("settings.apiTokensBox.whatTokenLower"),
              )
            }
          >
            {t("settings.apiTokensBox.copyToken")}
          </Button>
          <Button size="sm" onClick={onClose}>
            {t("common.done")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label={t("settings.apiTokensBox.apiToken")}
          mono
          readOnly
          value={shown.token}
          onFocus={(e) => e.target.select()}
          hint={t("settings.apiTokensBox.bearerHint")}
        />
        <Input
          label={t("settings.apiTokensBox.tryIt")}
          mono
          readOnly
          value={curlExample(shown.token)}
          onFocus={(e) => e.target.select()}
        />
      </div>
    </Modal>
  );
}

function NewToken({
  viewer,
  user,
  onClose,
  onDone,
}: {
  viewer: boolean;
  /** The user role makes tokens up to write: never admin (GONZBD-ADR-20). */
  user: boolean;
  onClose: () => void;
  onDone: (created: ApiToken & { token: string }) => void;
}) {
  const [name, setName] = useState("");
  const [scope, setScope] = useState<TokenScope>("read");
  const [expires, setExpires] = useState("never");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const scopes = viewer
    ? TOKEN_SCOPES.filter((s) => s.value === "read")
    : user
      ? TOKEN_SCOPES.filter((s) => s.value !== "admin")
      : TOKEN_SCOPES;

  async function save() {
    if (!name.trim()) return setError(t("settings.apiTokensBox.nameRequired"));
    setBusy(true);
    setError("");
    try {
      onDone(
        await api<ApiToken & { token: string }>("/api/v1/me/tokens", {
          method: "POST",
          body: {
            name: name.trim(),
            scope,
            expiresAt: expiryAt(expires) ?? undefined,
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
      title={t("settings.apiTokensBox.new.title")}
      description={t("settings.apiTokensBox.new.description")}
      onClose={onClose}
      width={460}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            {t("settings.apiTokensBox.create")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label={t("settings.apiTokensBox.name")}
          placeholder={t("settings.apiTokensBox.name.placeholder")}
          autoComplete="off"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label={t("settings.apiTokensBox.can")}
          options={scopes.map((s) => ({ value: s.value, label: s.label }))}
          value={scope}
          hint={
            viewer ? t("settings.apiTokensBox.viewerHint") : tokenCan(scope)
          }
          onChange={(e) => setScope(e.target.value as TokenScope)}
        />
        <Select
          label={t("settings.apiTokensBox.expires")}
          options={EXPIRIES.map((x) => ({ value: x.value, label: x.label }))}
          value={expires}
          onChange={(e) => setExpires(e.target.value)}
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
 * The tokens section of the API access pane. A kiosk account has no tokens to
 * make (the server refuses them), so it sees nothing.
 */
export function ApiTokensSection({ push }: { push: Push }) {
  const [me, setMe] = useState<SessionState | null>(null);
  useEffect(() => {
    let off = false;
    api<SessionState>("/api/v1/auth/session").then(
      (s) => {
        if (!off) setMe(s);
      },
      () => undefined,
    );
    return () => {
      off = true;
    };
  }, []);
  if (!me || me.tokenOnly) return null;
  return (
    <ApiTokensBox
      push={push}
      viewer={me.role === "viewer"}
      admin={me.role === "admin"}
      user={me.role === "user"}
    />
  );
}

/**
 * Personal API tokens (GONZBD-214): what scripts and other tools use to call
 * the native API as the signed-in user. Only a hash of each token is stored, so
 * a token can be copied only when it is made.
 */
export function ApiTokensBox({
  push,
  viewer,
  admin,
  user = false,
}: {
  push: Push;
  viewer: boolean;
  admin: boolean;
  user?: boolean;
}) {
  const [everyone, setEveryone] = useState(false);
  const list = useLoad<{ tokens: ApiToken[] }>(
    everyone ? "/api/v1/tokens" : "/api/v1/me/tokens",
  );
  const [adding, setAdding] = useState(false);
  const [shown, setShown] = useState<Shown | null>(null);
  const [revoking, setRevoking] = useState<ApiToken | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const tokens = list.data?.tokens ?? [];

  async function revoke() {
    if (!revoking) return;
    setBusy(true);
    setError("");
    try {
      await api(
        `${everyone ? "/api/v1/tokens" : "/api/v1/me/tokens"}/${encodeURIComponent(revoking.id)}`,
        { method: "DELETE" },
      );
      push({
        tone: "good",
        title: t("settings.apiTokensBox.revokedToast", {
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
        title={t("settings.apiTokensBox.title")}
        sub={t("settings.apiTokensBox.sub")}
        actions={
          <>
            {admin && (
              <Switch
                label={t("settings.apiTokensBox.everyone")}
                checked={everyone}
                onChange={(e) => setEveryone(e.target.checked)}
              />
            )}
            <Button size="sm" icon="plus" onClick={() => setAdding(true)}>
              {t("settings.apiTokensBox.newToken")}
            </Button>
          </>
        }
      >
        {list.loading || list.error ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={list.loading}
              error={list.error}
              onRetry={list.reload}
              what={t("settings.apiTokensBox.what")}
            />
          </div>
        ) : tokens.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            {everyone
              ? t("settings.apiTokensBox.emptyEveryone")
              : t("settings.apiTokensBox.emptyMine")}
          </p>
        ) : (
          <DataTable
            label={t("settings.apiTokensBox.title")}
            rows={tokens}
            rowKey={(tk) => String(tk.id)}
            columns={[
              {
                id: "name",
                width: everyone ? "17%" : "22%",
                header: t("settings.apiTokensBox.col.name"),
                cell: (tk) => (
                  <span className="az-table__primary">{tk.name}</span>
                ),
              },
              ...(everyone
                ? [
                    {
                      id: "user",
                      width: "12%",
                      header: t("settings.apiTokensBox.col.user"),
                      cell: (tk: (typeof tokens)[number]) => tk.username,
                    },
                  ]
                : []),
              {
                id: "token",
                width: "15%",
                header: t("settings.apiTokensBox.col.token"),
                cell: (tk) => <span className="gz-mono">{tk.prefix}…</span>,
              },
              {
                id: "can",
                width: "20%",
                header: t("settings.apiTokensBox.col.can"),
                cell: (tk) => (
                  <>
                    {tokenCan(tk.scope)}
                    {tk.effective !== tk.scope && (
                      <>
                        {" "}
                        <Badge tone="warn">
                          {t("settings.apiTokensBox.limitedTo", {
                            scope: tk.effective,
                          })}
                        </Badge>
                      </>
                    )}
                  </>
                ),
              },
              {
                id: "last",
                width: "20%",
                header: t("settings.apiTokensBox.col.lastUsed"),
                hideBelow: "md",
                cell: (tk) => (
                  <span style={{ color: "var(--az-muted)" }}>
                    {tk.lastUsedAt
                      ? [ago(tk.lastUsedAt), tk.lastIp]
                          .filter(Boolean)
                          .join(" · ")
                      : t("settings.apiTokensBox.neverUsed")}
                  </span>
                ),
              },
              {
                id: "expires",
                width: "14%",
                header: t("settings.apiTokensBox.col.expires"),
                hideBelow: "sm",
                cell: (tk) =>
                  tk.expired ? (
                    <Badge tone="bad">
                      {t("settings.apiTokensBox.expired")}
                    </Badge>
                  ) : (
                    expiryLabel(tk.expiresAt)
                  ),
              },
              {
                id: "actions",
                width: "8%",
                align: "end",
                header: (
                  <span className="sr-only">
                    {t("settings.apiTokensBox.col.actions")}
                  </span>
                ),
                cell: (tk) => (
                  <span className="gz-set-btnrow">
                    <IconButton
                      icon="trash-2"
                      label={t("settings.apiTokensBox.revoke", {
                        name: tk.name,
                      })}
                      onClick={() => {
                        setError("");
                        setRevoking(tk);
                      }}
                    />
                  </span>
                ),
              },
            ]}
          />
        )}
      </Box>

      {adding && (
        <NewToken
          viewer={viewer}
          user={user}
          onClose={() => setAdding(false)}
          onDone={(created) => {
            setAdding(false);
            setShown({ name: created.name, token: created.token });
            list.reload();
          }}
        />
      )}
      {shown && (
        <ShownToken shown={shown} push={push} onClose={() => setShown(null)} />
      )}
      {revoking && (
        <Modal
          title={t("settings.apiTokensBox.revokeTitle", {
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
                {t("settings.apiTokensBox.revokeButton")}
              </Button>
            </>
          }
        >
          {t("settings.apiTokensBox.revokeBody")}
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
