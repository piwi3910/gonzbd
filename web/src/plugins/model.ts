import { apiUrl } from "../api/client.ts";

// What the interface knows of a plugin's additions (GONZBD-198): the ui section and the settings form of
// its manifest, as GET /api/v1/plugins lists them.

/** A text per locale; English is always there. */
export type Labels = Record<string, string>;

export interface PluginMenu {
  id: string;
  icon: string;
  label: Labels;
  page: string;
}
export interface PluginPageDef {
  id: string;
  title: Labels;
  entry: string;
}
export type PanelSlot = "job-detail" | "history-detail" | "dashboard";
export interface PluginPanelDef {
  id: string;
  slot: PanelSlot;
  title: Labels;
  entry: string;
  height?: number;
}
export interface PluginUI {
  dir?: string;
  menu?: PluginMenu[];
  pages?: PluginPageDef[];
  panels?: PluginPanelDef[];
}

export type FieldType =
  "text" | "secret" | "number" | "boolean" | "select" | "list";

export interface SettingsField {
  key: string;
  type: FieldType;
  label: Labels;
  help?: Labels;
  required?: boolean;
  default?: unknown;
  min?: number;
  max?: number;
  integer?: boolean;
  max_length?: number;
  max_items?: number;
  pattern?: string;
  placeholder?: string;
  options?: { value: string; label: Labels }[];
}

export interface PluginInfo {
  id: string;
  name: string;
  version: string;
  description?: string;
  kind: "js" | "wasm" | "remote";
  capabilities: string[];
  state: "enabled" | "disabled" | "unusable";
  enabled: boolean;
  settings?: { fields?: SettingsField[] };
  ui?: PluginUI;
}

export interface PluginSettingsView {
  values: Record<string, unknown>;
  secrets_set: string[];
}

/** "<plugin>/<page>" of the route "#/plugins/<plugin>/<page>". */
export function splitParam(param: string): [string, string] {
  const [id = "", page = ""] = param.split("/");
  return [id, page];
}

/** Where a plugin's files are served: relative to the page, so it works below a base path. */
export const pluginFileUrl = (
  p: Pick<PluginInfo, "id" | "version">,
  entry: string,
): string =>
  `${apiUrl(
    "plugin-ui/" +
      encodeURIComponent(p.id) +
      "/" +
      entry.split("/").map(encodeURIComponent).join("/"),
  )}?v=${encodeURIComponent(p.version)}`;

/** The text for a language: its own, else the language without region, else English. */
export function pick(l: Labels | undefined, lang: string): string {
  if (!l) return "";
  return l[lang] ?? l[lang.split("-")[0] ?? ""] ?? l.en ?? "";
}

/** True when the plugin is on and declares the ui capability: its pages and panels show. */
export const hasUI = (p: PluginInfo): boolean =>
  p.state === "enabled" && p.capabilities.includes("ui") && !!p.ui;

/** A menu entry of a plugin, with what the router needs. */
export interface MenuItem {
  /** Unique id: plugin and entry. */
  id: string;
  plugin: PluginInfo;
  icon: string;
  label: Labels;
  /** The route parameter that opens it: "<plugin>/<page>". */
  param: string;
}

export function menuItems(list: PluginInfo[]): MenuItem[] {
  const out: MenuItem[] = [];
  for (const p of list) {
    if (!hasUI(p)) continue;
    for (const m of p.ui?.menu ?? [])
      out.push({
        id: `plugin:${p.id}:${m.id}`,
        plugin: p,
        icon: m.icon,
        label: m.label,
        param: `${p.id}/${m.page}`,
      });
  }
  return out;
}

export interface PanelItem {
  key: string;
  plugin: PluginInfo;
  panel: PluginPanelDef;
}

export function panelsIn(list: PluginInfo[], slot: PanelSlot): PanelItem[] {
  const out: PanelItem[] = [];
  for (const p of list) {
    if (!hasUI(p)) continue;
    for (const panel of p.ui?.panels ?? [])
      if (panel.slot === slot)
        out.push({ key: `${p.id}:${panel.id}`, plugin: p, panel });
  }
  return out;
}

/** Plugins with a settings form, for the "Plugin settings" group; a plugin that cannot run has none. */
export const withSettings = (list: PluginInfo[]): PluginInfo[] =>
  list.filter(
    (p) => p.state !== "unusable" && (p.settings?.fields?.length ?? 0) > 0,
  );
