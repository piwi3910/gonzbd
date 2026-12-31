import type { v2Users } from "../en/v2Users.ts";

// Typed against the English keys: a key missing here fails tsc.
export const jaV2Users = {
  "v2users.plugins.network.granted":
    "{count, plural, other {# 個のホスト}}にネットワークアクセスが許可されています。",
  "v2users.plugins.network.none": "ネットワークアクセスは許可されていません。",
  "v2users.plugins.unsigned.on": "署名のないプラグインを許可しています",
  "v2users.plugins.unsigned.off": "署名のないプラグインは拒否されます",
  "v2users.plugins.policy.title": "プラグインのポリシー",
  "v2users.plugins.policy.sub":
    "プラグインはサンドボックスで実行され、承認した権限の範囲でのみ動作します",
  "v2users.import.title": "他のアプリからインポート",
  "v2users.import.sub":
    "設定のみ: サーバー、キー、カテゴリ、フォルダー。キュー、途中のダウンロード、履歴はインポートされません。",
  "v2users.import.qbittorrent":
    "qBittorrent.conf と categories.json: カテゴリ、保存先、速度とシードの上限",
  "v2users.import.nzbget":
    "nzbget.conf: サーバー、カテゴリ、フォルダー、速度上限",
  "v2users.import.transmission":
    "settings.json: フォルダー、速度上限、代替速度のスケジュール",
  "v2users.import.jdownloader":
    "cfg フォルダー: ダウンロード先、速度上限、同時ダウンロード数",
  "v2users.import.go": "インポート",
  "v2users.import.goAria": "{client} からインポート",
} satisfies Record<keyof typeof v2Users, string>;
