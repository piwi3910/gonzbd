import type { Catalogue } from "../index.ts";
import { frActivity } from "./activity.ts";
import { frAdd } from "./add.ts";
import { frAuth } from "./auth.ts";
import { frCommon } from "./common.ts";
import { frDashboard } from "./dashboard.ts";
import { frDiagnostics } from "./diagnostics.ts";
import { frDscp } from "./dscp.ts";
import { frFailureReasons } from "./failureReasons.ts";
import { frForecast } from "./forecast.ts";
import { frFormat } from "./format.ts";
import { frHealth } from "./health.ts";
import { frImportMessages } from "./importMessages.ts";
import { frHistory } from "./history.ts";
import { frHttps } from "./https.ts";
import { frIndexers } from "./indexers.ts";
import { frJob } from "./job.ts";
import { frPluginManager } from "./pluginManager.ts";
import { frPlugins } from "./plugins.ts";
import { frQueue } from "./queue.ts";
import { frRemote } from "./remote.ts";
import { frScheduler } from "./scheduler.ts";
import { frServers } from "./servers.ts";
import { frSettingsA } from "./settingsA.ts";
import { frSettingsB } from "./settingsB.ts";
import { frSettingsC } from "./settingsC.ts";
import { frSetup } from "./setup.ts";
import { frSorting } from "./sorting.ts";
import { frShell } from "./shell.ts";
import { frStatistics } from "./statistics.ts";
import { frV2Import } from "./v2Import.ts";
import { frTabstatus } from "./tabstatus.ts";
import { frV2Settings } from "./v2Settings.ts";
import { frV2Notify } from "./v2Notify.ts";
import { frV2Users } from "./v2Users.ts";

// The French catalogue, loaded when French is chosen.
const fr = {
  ...frActivity,
  ...frAdd,
  ...frAuth,
  ...frCommon,
  ...frDashboard,
  ...frDiagnostics,
  ...frDscp,
  ...frFailureReasons,
  ...frForecast,
  ...frFormat,
  ...frHealth,
  ...frHistory,
  ...frHttps,
  ...frImportMessages,
  ...frIndexers,
  ...frJob,
  ...frPluginManager,
  ...frPlugins,
  ...frQueue,
  ...frRemote,
  ...frScheduler,
  ...frServers,
  ...frSettingsA,
  ...frSettingsB,
  ...frSettingsC,
  ...frSetup,
  ...frSorting,
  ...frShell,
  ...frStatistics,
  ...frTabstatus,
  ...frV2Settings,
  ...frV2Notify,
  ...frV2Import,
  ...frV2Users,
} satisfies Catalogue;

export default fr;
