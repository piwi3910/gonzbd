import type { Catalogue } from "../index.ts";
import { svActivity } from "./activity.ts";
import { svAdd } from "./add.ts";
import { svAuth } from "./auth.ts";
import { svCommon } from "./common.ts";
import { svDashboard } from "./dashboard.ts";
import { svDiagnostics } from "./diagnostics.ts";
import { svDscp } from "./dscp.ts";
import { svFailureReasons } from "./failureReasons.ts";
import { svForecast } from "./forecast.ts";
import { svFormat } from "./format.ts";
import { svHealth } from "./health.ts";
import { svImportMessages } from "./importMessages.ts";
import { svHistory } from "./history.ts";
import { svHttps } from "./https.ts";
import { svIndexers } from "./indexers.ts";
import { svJob } from "./job.ts";
import { svPluginManager } from "./pluginManager.ts";
import { svPlugins } from "./plugins.ts";
import { svQueue } from "./queue.ts";
import { svRemote } from "./remote.ts";
import { svScheduler } from "./scheduler.ts";
import { svServers } from "./servers.ts";
import { svSettingsA } from "./settingsA.ts";
import { svSettingsB } from "./settingsB.ts";
import { svSettingsC } from "./settingsC.ts";
import { svSetup } from "./setup.ts";
import { svSorting } from "./sorting.ts";
import { svShell } from "./shell.ts";
import { svStatistics } from "./statistics.ts";
import { svV2Import } from "./v2Import.ts";
import { svTabstatus } from "./tabstatus.ts";
import { svV2Settings } from "./v2Settings.ts";
import { svV2Notify } from "./v2Notify.ts";
import { svV2Users } from "./v2Users.ts";

// The Swedish catalogue, loaded when Swedish is chosen.
const sv = {
  ...svActivity,
  ...svAdd,
  ...svAuth,
  ...svCommon,
  ...svDashboard,
  ...svDiagnostics,
  ...svDscp,
  ...svFailureReasons,
  ...svForecast,
  ...svFormat,
  ...svHealth,
  ...svHistory,
  ...svHttps,
  ...svImportMessages,
  ...svIndexers,
  ...svJob,
  ...svPluginManager,
  ...svPlugins,
  ...svQueue,
  ...svRemote,
  ...svScheduler,
  ...svServers,
  ...svSettingsA,
  ...svSettingsB,
  ...svSettingsC,
  ...svSetup,
  ...svSorting,
  ...svShell,
  ...svStatistics,
  ...svTabstatus,
  ...svV2Settings,
  ...svV2Notify,
  ...svV2Import,
  ...svV2Users,
} satisfies Catalogue;

export default sv;
