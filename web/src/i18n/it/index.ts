import type { Catalogue } from "../index.ts";
import { itActivity } from "./activity.ts";
import { itAdd } from "./add.ts";
import { itAuth } from "./auth.ts";
import { itCommon } from "./common.ts";
import { itDashboard } from "./dashboard.ts";
import { itDiagnostics } from "./diagnostics.ts";
import { itDscp } from "./dscp.ts";
import { itFailureReasons } from "./failureReasons.ts";
import { itForecast } from "./forecast.ts";
import { itFormat } from "./format.ts";
import { itHealth } from "./health.ts";
import { itImportMessages } from "./importMessages.ts";
import { itHistory } from "./history.ts";
import { itHttps } from "./https.ts";
import { itIndexers } from "./indexers.ts";
import { itJob } from "./job.ts";
import { itPluginManager } from "./pluginManager.ts";
import { itPlugins } from "./plugins.ts";
import { itQueue } from "./queue.ts";
import { itRemote } from "./remote.ts";
import { itScheduler } from "./scheduler.ts";
import { itServers } from "./servers.ts";
import { itSettingsA } from "./settingsA.ts";
import { itSettingsB } from "./settingsB.ts";
import { itSettingsC } from "./settingsC.ts";
import { itSetup } from "./setup.ts";
import { itSorting } from "./sorting.ts";
import { itShell } from "./shell.ts";
import { itStatistics } from "./statistics.ts";
import { itV2Import } from "./v2Import.ts";
import { itTabstatus } from "./tabstatus.ts";
import { itV2Settings } from "./v2Settings.ts";
import { itV2Notify } from "./v2Notify.ts";
import { itV2Users } from "./v2Users.ts";

// The Italian catalogue, loaded when Dutch is chosen.
const it = {
  ...itActivity,
  ...itAdd,
  ...itAuth,
  ...itCommon,
  ...itDashboard,
  ...itDiagnostics,
  ...itDscp,
  ...itFailureReasons,
  ...itForecast,
  ...itFormat,
  ...itHealth,
  ...itHistory,
  ...itHttps,
  ...itImportMessages,
  ...itIndexers,
  ...itJob,
  ...itPluginManager,
  ...itPlugins,
  ...itQueue,
  ...itRemote,
  ...itScheduler,
  ...itServers,
  ...itSettingsA,
  ...itSettingsB,
  ...itSettingsC,
  ...itSetup,
  ...itSorting,
  ...itShell,
  ...itStatistics,
  ...itTabstatus,
  ...itV2Settings,
  ...itV2Notify,
  ...itV2Import,
  ...itV2Users,
} satisfies Catalogue;

export default it;
