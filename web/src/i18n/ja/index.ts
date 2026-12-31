import type { Catalogue } from "../index.ts";
import { jaActivity } from "./activity.ts";
import { jaAdd } from "./add.ts";
import { jaAuth } from "./auth.ts";
import { jaCommon } from "./common.ts";
import { jaDashboard } from "./dashboard.ts";
import { jaDiagnostics } from "./diagnostics.ts";
import { jaDscp } from "./dscp.ts";
import { jaFailureReasons } from "./failureReasons.ts";
import { jaForecast } from "./forecast.ts";
import { jaFormat } from "./format.ts";
import { jaHealth } from "./health.ts";
import { jaImportMessages } from "./importMessages.ts";
import { jaHistory } from "./history.ts";
import { jaHttps } from "./https.ts";
import { jaIndexers } from "./indexers.ts";
import { jaJob } from "./job.ts";
import { jaPluginManager } from "./pluginManager.ts";
import { jaPlugins } from "./plugins.ts";
import { jaQueue } from "./queue.ts";
import { jaRemote } from "./remote.ts";
import { jaScheduler } from "./scheduler.ts";
import { jaServers } from "./servers.ts";
import { jaSettingsA } from "./settingsA.ts";
import { jaSettingsB } from "./settingsB.ts";
import { jaSettingsC } from "./settingsC.ts";
import { jaSetup } from "./setup.ts";
import { jaSorting } from "./sorting.ts";
import { jaShell } from "./shell.ts";
import { jaStatistics } from "./statistics.ts";
import { jaV2Import } from "./v2Import.ts";
import { jaTabstatus } from "./tabstatus.ts";
import { jaV2Settings } from "./v2Settings.ts";
import { jaV2Notify } from "./v2Notify.ts";
import { jaV2Users } from "./v2Users.ts";

// The Japanese catalogue, loaded when Japanese is chosen.
const ja = {
  ...jaActivity,
  ...jaAdd,
  ...jaAuth,
  ...jaCommon,
  ...jaDashboard,
  ...jaDiagnostics,
  ...jaDscp,
  ...jaFailureReasons,
  ...jaForecast,
  ...jaFormat,
  ...jaHealth,
  ...jaHistory,
  ...jaHttps,
  ...jaImportMessages,
  ...jaIndexers,
  ...jaJob,
  ...jaPluginManager,
  ...jaPlugins,
  ...jaQueue,
  ...jaRemote,
  ...jaScheduler,
  ...jaServers,
  ...jaSettingsA,
  ...jaSettingsB,
  ...jaSettingsC,
  ...jaSetup,
  ...jaSorting,
  ...jaShell,
  ...jaStatistics,
  ...jaTabstatus,
  ...jaV2Settings,
  ...jaV2Notify,
  ...jaV2Import,
  ...jaV2Users,
} satisfies Catalogue;

export default ja;
