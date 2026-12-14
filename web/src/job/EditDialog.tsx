import { t } from "../i18n/index.ts";
import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Category, Job } from "../api/types.ts";
import { Button, Input, Modal, Select } from "../ds/index.ts";
import { PRIORITIES } from "../queue/actions.ts";
import { patchJob, type JobEdit } from "./api.ts";
import { PathInput } from "../ui/PathInput.tsx";

/** "Pause for" choices; the value is minutes, "" leaves the pause as it is. */
const pauses = () => [
  { value: "", label: t("job.edit.pause.none") },
  { value: "30", label: t("job.edit.pause.minutes", { n: 30 }) },
  { value: "60", label: t("job.edit.pause.hours", { n: 1 }) },
  { value: "240", label: t("job.edit.pause.hours", { n: 4 }) },
  { value: "720", label: t("job.edit.pause.hours", { n: 12 }) },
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
      await onSaved(t("job.edit.saved"));
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : t("common.couldNotSave"));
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
      label:
        c.name === DEFAULT_CATEGORY ? t("job.edit.defaultCategory") : c.name,
    }),
  );
  if (!catOptions.some((o) => o.value === category))
    catOptions.push({ value: category, label: category });
  const pauseOptions = pausedUntil
    ? [...pauses(), { value: "clear", label: t("job.edit.pause.clear") }]
    : pauses();
  const err = (f: string) => (field === f ? error : undefined);

  return (
    <Modal
      title={t("job.edit.title")}
      description={t("job.edit.description")}
      onClose={onClose}
      width={480}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            variant="primary"
            size="sm"
            disabled={busy || name.trim() === ""}
            onClick={() => void save()}
          >
            {t("job.edit.saveChanges")}
          </Button>
        </>
      }
    >
      <div className="gz-job-form">
        <Input
          label={t("common.name")}
          value={name}
          error={err("name")}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label={t("queue.queue.bulk.category")}
          value={category}
          options={catOptions}
          error={err("category")}
          onChange={(e) => setCategory(e.target.value)}
        />
        <PathInput
          label={t("job.edit.outputDir")}
          mono
          value={dir}
          hint={t("job.edit.outputDir.hint")}
          error={err("output_dir")}
          onChange={(e) => setDir(e.target.value)}
        />
        <Select
          label={t("queue.queueTable.priority")}
          value={priority}
          options={PRIORITIES.map((p) => ({
            value: String(p.value),
            label: p.label,
          }))}
          onChange={(e) => setPriority(e.target.value)}
        />
        {canPause && (
          <Select
            label={t("job.edit.pauseFor")}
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
