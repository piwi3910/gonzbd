import type { v2Settings } from "../en/v2Settings.ts";

// ja. Typed against the English keys: a key missing here fails tsc.
export const jaV2Settings = {
  "settings.v2.sub.general":
    "言語、表示、重複チェック、新しいダウンロードの動作",
  "settings.v2.sub.protocols":
    "各プロトコルのオンとオフ、速度制限、シード目標を設定します",
  "settings.v2.sub.storage":
    "フォルダー、カテゴリ、並べ替えルール、監視フォルダー、整理の対象",
  "settings.v2.sub.pp": "ダウンロード完了後の処理：修復、解凍、パスワード",
  "settings.v2.sub.arr":
    "SABnzbd と qBittorrent の API で Sonarr、Radarr、Prowlarr を接続します",
  "settings.v2.sub.notify":
    "Gonzo が出来事を知らせる先：チャンネル、イベント、クォータ警告、Webhook、プッシュ",
  "settings.v2.sub.plugins":
    "プラグインをインストールし、それぞれの権限を確認して、信頼する相手を決めます",
  "settings.v2.sub.rss": "ダウンロードを自動で追加するフィード",
  "settings.v2.sub.users": "アカウント、クォータ、API キー、トークン",
  "settings.v2.sub.network":
    "DNS、プロキシ、証明書、ポート、メトリクスのエンドポイント",
  "settings.v2.sub.backup":
    "設定のバックアップと復元、または別のクライアントからの取り込み",
  "settings.v2.sub.about": "実行中のバージョンと、新しいバージョンの有無",
  "settings.v2.sub.plugin": "このプラグインの設定",
  "settings.v2.unsaved.title": "未保存の変更",
  "settings.v2.unsaved.save": "変更を保存",
  "settings.v2.unsaved.discard": "変更を破棄",
  "settings.v2.unsaved.section": "このセクション",
  "settings.v2.leave.title": "保存せずに移動しますか？",
  "settings.v2.leave.body": "次の項目に未保存の変更があります：{names}。",
  "settings.v2.leave.stay": "このまま残る",
  "settings.v2.leave.leave": "保存せずに移動",
  "settings.v2.protocols.title": "プロトコル",
  "settings.v2.protocols.sub":
    "オフのプロトコルは新しいジョブを受け付けず、待機中のジョブは待機したままになります",
  "settings.v2.protocols.col.protocol": "プロトコル",
  "settings.v2.protocols.col.limit": "現在の速度制限",
  "settings.v2.protocols.col.state": "状態",
  "settings.v2.protocols.use": "{name} を使う",
  "settings.v2.protocols.switchedOn": "{name} をオンにしました",
  "settings.v2.protocols.switchedOff":
    "{name} をオフにしました。待機中のジョブは一時停止されます",
  "settings.v2.protocols.loadError": "プロトコルを読み込めませんでした",
} satisfies Record<keyof typeof v2Settings, string>;
