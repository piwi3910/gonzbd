import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Button,
  CodeBlock,
  IconButton,
  Input,
  Select,
  SettingsSection,
  Textarea,
  TagInput,
} from "../ds/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  headersToText,
  MASK,
  parseHeaders,
  secretRefs,
  type Webhook,
  type WebhookSecret,
} from "./webhooks.ts";

// The artboard order; GET sends the payload fields as query parameters.
const METHODS = ["POST", "GET", "PUT"];

/** Stored secrets a header can refer to, with a place to store one. */
function Secrets({
  push,
  used,
  names,
  reload,
}: {
  push: Push;
  used: string[];
  names: WebhookSecret[];
  reload: () => void;
}) {
  const [name, setName] = useState("");
  const [value, setValue] = useState("");
  const [err, setErr] = useState("");

  async function store() {
    setErr("");
    try {
      await api(`/api/v1/webhooks/secrets/${encodeURIComponent(name.trim())}`, {
        method: "PUT",
        body: { value },
      });
      push({
        tone: "good",
        title: `Secret ${name.trim()} stored`,
        body: `Refer to it in a header as {{secret:${name.trim()}}}.`,
      });
      setName("");
      setValue("");
      reload();
    } catch (e) {
      setErr(errorText(e));
    }
  }

  async function remove(n: string) {
    try {
      await api(`/api/v1/webhooks/secrets/${encodeURIComponent(n)}`, {
        method: "DELETE",
      });
      reload();
    } catch (e) {
      push({ tone: "bad", title: `Could not delete ${n}`, body: errorText(e) });
    }
  }

  return (
    <fieldset className="gz-hook-secrets">
      <legend>Secrets for headers</legend>
      <p className="hint">
        Refer to one in a header as {"{{secret:name}}"}. Values are stored and
        never shown again.
      </p>
      {names.length > 0 && (
        <ul className="gz-hook-secrets__list">
          {names.map((s) => (
            <li key={s.name}>
              <span className="gz-chip">{s.name}</span>
              <span className="hint">
                {used.includes(s.name)
                  ? "used by this webhook"
                  : s.used_by > 0
                    ? `used by ${s.used_by} webhook${s.used_by === 1 ? "" : "s"}`
                    : "not used"}
              </span>
              <IconButton
                icon="trash-2"
                label={`Delete secret ${s.name}`}
                onClick={() => void remove(s.name)}
              />
            </li>
          ))}
        </ul>
      )}
      <div className="gz-hook-secrets__add">
        <Input
          label="Secret name"
          mono
          size="sm"
          value={name}
          placeholder="jellyfin"
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label="Secret value"
          type="password"
          autoComplete="off"
          size="sm"
          value={value}
          onChange={(e) => setValue(e.target.value)}
        />
        <Button
          variant="secondary"
          size="sm"
          icon="key-round"
          disabled={!name.trim() || !value}
          onClick={() => void store()}
        >
          Store secret
        </Button>
      </div>
      {err && (
        <p role="alert" className="field-error">
          {err}
        </p>
      )}
    </fieldset>
  );
}

