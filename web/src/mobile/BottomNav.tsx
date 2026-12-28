import { useState } from "react";
import { Icon, Modal } from "../ds/index.ts";
import { t, useLanguage } from "../i18n/index.ts";
import { menuItems, pick } from "../plugins/model.ts";
import { usePlugins } from "../plugins/store.ts";
import {
  NotSetUp,
  useProtocolSetup,
  type ProtocolRoute,
} from "../protocols/setup.tsx";
import { hrefFor, navFor, type Route, type RouteKey } from "../router.ts";
import "./mobile.css";

type TabKey = RouteKey | "mobile.bottomNav.home" | "mobile.bottomNav.customize";

const TABS: { route: Route; label: TabKey; icon: string }[] = [
  {
    route: "dashboard",
    label: "mobile.bottomNav.home",
    icon: "layout-dashboard",
  },
  { route: "queue", label: "app.route.queue", icon: "download" },
  { route: "history", label: "app.route.history", icon: "history" },
  { route: "usenet", label: "app.route.usenet", icon: "server" },
];

const MORE: { route: Route; label: TabKey; icon: string }[] = [
  { route: "bittorrent", label: "app.route.bittorrent", icon: "magnet" },
  { route: "debrid", label: "app.route.debrid", icon: "cloud-download" },
  {
    route: "remote-sources",
    label: "app.route.remoteSources",
    icon: "folder-sync",
  },
  { route: "web-sites", label: "app.route.webSites", icon: "globe" },
  { route: "statistics", label: "app.route.statistics", icon: "chart-column" },
  { route: "scheduler", label: "app.route.scheduler", icon: "calendar-clock" },
  { route: "diagnostics", label: "app.route.diagnostics", icon: "activity" },
  { route: "activity", label: "app.route.activityLog", icon: "scroll-text" },
  { route: "settings", label: "app.route.settings", icon: "settings" },
  {
    route: "customize",
    label: "mobile.bottomNav.customize",
    icon: "layers",
  },
];

const USER_MORE: { route: Route; label: TabKey; icon: string }[] = [
  { route: "api", label: "app.route.account", icon: "user-round" },
];

/** The phone navigation of the design: four screens and a More sheet. */
export function BottomNav({
  route,
  onSignOut,
  limited = false,
}: {
  route: Route;
  onSignOut?: () => void;
  /** An account of the user role: the queue, the history and its own account (GONZBD-ADR-20). */
  limited?: boolean;
}) {
  const [more, setMore] = useState(false);
  const lang = useLanguage();
  const plugin = menuItems(usePlugins().plugins);
  const active = navFor(route);
  const setup = useProtocolSetup();
  const unset = (r: Route) => setup[r as ProtocolRoute] === false;
  const tabs = limited
    ? TABS.filter((x) => x.route === "queue" || x.route === "history")
    : TABS;
  const moreItems = limited ? USER_MORE : MORE;
  const inMore =
    route === "plugin" ||
    moreItems.some((m) => m.route === active || m.route === route);
  return (
    <>
      <nav className="gz-bottomnav" aria-label={t("mobile.bottomNav.aria")}>
        {tabs.map((tab) => (
          <a
            key={tab.route}
            href={hrefFor(tab.route)}
            className={active === tab.route ? "is-active" : ""}
            aria-current={active === tab.route ? "page" : undefined}
          >
            <Icon name={tab.icon} size={20} />
            {t(tab.label)}
            {unset(tab.route) && <NotSetUp />}
          </a>
        ))}
        <button
          type="button"
          className={inMore ? "is-active" : ""}
          aria-haspopup="dialog"
          onClick={() => setMore(true)}
        >
          <Icon name="ellipsis" size={20} />
          {t("mobile.bottomNav.more")}
        </button>
      </nav>
      <Modal
        open={more}
        title={t("mobile.bottomNav.more")}
        onClose={() => setMore(false)}
      >
        <ul className="gz-more">
          {moreItems.map((m) => (
            <li key={m.route}>
              <a href={hrefFor(m.route)} onClick={() => setMore(false)}>
                <Icon name={m.icon} size={18} />
                {t(m.label)}
                {unset(m.route) && <NotSetUp />}
              </a>
            </li>
          ))}
          {plugin.map((m) => (
            <li key={m.id}>
              <a
                href={hrefFor("plugin", m.param)}
                onClick={() => setMore(false)}
              >
                <Icon name={m.icon} size={18} />
                {pick(m.label, lang)}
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
                {t("mobile.bottomNav.signOut")}
              </button>
            </li>
          )}
        </ul>
      </Modal>
    </>
  );
}
