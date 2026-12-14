import { useEffect, useMemo, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { getLanguage, t, useLanguage } from "../i18n/index.ts";
import { createBridge, readTheme } from "./bridge.ts";
import { pluginFileUrl, type PluginInfo } from "./model.ts";
import "./plugins.css";

/**
 * A plugin's page or panel in a sandboxed frame. The frame gets sandbox="allow-scripts" and nothing else:
 * no allow-same-origin, so it has no origin, no cookies and no access to this page; no allow-top-navigation,
 * no forms, no popups. It reaches gonzbd only through the bridge (bridge.ts).
 */
export function PluginFrame({
  plugin,
  entry,
  kind,
  page,
  title,
  height,
  context,
}: {
  plugin: PluginInfo;
  entry: string;
  kind: "page" | "panel";
  /** The id of the page or panel, told to the plugin. */
  page: string;
  /** The accessible name of the frame. */
  title: string;
  /** A panel's starting height in pixels. */
  height?: number;
  /** What the panel is about (for example the job), told to the plugin. */
  context?: Record<string, string>;
}) {
  const ref = useRef<HTMLIFrameElement>(null);
  // A new object for each render would remake the bridge: the context is compared by value.
  const contextKey = JSON.stringify(context ?? null);
  const ctx = useMemo(
    () => JSON.parse(contextKey) as Record<string, string> | null,
    [contextKey],
  );
  const lang = useLanguage();
  const [h, setH] = useState(height ?? 200);
  const [failed, setFailed] = useState(false);

  const bridge = useMemo(
    () =>
      createBridge({
        plugin,
        kind,
        page,
        context: ctx ?? undefined,
        frame: () => ref.current?.contentWindow ?? null,
        theme: () => readTheme(),
        locale: () => getLanguage(),
        navigate: (path) => {
          window.location.hash = "#/" + path;
          return true;
        },
        resize: setH,
        call: async (op, args) => {
          try {
            const r = await api<{ result: unknown }>(
              `/api/v1/plugins/${encodeURIComponent(plugin.id)}/bridge`,
              { method: "POST", body: { op, args } },
            );
            return r.result;
          } catch (e) {
            if (e instanceof ApiError)
              throw { reason: e.reason, message: e.detail || e.message };
            throw e;
          }
        },
      }),
    [plugin, kind, page, ctx],
  );

  useEffect(() => {
    const on = (ev: MessageEvent) => void bridge.onMessage(ev);
    window.addEventListener("message", on);
    return () => window.removeEventListener("message", on);
  }, [bridge]);

  useEffect(() => bridge.push("locale"), [bridge, lang]);
  useEffect(() => {
    const mo = new MutationObserver(() => bridge.push("theme"));
    mo.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["data-theme"],
    });
    return () => mo.disconnect();
  }, [bridge]);

  return (
    <>
      {failed && (
        <p className="gz-plugin__failed">{t("plugins.frame.failed")}</p>
      )}
      <iframe
        ref={ref}
        className={`gz-plugin-frame gz-plugin-frame--${kind}`}
        src={pluginFileUrl(plugin, entry)}
        title={title}
        sandbox="allow-scripts"
        referrerPolicy="no-referrer"
        style={kind === "panel" ? { height: h } : undefined}
        onError={() => setFailed(true)}
      />
    </>
  );
}
