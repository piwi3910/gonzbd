import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const jaV2Import = {
  "import2.title": "{client}からインポート",
  "import2.sub":
    "設定のみ: サーバー、カテゴリ、APIキー、フォルダ、およびいくつかの名前付き設定。キュー、履歴、トレント、スクリプトはインポートされません。",
  "import2.picker": "インポート元のアプリ",
  "import2.upload.title": "{client}の設定",
  "import2.upload.aria": "{client}の設定をアップロード",
  "import2.fileLabel": "{client}の設定ファイル",
  "import2.file.sabnzbd": "sabnzbd.ini を選択してください。",
  "import2.file.nzbget":
    "nzbget.conf を選択してください。管理用パスワードは読み取られません。",
  "import2.file.qbittorrent":
    "qBittorrent.conf と categories.json を一緒に、または両方を含む zip を選択してください。",
  "import2.file.transmission":
    "settings.json、または Transmission の設定フォルダの zip を選択してください。",
  "import2.file.jdownloader":
    "JDownloader の cfg フォルダの JSON ファイル、またはその zip を選択してください。暗号化されたアカウントは復号されません。",
  "import2.chooseFiles": "先にファイルを選択してください。",
  "import2.configOnly":
    "インポートされるのは設定のみです。キュー、部分ダウンロード、履歴、トレント、スクリプトはインポートされません。",
  "import2.step.upload": "{client}の設定をアップロード",
  "import2.counts": "プレビューの合計",
  "import2.status.supported": "準備完了",
  "import2.status.changed": "ここと異なる",
  "import2.status.unsupported": "インポートしない",
  "import2.review.title": "{client}のファイルで見つかった設定",
  "import2.review.sub":
    "インポートする項目を選んでください。ここの設定と異なる項目は、指定した場合のみインポートされます。",
  "import2.none": "このファイルからインポートできるものはありません。",
  "import2.col.import": "インポート",
  "import2.col.value": "値",
  "import2.col.status": "状態",
  "import2.col.notes": "メモ",
  "import2.pick": "{name}をインポート",
  "import2.kind.setting": "設定",
  "import2.kind.schedule": "速度スケジュール",
  "import2.noLimit": "制限なし",
  "import2.setting.speed_usenet": "Usenet の速度制限",
  "import2.setting.speed_http": "Web ダウンロードの速度制限",
  "import2.setting.active_jobs_http": "同時 Web ダウンロード数",
  "import2.setting.speed_torrent": "BitTorrent のダウンロード制限",
  "import2.setting.speed_torrent_up": "BitTorrent のアップロード制限",
  "import2.setting.alt_speed_torrent": "BitTorrent の代替ダウンロード制限",
  "import2.setting.alt_speed_torrent_up": "BitTorrent の代替アップロード制限",
  "import2.setting.seed_ratio": "シード比率の目標",
  "import2.setting.seed_minutes": "シード時間の目標(分)",
  "import2.setting.torrent_port": "BitTorrent の待ち受けポート",
  "import2.replace": "ここと異なる設定を置き換える({count})",
  "import2.rollbackNote": "変更の前に、元に戻すためのコピーが保存されます。",
  "import2.chooseOther": "別のファイルを選ぶ",
  "import2.apply": "選択した{count}件をインポート",
  "import2.done": "インポートが完了しました",
  "import2.action.created": "追加",
  "import2.action.updated": "置き換え",
  "import2.action.skipped": "スキップ",
  "setup2.import.other": "別のアプリからインポート",
} satisfies Record<keyof typeof v2Import, string>;
