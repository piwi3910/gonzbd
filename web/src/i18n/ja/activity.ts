import type { activity } from "../en/activity.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaActivity = {
  "activity.hooks.loadFailed": "アクティビティログを読み込めませんでした",
  "activity.hooks.markFailed": "エントリを既読にできませんでした",
  "activity.hooks.logFailed": "ログを読み込めませんでした",
  "activity.hooks.levelFailed": "ログレベルを変更できませんでした",
  "activity.retry.added":
    "{name} は失敗しました。別のリリースを {to} として追加しました",
  "activity.retry.none":
    "{name} は失敗しました。ほかのリリースは追加されませんでした",
  "activity.retry.openNew": "新しいジョブを開く",
  "activity.retry.reason.no_indexers":
    "検索用のインデクサーが設定されていません",
  "activity.retry.reason.indexers_failed":
    "どのインデクサーも応答しませんでした",
  "activity.retry.reason.no_results":
    "インデクサーは何も見つけられませんでした",
  "activity.retry.reason.no_match": "同じリリースの結果はありませんでした",
  "activity.retry.reason.search_failed": "検索に失敗しました",
  "activity.retry.reason.result_expired":
    "追加する前に結果の有効期限が切れました",
  "activity.retry.reason.torrents_off":
    "ここでは BitTorrent が有効ではありません",
  "activity.retry.reason.fetch_failed": "トレントを取得できませんでした",
  "activity.retry.reason.duplicate": "そのリリースはすでにジョブです",
  "activity.retry.reason.route_refused":
    "カテゴリのルーティングがトレントを拒否しました",
  "activity.retry.reason.add_refused": "Gonzo がリリースの追加を拒否しました",
  "activity.retry.reason.add_failed": "リリースの追加に失敗しました",
  "activity.retry.reason.interrupted": "検索中に Gonzo が停止しました",
  "activity.retry.reason.shutting_down": "Gonzo は停止中でした",
  "activity.retry.reason.protocol_tried":
    "このリリースはそのプロトコルですでに試されています",
  "activity.source.all": "すべてのソース",
  "activity.source.job": "ジョブ",
  "activity.source.server": "サーバー",
  "activity.source.storage": "ストレージ",
  "activity.source.scheduler": "スケジューラ",
  "activity.source.settings": "設定",
  "activity.source.audit": "監査",
  "activity.source.notification": "通知",
  "activity.source.queue": "キュー",
  "activity.source.rss": "RSS",
  "activity.source.backup": "バックアップ",
  "activity.source.plugin": "プラグイン",
  "activity.day.today": "今日 · {date}",
  "activity.day.yesterday": "昨日 · {date}",
  "activity.event.jobAdded": "ジョブを追加しました",
  "activity.event.jobFailed": "ジョブが失敗しました",
  "activity.event.jobNotImported": "出力が未インポートです",
  "activity.event.jobHeld": "ジョブを保留しました",
  "activity.event.jobCompleted": "ジョブが完了しました",
  "activity.event.diskLow": "空き容量が基準を下回りました",
  "activity.event.serverDown": "サーバーがダウンしています",
  "activity.event.quotaLow": "サーバーのクォータ",
  "activity.event.queueFinished": "キューが完了しました",
  "activity.event.queuePaused": "キューを一時停止しました",
  "activity.event.queueResumed": "キューを再開しました",
  "activity.event.updateAvailable": "アップデートがあります",
  "activity.event.backupUploadFailed":
    "バックアップのアップロードに失敗しました",
  "activity.group.chat": "チャット",
  "activity.group.push": "プッシュ",
  "activity.group.email": "メール",
  "activity.group.homeMedia": "ホームとメディア",
  "activity.group.other": "その他",
  "activity.channel.email": "メール (SMTP)",
  "activity.channel.ntfy": "{host} のトピック {topic}",
  "activity.channel.webhookSigned":
    "任意の URL に JSON を POST (HMAC-SHA256 で署名)",
  "activity.channel.webhook": "任意の URL に JSON を POST",
  "activity.channel.email.summary": "{host} 経由の SMTP、宛先 {to}",
  "activity.channel.apprise": "Apprise API エンドポイントに POST",
  "activity.row.markRead.aria": "既読にする: {title}",
  "activity.tabs.all": "すべて",
  "activity.tabs.unread": "未読",
  "activity.tabs.warnings": "警告",
  "activity.tabs.errors": "エラー",
  "activity.tabs.audit": "監査",
  "activity.page.eyebrow": "システム",
  "activity.page.title": "アクティビティログ",
  "activity.page.sub":
    "Gonzo の動作と Gonzo への操作をすべて新しい順に表示します。機密情報は伏せ字になります",
  "activity.page.follow": "ライブ追従",
  "activity.page.markAllRead": "すべて既読にする",
  "activity.page.export": "エクスポート",
  "activity.list.aria": "アクティビティ",
  "activity.list.loading": "アクティビティログを読み込み中",
  "activity.list.loadEarlier": "以前のイベントを読み込む",
  "activity.filters.search": "イベントを検索",
  "activity.filters.source": "ソース",
  "activity.empty.title": "まだ何も起きていません",
  "activity.empty.noMatch": "一致するエントリはありません",
  "activity.empty.body":
    "ジョブの完了、サーバーのダウン、設定の変更、ログインなどがここに表示されます。",
  "activity.empty.noMatchBody": "タブ、ソース、検索条件を変更してください。",
  "activity.logs.title": "生ログ",
  "activity.logs.sub": "構造化 JSON (機密情報は伏せ字)",
  "activity.logs.level": "レベル",
  "activity.logs.empty": "このレベルのログ行はまだありません。",
  "activity.logs.debugHint":
    "デバッグ行はデバッグログが有効な間のみ保持されます。",
  "activity.logs.download": "ログをダウンロード",
  "activity.logs.debugUntil": "{time} までデバッグ · 停止",
  "activity.logs.debug15": "15 分間デバッグ",
  "activity.bell.label": "通知",
  "activity.bell.labelUnread": "通知、未読 {count} 件",
  "activity.bell.panel.aria": "最新のアクティビティ",
  "activity.bell.empty": "まだありません。",
  "activity.bell.list.aria": "最新のエントリ",
  "activity.bell.open": "アクティビティログを開く",
  "activity.bell.view": "アクティビティを表示",
  "activity.event.debridPremium": "debridのプレミアムが終了間近",
  "activity.event.seedingGoal": "シード目標に到達しました",
  "activity.event.killSwitch": "トレントのキルスイッチ",
  "activity.coded.seedingGoal.title": "{name} がシード目標に到達しました",
  "activity.coded.seedingGoal.ratio": "比率 {ratio} に到達しました。",
  "activity.coded.seedingGoal.time": "{minutes} 分間シードしました。",
  "activity.coded.killSwitch.down":
    "トレントのネットワークが停止中: トレントは一時停止しています",
  "activity.coded.killSwitch.up":
    "トレントのネットワークが復旧しました: トレントを再開します",
  "activity.coded.killSwitch.reason.noInterface":
    "ネットワークインターフェースが選択されていません。",
  "activity.coded.killSwitch.reason.interfacesUnreadable":
    "ネットワークインターフェースを一覧できません。",
  "activity.coded.killSwitch.reason.interfaceDown":
    "インターフェース {interface} はダウンしています。",
  "activity.coded.killSwitch.reason.interfaceNoAddress":
    "インターフェース {interface} にアドレスがありません。",
  "activity.coded.killSwitch.reason.interfaceMissing":
    "インターフェース {interface} は存在しません。",
  "activity.coded.killSwitch.reason.noProxy":
    "SOCKS5 プロキシが設定されていません。",
  "activity.coded.killSwitch.reason.proxyInvalid":
    "SOCKS5 プロキシのアドレスが無効です。",
  "activity.coded.killSwitch.reason.proxyUnreachable":
    "SOCKS5 プロキシが応答しません。",
  "activity.coded.killSwitch.reason.unknown":
    "ネットワーク経路を使用できません。",
  "activity.coded.debridPremium.ending":
    "{name}: プレミアムは{days, plural, other {#日}}後に終了します",
  "activity.coded.debridPremium.today": "{name}: プレミアムは本日終了します",
  "activity.coded.debridPremium.ended": "{name}: プレミアムは終了しました",
  "activity.coded.debridPremium.detail":
    "{service}アカウント {name}、プレミアムは{date}まで。このアカウント経由のダウンロードを続けるには更新してください。",
  "activity.coded.source.down":
    "{kind, select, debrid {Debridアカウント} remote {リモートソース} http {サイト} other {ソース}} {name} が停止しています",
  "activity.coded.source.up":
    "{kind, select, debrid {Debridアカウント} remote {リモートソース} http {サイト} other {ソース}} {name} が復旧しました",
  "activity.coded.source.reason.tokenRefused":
    "サービスがAPIトークンを拒否しました。",
  "activity.coded.source.reason.premiumExpired": "プレミアムは終了しました。",
  "activity.coded.source.reason.serviceDown":
    "サービスに障害が発生しています。",
  "activity.coded.source.reason.unreachable": "ソースに接続できません。",
  "activity.coded.source.reason.unknown": "動作していません。",
  "activity.event.sourceDown": "ソースの停止・復旧",
} satisfies Record<keyof typeof activity, string>;
