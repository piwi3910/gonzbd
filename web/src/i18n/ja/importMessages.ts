import type { importMessages } from "../en/importMessages.ts";

// ja. Typed against the English keys: a key missing here fails tsc.
export const jaImportMessages = {
  "importMsg.already_rolled_back": "このインポートはすでに元に戻されています。",
  "importMsg.backup_failed":
    "インポート前のバックアップに失敗したため、何もインポートされませんでした。",
  "importMsg.bad_choice": "その選択は無効です。",
  "importMsg.bad_json": "リクエストが有効なJSONではありません。",
  "importMsg.category_differs":
    "設定の異なる（{fields}）カテゴリー {existing} がここにすでにあります。インポートすると置き換えられます。",
  "importMsg.category_dir_dropped":
    "カテゴリー {name} のフォルダーが完了フォルダーの外にあるため、フォルダーなしでインポートされます。",
  "importMsg.folder_differs":
    "ここの「{role}」フォルダーは {current} です。インポートすると変更されます。",
  "importMsg.folder_nested":
    "「{role}」フォルダーは変更されませんでした。未完了フォルダーと完了フォルダーは互いの内側に置けません。",
  "importMsg.folder_unusable":
    "「{role}」フォルダー {path} はここに存在しないか書き込めないため、インポートされません。",
  "importMsg.folders_unavailable":
    "ここではフォルダーをインポートできないため、「{role}」フォルダーはそのままです。",
  "importMsg.history_not_imported": "履歴はインポートされません。",
  "importMsg.item_invalid":
    "この項目（{kind}）はインポートできません。{field} の値が無効です。",
  "importMsg.item_unsupported": "この項目はインポートできません。",
  "importMsg.key_differs":
    "ここでは {scope} 用の別のAPIキーが使われています。インポートすると置き換えられます。",
  "importMsg.no_import": "元に戻せるインポートがありません。",
  "importMsg.no_snapshot":
    "このインポートのロールバック用コピーはもう利用できません。",
  "importMsg.not_latest": "元に戻せるのは最新のインポートだけです。",
  "importMsg.not_recognised": "{client} のファイルではないようです。",
  "importMsg.not_selected": "選択されていません。",
  "importMsg.not_settings":
    "{kind} は設定ではありません。インポートされるのは設定だけです。",
  "importMsg.partial_not_imported":
    "部分的なダウンロードはインポートされません。",
  "importMsg.queue_not_imported": "キューはインポートされません。",
  "importMsg.reload_failed":
    "インポートしたサーバーは保存されましたが、まだ読み込めませんでした。",
  "importMsg.same_as_existing":
    "ここにすでに同じものがあります（{existing}）。",
  "importMsg.script_never_run": "スクリプトはインポートも実行もされません。",
  "importMsg.server_differs":
    "このアドレスとユーザーのサーバー {existing} は {fields} が異なります。インポートするとそれらの設定が置き換えられます。",
  "importMsg.setting_not_supported":
    "{name} にはここに対応するものがないため、インポートされません。",
  "importMsg.new_key_needed":
    "{user} のWebログインのパスワードはインポートできません。それを使っていたアプリ用に、ここで新しいAPIキーを作成してください。",
  "importMsg.port_fixed":
    "待ち受けポートはこのサーバーの環境で固定されているため、変更されません。",
  "importMsg.setting_differs":
    "ここでは別の値 ({current}) が使われています。インポートするとそれが置き換えられます。",
  "importMsg.too_many_items":
    "ファイルに {limit} を超える設定が含まれています。",
  "importMsg.torrents_not_imported":
    "トレントは、再開データの有無にかかわらずインポートされません。",
  "importMsg.encrypted_not_imported":
    "JDownloader はこれを暗号化して保存しています。復号は行わないので、ここで手入力してください。",
  "importMsg.value_clamped":
    "{name} の値 {from} はここで許可される範囲を超えているため、{to} を使います。",
  "importMsg.unknown_client": "このクライアントの設定はインポートできません。",
  "importMsg.unknown_item": "その項目はプレビューにありません。",
  "importMsg.unknown_token":
    "プレビューの有効期限が切れたか不明です。ファイルをもう一度アップロードしてください。",
  "importMsg.upload_format":
    "設定ファイルをmultipartフォームデータとして「file」フィールドにアップロードしてください。",
  "importMsg.upload_invalid":
    "アップロードは有効なフォームデータではありません。",
  "importMsg.upload_no_file": "アップロードにファイルがありません。",
  "importMsg.upload_unreadable":
    "アップロードを読み取れませんでした。{limit} を超えるファイルは拒否されます。",
} satisfies Record<keyof typeof importMessages, string>;
