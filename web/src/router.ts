import { useEffect, useState } from "react";
import { paneFor, paneLabel } from "./settings/panes.ts";

// A hash router works under any base path without server support for deep
// links. Every screen of the design has a route; the ones not rebuilt yet
// render the existing pages (or a "planned" page) inside the shell.

export type Route =
  | "dashboard"
  | "queue"
  | "job"
  | "add"
  | "history"
  | "servers"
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
  | "states";

interface RouteInfo {
  route: Route;
  /** Hash path without "#/". */
  path: string;
  label: string;
  /** Breadcrumb trail after the product name; the last entry is the page. */
  crumbs: string[];
}

export const ROUTE_TABLE: RouteInfo[] = [
  {
    route: "dashboard",
    path: "dashboard",
    label: "Dashboard",
    crumbs: ["Dashboard"],
  },
  { route: "queue", path: "queue", label: "Queue", crumbs: ["Queue"] },
  { route: "job", path: "job", label: "Job", crumbs: ["Queue", "Job"] },
  { route: "add", path: "add", label: "Add NZB", crumbs: ["Queue", "Add NZB"] },
  { route: "history", path: "history", label: "History", crumbs: ["History"] },
  { route: "servers", path: "servers", label: "Servers", crumbs: ["Servers"] },
  {
    route: "statistics",
    path: "statistics",
    label: "Statistics",
    crumbs: ["Statistics"],
  },
  {
    route: "scheduler",
    path: "scheduler",
    label: "Scheduler",
    crumbs: ["Scheduler"],
  },
  {
    route: "diagnostics",
    path: "diagnostics",
    label: "Diagnostics",
    crumbs: ["Diagnostics"],
  },
  {
    route: "activity",
    path: "activity",
    label: "Activity log",
    crumbs: ["Activity log"],
  },
  {
    route: "settings",
    path: "settings",
    label: "Settings",
    crumbs: ["Settings"],
  },
  {
    route: "settings-storage",
    path: "settings/storage",
    label: "Storage",
    crumbs: ["Settings", "Storage"],
  },
  {
    route: "settings-backup",
    path: "settings/backup",
    label: "Backup",
    crumbs: ["Settings", "Backup"],
  },
  {
    route: "settings-users",
    path: "settings/users",
    label: "Users",
    crumbs: ["Settings", "Users"],
  },
  {
    route: "settings-webhooks",
    path: "settings/webhooks",
    label: "3rd-party integrations",
    crumbs: ["Settings", "3rd-party integrations"],
  },
  {
    route: "import",
    path: "import",
    label: "Import",
    crumbs: ["Settings", "Import from SABnzbd"],
  },
  {
    route: "api",
    path: "api",
    label: "API",
    crumbs: ["Settings", "API and keys"],
  },
  {
    route: "customize",
    path: "customize",
    label: "Customize",
    crumbs: ["Dashboard", "Customize"],
  },
  { route: "setup", path: "setup", label: "Setup", crumbs: ["Setup"] },
  { route: "states", path: "states", label: "States", crumbs: ["States"] },
];

/** Entries of the sidebar, in order, with the route that highlights each. */
export const NAV: { route: Route; label: string; icon: string }[] = [
  { route: "dashboard", label: "Dashboard", icon: "layout-dashboard" },
  { route: "queue", label: "Queue", icon: "download" },
  { route: "history", label: "History", icon: "history" },
  { route: "servers", label: "Servers", icon: "server" },
  { route: "statistics", label: "Statistics", icon: "chart-column" },
  { route: "scheduler", label: "Scheduler", icon: "calendar-clock" },
  { route: "diagnostics", label: "Diagnostics", icon: "activity" },
  { route: "activity", label: "Activity log", icon: "scroll-text" },
  { route: "settings", label: "Settings", icon: "settings" },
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

export function parseHash(hash: string): Location {
  const clean = hash.replace(/^#\/?/, "").split(/[?]/)[0] ?? "";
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

/** The breadcrumb of a screen; the settings screens end in the name of their pane. */
export function crumbsFor(r: Route, param: string): string[] {
  if (r === "settings" || r.startsWith("settings-"))
    return ["Settings", paneLabel(paneFor(r, param))];
  return infoFor(r).crumbs;
}

export const hrefFor = (r: Route, param = "") =>
  `#/${infoFor(r).path}${param ? "/" + encodeURIComponent(param) : ""}`;

export function useLocation(): Location {
  const [loc, setLoc] = useState<Location>(() =>
    parseHash(window.location.hash),
  );
  useEffect(() => {
    const on = () => setLoc(parseHash(window.location.hash));
    window.addEventListener("hashchange", on);
    return () => window.removeEventListener("hashchange", on);
  }, []);
  return loc;
}

export const useRoute = (): Route => useLocation().route;

export function navigate(r: Route, param = "") {
  window.location.hash = hrefFor(r, param);
}
