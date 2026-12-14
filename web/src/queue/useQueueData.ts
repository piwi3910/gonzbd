import { t } from "../i18n/index.ts";
import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client.ts";
import type { QueueList, QueueSummary } from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { fetchQueueList, fetchSummary, type QueueQuery } from "./actions.ts";

/** Safety net: the stream does not announce every change (finished jobs, for one). */
const POLL_MS = 10000;
/** Job snapshots arrive in bursts; one reload per burst. */
const DEBOUNCE_MS = 250;

export interface QueueData {
  list: QueueList | null;
  summary: QueueSummary | null;
  error: string;
  loaded: boolean;
  reload: () => Promise<void>;
}

/**
 * The queue page of jobs and the queue summary: loaded over REST, reloaded when
 * the stream says hello again, when job snapshots arrive, and every few seconds
 * as a safety net. The summary also follows the "queue.summary" topic.
 */
export function useQueueData(query: QueueQuery): QueueData {
  const live = useLive();
  const [list, setList] = useState<QueueList | null>(null);
  const [summary, setSummary] = useState<QueueSummary | null>(null);
  const [error, setError] = useState("");
  const [loaded, setLoaded] = useState(false);
  const key = JSON.stringify(query);
  const queryRef = useRef(query);
  queryRef.current = query;

  const reload = useCallback(async () => {
    try {
      const [l, s] = await Promise.all([
        fetchQueueList(queryRef.current),
        fetchSummary(),
      ]);
      setList(l);
      setSummary(s);
      setError("");
    } catch (e) {
      if (!(e instanceof ApiError && e.status === 401))
        setError(e instanceof Error ? e.message : t("queue.data.loadFailed"));
    } finally {
      setLoaded(true);
    }
  }, []);

  // A schedule rule scoped to categories starting or ending changes what holds a job.
  useEffect(() => {
    void reload();
  }, [reload, key, live.refetchTick, live.stream.scheduleTick]);

  useEffect(() => {
    const t = setInterval(() => void reload(), POLL_MS);
    return () => clearInterval(t);
  }, [reload]);

  const updates = live.stream.jobUpdates;
  useEffect(() => {
    if (updates.length === 0) return;
    const t = setTimeout(() => void reload(), DEBOUNCE_MS);
    return () => clearTimeout(t);
  }, [updates, reload]);

  const pushed = live.stream.summary;
  useEffect(() => {
    if (pushed) setSummary(pushed);
  }, [pushed]);

  return { list, summary, error, loaded, reload };
}
