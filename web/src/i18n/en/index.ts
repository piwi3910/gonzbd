import { activity } from "./activity.ts";
import { add } from "./add.ts";
import { auth } from "./auth.ts";
import { common } from "./common.ts";
import { dashboard } from "./dashboard.ts";
import { diagnostics } from "./diagnostics.ts";
import { dscp } from "./dscp.ts";
import { failureReasons } from "./failureReasons.ts";
import { forecast } from "./forecast.ts";
import { format } from "./format.ts";
import { health } from "./health.ts";
import { https } from "./https.ts";
import { importMessages } from "./importMessages.ts";
import { history } from "./history.ts";
import { indexers } from "./indexers.ts";
import { job } from "./job.ts";
import { pluginManager } from "./pluginManager.ts";
import { plugins } from "./plugins.ts";
import { queue } from "./queue.ts";
import { remote } from "./remote.ts";
import { scheduler } from "./scheduler.ts";
import { servers } from "./servers.ts";
import { settingsA } from "./settingsA.ts";
import { settingsB } from "./settingsB.ts";
import { settingsC } from "./settingsC.ts";
import { setup } from "./setup.ts";
import { sorting } from "./sorting.ts";
import { shell } from "./shell.ts";
import { statistics } from "./statistics.ts";
import { tabstatus } from "./tabstatus.ts";
import { v2Settings } from "./v2Settings.ts";
import { v2Notify } from "./v2Notify.ts";
import { v2Import } from "./v2Import.ts";
import { v2Users } from "./v2Users.ts";

/** The English catalogue: the source, and the definition of every key. */
export const en = {
  ...activity,
  ...add,
  ...auth,
  ...common,
  ...dashboard,
  ...diagnostics,
  ...dscp,
  ...failureReasons,
  ...forecast,
  ...format,
  ...health,
  ...history,
  ...https,
  ...importMessages,
  ...indexers,
  ...job,
  ...pluginManager,
  ...plugins,
  ...queue,
  ...remote,
  ...scheduler,
  ...servers,
  ...settingsA,
  ...settingsB,
  ...settingsC,
  ...setup,
  ...sorting,
  ...shell,
  ...statistics,
  ...tabstatus,
  ...v2Settings,
  ...v2Notify,
  ...v2Import,
  ...v2Users,
} as const;

export type MessageKey = keyof typeof en;
