import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Category, Job } from "../api/types.ts";
import { Button, Input, Modal, Select } from "../ds/index.ts";
import { PRIORITIES } from "../queue/actions.ts";
import { patchJob, type JobEdit } from "./api.ts";
import { PathInput } from "../ui/PathInput.tsx";

/** "Pause for" choices; the value is minutes, "" leaves the pause as it is. */
const PAUSES = [
  { value: "", label: "No change" },
  { value: "30", label: "30 minutes" },
  { value: "60", label: "1 hour" },
  { value: "240", label: "4 hours" },
  { value: "720", label: "12 hours" },
];

const DEFAULT_CATEGORY = "*";

/** Edit the job's name, category, destination, priority and a timed pause. */
export function EditDialog({
  job,
  outputDir,
  pausedUntil,
  canPause,
  onClose,
  onSaved,
}: {
  job: Job;
  outputDir: string;
  /** Set when the job is paused by a timer, which can then be cleared. */
  pausedUntil?: string;
  canPause: boolean;
  onClose: () => void;
  onSaved: (message: string) => Promise<void> | void;
}) {
  const [name, setName] = useState(job.name);
  const [category, setCategory] = useState(job.category || DEFAULT_CATEGORY);
  const [dir, setDir] = useState(outputDir);
  const [priority, setPriority] = useState(String(job.priority));
  const [pause, setPause] = useState("");
  const [cats, setCats] = useState<Category[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [field, setField] = useState("");

  useEffect(() => {
    let alive = true;
    api<{ categories: Category[] }>("/api/v1/categories").then(
      (c) => alive && setCats(c.categories ?? []),
      () => undefined,
    );
    return () => {
      alive = false;
    };
  }, []);

  async function save() {
    const edit: JobEdit = {};
    if (name.trim() !== job.name) edit.name = name.trim();
    if (category !== (job.category || DEFAULT_CATEGORY))
      edit.category = category;
    if (dir.trim() !== outputDir) edit.output_dir = dir.trim();
    if (Number(priority) !== job.priority) edit.priority = Number(priority);
    if (pause === "clear") edit.paused_until = null;
    else if (pause)
      edit.paused_until = new Date(
        Date.now() + Number(pause) * 60_000,
      ).toISOString();
    if (Object.keys(edit).length === 0) {
      onClose();
      return;
    }
    setBusy(true);
    setError("");
    setField("");
    try {
      await patchJob(job.id, edit);
      await onSaved("Saved the changes to the job");
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not save");
      if (e instanceof ApiError) {
        setField(e.field);
        if (e.detail) setError(`${e.message}: ${e.detail}`);
      }
    } finally {
      setBusy(false);
    }
  }

  const catOptions = (cats.length ? cats : [{ name: DEFAULT_CATEGORY }]).map(
    (c) => ({
      value: c.name,
      label: c.name === DEFAULT_CATEGORY ? "Default" : c.name,
    }),
  );
  if (!catOptions.some((o) => o.value === category))
    catOptions.push({ value: category, label: category });
  const pauseOptions = pausedUntil
    ? [...PAUSES, { value: "clear", label: "Clear the timer" }]
    : PAUSES;
  const err = (f: string) => (field === f ? error : undefined);

  return (
    <Modal
      title="Edit job"
      description="Changes apply to the queue entry; files already downloaded stay where they are."
      onClose={onClose}
      width={480}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="primary"
            size="sm"
            disabled={busy || name.trim() === ""}
            onClick={() => void save()}
          >
            Save changes
          </Button>
        </>
      }
    >
      <div className="gz-job-form">
        <Input
          label="Name"
          value={name}
          error={err("name")}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label="Category"
          value={category}
          options={catOptions}
          error={err("category")}
          onChange={(e) => setCategory(e.target.value)}
        />
        <PathInput
          label="Output directory"
          mono
          value={dir}
          hint="Relative to the complete directory"
          error={err("output_dir")}
          onChange={(e) => setDir(e.target.value)}
        />
        <Select
          label="Priority"
          value={priority}
          options={PRIORITIES.map((p) => ({
            value: String(p.value),
            label: p.label,
          }))}
          onChange={(e) => setPriority(e.target.value)}
        />
        {canPause && (
          <Select
            label="Pause this job for"
            value={pause}
            options={pauseOptions}
            error={err("paused_until")}
            onChange={(e) => setPause(e.target.value)}
          />
        )}
        {error && !field && (
          <p role="alert" className="gz-job-error">
            {error}
          </p>
        )}
      </div>
    </Modal>
  );
}
