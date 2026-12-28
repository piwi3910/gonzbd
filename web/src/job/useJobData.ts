import { t } from "../i18n/index.ts";
import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client.ts";
import type {
  ArticleMap,
  JobDetail,
  JobExplanation,
  JobFiles,
  JobLogs,
  JobServers,
  JobState,
} from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { fetchJobForecast, type ForecastRecord } from "../forecast/model.ts";
import { getJobDetail } from "../queue/actions.ts";
import {
  fetchArticles,
  fetchExplain,
  fetchFiles,
  fetchJobServers,
  fetchLogTail,
} from "./api.ts";
import { kindOf } from "./model.ts";

/** Cells of the article map: 48 columns by 10 rows, as in the design. */
export const MAP_BUCKETS = 480;
/** Rows of the files table before "Show all files". */
export const FILES_PREVIEW = 8;
/** Files loaded for "Show all files" and the filter. */
export const FILES_ALL = 500;
/** Lines of the stage log kept in the card. */
export const LOG_LINES = 60;

const BUSY: JobState[] = [
  "downloading",
  "verifying",
  "repairing",
  "extracting",
  "finalizing",
];
/** A running job refreshes quickly, any other slowly; the stream also triggers reloads. */
const POLL_FAST_MS = 3000;
const POLL_SLOW_MS = 15000;
const DEBOUNCE_MS = 400;

export interface JobData {
  detail: JobDetail | null;
  files: JobFiles | null;
  articles: ArticleMap | null;
  servers: JobServers | null;
  explain: JobExplanation | null;
  logs: JobLogs | null;
  /** The completion forecast recorded with the job; null until it is made. */
  forecast: ForecastRecord | null;
  /** Set when the job itself could not be loaded. */
  error: string;
  /** True once the first load finished (successfully or not). */
  loaded: boolean;
  reload: () => Promise<void>;
}

/**
 * Everything the job screen shows. The job and its settings are required; the
 * other views are loaded next to them and a failure of one leaves its card
 * empty instead of failing the page. The data reloads while the job runs, on
 * stream events about the job and when the stream reconnects.
 */
export function useJobData(id: string, fileLimit: number): JobData {
  const live = useLive();
  const [data, setData] = useState<Omit<JobData, "reload">>({
    detail: null,
    files: null,
    articles: null,
    servers: null,
    explain: null,
    logs: null,
    forecast: null,
    error: "",
    loaded: false,
  });
  const limitRef = useRef(fileLimit);
  limitRef.current = fileLimit;
  const seq = useRef(0);

  const reload = useCallback(async () => {
    if (!id) return;
    const mine = ++seq.current;
    const soft = <T>(p: Promise<T>) => p.catch(() => null);
    try {
      // The job comes first: only a Usenet job has articles and news servers to ask for.
      const detailP = getJobDetail(id);
      const rest = Promise.all([
        soft(fetchFiles(id, limitRef.current)),
        soft(fetchExplain(id)),
        soft(fetchLogTail(id, LOG_LINES)),
        soft(fetchJobForecast(id)),
      ]);
      const detail = await detailP;
      const usenet = kindOf(detail.job.source_kind) === "nzb";
      const [articles, servers] = usenet
        ? await Promise.all([
            soft(fetchArticles(id, MAP_BUCKETS)),
            soft(fetchJobServers(id)),
          ])
        : [null, null];
      const [files, explain, logs, forecast] = await rest;
      if (mine !== seq.current) return;
      setData({
        detail,
        files,
        articles,
        servers,
        explain,
        logs,
        forecast,
        error: "",
        loaded: true,
      });
    } catch (e) {
      if (mine !== seq.current) return;
      if (e instanceof ApiError && e.status === 401) return;
      setData((d) => ({
        ...d,
        error: e instanceof Error ? e.message : t("job.data.loadFailed"),
        loaded: true,
      }));
    }
  }, [id]);

  const state = data.detail?.job.state;
  useEffect(() => {
    void reload();
  }, [reload, fileLimit, live.refetchTick]);

  useEffect(() => {
    const timer = setInterval(
      () => void reload(),
      state && BUSY.includes(state) ? POLL_FAST_MS : POLL_SLOW_MS,
    );
    return () => clearInterval(timer);
  }, [reload, state]);

  const updates = live.stream.jobUpdates;
  useEffect(() => {
    if (!updates.some((u) => u.id === id)) return;
    const timer = setTimeout(() => void reload(), DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [updates, id, reload]);

  return { ...data, reload };
}
