import {
  useCallback,
  useEffect,
  useId,
  useRef,
  useState,
  type SyntheticEvent,
} from "react";
import { api } from "../api/client.ts";
import type { Category } from "../api/types.ts";
import { POST_PROCESS } from "../add/actions.ts";
import { ConfirmDialog } from "../ui/ConfirmDialog.tsx";
import { errorField, errorText, listFrom, type Outcome } from "./helpers.ts";
import { Field, OutcomeLine, Section } from "./shared.tsx";

const DEFAULT = "*";

interface Draft {
  name: string;
  dir: string;
  priority: string;
  post_process: string;
  isNew: boolean;
}

const emptyDraft: Draft = {
  name: "",
  dir: "",
  priority: "0",
  post_process: "3",
  isNew: true,
};

const path = (name: string) => `/api/v1/categories/${encodeURIComponent(name)}`;

export function CategoriesSection() {
  const [cats, setCats] = useState<Category[] | null>(null);
  const [loadError, setLoadError] = useState("");
  const [draft, setDraft] = useState<Draft | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState("");
  const [busy, setBusy] = useState(false);
  const [deleting, setDeleting] = useState<Category | null>(null);
  const [reassign, setReassign] = useState(DEFAULT);
  const [outcome, setOutcome] = useState<Outcome>(null);
  const addButton = useRef<HTMLButtonElement>(null);
  const nameInput = useRef<HTMLInputElement>(null);
  const formId = useId();

  const load = useCallback(async () => {
    try {
      setCats(
        listFrom<Category>(await api("/api/v1/categories"), "categories"),
      );
      setLoadError("");
    } catch (e) {
      setLoadError(errorText(e));
    }
  }, []);
  useEffect(() => {
    void load();
  }, [load]);

  function open(d: Draft) {
    setDraft(d);
    setErrors({});
    setFormError("");
    setOutcome(null);
  }

  function close() {
    setDraft(null);
    setTimeout(() => addButton.current?.focus(), 0);
  }

  async function save(e: SyntheticEvent) {
    e.preventDefault();
    if (!draft) return;
    const errs: Record<string, string> = {};
    const name = draft.name.trim();
    if (!name)
      errs.name = "Enter a name for the category, such as tv or movies.";
    if (
      draft.isNew &&
      cats?.some((c) => c.name.toLowerCase() === name.toLowerCase())
    )
      errs.name =
        "A category with this name exists. Edit it from the list instead.";
    const priority = Number(draft.priority);
    if (draft.priority.trim() === "" || !Number.isInteger(priority))
      errs.priority = "Enter a whole number, for example 0.";
    setErrors(errs);
    setFormError("");
    if (Object.keys(errs).length > 0) {
      setTimeout(
        () =>
          document.getElementById(`${formId}-${Object.keys(errs)[0]}`)?.focus(),
        0,
      );
      return;
    }
    setBusy(true);
    try {
      await api(path(name), {
        method: "PUT",
        body: {
          dir: draft.dir.trim(),
          priority,
          post_process: Number(draft.post_process),
        },
      });
      setOutcome({ kind: "ok", text: `Category ${name} saved.` });
      close();
      await load();
    } catch (err) {
      const f = errorField(err);
      if (f) setErrors({ [f]: errorText(err) });
      else setFormError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    const c = deleting;
    if (!c) return;
    setBusy(true);
    try {
      const r = await api<{ reassigned: number }>(
        `${path(c.name)}?reassign=${encodeURIComponent(reassign)}`,
        {
          method: "DELETE",
        },
      );
      setDeleting(null);
      setOutcome({
        kind: "ok",
        text:
          r?.reassigned > 0
            ? `Category ${c.name} deleted; ${r.reassigned} job${r.reassigned === 1 ? "" : "s"} moved to ${reassign === DEFAULT ? "the default category" : reassign}.`
            : `Category ${c.name} deleted.`,
      });
      await load();
    } catch (err) {
      setDeleting(null);
      setOutcome({
        kind: "error",
        text: `Could not delete ${c.name}: ${errorText(err)}`,
      });
    } finally {
      setBusy(false);
    }
  }

  useEffect(() => {
    if (draft?.isNew) nameInput.current?.focus();
  }, [draft?.isNew]);

  const others = (cats ?? []).filter((c) => c.name !== deleting?.name);

  return (
    <Section id="categories" title="Categories">
      <p className="hint">
        A category sends finished downloads to its own folder inside the
        complete folder and sets how far they are processed. Sonarr and Radarr
        pick one per download.
      </p>
      {loadError && (
        <p role="alert" className="error-banner">
          {loadError}
        </p>
      )}
      <OutcomeLine outcome={outcome} />
      {cats && (
        <table className="settings-table">
          <caption className="sr-only">Categories</caption>
          <thead>
            <tr>
              <th scope="col">Name</th>
              <th scope="col">Folder</th>
              <th scope="col">Priority</th>
              <th scope="col">Processing</th>
              <th scope="col">Actions</th>
            </tr>
          </thead>
          <tbody>
            {cats.map((c) => (
              <tr key={c.name}>
                <th scope="row">
                  {c.name === DEFAULT ? "Default (*)" : c.name}
                </th>
                <td className="path">{c.dir || "(complete folder)"}</td>
                <td>{c.priority}</td>
                <td>
                  {POST_PROCESS.find((p) => p.value === String(c.post_process))
                    ?.label ?? c.post_process}
                </td>
                <td>
                  <div className="job-actions">
                    <button
                      type="button"
                      aria-label={`Edit category ${c.name}`}
                      onClick={() =>
                        open({
                          name: c.name,
                          dir: c.dir,
                          priority: String(c.priority),
                          post_process: String(c.post_process),
                          isNew: false,
                        })
                      }
                    >
                      Edit
                    </button>
                    {c.name !== DEFAULT && (
                      <button
                        type="button"
                        aria-label={`Delete category ${c.name}`}
                        onClick={() => {
                          setReassign(DEFAULT);
                          setDeleting(c);
                        }}
                      >
                        Delete
                      </button>
                    )}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {!draft && (
        <button
          ref={addButton}
          type="button"
          className="primary"
          onClick={() => open(emptyDraft)}
        >
          Add category
        </button>
      )}
      {draft && (
        <form
          className="panel settings-form"
          onSubmit={(e) => void save(e)}
          aria-label={
            draft.isNew ? "New category" : `Edit category ${draft.name}`
          }
          noValidate
        >
          <h3>
            {draft.isNew
              ? "New category"
              : `Edit ${draft.name === DEFAULT ? "default category" : draft.name}`}
          </h3>
          <div className="form-grid">
            <Field id={`${formId}-name`} label="Name" error={errors.name}>
              {(p) => (
                <input
                  {...p}
                  ref={nameInput}
                  type="text"
                  value={draft.name}
                  disabled={!draft.isNew}
                  onChange={(e) => setDraft({ ...draft, name: e.target.value })}
                />
              )}
            </Field>
            <Field
              id={`${formId}-dir`}
              label="Folder"
              error={errors.dir}
              hint="Inside the complete folder. Leave empty to use the complete folder itself."
            >
              {(p) => (
                <input
                  {...p}
                  type="text"
                  value={draft.dir}
                  onChange={(e) => setDraft({ ...draft, dir: e.target.value })}
                />
              )}
            </Field>
            <Field
              id={`${formId}-priority`}
              label="Priority"
              error={errors.priority}
            >
              {(p) => (
                <input
                  {...p}
                  type="text"
                  inputMode="numeric"
                  value={draft.priority}
                  onChange={(e) =>
                    setDraft({ ...draft, priority: e.target.value })
                  }
                />
              )}
            </Field>
            <Field label="Processing" error={errors.post_process}>
              {(p) => (
                <select
                  {...p}
                  value={draft.post_process}
                  onChange={(e) =>
                    setDraft({ ...draft, post_process: e.target.value })
                  }
                >
                  {POST_PROCESS.map((o) => (
                    <option key={o.value} value={o.value}>
                      {o.label}
                    </option>
                  ))}
                </select>
              )}
            </Field>
          </div>
          {formError && (
            <p role="alert" className="bad-text">
              {formError}
            </p>
          )}
          <div className="form-actions">
            <button type="submit" className="primary" disabled={busy}>
              Save category
            </button>
            <button type="button" onClick={close}>
              Cancel
            </button>
          </div>
        </form>
      )}
      {deleting && (
        <ConfirmDialog
          title={`Delete category ${deleting.name}?`}
          confirmLabel="Delete category"
          busy={busy}
          onCancel={() => setDeleting(null)}
          onConfirm={() => void remove()}
        >
          <p>
            Downloads already finished are not touched. Queued or active
            downloads in this category move to:
          </p>
          <div className="field">
            <label htmlFor={`${formId}-reassign`}>
              Move queued downloads to
            </label>
            <select
              id={`${formId}-reassign`}
              value={reassign}
              onChange={(e) => setReassign(e.target.value)}
            >
              <option value={DEFAULT}>Default category</option>
              {others
                .filter((c) => c.name !== DEFAULT)
                .map((c) => (
                  <option key={c.name} value={c.name}>
                    {c.name}
                  </option>
                ))}
            </select>
          </div>
        </ConfirmDialog>
      )}
    </Section>
  );
}
