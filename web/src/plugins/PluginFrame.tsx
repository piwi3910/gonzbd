import { useEffect, useMemo, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { getLanguage, t, useLanguage } from "../i18n/index.ts";
import {
  createBridge,
  INIT,
  newSession,
  PROTOCOL,
  readTheme,
} from "./bridge.ts";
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
  const src = pluginFileUrl(plugin, entry);
  // The bridge talks to the one document the interface asked the frame to load, on a MessageChannel
  // made after that document's load event; the window is never listened to. A page that navigates
  // its own frame (to another plugin's page, a link, a redirect) causes a load the interface did not
  // start: its port is closed and the new document gets none, until the interface sets the frame's
  // address again (a different page).
  const loads = useRef(0);
  const portRef = useRef<MessagePort | null>(null);
  const session = useMemo(() => newSession(), [src]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    loads.current = 0;
    return () => {
      portRef.current?.close();
      portRef.current = null;
    };
  }, [src]);

  const bridge = useMemo(
    () =>
      createBridge(
        {
          plugin,
          kind,
          page,
          context: ctx ?? undefined,
          theme: () => readTheme(),
          locale: () => getLanguage(),
          navigate: (path) => {
            window.location.hash = "#/" + path;
            return true;
          },
          resize: setH,
          open: (url) => {
            // With noopener the browser returns no window, so a refused popup cannot be told.
            window.open(url, "_blank", "noopener,noreferrer");
            return true;
          },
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
        },
        session,
      ),
    [plugin, kind, page, ctx, session],
  );

  // A new bridge (the plugin's data was refreshed) takes over the port of the loaded document.
  useEffect(() => {
    if (portRef.current) bridge.attach(portRef.current);
    return () => bridge.detach();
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
        src={src}
        title={title}
        sandbox="allow-scripts"
        referrerPolicy="no-referrer"
        style={kind === "panel" ? { height: h } : undefined}
        onLoad={() => {
          loads.current += 1;
          if (loads.current > 1) {
            // Not a load the interface asked for: no port for this document, and none for the old one.
            bridge.detach();
            portRef.current?.close();
            portRef.current = null;
            return;
          }
          const win = ref.current?.contentWindow;
          if (!win) return;
          const ch = new MessageChannel();
          portRef.current = ch.port1;
          bridge.attach(ch.port1);
          // The page has no origin to name as the target.
          win.postMessage({ gonzbd: INIT, version: PROTOCOL }, "*", [ch.port2]);
        }}
        onError={() => setFailed(true)}
      />
    </>
  );
}
