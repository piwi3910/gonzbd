import { useEffect, useId, useRef, useState } from "react";
import type { Feed } from "../activity/Bell.tsx";
import {
  clockSeconds,
  eventDetail,
  eventTitle,
  lookOf,
} from "../activity/model.ts";
import { Button, Icon, IconButton } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { hrefFor } from "../router.ts";

/**
 * The bell of the top bar and its panel (G2Notifications): the unread count, the latest entries of the
 * activity log, "Mark all read", a link to the notification settings and one to the whole activity
 * log. Escape or a click outside closes it and focus goes back to the bell.
 */
export function NotificationsPanel({ feed }: { feed: Feed }) {
  const [open, setOpen] = useState(false);
  const wrap = useRef<HTMLDivElement>(null);
  const bell = useRef<HTMLDivElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const id = useId();
  const n = feed.unread ?? 0;

  useEffect(() => {
    if (!open) return;
    panel.current?.focus();
    const off = (e: MouseEvent) => {
      if (wrap.current && !wrap.current.contains(e.target as Node))
        setOpen(false);
    };
    const esc = (e: KeyboardEvent) => {
      if (e.key !== "Escape") return;
      setOpen(false);
      bell.current?.querySelector("button")?.focus();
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
      <div ref={bell} className="gz-bell__btn">
        <IconButton
          icon="bell"
          label={
            n > 0
              ? t("activity.bell.labelUnread", { count: n })
              : t("activity.bell.label")
          }
          aria-expanded={open}
          aria-controls={id}
          onClick={() => setOpen((o) => !o)}
        />
        {n > 0 && (
          <span className="gz-bell__count" aria-hidden="true">
            {n > 99 ? "99+" : n}
          </span>
        )}
      </div>
      {open && (
        <div
          id={id}
          ref={panel}
          tabIndex={-1}
          className="gz-bellpanel"
          role="region"
          aria-label={t("activity.bell.panel.aria")}
        >
          <div className="gz-bellpanel__head">
            <div>
              <h2>{t("activity.bell.label")}</h2>
              <p>
                {n > 0
                  ? t("shell.notifications.unread", { count: n })
                  : t("shell.notifications.allRead")}
              </p>
            </div>
            <div className="gz-bellpanel__actions">
              <Button
                variant="ghost"
                size="sm"
                icon="check"
                disabled={n === 0}
                onClick={() => void feed.markAllRead()}
              >
                {t("activity.page.markAllRead")}
              </Button>
              <a
                className="gz-bellpanel__gear"
                href={hrefFor("settings", "notify")}
                title={t("shell.notifications.settings")}
                aria-label={t("shell.notifications.settings")}
                onClick={() => setOpen(false)}
              >
                <Icon name="settings" size={16} />
              </a>
            </div>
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
                const detail = eventDetail(e);
                return (
                  <li
                    key={e.id}
                    className={
                      "gz-bellpanel__item" +
                      (e.read ? "" : " gz-bellpanel__item--unread")
                    }
                  >
                    {e.read ? (
                      <span className="gz-bellpanel__nodot" />
                    ) : (
                      <span className="az-dot" />
                    )}
                    <span className={`gz-tone--${look.tone}`}>
                      <Icon name={look.icon} size={16} />
                    </span>
                    <div>
                      <b>{eventTitle(e)}</b>
                      {detail && (
                        <span className="gz-bellpanel__detail">{detail}</span>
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
