import { useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Account, ServerEntry } from "../api/types.ts";
import { Button, Checkbox, IconButton, Input, Meter } from "../ds/index.ts";
import { formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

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
            {t("servers.accountsCard.title")}
          </h2>
          <p className="gz-h2sub">{t("servers.accountsCard.sub")}</p>
        </div>
        <Button
          variant="secondary"
          size="sm"
          icon="plus"
          onClick={() => setEditing("new")}
        >
          {t("servers.accountsCard.new")}
        </Button>
      </div>
      {accounts.length === 0 && editing !== "new" && (
        <p className="gz-empty gz-empty--flush">
          {t("servers.accountsCard.none")}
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
              label={t("servers.accountsCard.meter", {
                name: a.name,
                members:
                  a.members.length > 0
                    ? a.members.map(nameOf).join(" + ")
                    : t("servers.accountsCard.noServers"),
              })}
              valueLabel={t("servers.accountsCard.connections", {
                used: formatNumber(a.in_use ?? 0),
                max: formatNumber(a.max_conns),
              })}
            />
            <IconButton
              icon="sliders-horizontal"
              label={t("servers.accountsCard.edit", { name: a.name })}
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
    if (name.trim() === "") errs.name = t("servers.accountsCard.error.name");
    const n = Number(max);
    if (!Number.isInteger(n) || n < 1)
      errs.max_conns = t("servers.accountsCard.error.max");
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
      aria-label={
        account
          ? t("servers.accountsCard.edit", { name: account.name })
          : t("servers.accountsCard.new")
      }
    >
      {error && (
        <p role="alert" className="gz-form__err">
          {error}
        </p>
      )}
      <div className="gz-form__2">
        <Input
          label={t("servers.accountsCard.name")}
          value={name}
          error={errors.name}
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label={t("servers.accountsCard.shared")}
          mono
          inputMode="numeric"
          value={max}
          error={errors.max_conns}
          hint={t("servers.accountsCard.shared.hint")}
          onChange={(e) => setMax(e.target.value)}
        />
      </div>
      <fieldset className="gz-acct__members">
        <legend className="az-field__label">
          {t("servers.accountsCard.members")}
        </legend>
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
          <span className="gz-h2sub">{t("servers.accountsCard.addFirst")}</span>
        )}
      </fieldset>
      <div className="gz-acct__actions">
        {onDelete && (
          <Button variant="danger" size="sm" icon="trash-2" onClick={onDelete}>
            {t("servers.page.delete.account.confirm")}
          </Button>
        )}
        <span className="gz-grow" />
        <Button variant="ghost" size="sm" onClick={() => onDone(false)}>
          {t("common.cancel")}
        </Button>
        <Button
          size="sm"
          icon="check"
          onClick={() => void save()}
          disabled={busy}
        >
          {t("servers.accountsCard.save")}
        </Button>
      </div>
    </div>
  );
}
