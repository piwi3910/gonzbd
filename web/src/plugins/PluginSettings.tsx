import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import {
  Alert,
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
  Textarea,
} from "../ds/index.ts";
import { t, useLanguage } from "../i18n/index.ts";
import { LoadState, type Push } from "../settings/common.tsx";
import { errorField, errorText } from "../settings/helpers.ts";
import { useLoad } from "../settings/hooks.ts";
import {
  pick,
  type PluginInfo,
  type PluginSettingsView,
  type SettingsField,
} from "./model.ts";

type Draft = Record<string, unknown>;

const asList = (v: unknown): string => (Array.isArray(v) ? v.join("\n") : "");
const parseList = (s: string): string[] =>
  s
    .split("\n")
    .map((l) => l.trim())
    .filter(Boolean);

/** The checks the server makes again; they only spare a round trip. */
function check(f: SettingsField, v: unknown, hasSecret: boolean): string {
  switch (f.type) {
    case "secret":
      return f.required && !hasSecret && !v
        ? t("plugins.settings.error.required")
        : "";
    case "text": {
      const s = typeof v === "string" ? v : "";
      if (f.required && s.trim() === "")
        return t("plugins.settings.error.required");
      if (f.max_length && s.length > f.max_length)
        return t("plugins.settings.error.tooLong", { max: f.max_length });
      if (s && f.pattern && !new RegExp(`^(?:${f.pattern})$`).test(s))
        return t("plugins.settings.error.pattern");
      return "";
    }
    case "number": {
      if (typeof v !== "number" || Number.isNaN(v))
        return t("plugins.settings.error.number");
      if (f.integer && !Number.isInteger(v))
        return t("plugins.settings.error.whole");
      if (f.min !== undefined && v < f.min)
        return t("plugins.settings.error.min", { min: f.min });
      if (f.max !== undefined && v > f.max)
        return t("plugins.settings.error.max", { max: f.max });
      return "";
    }
    case "select":
      return f.required && !v ? t("plugins.settings.error.required") : "";
    case "list": {
      const n = Array.isArray(v) ? v.length : 0;
      if (f.required && n === 0) return t("plugins.settings.error.required");
      const max = f.max_items ?? 50;
      return n > max ? t("plugins.settings.error.items", { max }) : "";
    }
    default:
      return "";
  }
}

/**
 * The settings pane of one plugin: its manifest's form, drawn with gonzbd's own components (a plugin cannot
 * put its own code here) and saved to the plugin's storage. A secret is never shown again: the field says
 * that one is set, and typing replaces it.
 */
