import {
  useEffect,
  useId,
  useRef,
  useState,
  type ChangeEvent,
  type DragEvent,
} from "react";
import { ApiError } from "../api/client.ts";
import type { Category } from "../api/types.ts";
import { formatBytes } from "../format.ts";
import { PRIORITIES } from "../queue/actions.ts";
import {
  emptyOptions,
  fetchCategories,
  POST_PROCESS,
  submitNzb,
  type AddOptions,
} from "./actions.ts";

type Status = "pending" | "uploading" | "added" | "rejected" | "duplicate";

interface Entry {
  id: number;
  file: File;
  status: Status;
  /** Why the file was rejected, in the server's words. */
  reason: string;
}

/** The server's explanation of a refusal: its headline plus the detail, when there is one. */
function describeError(e: unknown): string {
  if (e instanceof ApiError)
    return e.detail ? `${e.message}: ${e.detail}` : e.message;
  return e instanceof Error ? e.message : "Something went wrong";
}

const STATUS_LABEL: Record<Status, string> = {
  pending: "Ready to add",
  uploading: "Adding...",
  added: "Added to the queue",
  rejected: "Rejected",
  duplicate: "Already in your queue or history",
};

let nextId = 1;

export function Add() {
  const [entries, setEntries] = useState<Entry[]>([]);
  const [options, setOptions] = useState<AddOptions>(emptyOptions);
  const [categories, setCategories] = useState<Category[]>([]);
  const [busy, setBusy] = useState(false);
  const [dragging, setDragging] = useState(false);
  const [summary, setSummary] = useState("");
  const input = useRef<HTMLInputElement>(null);
  const ids = { cat: useId(), prio: useId(), pw: useId(), pp: useId() };

  useEffect(() => {
    // Without the categories endpoint the form still works, with no category to pick.
    fetchCategories().then(
      (c) => setCategories(c ?? []),
      () => undefined,
    );
  }, []);

  const patch = (id: number, p: Partial<Entry>) =>
    setEntries((es) => es.map((e) => (e.id === id ? { ...e, ...p } : e)));

  function addFiles(files: File[]) {
    if (files.length === 0) return;
    setSummary("");
    setEntries((es) => [
      ...es,
      ...files.map((file): Entry =>
        // An empty file cannot be an NZB; say so without a round trip.
        file.size === 0
          ? {
              id: nextId++,
              file,
              status: "rejected",
              reason: "The file is empty",
            }
          : { id: nextId++, file, status: "pending", reason: "" },
      ),
    ]);
  }

  function onPick(e: ChangeEvent<HTMLInputElement>) {
    addFiles([...(e.target.files ?? [])]);
    e.target.value = "";
  }

  function onDrop(e: DragEvent) {
    e.preventDefault();
    setDragging(false);
    addFiles([...e.dataTransfer.files]);
  }

  async function send(entry: Entry, allowDuplicate: boolean): Promise<Status> {
    patch(entry.id, { status: "uploading", reason: "" });
    try {
      await submitNzb(entry.file, options, allowDuplicate);
      patch(entry.id, { status: "added" });
      return "added";
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) {
        patch(entry.id, { status: "duplicate", reason: describeError(e) });
        return "duplicate";
      }
      patch(entry.id, { status: "rejected", reason: describeError(e) });
      return "rejected";
    }
  }

  async function addAll() {
    const todo = entries.filter((e) => e.status === "pending");
    if (todo.length === 0) return;
    setBusy(true);
    setSummary("");
    const results: Status[] = [];
    for (const e of todo) results.push(await send(e, false));
    setBusy(false);
    const added = results.filter((r) => r === "added").length;
    const problems = results.length - added;
    setSummary(
      `Added ${added} of ${results.length} file${results.length === 1 ? "" : "s"}.` +
        (problems > 0
          ? ` ${problems} need${problems === 1 ? "s" : ""} your attention.`
          : ""),
    );
  }

  async function addAnyway(entry: Entry) {
    setBusy(true);
    const r = await send(entry, true);
    setBusy(false);
    setSummary(r === "added" ? `Added ${entry.file.name} again.` : "");
  }

  const pending = entries.filter((e) => e.status === "pending").length;
  const done = entries.filter((e) => e.status === "added").length;
  const set =
    (k: keyof AddOptions) =>
    (e: ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
      setOptions((o) => ({ ...o, [k]: e.target.value }));

  return (
    <>
      <div className="page-head">
        <h1>Add NZBs</h1>
      </div>

      <section aria-labelledby="files-h">
        <h2 id="files-h">Files</h2>
        <div
          className={`dropzone${dragging ? " over" : ""}`}
          onDragOver={(e) => {
            e.preventDefault();
            setDragging(true);
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={onDrop}
          data-testid="dropzone"
        >
          <p>Drop NZB files here, or</p>
          <input
            ref={input}
            type="file"
            accept=".nzb,.gz,.zip,.bz2,application/x-nzb,text/xml"
            multiple
            hidden
            onChange={onPick}
            aria-label="NZB files"
          />
          <button
            type="button"
            className="primary"
            onClick={() => input.current?.click()}
          >
            Choose files
          </button>
        </div>
      </section>

      <section aria-labelledby="opts-h">
        <h2 id="opts-h">Options for these files</h2>
        <div className="add-options">
          <div className="field">
            <label htmlFor={ids.cat}>Category</label>
            <select
              id={ids.cat}
              value={options.category}
              onChange={set("category")}
            >
              <option value="">No category</option>
              {categories.map((c) => (
                <option key={c.name} value={c.name}>
                  {c.name}
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label htmlFor={ids.prio}>Priority</label>
            <select
              id={ids.prio}
              value={options.priority}
              onChange={set("priority")}
            >
              <option value="">Default</option>
              {PRIORITIES.map((p) => (
                <option key={p.value} value={String(p.value)}>
                  {p.label}
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label htmlFor={ids.pp}>Post-processing</label>
            <select
              id={ids.pp}
              value={options.postProcess}
              onChange={set("postProcess")}
            >
              <option value="">Default</option>
              {POST_PROCESS.map((p) => (
                <option key={p.value} value={p.value}>
                  {p.label}
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label htmlFor={ids.pw}>Archive password</label>
            <input
              id={ids.pw}
              type="password"
              autoComplete="off"
              value={options.password}
              onChange={set("password")}
            />
          </div>
        </div>
      </section>

      {entries.length > 0 && (
        <section aria-labelledby="list-h">
          <h2 id="list-h">
            Selected files <span className="muted count">{entries.length}</span>
          </h2>
          <ul className="rows" aria-label="Selected files">
            {entries.map((e) => (
              <li
                key={e.id}
                className={`job${e.status === "rejected" ? " problem" : ""}`}
              >
                <div className="job-main">
                  <h3 className="job-name">{e.file.name}</h3>
                  <span className="muted">{formatBytes(e.file.size)}</span>
                  <span
                    className={`badge${e.status === "rejected" || e.status === "duplicate" ? " bad" : ""}`}
                  >
                    {STATUS_LABEL[e.status]}
                  </span>
                </div>
                {e.reason && (
                  <p
                    className="explanation"
                    role={e.status === "rejected" ? "alert" : undefined}
                  >
                    {e.reason}
                  </p>
                )}
                <div className="job-actions">
                  {e.status === "duplicate" && (
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => void addAnyway(e)}
                    >
                      Add anyway<span className="sr-only">: {e.file.name}</span>
                    </button>
                  )}
                  {e.status !== "uploading" && (
                    <button
                      type="button"
                      disabled={busy && e.status === "pending"}
                      onClick={() =>
                        setEntries((es) => es.filter((x) => x.id !== e.id))
                      }
                    >
                      Remove<span className="sr-only"> {e.file.name}</span>
                    </button>
                  )}
                </div>
              </li>
            ))}
          </ul>
          <div className="form-actions">
            <button
              type="button"
              className="primary"
              disabled={busy || pending === 0}
              onClick={() => void addAll()}
            >
              {pending === 0
                ? "Add to queue"
                : `Add ${pending} file${pending === 1 ? "" : "s"} to queue`}
            </button>
            {done > 0 && (
              <button
                type="button"
                disabled={busy}
                onClick={() =>
                  setEntries((es) => es.filter((x) => x.status !== "added"))
                }
              >
                Clear added files
              </button>
            )}
          </div>
        </section>
      )}
      <p role="status" className="notice">
        {summary}
      </p>
    </>
  );
}
