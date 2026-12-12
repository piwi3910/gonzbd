import { useState } from "react";
import { Icon, Modal } from "../ds/index.ts";
import { hrefFor, navFor, type Route } from "../router.ts";
import "./mobile.css";

const TABS: { route: Route; label: string; icon: string }[] = [
  { route: "dashboard", label: "Home", icon: "layout-dashboard" },
  { route: "queue", label: "Queue", icon: "download" },
  { route: "history", label: "History", icon: "history" },
  { route: "servers", label: "Servers", icon: "server" },
];

const MORE: { route: Route; label: string; icon: string }[] = [
  { route: "statistics", label: "Statistics", icon: "chart-column" },
  { route: "scheduler", label: "Scheduler", icon: "calendar-clock" },
  { route: "diagnostics", label: "Diagnostics", icon: "activity" },
  { route: "activity", label: "Activity log", icon: "scroll-text" },
  { route: "settings", label: "Settings", icon: "settings" },
  { route: "customize", label: "Customize dashboard", icon: "layers" },
];

/** The phone navigation of the design: four screens and a More sheet. */
export function BottomNav({
  route,
  onSignOut,
}: {
  route: Route;
  onSignOut?: () => void;
}) {
  const [more, setMore] = useState(false);
  const active = navFor(route);
  const inMore = MORE.some((m) => m.route === active || m.route === route);
  return (
    <>
      <nav className="gz-bottomnav" aria-label="Main">
        {TABS.map((t) => (
          <a
            key={t.route}
            href={hrefFor(t.route)}
            className={active === t.route ? "is-active" : ""}
            aria-current={active === t.route ? "page" : undefined}
          >
            <Icon name={t.icon} size={20} />
            {t.label}
          </a>
        ))}
        <button
          type="button"
          className={inMore ? "is-active" : ""}
          aria-haspopup="dialog"
          onClick={() => setMore(true)}
        >
          <Icon name="ellipsis" size={20} />
          More
        </button>
      </nav>
      <Modal open={more} title="More" onClose={() => setMore(false)}>
        <ul className="gz-more">
          {MORE.map((m) => (
            <li key={m.route}>
              <a href={hrefFor(m.route)} onClick={() => setMore(false)}>
                <Icon name={m.icon} size={18} />
                {m.label}
              </a>
            </li>
          ))}
          {onSignOut && (
            <li>
              <button
                type="button"
                onClick={() => {
                  setMore(false);
                  onSignOut();
                }}
              >
                <Icon name="log-out" size={18} />
                Sign out
              </button>
            </li>
          )}
        </ul>
      </Modal>
    </>
  );
}
