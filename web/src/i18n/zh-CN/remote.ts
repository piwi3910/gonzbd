import type { remote } from "../en/remote.ts";

// Simplified Chinese. Typed against the English keys: a key missing here fails tsc.
export const zhCNRemote = {
  "settings.remoteSources.title": "远程源",
  "settings.remoteSources.description":
    "通过 FTP、FTPS、SFTP、WebDAV 或 S3 下载文件和文件夹的服务器。其凭据在此以掩码显示（掩码不是加密），并在备份中加密封存。",
  "settings.remoteSources.add": "添加源",
  "settings.remoteSources.empty": "还没有远程源。",
  "settings.remoteSources.what": "远程源",
  "settings.remoteSources.col.source": "源",
  "settings.remoteSources.col.type": "类型",
  "settings.remoteSources.col.actions": "操作",
  "settings.remoteSources.edit": "编辑 {name}",
  "settings.remoteSources.remove": "移除 {name}",
  "settings.remoteSources.removeTitle": "移除 {name}？",
  "settings.remoteSources.removeBody":
    "该源会被忘记，其监视文件夹记住的内容也一并清除。服务器上的任何内容都不会被改动。使用该源的下载会失败，直到重新添加。",
  "settings.remoteSources.removeButton": "移除源",
  "settings.remoteSources.removed": "远程源已移除",
  "settings.remoteSources.couldNotRemove": "无法移除该源",
  "settings.remoteSources.addTitle": "添加远程源",
  "settings.remoteSources.editTitle": "编辑远程源 · {name}",
  "settings.remoteSources.added": "远程源已添加",
  "settings.remoteSources.saved": "远程源已保存",
  "settings.remoteSources.couldNotSave": "无法保存远程源",
  "settings.remoteSources.err.name": "请为该源命名。",
  "settings.remoteSources.root": "起始文件夹",
  "settings.remoteSources.root.hint":
    "下载路径从这里开始。留空表示登录文件夹。",
  "settings.remoteSources.prefix.hint": "下载路径从此键前缀下开始。",
  "settings.remoteSources.parallel": "并行传输数",
  "settings.remoteSources.parallel.hint":
    "同时向此服务器打开的连接数，所有下载合计（1 到 8）。",
  "settings.remoteSources.parallel.error": "请输入 1 到 8 的整数。",
  "settings.remoteSources.watch.enable": "监视文件夹",
  "settings.remoteSources.watch.enable.hint":
    "文件夹中的每个新项目都会成为一个下载。当项目的大小和时间在连续两次检查中相同时才会被取走，因此仍在写入的文件不会被动。",
  "settings.remoteSources.watch.path": "要监视的文件夹",
  "settings.remoteSources.watch.path.hint":
    "相对于起始文件夹。留空表示起始文件夹本身。",
  "settings.remoteSources.watch.category": "分类",
  "settings.remoteSources.watch.interval": "检查间隔（秒）",
  "settings.remoteSources.watch.interval.error": "请输入 10 到 86400 的整数。",
  "settings.remoteSources.watch.delete": "下载发布后删除远程副本",
  "settings.remoteSources.watch.delete.hint":
    "默认关闭。它只删除服务器上该下载的文件，只在输出发布之后，且只在文件未变化时。文件夹会保留。",
  "settings.remoteSources.watch.error": "上次检查失败：{error}",
  "settings.remoteSources.step.list": "列出起始文件夹",
  "settings.remoteSources.step.watch": "列出监视的文件夹",
  "settings.remoteSources.works": "可以访问该源。",
  "settings.remoteSources.limit.title": "远程文件下载",
  "settings.remoteSources.limit.description":
    "远程源的文件按每个源同时使用多个传输下载。全局速度限制同样适用。",
  "settings.remoteSources.limit.save": "保存速度限制",
  "settings.remoteSources.limit.saved": "远程速度限制已保存",
  "add.tabs.remote": "远程",
  "add.remote.source": "远程源",
  "add.remote.path": "路径",
  "add.remote.path.hint": "相对于源起始文件夹的文件或文件夹。留空表示全部。",
  "add.remote.add": "添加到列表",
  "add.remote.none": "还没有远程源。请在设置的下载中添加一个，然后在此选择。",
  "add.remote.loading": "正在加载远程源…",
  "add.remote.loadFailed": "无法加载远程源",
  "add.remote.row": "{source}：{path}",
  "add.remote.all": "全部",
} satisfies Record<keyof typeof remote, string>;
