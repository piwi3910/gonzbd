import type { Catalogue } from "../index.ts";
import { ruActivity } from "./activity.ts";
import { ruAdd } from "./add.ts";
import { ruAuth } from "./auth.ts";
import { ruCommon } from "./common.ts";
import { ruDashboard } from "./dashboard.ts";
import { ruDiagnostics } from "./diagnostics.ts";
import { ruDscp } from "./dscp.ts";
import { ruFailureReasons } from "./failureReasons.ts";
import { ruForecast } from "./forecast.ts";
import { ruFormat } from "./format.ts";
import { ruHealth } from "./health.ts";
import { ruImportMessages } from "./importMessages.ts";
import { ruHistory } from "./history.ts";
import { ruHttps } from "./https.ts";
import { ruIndexers } from "./indexers.ts";
import { ruJob } from "./job.ts";
import { ruPluginManager } from "./pluginManager.ts";
import { ruPlugins } from "./plugins.ts";
import { ruQueue } from "./queue.ts";
import { ruRemote } from "./remote.ts";
import { ruScheduler } from "./scheduler.ts";
import { ruServers } from "./servers.ts";
import { ruSettingsA } from "./settingsA.ts";
import { ruSettingsB } from "./settingsB.ts";
import { ruSettingsC } from "./settingsC.ts";
import { ruSetup } from "./setup.ts";
import { ruSorting } from "./sorting.ts";
import { ruShell } from "./shell.ts";
import { ruStatistics } from "./statistics.ts";
import { ruV2Import } from "./v2Import.ts";
import { ruTabstatus } from "./tabstatus.ts";
import { ruV2Settings } from "./v2Settings.ts";
import { ruV2Notify } from "./v2Notify.ts";
import { ruV2Users } from "./v2Users.ts";

// The Russian catalogue, loaded when Russian is chosen.
const ru = {
  ...ruActivity,
  ...ruAdd,
  ...ruAuth,
  ...ruCommon,
  ...ruDashboard,
  ...ruDiagnostics,
  ...ruDscp,
  ...ruFailureReasons,
  ...ruForecast,
  ...ruFormat,
  ...ruHealth,
  ...ruHistory,
  ...ruHttps,
  ...ruImportMessages,
  ...ruIndexers,
  ...ruJob,
  ...ruPluginManager,
  ...ruPlugins,
  ...ruQueue,
  ...ruRemote,
  ...ruScheduler,
  ...ruServers,
  ...ruSettingsA,
  ...ruSettingsB,
  ...ruSettingsC,
  ...ruSetup,
  ...ruSorting,
  ...ruShell,
  ...ruStatistics,
  ...ruTabstatus,
  ...ruV2Settings,
  ...ruV2Notify,
  ...ruV2Import,
  ...ruV2Users,
} satisfies Catalogue;

export default ru;
