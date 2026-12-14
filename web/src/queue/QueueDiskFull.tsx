import { t } from "../i18n/index.ts";
import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { Status } from "../api/types.ts";
import { Alert, Button, Modal } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { formatBytes } from "../format.ts";
import { navigate } from "../router.ts";
import type { StorageIntake } from "../settings/storageSettings.ts";
import { DiskFull } from "../states/States.tsx";
import { putStatus } from "./actions.ts";

interface Orphan {
  path: string;
  role: string;
  kind: string;
  bytes: number;
}

interface Cleanup {
  orphans: Orphan[];
  total_bytes: number;
  freed_bytes?: number;
}

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

/** What the free-space threshold is, as the person set it: a share when it is a large one. */
function resumeAbove(i: StorageIntake): string {
  const pct = i.total_bytes > 0 ? (100 * i.threshold_bytes) / i.total_bytes : 0;
  return pct >= 1
    ? t("queue.diskFull.freePercent", { pct: Math.round(pct) })
    : t("queue.diskFull.freeBytes", { size: formatBytes(i.threshold_bytes) });
}

/**
 * The disk-full panel of the queue: shown while intake is held because a
 * folder is below the free-space threshold. It offers "Resume anyway",
 * cleaning up files no job owns (shown before anything is removed) and the
 * threshold setting. Nothing is ever deleted by the hold itself.
 */
export function QueueDiskFull({
  onStatus,
}: {
  /** Receives the status after "Pause post-processing". */
  onStatus?: (s: Status) => void;
}) {
  const live = useLive();
  const [intake, setIntake] = useState<StorageIntake | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [cleanup, setCleanup] = useState<Cleanup | null>(null);
  const [cleaned, setCleaned] = useState("");

  const load = useCallback(() => {
    api<{ intake?: StorageIntake }>("/api/v1/storage").then(
      (s) => setIntake(s.intake ?? null),
      () => undefined,
    );
  }, []);
  useEffect(load, [load, live.refetchTick, live.stream.storageTick]);
  // Space is also freed by things the event stream does not announce.
  useEffect(() => {
    if (!intake?.paused) return;
    const timer = setInterval(load, 15000);
    return () => clearInterval(timer);
  }, [intake?.paused, load]);

  async function act(fn: () => Promise<unknown>) {
    setError("");
    setBusy(true);
    try {
      await fn();
      load();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  const resume = () =>
    act(() =>
      api<StorageIntake>("/api/v1/storage/intake/resume", {
        method: "POST",
        body: {},
      }).then(setIntake),
    );
  const pausePost = () =>
    act(() =>
      putStatus({ postprocessing_paused: true }).then((s) => onStatus?.(s)),
    );
  const openCleanup = () =>
    act(() =>
      api<Cleanup>("/api/v1/storage/cleanup", {
        method: "POST",
        body: {},
      }).then(setCleanup),
    );
  const runCleanup = () =>
    act(async () => {
      if (!cleanup) return;
      const r = await api<Cleanup>("/api/v1/storage/cleanup", {
        method: "POST",
        body: {
          dry_run: false,
          paths: cleanup.orphans.map((o) => o.path),
        },
      });
      setCleaned(
        t("queue.diskFull.removed", { size: formatBytes(r.freed_bytes ?? 0) }),
      );
      setCleanup(null);
    });

  // The notice about a finished cleanup goes away by itself.
  useEffect(() => {
    if (!cleaned) return;
    const timer = setTimeout(() => setCleaned(""), 8000);
    return () => clearTimeout(timer);
  }, [cleaned]);

  if (!intake?.paused && !cleaned) return null;
  return (
    <section className="az-card gz-panel" aria-label={t("queue.diskFull.aria")}>
      {cleaned && <Alert tone="good" title={cleaned} />}
      {error && (
        <Alert tone="bad" title={t("queue.diskFull.couldNot")}>
          {error}
        </Alert>
      )}
      {intake?.paused && (
        <DiskFull
          path={intake.path ?? ""}
          usedPercent={intake.used_percent}
          usedLabel={
            intake.total_bytes > 0
              ? `${formatBytes(intake.total_bytes - intake.free_bytes)} / ${formatBytes(intake.total_bytes)}`
              : undefined
          }
          detail={
            <>
              {intake.needed_bytes > 0
                ? t("queue.diskFull.detailNeeded", {
                    free: formatBytes(intake.free_bytes),
                    needed: formatBytes(intake.needed_bytes),
                    above: resumeAbove(intake),
                  })
                : t("queue.diskFull.detail", {
                    free: formatBytes(intake.free_bytes),
                    above: resumeAbove(intake),
                  })}
            </>
          }
          actions={
            intake.orphan_bytes > 0 ? (
              <Button
                variant="secondary"
                size="sm"
                icon="trash-2"
                disabled={busy}
                onClick={() => void openCleanup()}
              >
                {t("queue.diskFull.clean", {
                  size: formatBytes(intake.orphan_bytes),
                })}
              </Button>
            ) : undefined
          }
          onResume={busy ? undefined : () => void resume()}
          onPausePostProcessing={() => void pausePost()}
          onChangeThreshold={() => navigate("settings-storage")}
        />
      )}
      <Modal
        open={cleanup !== null}
        title={t("queue.diskFull.clean", {
          size: formatBytes(cleanup?.total_bytes ?? 0),
        })}
        description={t("queue.diskFull.cleanDescription")}
        onClose={() => setCleanup(null)}
        actions={
          <>
            <Button variant="ghost" size="sm" onClick={() => setCleanup(null)}>
              {t("common.cancel")}
            </Button>
            <Button
              variant="danger"
              size="sm"
              icon="trash-2"
              disabled={busy || (cleanup?.orphans.length ?? 0) === 0}
              onClick={() => void runCleanup()}
            >
              {t("queue.diskFull.removeItems", {
                count: cleanup?.orphans.length ?? 0,
              })}
            </Button>
          </>
        }
      >
        {cleanup && cleanup.orphans.length === 0 ? (
          <p>{t("queue.diskFull.nothingLeft")}</p>
        ) : (
          <ul className="gz-orphans">
            {cleanup?.orphans.map((o) => (
              <li key={o.path}>
                <code>{o.path}</code> <span>{formatBytes(o.bytes)}</span>
              </li>
            ))}
          </ul>
        )}
      </Modal>
    </section>
  );
}
