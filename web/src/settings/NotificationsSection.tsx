import { useCallback, useEffect, useState } from "react";
import {
  BUILTIN_TYPES,
  channelSummary,
  EVENT_LABELS,
  MASK,
  type Channel,
  type ChannelField,
  type ChannelList,
  type ChannelType,
} from "../activity/model.ts";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  Input,
  Modal,
  Select,
  Switch,
} from "../ds/index.ts";
import { DataTable, EmptyBlock, Panel, type Column } from "../v2/index.ts";
import { ChannelPicker } from "./ChannelPicker.tsx";
import { formatClock } from "../format.ts";
import { t } from "../i18n/index.ts";
import { errorText } from "./helpers.ts";

const blank = (t: ChannelType): Channel => ({
  kind: t.kind,
  name: t.label,
  enabled: true,
  events: ["job.failed", "disk.low", "server.down"],
  config:
    t.kind === "email"
      ? { security: "starttls", port: 587 }
      : t.kind === "ntfy"
        ? { url: "https://ntfy.sh" }
        : t.builtin
          ? {}
          : {
              fields: Object.fromEntries(
                (t.fields ?? [])
                  .filter((f) => f.default)
                  .map((f) => [f.name, f.default!]),
              ),
            },
});

/** One setting of a provider, built from its schema entry. */
function SchemaField({
  f,
  value,
  error,
  onChange,
}: {
  f: ChannelField;
  value: string;
  error?: string;
  onChange: (v: string) => void;
}) {
  const label = f.required
    ? f.label
    : t("settings.notificationsSection.optional", { label: f.label });
  if (f.type === "select")
    return (
      <Select
        label={label}
        value={value || f.default || ""}
        hint={f.help}
        options={f.options ?? []}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  if (f.secret)
    return (
      <Input
        label={label}
        type="password"
        autoComplete="off"
        mono
        value={value}
        error={error}
        placeholder={f.placeholder}
        hint={
          value === MASK
            ? t("settings.notificationsSection.stored")
            : (f.help ?? undefined)
        }
        onChange={(e) => onChange(e.target.value)}
      />
    );
  return (
    <Input
      label={label}
      mono={f.type === "url" || f.type === "number"}
      inputMode={f.type === "number" ? "numeric" : undefined}
      value={value}
      error={error}
      placeholder={f.placeholder}
      hint={f.help}
      onChange={(e) =>
        onChange(
          f.type === "number"
            ? e.target.value.replace(/\D/g, "")
            : e.target.value,
        )
      }
    />
  );
}

/** The part of a field name after "channels[n].", which the form knows. */
const fieldKey = (f: string) => f.replace(/^channels\[\d+\]\.?/, "");

function Editor({
  initial,
  type,
  events,
  isNew,
  onSave,
  onDelete,
  onClose,
}: {
  initial: Channel;
  type: ChannelType;
  events: string[] | null;
  isNew: boolean;
  onSave: (c: Channel) => Promise<string>;
  onDelete: () => void;
  onClose: () => void;
}) {
  const [c, setC] = useState(initial);
  const [error, setError] = useState("");
  const [fieldErr, setFieldErr] = useState<{
    key: string;
    text: string;
  } | null>(null);
  const [busy, setBusy] = useState(false);
  const set = (patch: Partial<Channel["config"]>) =>
    setC((o) => ({ ...o, config: { ...o.config, ...patch } }));
  const cfg = c.config;
  const err = (key: string) =>
    fieldErr?.key === key ? fieldErr.text : undefined;

  async function save() {
    setBusy(true);
    setError("");
    setFieldErr(null);
    const msg = await onSave(c);
    setBusy(false);
    if (msg) {
      const m = /^\[(.*?)\] (.*)$/.exec(msg);
      if (m) setFieldErr({ key: m[1]!, text: m[2]! });
      else setError(msg);
    }
  }

  // The URL of a webhook or an Apprise endpoint carries a token: the server
  // returns it masked and keeps the stored one while the mask is sent back.
  const urlHint = (v: string | undefined) =>
    v === MASK ? t("settings.notificationsSection.urlStored") : undefined;

  const secret = (key: "token" | "secret" | "password", label: string) => (
    <Input
      label={label}
      type="password"
      autoComplete="off"
      value={cfg[key] ?? ""}
      error={err(`config.${key}`)}
      hint={
        cfg[key] === MASK
          ? t("settings.notificationsSection.stored")
          : undefined
      }
      onChange={(e) => set({ [key]: e.target.value })}
    />
  );

  return (
    <Modal
      title={t(
        isNew
          ? "settings.notificationsSection.editor.addTitle"
          : "settings.notificationsSection.editor.editTitle",
        { type: type.label },
      )}
      description={t("settings.notificationsSection.editor.description")}
      onClose={onClose}
      width={560}
      actions={
        <>
          {!isNew && (
            <Button variant="ghost" size="sm" icon="trash-2" onClick={onDelete}>
              {t("common.delete")}
            </Button>
          )}
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() => void save()}
          >
            {t("common.save")}
          </Button>
        </>
      }
    >
      <div className="gz-chanform">
        {error && (
          <Alert
            tone="bad"
            title={t("settings.notificationsSection.editor.saveFailed")}
          >
            {error}
          </Alert>
        )}
        <Input
          label={t("common.name")}
          value={c.name}
          error={err("name")}
          onChange={(e) => setC({ ...c, name: e.target.value })}
        />
        {!type.builtin && (
          <>
            {(type.fields ?? []).map((f) => (
              <SchemaField
                key={f.name}
                f={f}
                value={cfg.fields?.[f.name] ?? ""}
                error={err(`config.fields.${f.name}`)}
                onChange={(v) =>
                  set({ fields: { ...cfg.fields, [f.name]: v } })
                }
              />
            ))}
            {type.docs && (
              <p className="hint">
                <a href={type.docs} target="_blank" rel="noreferrer noopener">
                  {t("settings.notificationsSection.documentation", {
                    type: type.label,
                  })}
                </a>
              </p>
            )}
          </>
        )}
        {c.kind === "ntfy" && (
          <>
            <Input
              label={t("settings.notificationsSection.serverUrl")}
              mono
              value={cfg.url ?? ""}
              error={err("config.url")}
              onChange={(e) => set({ url: e.target.value })}
            />
            <Input
              label={t("settings.notificationsSection.topic")}
              mono
              value={cfg.topic ?? ""}
              error={err("config.topic")}
              onChange={(e) => set({ topic: e.target.value })}
            />
            {secret("token", t("settings.notificationsSection.accessToken"))}
          </>
        )}
        {c.kind === "webhook" && (
          <>
            <Input
              label={t("settings.notificationsSection.url")}
              mono
              placeholder="https://hooks.example.com/gonzo"
              value={cfg.url ?? ""}
              hint={urlHint(cfg.url)}
              error={err("config.url")}
              onChange={(e) => set({ url: e.target.value })}
            />
            {secret("secret", t("settings.notificationsSection.signingSecret"))}
          </>
        )}
        {c.kind === "apprise" && (
          <>
            <Input
              label={t("settings.notificationsSection.appriseUrl")}
              mono
              placeholder="https://apprise.example.com/notify/gonzo"
              value={cfg.url ?? ""}
              hint={urlHint(cfg.url)}
              error={err("config.url")}
              onChange={(e) => set({ url: e.target.value })}
            />
            <Input
              label={t("settings.notificationsSection.tag")}
              value={cfg.tag ?? ""}
              onChange={(e) => set({ tag: e.target.value })}
            />
          </>
        )}
        {c.kind === "email" && (
          <>
            <div className="gz-chanform__pair">
              <Input
                label={t("settings.notificationsSection.smtpHost")}
                mono
                value={cfg.host ?? ""}
                error={err("config.host")}
                onChange={(e) => set({ host: e.target.value })}
              />
              <Input
                label={t("settings.notificationsSection.port")}
                mono
                inputMode="numeric"
                value={String(cfg.port ?? "")}
                error={err("config.port")}
                onChange={(e) =>
                  set({ port: Number(e.target.value.replace(/\D/g, "")) || 0 })
                }
              />
            </div>
            <Select
              label={t("settings.notificationsSection.security")}
              value={cfg.security ?? "starttls"}
              options={[
                { value: "starttls", label: "STARTTLS" },
                { value: "tls", label: "TLS (SMTPS)" },
                {
                  value: "none",
                  label: t("settings.notificationsSection.security.none"),
                },
              ]}
              onChange={(e) =>
                set({
                  security: e.target.value as "none" | "starttls" | "tls",
                  port: { none: 25, starttls: 587, tls: 465 }[e.target.value],
                })
              }
            />
            <div className="gz-chanform__pair">
              <Input
                label={t("settings.notificationsSection.username")}
                autoComplete="off"
                value={cfg.username ?? ""}
                onChange={(e) => set({ username: e.target.value })}
              />
              {secret("password", t("settings.notificationsSection.password"))}
            </div>
            <Input
              label={t("settings.notificationsSection.from")}
              placeholder="Gonzo <gonzo@example.com>"
              value={cfg.from ?? ""}
              error={err("config.from")}
              onChange={(e) => set({ from: e.target.value })}
            />
            <Input
              label={t("settings.notificationsSection.to")}
              hint={t("settings.notificationsSection.to.hint")}
              value={cfg.to ?? ""}
              error={err("config.to")}
              onChange={(e) => set({ to: e.target.value })}
            />
          </>
        )}
        <fieldset className="gz-chanform__events">
          <legend>{t("settings.notificationsSection.sendFor")}</legend>
          {(events ?? Object.keys(EVENT_LABELS)).map((key) => (
            <Checkbox
              key={key}
              label={EVENT_LABELS[key] ?? key}
              checked={c.events.includes(key)}
              onChange={(e) =>
                setC({
                  ...c,
                  events: e.target.checked
                    ? [...c.events, key]
                    : c.events.filter((x) => x !== key),
                })
              }
            />
          ))}
        </fieldset>
      </div>
    </Modal>
  );
}

