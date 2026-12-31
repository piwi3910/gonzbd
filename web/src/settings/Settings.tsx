import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { Button, EmptyState, SettingsLayout } from "../ds/index.ts";
import { navigate } from "../router.ts";
import { PageHeader } from "../v2/index.ts";
import { LeaveGuard, SaveBar, useUnsavedGuard } from "./unsaved.tsx";
import { useToasts } from "../ui/toasts.tsx";
import { AboutPane } from "./AboutPane.tsx";
import { AppSection } from "./AppSection.tsx";
import { AppearancePane } from "./AppearancePane.tsx";
import { TabStatusSection } from "./TabStatusSection.tsx";
import { BackupPane } from "./BackupPane.tsx";
import { PlannedPane, type Push } from "./common.tsx";
import { DownloadsPane } from "./DownloadsPane.tsx";
import { GeneralPane } from "./GeneralPane.tsx";
import { t } from "../i18n/index.ts";
import { errorText } from "./helpers.ts";
import { IntegrationsPane } from "./IntegrationsPane.tsx";
import { NetworkPane } from "./NetworkPane.tsx";
import { MetricsSection } from "./MetricsSection.tsx";
import { NotificationLog } from "./NotificationLog.tsx";
import { NotificationsSlot } from "./NotificationsSlot.tsx";
import {
  MERGED,
  PANES,
  PLUGIN_PANE,
  paneFor,
  paneLabel,
  rowFor,
  sectionFor,
  type SectionId,
} from "./panes.ts";
import { PluginsPane } from "./PluginsPane.tsx";
import { PluginSettings } from "../plugins/PluginSettings.tsx";
import { withSettings } from "../plugins/model.ts";
import { usePlugins } from "../plugins/store.ts";
import { PostProcessSection } from "./PostProcessSection.tsx";
import { RssPane } from "./RssPane.tsx";
import { SortingPane } from "./SortingPane.tsx";
import { StoragePane } from "./StoragePane.tsx";
import { UsersPane } from "./UsersPane.tsx";
import { WatchSection } from "./WatchSection.tsx";
import { ThirdPartyPane } from "./ThirdPartyPane.tsx";
import "./panes.css";
import "./v2.css";

/** One section of a pane: the page it was before the v2 panes merged them. */
function Section({
  pane,
  row,
  push,
  tick,
}: {
  pane: SectionId;
  row: string;
  push: Push;
  tick: number;
}) {
  switch (pane) {
    case "downloads":
      return <DownloadsPane push={push} />;
    case "storage":
      return <StoragePane push={push} />;
    case "pp":
      return <PostProcessSection push={push} only="unpacking" />;
    case "sorting":
      return <SortingPane push={push} />;
    case "integrations":
      return <IntegrationsPane push={push} row={row} />;
    case "notifications":
      return (
        <>
          <NotificationsSlot />
          <NotificationLog />
        </>
      );
    case "watch":
      return <WatchSection push={push} />;
    case "rss":
      return <RssPane push={push} />;
    case "plugins":
      return <PluginsPane push={push} />;
    case "users":
      return <UsersPane />;
    case "webhooks":
      return <ThirdPartyPane push={push} />;
    case "app":
      return <AppSection push={push} />;
    case "metrics":
      return <MetricsSection push={push} />;
    case "backup":
      return <BackupPane push={push} tick={tick} />;
    case "general":
      return <GeneralPane push={push} />;
    case "network":
      return <NetworkPane push={push} />;
    case "appearance":
      return (
        <>
          <AppearancePane push={push} />
          <TabStatusSection />
        </>
      );
    case "about":
      return <AboutPane push={push} />;
  }
  return (
    <PlannedPane
      title={paneLabel(pane)}
      icon="construction"
      text={t("settings.settings.notBuilt")}
    />
  );
}

/**
 * The body of a pane: the sections it merges, one after the other. An old address that pointed at one
 * of them ("#/settings/sorting", now "#/settings/storage/sorting") shows that section alone, as the
 * old page did; the pane's own entry in the navigation shows all of them.
 */
