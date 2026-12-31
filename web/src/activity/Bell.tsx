import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { api } from "../api/client.ts";
import { Toast, ToastStack } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { LiveView } from "../events/useEventStream.ts";
import { hrefFor } from "../router.ts";
import type { FeedView } from "./hooks.ts";
import {
  eventDetail,
  eventTitle,
  toastTone,
  type ActivityEvent,
  type ActivityPage,
} from "./model.ts";
import "./activity.css";

/** How many entries the notifications panel lists. */
const PANEL_ENTRIES = 8;
/** How many toasts show at once, and how long one stays. */
const MAX_TOASTS = 3;
const TOAST_MS = 9000;

export interface Feed extends FeedView {
  recent: ActivityEvent[];
  toasts: ActivityEvent[];
  dismiss: (id: number) => void;
  markAllRead: () => Promise<void>;
  markRead: (ids: number[]) => Promise<void>;
}

/**
 * The shell's view of the activity log: the unread count for the bell and the
 * sidebar badge, the newest entries for the notifications panel, and the toasts for
 * warnings and errors that arrive on the event stream. `unread` is null until
 * the API has answered (or when it cannot), so callers can fall back.
 */
export function useActivityFeed(live: LiveView, enabled = true): Feed {
  const [unread, setUnread] = useState<number | null>(null);
  const [recent, setRecent] = useState<ActivityEvent[]>([]);
  const [toasts, setToasts] = useState<ActivityEvent[]>([]);
  const [tick, setTick] = useState(0);
  const refresh = useCallback(() => setTick((t) => t + 1), []);

  useEffect(() => {
    let alive = true;
    if (!enabled) return;
    api<ActivityPage>(`/api/v1/activity?limit=${PANEL_ENTRIES}`).then(
      (p) => {
        if (!alive || !p?.counts) return;
        setUnread(p.counts.unread);
        setRecent(Array.isArray(p.events) ? p.events : []);
      },
      () => undefined,
    );
    return () => {
      alive = false;
    };
  }, [live.refetchTick, tick, enabled]);

  const seen = useRef(live.stream.activityTick);
  const incoming = live.stream.activity;
  const streamTick = live.stream.activityTick;
  useEffect(() => {
    if (streamTick === seen.current) return;
    seen.current = streamTick;
    if (incoming.length === 0) return;
    setUnread((u) => (u ?? 0) + incoming.length);
    setRecent((old) => {
      const have = new Set(old.map((e) => e.id));
      const add = incoming.filter((e) => !have.has(e.id)).reverse();
      return [...add, ...old].slice(0, PANEL_ENTRIES);
    });
    const loud = incoming.filter(
      (e) => e.level === "warn" || e.level === "error",
    );
    if (loud.length > 0) {
      setToasts((old) => [...old, ...loud].slice(-MAX_TOASTS));
    }
  }, [streamTick, incoming]);

  // A toast goes away by itself.
  useEffect(() => {
    if (toasts.length === 0) return;
    const timer = setTimeout(() => setToasts((old) => old.slice(1)), TOAST_MS);
    return () => clearTimeout(timer);
  }, [toasts]);

  const dismiss = useCallback(
    (id: number) => setToasts((old) => old.filter((e) => e.id !== id)),
    [],
  );
  const markAllRead = useCallback(async () => {
    try {
      const r = await api<{ unread: number }>("/api/v1/activity/read", {
        method: "POST",
        body: { all: true },
      });
      setUnread(r.unread);
      setRecent((old) => old.map((e) => ({ ...e, read: true })));
    } catch {
      /* the bell keeps showing the old count */
    }
  }, []);
  const markRead = useCallback(async (ids: number[]) => {
    try {
      const r = await api<{ unread: number }>("/api/v1/activity/read", {
        method: "POST",
        body: { ids },
      });
      setUnread(r.unread);
      setRecent((old) =>
        old.map((e) => (ids.includes(e.id) ? { ...e, read: true } : e)),
      );
    } catch {
      /* ignore */
    }
  }, []);

  return { unread, refresh, recent, toasts, dismiss, markAllRead, markRead };
}

/** Toasts for warnings and errors as they happen. */
export function Toasts({
  feed,
  extra,
}: {
  feed: Feed;
  /** More toasts for the same stack, such as the tuner notices. */
  extra?: ReactNode;
}) {
  if (feed.toasts.length === 0 && !extra) return null;
  return (
    <div className="gz-toasts">
      <ToastStack>
        {feed.toasts.map((e) => (
          <Toast
            key={e.id}
            tone={toastTone(e.level)}
            title={eventTitle(e)}
            onClose={() => feed.dismiss(e.id)}
            action={
              <a href={hrefFor("activity")} onClick={() => feed.dismiss(e.id)}>
                {t("activity.bell.view")}
              </a>
            }
          >
            {eventDetail(e)}
          </Toast>
        ))}
        {extra}
      </ToastStack>
    </div>
  );
}
