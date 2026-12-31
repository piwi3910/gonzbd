import type { Catalogue } from "../index.ts";
import { csActivity } from "./activity.ts";
import { csAdd } from "./add.ts";
import { csAuth } from "./auth.ts";
import { csCommon } from "./common.ts";
import { csDashboard } from "./dashboard.ts";
import { csDiagnostics } from "./diagnostics.ts";
import { csDscp } from "./dscp.ts";
import { csFailureReasons } from "./failureReasons.ts";
import { csForecast } from "./forecast.ts";
import { csFormat } from "./format.ts";
import { csHealth } from "./health.ts";
import { csImportMessages } from "./importMessages.ts";
import { csHistory } from "./history.ts";
import { csHttps } from "./https.ts";
import { csIndexers } from "./indexers.ts";
import { csJob } from "./job.ts";
import { csPluginManager } from "./pluginManager.ts";
import { csPlugins } from "./plugins.ts";
import { csQueue } from "./queue.ts";
import { csRemote } from "./remote.ts";
import { csScheduler } from "./scheduler.ts";
import { csServers } from "./servers.ts";
import { csSettingsA } from "./settingsA.ts";
import { csSettingsB } from "./settingsB.ts";
import { csSettingsC } from "./settingsC.ts";
import { csSetup } from "./setup.ts";
import { csSorting } from "./sorting.ts";
import { csShell } from "./shell.ts";
import { csStatistics } from "./statistics.ts";
import { csV2Import } from "./v2Import.ts";
import { csTabstatus } from "./tabstatus.ts";
import { csV2Settings } from "./v2Settings.ts";
import { csV2Notify } from "./v2Notify.ts";
import { csV2Users } from "./v2Users.ts";

// The Czech catalogue, loaded when Czech is chosen.
const cs = {
  ...csActivity,
  ...csAdd,
  ...csAuth,
  ...csCommon,
  ...csDashboard,
  ...csDiagnostics,
  ...csDscp,
  ...csFailureReasons,
  ...csForecast,
  ...csFormat,
  ...csHealth,
  ...csHistory,
  ...csHttps,
  ...csImportMessages,
  ...csIndexers,
  ...csJob,
  ...csPluginManager,
  ...csPlugins,
  ...csQueue,
  ...csRemote,
  ...csScheduler,
  ...csServers,
  ...csSettingsA,
  ...csSettingsB,
  ...csSettingsC,
  ...csSetup,
  ...csSorting,
  ...csShell,
  ...csStatistics,
  ...csTabstatus,
  ...csV2Settings,
  ...csV2Notify,
  ...csV2Import,
  ...csV2Users,
} satisfies Catalogue;

export default cs;
