import { t, type MessageKey } from "../i18n/index.ts";
import type { Route } from "../router.ts";
import { pluginsSnapshot } from "../plugins/store.ts";

export interface PaneDef {
  id: string;
  /** The title in the language in force (read when drawn, so it follows a switch). */
  readonly label: string;
  icon: string;
  /** The group heading this pane starts, in the language in force. */
  readonly group?: string;
  labelKey: MessageKey;
  groupKey?: MessageKey;
}

const plain = (k: MessageKey): string => (t as (k: MessageKey) => string)(k);

function pane(
  id: string,
  labelKey: MessageKey,
  icon: string,
  groupKey?: MessageKey,
): PaneDef {
  return {
    id,
    icon,
    labelKey,
    groupKey,
    get label() {
      return plain(labelKey);
    },
    get group() {
      return groupKey ? plain(groupKey) : undefined;
    },
  };
}

/**
 * The settings navigation of the v2 design (G2Settings): eleven panes, plus the RSS feeds until the
 * Discover page takes them over. A pane the design merges keeps its old content as a section of the
 * pane it moved to (MERGED), and its old address redirects there (router.ts).
 */
export const PANES: PaneDef[] = [
  pane(
    "general",
    "settings.panes.general",
    "settings",
    "settings.panes.group.core",
  ),
  pane("protocols", "settings.panes.protocols", "layers"),
  pane("storage", "settings.panes.storage", "hard-drive"),
  pane("pp", "settings.panes.pp", "wrench"),
  pane("arr", "settings.panes.arr", "plug", "settings.panes.group.connect"),
  pane("notify", "settings.panes.notify", "bell"),
  pane("plugins", "settings.panes.plugins", "puzzle"),
  pane("rss", "settings.panes.rss", "rss"),
  pane(
    "users",
    "settings.panes.users",
    "users",
    "settings.panes.group.security",
  ),
  pane("network", "settings.panes.network", "globe"),
  pane(
    "backup",
    "settings.panes.backup",
    "archive",
    "settings.panes.group.system",
  ),
  pane("about", "settings.panes.about", "info"),
];

/**
 * The pages of settings before the v2 merge (the sections the pane bodies are built from), in the
 * order a pane shows them. Settings.tsx renders one body per entry; a Settings agent that rebuilds a
 * pane replaces its entry.
 */
export type SectionId =
  | "general"
  | "appearance"
  | "downloads"
  | "storage"
  | "sorting"
  | "watch"
  | "pp"
  | "integrations"
  | "notifications"
  | "webhooks"
  | "app"
  | "plugins"
  | "rss"
  | "users"
  | "network"
  | "metrics"
  | "backup"
  | "about";

/** The names of the sections the panes merge: their old pane titles, kept for the old addresses and the crumbs. */
const SECTIONS: PaneDef[] = [
  pane("appearance", "settings.panes.appearance", "palette"),
  pane("downloads", "settings.panes.downloads", "download"),
  pane("sorting", "settings.panes.sorting", "folder-tree"),
  pane("watch", "settings.panes.watch", "folder-input"),
  pane("integrations", "settings.panes.integrations", "plug"),
  pane("notifications", "settings.panes.notifications", "bell"),
  pane("webhooks", "settings.panes.webhooks", "plug-zap"),
  pane("app", "settings.panes.app", "smartphone"),
  pane("metrics", "settings.panes.metrics", "activity"),
];

export const MERGED: Record<string, SectionId[]> = {
  general: ["general", "appearance"],
  protocols: ["downloads"],
  storage: ["storage", "sorting", "watch"],
  pp: ["pp"],
  arr: ["integrations"],
  notify: ["notifications", "webhooks", "app"],
  plugins: ["plugins"],
  rss: ["rss"],
  users: ["users"],
  network: ["network", "metrics"],
  backup: ["backup"],
  about: ["about"],
};

/**
 * The pane an old pane address moved to (and the section it is now): the redirects of router.ts and
 * the lookup of paneFor are built from this one table. A pane that kept its id is not listed.
 */
export const MOVED_PANES: Record<
  string,
  { pane: string; section?: SectionId }
> = {
  downloads: { pane: "protocols" },
  integrations: { pane: "arr" },
  notifications: { pane: "notify" },
  webhooks: { pane: "notify", section: "webhooks" },
  app: { pane: "notify", section: "app" },
  metrics: { pane: "network", section: "metrics" },
  watch: { pane: "storage", section: "watch" },
  sorting: { pane: "storage", section: "sorting" },
  appearance: { pane: "general", section: "appearance" },
};

export const DEFAULT_PANE = "general";

/** The id of a plugin's pane starts with this ("plugin.<id>"; a plugin id has no dot). */
export const PLUGIN_PANE = "plugin.";

/** The pane a settings route shows. */
export function paneFor(route: Route, param: string): string {
  switch (route) {
    case "settings-storage":
      return "storage";
    case "settings-backup":
      return "backup";
    case "settings-users":
    case "api":
      return "users";
    case "settings-webhooks":
      return "notify";
  }
  const id = param.split("/")[0] ?? "";
  if (id.startsWith(PLUGIN_PANE)) return id;
  if (PANES.some((p) => p.id === id)) return id;
  return MOVED_PANES[id]?.pane ?? DEFAULT_PANE;
}

/** The section of a pane an old address points at ("#/settings/sorting" once meant the Sorting pane), or "". */
export function sectionFor(route: Route, param: string): string {
  if (route === "settings-webhooks") return "webhooks";
  const id = param.split("/")[0] ?? "";
  return MOVED_PANES[id]?.section ?? "";
}

/** The row of a pane a route points at ("#/settings/integrations/path-mapping"), or "". */
export const rowFor = (param: string): string => param.split("/")[1] ?? "";

export const paneLabel = (id: string): string =>
  PANES.find((p) => p.id === id)?.label ??
  SECTIONS.find((p) => p.id === id)?.label ??
  (id.startsWith(PLUGIN_PANE)
    ? pluginsSnapshot().find((p) => p.id === id.slice(PLUGIN_PANE.length))?.name
    : undefined) ??
  t("settings.panes.settings");
