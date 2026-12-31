import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const zhCNV2Users = {
  "v2users.plugins.network.granted":
    "已为 {count, plural, other {# 个主机}}授予网络访问权限。",
  "v2users.plugins.network.none": "未授予网络访问权限。",
  "v2users.plugins.unsigned.on": "允许未签名的插件",
  "v2users.plugins.unsigned.off": "拒绝未签名的插件",
  "v2users.plugins.policy.title": "插件策略",
  "v2users.plugins.policy.sub": "插件在沙箱中运行，只拥有您批准的权限",
  "v2users.import.title": "从其他应用导入",
  "v2users.import.sub":
    "仅导入设置：服务器、密钥、分类和文件夹。队列、未完成的下载和历史记录绝不会被导入。",
  "v2users.import.qbittorrent":
    "qBittorrent.conf 和 categories.json：分类、保存路径、速度和做种限制",
  "v2users.import.nzbget": "nzbget.conf：服务器、分类、文件夹和速度限制",
  "v2users.import.transmission":
    "settings.json：文件夹、速度限制和备用速度计划",
  "v2users.import.jdownloader": "cfg 文件夹：下载文件夹、速度限制和同时下载数",
  "v2users.import.go": "导入",
  "v2users.import.goAria": "从 {client} 导入",
} satisfies Record<keyof typeof v2Users, string>;