function Body({
  pane,
  row,
  section,
  push,
  tick,
}: {
  pane: string;
  row: string;
  section: string;
  push: Push;
  tick: number;
}) {
  if (pane.startsWith(PLUGIN_PANE))
    return <PluginBody id={pane.slice(PLUGIN_PANE.length)} push={push} />;
  const all = MERGED[pane] ?? [];
  const one = all.find(
    (id) => id === section || (row === id && all.length > 1),
  );
  const shown = one ? [one] : all;
  return (
    <>
      {shown.map((id) => (
        <div key={id} id={`pane-${id}`} className="gz-set-section">
          <Section
            pane={id}
            // The row of an address belongs to the first section (the API access rows of Sonarr and Radarr).
            row={id === all[0] ? row : ""}
            push={push}
            tick={tick}
          />
        </div>
      ))}
    </>
  );
}

/** The settings form of one plugin. */
function PluginBody({ id, push }: { id: string; push: Push }) {
  const { plugins, loaded } = usePlugins();
  const plugin = withSettings(plugins).find((p) => p.id === id);
  if (!plugin)
    return loaded ? (
      <section className="az-card gz-set-box gz-set-planned">
        <EmptyState
          icon="puzzle"
          title={t("plugins.settings.missing.title")}
          description={t("plugins.settings.missing.body")}
        />
      </section>
    ) : null;
  return <PluginSettings plugin={plugin} push={push} />;
}

/** The line under the pane's title (the v2 design: one sentence on what the pane holds). */
function paneSub(pane: string): string {
  // i18n: settings.v2.sub.*
  const key = `settings.v2.sub.${pane.startsWith(PLUGIN_PANE) ? "plugin" : pane}`;
  return (t as (k: string) => string)(key);
}

export function Settings({
  route = "settings",
  param = "",
}: {
  route?: Parameters<typeof paneFor>[0];
  param?: string;
}) {
  const pane = paneFor(route, param);
  const { plugins } = usePlugins();
  // One pane per plugin that declares a settings form, in a group of their own before System.
  const items = [
    ...PANES.slice(
      0,
      PANES.findIndex((p) => p.id === "backup"),
    ),
    ...withSettings(plugins).map((p) => ({
      id: PLUGIN_PANE + p.id,
      label: p.name,
      icon: "puzzle",
      group: t("settings.panes.group.plugins"),
    })),
    ...PANES.slice(PANES.findIndex((p) => p.id === "backup")),
  ];
  const { push: toast, node } = useToasts();
  const guard = useUnsavedGuard();
  const { saved, reset } = guard;
  // A success toast right after a click on a card's Save is that card's save: it is clean again.
  const push = useCallback<Push>(
    (item) => {
      toast(item);
      if (item.tone === "good") saved();
    },
    [toast, saved],
  );
  useEffect(() => reset(), [pane, reset]);
  const [busy, setBusy] = useState(false);
  const [tick, setTick] = useState(0);

  async function backUp() {
    setBusy(true);
    try {
      const b = await api<{ name: string }>("/api/v1/backups", {
        method: "POST",
      });
      push({
        tone: "good",
        title: t("settings.settings.backupMade"),
        body: t("settings.settings.backupMade.body", { name: b.name }),
      });
      setTick((t) => t + 1);
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.settings.backupFailed"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <LeaveGuard names={guard.list.map((u) => u.title)}>
      <PageHeader
        crumbs={[
          { label: "Gonzo", href: "#/overview" },
          { label: t("settings.settings.title"), href: "#/settings" },
          { label: paneLabel(pane) },
        ]}
        title={paneLabel(pane)}
        sub={paneSub(pane)}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="folder-input"
              onClick={() => navigate("import")}
            >
              {t("settings.settings.importIni")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="archive"
              disabled={busy}
              onClick={() => void backUp()}
            >
              {t("settings.settings.backUpNow")}
            </Button>
          </>
        }
      />
      <SettingsLayout
        className="gz-settings"
        items={items}
        value={pane}
        onChange={(id) => navigate("settings", id)}
      >
        <div className="gz-set-body" key={`${pane}.${guard.epoch}`}>
          <div ref={guard.attach} className="gz-set-body__guard">
            <Body
              pane={pane}
              row={rowFor(param)}
              section={sectionFor(route, param)}
              push={push}
              tick={tick}
            />
          </div>
          <SaveBar
            list={guard.list}
            onSave={guard.saveAll}
            onDiscard={guard.discard}
          />
        </div>
      </SettingsLayout>
      {node}
    </LeaveGuard>
  );
}