export function PluginSettings({
  plugin,
  push,
}: {
  plugin: PluginInfo;
  push: Push;
}) {
  const lang = useLanguage();
  const fields = plugin.settings?.fields ?? [];
  const load = useLoad<PluginSettingsView>(
    `/api/v1/plugins/${encodeURIComponent(plugin.id)}/settings`,
  );
  const data = load.data;
  const [draft, setDraft] = useState<Draft>({});
  const [secrets, setSecrets] = useState<Record<string, string>>({});
  const [cleared, setCleared] = useState<Set<string>>(new Set());
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  // What was typed in a list field, so a new line can be started: the list is made from it.
  const [lines, setLines] = useState<Record<string, string>>({});
  const edited = useRef(false);

  useEffect(() => {
    if (!data || edited.current) return;
    setDraft({ ...data.values });
  }, [data]);

  if (!data)
    return (
      <LoadState
        loading={load.loading}
        error={load.error}
        onRetry={load.reload}
        what={t("plugins.settings.what", { plugin: plugin.name })}
      />
    );

  const isSet = (k: string) => data.secrets_set.includes(k) && !cleared.has(k);
  const touch = () => {
    edited.current = true;
  };
  const setField = (k: string, v: unknown) => {
    touch();
    setDraft((d) => ({ ...d, [k]: v }));
    setErrors((e) => ({ ...e, [k]: "" }));
  };

  async function save() {
    const next: Record<string, string> = {};
    const body: Record<string, unknown> = {};
    for (const f of fields) {
      if (f.type === "secret") {
        const typed = secrets[f.key] ?? "";
        const msg = check(f, typed, isSet(f.key));
        if (msg) next[f.key] = msg;
        else if (typed) body[f.key] = typed;
        else if (cleared.has(f.key) && data!.secrets_set.includes(f.key))
          body[f.key] = null;
        continue;
      }
      const cur = draft[f.key];
      const msg = check(f, cur, true);
      if (msg) next[f.key] = msg;
      else if (JSON.stringify(cur) !== JSON.stringify(data!.values[f.key]))
        body[f.key] = cur === undefined ? null : cur;
    }
    setErrors(next);
    if (Object.values(next).some(Boolean)) return;
    if (Object.keys(body).length === 0) {
      push({ tone: "good", title: t("plugins.settings.nothingToSave") });
      return;
    }
    setBusy(true);
    try {
      const view = await api<PluginSettingsView>(
        `/api/v1/plugins/${encodeURIComponent(plugin.id)}/settings`,
        { method: "PUT", body: { values: body } },
      );
      edited.current = false;
      load.set(view);
      setDraft({ ...view.values });
      setSecrets({});
      setLines({});
      setCleared(new Set());
      push({ tone: "good", title: t("plugins.settings.saved") });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    } finally {
      setBusy(false);
    }
  }

  function control(f: SettingsField) {
    const label = pick(f.label, lang);
    const err = errors[f.key] || undefined;
    const v = draft[f.key];
    switch (f.type) {
      case "text":
        return (
          <div className="gz-set-w--path">
            <Input
              size="sm"
              aria-label={label}
              placeholder={f.placeholder}
              value={typeof v === "string" ? v : ""}
              error={err}
              onChange={(e) => setField(f.key, e.target.value)}
            />
          </div>
        );
      case "secret":
        return (
          <div className="gz-set-w--path">
            <div className="gz-plugin-set__secret">
              <Input
                size="sm"
                type="password"
                autoComplete="new-password"
                aria-label={label}
                placeholder={
                  isSet(f.key)
                    ? t("plugins.settings.secretSet")
                    : (f.placeholder ?? "")
                }
                value={secrets[f.key] ?? ""}
                error={err}
                onChange={(e) => {
                  touch();
                  setSecrets((s) => ({ ...s, [f.key]: e.target.value }));
                  setErrors((x) => ({ ...x, [f.key]: "" }));
                }}
              />
              {isSet(f.key) && !f.required && (
                <Button
                  size="sm"
                  variant="secondary"
                  onClick={() => {
                    touch();
                    setCleared((c) => new Set(c).add(f.key));
                    setSecrets((s) => ({ ...s, [f.key]: "" }));
                  }}
                >
                  {t("plugins.settings.clearSecret")}
                </Button>
              )}
            </div>
          </div>
        );
      case "number":
        return (
          <div className="gz-set-w gz-set-w--120">
            <Input
              size="sm"
              type="number"
              aria-label={label}
              min={f.min}
              max={f.max}
              step={f.integer ? 1 : "any"}
              value={typeof v === "number" ? String(v) : ""}
              error={err}
              onChange={(e) =>
                setField(
                  f.key,
                  e.target.value === "" ? undefined : Number(e.target.value),
                )
              }
            />
          </div>
        );
      case "boolean":
        return (
          <Switch
            checked={v === true}
            aria-label={label}
            onChange={(e) => setField(f.key, e.target.checked)}
          />
        );
      case "select":
        return (
          <div className="gz-set-w gz-set-w--240">
            <Select
              size="sm"
              aria-label={label}
              value={typeof v === "string" ? v : ""}
              error={err}
              options={[
                ...(f.required && v
                  ? []
                  : [{ value: "", label: t("plugins.settings.none") }]),
                ...(f.options ?? []).map((o) => ({
                  value: o.value,
                  label: pick(o.label, lang),
                })),
              ]}
              onChange={(e) => setField(f.key, e.target.value)}
            />
          </div>
        );
      case "list":
        return (
          <div className="gz-set-w--path">
            <Textarea
              mono
              rows={4}
              aria-label={label}
              placeholder={t("plugins.settings.listHint")}
              value={lines[f.key] ?? asList(v)}
              error={err}
              onChange={(e) => {
                setLines((l) => ({ ...l, [f.key]: e.target.value }));
                setField(f.key, parseList(e.target.value));
              }}
            />
          </div>
        );
    }
  }

  return (
    <>
      {plugin.state !== "enabled" && (
        <div className="gz-plugin-set__off">
          <Alert tone="info" title={t("plugins.settings.off.title")}>
            {t("plugins.settings.off.body", { plugin: plugin.name })}
          </Alert>
        </div>
      )}
      <SettingsSection
        title={plugin.name}
        description={plugin.description || t("plugins.settings.defaultSub")}
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() => void save()}
          >
            {t("plugins.settings.save")}
          </Button>
        }
        footerNote={t("plugins.settings.footerNote", { plugin: plugin.name })}
      >
        {fields.map((f) => (
          <SettingsRow
            key={f.key}
            label={pick(f.label, lang) + (f.required ? " *" : "")}
            description={pick(f.help, lang) || undefined}
          >
            {control(f)}
          </SettingsRow>
        ))}
      </SettingsSection>
    </>
  );
}
