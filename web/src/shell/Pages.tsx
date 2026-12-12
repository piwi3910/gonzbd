import { Activity } from "../activity/Activity.tsx";
import { Dashboard } from "../dashboard/Dashboard.tsx";
import { Diagnostics } from "../diagnostics/Diagnostics.tsx";
import { History } from "../history/History.tsx";
import { JobDetail } from "../job/JobDetail.tsx";
import { Queue } from "../queue/Queue.tsx";
import type { Route } from "../router.ts";
import { Servers } from "../servers/Servers.tsx";
import { ApiKeysSection } from "../settings/ApiKeysSection.tsx";
import { BackupSection } from "../settings/BackupSection.tsx";
import { ImportSection } from "../settings/ImportSection.tsx";
import { SchedulingSection } from "../settings/SchedulingSection.tsx";
import { Settings } from "../settings/Settings.tsx";
import { StorageSection } from "../settings/StorageSection.tsx";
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
      return <Settings />;
    case "scheduler":
      return (
        <>
          <PageHead eyebrow="Automation" title="Scheduler" />
          <SchedulingSection />
        </>
      );
    case "settings-storage":
      return (
        <>
          <PageHead eyebrow="Settings" title="Storage" />
          <StorageSection />
        </>
      );
    case "settings-backup":
      return (
        <>
          <PageHead eyebrow="Settings" title="Backup" />
          <BackupSection />
        </>
      );
    case "import":
      return (
        <>
          <PageHead eyebrow="Settings" title="Import SABnzbd config" />
          <ImportSection />
        </>
      );
    case "api":
      return (
        <>
          <PageHead eyebrow="Settings" title="API and keys" />
          <ApiKeysSection />
        </>
      );
    case "states":
      return <StatesPage />;
    case "statistics":
      return <Statistics />;
    case "activity":
      return <Activity />;
    case "settings-users":
    case "settings-webhooks":
    case "customize":
      return <Planned route={route} />;
  }
}
