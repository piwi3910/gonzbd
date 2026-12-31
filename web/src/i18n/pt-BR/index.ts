import type { Catalogue } from "../index.ts";
import { ptBRActivity } from "./activity.ts";
import { ptBRAdd } from "./add.ts";
import { ptBRAuth } from "./auth.ts";
import { ptBRCommon } from "./common.ts";
import { ptBRDashboard } from "./dashboard.ts";
import { ptBRDiagnostics } from "./diagnostics.ts";
import { ptBRDscp } from "./dscp.ts";
import { ptBRFailureReasons } from "./failureReasons.ts";
import { ptBRForecast } from "./forecast.ts";
import { ptBRFormat } from "./format.ts";
import { ptBRHealth } from "./health.ts";
import { ptBRImportMessages } from "./importMessages.ts";
import { ptBRHistory } from "./history.ts";
import { ptBRHttps } from "./https.ts";
import { ptBRIndexers } from "./indexers.ts";
import { ptBRJob } from "./job.ts";
import { ptBRPluginManager } from "./pluginManager.ts";
import { ptBRPlugins } from "./plugins.ts";
import { ptBRQueue } from "./queue.ts";
import { ptBRRemote } from "./remote.ts";
import { ptBRScheduler } from "./scheduler.ts";
import { ptBRServers } from "./servers.ts";
import { ptBRSettingsA } from "./settingsA.ts";
import { ptBRSettingsB } from "./settingsB.ts";
import { ptBRSettingsC } from "./settingsC.ts";
import { ptBRSetup } from "./setup.ts";
import { ptBRSorting } from "./sorting.ts";
import { ptBRShell } from "./shell.ts";
import { ptBRStatistics } from "./statistics.ts";
import { ptBRV2Import } from "./v2Import.ts";
import { ptBRTabstatus } from "./tabstatus.ts";
import { ptBrV2Settings } from "./v2Settings.ts";
import { ptBRV2Notify } from "./v2Notify.ts";
import { ptBRV2Users } from "./v2Users.ts";

// The Brazilian Portuguese catalogue, loaded when Brazilian Portuguese is chosen.
const ptBR = {
  ...ptBRActivity,
  ...ptBRAdd,
  ...ptBRAuth,
  ...ptBRCommon,
  ...ptBRDashboard,
  ...ptBRDiagnostics,
  ...ptBRDscp,
  ...ptBRFailureReasons,
  ...ptBRForecast,
  ...ptBRFormat,
  ...ptBRHealth,
  ...ptBRHistory,
  ...ptBRHttps,
  ...ptBRImportMessages,
  ...ptBRIndexers,
  ...ptBRJob,
  ...ptBRPluginManager,
  ...ptBRPlugins,
  ...ptBRQueue,
  ...ptBRRemote,
  ...ptBRScheduler,
  ...ptBRServers,
  ...ptBRSettingsA,
  ...ptBRSettingsB,
  ...ptBRSettingsC,
  ...ptBRSetup,
  ...ptBRSorting,
  ...ptBRShell,
  ...ptBRStatistics,
  ...ptBRTabstatus,
  ...ptBrV2Settings,
  ...ptBRV2Notify,
  ...ptBRV2Import,
  ...ptBRV2Users,
} satisfies Catalogue;

export default ptBR;
