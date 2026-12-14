import { useState } from "react";
import { api } from "../api/client.ts";
import { Button, SettingsLayout } from "../ds/index.ts";
import { navigate } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { useToasts } from "../ui/toasts.tsx";
import { AboutPane } from "./AboutPane.tsx";
import { AppSection } from "./AppSection.tsx";
import { AppearancePane } from "./AppearancePane.tsx";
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
import { PANES, paneFor, paneLabel, rowFor } from "./panes.ts";
import { PluginsPane } from "./PluginsPane.tsx";
import { PostProcessSection } from "./PostProcessSection.tsx";
import { IndexersPane } from "./IndexersPane.tsx";
import { RssPane } from "./RssPane.tsx";
import { SortingPane } from "./SortingPane.tsx";
import { StoragePane } from "./StoragePane.tsx";
import { UsersPane } from "./UsersPane.tsx";
import { WatchSection } from "./WatchSection.tsx";
import { ThirdPartyPane } from "./ThirdPartyPane.tsx";
import "./panes.css";

function Body({
  pane,
  row,
  push,
  tick,
}: {
  pane: string;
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
    case "indexers":
      return <IndexersPane push={push} />;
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
      return <AppearancePane push={push} />;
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

export function Settings({
  route = "settings",
  param = "",
}: {
  route?: Parameters<typeof paneFor>[0];
  param?: string;
}) {
  const pane = paneFor(route, param);
  const { push, node } = useToasts();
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
    <>
      <PageHead
        eyebrow={t("settings.settings.eyebrow")}
        title={t("settings.settings.title")}
        sub={t("settings.settings.sub")}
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
        items={PANES}
        value={pane}
        onChange={(id) => navigate("settings", id)}
      >
        <div className="gz-set-body" key={pane}>
          <Body pane={pane} row={rowFor(param)} push={push} tick={tick} />
        </div>
      </SettingsLayout>
      {node}
    </>
  );
}
