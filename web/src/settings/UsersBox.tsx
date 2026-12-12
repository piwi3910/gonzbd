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
import { ago, signInLabel, type Role, type UserRow } from "./users.ts";

const ROLES = [
  { value: "admin", label: "Admin: changes everything" },
  { value: "viewer", label: "Viewer: sees, cannot change" },
];

function Invite({
  onClose,
  onDone,
}: {
  onClose: () => void;
  onDone: (name: string) => void;
}) {
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [role, setRole] = useState<Role>("viewer");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function save() {
    if (!username.trim()) return setError("Enter a username");
    if (password.length < 8)
      return setError("The password must be at least 8 characters");
    setBusy(true);
    setError("");
    try {
      await api("/api/v1/users", {
        method: "POST",
        body: {
          username: username.trim(),
          email: email.trim() || undefined,
          role,
          password,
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
      title="Invite user"
      description="They sign in with this password, then can add a passkey of their own."
      onClose={onClose}
      width={460}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            Create user
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label="Username"
          autoComplete="off"
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />
        <Input
          label="Email"
          type="email"
          autoComplete="off"
          hint="Optional"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <Select
          label="Role"
          options={ROLES}
          value={role}
          onChange={(e) => setRole(e.target.value as Role)}
        />
        <Input
          label="Initial password"
          type="password"
          autoComplete="new-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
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
  const [email, setEmail] = useState(user.email);
  const [password, setPassword] = useState("");
  const [resetTotp, setResetTotp] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function save() {
    const body: Record<string, unknown> = {};
    if (role !== user.role) body.role = role;
    if (email.trim() !== user.email) body.email = email.trim();
    if (password) {
      if (password.length < 8)
        return setError("The password must be at least 8 characters");
      body.password = password;
    }
    if (resetTotp) body.resetTotp = true;
    if (Object.keys(body).length === 0) return onClose();
    setBusy(true);
    setError("");
    try {
      await api(`/api/v1/users/${user.id}`, { method: "PATCH", body });
      onDone(`${user.username} was updated`);
    } catch (e) {
      // The server refuses to demote the last admin; its message says so.
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={`Edit ${user.username}`}
      onClose={onClose}
      width={460}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            Save
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Select
          label="Role"
          options={ROLES}
          value={role}
          onChange={(e) => setRole(e.target.value as Role)}
        />
        <Input
          label="Email"
          type="email"
          autoComplete="off"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <Input
          label="Reset password"
          type="password"
          autoComplete="new-password"
          hint="Leave empty to keep the current password. All of their sessions end."
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        {user.totp && (
          <Checkbox
            label="Reset two-factor"
            hint="Removes the authenticator and recovery codes; they can enrol again."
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
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const users = list.data?.users ?? [];

  async function remove() {
    if (!deleting) return;
    setBusy(true);
    setError("");
    try {
      await api(`/api/v1/users/${deleting.id}`, { method: "DELETE" });
      push({ tone: "good", title: `${deleting.username} was deleted` });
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
        title="Users"
        sub="Viewers see everything and change nothing: no pause, add or delete"
        actions={
          <Button
            variant="secondary"
            size="sm"
            icon="plus"
            onClick={() => setInviting(true)}
          >
            Invite user
          </Button>
        }
      >
        {list.loading || list.error ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={list.loading}
              error={list.error}
              onRetry={list.reload}
              what="the users"
            />
          </div>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label="Users"
          >
            <table
              className="az-table gz-t gz-set-table gz-set-table--fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Users</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "34%" }}>
                    User
                  </th>
                  <th scope="col" style={{ width: "12%" }}>
                    Role
                  </th>
                  <th scope="col" style={{ width: "24%" }}>
                    Sign-in
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    Last active
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "14%" }}>
                    <span className="sr-only">Actions</span>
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
                        {u.role === "admin" ? "Admin" : "Viewer"}
                      </Badge>
                    </td>
                    <td>
                      <span style={{ fontSize: 12 }}>{signInLabel(u)}</span>
                    </td>
                    <td>
                      <span className="gz-mono" style={{ fontSize: 12 }}>
                        {u.id === me ? "now" : ago(u.lastSeenAt)}
                      </span>
                    </td>
                    <td className="gz-right">
                      <span className="gz-set-btnrow">
                        <IconButton
                          icon="sliders-horizontal"
                          label={`Edit ${u.username}`}
                          onClick={() => setEditing(u)}
                        />
                        <DropdownMenu
                          align="end"
                          trigger={
                            <IconButton
                              icon="ellipsis"
                              label={`More for ${u.username}`}
                            />
                          }
                          items={[
                            {
                              label: "Delete user",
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
          onDone={(name) => {
            setInviting(false);
            push({ tone: "good", title: `${name} was invited` });
            list.reload();
          }}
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
          title={`Delete ${deleting.username}?`}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                disabled={busy}
                onClick={() => void remove()}
              >
                Delete user
              </Button>
            </>
          }
        >
          They can no longer sign in and their sessions and passkeys end at
          once.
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
