import type { tabstatus } from "../en/tabstatus.ts";

// Chinese (Simplified). Typed against the English keys: a key missing here fails tsc.
export const zhCNTabstatus = {
  "tabstatus.queued": "{count} 个排队中",
  "tabstatus.paused": "已暂停",
  "tabstatus.section.title": "浏览器标签页和应用图标",
  "tabstatus.section.description": "此页面在后台时 gonzbd 显示的内容",
  "tabstatus.pref": "在浏览器标签页和应用图标中显示下载状态",
  "tabstatus.pref.hint":
    "在标签页标题中显示速度、任务数和进度，在标签页图标上显示进度环；对于已安装的应用，还会在任务栏或程序坞图标上显示任务数。仅保存在此浏览器中，随您的账户而定",
} satisfies Record<keyof typeof tabstatus, string>;
