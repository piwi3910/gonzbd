import { Alert, Button, Skeleton } from "../ds/index.ts";
import { t, useLanguage } from "../i18n/index.ts";
import { hrefFor } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { PluginFrame } from "./PluginFrame.tsx";
import { hasUI, pick, splitParam } from "./model.ts";
import { usePlugins } from "./store.ts";

/** A page a plugin declared, in a sandboxed frame below the usual page head. */
export function PluginPage({ param }: { param: string }) {
  const lang = useLanguage();
  const { plugins, loaded } = usePlugins();
  const [id, pageId] = splitParam(param);
  const plugin = plugins.find((p) => p.id === id);
  const page = plugin?.ui?.pages?.find((p) => p.id === pageId);

  if (!loaded)
    return (
      <div role="status" aria-busy="true">
        <span className="sr-only">{t("plugins.page.loading")}</span>
        <Skeleton height={28} width="30%" />
        <Skeleton height={320} />
      </div>
    );
  if (!plugin || !page || !hasUI(plugin))
    return (
      <>
        <PageHead
          eyebrow={t("plugins.page.eyebrow")}
          title={t("plugins.page.title")}
        />
        <Alert
          tone="warn"
          title={t("plugins.page.missing.title")}
          action={
            <Button
              size="sm"
              variant="secondary"
              onClick={() => (window.location.hash = hrefFor("dashboard"))}
            >
              {t("plugins.page.missing.back")}
            </Button>
          }
        >
          {t("plugins.page.missing.body")}
        </Alert>
      </>
    );
  const title = pick(page.title, lang);
  return (
    <>
      <PageHead eyebrow={plugin.name} title={title} />
      <PluginFrame
        key={`${plugin.id}/${page.id}`}
        plugin={plugin}
        entry={page.entry}
        kind="page"
        page={page.id}
        title={t("plugins.page.frameTitle", { title, plugin: plugin.name })}
      />
    </>
  );
}