/** The editor of one webhook: the add form and the edit form. */
export function WebhookEditor({
  initial,
  events,
  push,
  onClose,
  onSaved,
  onDeleted,
  onTest,
  onLog,
}: {
  initial: Webhook;
  events: string[];
  push: Push;
  onClose: () => void;
  onSaved: () => void;
  onDeleted: () => void;
  onTest: () => void;
  onLog: () => void;
}) {
  const isNew = !initial.id;
  const [w, setW] = useState<Webhook>(initial);
  const [headers, setHeaders] = useState(headersToText(initial.headers));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [secrets, setSecrets] = useState<WebhookSecret[]>([]);
  const [categories, setCategories] = useState<string[]>([]);
  const [preview, setPreview] = useState("");

  const loadSecrets = useCallback(() => {
    api<{ secrets: WebhookSecret[] }>("/api/v1/webhooks/secrets").then(
      (r) => setSecrets(r.secrets),
      () => undefined,
    );
  }, []);
  useEffect(loadSecrets, [loadSecrets]);
  useEffect(() => {
    api<{ categories: { name: string }[] }>("/api/v1/categories").then(
      (r) =>
        setCategories(r.categories.map((c) => c.name).filter((n) => n !== "*")),
      () => undefined,
    );
  }, []);

  // The payload the first subscribed event would send, rendered by the server.
  const sample = w.events[0] ?? "job.completed";
  useEffect(() => {
    let off = false;
    const t = setTimeout(() => {
      api<{ payload: string }>("/api/v1/webhooks/preview", {
        method: "POST",
        body: { event: sample, payload_template: w.payload_template },
      }).then(
        (r) => {
          if (off) return;
          try {
            setPreview(JSON.stringify(JSON.parse(r.payload), null, 2));
          } catch {
            setPreview(r.payload);
          }
        },
        (e: unknown) => {
          if (!off) setPreview(errorText(e));
        },
      );
    }, 250);
    return () => {
      off = true;
      clearTimeout(t);
    };
  }, [sample, w.payload_template]);

  const set = (patch: Partial<Webhook>) => setW((o) => ({ ...o, ...patch }));
  const err = (k: string) => errors[k];

  async function save() {
    const parsed = parseHeaders(headers);
    if ("error" in parsed) {
      setErrors({ headers: parsed.error });
      return;
    }
    setErrors({});
    setError("");
    setBusy(true);
    try {
      const body = {
        name: w.name,
        url: w.url,
        method: w.method,
        headers: parsed.headers,
        events: w.events,
        categories: w.categories,
        payload_template: w.payload_template,
        signing_secret: w.signing_secret ?? "",
        enabled: w.enabled,
      };
      await api(isNew ? "/api/v1/webhooks" : `/api/v1/webhooks/${w.id}`, {
        method: isNew ? "POST" : "PUT",
        body,
      });
      push({ tone: "good", title: isNew ? "Webhook added" : "Webhook saved" });
      onSaved();
    } catch (e) {
      if (e instanceof ApiError && e.field)
        setErrors({ [e.field]: e.detail || e.message });
      else setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    try {
      await api(`/api/v1/webhooks/${w.id}`, { method: "DELETE" });
      push({ tone: "good", title: `${w.name} deleted` });
      onDeleted();
    } catch (e) {
      setError(errorText(e));
    }
  }

  const refs = secretRefs(headers);
  return (
    <SettingsSection
      title={isNew ? "Add webhook" : `Edit webhook · ${initial.name}`}
      form
      footer={
        <>
          {!isNew && (
            <Button
              variant="ghost"
              size="sm"
              icon="trash-2"
              onClick={() => void remove()}
            >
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
      {error && (
        <Alert tone="bad" title="Could not save the webhook">
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label="Name"
          value={w.name}
          error={err("name")}
          onChange={(e) => set({ name: e.target.value })}
        />
        <Input
          label="URL"
          mono
          placeholder="https://hooks.example.com/gonzbd"
          value={w.url}
          error={err("url")}
          onChange={(e) => set({ url: e.target.value })}
        />
        <Select
          label="Method"
          value={w.method}
          options={METHODS}
          error={err("method")}
          hint={
            w.method === "GET"
              ? "Sends the payload fields as query parameters"
              : undefined
          }
          onChange={(e) => set({ method: e.target.value as Webhook["method"] })}
        />
        <TagInput
          label="Events"
          value={w.events}
          suggestions={events}
          hint={err("events")}
          placeholder="job.completed"
          onChange={(events) => set({ events })}
        />
        <TagInput
          label="Only these categories"
          mono
          value={w.categories}
          suggestions={categories}
          hint={err("categories") ?? "Leave empty for every category."}
          onChange={(c) => set({ categories: c })}
        />
        <Input
          label="Signing secret (HMAC-SHA256)"
          type="password"
          autoComplete="off"
          value={w.signing_secret ?? ""}
          error={err("signing_secret")}
          hint={
            w.signing_secret === MASK
              ? "Stored. Type a new value to replace it."
              : "Sent as X-Gonzbd-Signature: sha256=…"
          }
          onChange={(e) => set({ signing_secret: e.target.value })}
        />
      </div>
      <Textarea
        label="Headers"
        mono
        rows={2}
        value={headers}
        error={err("headers")}
        hint="One per line, Name: value. A value may be {{secret:name}}."
        onChange={(e) => setHeaders(e.target.value)}
      />
      <Secrets push={push} used={refs} names={secrets} reload={loadSecrets} />
      <Textarea
        label="Payload template (optional)"
        mono
        rows={3}
        value={w.payload_template}
        error={err("payload_template")}
        placeholder='{"text": "{{title}}", "job": "{{job.name}}"}'
        hint="Leave empty to send the default JSON shown below."
        onChange={(e) => set({ payload_template: e.target.value })}
      />
      <CodeBlock title={`payload · ${sample}`} code={preview} copyable />
      <div className="gz-hook-actions">
        {!isNew && (
          <>
            <Button variant="secondary" size="sm" icon="send" onClick={onTest}>
              Send test
            </Button>
            <Button
              variant="ghost"
              size="sm"
              icon="scroll-text"
              onClick={onLog}
            >
              Delivery log
            </Button>
          </>
        )}
      </div>
    </SettingsSection>
  );
}
