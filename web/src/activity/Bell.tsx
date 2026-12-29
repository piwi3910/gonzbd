import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { api } from "../api/client.ts";
import { Button, Icon, IconButton, Toast, ToastStack } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { LiveView } from "../events/useEventStream.ts";
import { hrefFor } from "../router.ts";
import type { FeedView } from "./hooks.ts";
import {
  clockSeconds,
  eventDetail,
  eventTitle,
  lookOf,
  toastTone,
  type ActivityEvent,
  type ActivityPage,
} from "./model.ts";
import "./activity.css";

/** How many entries the bell panel lists. */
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
 * sidebar badge, the newest entries for the bell panel, and the toasts for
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

/** The bell of the top bar: unread count and a panel of the latest entries. */
export function Bell({ feed }: { feed: Feed }) {
  const [open, setOpen] = useState(false);
  const wrap = useRef<HTMLDivElement>(null);
  const n = feed.unread ?? 0;

  useEffect(() => {
    if (!open) return;
    const off = (e: MouseEvent) => {
      if (wrap.current && !wrap.current.contains(e.target as Node))
        setOpen(false);
    };
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", off);
    document.addEventListener("keydown", esc);
    return () => {
      document.removeEventListener("mousedown", off);
      document.removeEventListener("keydown", esc);
    };
  }, [open]);

  return (
    <div className="gz-bell" ref={wrap}>
      <IconButton
        icon="bell"
        label={
          n > 0
            ? t("activity.bell.labelUnread", { count: n })
            : t("activity.bell.label")
        }
        aria-expanded={open}
        aria-controls="gz-bellpanel"
        onClick={() => setOpen((o) => !o)}
      />
      {n > 0 && (
        <span className="gz-bell__count" aria-hidden="true">
          {n > 99 ? "99+" : n}
        </span>
      )}
      {open && (
        <div
          id="gz-bellpanel"
          className="gz-bellpanel"
          role="region"
          aria-label={t("activity.bell.panel.aria")}
        >
          <div className="gz-bellpanel__head">
            <h2>{t("activity.bell.label")}</h2>
            <Button
              variant="ghost"
              size="sm"
              icon="check"
              disabled={n === 0}
              onClick={() => void feed.markAllRead()}
            >
              {t("activity.page.markAllRead")}
            </Button>
          </div>
          {feed.recent.length === 0 ? (
            <p className="gz-bellpanel__empty">{t("activity.bell.empty")}</p>
          ) : (
            <ul
              className="gz-bellpanel__list"
              tabIndex={0}
              aria-label={t("activity.bell.list.aria")}
            >
              {feed.recent.map((e) => {
                const look = lookOf(e);
                return (
                  <li
                    key={e.id}
                    className={
                      "gz-bellpanel__item" +
                      (e.read ? "" : " gz-bellpanel__item--unread")
                    }
                  >
                    {e.read ? (
                      <span className="gz-actrow__nodot" />
                    ) : (
                      <span className="az-dot" />
                    )}
                    <span className={`gz-tone--${look.tone}`}>
                      <Icon name={look.icon} size={16} />
                    </span>
                    <div>
                      <b>{eventTitle(e)}</b>
                      {eventDetail(e) && (
                        <span className="gz-bellpanel__detail">
                          {eventDetail(e)}
                        </span>
                      )}
                    </div>
                    <time className="gz-mono" dateTime={e.at}>
                      {clockSeconds(e.at)}
                    </time>
                  </li>
                );
              })}
            </ul>
          )}
          <div className="gz-bellpanel__foot">
            <a href={hrefFor("activity")} onClick={() => setOpen(false)}>
              {t("activity.bell.open")}
            </a>
          </div>
        </div>
      )}
    </div>
  );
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
