import { useCallback, useEffect, useState } from "react";
import {
  channelSummary,
  EVENT_LABELS,
  KIND_LABELS,
  MASK,
  type Channel,
  type ChannelKind,
  type ChannelList,
} from "../activity/model.ts";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  DropdownMenu,
  Input,
  Modal,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { errorText } from "./helpers.ts";

const KINDS: ChannelKind[] = ["ntfy", "webhook", "email", "apprise"];

const blank = (kind: ChannelKind): Channel => ({
  kind,
  name: KIND_LABELS[kind],
  enabled: true,
  events: ["job.failed", "disk.low", "server.down"],
  config:
    kind === "email"
      ? { security: "starttls", port: 587 }
      : kind === "ntfy"
        ? { url: "https://ntfy.sh" }
        : {},
});

/** The part of a field name after "channels[n].", which the form knows. */
const fieldKey = (f: string) => f.replace(/^channels\[\d+\]\.?/, "");

function ChannelRow({
  c,
  onToggle,
  onEdit,
  onTest,
  testing,
}: {
  c: Channel;
  onToggle: (on: boolean) => void;
  onEdit: () => void;
  onTest: () => void;
  testing: boolean;
}) {
  return (
    <SettingsRow
      label={c.name}
      description={
        <>
          {channelSummary(c)}
          {c.last && !c.last.ok && c.last.error && (
            <span className="gz-chanrow__err"> · {c.last.error}</span>
          )}
        </>
      }
    >
      <div className="gz-chanrow__control">
        {c.last && (
          <Badge tone={c.last.ok ? "good" : "bad"}>
            {c.last.ok ? "Sent" : "Failed"} {formatClock(c.last.at)}
          </Badge>
        )}
        <Button
          variant="secondary"
          size="sm"
          icon="send"
          disabled={testing}
          aria-label={`Send a test through ${c.name}`}
          onClick={onTest}
        >
          Test
        </Button>
        <Button
          variant="secondary"
          size="sm"
          icon="settings"
          aria-label={`Configure ${c.name}`}
          onClick={onEdit}
        >
          Configure
        </Button>
        <Switch
          aria-label={`${c.name} enabled`}
          checked={c.enabled}
          onChange={(e) => onToggle(e.target.checked)}
        />
      </div>
    </SettingsRow>
  );
}

