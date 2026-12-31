import type { Catalogue } from "../index.ts";
import { plActivity } from "./activity.ts";
import { plAdd } from "./add.ts";
import { plAuth } from "./auth.ts";
import { plCommon } from "./common.ts";
import { plDashboard } from "./dashboard.ts";
import { plDiagnostics } from "./diagnostics.ts";
import { plDscp } from "./dscp.ts";
import { plFailureReasons } from "./failureReasons.ts";
import { plForecast } from "./forecast.ts";
import { plFormat } from "./format.ts";
import { plHealth } from "./health.ts";
import { plImportMessages } from "./importMessages.ts";
import { plHistory } from "./history.ts";
import { plHttps } from "./https.ts";
import { plIndexers } from "./indexers.ts";
import { plJob } from "./job.ts";
import { plPluginManager } from "./pluginManager.ts";
import { plPlugins } from "./plugins.ts";
import { plQueue } from "./queue.ts";
import { plRemote } from "./remote.ts";
import { plScheduler } from "./scheduler.ts";
import { plServers } from "./servers.ts";
import { plSettingsA } from "./settingsA.ts";
import { plSettingsB } from "./settingsB.ts";
import { plSettingsC } from "./settingsC.ts";
import { plSetup } from "./setup.ts";
import { plSorting } from "./sorting.ts";
import { plShell } from "./shell.ts";
import { plStatistics } from "./statistics.ts";
import { plV2Import } from "./v2Import.ts";
import { plTabstatus } from "./tabstatus.ts";
import { plV2Settings } from "./v2Settings.ts";
import { plV2Notify } from "./v2Notify.ts";
import { plV2Users } from "./v2Users.ts";

// The Polish catalogue, loaded when Polish is chosen.
const pl = {
  ...plActivity,
  ...plAdd,
  ...plAuth,
  ...plCommon,
  ...plDashboard,
  ...plDiagnostics,
  ...plDscp,
  ...plFailureReasons,
  ...plForecast,
  ...plFormat,
  ...plHealth,
  ...plHistory,
  ...plHttps,
  ...plImportMessages,
  ...plIndexers,
  ...plJob,
  ...plPluginManager,
  ...plPlugins,
  ...plQueue,
  ...plRemote,
  ...plScheduler,
  ...plServers,
  ...plSettingsA,
  ...plSettingsB,
  ...plSettingsC,
  ...plSetup,
  ...plSorting,
  ...plShell,
  ...plStatistics,
  ...plTabstatus,
  ...plV2Settings,
  ...plV2Notify,
  ...plV2Import,
  ...plV2Users,
} satisfies Catalogue;

export default pl;
