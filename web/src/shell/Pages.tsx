import { Activity } from "../activity/Activity.tsx";
import { Dashboard } from "../dashboard/Dashboard.tsx";
import { MobileDashboard } from "../mobile/MobileDashboard.tsx";
import { useIsMobile } from "../mobile/useIsMobile.ts";
import { Diagnostics } from "../diagnostics/Diagnostics.tsx";
import { History } from "../history/History.tsx";
import { JobDetail } from "../job/JobDetail.tsx";
import { Queue } from "../queue/Queue.tsx";
import { Search } from "../search/Search.tsx";
import { t } from "../i18n/index.ts";
import type { Route } from "../router.ts";
import { PluginPage } from "../plugins/PluginPage.tsx";
import { Servers } from "../servers/Servers.tsx";
import { ImportPage } from "../settings/ImportPage.tsx";
import { Scheduler } from "../scheduler/Scheduler.tsx";
import { Settings } from "../settings/Settings.tsx";
import { UsersPane } from "../settings/UsersPane.tsx";
import "../settings/settings.css";
import { StatesPage } from "../states/StatesPage.tsx";
import { PageHead } from "./PageHead.tsx";
import { Statistics } from "../statistics/Statistics.tsx";
import { Customize } from "../customize/Customize.tsx";

/**
 * The screen for a route. Screens the design shows but that have no rebuilt
 * version yet keep the existing page components (or one of their sections)
 * inside the shell.
 */
export function Page({ route, param }: { route: Route; param: string }) {
  const mobile = useIsMobile();
  switch (route) {
    case "dashboard":
      return mobile ? <MobileDashboard /> : <Dashboard />;
    case "queue":
      return <Queue />;
    case "search":
      return <Search />;
    case "job":
      return <JobDetail id={param} />;
    case "add":
      // The Add NZB dialog is opened by the shell over the page behind it.
      return <Queue />;
    case "history":
      return <History />;
    case "servers":
      return <Servers />;
    case "diagnostics":
      return <Diagnostics />;
    case "settings":
    case "settings-storage":
    case "settings-backup":
    case "settings-users":
    case "settings-webhooks":
      return <Settings route={route} param={param} />;
    case "scheduler":
      return <Scheduler />;
    case "import":
      return <ImportPage />;
    case "api":
      return (
        <>
          <PageHead
            eyebrow={t("app.route.settings")}
            title={t("app.route.apiAndKeys")}
          />
          <UsersPane />
        </>
      );
    case "states":
      return <StatesPage />;
    case "statistics":
      return <Statistics />;
    case "activity":
      return <Activity />;
    case "customize":
      return <Customize />;
    case "plugin":
      return <PluginPage param={param} />;
    case "setup":
      return null; // the shell shows the wizard on its own, without its chrome
  }
}
