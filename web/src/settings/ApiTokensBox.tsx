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
import { Box, LoadState, type Push } from "./common.tsx";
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
  async function copy(text: string, what: string) {
    try {
      await navigator.clipboard.writeText(text);
      push({ tone: "good", title: `${what} copied` });
    } catch {
      push({
        tone: "warn",
        title: "Could not copy",
        body: `Select the ${what.toLowerCase()} and copy it by hand.`,
      });
    }
  }
  return (
    <Modal
      title={`Token ${shown.name}`}
      description="Copy it now. It is shown only once; gonzbd keeps just a hash and cannot show it again."
      onClose={onClose}
      width={560}
      actions={
        <>
          <Button
            variant="secondary"
            size="sm"
            icon="copy"
            onClick={() => void copy(shown.token, "Token")}
          >
            Copy token
          </Button>
          <Button size="sm" onClick={onClose}>
            Done
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label="API token"
          mono
          readOnly
          value={shown.token}
          onFocus={(e) => e.target.select()}
          hint="Send it as Authorization: Bearer, never in the address."
        />
        <Input
          label="Try it"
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
  onClose,
  onDone,
}: {
  viewer: boolean;
  onClose: () => void;
  onDone: (t: ApiToken & { token: string }) => void;
}) {
  const [name, setName] = useState("");
  const [scope, setScope] = useState<TokenScope>("read");
  const [expires, setExpires] = useState("never");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const scopes = viewer
    ? TOKEN_SCOPES.filter((s) => s.value === "read")
    : TOKEN_SCOPES;

  async function save() {
    if (!name.trim()) return setError("Name what will use this token");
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
      title="New token"
      description="A token acts as you and never does more than your role allows."
      onClose={onClose}
      width={460}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            Create token
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label="Name"
          placeholder="Script or tool"
          autoComplete="off"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label="Can"
          options={scopes.map((s) => ({ value: s.value, label: s.label }))}
          value={scope}
          hint={
            viewer ? "A viewer can make read tokens only." : tokenCan(scope)
          }
          onChange={(e) => setScope(e.target.value as TokenScope)}
        />
        <Select
          label="Expires"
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
}: {
  push: Push;
  viewer: boolean;
  admin: boolean;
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
      push({ tone: "good", title: `The token ${revoking.name} was revoked` });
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
        title="Personal API tokens"
        sub="For scripts and tools that call the native API as you. Each token has a scope and can be revoked on its own."
        actions={
          <>
            {admin && (
              <Switch
                label="Everyone's tokens"
                checked={everyone}
                onChange={(e) => setEveryone(e.target.checked)}
              />
            )}
            <Button size="sm" icon="plus" onClick={() => setAdding(true)}>
              New token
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
              what="the API tokens"
            />
          </div>
        ) : tokens.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            {everyone
              ? "Nobody has made a token yet."
              : "You have no tokens yet."}{" "}
            New token makes the first one.
          </p>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label="Personal API tokens"
          >
            <table
              className="az-table gz-t gz-set-table gz-set-table--fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Personal API tokens</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: everyone ? "17%" : "22%" }}>
                    Name
                  </th>
                  {everyone && (
                    <th scope="col" style={{ width: "12%" }}>
                      User
                    </th>
                  )}
                  <th scope="col" style={{ width: "15%" }}>
                    Token
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    Can
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    Last used
                  </th>
                  <th scope="col" style={{ width: "14%" }}>
                    Expires
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "8%" }}>
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {tokens.map((t) => (
                  <tr key={t.id} className="az-table__row--click">
                    <td>
                      <span className="az-table__primary">{t.name}</span>
                    </td>
                    {everyone && (
                      <td>
                        <span style={{ fontSize: 12 }}>{t.username}</span>
                      </td>
                    )}
                    <td>
                      <span className="gz-mono" style={{ fontSize: 12 }}>
                        {t.prefix}…
                      </span>
                    </td>
                    <td>
                      <span style={{ fontSize: 12 }}>{tokenCan(t.scope)}</span>
                      {t.effective !== t.scope && (
                        <>
                          {" "}
                          <Badge tone="warn">limited to {t.effective}</Badge>
                        </>
                      )}
                    </td>
                    <td>
                      <span style={{ fontSize: 12, color: "var(--az-muted)" }}>
                        {t.lastUsedAt
                          ? [ago(t.lastUsedAt), t.lastIp]
                              .filter(Boolean)
                              .join(" · ")
                          : "never used"}
                      </span>
                    </td>
                    <td>
                      {t.expired ? (
                        <Badge tone="bad">expired</Badge>
                      ) : (
                        <span style={{ fontSize: 12 }}>
                          {expiryLabel(t.expiresAt)}
                        </span>
                      )}
                    </td>
                    <td className="gz-right">
                      <span className="gz-set-btnrow">
                        <IconButton
                          icon="trash-2"
                          label={`Revoke ${t.name}`}
                          onClick={() => {
                            setError("");
                            setRevoking(t);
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
        <NewToken
          viewer={viewer}
          onClose={() => setAdding(false)}
          onDone={(t) => {
            setAdding(false);
            setShown({ name: t.name, token: t.token });
            list.reload();
          }}
        />
      )}
      {shown && (
        <ShownToken shown={shown} push={push} onClose={() => setShown(null)} />
      )}
      {revoking && (
        <Modal
          title={`Revoke ${revoking.name}?`}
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
                Revoke token
              </Button>
            </>
          }
        >
          The token stops working at once, and so does any event stream it has
          open. It cannot be brought back; make a new token if something still
          needs access.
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
