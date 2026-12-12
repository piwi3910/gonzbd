import { useState } from "react";
import { api } from "../api/client.ts";
import { Button, SettingsLayout } from "../ds/index.ts";
import { navigate } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { useToasts } from "../ui/toasts.tsx";
import { BackupPane } from "./BackupPane.tsx";
import { PlannedPane, type Push } from "./common.tsx";
import { DownloadsPane } from "./DownloadsPane.tsx";
import { errorText } from "./helpers.ts";
import { IntegrationsPane } from "./IntegrationsPane.tsx";
import { NotificationsSlot } from "./NotificationsSlot.tsx";
import { PANES, paneFor, paneLabel } from "./panes.ts";
import { PostProcessSection } from "./PostProcessSection.tsx";
import { StoragePane } from "./StoragePane.tsx";
import { UsersPane } from "./UsersPane.tsx";
import { WatchSection } from "./WatchSection.tsx";
import "./panes.css";

const PLANNED: Record<string, { icon: string; text: string }> = {
  general: {
    icon: "settings",
    text: "General options such as the instance name and language arrive with a later release.",
  },
  webhooks: {
    icon: "webhook",
    text: "Outgoing webhooks on job events and the mobile app arrive with the webhooks screen.",
  },
  network: {
    icon: "globe",
    text: "Proxy and listen settings are set in the container configuration for now.",
  },
  appearance: {
    icon: "palette",
    text: "The theme follows the toggle in the top bar; more options arrive later.",
  },
  about: {
    icon: "info",
    text: "Version details and update checks arrive with a later release.",
  },
};

function Body({
  pane,
  push,
  tick,
}: {
  pane: string;
  push: Push;
  tick: number;
}) {
  switch (pane) {
    case "downloads":
      return <DownloadsPane push={push} />;
    case "storage":
      return <StoragePane push={push} />;
    case "pp":
      return <PostProcessSection push={push} />;
    case "integrations":
      return <IntegrationsPane push={push} />;
    case "notifications":
      return <NotificationsSlot />;
    case "watch":
      return <WatchSection push={push} />;
    case "users":
      return <UsersPane />;
    case "backup":
      return <BackupPane push={push} tick={tick} />;
  }
  const p = PLANNED[pane];
  return (
    <PlannedPane
      title={paneLabel(pane)}
      icon={p?.icon ?? "construction"}
      text={p?.text ?? "This pane is not built yet."}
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
        title: "Backup made",
        body: `${b.name} is in the list on Backup and import.`,
      });
      setTick((t) => t + 1);
    } catch (e) {
      push({ tone: "bad", title: "The backup failed", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <PageHead
        eyebrow="Configuration"
        title="Settings"
        sub="Changes apply when saved; each section shows what it affects"
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="folder-input"
              onClick={() => navigate("import")}
            >
              Import sabnzbd.ini
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="archive"
              disabled={busy}
              onClick={() => void backUp()}
            >
              Back up now
            </Button>
          </>
        }
      />
      <SettingsLayout
        className="gz-settings"
        items={PANES}
        value={pane}
        onChange={(id) => {
          if (id === "scheduling") navigate("scheduler");
          else navigate("settings", id);
        }}
      >
        <div className="gz-set-body" key={pane}>
          <Body pane={pane} push={push} tick={tick} />
        </div>
      </SettingsLayout>
      {node}
    </>
  );
}
