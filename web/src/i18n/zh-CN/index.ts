import type { Catalogue } from "../index.ts";
import { zhCNActivity } from "./activity.ts";
import { zhCNAdd } from "./add.ts";
import { zhCNAuth } from "./auth.ts";
import { zhCNCommon } from "./common.ts";
import { zhCNDashboard } from "./dashboard.ts";
import { zhCNDiagnostics } from "./diagnostics.ts";
import { zhCNDscp } from "./dscp.ts";
import { zhCNFailureReasons } from "./failureReasons.ts";
import { zhCNForecast } from "./forecast.ts";
import { zhCNFormat } from "./format.ts";
import { zhCNHealth } from "./health.ts";
import { zhCNImportMessages } from "./importMessages.ts";
import { zhCNHistory } from "./history.ts";
import { zhCNHttps } from "./https.ts";
import { zhCNIndexers } from "./indexers.ts";
import { zhCNJob } from "./job.ts";
import { zhCNPluginManager } from "./pluginManager.ts";
import { zhCNPlugins } from "./plugins.ts";
import { zhCNQueue } from "./queue.ts";
import { zhCNRemote } from "./remote.ts";
import { zhCNScheduler } from "./scheduler.ts";
import { zhCNServers } from "./servers.ts";
import { zhCNSettingsA } from "./settingsA.ts";
import { zhCNSettingsB } from "./settingsB.ts";
import { zhCNSettingsC } from "./settingsC.ts";
import { zhCNSetup } from "./setup.ts";
import { zhCNSorting } from "./sorting.ts";
import { zhCNShell } from "./shell.ts";
import { zhCNStatistics } from "./statistics.ts";
import { zhCNV2Import } from "./v2Import.ts";
import { zhCNTabstatus } from "./tabstatus.ts";
import { zhCnV2Settings } from "./v2Settings.ts";
import { zhCNV2Notify } from "./v2Notify.ts";
import { zhCNV2Users } from "./v2Users.ts";

// The Chinese (Simplified) catalogue, loaded when Chinese is chosen.
const zhCN = {
  ...zhCNActivity,
  ...zhCNAdd,
  ...zhCNAuth,
  ...zhCNCommon,
  ...zhCNDashboard,
  ...zhCNDiagnostics,
  ...zhCNDscp,
  ...zhCNFailureReasons,
  ...zhCNForecast,
  ...zhCNFormat,
  ...zhCNHealth,
  ...zhCNHistory,
  ...zhCNHttps,
  ...zhCNImportMessages,
  ...zhCNIndexers,
  ...zhCNJob,
  ...zhCNPluginManager,
  ...zhCNPlugins,
  ...zhCNQueue,
  ...zhCNRemote,
  ...zhCNScheduler,
  ...zhCNServers,
  ...zhCNSettingsA,
  ...zhCNSettingsB,
  ...zhCNSettingsC,
  ...zhCNSetup,
  ...zhCNSorting,
  ...zhCNShell,
  ...zhCNStatistics,
  ...zhCNTabstatus,
  ...zhCnV2Settings,
  ...zhCNV2Notify,
  ...zhCNV2Import,
  ...zhCNV2Users,
} satisfies Catalogue;

export default zhCN;