function Editor({
  initial,
  isNew,
  onSave,
  onDelete,
  onClose,
}: {
  initial: Channel;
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

  const secret = (key: "token" | "secret" | "password", label: string) => (
    <Input
      label={label}
      type="password"
      autoComplete="off"
      value={cfg[key] ?? ""}
      error={err(`config.${key}`)}
      hint={
        cfg[key] === MASK
          ? "Stored. Type a new value to replace it."
          : undefined
      }
      onChange={(e) => set({ [key]: e.target.value })}
    />
  );

  return (
    <Modal
      title={`${isNew ? "Add" : "Edit"} ${KIND_LABELS[c.kind]} channel`}
      description="Notifications are sent from gonzbd itself. Secrets are stored but never shown again."
      onClose={onClose}
      width={560}
      actions={
        <>
          {!isNew && (
            <Button variant="ghost" size="sm" icon="trash-2" onClick={onDelete}>
              Delete
            </Button>
          )}
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() => void save()}
          >
            Save
          </Button>
        </>
      }
    >
      <div className="gz-chanform">
        {error && (
          <Alert tone="bad" title="Could not save the channel">
            {error}
          </Alert>
        )}
        <Input
          label="Name"
          value={c.name}
          error={err("name")}
          onChange={(e) => setC({ ...c, name: e.target.value })}
        />
        {c.kind === "ntfy" && (
          <>
            <Input
              label="Server URL"
              mono
              value={cfg.url ?? ""}
              error={err("config.url")}
              onChange={(e) => set({ url: e.target.value })}
            />
            <Input
              label="Topic"
              mono
              value={cfg.topic ?? ""}
              error={err("config.topic")}
              onChange={(e) => set({ topic: e.target.value })}
            />
            {secret("token", "Access token (optional)")}
          </>
        )}
        {c.kind === "webhook" && (
          <>
            <Input
              label="URL"
              mono
              placeholder="https://hooks.example.com/gonzbd"
              value={cfg.url ?? ""}
              error={err("config.url")}
              onChange={(e) => set({ url: e.target.value })}
            />
            {secret("secret", "Signing secret (HMAC-SHA256)")}
          </>
        )}
        {c.kind === "apprise" && (
          <>
            <Input
              label="Apprise API URL"
              mono
              placeholder="https://apprise.example.com/notify/gonzbd"
              value={cfg.url ?? ""}
              error={err("config.url")}
              onChange={(e) => set({ url: e.target.value })}
            />
            <Input
              label="Tag (optional)"
              value={cfg.tag ?? ""}
              onChange={(e) => set({ tag: e.target.value })}
            />
          </>
        )}
        {c.kind === "email" && (
          <>
            <div className="gz-chanform__pair">
              <Input
                label="SMTP host"
                mono
                value={cfg.host ?? ""}
                error={err("config.host")}
                onChange={(e) => set({ host: e.target.value })}
              />
              <Input
                label="Port"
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
              label="Security"
              value={cfg.security ?? "starttls"}
              options={[
                { value: "starttls", label: "STARTTLS" },
                { value: "tls", label: "TLS (SMTPS)" },
                { value: "none", label: "None (no password is sent)" },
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
                label="Username"
                autoComplete="off"
                value={cfg.username ?? ""}
                onChange={(e) => set({ username: e.target.value })}
              />
              {secret("password", "Password")}
            </div>
            <Input
              label="From"
              placeholder="gonzbd <gonzbd@example.com>"
              value={cfg.from ?? ""}
              error={err("config.from")}
              onChange={(e) => set({ from: e.target.value })}
            />
            <Input
              label="To"
              hint="Separate several addresses with commas."
              value={cfg.to ?? ""}
              error={err("config.to")}
              onChange={(e) => set({ to: e.target.value })}
            />
          </>
        )}
        <fieldset className="gz-chanform__events">
          <legend>Send for</legend>
          {Object.entries(EVENT_LABELS).map(([key, label]) => (
            <Checkbox
              key={key}
              label={label}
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

/** Notification channels: ntfy, webhook, email and Apprise, with the events each receives. */
export function NotificationsSection() {
  const [channels, setChannels] = useState<Channel[] | null>(null);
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
      setNote(`Test notification sent through ${c.name}.`);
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

  if (unavailable) return null;
  return (
    <div id="notifications" className="gz-notifications">
      <SettingsSection
        title="Notifications"
        description="Where gonzbd tells you about failures, low disk and servers going down"
        footer={
          <DropdownMenu
            align="end"
            trigger={
              <Button
                variant="secondary"
                size="sm"
                icon="plus"
                iconRight="chevron-down"
                aria-haspopup="menu"
              >
                Add channel
              </Button>
            }
            items={KINDS.map((k) => ({
              label: KIND_LABELS[k],
              onSelect: () => setEditing({ c: blank(k), index: -1 }),
            }))}
          />
        }
        footerNote="Deliveries are retried a few times; a failure shows up in the activity log."
      >
        {error && (
          <Alert tone="bad" title="Notifications">
            {error}
          </Alert>
        )}
        {note && <Alert tone="good" title={note} />}
        {channels === null && !error && <p className="hint">Loading…</p>}
        {channels?.length === 0 && (
          <p className="hint">
            No channels yet. Add one to be told about failures, low disk and
            servers going down.
          </p>
        )}
        {channels?.map((c, i) => (
          <ChannelRow
            key={c.id ?? i}
            c={c}
            testing={testing === c.id}
            onToggle={(on) => void toggle(i, on)}
            onEdit={() => setEditing({ c, index: i })}
            onTest={() => void test(c)}
          />
        ))}
      </SettingsSection>
      {editing && (
        <Editor
          initial={editing.c}
          isNew={editing.index < 0}
          onSave={saveEdit}
          onDelete={() => void remove()}
          onClose={() => setEditing(null)}
        />
      )}
    </div>
  );
}
