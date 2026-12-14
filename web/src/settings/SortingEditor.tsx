import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Button,
  Checkbox,
  Input,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  DEFAULT_MIN_MB,
  EXAMPLE_FORMAT,
  TYPES,
  type SortType,
  type Sorter,
} from "./sorting.ts";

const MIB = 1024 * 1024;

/** The editor of one sorter: the add form and the edit form. */
export function SortingEditor({
  sorter,
  push,
  viewer,
  onDraft,
  onClose,
  onSaved,
  onDeleted,
}: {
  sorter: Sorter | null;
  push: Push;
  viewer: boolean;
  /** Reports the format as it is typed, for the preview below. */
  onDraft: (format: string | null, label: string) => void;
  onClose: () => void;
  onSaved: (s: Sorter) => void;
  onDeleted: () => void;
}) {
  const isNew = sorter === null;
  const [name, setName] = useState(sorter?.name ?? "");
  const [format, setFormat] = useState(sorter?.format ?? "");
  const [allCats, setAllCats] = useState(
    sorter ? sorter.categories.length === 0 : true,
  );
  const [cats, setCats] = useState<string[]>(sorter?.categories ?? []);
  const [allTypes, setAllTypes] = useState(
    sorter ? sorter.types.length === 0 : false,
  );
  const [types, setTypes] = useState<SortType[]>(
    sorter ? sorter.types : ["tv"],
  );
  const [minMb, setMinMb] = useState(
    String(sorter ? Math.round(sorter.min_size / MIB) : DEFAULT_MIN_MB),
  );
  const [label, setLabel] = useState(sorter?.multipart_label ?? "");
  const [enabled, setEnabled] = useState(sorter?.enabled ?? true);
  const [includeApi, setIncludeApi] = useState(sorter?.include_api ?? false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [known, setKnown] = useState<string[]>([]);

  useEffect(() => {
    api<{ categories: { name: string }[] }>("/api/v1/categories").then(
      (r) => setKnown(r.categories.map((c) => c.name)),
      () => undefined,
    );
  }, []);
  useEffect(() => {
    onDraft(format, label);
  }, [format, label, onDraft]);
  useEffect(() => () => onDraft(null, ""), [onDraft]);

  // The default category is called "*" by the API.
  const options = [
    ...new Set([...known, ...cats.filter((c) => !known.includes(c))]),
  ];
  const catName = (c: string) =>
    c === "*" ? t("settings.sorting.defaultCategory") : c;

  const body = () => ({
    name,
    format,
    enabled,
    categories: allCats ? [] : cats,
    types: allTypes ? [] : types,
    min_size: Math.max(0, Math.round(Number(minMb) || 0)) * MIB,
    multipart_label: label,
    include_api: includeApi,
  });

  async function save() {
    setErrors({});
    setError("");
    if (!allCats && cats.length === 0) {
      setErrors({ categories: t("settings.sorting.editor.needCategory") });
      return;
    }
    if (!allTypes && types.length === 0) {
      setErrors({ types: t("settings.sorting.editor.needKind") });
      return;
    }
    setBusy(true);
    try {
      const saved = await api<Sorter>(
        isNew ? "/api/v1/sorters" : `/api/v1/sorters/${sorter.id}`,
        { method: isNew ? "POST" : "PUT", body: body() },
      );
      push({
        tone: "good",
        title: t(
          isNew
            ? "settings.sorting.editor.added"
            : "settings.sorting.editor.saved",
        ),
      });
      onSaved(saved);
    } catch (e) {
      if (e instanceof ApiError && e.field)
        setErrors({ [e.field]: e.detail || e.message });
      else setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    if (!sorter) return;
    try {
      await api(`/api/v1/sorters/${sorter.id}`, { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.sorting.editor.deleted", { name: sorter.name }),
        body: t("settings.sorting.editor.deleted.body"),
      });
      onDeleted();
    } catch (e) {
      setError(errorText(e));
    }
  }

  const toggle = <T extends string>(l: T[], v: T, on: boolean): T[] =>
    on ? [...l.filter((x) => x !== v), v] : l.filter((x) => x !== v);

  return (
    <SettingsSection
      title={
        isNew
          ? t("settings.sorting.editor.addTitle")
          : t("settings.sorting.editor.editTitle", { name: sorter.name })
      }
      form
      footer={
        <>
          {!isNew &&
            (confirm ? (
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() => void remove()}
              >
                {t("settings.sorting.editor.deleteConfirm")}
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
        <Alert tone="bad" title={t("settings.sorting.editor.saveFailed")}>
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label={t("common.name")}
          value={name}
          error={errors.name}
          placeholder={t("settings.sorting.editor.namePlaceholder")}
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label={t("settings.sorting.editor.format")}
          mono
          autoComplete="off"
          spellCheck={false}
          placeholder={EXAMPLE_FORMAT}
          value={format}
          error={errors.format}
          hint={t("settings.sorting.editor.format.hint")}
          onChange={(e) => setFormat(e.target.value)}
        />
        <Input
          label={t("settings.sorting.editor.minSize")}
          type="number"
          min={0}
          value={minMb}
          error={errors.min_size}
          hint={t("settings.sorting.editor.minSize.hint")}
          onChange={(e) => setMinMb(e.target.value)}
        />
        <Input
          label={t("settings.sorting.editor.label")}
          mono
          autoComplete="off"
          value={label}
          error={errors.multipart_label}
          placeholder=" - CD%1"
          hint={t("settings.sorting.editor.label.hint")}
          onChange={(e) => setLabel(e.target.value)}
        />
      </div>
      <div className="gz-sort-choice">
        <fieldset className="gz-sort-set">
          <legend>{t("settings.sorting.col.categories")}</legend>
          <Checkbox
            label={t("settings.sorting.everyCategory")}
            checked={allCats}
            onChange={(e) => setAllCats(e.target.checked)}
          />
          {!allCats &&
            options.map((c) => (
              <Checkbox
                key={c}
                label={catName(c)}
                checked={cats.includes(c)}
                onChange={(e) => setCats(toggle(cats, c, e.target.checked))}
              />
            ))}
          {errors.categories && (
            <span className="gz-set-err" role="alert">
              {errors.categories}
            </span>
          )}
        </fieldset>
        <fieldset className="gz-sort-set">
          <legend>{t("settings.sorting.editor.kinds")}</legend>
          <Checkbox
            label={t("settings.sorting.everyKind")}
            checked={allTypes}
            onChange={(e) => setAllTypes(e.target.checked)}
          />
          {!allTypes &&
            TYPES.map((kind) => (
              <Checkbox
                key={kind.value}
                label={kind.label}
                hint={kind.hint}
                checked={types.includes(kind.value)}
                onChange={(e) =>
                  setTypes(toggle(types, kind.value, e.target.checked))
                }
              />
            ))}
          {errors.types && (
            <span className="gz-set-err" role="alert">
              {errors.types}
            </span>
          )}
        </fieldset>
      </div>
      <div className="gz-set-switches">
        <Switch
          label={t("common.enabled")}
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
        />
        <Switch
          label={t("settings.sorting.editor.includeApi")}
          checked={includeApi}
          onChange={(e) => setIncludeApi(e.target.checked)}
        />
        <p className="gz-set-note">
          {t("settings.sorting.editor.includeApi.note")}
        </p>
      </div>
    </SettingsSection>
  );
}
