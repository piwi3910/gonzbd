import { useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Account, ServerEntry } from "../api/types.ts";
import { Button, Checkbox, IconButton, Input, Meter } from "../ds/index.ts";

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

/**
 * Entries that share one provider account split its connection allowance:
 * one meter per account (connections held against the allowance) and an
 * editor for its name, allowance and members.
 */
export function AccountsCard({
  accounts,
  servers,
  onChanged,
  onDelete,
}: {
  accounts: Account[];
  servers: ServerEntry[];
  onChanged: () => void;
  onDelete: (a: Account) => void;
}) {
  const [editing, setEditing] = useState<Account | "new" | null>(null);
  const nameOf = (id: string) => {
    const s = servers.find((x) => x.id === id);
    return s ? s.name || s.host : id;
  };
  return (
    <section className="az-card gz-panel" aria-labelledby="accts-h">
      <div className="gz-cardhead gz-cardhead--bare gz-row gz-row--wrap">
        <div>
          <h2 id="accts-h" className="gz-h2">
            Shared accounts
          </h2>
          <p className="gz-h2sub">
            Entries that share one provider account split its connection
            allowance
          </p>
        </div>
        <Button
          variant="secondary"
          size="sm"
          icon="plus"
          onClick={() => setEditing("new")}
        >
          New account
        </Button>
      </div>
      {accounts.length === 0 && editing !== "new" && (
        <p className="gz-empty gz-empty--flush">
          No shared accounts. Give two entries of one provider account the same
          allowance by adding them to an account.
        </p>
      )}
      {accounts.map((a) => (
        <div key={a.id} className="gz-acct">
          <div className="gz-acct__row">
            <Meter
              className="gz-acct__meter"
              value={a.in_use ?? 0}
              max={Math.max(1, a.max_conns)}
              tone="auto"
              label={`${a.name} · ${
                a.members.length > 0
                  ? a.members.map(nameOf).join(" + ")
                  : "no servers yet"
              }`}
              valueLabel={`${a.in_use ?? 0} / ${a.max_conns} connections`}
            />
            <IconButton
              icon="sliders-horizontal"
              label={`Edit account ${a.name}`}
              onClick={() => setEditing(a)}
            />
          </div>
          {editing && editing !== "new" && editing.id === a.id && (
            <AccountEditor
              key={a.id}
              account={a}
              servers={servers}
              onDone={(changed) => {
                setEditing(null);
                if (changed) onChanged();
              }}
              onDelete={() => onDelete(a)}
            />
          )}
        </div>
      ))}
      {editing === "new" && (
        <AccountEditor
          key="new"
          account={null}
          servers={servers}
          onDone={(changed) => {
            setEditing(null);
            if (changed) onChanged();
          }}
        />
      )}
    </section>
  );
}

function AccountEditor({
  account,
  servers,
  onDone,
  onDelete,
}: {
  account: Account | null;
  servers: ServerEntry[];
  onDone: (changed: boolean) => void;
  onDelete?: () => void;
}) {
  const [name, setName] = useState(account?.name ?? "");
  const [max, setMax] = useState(account ? String(account.max_conns) : "");
  const [members, setMembers] = useState<string[]>(account?.members ?? []);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function save() {
    const errs: Record<string, string> = {};
    if (name.trim() === "") errs.name = "The account name is required";
    const n = Number(max);
    if (!Number.isInteger(n) || n < 1)
      errs.max_conns =
        "An account needs a shared connection limit of at least 1";
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    setBusy(true);
    setError("");
    try {
      await api(
        account?.id
          ? `/api/v1/accounts/${encodeURIComponent(account.id)}`
          : "/api/v1/accounts",
        {
          method: account?.id ? "PUT" : "POST",
          body: { name: name.trim(), max_conns: n, members },
        },
      );
      onDone(true);
    } catch (e) {
      if (
        e instanceof ApiError &&
        (e.field === "name" || e.field === "max_conns")
      )
        setErrors({ [e.field]: e.message });
      else setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div
      className="gz-acct__editor"
      role="group"
      aria-label={account ? `Edit account ${account.name}` : "New account"}
    >
      {error && (
        <p role="alert" className="gz-form__err">
          {error}
        </p>
      )}
      <div className="gz-form__2">
        <Input
          label="Account name"
          value={name}
          error={errors.name}
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label="Shared connections"
          mono
          inputMode="numeric"
          value={max}
          error={errors.max_conns}
          hint="All its entries together"
          onChange={(e) => setMax(e.target.value)}
        />
      </div>
      <fieldset className="gz-acct__members">
        <legend className="az-field__label">Servers on this account</legend>
        {servers.map((s) => (
          <Checkbox
            key={s.id}
            label={s.name || s.host}
            hint={`${s.host}:${s.port}`}
            checked={members.includes(s.id ?? "")}
            onChange={(e) =>
              setMembers((m) =>
                e.target.checked
                  ? [...m, s.id ?? ""]
                  : m.filter((x) => x !== s.id),
              )
            }
          />
        ))}
        {servers.length === 0 && (
          <span className="gz-h2sub">Add a server first.</span>
        )}
      </fieldset>
      <div className="gz-acct__actions">
        {onDelete && (
          <Button variant="danger" size="sm" icon="trash-2" onClick={onDelete}>
            Delete account
          </Button>
        )}
        <span className="gz-grow" />
        <Button variant="ghost" size="sm" onClick={() => onDone(false)}>
          Cancel
        </Button>
        <Button
          size="sm"
          icon="check"
          onClick={() => void save()}
          disabled={busy}
        >
          Save account
        </Button>
      </div>
    </div>
  );
}
