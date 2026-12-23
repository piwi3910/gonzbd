import type { failureReasons } from "../en/failureReasons.ts";

// Chinese (Simplified). Typed against the English keys: a key missing here fails tsc.
export const zhCNFailureReasons = {
  "history.reason.intake.fetch_failed": "无法从 URL 获取 NZB。",
  "history.reason.intake.nzb_invalid":
    "NZB 无效，或使用了 gonzbd 不支持的内容。",
  "history.reason.intake.nzb_empty": "NZB 中没有列出任何文件。",
  "history.reason.intake.nzb_too_large": "NZB 超过了大小限制。",
  "history.reason.intake.duplicate": "已存在内容或名称相同的下载：{original}。",
  "history.reason.download.articles_missing":
    "{total} 篇文章中有 {missing} 篇在所有服务器上都缺失，且没有恢复数据可覆盖它们。",
  "history.reason.download.health_check":
    "下载前的健康检查在服务器上只找到约 {percent}% 的文章。",
  "history.reason.download.cannot_complete":
    "{total} 篇文章中有 {missing} 篇在所有服务器上都缺失，因此任务无法完成，已提前停止。",
  "history.reason.download.nzb_gaps":
    "NZB 缺少文章，或文件短于声明的大小，输出将会有缺口。",
  "history.reason.download.past_retention": "该发布早于所有服务器的保留期。",
  "history.reason.download.server_auth":
    "服务器拒绝了登录，因此无法获取文章：{servers}。",
  "history.reason.download.servers_unavailable":
    "服务器无法连接，因此无法获取文章：{servers}。",
  "history.reason.download.disk_full": "下载时磁盘已满或无法写入。",
  "history.reason.download.failed": "下载因错误而停止。",
  "history.reason.download.checksum_mismatch":
    "下载的文件与其校验和不符，因此未发布任何内容。",
  "history.reason.verify.failed": "校验已下载的文件失败。",
  "history.reason.repair.insufficient":
    "{bad} 个块已损坏或缺失，但只有 {available} 个恢复块。",
  "history.reason.repair.failed": "PAR2 修复失败。",
  "history.reason.repair.par2_invalid":
    "PAR2 文件无效，因此无法校验或修复文件。",
  "history.reason.unpack.password_wrong": "压缩包密码错误。",
  "history.reason.unpack.password_missing": "压缩包需要密码。",
  "history.reason.unpack.encrypted": "压缩包已加密，已知的密码均无法打开。",
  "history.reason.unpack.crc": "压缩包已损坏（校验和错误）。",
  "history.reason.unpack.volume_missing": "缺少压缩包的一个分卷：{name}。",
  "history.reason.unpack.unsupported": "不支持该压缩包格式或方法。",
  "history.reason.unpack.limit": "压缩包超出了解压限制。",
  "history.reason.unpack.no_files": "压缩包中没有文件。",
  "history.reason.unpack.disk_full": "解压时磁盘已满或无法写入。",
  "history.reason.unpack.unwanted_extension": "发现带有不允许的扩展名的文件。",
  "history.reason.unpack.failed": "解压失败。",
  "history.reason.publish.nothing": "没有可发布的内容。",
  "history.reason.publish.plugin_refused": "插件在发布前拒绝了该任务。",
  "history.reason.publish.plugin_emptied":
    "插件移除了所有文件，没有可发布的内容。",
  "history.reason.publish.sorter_failed": "排序器无法放置输出。",
  "history.reason.publish.disk_full": "发布时磁盘已满或无法写入。",
  "history.reason.publish.failed": "无法发布输出。",
  "history.reason.plugin.job_failed": "插件使该任务失败。",
  "history.reason.system.interrupted": "任务运行期间 gonzbd 已停止或重启。",
  "history.reason.system.unknown": "任务失败。",
  "history.reason.user.cancelled": "已被用户取消。",
} satisfies Record<keyof typeof failureReasons, string>;
