import { useState } from "react";
import { Button, Input, Modal } from "../ds/index.ts";
import type { ScheduleOverrides } from "./types.ts";

type Worker = ScheduleOverrides["worker_priority"];

/** The largest nice value the server accepts (internal/schedule maxWorkerNice). */
const MAX_NICE = 19;
const CLOCK = /^([01]\d|2[0-3]):[0-5]\d$/;

interface Fields {
  nice?: string;
  from?: string;
  until?: string;
}

/** What is wrong with the draft, field by field; empty when it can be saved. */
function checkWorker(nice: string, from: string, until: string): Fields {
  const e: Fields = {};
  const n = Number(nice);
  if (!/^\d+$/.test(nice.trim()) || n < 1 || n > MAX_NICE)
    e.nice = `Use a whole number from 1 to ${MAX_NICE}.`;
  if (!CLOCK.test(from)) e.from = "Enter a time as HH:MM, for example 08:00.";
  if (!CLOCK.test(until)) e.until = "Enter a time as HH:MM, for example 23:00.";
  else if (until === from) e.until = "Until must differ from From.";
  return e;
}

/**
 * The dialog behind "Edit rule" of the worker-priority override: the nice
 * value par2 and extraction run at, and the hours it applies. The window may
 * cross midnight (22:00 to 06:00). It changes only these three fields; the
 * switch stays where it is.
 */
export function WorkerPriorityDialog({
  worker,
  busy,
  onSave,
  onClose,
}: {
  worker: Worker;
  busy: boolean;
  /** Stores the new values; resolves with the server's complaint, or "" when stored. */
  onSave: (next: Pick<Worker, "nice" | "from" | "until">) => Promise<string>;
  onClose: () => void;
}) {
  const [nice, setNice] = useState(String(worker.nice));
  const [from, setFrom] = useState(worker.from);
  const [until, setUntil] = useState(worker.until);
  const [errors, setErrors] = useState<Fields>({});
  const [problem, setProblem] = useState("");
  const [saving, setSaving] = useState(false);

  async function submit() {
    const found = checkWorker(nice, from.trim(), until.trim());
    setErrors(found);
    setProblem("");
    if (found.nice || found.from || found.until) return;
    setSaving(true);
    const said = await onSave({
      nice: Number(nice),
      from: from.trim(),
      until: until.trim(),
    });
    setSaving(false);
    if (said) setProblem(said);
    else onClose();
  }

  return (
    <Modal
      title="Edit worker priority"
      description="par2 repair and extraction run at this nice value during these hours, so the NAS stays responsive."
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || saving}
            onClick={() => void submit()}
          >
            Save
          </Button>
        </>
      }
    >
      <form
        className="gz-sc-form"
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          void submit();
        }}
      >
        <Input
          label="Nice value"
          mono
          inputMode="numeric"
          value={nice}
          error={errors.nice}
          hint={
            errors.nice
              ? undefined
              : `1 is barely lower than normal, ${MAX_NICE} is the lowest priority`
          }
          onChange={(e) => setNice(e.target.value)}
        />
        <div className="gz-sc-two">
          <Input
            label="From"
            mono
            value={from}
            error={errors.from}
            onChange={(e) => setFrom(e.target.value)}
          />
          <Input
            label="Until"
            mono
            value={until}
            error={errors.until}
            hint={errors.until ? undefined : "A window may cross midnight"}
            onChange={(e) => setUntil(e.target.value)}
          />
        </div>
        {problem && (
          <span className="gz-sc-error" role="alert">
            {problem}
          </span>
        )}
      </form>
    </Modal>
  );
}
