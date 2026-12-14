import { t } from "../i18n/index.ts";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
} from "react";
import { api } from "../api/client.ts";
import { useLive } from "../events/useEventStream.ts";
import {
  activityQuery,
  matches,
  type ActivityCounts,
  type ActivityEvent,
  type ActivityPage,
  type LogEntry,
  type LogLevelState,
  type LogsResponse,
  type TabId,
} from "./model.ts";

const NO_COUNTS: ActivityCounts = {
  all: 0,
  unread: 0,
  warn: 0,
  error: 0,
  audit: 0,
};

/** What the shell shares with the screen: the unread count and a way to refresh it. */
export interface FeedView {
  unread: number | null;
  refresh: () => void;
}

export const FeedContext = createContext<FeedView>({
  unread: null,
  refresh: () => undefined,
});
export const useFeed = () => useContext(FeedContext);

export interface Filters {
  tab: TabId;
  source: string;
  q: string;
}

function bump(c: ActivityCounts, e: ActivityEvent): ActivityCounts {
  return {
    all: c.all + 1,
    unread: c.unread + (e.read ? 0 : 1),
    warn: c.warn + (e.level === "warn" ? 1 : 0),
    error: c.error + (e.level === "error" ? 1 : 0),
    audit: c.audit + (e.source === "audit" ? 1 : 0),
  };
}

/**
 * The entries the Activity screen lists for its controls. While `follow` is
 * on, entries that arrive on the event stream and match the controls are
 * added at the top without a request.
 */
export function useActivityList(f: Filters, follow: boolean) {
  const live = useLive();
  const feed = useFeed();
  const [events, setEvents] = useState<ActivityEvent[]>([]);
  const [counts, setCounts] = useState<ActivityCounts>(NO_COUNTS);
  const [cursor, setCursor] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [more, setMore] = useState(false);
  const seq = useRef(0);

  const load = useCallback(
    async (after: string) => {
      const mine = ++seq.current;
      const first = after === "";
      if (first) setLoading(true);
      else setMore(true);
      try {
        const page = await api<ActivityPage>(
          `/api/v1/activity?${activityQuery({ ...f, cursor: after })}`,
        );
        if (mine !== seq.current) return;
        setEvents((old) => (first ? page.events : [...old, ...page.events]));
        setCounts(page.counts);
        setCursor(page.next_cursor);
        setError("");
      } catch (e) {
        if (mine === seq.current)
          setError(
            e instanceof Error ? e.message : t("activity.hooks.loadFailed"),
          );
      } finally {
        if (mine === seq.current) {
          setLoading(false);
          setMore(false);
        }
      }
    },
    // The controls are read through their parts so a new object each render
    // does not reload the list.
    [f.tab, f.source, f.q],
  );

  useEffect(() => {
    void load("");
  }, [load, live.refetchTick]);

  // New entries from the stream, while following.
  const lastTick = useRef(live.stream.activityTick);
  const incoming = live.stream.activity;
  const tick = live.stream.activityTick;
  useEffect(() => {
    if (tick === lastTick.current) return;
    lastTick.current = tick;
    if (!follow || incoming.length === 0) return;
    setCounts((c) => incoming.reduce((acc, e) => bump(acc, e), c));
    const fresh = incoming.filter((e) => matches(e, f));
    if (fresh.length === 0) return;
    setEvents((old) => {
      const have = new Set(old.map((e) => e.id));
      const add = fresh.filter((e) => !have.has(e.id)).reverse();
      return add.length ? [...add, ...old] : old;
    });
  }, [tick, follow]);

  const markRead = useCallback(
    async (body: { ids?: number[]; all?: boolean }) => {
      try {
        const r = await api<{ marked: number; unread: number }>(
          "/api/v1/activity/read",
          { method: "POST", body },
        );
        setEvents((old) =>
          old.map((e) =>
            body.all || body.ids?.includes(e.id) ? { ...e, read: true } : e,
          ),
        );
        setCounts((c) => ({ ...c, unread: r.unread }));
        feed.refresh();
        setError("");
      } catch (e) {
        setError(
          e instanceof Error ? e.message : t("activity.hooks.markFailed"),
        );
      }
    },
    [feed],
  );

  return {
    events,
    counts,
    loading,
    loadingMore: more,
    error,
    hasMore: cursor !== "",
    loadMore: () => void load(cursor),
    reload: () => void load(""),
    markRead,
  };
}

const MAX_LINES = 500;
/** The log view renews its subscription this often; the lease is 30 s. */
const RENEW_MS = 20000;

/**
 * The log tail: the backlog from GET /api/v1/logs, then lines from the
 * "log" topic while the view is open (it keeps the subscription alive).
 */
export function useLogs(level: string, active = true) {
  const live = useLive();
  const [lines, setLines] = useState<LogEntry[]>([]);
  const [state, setState] = useState<LogLevelState | null>(null);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      const r = await api<LogsResponse>(
        `/api/v1/logs?level=${level}&limit=200`,
      );
      setLines(r.entries);
      setState(r.level);
      setError("");
    } catch (e) {
      setError(e instanceof Error ? e.message : t("activity.hooks.logFailed"));
    }
  }, [level]);

  useEffect(() => {
    void load();
  }, [load, live.refetchTick]);

  useEffect(() => {
    if (!active) return;
    const renew = () =>
      void api("/api/v1/logs/subscribe", { method: "POST" }).catch(
        () => undefined,
      );
    renew();
    const t = setInterval(renew, RENEW_MS);
    return () => clearInterval(t);
  }, [active]);

  const rank = { DEBUG: 0, INFO: 1, WARN: 2, ERROR: 3 } as const;
  const min = rank[level.toUpperCase() as keyof typeof rank] ?? 1;
  const incoming = live.stream.logLines;
  const tick = live.stream.logTick;
  const lastTick = useRef(tick);
  useEffect(() => {
    if (tick === lastTick.current) return;
    lastTick.current = tick;
    const fresh = incoming.filter((l) => rank[l.level] >= min);
    if (fresh.length === 0) return;
    setLines((old) => {
      const seen = new Set(old.slice(-50).map((l) => l.seq));
      const add = fresh.filter((l) => !seen.has(l.seq));
      return [...old, ...add].slice(-MAX_LINES);
    });
  }, [tick]);

  /** Raises the level for `minutes`, or ends the raise when minutes is 0. */
  const raise = useCallback(
    async (minutes: number) => {
      try {
        const r = await api<LogLevelState>("/api/v1/logs/level", {
          method: "PUT",
          body:
            minutes > 0
              ? {
                  level: "debug",
                  until: new Date(Date.now() + minutes * 60000).toISOString(),
                }
              : { level: state?.base ?? "info" },
        });
        setState(r);
        setError("");
      } catch (e) {
        setError(
          e instanceof Error ? e.message : t("activity.hooks.levelFailed"),
        );
      }
    },
    [state?.base],
  );

  return { lines, state, error, raise };
}
