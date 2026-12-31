import type { Catalogue } from "../index.ts";
import { nlActivity } from "./activity.ts";
import { nlAdd } from "./add.ts";
import { nlAuth } from "./auth.ts";
import { nlCommon } from "./common.ts";
import { nlDashboard } from "./dashboard.ts";
import { nlDiagnostics } from "./diagnostics.ts";
import { nlDscp } from "./dscp.ts";
import { nlFailureReasons } from "./failureReasons.ts";
import { nlForecast } from "./forecast.ts";
import { nlFormat } from "./format.ts";
import { nlHealth } from "./health.ts";
import { nlImportMessages } from "./importMessages.ts";
import { nlHistory } from "./history.ts";
import { nlHttps } from "./https.ts";
import { nlIndexers } from "./indexers.ts";
import { nlJob } from "./job.ts";
import { nlPluginManager } from "./pluginManager.ts";
import { nlPlugins } from "./plugins.ts";
import { nlQueue } from "./queue.ts";
import { nlRemote } from "./remote.ts";
import { nlScheduler } from "./scheduler.ts";
import { nlServers } from "./servers.ts";
import { nlSettingsA } from "./settingsA.ts";
import { nlSettingsB } from "./settingsB.ts";
import { nlSettingsC } from "./settingsC.ts";
import { nlSetup } from "./setup.ts";
import { nlSorting } from "./sorting.ts";
import { nlShell } from "./shell.ts";
import { nlStatistics } from "./statistics.ts";
import { nlV2Import } from "./v2Import.ts";
import { nlTabstatus } from "./tabstatus.ts";
import { nlV2Settings } from "./v2Settings.ts";
import { nlV2Notify } from "./v2Notify.ts";
import { nlV2Users } from "./v2Users.ts";

// The Dutch catalogue, loaded when Dutch is chosen.
const nl = {
  ...nlActivity,
  ...nlAdd,
  ...nlAuth,
  ...nlCommon,
  ...nlDashboard,
  ...nlDiagnostics,
  ...nlDscp,
  ...nlFailureReasons,
  ...nlForecast,
  ...nlFormat,
  ...nlHealth,
  ...nlHistory,
  ...nlHttps,
  ...nlImportMessages,
  ...nlIndexers,
  ...nlJob,
  ...nlPluginManager,
  ...nlPlugins,
  ...nlQueue,
  ...nlRemote,
  ...nlScheduler,
  ...nlServers,
  ...nlSettingsA,
  ...nlSettingsB,
  ...nlSettingsC,
  ...nlSetup,
  ...nlSorting,
  ...nlShell,
  ...nlStatistics,
  ...nlTabstatus,
  ...nlV2Settings,
  ...nlV2Notify,
  ...nlV2Import,
  ...nlV2Users,
} satisfies Catalogue;

export default nl;
