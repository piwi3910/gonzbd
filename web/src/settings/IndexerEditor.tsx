import { useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  Input,
  Select,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  categoryGroups,
  MASKED,
  searchTypes,
  type Indexer,
  type IndexerCaps,
  type IndexerTest,
} from "./indexers.ts";

/** What a test of the caps found: title, limits and search functions with their parameters. */
export function CapsSummary({ caps }: { caps: IndexerCaps }) {
  return (
    <div className="gz-idx-caps" data-testid="idx-caps">
      <p className="gz-set-note">
        {caps.title
          ? t("settings.indexerEditor.caps.title", { title: caps.title })
          : t("settings.indexerEditor.caps.untitled")}
        {" · "}
        {caps.limit_max > 0
          ? t("settings.indexerEditor.caps.limits", {
              max: formatNumber(caps.limit_max),
              def: formatNumber(caps.limit_default),
            })
          : t("settings.indexerEditor.caps.noLimits")}
        {caps.retention_days
          ? ` · ${t("settings.indexerEditor.caps.retention", { days: formatNumber(caps.retention_days) })}`
          : ""}
      </p>
      <ul
        className="gz-idx-types"
        aria-label={t("settings.indexerEditor.caps.types")}
      >
        {searchTypes(caps).map(({ name, type }) => (
          <li key={name}>
            <b className="gz-mono">{name}</b>{" "}
            {type.available ? (
              type.params.map((p) => (
                <Badge key={p} tone="neutral">
                  {p}
                </Badge>
              ))
            ) : (
              <span className="hint">
                {t("settings.indexerEditor.caps.notAvailable")}
              </span>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}

/** The editor of one indexer: the add form and the edit form. */
export function IndexerEditor({
  indexer,
  push,
  viewer,
  onClose,
  onSaved,
  onDeleted,
  type: pageType,
}: {
  indexer: Indexer | null;
  /** The kind of the page the editor opens on: a new indexer is of it and the kind cannot be changed. */
  type?: Indexer["type"];
  push: Push;
  viewer: boolean;
  onClose: () => void;
  onSaved: (i: Indexer) => void;
  onDeleted: () => void;
}) {
  const isNew = indexer === null;
  /** A Prowlarr integration's sync owns the name, address and key (GONZBD-245). */
  const managed = indexer?.managed === true;
  const [name, setName] = useState(indexer?.name ?? "");
  const [type, setType] = useState<Indexer["type"]>(
    indexer?.type ?? pageType ?? "newznab",
  );
  const [url, setUrl] = useState(indexer?.url ?? "");
  const [key, setKey] = useState(indexer?.api_key ?? "");
  const [hour, setHour] = useState(String(indexer?.limit_hour ?? 0));
  const [day, setDay] = useState(String(indexer?.limit_day ?? 0));
  const [enabled, setEnabled] = useState(indexer?.enabled ?? true);
  const [cats, setCats] = useState<number[]>(indexer?.categories ?? []);
  const [caps, setCaps] = useState<IndexerCaps | null>(indexer?.caps ?? null);
  const [tested, setTested] = useState<{ ok: boolean; text: string } | null>(
    null,
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState(false);

  const body = () => ({
    name,
    type,
    url: url.trim(),
    // The masked key stands for the stored one; an edited field replaces it.
    api_key: key,
    categories: cats,
    limit_hour: Number(hour) || 0,
    limit_day: Number(day) || 0,
    enabled,
  });

  const fieldError = (e: unknown) => {
    if (e instanceof ApiError && e.field)
      setErrors({ [e.field]: e.detail || e.message });
    else setError(errorText(e));
  };

  async function save() {
    setErrors({});
    setError("");
    setBusy(true);
    try {
      const saved = await api<Indexer>(
        isNew ? "/api/v1/indexers" : `/api/v1/indexers/${indexer.id}`,
        { method: isNew ? "POST" : "PUT", body: body() },
      );
      push({
        tone: "good",
        title: isNew
          ? t("settings.indexerEditor.added")
          : t("settings.indexerEditor.saved"),
      });
      if (isNew) {
        // Read the caps once, so the search knows what the indexer can do.
        await api(`/api/v1/indexers/${saved.id}/test`, {
          method: "POST",
        }).catch(() => undefined);
      }
      onSaved(saved);
    } catch (e) {
      fieldError(e);
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    if (!indexer) return;
    try {
      await api(`/api/v1/indexers/${indexer.id}`, { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.indexerEditor.deleted", { name: indexer.name }),
      });
      onDeleted();
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function test() {
    setTested(null);
    setErrors({});
    setError("");
    setBusy(true);
    try {
      const r = await api<IndexerTest>("/api/v1/indexers/test", {
        method: "POST",
        body: { id: indexer?.id ?? "", ...body() },
      });
      if (r.ok && r.caps) {
        setCaps(r.caps);
        setTested({
          ok: true,
          text: t("settings.indexerEditor.test.ok", {
            count: r.caps.categories.length,
          }),
        });
      } else {
        setTested({
          ok: false,
          text: r.error ?? t("settings.indexerEditor.test.failed"),
        });
      }
    } catch (e) {
      fieldError(e);
    } finally {
      setBusy(false);
    }
  }

  function toggleCat(id: number, on: boolean, children: number[] = []) {
    setCats((c) => {
      const rest = c.filter((x) => x !== id && !children.includes(x));
      return on ? [...rest, id].sort((a, b) => a - b) : rest;
    });
  }

  const err = (k: string) => errors[k];
  const groups = caps ? categoryGroups(caps) : [];

  return (
    <SettingsSection
      title={
        isNew
          ? t("settings.indexerEditor.addTitle")
          : t("settings.indexerEditor.editTitle", { name: indexer.name })
      }
      form
      footer={
        <>
          {!isNew &&
            !managed &&
            (confirm ? (
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() => void remove()}
              >
                {t("settings.indexerEditor.deleteConfirm")}
              </Button>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                icon="trash-2"
                disabled={viewer}
                onClick={() => setConfirm(true)}
              >
                {t("common.delete")}
              </Button>
            ))}
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || viewer}
            onClick={() => void save()}
          >
            {t("common.save")}
          </Button>
        </>
      }
    >
      {error && (
        <Alert tone="bad" title={t("settings.indexerEditor.saveFailed")}>
          {error}
        </Alert>
      )}
      {managed && (
        <Alert tone="info" title={t("settings.indexerEditor.managed.title")}>
          {t("settings.indexerEditor.managed.body")}
          {indexer?.disabled_reason
            ? ` ${t("settings.indexerEditor.managed.off", { reason: indexer.disabled_reason })}`
            : ""}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label={t("common.name")}
          value={name}
          disabled={managed}
          error={err("name")}
          placeholder={t("settings.indexerEditor.name.placeholder")}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label={t("settings.indexerEditor.type")}
          value={type}
          disabled={managed || pageType !== undefined}
          options={[
            {
              value: "newznab",
              label: t("settings.indexerEditor.type.newznab"),
            },
            {
              value: "torznab",
              label: t("settings.indexerEditor.type.torznab"),
            },
          ]}
          error={err("type")}
          onChange={(e) => setType(e.target.value as Indexer["type"])}
        />
        <Input
          label={t("settings.indexerEditor.address")}
          mono
          autoComplete="off"
          spellCheck={false}
          placeholder="https://indexer.example/api"
          value={url}
          disabled={managed}
          error={err("url")}
          hint={t("settings.indexerEditor.address.hint")}
          onChange={(e) => setUrl(e.target.value)}
        />
        <Input
          label={t("settings.indexerEditor.apiKey")}
          type="password"
          mono
          autoComplete="off"
          spellCheck={false}
          value={key}
          disabled={managed}
          error={err("api_key")}
          hint={
            key === MASKED
              ? t("settings.indexerEditor.apiKey.hintStored")
              : t("settings.indexerEditor.apiKey.hint")
          }
          onFocus={(e) => {
            if (key === MASKED) e.currentTarget.select();
          }}
          onChange={(e) => setKey(e.target.value)}
        />
        <Input
          label={t("settings.indexerEditor.limitHour")}
          type="number"
          min={0}
          inputMode="numeric"
          value={hour}
          error={err("limit_hour")}
          hint={t("settings.indexerEditor.limit.hint")}
          onChange={(e) => setHour(e.target.value)}
        />
        <Input
          label={t("settings.indexerEditor.limitDay")}
          type="number"
          min={0}
          inputMode="numeric"
          value={day}
          error={err("limit_day")}
          onChange={(e) => setDay(e.target.value)}
        />
      </div>
      <div className="gz-set-switches">
        <Switch
          label={t("common.enabled")}
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
        />
      </div>
      <div className="gz-hook-actions">
        <Button
          variant="secondary"
          size="sm"
          icon="plug-zap"
          disabled={busy || viewer || (isNew && !url.trim())}
          onClick={() => void test()}
        >
          {t("settings.indexerEditor.test")}
        </Button>
        {tested && (
          <span
            className={tested.ok ? "hint" : "gz-set-err"}
            role="status"
            data-testid="idx-test"
          >
            {tested.text}
          </span>
        )}
      </div>
      {caps && <CapsSummary caps={caps} />}
      {groups.length > 0 && (
        <fieldset className="gz-idx-cats">
          <legend>{t("settings.indexerEditor.categories")}</legend>
          <p className="gz-set-note">
            {cats.length === 0
              ? t("settings.indexerEditor.categories.all")
              : t("settings.indexerEditor.categories.some", {
                  count: cats.length,
                })}
          </p>
          <div className="gz-idx-catgrid">
            {groups.map(({ parent, children }) => {
              const whole = cats.includes(parent.id);
              return (
                <div key={parent.id} className="gz-idx-catgroup">
                  <Checkbox
                    label={`${parent.name} (${parent.id})`}
                    checked={whole}
                    onChange={(e) =>
                      toggleCat(
                        parent.id,
                        e.target.checked,
                        children.map((c) => c.id),
                      )
                    }
                  />
                  {children.map((c) => (
                    <Checkbox
                      key={c.id}
                      className="gz-idx-subcat"
                      label={`${c.name.replace(`${parent.name} > `, "")} (${c.id})`}
                      checked={whole || cats.includes(c.id)}
                      disabled={whole}
                      onChange={(e) => toggleCat(c.id, e.target.checked)}
                    />
                  ))}
                </div>
              );
            })}
          </div>
        </fieldset>
      )}
    </SettingsSection>
  );
}
