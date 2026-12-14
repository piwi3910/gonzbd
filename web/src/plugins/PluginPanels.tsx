import { t, useLanguage } from "../i18n/index.ts";
import { PluginFrame } from "./PluginFrame.tsx";
import { panelsIn, pick, type PanelSlot } from "./model.ts";
import { usePlugins } from "./store.ts";

/**
 * The panels plugins declared for a slot of the interface, each in a card with its title and the name of
 * the plugin that supplies it, so a person can tell what is gonzbd's own and what is a plugin's.
 */
export function PluginPanels({
  slot,
  context,
}: {
  slot: PanelSlot;
  /** What the panel is about, told to the plugin: the job of a job page. */
  context?: Record<string, string>;
}) {
  const lang = useLanguage();
  const { plugins } = usePlugins();
  const items = panelsIn(plugins, slot);
  if (items.length === 0) return null;
  return (
    <>
      {items.map(({ key, plugin, panel }) => {
        const title = pick(panel.title, lang);
        return (
          <section
            key={key}
            className="az-card gz-panel gz-plugin-panel"
            aria-label={t("plugins.panel.aria", { title, plugin: plugin.name })}
            data-plugin-panel={key}
          >
            <div className="gz-panel__head">
              <h2 className="gz-panel__title">{title}</h2>
              <span className="gz-plugin-panel__by">
                {t("plugins.panel.by", { plugin: plugin.name })}
              </span>
            </div>
            <PluginFrame
              plugin={plugin}
              entry={panel.entry}
              kind="panel"
              page={panel.id}
              context={context}
              height={panel.height}
              title={t("plugins.page.frameTitle", {
                title,
                plugin: plugin.name,
              })}
            />
          </section>
        );
      })}
    </>
  );
}
