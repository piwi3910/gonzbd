import type { dscp } from "../en/dscp.ts";

// Chinese (Simplified). Typed against the English keys: a key missing here fails tsc.
export const zhCNDscp = {
  "dscp.title": "流量标记 (DSCP)",
  "dscp.description":
    "按流量类型用 DSCP 值标记 gonzbd 发出的数据，让按类别排队的路由器无需匹配端口或地址即可降低下载的优先级。仅标记 gonzbd 发出的数据包；标记传入的数据需要路由器完成（见文档）。",
  "dscp.enable": "标记流量",
  "dscp.enable.hint":
    "默认关闭：关闭时 gonzbd 不设置套接字选项。更改对新连接生效，无需重启；已打开的连接保持创建时的值。建议下载使用 CS1（低优先级）。",
  "dscp.class.usenet": "Usenet 下载",
  "dscp.class.usenet.hint":
    "每个新闻服务器连接，包括备用端点。通过代理时，仅标记 gonzbd 到代理的连接。",
  "dscp.class.download": "其他出站下载",
  "dscp.class.download.hint": "按地址获取 NZB 文件，以及之后的其他下载来源。",
  "dscp.class.api": "索引器和集成调用",
  "dscp.class.api.hint": "对索引器和集成的调用，以及 webhook。",
  "dscp.class.web": "Web 界面和 API 响应",
  "dscp.class.web.hint": "gonzbd 提供给浏览器和使用其 API 的应用的内容。",
  "dscp.value.none": "不标记",
  "dscp.value.number": "数值（0 至 63）",
  "dscp.number.aria": "{class}：0 至 63 的 DSCP 数值",
  "dscp.number.invalid": "请输入 0 至 63 的整数",
  "dscp.save": "保存流量标记",
  "dscp.saved": "流量标记已保存",
  "dscp.footerNote": "新连接会立即使用更改",
  "dscp.loadFailed": "无法加载流量标记",
  "dscp.status.off": "关",
  "dscp.status.pending": "等待连接",
  "dscp.status.ok": "已标记",
  "dscp.status.refused": "被系统拒绝",
  "dscp.refused.detail": "系统返回：{error}。gonzbd 继续工作，但不标记。",
  "diagnostics.dscp.title": "流量标记 (DSCP)",
  "diagnostics.dscp.sub": "每种流量是否已标记，以及系统是否接受了该标记。",
  "diagnostics.dscp.off": "标记已关闭。请在设置的网络中开启。",
  "diagnostics.dscp.value": "值",
  "diagnostics.dscp.counts": "已标记 {marked}，被拒绝 {refused}",
  "diagnostics.dscp.settings": "设置",
} satisfies Record<keyof typeof dscp, string>;
