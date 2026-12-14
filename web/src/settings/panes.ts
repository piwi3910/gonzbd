import type { Route } from "../router.ts";

export interface PaneDef {
  id: string;
  label: string;
  icon: string;
  group?: string;
}

/** The settings navigation of the SettingsStorage and SettingsBackup artboards. */
export const PANES: PaneDef[] = [
  { id: "general", label: "General", icon: "settings", group: "Core" },
  { id: "downloads", label: "Downloads", icon: "download" },
  { id: "storage", label: "Storage and categories", icon: "hard-drive" },
  { id: "pp", label: "Post-processing", icon: "wrench" },
  { id: "sorting", label: "Sorting", icon: "folder-tree" },
  {
    id: "integrations",
    label: "API access",
    icon: "plug",
    group: "Connect",
  },
  { id: "notifications", label: "Notifications", icon: "bell" },
  { id: "webhooks", label: "3rd-party integrations", icon: "plug-zap" },
  { id: "app", label: "Phone and desktop app", icon: "smartphone" },
  { id: "metrics", label: "Metrics", icon: "activity" },
  { id: "watch", label: "Watched folder", icon: "folder-input" },
  { id: "rss", label: "RSS feeds", icon: "rss" },
  { id: "users", label: "Users", icon: "users", group: "Security" },
  { id: "network", label: "Network and proxy", icon: "globe" },
  {
    id: "backup",
    label: "Backup and import",
    icon: "archive",
    group: "System",
  },
  { id: "appearance", label: "Appearance", icon: "palette" },
  { id: "about", label: "About and updates", icon: "info" },
];

export const DEFAULT_PANE = "integrations";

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
  return PANES.some((p) => p.id === id) ? id : DEFAULT_PANE;
}

/** The row of a pane a route points at ("#/settings/integrations/path-mapping"), or "". */
export const rowFor = (param: string): string => param.split("/")[1] ?? "";

export const paneLabel = (id: string): string =>
  PANES.find((p) => p.id === id)?.label ?? "Settings";
