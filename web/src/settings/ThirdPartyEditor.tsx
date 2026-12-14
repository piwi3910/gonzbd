import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  CodeBlock,
  IconButton,
  Input,
  Select,
  SettingsSection,
  TagInput,
  Textarea,
} from "../ds/index.ts";
import { PathInput } from "../ui/PathInput.tsx";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  appOf,
  triggerLabel,
  type AppField,
  type Integration,
  type IntegrationApp,
  type IntegrationList,
  type IntegrationRule,
  type IntegrationTestResult,
} from "./thirdparty.ts";
import {
  headersToText,
  MASK,
  parseHeaders,
  secretRefs,
  type WebhookSecret,
} from "./webhooks.ts";

const METHODS = ["POST", "GET", "PUT"];

/** Stored secrets a custom webhook header can refer to, with a place to store one. */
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
      await api(
        `/api/v1/integrations/secrets/${encodeURIComponent(name.trim())}`,
        { method: "PUT", body: { value } },
      );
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
      await api(`/api/v1/integrations/secrets/${encodeURIComponent(n)}`, {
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

/** One field of an app, built from its schema. */
function FieldInput({
  f,
  value,
  error,
  onChange,
}: {
  f: AppField;
  value: string;
  error?: string;
  onChange: (v: string) => void;
}) {
  const common = { label: f.label, value, error };
  if (f.type === "select")
    return (
      <Select
        {...common}
        options={f.options ?? []}
        hint={f.help}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  if (f.type === "secret")
    return (
      <Input
        {...common}
        type="password"
        autoComplete="off"
        hint={
          value === MASK
            ? "Stored. Type a new value to replace it."
            : (f.help ?? (f.required ? undefined : "Optional."))
        }
        onChange={(e) => onChange(e.target.value)}
      />
    );
  if (f.type === "path")
    return (
      <PathInput
        {...common}
        mono
        placeholder={f.placeholder}
        hint={f.help}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  return (
    <Input
      {...common}
      mono={f.type === "url"}
      placeholder={f.placeholder}
      hint={f.help}
      onChange={(e) => onChange(e.target.value)}
    />
  );
}

/** The editor of one integration: the add form and the edit form. */
export function ThirdPartyEditor({
  initial,
  list,
  push,
  onClose,
  onSaved,
  onDeleted,
}: {
  initial: Integration;
  list: IntegrationList;
  push: Push;
  onClose: () => void;
  onSaved: () => void;
  onDeleted: () => void;
}) {
  const isNew = !initial.id;
  const app: IntegrationApp = appOf(list.apps, initial.kind);
  const isCustom = initial.kind === "custom";
  const [it, setIt] = useState<Integration>(initial);
  const [headers, setHeaders] = useState(
    headersToText(initial.custom?.headers ?? {}),
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [testing, setTesting] = useState(false);
  const [result, setResult] = useState<IntegrationTestResult | null>(null);
  const [secrets, setSecrets] = useState<WebhookSecret[]>([]);
  const [categories, setCategories] = useState<string[]>([]);
  const [preview, setPreview] = useState("");

  const loadSecrets = useCallback(() => {
    if (!isCustom) return;
    api<{ secrets: WebhookSecret[] }>("/api/v1/integrations/secrets").then(
      (r) => setSecrets(r.secrets),
      () => undefined,
    );
  }, [isCustom]);
  useEffect(loadSecrets, [loadSecrets]);
  useEffect(() => {
    api<{ categories: { name: string }[] }>("/api/v1/categories").then(
      (r) =>
        setCategories(r.categories.map((c) => c.name).filter((n) => n !== "*")),
      () => undefined,
    );
  }, []);

  const sample = it.rules[0]?.trigger ?? "job.completed";
  const template = it.custom?.payload_template ?? "";
  useEffect(() => {
    if (!isCustom) return;
    let off = false;
    const t = setTimeout(() => {
      api<{ payload: string }>("/api/v1/integrations/preview", {
        method: "POST",
        body: { event: sample, payload_template: template },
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
  }, [isCustom, sample, template]);

  const set = (patch: Partial<Integration>) =>
    setIt((o) => ({ ...o, ...patch }));
  const setField = (name: string, v: string) =>
    setIt((o) => ({ ...o, fields: { ...o.fields, [name]: v } }));
  const setCustom = (patch: Partial<NonNullable<Integration["custom"]>>) =>
    setIt((o) => ({ ...o, custom: { ...o.custom!, ...patch } }));
  const err = (k: string) => errors[k];

  const setRule = (i: number, patch: Partial<IntegrationRule>) =>
    set({ rules: it.rules.map((r, n) => (n === i ? { ...r, ...patch } : r)) });
  const pickAction = (i: number, key: string) => {
    const a = app.actions.find((x) => x.key === key);
    const trig = a?.triggers.includes(it.rules[i]!.trigger)
      ? it.rules[i]!.trigger
      : (a?.triggers[0] ?? "job.completed");
    setRule(i, { action: key, trigger: trig });
  };
  const addRule = () => {
    const a = app.actions[0];
    if (a)
      set({
        rules: [
          ...it.rules,
          { trigger: a.triggers[0] ?? "job.completed", action: a.key },
        ],
      });
  };

  /** The body of a save or a test. */
  function body(): Record<string, unknown> | null {
    let custom = it.custom;
    if (isCustom) {
      const parsed = parseHeaders(headers);
      if ("error" in parsed) {
        setErrors({ "custom.headers": parsed.error });
        return null;
      }
      custom = { ...it.custom!, headers: parsed.headers };
    }
    return {
      kind: it.kind,
      name: it.name,
      enabled: it.enabled,
      fields: it.fields,
      custom,
      categories: it.categories,
      rules: it.rules,
    };
  }

  async function save() {
    const b = body();
    if (!b) return;
    setErrors({});
    setError("");
    setBusy(true);
    try {
      await api(
        isNew ? "/api/v1/integrations" : `/api/v1/integrations/${it.id}`,
        {
          method: isNew ? "POST" : "PUT",
          body: b,
        },
      );
      push({
        tone: "good",
        title: isNew ? "Integration added" : "Integration saved",
      });
      onSaved();
    } catch (e) {
      if (e instanceof ApiError && e.field)
        setErrors({ [e.field]: e.detail || e.message });
      else setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function test() {
    const b = body();
    if (!b) return;
    setErrors({});
    setTesting(true);
    setResult(null);
    try {
      setResult(
        await api<IntegrationTestResult>("/api/v1/integrations/test", {
          method: "POST",
          body: { ...b, id: it.id },
        }),
      );
    } catch (e) {
      if (e instanceof ApiError && e.field)
        setErrors({ [e.field]: e.detail || e.message });
      else setError(errorText(e));
    } finally {
      setTesting(false);
    }
  }

  async function remove() {
    try {
      await api(`/api/v1/integrations/${it.id}`, { method: "DELETE" });
      push({ tone: "good", title: `${it.name} deleted` });
      onDeleted();
    } catch (e) {
      setError(errorText(e));
    }
  }

  const refs = secretRefs(headers);
  const triggerKeys = list.triggers.map((t) => t.key);
  return (
    <SettingsSection
      title={isNew ? `Add ${app.label}` : `Edit ${app.label} · ${initial.name}`}
      description={app.summary || undefined}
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
        <Alert tone="bad" title="Could not save the integration">
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label="Name"
          value={it.name}
          error={err("name")}
          onChange={(e) => set({ name: e.target.value })}
        />
        {isCustom ? (
          <>
            <Input
              label="URL"
              mono
              placeholder="https://hooks.example.com/gonzbd"
              value={it.custom?.url ?? ""}
              error={err("custom.url")}
              onChange={(e) => setCustom({ url: e.target.value })}
            />
            <Select
              label="Method"
              value={it.custom?.method ?? "POST"}
              options={METHODS}
              error={err("custom.method")}
              hint={
                it.custom?.method === "GET"
                  ? "Sends the payload fields as query parameters"
                  : undefined
              }
              onChange={(e) =>
                setCustom({
                  method: e.target.value as "POST" | "GET" | "PUT",
                })
              }
            />
            <Input
              label="Signing secret (HMAC-SHA256)"
              type="password"
              autoComplete="off"
              value={it.custom?.signing_secret ?? ""}
              error={err("custom.signing_secret")}
              hint={
                it.custom?.signing_secret === MASK
                  ? "Stored. Type a new value to replace it."
                  : "Sent as X-Gonzbd-Signature: sha256=…"
              }
              onChange={(e) => setCustom({ signing_secret: e.target.value })}
            />
          </>
        ) : (
          app.fields.map((f) => (
            <FieldInput
              key={f.name}
              f={f}
              value={it.fields[f.name] ?? ""}
              error={err(`fields.${f.name}`)}
              onChange={(v) => setField(f.name, v)}
            />
          ))
        )}
        <TagInput
          label="Only these categories"
          mono
          value={it.categories}
          suggestions={categories}
          hint={err("categories") ?? "Leave empty for every category."}
          onChange={(c) => set({ categories: c })}
        />
      </div>

      {isCustom ? (
        <TagInput
          label="Triggers"
          value={it.rules.map((r) => r.trigger)}
          suggestions={triggerKeys}
          hint={err("rules")}
          placeholder="job.completed"
          onChange={(t) =>
            set({ rules: t.map((trigger) => ({ trigger, action: "request" })) })
          }
        />
      ) : (
        <fieldset className="gz-int-rules">
          <legend>When this happens, do this</legend>
          {it.rules.length === 0 && (
            <p className="hint">
              No triggers. Add one to make {app.label} do something.
            </p>
          )}
          {it.rules.map((r, i) => {
            const act = app.actions.find((a) => a.key === r.action);
            return (
              <div key={i} className="gz-int-rule">
                <Select
                  label={`Action ${i + 1}`}
                  size="sm"
                  value={r.action}
                  options={app.actions.map((a) => ({
                    value: a.key,
                    label: a.label,
                  }))}
                  onChange={(e) => pickAction(i, e.target.value)}
                />
                <Select
                  label={`Trigger ${i + 1}`}
                  size="sm"
                  value={r.trigger}
                  options={(act?.triggers ?? triggerKeys).map((t) => ({
                    value: t,
                    label: triggerLabel(t),
                  }))}
                  onChange={(e) => setRule(i, { trigger: e.target.value })}
                />
                <IconButton
                  icon="trash-2"
                  label={`Remove rule ${i + 1}`}
                  onClick={() =>
                    set({ rules: it.rules.filter((_, n) => n !== i) })
                  }
                />
                {act && (
                  <p className="hint gz-int-rule__call">
                    {act.help} Calls <code className="gz-mono">{act.call}</code>
                  </p>
                )}
              </div>
            );
          })}
          {err("rules") && (
            <p role="alert" className="field-error">
              {err("rules")}
            </p>
          )}
          <Button variant="secondary" size="sm" icon="plus" onClick={addRule}>
            Add a trigger
          </Button>
        </fieldset>
      )}

      {isCustom && (
        <>
          <Textarea
            label="Headers"
            mono
            rows={2}
            value={headers}
            error={err("custom.headers")}
            hint="One per line, Name: value. A value may be {{secret:name}}."
            onChange={(e) => setHeaders(e.target.value)}
          />
          <Secrets
            push={push}
            used={refs}
            names={secrets}
            reload={loadSecrets}
          />
          <Textarea
            label="Payload template (optional)"
            mono
            rows={3}
            value={it.custom?.payload_template ?? ""}
            error={err("custom.payload_template")}
            placeholder='{"text": "{{title}}", "job": "{{job.name}}"}'
            hint="Leave empty to send the default JSON shown below."
            onChange={(e) => setCustom({ payload_template: e.target.value })}
          />
          <CodeBlock title={`payload · ${sample}`} code={preview} copyable />
        </>
      )}

      <div className="gz-hook-actions">
        <Button
          variant="secondary"
          size="sm"
          icon="plug-zap"
          disabled={testing}
          onClick={() => void test()}
        >
          Test connection
        </Button>
        <span className="hint">
          {isCustom
            ? "Sends a sample event."
            : app.status_call
              ? `Reads ${app.status_call}; changes nothing.`
              : ""}
        </span>
        {app.docs && (
          <a href={app.docs} target="_blank" rel="noreferrer noopener">
            {app.label} API docs
          </a>
        )}
      </div>
      {result && (
        <Alert
          tone={result.ok ? "good" : "bad"}
          title={
            result.ok
              ? result.read
                ? `Connected${result.info ? ` · ${result.info}` : ""}`
                : "Sent"
              : "The test failed"
          }
        >
          {result.ok
            ? result.read
              ? "The address and the credentials work."
              : (result.info ?? "A test event was sent.")
            : [
                result.run.response_code
                  ? `HTTP ${result.run.response_code}`
                  : "",
                result.run.error,
              ]
                .filter(Boolean)
                .join(" · ")}
          {result.run.status === "failed" && (
            <Badge tone="bad">{result.run.status}</Badge>
          )}
        </Alert>
      )}
    </SettingsSection>
  );
}
