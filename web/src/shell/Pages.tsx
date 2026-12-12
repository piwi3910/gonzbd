import { Dashboard } from "../dashboard/Dashboard.tsx";
import { Diagnostics } from "../diagnostics/Diagnostics.tsx";
import { History } from "../history/History.tsx";
import { JobDetail } from "../job/JobDetail.tsx";
import { Queue } from "../queue/Queue.tsx";
import type { Route } from "../router.ts";
import { Servers } from "../servers/Servers.tsx";
import { ImportPage } from "../settings/ImportPage.tsx";
import { SchedulingSection } from "../settings/SchedulingSection.tsx";
import { Settings } from "../settings/Settings.tsx";
import { UsersPane } from "../settings/UsersPane.tsx";
import "../settings/settings.css";
import { StatesPage } from "../states/StatesPage.tsx";
import { PageHead } from "./PageHead.tsx";
import { Statistics } from "../statistics/Statistics.tsx";
import { Planned } from "./Planned.tsx";

/**
 * The screen for a route. Screens the design shows but that have no rebuilt
 * version yet keep the existing page components (or one of their sections)
 * inside the shell.
 */
export function Page({ route, param }: { route: Route; param: string }) {
  switch (route) {
    case "dashboard":
      return <Dashboard />;
    case "queue":
      return <Queue />;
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
      return (
        <>
          <PageHead eyebrow="Automation" title="Scheduler" />
          <SchedulingSection />
        </>
      );
    case "import":
      return <ImportPage />;
    case "api":
      return (
        <>
          <PageHead eyebrow="Settings" title="API and keys" />
          <UsersPane />
        </>
      );
    case "states":
      return <StatesPage />;
    case "statistics":
      return <Statistics />;
    case "activity":
    case "customize":
      return <Planned route={route} />;
  }
}
