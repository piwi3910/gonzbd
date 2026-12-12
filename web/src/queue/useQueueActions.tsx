import { useCallback, useState, type ReactNode } from "react";
import { ApiError } from "../api/client.ts";
import type { BulkAction, QueueJob } from "../api/types.ts";
import { Button, Checkbox, Modal } from "../ds/index.ts";
import { useToasts } from "../ui/toasts.tsx";
import {
  bulkJobs,
  forceJob,
  moveJob,
  pauseJob,
  resumeJob,
  setPriority,
} from "./actions.ts";

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

/** What the API's machine-readable force refusals mean, in plain words. */
const FORCE_REASON: Record<string, string> = {
  job_failed: "The job failed; retry it instead.",
  job_finished: "The job already finished.",
  job_paused: "The job is paused; resume it first.",
  not_ready: "The job is not ready to download yet.",
  past_download: "The job is already past the download stage.",
  disk_hard_floor:
    "There is too little free disk space, even for a forced start.",
};

export interface QueueActions {
  /** Ids with a request in flight. */
  busy: Set<string>;
  pause: (j: QueueJob) => void;
  resume: (j: QueueJob) => void;
  force: (j: QueueJob) => void;
  moveTo: (j: QueueJob, position: number) => void;
  priority: (j: QueueJob, value: number) => void;
  /** One action for many jobs; reports the ones that were not changed. */
  bulk: (
    ids: string[],
    action: BulkAction,
    extra?: { value?: number | string },
  ) => Promise<void>;
  /** Opens the confirmation for removing jobs. */
  askRemove: (jobs: QueueJob[]) => void;
  /** Toasts and the confirmation dialog; render once. */
  nodes: ReactNode;
  notify: ReturnType<typeof useToasts>["push"];
}

/** The queue operations both screens use, with their toasts and remove dialog. */
export function useQueueActions(
  reload: () => Promise<void>,
  onDone?: () => void,
): QueueActions {
  const { push, node } = useToasts();
  const [busy, setBusy] = useState<Set<string>>(new Set());
  const [removing, setRemoving] = useState<QueueJob[] | null>(null);
  const [deleteData, setDeleteData] = useState(false);

  const run = useCallback(
    async (ids: string[], fn: () => Promise<unknown>, failTitle: string) => {
      setBusy((s) => new Set([...s, ...ids]));
      try {
        await fn();
      } catch (e) {
        push({ tone: "bad", title: failTitle, body: message(e) });
      }
      await reload();
      setBusy((s) => {
        const n = new Set(s);
        ids.forEach((i) => n.delete(i));
        return n;
      });
    },
    [push, reload],
  );

  const bulk = useCallback(
    async (
      ids: string[],
      action: BulkAction,
      extra: { value?: number | string; delete_data?: boolean } = {},
    ) => {
      if (ids.length === 0) return;
      await run(
        ids,
        async () => {
          const res = await bulkJobs(ids, action, extra);
          if (res.failed > 0) {
            const first = res.results.find((r) => !r.ok);
            push({
              tone: "warn",
              title: `${res.failed} of ${ids.length} ${ids.length === 1 ? "job was" : "jobs were"} not changed`,
              body:
                first?.error ||
                (first?.reason === "invalid_state"
                  ? "Its state does not allow this."
                  : undefined),
            });
          }
        },
        "Could not change the jobs",
      );
    },
    [push, run],
  );

  const confirmRemove = async () => {
    const jobs = removing;
    if (!jobs) return;
    setRemoving(null);
    await bulk(
      jobs.map((j) => j.id),
      "cancel",
      { delete_data: deleteData },
    );
    onDone?.();
  };

  const nodes = (
    <>
      {node}
      {removing && (
        <Modal
          title={
            removing.length === 1
              ? "Remove this download?"
              : `Remove ${removing.length} downloads?`
          }
          onClose={() => setRemoving(null)}
          width={460}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setRemoving(null)}
              >
                Keep
              </Button>
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() => void confirmRemove()}
              >
                {removing.length === 1 ? "Remove download" : "Remove downloads"}
              </Button>
            </>
          }
        >
          <p style={{ margin: "0 0 14px", fontSize: 13 }}>
            {removing.length === 1 ? (
              <>
                <strong>{removing[0]?.name}</strong> will be removed from the
                queue.
              </>
            ) : (
              `${removing.length} jobs will be removed from the queue.`
            )}
          </p>
          <Checkbox
            label="Also delete the data downloaded so far"
            checked={deleteData}
            onChange={(e) => setDeleteData(e.target.checked)}
          />
        </Modal>
      )}
    </>
  );

  return {
    busy,
    pause: (j) =>
      void run([j.id], () => pauseJob(j.id), `Could not pause ${j.name}`),
    resume: (j) =>
      void run([j.id], () => resumeJob(j.id), `Could not resume ${j.name}`),
    force: (j) =>
      void run(
        [j.id],
        async () => {
          try {
            await forceJob(j.id);
          } catch (e) {
            if (e instanceof ApiError && e.status === 409) {
              push({
                tone: "warn",
                title: `${j.name} cannot be forced`,
                body: [FORCE_REASON[e.reason], e.message]
                  .filter(Boolean)
                  .join(" "),
              });
              return;
            }
            throw e;
          }
        },
        `Could not force ${j.name}`,
      ),
    moveTo: (j, position) =>
      void run(
        [j.id],
        () => moveJob(j.id, position),
        `Could not move ${j.name}`,
      ),
    priority: (j, value) =>
      void run(
        [j.id],
        () => setPriority(j.id, value),
        `Could not change the priority of ${j.name}`,
      ),
    bulk,
    askRemove: (jobs) => {
      setDeleteData(false);
      setRemoving(jobs);
    },
    nodes,
    notify: push,
  };
}
