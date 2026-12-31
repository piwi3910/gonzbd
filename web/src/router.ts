import { useEffect, useState } from "react";
import { t, type MessageKey } from "./i18n/index.ts";

/** The keys of the route and page names: texts without arguments. */
export type RouteKey = Extract<MessageKey, `app.route.${string}`>;
import { MOVED_PANES, paneFor, paneLabel } from "./settings/panes.ts";
import { pick, type PluginInfo } from "./plugins/model.ts";
import { getLanguage } from "./i18n/index.ts";
import { pluginsSnapshot } from "./plugins/store.ts";

// A hash router works under any base path without server support for deep
// links. Every screen of the design has a route; the ones not rebuilt yet
// render the existing pages (or a "planned" page) inside the shell.

/** The tabs of the Sources page (GONZBD-288), one per protocol, in their fixed order. */
export const SOURCE_TABS = [
  "usenet",
  "bittorrent",
  "debrid",
  "remote-sources",
  "web-sites",
] as const;

export type SourcesTab = (typeof SOURCE_TABS)[number];

export const isSourcesTab = (v: string): v is SourcesTab =>
  (SOURCE_TABS as readonly string[]).includes(v);

/** The address of one tab of the Sources page. */
export const sourcesHref = (tab: SourcesTab) => `#/sources/${tab}`;

export type Route =
  | "dashboard"
  | "queue"
  | "search"
  | "job"
  | "add"
  | "history"
  | "sources"
  | "statistics"
  | "scheduler"
  | "diagnostics"
  | "activity"
  | "settings"
  | "settings-storage"
  | "settings-backup"
  | "settings-users"
  | "settings-webhooks"
  | "import"
  | "api"
  | "customize"
  | "setup"
  | "states"
  | "plugin";

interface RouteInfo {
  route: Route;
  /** Hash path without "#/". */
  path: string;
  label: string;
  /** Breadcrumb trail after the product name; the last entry is the page. */
  crumbs: string[];
}

/**
 * A route table entry whose label and breadcrumbs are looked up when read, so
 * they follow the language in force.
 */
function entry(
  route: Route,
  path: string,
  label: RouteKey,
  crumbs: RouteKey[],
): RouteInfo {
  return {
    route,
    path,
    get label() {
      return t(label);
    },
    get crumbs() {
      return crumbs.map((k) => t(k));
    },
  };
}

export const ROUTE_TABLE: RouteInfo[] = [
  entry("dashboard", "overview", "app.route.dashboard", [
    "app.route.dashboard",
  ]),
  entry("queue", "downloads", "app.route.queue", ["app.route.queue"]),
  entry("search", "discover", "app.route.search", ["app.route.search"]),
  entry("job", "job", "app.route.job", ["app.route.queue", "app.route.job"]),
  entry("add", "add", "app.route.addNzb", [
    "app.route.queue",
    "app.route.addNzb",
  ]),
  entry("history", "history", "app.route.history", ["app.route.history"]),
  entry("sources", "sources", "app.route.sources", ["app.route.sources"]),
  entry("statistics", "statistics", "app.route.statistics", [
    "app.route.statistics",
  ]),
  entry("scheduler", "scheduler", "app.route.scheduler", [
    "app.route.scheduler",
  ]),
  entry("diagnostics", "diagnostics", "app.route.diagnostics", [
    "app.route.diagnostics",
  ]),
  entry("activity", "activity", "app.route.activityLog", [
    "app.route.activityLog",
  ]),
  entry("settings", "settings", "app.route.settings", ["app.route.settings"]),
  entry("settings-storage", "settings/storage", "app.route.storage", [
    "app.route.settings",
    "app.route.storage",
  ]),
  entry("settings-backup", "settings/backup", "app.route.backup", [
    "app.route.settings",
    "app.route.backup",
  ]),
  entry("settings-users", "settings/users", "app.route.users", [
    "app.route.settings",
    "app.route.users",
  ]),
  entry(
    "settings-webhooks",
    "settings/notify/webhooks",
    "app.route.thirdParty",
    ["app.route.settings", "app.route.thirdParty"],
  ),
  entry("import", "import", "app.route.import", [
    "app.route.settings",
    "app.route.importFromSabnzbd",
  ]),
  entry("api", "api", "app.route.api", [
    "app.route.settings",
    "app.route.apiAndKeys",
  ]),
  entry("customize", "customize", "app.route.customize", [
    "app.route.dashboard",
    "app.route.customize",
  ]),
  entry("setup", "setup", "app.route.setup", ["app.route.setup"]),
  entry("states", "states", "app.route.states", ["app.route.states"]),
  entry("plugin", "plugins", "app.route.plugin", ["app.route.plugin"]),
];

