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

/** The settings navigation of the SettingsStorage and SettingsBackup artboards. */
export const PANES: PaneDef[] = [
  pane(
    "general",
    "settings.panes.general",
    "settings",
    "settings.panes.group.core",
  ),
  pane("downloads", "settings.panes.downloads", "download"),
  pane("storage", "settings.panes.storage", "hard-drive"),
  pane("pp", "settings.panes.pp", "wrench"),
  pane("sorting", "settings.panes.sorting", "folder-tree"),
  pane(
    "integrations",
    "settings.panes.integrations",
    "plug",
    "settings.panes.group.connect",
  ),
  pane("notifications", "settings.panes.notifications", "bell"),
  pane("webhooks", "settings.panes.webhooks", "plug-zap"),
  pane("app", "settings.panes.app", "smartphone"),
  pane("metrics", "settings.panes.metrics", "activity"),
  pane("watch", "settings.panes.watch", "folder-input"),
  pane("indexers", "settings.panes.indexers", "search"),
  pane("rss", "settings.panes.rss", "rss"),
  pane("plugins", "settings.panes.plugins", "puzzle"),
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
  pane("appearance", "settings.panes.appearance", "palette"),
  pane("about", "settings.panes.about", "info"),
];

export const DEFAULT_PANE = "integrations";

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
      return "webhooks";
  }
  const id = param.split("/")[0] ?? "";
  if (id.startsWith(PLUGIN_PANE)) return id;
  return PANES.some((p) => p.id === id) ? id : DEFAULT_PANE;
}

/** The row of a pane a route points at ("#/settings/integrations/path-mapping"), or "". */
export const rowFor = (param: string): string => param.split("/")[1] ?? "";

export const paneLabel = (id: string): string =>
  PANES.find((p) => p.id === id)?.label ??
  (id.startsWith(PLUGIN_PANE)
    ? pluginsSnapshot().find((p) => p.id === id.slice(PLUGIN_PANE.length))?.name
    : undefined) ??
  t("settings.panes.settings");
