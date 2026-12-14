import { useState } from "react";
import { Button, Input, Modal } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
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
    e.nice = t("scheduler.worker.error.nice", { max: MAX_NICE });
  if (!CLOCK.test(from)) e.from = t("scheduler.worker.error.from");
  if (!CLOCK.test(until)) e.until = t("scheduler.worker.error.until");
  else if (until === from) e.until = t("scheduler.editor.error.untilSame");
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
      title={t("scheduler.worker.title")}
      description={t("scheduler.worker.description")}
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || saving}
            onClick={() => void submit()}
          >
            {t("common.save")}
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
          label={t("scheduler.worker.nice")}
          mono
          inputMode="numeric"
          value={nice}
          error={errors.nice}
          hint={
            errors.nice
              ? undefined
              : t("scheduler.worker.nice.hint", { max: MAX_NICE })
          }
          onChange={(e) => setNice(e.target.value)}
        />
        <div className="gz-sc-two">
          <Input
            label={t("scheduler.editor.from")}
            mono
            value={from}
            error={errors.from}
            onChange={(e) => setFrom(e.target.value)}
          />
          <Input
            label={t("scheduler.editor.until")}
            mono
            value={until}
            error={errors.until}
            hint={errors.until ? undefined : t("scheduler.worker.until.hint")}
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
