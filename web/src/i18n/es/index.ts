import type { Catalogue } from "../index.ts";
import { esActivity } from "./activity.ts";
import { esAdd } from "./add.ts";
import { esAuth } from "./auth.ts";
import { esCommon } from "./common.ts";
import { esDashboard } from "./dashboard.ts";
import { esDiagnostics } from "./diagnostics.ts";
import { esDscp } from "./dscp.ts";
import { esFailureReasons } from "./failureReasons.ts";
import { esForecast } from "./forecast.ts";
import { esFormat } from "./format.ts";
import { esHealth } from "./health.ts";
import { esImportMessages } from "./importMessages.ts";
import { esHistory } from "./history.ts";
import { esHttps } from "./https.ts";
import { esIndexers } from "./indexers.ts";
import { esJob } from "./job.ts";
import { esPluginManager } from "./pluginManager.ts";
import { esPlugins } from "./plugins.ts";
import { esQueue } from "./queue.ts";
import { esRemote } from "./remote.ts";
import { esScheduler } from "./scheduler.ts";
import { esServers } from "./servers.ts";
import { esSettingsA } from "./settingsA.ts";
import { esSettingsB } from "./settingsB.ts";
import { esSettingsC } from "./settingsC.ts";
import { esSetup } from "./setup.ts";
import { esSorting } from "./sorting.ts";
import { esShell } from "./shell.ts";
import { esStatistics } from "./statistics.ts";
import { esV2Import } from "./v2Import.ts";
import { esTabstatus } from "./tabstatus.ts";
import { esV2Settings } from "./v2Settings.ts";
import { esV2Notify } from "./v2Notify.ts";
import { esV2Users } from "./v2Users.ts";

// The Spanish catalogue, loaded when Spanish is chosen.
const es = {
  ...esActivity,
  ...esAdd,
  ...esAuth,
  ...esCommon,
  ...esDashboard,
  ...esDiagnostics,
  ...esDscp,
  ...esFailureReasons,
  ...esForecast,
  ...esFormat,
  ...esHealth,
  ...esHistory,
  ...esHttps,
  ...esImportMessages,
  ...esIndexers,
  ...esJob,
  ...esPluginManager,
  ...esPlugins,
  ...esQueue,
  ...esRemote,
  ...esScheduler,
  ...esServers,
  ...esSettingsA,
  ...esSettingsB,
  ...esSettingsC,
  ...esSetup,
  ...esSorting,
  ...esShell,
  ...esStatistics,
  ...esTabstatus,
  ...esV2Settings,
  ...esV2Notify,
  ...esV2Import,
  ...esV2Users,
} satisfies Catalogue;

export default es;
