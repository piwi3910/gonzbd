import type { importMessages } from "../en/importMessages.ts";

// zh-CN. Typed against the English keys: a key missing here fails tsc.
export const zhCNImportMessages = {
  "importMsg.already_rolled_back": "此导入已被回滚。",
  "importMsg.backup_failed": "导入前的备份失败，因此未导入任何内容。",
  "importMsg.bad_choice": "该选择无效。",
  "importMsg.bad_json": "请求不是有效的 JSON。",
  "importMsg.category_differs":
    "这里已有设置不同（{fields}）的分类 {existing}；导入会替换它们。",
  "importMsg.category_dir_dropped":
    "分类 {name} 的文件夹位于已完成文件夹之外，因此该分类将不带文件夹导入。",
  "importMsg.folder_differs":
    "这里的“{role}”文件夹是 {current}；导入会更改它。",
  "importMsg.folder_nested":
    "“{role}”文件夹未更改：未完成文件夹与已完成文件夹不能互相包含。",
  "importMsg.folder_unusable":
    "“{role}”文件夹 {path} 在这里不存在或无法写入，因此不会导入。",
  "importMsg.folders_unavailable":
    "这里无法导入文件夹，因此“{role}”文件夹保持不变。",
  "importMsg.history_not_imported": "不会导入历史记录。",
  "importMsg.item_invalid": "无法导入此项（{kind}）：{field} 的值无效。",
  "importMsg.item_unsupported": "无法导入此项。",
  "importMsg.key_differs":
    "这里正在使用另一个 {scope} API 密钥；导入会替换它。",
  "importMsg.no_import": "没有可回滚的导入。",
  "importMsg.no_snapshot": "此导入的回滚副本已不可用。",
  "importMsg.not_latest": "只能回滚最近一次导入。",
  "importMsg.not_recognised": "这看起来不是 {client} 文件。",
  "importMsg.not_selected": "未选择。",
  "importMsg.not_settings": "{kind} 不是设置。只会导入设置。",
  "importMsg.partial_not_imported": "不会导入部分下载。",
  "importMsg.queue_not_imported": "不会导入队列。",
  "importMsg.reload_failed": "导入的服务器已保存，但暂时无法加载。",
  "importMsg.same_as_existing": "这里已经相同（{existing}）。",
  "importMsg.script_never_run": "脚本永远不会被导入或运行。",
  "importMsg.server_differs":
    "具有此地址和用户的服务器 {existing} 在 {fields} 上不同；导入会替换这些设置。",
  "importMsg.setting_not_supported": "{name} 在这里没有对应项，不会导入。",
  "importMsg.new_key_needed":
    "无法导入 {user} 的 Web 登录密码。请在此为曾使用它的应用创建新的 API 密钥。",
  "importMsg.port_fixed": "监听端口由此服务器的环境固定，因此不会更改。",
  "importMsg.setting_differs":
    "此处正在使用另一个值（{current}）；导入将替换它。",
  "importMsg.too_many_items": "文件包含的设置超过 {limit} 项。",
  "importMsg.torrents_not_imported": "不会导入种子，无论是否带有续传数据。",
  "importMsg.encrypted_not_imported":
    "JDownloader 以加密方式保存这些内容。它们不会被解密，请在此处手动输入。",
  "importMsg.value_clamped":
    "{name} 的值 {from} 超出此处允许的范围，将使用 {to}。",
  "importMsg.unknown_client": "无法导入此客户端的设置。",
  "importMsg.unknown_item": "该项不在预览中。",
  "importMsg.unknown_token": "预览已过期或未知。请重新上传文件。",
  "importMsg.upload_format":
    "请将设置文件作为 multipart 表单数据上传到“file”字段。",
  "importMsg.upload_invalid": "上传的不是有效的表单数据。",
  "importMsg.upload_no_file": "上传中没有文件。",
  "importMsg.upload_unreadable":
    "无法读取上传内容。大于 {limit} 的文件会被拒绝。",
} satisfies Record<keyof typeof importMessages, string>;
