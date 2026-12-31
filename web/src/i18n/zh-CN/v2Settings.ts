import type { v2Settings } from "../en/v2Settings.ts";

// zh-CN. Typed against the English keys: a key missing here fails tsc.
export const zhCnV2Settings = {
  "settings.v2.sub.general": "语言、外观、重复检查以及新下载的行为",
  "settings.v2.sub.protocols": "开启或关闭每个协议，设置其速度限制和做种目标",
  "settings.v2.sub.storage": "文件夹、分类、排序规则、监视文件夹以及清理内容",
  "settings.v2.sub.pp": "下载完成后会发生什么：修复、解压和密码",
  "settings.v2.sub.arr": "通过 SABnzbd 和 qBittorrent API 连接你的媒体应用",
  "settings.v2.sub.notify":
    "Gonzo 通知你发生了什么的方式：渠道、事件、配额提醒、Webhook 和推送",
  "settings.v2.sub.plugins": "安装插件，查看每个插件的权限，并决定信任谁",
  "settings.v2.sub.rss": "自动添加下载的订阅源",
  "settings.v2.sub.users": "账户、配额、API 密钥和令牌",
  "settings.v2.sub.network": "DNS、代理、证书、端口和指标端点",
  "settings.v2.sub.backup": "备份和恢复配置，或从其他客户端导入",
  "settings.v2.sub.about": "当前运行的版本以及是否有更新版本",
  "settings.v2.sub.plugin": "此插件的设置",
  "settings.v2.unsaved.title": "未保存的更改",
  "settings.v2.unsaved.save": "保存更改",
  "settings.v2.unsaved.discard": "放弃更改",
  "settings.v2.unsaved.section": "此部分",
  "settings.v2.leave.title": "不保存就离开？",
  "settings.v2.leave.body": "以下部分有未保存的更改：{names}。",
  "settings.v2.leave.stay": "留在此处",
  "settings.v2.leave.leave": "不保存并离开",
  "settings.v2.protocols.title": "协议",
  "settings.v2.protocols.sub":
    "关闭的协议不再接收新任务，其队列中的任务保持等待",
  "settings.v2.protocols.col.protocol": "协议",
  "settings.v2.protocols.col.limit": "当前速度限制",
  "settings.v2.protocols.col.state": "状态",
  "settings.v2.protocols.use": "使用 {name}",
  "settings.v2.protocols.switchedOn": "已开启 {name}",
  "settings.v2.protocols.switchedOff": "已关闭 {name}，其队列中的任务已暂停",
  "settings.v2.protocols.loadError": "无法加载协议",
  "settings.v2.orphans.title": "遗留文件",
  "settings.v2.orphans.sub": "不属于任何任务的文件",
  "settings.v2.orphans.find": "查找遗留文件",
  "settings.v2.orphans.body":
    "试运行会列出未完成文件夹、临时文件夹以及中断的发布文件夹中不属于任何任务的文件。在你勾选并确认之前不会删除任何内容。",
} satisfies Record<keyof typeof v2Settings, string>;
