import { t } from "../i18n/index.ts";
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
import { formatClock } from "../format.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  appOf,
  appSummary,
  localizeField,
  MQTT,
  PROWLARR,
  triggerLabel,
  type AppField,
  type Integration,
  type IntegrationApp,
  type IntegrationList,
  type IntegrationRule,
  type IntegrationTestResult,
  type ProwlarrSync,
} from "./thirdparty.ts";
import {
  headersToText,
  MASK,
  parseHeaders,
  secretRefs,
  type WebhookSecret,
} from "./webhooks.ts";

const METHODS = ["POST", "GET", "PUT"];

/** "Last sync 12:00: 2 added, 1 updated, 0 switched off, 5 unchanged", or that none ran. */
function syncText(s: ProwlarrSync | null): string {
  if (!s || !s.at) return t("settings.prowlarr.sync.never");
  if (!s.ok)
    return t("settings.prowlarr.sync.failedAt", { at: formatClock(s.at) });
  const parts = [
    t("settings.prowlarr.sync.added", { count: s.added }),
    t("settings.prowlarr.sync.updated", { count: s.updated }),
    t("settings.prowlarr.sync.disabled", { count: s.disabled }),
    t("settings.prowlarr.sync.unchanged", { count: s.unchanged }),
  ];
  if (s.skipped_torrent > 0)
    parts.push(
      t("settings.prowlarr.sync.torrent", { count: s.skipped_torrent }),
    );
  return t("settings.prowlarr.sync.last", {
    at: formatClock(s.at),
    summary: parts.join(", "),
  });
}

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
        title: t("settings.thirdPartyEditor.secret.stored", {
          name: name.trim(),
        }),
        body: t("settings.thirdPartyEditor.secret.stored.body", {
          ref: `{{secret:${name.trim()}}}`,
        }),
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
      push({
        tone: "bad",
        title: t("settings.thirdPartyEditor.secret.deleteFailed", { name: n }),
        body: errorText(e),
      });
    }
  }

  return (
    <fieldset className="gz-hook-secrets">
      <legend>{t("settings.thirdPartyEditor.secret.legend")}</legend>
      <p className="hint">
        {t("settings.thirdPartyEditor.secret.hint", {
          ref: "{{secret:name}}",
        })}
      </p>
      {names.length > 0 && (
        <ul className="gz-hook-secrets__list">
          {names.map((s) => (
            <li key={s.name}>
              <span className="gz-chip">{s.name}</span>
              <span className="hint">
                {used.includes(s.name)
                  ? t("settings.thirdPartyEditor.secret.usedHere")
                  : s.used_by > 0
                    ? t("settings.thirdPartyEditor.secret.usedBy", {
                        count: s.used_by,
                      })
                    : t("settings.thirdPartyEditor.secret.unused")}
              </span>
              <IconButton
                icon="trash-2"
                label={t("settings.thirdPartyEditor.secret.deleteAria", {
                  name: s.name,
                })}
                onClick={() => void remove(s.name)}
              />
            </li>
          ))}
        </ul>
      )}
      <div className="gz-hook-secrets__add">
        <Input
          label={t("settings.thirdPartyEditor.secret.name")}
          mono
          size="sm"
          value={name}
          placeholder="jellyfin"
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label={t("settings.thirdPartyEditor.secret.value")}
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
          {t("settings.thirdPartyEditor.secret.store")}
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
            ? t("settings.thirdPartyEditor.field.stored")
            : (f.help ??
              (f.required
                ? undefined
                : t("settings.thirdPartyEditor.field.optional")))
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
      mono={f.type === "url" || f.type === "broker"}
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
  const isMqtt = initial.kind === MQTT;
  const isProwlarr = initial.kind === PROWLARR;
  const [sync, setSync] = useState<ProwlarrSync | null>(null);
  const [syncing, setSyncing] = useState(false);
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

  useEffect(() => {
    if (!isProwlarr || !initial.id) return;
    api<ProwlarrSync>(`/api/v1/integrations/${initial.id}/sync`).then(
      setSync,
      () => undefined,
    );
  }, [isProwlarr, initial.id]);

  async function syncNow() {
    setSyncing(true);
    setError("");
    try {
      setSync(
        await api<ProwlarrSync>(`/api/v1/integrations/${it.id}/sync`, {
          method: "POST",
        }),
      );
    } catch (e) {
      setError(errorText(e));
    } finally {
      setSyncing(false);
    }
  }

  const sample = it.rules[0]?.trigger ?? "job.completed";
  const template = it.custom?.payload_template ?? "";
  useEffect(() => {
    if (!isCustom) return;
    let off = false;
    const timer = setTimeout(() => {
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
      clearTimeout(timer);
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
        title: isNew
          ? t("settings.thirdPartyEditor.added")
          : t("settings.thirdPartyEditor.saved"),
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
      push({
        tone: "good",
        title: t("settings.thirdPartyEditor.deleted", { name: it.name }),
      });
      onDeleted();
    } catch (e) {
      setError(errorText(e));
    }
  }

  const refs = secretRefs(headers);
  const triggerKeys = list.triggers.map((tr) => tr.key);
  return (
    <SettingsSection
      title={
        isNew
          ? t("settings.thirdPartyEditor.title.add", { app: app.label })
          : t("settings.thirdPartyEditor.title.edit", {
              app: app.label,
              name: initial.name,
            })
      }
      description={appSummary(app) || undefined}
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
      {error && (
        <Alert tone="bad" title={t("settings.thirdPartyEditor.saveFailed")}>
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label={t("settings.thirdPartyEditor.name")}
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
              label={t("settings.thirdPartyEditor.method")}
              value={it.custom?.method ?? "POST"}
              options={METHODS}
              error={err("custom.method")}
              hint={
                it.custom?.method === "GET"
                  ? t("settings.thirdPartyEditor.method.get")
                  : undefined
              }
              onChange={(e) =>
                setCustom({
                  method: e.target.value as "POST" | "GET" | "PUT",
                })
              }
            />
            <Input
              label={t("settings.thirdPartyEditor.signing")}
              type="password"
              autoComplete="off"
              value={it.custom?.signing_secret ?? ""}
              error={err("custom.signing_secret")}
              hint={
                it.custom?.signing_secret === MASK
                  ? t("settings.thirdPartyEditor.field.stored")
                  : t("settings.thirdPartyEditor.signing.hint")
              }
              onChange={(e) => setCustom({ signing_secret: e.target.value })}
            />
          </>
        ) : (
          app.fields.map((f) => (
            <FieldInput
              key={f.name}
              f={localizeField(initial.kind, f)}
              value={it.fields[f.name] ?? ""}
              error={err(`fields.${f.name}`)}
              onChange={(v) => setField(f.name, v)}
            />
          ))
        )}
        {!isMqtt && !isProwlarr && (
          <TagInput
            label={t("settings.thirdPartyEditor.categories")}
            mono
            value={it.categories}
            suggestions={categories}
            hint={
              err("categories") ??
              t("settings.thirdPartyEditor.categories.hint")
            }
            onChange={(c) => set({ categories: c })}
          />
        )}
      </div>

      {isMqtt ? (
        <p className="hint">{t("settings.mqtt.editor.hint")}</p>
      ) : isProwlarr ? (
        <>
          <p className="hint">
            {it.fields["mode"] === "search"
              ? t("settings.prowlarr.editor.hint.search")
              : t("settings.prowlarr.editor.hint.sync")}
          </p>
          {!isNew && it.fields["mode"] !== "search" && (
            <div className="gz-hook-actions" data-testid="prowlarr-sync">
              <Button
                variant="secondary"
                size="sm"
                icon="refresh-cw"
                disabled={syncing}
                onClick={() => void syncNow()}
              >
                {t("settings.prowlarr.syncNow")}
              </Button>
              <span className="hint" role="status">
                {syncText(sync)}
              </span>
            </div>
          )}
          {sync && !sync.ok && sync.error && (
            <Alert tone="bad" title={t("settings.prowlarr.syncFailed")}>
              {sync.error}
              {sync.last_ok_at
                ? ` ${t("settings.prowlarr.keptLastGood", { at: formatClock(sync.last_ok_at) })}`
                : ""}
            </Alert>
          )}
        </>
      ) : isCustom ? (
        <TagInput
          label={t("settings.thirdPartyEditor.triggers")}
          value={it.rules.map((r) => r.trigger)}
          suggestions={triggerKeys}
          hint={err("rules")}
          placeholder="job.completed"
          onChange={(keys) =>
            set({
              rules: keys.map((trigger) => ({ trigger, action: "request" })),
            })
          }
        />
      ) : (
        <fieldset className="gz-int-rules">
          <legend>{t("settings.thirdPartyEditor.rules.legend")}</legend>
          {it.rules.length === 0 && (
            <p className="hint">
              {t("settings.thirdPartyEditor.rules.none", { app: app.label })}
            </p>
          )}
          {it.rules.map((r, i) => {
            const act = app.actions.find((a) => a.key === r.action);
            return (
              <div key={i} className="gz-int-rule">
                <Select
                  label={t("settings.thirdPartyEditor.rules.action", {
                    n: i + 1,
                  })}
                  size="sm"
                  value={r.action}
                  options={app.actions.map((a) => ({
                    value: a.key,
                    label: a.label,
                  }))}
                  onChange={(e) => pickAction(i, e.target.value)}
                />
                <Select
                  label={t("settings.thirdPartyEditor.rules.trigger", {
                    n: i + 1,
                  })}
                  size="sm"
                  value={r.trigger}
                  options={(act?.triggers ?? triggerKeys).map((key) => ({
                    value: key,
                    label: triggerLabel(key),
                  }))}
                  onChange={(e) => setRule(i, { trigger: e.target.value })}
                />
                <IconButton
                  icon="trash-2"
                  label={t("settings.thirdPartyEditor.rules.remove", {
                    n: i + 1,
                  })}
                  onClick={() =>
                    set({ rules: it.rules.filter((_, n) => n !== i) })
                  }
                />
                {act && (
                  <p className="hint gz-int-rule__call">
                    {act.help} {t("settings.thirdPartyEditor.rules.calls")}{" "}
                    <code className="gz-mono">{act.call}</code>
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
            {t("settings.thirdPartyEditor.rules.add")}
          </Button>
        </fieldset>
      )}

      {isCustom && (
        <>
          <Textarea
            label={t("settings.thirdPartyEditor.headers")}
            mono
            rows={2}
            value={headers}
            error={err("custom.headers")}
            hint={t("settings.thirdPartyEditor.headers.hint", {
              ref: "{{secret:name}}",
            })}
            onChange={(e) => setHeaders(e.target.value)}
          />
          <Secrets
            push={push}
            used={refs}
            names={secrets}
            reload={loadSecrets}
          />
          <Textarea
            label={t("settings.thirdPartyEditor.payload")}
            mono
            rows={3}
            value={it.custom?.payload_template ?? ""}
            error={err("custom.payload_template")}
            placeholder='{"text": "{{title}}", "job": "{{job.name}}"}'
            hint={t("settings.thirdPartyEditor.payload.hint")}
            onChange={(e) => setCustom({ payload_template: e.target.value })}
          />
          <CodeBlock
            title={t("settings.thirdPartyEditor.payload.title", {
              event: sample,
            })}
            code={preview}
            copyable
          />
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
          {t("settings.thirdPartyEditor.testConnection")}
        </Button>
        <span className="hint">
          {isCustom
            ? t("settings.thirdPartyEditor.test.custom")
            : isMqtt
              ? t("settings.mqtt.test.hint")
              : isProwlarr
                ? t("settings.prowlarr.test.hint")
                : app.status_call
                  ? t("settings.thirdPartyEditor.test.reads", {
                      call: app.status_call,
                    })
                  : ""}
        </span>
        {app.docs && (
          <a href={app.docs} target="_blank" rel="noreferrer noopener">
            {t("settings.thirdPartyEditor.docs", { app: app.label })}
          </a>
        )}
      </div>
      {result && (
        <Alert
          tone={result.ok ? "good" : "bad"}
          title={
            result.ok
              ? result.read
                ? result.info
                  ? t("settings.thirdPartyEditor.result.connectedInfo", {
                      info: result.info,
                    })
                  : t("settings.thirdPartyEditor.result.connected")
                : t("settings.thirdPartyEditor.result.sent")
              : t("settings.thirdPartyEditor.result.failed")
          }
        >
          {result.ok
            ? result.read
              ? t("settings.thirdPartyEditor.result.works")
              : (result.info ?? t("settings.thirdPartyEditor.result.eventSent"))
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
