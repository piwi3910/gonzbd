import type { health } from "../en/health.ts";

// Chinese (Simplified). Typed against the English keys: a key missing here fails tsc.
export const zhCNHealth = {
  "shell.update.title": "有可用更新",
  "shell.update.reload": "重新加载",
  "shell.update.body":
    "Gonzo 的新版本已就绪。重新加载即可使用；下载将继续运行。",
  "settings.appSection.install.installed": "Gonzo 已安装在此设备上",
  "settings.appSection.install.ios":
    "在 Safari 中点按“分享”，然后选择“添加到主屏幕”",
  "settings.appSection.install.prompt":
    "将 Gonzo 添加到此设备的应用中，并使用独立窗口",
  "settings.appSection.installButton": "安装应用",
  "settings.appSection.install.started": "正在安装 Gonzo",
  "settings.appSection.install.failed": "无法安装应用",
  "diagnostics.health.title": "系统健康状况",
  "diagnostics.health.sub": "冲突、暴露数据或拖慢下载的设置",
  "diagnostics.health.attention": "{count} 项需要查看",
  "diagnostics.health.ok": "没有问题",
  "diagnostics.health.checked": "磁盘和时钟已于{ago}检查",
  "diagnostics.health.recheck": "重新检查",
  "diagnostics.health.checking": "检查中…",
  "diagnostics.health.findings.aria": "检查结果",
  "diagnostics.health.nothing": "无需修复。已检查：{checks}。",
  "diagnostics.health.fine": "正常：{checks}。",
  "diagnostics.health.pending":
    "磁盘和时钟检查尚未运行。它们会在启动后几秒内完成。",
  "diagnostics.health.badge": "{count, plural, other {# 个健康问题}}",
  "diagnostics.health.badge.title": "在诊断中打开系统健康检查",
  "diagnostics.health.severity.info": "提示",
  "diagnostics.health.severity.warning": "警告",
  "diagnostics.health.severity.error": "错误",
  "diagnostics.health.check.servers": "服务器",
  "diagnostics.health.check.servers_tls": "服务器加密",
  "diagnostics.health.check.servers_setup": "服务器设置",
  "diagnostics.health.check.folders_writable": "文件夹可写",
  "diagnostics.health.check.folders_distinct": "文件夹互不重叠",
  "diagnostics.health.check.disk_speed": "磁盘写入速率",
  "diagnostics.health.check.folders_filesystem": "发布使用同一文件系统",
  "diagnostics.health.check.hardlinks_filesystem": "硬链接",
  "diagnostics.health.check.connections_for_line": "与线路速度匹配的连接数",
  "diagnostics.health.check.clock": "时钟",
  "diagnostics.health.check.tls_verify": "证书检查",
  "diagnostics.health.check.destinations_tls": "备份证书检查",
  "diagnostics.health.fix.servers": "打开服务器",
  "diagnostics.health.fix.storage": "打开存储设置",
  "diagnostics.health.fix.pp": "打开后处理设置",
  "diagnostics.health.fix.backup": "打开备份目标",
  "diagnostics.health.fix.general": "打开常规设置",
  "diagnostics.health.fix.network": "打开网络设置",
  "diagnostics.health.fix.speed": "运行服务器速度测试",
  "diagnostics.health.folder.incomplete": "未完成文件夹",
  "diagnostics.health.folder.complete": "完成文件夹",
  "diagnostics.health.folder.temp": "临时文件夹",
  "diagnostics.health.folderAt": "{folder}（{path}）",
  "diagnostics.health.folderPair": "{a}和{b}",
  "diagnostics.health.folderError": "{folder}：{error}",
  "diagnostics.health.connections": "{count, plural, other {# 个连接}}",
  "diagnostics.health.servers_none.title": "未配置服务器",
  "diagnostics.health.servers_none.detail":
    "没有新闻服务器就无法下载任何内容。请添加您的 Usenet 提供商的服务器。",
  "diagnostics.health.servers_all_off.title": "没有启用任何服务器",
  "diagnostics.health.servers_all_off.detail":
    "所有服务器均已禁用或没有连接，因此排队的任务无法下载。",
  "diagnostics.health.servers_only_fallback.title": "仅启用了后备服务器",
  "diagnostics.health.servers_only_fallback.detail":
    "后备服务器只会被询问主要服务器无法提供的文章。请启用或添加主要服务器。",
  "diagnostics.health.servers_no_tls.title": "并非所有服务器都使用 TLS",
  "diagnostics.health.servers_no_tls.detail":
    "{names}{count, plural, other {}}未使用 TLS 连接，因此用户名、密码和每篇文章都以未加密方式在网络上传输。请开启 TLS 并使用提供商的 TLS 端口，通常为 563。",
  "diagnostics.health.server_no_username.title": "有服务器没有用户名",
  "diagnostics.health.server_no_username.detail":
    "{names}{count, plural, other {}}没有用户名。大多数提供商要求提供；没有用户名通常会连接失败。",
  "diagnostics.health.server_few_connections.title": "有服务器允许的连接数较少",
  "diagnostics.health.server_few_connections.detail":
    "{names}{count, plural, other {}}允许的连接数少于 {limit}。对于小额度这是合适的；如果额度更大，请调高以充分利用线路。上限不是目标：由 Gonzo 决定使用多少。",
  "diagnostics.health.server_low_retention.title": "有服务器的保留期较短",
  "diagnostics.health.server_low_retention.detail":
    "{names}{count, plural, other {}}的保留期设置为少于 {days} 天。除非开启了跳过，该数值仅用于对服务器排序，但较早的帖子更不容易存在。",
  "diagnostics.health.backup_no_verify.title": "有备份目标不验证其证书",
  "diagnostics.health.backup_no_verify.detail":
    "{names}{count, plural, other {}}接受任何证书，因此路径上的任何人都可能读取或替换发送到那里的备份。请固定证书指纹或使用系统信任的证书，然后重新开启验证。",
  "diagnostics.health.tls_verify_off.title": "证书验证已关闭",
  "diagnostics.health.tls_verify_off.detail":
    "{names} 不验证证书（设置，网络）。路径上的人可能读取或替换这些调用。请固定目标的证书或安装受信任的证书，然后重新开启验证。",
  "diagnostics.health.folders_overlap.title": "文件夹重叠",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}：同一文件夹，或其中一个位于另一个内部。清理其中一个时可能影响另一个的文件；请为每个使用单独的文件夹。",
  "diagnostics.health.folder_unwritable.title": "有文件夹无法写入",
  "diagnostics.health.folder_unwritable.detail":
    "{items}。任务无法在那里下载或发布。请检查它是否存在，以及 Gonzo 的用户是否有写入权限。",
  "diagnostics.health.folder_very_slow.title": "{folder}写入非常慢",
  "diagnostics.health.folder_very_slow.detail":
    "对 {path} 的一次简短同步写入速度为 {rate}。下载的写入速度无法超过这个值。请将文件夹指向本地磁盘或 SSD；网络共享或 SD 卡是常见原因。",
  "diagnostics.health.folder_slow.title": "{folder}写入较慢",
  "diagnostics.health.folder_slow.detail":
    "对 {path} 的一次简短同步写入速度为 {rate}。如果下载速度仍低于您的线路速度，请在诊断页面运行磁盘测试。",
  "diagnostics.health.folder_slow.detailLine":
    "对 {path} 的一次简短同步写入速度为 {rate}，而实测线路速度为 {line}。如果下载速度仍低于您的线路速度，请在诊断页面运行磁盘测试。",
  "diagnostics.health.folders_split_filesystem.title":
    "未完成和完成文件夹位于不同的文件系统",
  "diagnostics.health.folders_split_filesystem.detail":
    "已完成的任务无法通过重命名移到位。Gonzo 会复制它们、检查副本然后发布，这需要额外时间，以及多约一个任务的可用空间。将两个文件夹放在同一文件系统上即可通过重命名发布。",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "已开启硬链接，但文件夹位于不同的文件系统",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "将已校验的文件硬链接到输出文件夹需要两个文件夹位于同一文件系统，因此该设置在此不起作用（{error}）。请将文件夹放在同一文件系统上，或关闭硬链接。",
  "diagnostics.health.connections_too_few.title": "连接数不足以匹配线路速度",
  "diagnostics.health.connections_too_few.detail":
    "实测线路速度为 {line}。在允许 {total} 个连接且{basis}的情况下，约需要 {need} 个才能跑满。如果提供商允许更多，请调高额度，否则下载速度将低于线路速度。",
  "diagnostics.health.connections_too_few.assumed":
    "按每个连接约 {rate} 估算（这是假设；服务器速度测试可测得实际值）",
  "diagnostics.health.connections_too_few.measured":
    "服务器测试测得每个连接约 {rate}",
  "diagnostics.health.clock_unknown.title": "无法比较时钟",
  "diagnostics.health.clock_unknown.detail":
    "没有服务器或网址返回其时间（{error}），因此未检查时钟。",
  "diagnostics.health.clock_off.title": "时钟有偏差",
  "diagnostics.health.clock_far_off.title": "时钟偏差很大",
  "diagnostics.health.clock.detailAhead":
    "此机器的时钟比{source}快 {offset}。证书、计划和 RSS 条目的日期都依赖于它；请在主机上设置时间同步 (NTP)。",
  "diagnostics.health.clock.detailBehind":
    "此机器的时钟比{source}慢 {offset}。证书、计划和 RSS 条目的日期都依赖于它；请在主机上设置时间同步 (NTP)。",
  "diagnostics.speed.title": "速度测试",
  "diagnostics.speed.sub":
    "按需测量服务器、磁盘和网络。一次只运行一个测试，每个测试都限制时间和字节数，且都可取消。",
  "diagnostics.speed.running": "运行中",
  "diagnostics.speed.idle": "空闲",
  "diagnostics.speed.cancel": "取消测试",
  "diagnostics.speed.pause": "测试期间暂停下载",
  "diagnostics.speed.pause.hint":
    "测试结束后恢复下载。若不开启，则不暂停任何内容，数据中包含正在运行的下载所占用的部分。",
  "diagnostics.speed.running.server": "正在从服务器下载文章…",
  "diagnostics.speed.running.disk": "正在写入文件夹…",
  "diagnostics.speed.running.network": "正在下载测试文件…",
  "diagnostics.speed.running.serverPaused":
    "正在从服务器下载文章（下载已暂停）…",
  "diagnostics.speed.running.diskPaused": "正在写入文件夹（下载已暂停）…",
  "diagnostics.speed.running.networkPaused": "正在下载测试文件（下载已暂停）…",
  "diagnostics.speed.server.title": "新闻服务器",
  "diagnostics.speed.server.note":
    "像连接测试一样连接，然后通过最多 4 个连接下载最近一个任务的最多 40 篇文章，最长 10 秒。",
  "diagnostics.speed.server.pick": "服务器",
  "diagnostics.speed.server.off": "{name}（关）",
  "diagnostics.speed.server.test": "测试服务器",
  "diagnostics.speed.disk.title": "磁盘",
  "diagnostics.speed.disk.note":
    "向未完成和完成文件夹中的临时文件写入并同步最多 32 MB，然后删除。",
  "diagnostics.speed.disk.test": "测试磁盘",
  "diagnostics.speed.network.title": "网络",
  "diagnostics.speed.network.note":
    "通过出站代理下载一个公共测试文件，最多 64 MB。地址留空则跳过此测试。",
  "diagnostics.speed.network.url": "测试文件地址",
  "diagnostics.speed.network.url.none": "未设置地址：跳过网络测试。",
  "diagnostics.speed.network.test": "测试网络",
  "diagnostics.speed.network.skipped":
    "未设置测试文件地址，因此跳过了网络测试。请输入要下载的文件地址，或不做此测试。",
  "diagnostics.speed.state.done": "完成",
  "diagnostics.speed.state.failed": "失败",
  "diagnostics.speed.state.cancelled": "已取消",
  "diagnostics.speed.state.skipped": "已跳过",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state}，下载曾被暂停",
  "diagnostics.speed.kv.download": "下载",
  "diagnostics.speed.kv.perConnection": "每个连接（{count}）",
  "diagnostics.speed.kv.articles": "文章",
  "diagnostics.speed.kv.articlesValue": "{seconds} 内 {articles}，{size}",
  "diagnostics.speed.kv.articlesMissing":
    "{seconds} 内 {articles}，{size}，缺失 {missing}",
  "diagnostics.speed.kv.connect": "连接并登录",
  "diagnostics.speed.kv.write": "写入，{folder}",
  "diagnostics.speed.kv.writeError": "无法写入：{error}",
  "diagnostics.speed.kv.writeValue": "{rate}，同步 {ms} ms",
  "diagnostics.speed.kv.firstByte": "首字节",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms，经由 {proxy}",
  "diagnostics.speed.kv.transferred": "已传输",
  "diagnostics.speed.kv.transferredValue": "{seconds} 内 {size}",
  "diagnostics.speed.kv.transferredCapped":
    "{seconds} 内 {size}（达到限制后停止）",
  "diagnostics.speed.seconds": "{seconds} 秒",
  "diagnostics.speed.running.http": "正在获取该地址…",
  "diagnostics.speed.running.httpPaused": "正在获取该地址（下载已暂停）…",
  "diagnostics.speed.running.remote": "正在从远程源读取…",
  "diagnostics.speed.running.remotePaused": "正在从远程源读取（下载已暂停）…",
  "diagnostics.speed.http.title": "网址",
  "diagnostics.speed.http.note":
    "按网页下载的方式获取您输入的地址：使用其代理、地址规则和已保存的登录信息。15 秒内最多读取 64 MB，不写入任何内容，也不计入统计。不会替您选择任何地址。",
  "diagnostics.speed.http.url": "要获取的地址",
  "diagnostics.speed.http.test": "测试地址",
  "diagnostics.speed.remote.title": "远程源",
  "diagnostics.speed.remote.note":
    "使用该源的一个传输通道，读取源文件夹中最大的文件，15 秒内最多 64 MB。不写入任何内容，也不计入统计。",
  "diagnostics.speed.remote.none": "尚未设置远程源。",
  "diagnostics.speed.remote.pick": "远程源",
  "diagnostics.speed.remote.test": "测试远程源",
  "diagnostics.speed.unsupported":
    "Debrid 服务和 BitTorrent 没有速度测试：要得到可信的数值，需要您自己选择的文件或种子群。",
  "diagnostics.speed.kv.target": "测试对象",
  "diagnostics.speed.note.no_articles": "没有可下载的文章，只测量了连接。",
  "diagnostics.speed.note.no_job":
    "历史记录中还没有包含文章的任务，因此只测量了连接。请添加一个任务后重新测试。",
  "diagnostics.speed.code.not_supported": "{protocol} 没有速度测试。",
  "diagnostics.speed.code.target_required": "请选择要测试的对象。",
  "diagnostics.speed.code.target_invalid": "地址必须是 http 或 https 地址。",
  "diagnostics.speed.code.no_such_target": "该服务器或源已不存在。",
  "diagnostics.speed.code.invalid": "无法执行该请求。",
  "diagnostics.speed.code.busy": "已有速度测试正在运行。请等待其结束或取消它。",
  "diagnostics.speed.code.slots_busy":
    "下载占用了该协议允许的全部连接，因此测试没有运行。请在下载完成后重试。",
  "diagnostics.speed.code.unavailable": "此测试不可用。",
  "diagnostics.speed.code.connect_failed": "无法连接：{reason}。",
  "diagnostics.speed.code.no_articles": "无法下载任何文章：{reason}。",
  "diagnostics.speed.code.fetch_failed": "获取失败：{reason}。",
  "diagnostics.speed.code.http_status": "服务器返回了 {status}。",
  "diagnostics.speed.code.empty": "未收到任何数据。",
  "diagnostics.speed.code.no_file": "该远程源中没有可读取的文件。",
  "diagnostics.speed.code.failed": "测试失败。",
  "diagnostics.speed.reason.timeout": "连接超时",
  "diagnostics.speed.reason.dns_failed": "找不到主机名",
  "diagnostics.speed.reason.connection_refused": "连接被拒绝",
  "diagnostics.speed.reason.tls_failed": "安全连接失败",
  "diagnostics.speed.reason.connection_lost": "连接已断开",
  "diagnostics.speed.reason.auth_failed": "登录被拒绝",
  "diagnostics.speed.reason.blocked_address":
    "私有地址已被阻止（见网页下载设置）",
  "diagnostics.speed.reason.articles_missing": "服务器上已没有这些文章",
  "diagnostics.speed.reason.failed": "发生了错误",
} satisfies Record<keyof typeof health, string>;
