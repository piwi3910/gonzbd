import { t } from "../i18n/index.ts";
import { useState } from "react";
import { api } from "../api/client.ts";
import {
  Avatar,
  Badge,
  Button,
  Checkbox,
  DropdownMenu,
  IconButton,
  Input,
  Modal,
  Select,
} from "../ds/index.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { AllowedCategories } from "./AllowedCategories.tsx";
import { ShownLink, TokenAction } from "./KioskDialogs.tsx";
import {
  ago,
  signInLabel,
  type KioskToken,
  type Role,
  type UserRow,
} from "./users.ts";

const signIns = () => [
  { value: "password", label: t("settings.usersBox.signIn.password") },
  { value: "token", label: t("settings.usersBox.signIn.token") },
];

const roles = () => [
  { value: "admin", label: t("settings.usersBox.role.admin") },
  { value: "user", label: t("settings.usersBox.role.user") },
  { value: "viewer", label: t("settings.usersBox.role.viewer") },
];

function Invite({
  onClose,
  onDone,
}: {
  onClose: () => void;
  onDone: (name: string, kiosk?: KioskToken) => void;
}) {
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [signIn, setSignIn] = useState("password");
  const tokenOnly = signIn === "token";
  const [role, setRole] = useState<Role>("viewer");
  const [categories, setCategories] = useState<string[]>(["*"]);
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function save() {
    if (!username.trim()) return setError(t("settings.usersBox.enterUsername"));
    if (!tokenOnly && password.length < 8)
      return setError(t("settings.usersBox.passwordTooShort"));
    setBusy(true);
    setError("");
    try {
      if (tokenOnly) {
        const made = await api<KioskToken>("/api/v1/users", {
          method: "POST",
          body: {
            username: username.trim(),
            email: email.trim() || undefined,
            role: "viewer",
            signIn: "token",
          },
        });
        return onDone(username.trim(), made);
      }
      await api("/api/v1/users", {
        method: "POST",
        body: {
          username: username.trim(),
          email: email.trim() || undefined,
          role,
          password,
          allowedCategories: role === "user" ? categories : undefined,
        },
      });
      onDone(username.trim());
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={t("settings.usersBox.invite.title")}
      description={
        tokenOnly
          ? t("settings.usersBox.invite.descriptionToken")
          : t("settings.usersBox.invite.descriptionPassword")
      }
      onClose={onClose}
      width={460}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            {tokenOnly
              ? t("settings.usersBox.invite.createKiosk")
              : t("settings.usersBox.invite.createUser")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label={t("settings.usersBox.username")}
          autoComplete="off"
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />
        <Input
          label={t("settings.usersBox.email")}
          type="email"
          autoComplete="off"
          hint={t("settings.usersBox.email.optional")}
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <Select
          label={t("settings.usersBox.signInField")}
          options={signIns()}
          value={signIn}
          onChange={(e) => setSignIn(e.target.value)}
        />
        <Select
          label={t("settings.usersBox.role")}
          options={roles()}
          value={tokenOnly ? "viewer" : role}
          disabled={tokenOnly}
          hint={tokenOnly ? t("settings.usersBox.role.tokenHint") : undefined}
          onChange={(e) => setRole(e.target.value as Role)}
        />
        {!tokenOnly && role === "user" && (
          <AllowedCategories value={categories} onChange={setCategories} />
        )}
        {!tokenOnly && (
          <Input
            label={t("settings.usersBox.initialPassword")}
            type="password"
            autoComplete="new-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        )}
        {error && (
          <p className="gz-set-err" role="alert">
            {error}
          </p>
        )}
      </div>
    </Modal>
  );
}

function Edit({
  user,
  onClose,
  onDone,
}: {
  user: UserRow;
  onClose: () => void;
  onDone: (msg: string) => void;
}) {
  const [role, setRole] = useState<Role>(user.role);
  const [categories, setCategories] = useState<string[]>(
    user.allowedCategories ?? ["*"],
  );
  const [email, setEmail] = useState(user.email);
  const [password, setPassword] = useState("");
  const [resetTotp, setResetTotp] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function save() {
    const body: Record<string, unknown> = {};
    if (role !== user.role) body.role = role;
    if (
      role === "user" &&
      categories.join("\n") !== (user.allowedCategories ?? ["*"]).join("\n")
    )
      body.allowedCategories = categories;
    if (email.trim() !== user.email) body.email = email.trim();
    if (password && !user.tokenOnly) {
      if (password.length < 8)
        return setError(t("settings.usersBox.passwordTooShort"));
      body.password = password;
    }
    if (resetTotp) body.resetTotp = true;
    if (Object.keys(body).length === 0) return onClose();
    setBusy(true);
    setError("");
    try {
      await api(`/api/v1/users/${user.id}`, { method: "PATCH", body });
      onDone(t("settings.usersBox.updated", { name: user.username }));
    } catch (e) {
      // The server refuses to demote the last admin; its message says so.
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={t("settings.usersBox.edit.title", { name: user.username })}
      onClose={onClose}
      width={460}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            {t("common.save")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Select
          label={t("settings.usersBox.role")}
          options={roles()}
          value={role}
          disabled={user.tokenOnly}
          hint={
            user.tokenOnly ? t("settings.usersBox.role.tokenHint") : undefined
          }
          onChange={(e) => setRole(e.target.value as Role)}
        />
        {role === "user" && (
          <AllowedCategories value={categories} onChange={setCategories} />
        )}
        <Input
          label={t("settings.usersBox.email")}
          type="email"
          autoComplete="off"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        {!user.tokenOnly && (
          <Input
            label={t("settings.usersBox.resetPassword")}
            type="password"
            autoComplete="new-password"
            hint={t("settings.usersBox.resetPassword.hint")}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        )}
        {user.totp && (
          <Checkbox
            label={t("settings.usersBox.resetTotp")}
            hint={t("settings.usersBox.resetTotp.hint")}
            checked={resetTotp}
            onChange={(e) => setResetTotp(e.target.checked)}
          />
        )}
        {error && (
          <p className="gz-set-err" role="alert">
            {error}
          </p>
        )}
      </div>
    </Modal>
  );
}

/** The Users card: who can sign in, with invite, edit and delete. */
export function UsersBox({ push, me }: { push: Push; me?: number }) {
  const list = useLoad<{ users: UserRow[] }>("/api/v1/users");
  const [inviting, setInviting] = useState(false);
  const [editing, setEditing] = useState<UserRow | null>(null);
  const [deleting, setDeleting] = useState<UserRow | null>(null);
  const [tokenAction, setTokenAction] = useState<{
    kind: "rotate" | "revoke";
    user: UserRow;
  } | null>(null);
  const [shown, setShown] = useState<{
    link: KioskToken;
    rotated: boolean;
  } | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const users = list.data?.users ?? [];

  async function remove() {
    if (!deleting) return;
    setBusy(true);
    setError("");
    try {
      await api(`/api/v1/users/${deleting.id}`, { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.usersBox.deleted", { name: deleting.username }),
      });
      setDeleting(null);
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
        title={t("settings.usersBox.title")}
        sub={t("settings.usersBox.sub")}
        actions={
          <Button
            variant="secondary"
            size="sm"
            icon="plus"
            onClick={() => setInviting(true)}
          >
            {t("settings.usersBox.inviteButton")}
          </Button>
        }
      >
        {list.loading || list.error ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={list.loading}
              error={list.error}
              onRetry={list.reload}
              what={t("settings.usersBox.what")}
            />
          </div>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label={t("settings.usersBox.title")}
          >
            <table
              className="az-table gz-t gz-set-table gz-set-table--fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.usersBox.title")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "34%" }}>
                    {t("settings.usersBox.col.user")}
                  </th>
                  <th scope="col" style={{ width: "12%" }}>
                    {t("settings.usersBox.col.role")}
                  </th>
                  <th scope="col" style={{ width: "24%" }}>
                    {t("settings.usersBox.col.signIn")}
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    {t("settings.usersBox.col.lastActive")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "14%" }}>
                    <span className="sr-only">
                      {t("settings.usersBox.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {users.map((u) => (
                  <tr key={u.id} className="az-table__row--click">
                    <td>
                      <span className="gz-set-who">
                        <Avatar name={u.username} size={28} />
                        <span>
                          <span className="az-table__primary">
                            {u.username}
                          </span>
                          <small>{u.email || "—"}</small>
                        </span>
                      </span>
                    </td>
                    <td>
                      <Badge tone={u.role === "admin" ? "pillar" : "outline"}>
                        {u.role === "admin"
                          ? t("settings.usersBox.badge.admin")
                          : u.role === "user"
                            ? t("settings.usersBox.badge.user")
                            : t("settings.usersBox.badge.viewer")}
                      </Badge>
                      {u.role === "user" && (
                        <small>
                          {t("settings.usersBox.categoriesCount", {
                            count: u.allowedCategories?.length ?? 0,
                          })}
                        </small>
                      )}
                    </td>
                    <td>
                      <span style={{ fontSize: 12 }}>
                        {signInLabel(u)}
                        {u.tokenOnly && !u.hasToken && (
                          <small>{t("settings.usersBox.revoked")}</small>
                        )}
                      </span>
                    </td>
                    <td>
                      <span className="gz-mono" style={{ fontSize: 12 }}>
                        {u.id === me
                          ? t("settings.usersBox.now")
                          : ago(u.lastSeenAt ?? u.lastSignInAt)}
                      </span>
                    </td>
                    <td className="gz-right">
                      <span className="gz-set-btnrow">
                        <IconButton
                          icon="sliders-horizontal"
                          label={t("settings.usersBox.editAria", {
                            name: u.username,
                          })}
                          onClick={() => setEditing(u)}
                        />
                        <DropdownMenu
                          align="end"
                          trigger={
                            <IconButton
                              icon="ellipsis"
                              label={t("settings.usersBox.moreAria", {
                                name: u.username,
                              })}
                            />
                          }
                          items={[
                            ...(u.tokenOnly
                              ? [
                                  {
                                    label: t("settings.usersBox.rotateToken"),
                                    icon: "refresh-cw" as const,
                                    onSelect: () =>
                                      setTokenAction({
                                        kind: "rotate",
                                        user: u,
                                      }),
                                  },
                                  ...(u.hasToken
                                    ? [
                                        {
                                          label: t(
                                            "settings.usersBox.revokeToken",
                                          ),
                                          icon: "ban" as const,
                                          danger: true,
                                          onSelect: () =>
                                            setTokenAction({
                                              kind: "revoke",
                                              user: u,
                                            }),
                                        },
                                      ]
                                    : []),
                                ]
                              : []),
                            {
                              label: t("settings.usersBox.deleteUser"),
                              icon: "trash-2",
                              danger: true,
                              onSelect: () => {
                                setError("");
                                setDeleting(u);
                              },
                            },
                          ]}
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

      {inviting && (
        <Invite
          onClose={() => setInviting(false)}
          onDone={(name, kiosk) => {
            setInviting(false);
            if (kiosk) setShown({ link: kiosk, rotated: false });
            else
              push({
                tone: "good",
                title: t("settings.usersBox.invited", { name }),
              });
            list.reload();
          }}
        />
      )}
      {tokenAction && (
        <TokenAction
          kind={tokenAction.kind}
          user={tokenAction.user}
          push={push}
          onClose={() => setTokenAction(null)}
          onRotated={(made) => {
            setTokenAction(null);
            setShown({ link: made, rotated: true });
            list.reload();
          }}
          onRevoked={() => {
            setTokenAction(null);
            list.reload();
          }}
        />
      )}
      {shown && (
        <ShownLink
          shown={shown.link}
          rotated={shown.rotated}
          push={push}
          onClose={() => setShown(null)}
        />
      )}
      {editing && (
        <Edit
          user={editing}
          onClose={() => setEditing(null)}
          onDone={(msg) => {
            setEditing(null);
            push({ tone: "good", title: msg });
            list.reload();
          }}
        />
      )}
      {deleting && (
        <Modal
          title={t("settings.usersBox.delete.title", {
            name: deleting.username,
          })}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                disabled={busy}
                onClick={() => void remove()}
              >
                {t("settings.usersBox.deleteUser")}
              </Button>
            </>
          }
        >
          {t("settings.usersBox.delete.body")}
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
