import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client.ts";
import type { HistoryList, HistorySummary } from "../api/types.ts";
import { t } from "../i18n/index.ts";
import { useLive } from "../events/useEventStream.ts";
import {
  fetchHistory,
  fetchHistorySummary,
  type HistoryQuery,
} from "./actions.ts";

/** Finished jobs arrive in bursts; one reload covers a burst. */
const LIVE_RELOAD_MS = 500;
const FINISHED = new Set(["completed", "failed", "cancelled"]);

export interface HistoryData {
  list: HistoryList | null;
  summary: HistorySummary | null;
  error: string;
  loaded: boolean;
  reload: () => Promise<void>;
}

/**
 * The history page of jobs and the summary strip for the same filters. A
 * newer query supersedes an older one still in flight. A job that finishes
 * while the page is open, and everything missed while the stream was down,
 * is fetched with one reload per burst.
 */
export function useHistoryData(query: HistoryQuery): HistoryData {
  const live = useLive();
  const [list, setList] = useState<HistoryList | null>(null);
  const [summary, setSummary] = useState<HistorySummary | null>(null);
  const [error, setError] = useState("");
  const [loaded, setLoaded] = useState(false);
  const latest = useRef(0);
  const queryRef = useRef(query);
  queryRef.current = query;
  const key = JSON.stringify(query);

  const reload = useCallback(async () => {
    const mine = ++latest.current;
    const q = queryRef.current;
    try {
      const [l, s] = await Promise.all([
        fetchHistory(q),
        fetchHistorySummary(q),
      ]);
      if (mine !== latest.current) return; // a newer query is in flight
      setList(l);
      setSummary(s);
      setError("");
    } catch (e) {
      if (
        mine === latest.current &&
        !(e instanceof ApiError && e.status === 401)
      )
        setError(e instanceof Error ? e.message : t("history.data.loadError"));
    } finally {
      if (mine === latest.current) setLoaded(true);
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload, key]);

  const seenTick = useRef(live.refetchTick);
  const finishedKey = live.stream.jobUpdates.some((j) => FINISHED.has(j.state))
    ? live.batchTick
    : -1;
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => {
    const resumed = seenTick.current !== live.refetchTick;
    seenTick.current = live.refetchTick;
    if ((!resumed && finishedKey < 0) || timer.current) return;
    // The timer must outlive the next batch (which no longer carries the
    // finished job), so it is not cleared when this effect re-runs.
    timer.current = setTimeout(() => {
      timer.current = undefined;
      void reload();
    }, LIVE_RELOAD_MS);
  }, [live.refetchTick, finishedKey, reload]);
  useEffect(() => () => clearTimeout(timer.current), []);

  return { list, summary, error, loaded, reload };
}
