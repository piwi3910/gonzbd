import { t } from "../i18n/index.ts";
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
  setSpeedLimit,
} from "./actions.ts";
import { JobLimitDialog } from "./JobSpeedLimit.tsx";

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

/** What the API's machine-readable force refusals mean, in plain words. */
const forceReason = (reason: string | undefined): string | undefined => {
  switch (reason) {
    case "job_failed":
      return t("queue.actions.force.jobFailed");
    case "job_finished":
      return t("queue.actions.force.jobFinished");
    case "job_paused":
      return t("queue.actions.force.jobPaused");
    case "not_ready":
      return t("queue.actions.force.notReady");
    case "past_download":
      return t("queue.actions.force.pastDownload");
    case "disk_hard_floor":
      return t("queue.actions.force.diskHardFloor");
    default:
      return undefined;
  }
};

export interface QueueActions {
  /** Ids with a request in flight. */
  busy: Set<string>;
  pause: (j: QueueJob) => void;
  resume: (j: QueueJob) => void;
  force: (j: QueueJob) => void;
  moveTo: (j: QueueJob, position: number) => void;
  priority: (j: QueueJob, value: number) => void;
  /** Limits the speed of one job in bytes per second; 0 removes the limit. */
  speedLimit: (j: QueueJob, bytesPerSec: number) => void;
  /** Opens the dialog that asks for a speed limit of its own. */
  askSpeedLimit: (j: QueueJob) => void;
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
  const [limiting, setLimiting] = useState<QueueJob | null>(null);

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
              title: t("queue.actions.notChanged", {
                failed: res.failed,
                total: ids.length,
              }),
              body:
                first?.error ||
                (first?.reason === "invalid_state"
                  ? t("queue.actions.invalidState")
                  : undefined),
            });
          }
        },
        t("queue.actions.couldNotChange"),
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

  const limit = (j: QueueJob, bytes: number) =>
    void run(
      [j.id],
      () => setSpeedLimit(j.id, bytes),
      t("queue.jobLimit.couldNot", { name: j.name }),
    );

  const nodes = (
    <>
      {node}
      {limiting && (
        <JobLimitDialog
          name={limiting.name}
          onClose={() => setLimiting(null)}
          onSet={(bytes) => limit(limiting, bytes)}
        />
      )}
      {removing && (
        <Modal
          title={
            removing.length === 1
              ? t("queue.actions.removeOneTitle")
              : t("queue.actions.removeManyTitle", { count: removing.length })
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
                {t("queue.actions.keep")}
              </Button>
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() => void confirmRemove()}
              >
                {removing.length === 1
                  ? t("queue.actions.removeOne")
                  : t("queue.actions.removeMany")}
              </Button>
            </>
          }
        >
          <p style={{ margin: "0 0 14px", fontSize: 13 }}>
            {removing.length === 1
              ? t("queue.actions.removeOneBody", {
                  name: removing[0]?.name ?? "",
                })
              : t("queue.actions.removeManyBody", { count: removing.length })}
          </p>
          <Checkbox
            label={t("queue.actions.deleteData")}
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
      void run(
        [j.id],
        () => pauseJob(j.id),
        t("queue.actions.couldNotPause", { name: j.name }),
      ),
    resume: (j) =>
      void run(
        [j.id],
        () => resumeJob(j.id),
        t("queue.actions.couldNotResume", { name: j.name }),
      ),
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
                title: t("queue.actions.cannotForce", { name: j.name }),
                body: [forceReason(e.reason), e.message]
                  .filter(Boolean)
                  .join(" "),
              });
              return;
            }
            throw e;
          }
        },
        t("queue.actions.couldNotForce", { name: j.name }),
      ),
    moveTo: (j, position) =>
      void run(
        [j.id],
        () => moveJob(j.id, position),
        t("queue.actions.couldNotMove", { name: j.name }),
      ),
    priority: (j, value) =>
      void run(
        [j.id],
        () => setPriority(j.id, value),
        t("queue.actions.couldNotPriority", { name: j.name }),
      ),
    speedLimit: limit,
    askSpeedLimit: (j) => setLimiting(j),
    bulk,
    askRemove: (jobs) => {
      setDeleteData(false);
      setRemoving(jobs);
    },
    nodes,
    notify: push,
  };
}