/** Notification channels: every kind of the schema, with the events each receives. */
export function NotificationsSection() {
  const [channels, setChannels] = useState<Channel[] | null>(null);
  const [types, setTypes] = useState<ChannelType[]>(BUILTIN_TYPES);
  const [eventKeys, setEventKeys] = useState<string[] | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [editing, setEditing] = useState<{ c: Channel; index: number } | null>(
    null,
  );
  const [testing, setTesting] = useState("");

  const load = useCallback(() => {
    api<ChannelList>("/api/v1/notifications/channels").then(
      (r) => {
        setChannels(r.channels);
        if (r.types?.length) setTypes(r.types);
        if (r.events?.length) setEventKeys(r.events);
        setError("");
      },
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      },
    );
  }, []);
  useEffect(load, [load]);

  /** Saves the whole list; returns "" or a message ("[field] text" for a field). */
  async function put(next: Channel[]): Promise<string> {
    try {
      const r = await api<ChannelList>("/api/v1/notifications/channels", {
        method: "PUT",
        body: { channels: next },
      });
      setChannels(r.channels);
      if (r.types?.length) setTypes(r.types);
      setError("");
      return "";
    } catch (e) {
      if (e instanceof ApiError && e.field)
        return `[${fieldKey(e.field)}] ${e.detail || e.message}`;
      return errorText(e);
    }
  }

  async function test(c: Channel) {
    if (!c.id) return;
    setTesting(c.id);
    setNote("");
    setError("");
    try {
      await api(
        `/api/v1/notifications/channels/${encodeURIComponent(c.id)}/test`,
        {
          method: "POST",
        },
      );
      setNote(t("settings.notificationsSection.testSent", { name: c.name }));
    } catch (e) {
      setError(`${c.name}: ${errorText(e)}`);
    } finally {
      setTesting("");
      load();
    }
  }

  async function toggle(i: number, on: boolean) {
    if (!channels) return;
    const next = channels.map((c, j) => (j === i ? { ...c, enabled: on } : c));
    const msg = await put(next);
    if (msg) setError(msg);
  }

  async function saveEdit(c: Channel): Promise<string> {
    if (!channels || !editing) return "";
    const next =
      editing.index < 0
        ? [...channels, c]
        : channels.map((x, j) => (j === editing.index ? c : x));
    const msg = await put(next);
    if (!msg) setEditing(null);
    return msg;
  }

  async function remove() {
    if (!channels || !editing) return;
    const msg = await put(channels.filter((_, j) => j !== editing.index));
    if (msg) setError(msg);
    setEditing(null);
  }

  const typeOf = (kind: string): ChannelType | undefined =>
    types.find((t) => t.kind === kind);

  const [picking, setPicking] = useState(false);

  const columns: Column<Channel>[] = [
    {
      id: "name",
      header: t("v2n.channels.name"),
      cell: (c) => (
        <>
          <strong>{c.name}</strong>
          <div className="gz-n2-muted">
            {channelSummary(c, typeOf(c.kind))}
            {c.last && !c.last.ok && c.last.error && (
              <span className="gz-chanrow__err"> · {c.last.error}</span>
            )}
          </div>
        </>
      ),
    },
    {
      id: "provider",
      header: t("v2n.channels.provider"),
      hideBelow: "md",
      cell: (c) => typeOf(c.kind)?.label ?? c.kind,
    },
    {
      id: "events",
      header: t("v2n.channels.events"),
      hideBelow: "sm",
      cell: (c) => t("v2n.channels.eventsCount", { count: c.events.length }),
    },
    {
      id: "last",
      header: t("v2n.channels.last"),
      hideBelow: "sm",
      cell: (c) =>
        c.last ? (
          <Badge tone={c.last.ok ? "good" : "bad"}>
            {c.last.ok
              ? t("settings.notificationsSection.sent", {
                  time: formatClock(c.last.at),
                })
              : t("settings.notificationsSection.failed", {
                  time: formatClock(c.last.at),
                })}
          </Badge>
        ) : (
          <span className="gz-n2-muted">{t("v2n.channels.never")}</span>
        ),
    },
    {
      id: "actions",
      header: <span className="sr-only">{t("v2n.channels.actions")}</span>,
      align: "end",
      cell: (c) => (
        <div className="gz-chanrow__control">
          <Button
            variant="secondary"
            size="sm"
            icon="send"
            disabled={testing === c.id}
            aria-label={t("settings.notificationsSection.test.aria", {
              name: c.name,
            })}
            onClick={() => void test(c)}
          >
            {t("common.test")}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            icon="settings"
            aria-label={t("settings.notificationsSection.configure.aria", {
              name: c.name,
            })}
            onClick={() => setEditing({ c, index: channels?.indexOf(c) ?? -1 })}
          >
            {t("settings.notificationsSection.configure")}
          </Button>
          <Switch
            aria-label={t("settings.notificationsSection.enabled.aria", {
              name: c.name,
            })}
            checked={c.enabled}
            onChange={(e) =>
              void toggle(channels?.indexOf(c) ?? -1, e.target.checked)
            }
          />
        </div>
      ),
    },
  ];

  if (unavailable) return null;
  return (
    <div id="notifications" className="gz-notifications">
      <Panel
        title={t("settings.notificationsSection.title")}
        subtitle={t("settings.notificationsSection.description")}
        flush
        actions={
          <Button
            variant="secondary"
            size="sm"
            icon="plus"
            aria-haspopup="dialog"
            onClick={() => setPicking(true)}
          >
            {t("settings.notificationsSection.addChannel")}
          </Button>
        }
      >
        {error && (
          <Alert tone="bad" title={t("settings.notificationsSection.title")}>
            {error}
          </Alert>
        )}
        {note && <Alert tone="good" title={note} />}
        {channels === null && !error && (
          <p className="hint">{t("common.loading")}</p>
        )}
        {channels && (
          <DataTable
            label={t("v2n.channels.table")}
            rows={channels}
            rowKey={(c) => c.id ?? c.name}
            columns={columns}
            empty={
              <EmptyBlock
                icon="bell"
                title={t("settings.notificationsSection.empty")}
              />
            }
          />
        )}
        <p className="gz-n2-note">
          {t("settings.notificationsSection.footerNote")}
        </p>
      </Panel>
      {picking && (
        <ChannelPicker
          types={types}
          onClose={() => setPicking(false)}
          onPick={(ty) => {
            setPicking(false);
            setEditing({ c: blank(ty), index: -1 });
          }}
        />
      )}
      {editing && (
        <Editor
          initial={editing.c}
          type={
            typeOf(editing.c.kind) ?? {
              kind: editing.c.kind,
              label: editing.c.kind,
              group: "Other",
            }
          }
          events={eventKeys}
          isNew={editing.index < 0}
          onSave={saveEdit}
          onDelete={() => void remove()}
          onClose={() => setEditing(null)}
        />
      )}
    </div>
  );
}
