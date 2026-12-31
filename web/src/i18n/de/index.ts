import type { Catalogue } from "../index.ts";
import { deActivity } from "./activity.ts";
import { deAdd } from "./add.ts";
import { deAuth } from "./auth.ts";
import { deCommon } from "./common.ts";
import { deDashboard } from "./dashboard.ts";
import { deDiagnostics } from "./diagnostics.ts";
import { deDscp } from "./dscp.ts";
import { deFailureReasons } from "./failureReasons.ts";
import { deForecast } from "./forecast.ts";
import { deFormat } from "./format.ts";
import { deHealth } from "./health.ts";
import { deImportMessages } from "./importMessages.ts";
import { deHistory } from "./history.ts";
import { deHttps } from "./https.ts";
import { deIndexers } from "./indexers.ts";
import { deJob } from "./job.ts";
import { dePluginManager } from "./pluginManager.ts";
import { dePlugins } from "./plugins.ts";
import { deQueue } from "./queue.ts";
import { deRemote } from "./remote.ts";
import { deScheduler } from "./scheduler.ts";
import { deServers } from "./servers.ts";
import { deSettingsA } from "./settingsA.ts";
import { deSettingsB } from "./settingsB.ts";
import { deSettingsC } from "./settingsC.ts";
import { deSetup } from "./setup.ts";
import { deSorting } from "./sorting.ts";
import { deShell } from "./shell.ts";
import { deStatistics } from "./statistics.ts";
import { deV2Import } from "./v2Import.ts";
import { deTabstatus } from "./tabstatus.ts";
import { deV2Settings } from "./v2Settings.ts";
import { deV2Notify } from "./v2Notify.ts";
import { deV2Users } from "./v2Users.ts";

// The German catalogue, loaded when German is chosen.
const de = {
  ...deActivity,
  ...deAdd,
  ...deAuth,
  ...deCommon,
  ...deDashboard,
  ...deDiagnostics,
  ...deDscp,
  ...deFailureReasons,
  ...deForecast,
  ...deFormat,
  ...deHealth,
  ...deHistory,
  ...deHttps,
  ...deImportMessages,
  ...deIndexers,
  ...deJob,
  ...dePluginManager,
  ...dePlugins,
  ...deQueue,
  ...deRemote,
  ...deScheduler,
  ...deServers,
  ...deSettingsA,
  ...deSettingsB,
  ...deSettingsC,
  ...deSetup,
  ...deSorting,
  ...deShell,
  ...deStatistics,
  ...deTabstatus,
  ...deV2Settings,
  ...deV2Notify,
  ...deV2Import,
  ...deV2Users,
} satisfies Catalogue;

export default de;