/** An entry of the sidebar: the label is looked up when read. */
const navEntry = (route: Route, label: RouteKey, icon: string) => ({
  route,
  icon,
  get label() {
    return t(label);
  },
});

/** Entries of the sidebar, in the order of the v2 design (G2Overview), with Diagnostics after the Scheduler. */
export const NAV: { route: Route; label: string; icon: string }[] = [
  navEntry("dashboard", "app.route.dashboard", "layout-dashboard"),
  navEntry("queue", "app.route.queue", "download"),
  navEntry("history", "app.route.history", "history"),
  navEntry("search", "app.route.search", "telescope"),
  navEntry("sources", "app.route.sources", "server-cog"),
  navEntry("statistics", "app.route.statistics", "chart-column"),
  navEntry("scheduler", "app.route.scheduler", "calendar-clock"),
  navEntry("diagnostics", "app.route.diagnostics", "activity"),
  navEntry("activity", "app.route.activityLog", "scroll-text"),
  navEntry("settings", "app.route.settings", "settings"),
];

/** The sidebar entry that stays highlighted while a sub-screen is open. */
export function navFor(r: Route): Route {
  switch (r) {
    case "job":
    case "add":
      return "queue";
    case "settings-storage":
    case "settings-backup":
    case "settings-users":
    case "settings-webhooks":
    case "import":
    case "api":
      return "settings";
    case "customize":
    case "setup":
    case "states":
      return "dashboard";
    default:
      return r;
  }
}

export interface Location {
  route: Route;
  /** Trailing path segment, e.g. the job id of "#/job/<id>". */
  param: string;
}

/**
 * Addresses of before the Sources page and before the page renames (GONZBD-279, GONZBD-288), and the tab each one moved to:
 * the servers page and the indexers pane became Usenet, and each protocol page became its tab. A path with a trailing part keeps it.
 */
const MOVED: [from: string, to: string][] = [
  ["servers", "sources/usenet"],
  ["settings/indexers", "sources/usenet"],
  // The pages renamed in GONZBD-353: Dashboard is Overview, Queue is Downloads, Search is Discover.
  ["dashboard", "overview"],
  ["queue", "downloads"],
  ["search", "discover"],
  // The five pages of the protocols became the tabs of one Sources page (GONZBD-288).
  ...SOURCE_TABS.map((tab): [string, string] => [tab, `sources/${tab}`]),
  // The settings panes the v2 design merged (G2Settings): the old address opens the pane it moved to,
  // at the section it became.
  ...Object.entries(MOVED_PANES).map(([old, to]): [string, string] => [
    `settings/${old}`,
    `settings/${to.pane}${to.section ? "/" + to.section : ""}`,
  ]),
];

/**
 * The addresses a page had before it moved here, as bare words: the command palette finds a page by
 * its old address too ("queue" still finds Downloads), though the old name is no longer shown.
 */
export const formerPaths = (path: string): string[] =>
  MOVED.filter(([, to]) => to === path).map(([from]) => from);

