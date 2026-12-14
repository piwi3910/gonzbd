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
  const catName = (c: string) => (c === "*" ? "Default" : c);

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
      setErrors({ categories: "Choose a category, or all categories" });
      return;
    }
    if (!allTypes && types.length === 0) {
      setErrors({ types: "Choose a kind of release, or every kind" });
      return;
    }
    setBusy(true);
    try {
      const saved = await api<Sorter>(
        isNew ? "/api/v1/sorters" : `/api/v1/sorters/${sorter.id}`,
        { method: isNew ? "POST" : "PUT", body: body() },
      );
      push({ tone: "good", title: isNew ? "Sorter added" : "Sorter saved" });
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
        title: `${sorter.name} deleted`,
        body: "Files that were sorted stay where they are.",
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
      title={isNew ? "Add sorter" : `Edit sorter · ${sorter.name}`}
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
                Delete the sorter
              </Button>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                icon="trash-2"
                disabled={viewer}
                onClick={() => setConfirm(true)}
              >
                Delete
              </Button>
            ))}
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || viewer}
            onClick={() => void save()}
          >
            Save
          </Button>
        </>
      }
    >
      {error && (
        <Alert tone="bad" title="Could not save the sorter">
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label="Name"
          value={name}
          error={errors.name}
          placeholder="TV shows"
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label="Format"
          mono
          autoComplete="off"
          spellCheck={false}
          placeholder={EXAMPLE_FORMAT}
          value={format}
          error={errors.format}
          hint="The path below the category's folder. End it in .%ext to rename the largest file; otherwise the files only move into the folders."
          onChange={(e) => setFormat(e.target.value)}
        />
        <Input
          label="Rename files of at least (MB)"
          type="number"
          min={0}
          value={minMb}
          error={errors.min_size}
          hint="Smaller files are moved, never renamed"
          onChange={(e) => setMinMb(e.target.value)}
        />
        <Input
          label="Label for multi-part files"
          mono
          autoComplete="off"
          value={label}
          error={errors.multipart_label}
          placeholder=" - CD%1"
          hint="Added to the name of each part, %1 is its number"
          onChange={(e) => setLabel(e.target.value)}
        />
      </div>
      <div className="gz-sort-choice">
        <fieldset className="gz-sort-set">
          <legend>Categories</legend>
          <Checkbox
            label="Every category"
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
          <legend>Kinds of release</legend>
          <Checkbox
            label="Every kind"
            checked={allTypes}
            onChange={(e) => setAllTypes(e.target.checked)}
          />
          {!allTypes &&
            TYPES.map((t) => (
              <Checkbox
                key={t.value}
                label={t.label}
                hint={t.hint}
                checked={types.includes(t.value)}
                onChange={(e) =>
                  setTypes(toggle(types, t.value, e.target.checked))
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
          label="Enabled"
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
        />
        <Switch
          label="Also sort jobs added through the API"
          checked={includeApi}
          onChange={(e) => setIncludeApi(e.target.checked)}
        />
        <p className="gz-set-note">
          Off, a job that another app adds through the SABnzbd API or the native
          API is left as it is. A job added here, from the watched folder or
          from a feed is always sorted when a sorter fits.
        </p>
      </div>
    </SettingsSection>
  );
}