/** The address a moved page has now, or null when the hash is current. */
export function redirectFor(hash: string): string | null {
  const rest = hash.replace(/^#\/?/, "");
  // The query string and the fragment ("?kind=torrent", "#section") go along unchanged.
  const cut = rest.search(/[?#]/);
  const path = cut < 0 ? rest : rest.slice(0, cut);
  const tail = cut < 0 ? "" : rest.slice(cut);
  for (const [from, to] of MOVED)
    if (path === from || path.startsWith(from + "/"))
      return `#/${to}${path.slice(from.length)}${tail}`;
  return null;
}

export function parseHash(hash: string): Location {
  hash = redirectFor(hash) ?? hash;
  const clean = hash.replace(/^#\/?/, "").split(/[?#]/)[0] ?? "";
  // Longest path first so "settings/storage" wins over "settings".
  const hit = [...ROUTE_TABLE]
    .sort((a, b) => b.path.length - a.path.length)
    .find((r) => clean === r.path || clean.startsWith(r.path + "/"));
  if (!hit) return { route: "dashboard", param: "" };
  return {
    route: hit.route,
    param: decodeURIComponent(clean.slice(hit.path.length + 1)),
  };
}

export const infoFor = (r: Route): RouteInfo =>
  ROUTE_TABLE.find((x) => x.route === r) ?? ROUTE_TABLE[0]!;

/** The name of each tab of the Sources page. */
export const SOURCE_TAB_LABEL: Record<SourcesTab, RouteKey> = {
  usenet: "app.route.usenet",
  bittorrent: "app.route.bittorrent",
  debrid: "app.route.debrid",
  "remote-sources": "app.route.remoteSources",
  "web-sites": "app.route.webSites",
};

/** The breadcrumb of a screen; the settings screens end in the name of their pane. */
export function crumbsFor(r: Route, param: string): string[] {
  if (r === "settings" || r.startsWith("settings-"))
    return [t("app.route.settings"), paneLabel(paneFor(r, param))];
  if (r === "sources" && isSourcesTab(param))
    return [t("app.route.sources"), t(SOURCE_TAB_LABEL[param])];
  if (r === "plugin") {
    const [id = "", page = ""] = param.split("/");
    const p: PluginInfo | undefined = pluginsSnapshot().find(
      (x) => x.id === id,
    );
    const title = pick(
      p?.ui?.pages?.find((x) => x.id === page)?.title,
      getLanguage(),
    );
    return p && title ? [p.name, title] : infoFor(r).crumbs;
  }
  return infoFor(r).crumbs;
}

export const hrefFor = (r: Route, param = "") =>
  `#/${infoFor(r).path}${
    param
      ? "/" +
        // A plugin page is "<plugin>/<page>": the slash stays a slash.
        (r === "plugin"
          ? param.split("/").map(encodeURIComponent).join("/")
          : encodeURIComponent(param))
      : ""
  }`;

export function useLocation(): Location {
  const [loc, setLoc] = useState<Location>(() =>
    parseHash(window.location.hash),
  );
  useEffect(() => {
    // An old address is replaced, not added, so Back does not return to it.
    const fix = () => {
      const to = redirectFor(window.location.hash);
      if (to) window.history.replaceState(null, "", to);
    };
    fix();
    const on = () => {
      fix();
      setLoc(parseHash(window.location.hash));
    };
    window.addEventListener("hashchange", on);
    return () => window.removeEventListener("hashchange", on);
  }, []);
  return loc;
}

export const useRoute = (): Route => useLocation().route;

export function navigate(r: Route, param = "") {
  window.location.hash = hrefFor(r, param);
}

const hashQuery = (hash: string): URLSearchParams => {
  const i = hash.indexOf("?");
  return new URLSearchParams(i < 0 ? "" : hash.slice(i + 1));
};

/**
 * One parameter of the hash query ("#/downloads?kind=torrent"): its value, "" when it is absent, and a
 * setter that rewrites the address in place, without a history entry, so a reload or a shared link
 * keeps it. A route change drops it.
 */
export function useHashParam(name: string): [string, (value: string) => void] {
  const [value, setValue] = useState(
    () => hashQuery(window.location.hash).get(name) ?? "",
  );
  useEffect(() => {
    const on = () => setValue(hashQuery(window.location.hash).get(name) ?? "");
    window.addEventListener("hashchange", on);
    return () => window.removeEventListener("hashchange", on);
  }, [name]);
  const set = (next: string) => {
    const { hash, pathname, search } = window.location;
    const i = hash.indexOf("?");
    const path = (i < 0 ? hash : hash.slice(0, i)) || "#";
    const q = hashQuery(hash);
    if (next) q.set(name, next);
    else q.delete(name);
    const qs = q.toString();
    window.history.replaceState(
      window.history.state,
      "",
      `${pathname}${search}${path}${qs ? "?" + qs : ""}`,
    );
    setValue(next);
  };
  return [value, set];
}
