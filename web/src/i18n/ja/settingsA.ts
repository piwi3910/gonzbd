import type { settingsA } from "../en/settingsA.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaSettingsA = {
  "settings.general.title": "一般",
  "settings.general.description":
    "このインストールの名前と時刻の扱いを設定します",
  "settings.general.what": "一般設定",
  "settings.general.save": "一般設定を保存",
  "settings.general.saved": "一般設定を保存しました",
  "settings.general.baseUrlRestart":
    "ベース URL は Gonzo の再起動後に反映されます",
  "settings.general.restartTitle":
    "ベース URL を反映するには Gonzo を再起動してください",
  "settings.general.restartBody":
    "Gonzo は現在 {running} で提供されています。保存されたベース URL は {saved} です。",
  "settings.general.instanceName": "インスタンス名",
  "settings.general.instanceName.hint":
    "ブラウザのタブのタイトルに表示されます",
  "settings.general.timeZone": "タイムゾーン",
  "settings.general.timeZone.hint":
    "スケジューラのタイムゾーンです。スケジュールルール、休暇、夜間バックアップにも使われます。すぐに反映されます",
  "settings.general.timeZone.now": "このタイムゾーンの現在時刻",
  "settings.general.useHost": "コンテナのホストのタイムゾーンを使用",
  "settings.general.useHost.hint":
    "選択する代わりに、ホストまたはコンテナのタイムゾーン (TZ 変数、なければ /etc/localtime) に従います。現在は {zone} です",
  "settings.general.startPaused": "新しいダウンロードを一時停止で開始",
  "settings.general.startPaused.hint":
    "Web アプリ、ブラウザ拡張機能、ネイティブ API から追加したダウンロードは、リクエストで別の指定がない限り、再開するまでキューで待機します。SABnzbd 互換および qBittorrent 互換 API 経由で追加したダウンロード、RSS フィード、監視フォルダーは従来どおりすぐに開始します",
  "settings.general.allowUnsignedPlugins": "署名のないプラグインを許可",
  "settings.general.allowUnsignedPlugins.hint":
    "オフ: プラグインは、信頼できる鍵で署名されたパッケージからのみインストールまたは更新できます。すでにインストール済みのプラグインはそのまま動作します",
  "settings.general.baseUrl": "ベース URL",
  "settings.general.baseUrl.provisioned":
    "GONZO_BASE_URL または設定ファイルで指定されています。変更はそちらで行ってください",
  "settings.general.baseUrl.hint":
    "Gonzo を提供するパスです (例: /gonzo)。空の場合はルートで提供されます。再起動後に反映されます",
  "settings.general.speedUnits": "速度の単位",
  "settings.general.speedUnits.hint":
    "速度はすべて、回線の契約に合わせてバイト (KiB/s、MiB/s、GiB/s) またはビット (Kbit/s、Mbit/s、Gbit/s) で表示・入力します。1 Mbit/s は毎秒 1,000,000 ビットです。個人の設定で、選ぶとすぐに保存されます",
  "settings.general.speedUnits.bytes": "バイト (MiB/s)",
  "settings.general.speedUnits.bits": "ビット (Mbit/s)",
  "settings.general.speedUnits.saved": "速度の単位を保存しました",
  "settings.general.language": "言語",
  "settings.general.language.hint":
    "インターフェースの言語です。自動の場合はブラウザの設定に従います。個人の設定で、選ぶとすぐに保存されます。ジョブが失敗した詳しい理由など、サーバーが書くメッセージは英語のままです",
  "settings.general.language.auto": "自動 (ブラウザ)",
  "settings.general.language.saved": "言語を保存しました",
  "settings.panes.general": "一般",
  "settings.panes.downloads": "ダウンロード",
  "settings.panes.storage": "ストレージとカテゴリ",
  "settings.panes.pp": "後処理",
  "settings.panes.integrations": "API アクセス",
  "settings.panes.notifications": "通知",
  "settings.panes.webhooks": "サードパーティ連携",
  "settings.panes.app": "スマートフォン・デスクトップアプリ",
  "settings.panes.metrics": "メトリクス",
  "settings.panes.watch": "監視フォルダ",
  "settings.panes.rss": "RSS フィード",
  "settings.panes.users": "ユーザー",
  "settings.panes.network": "ネットワークとプロキシ",
  "settings.panes.backup": "バックアップとインポート",
  "settings.panes.appearance": "外観",
  "settings.panes.about": "情報とアップデート",
  "settings.panes.settings": "設定",
  "settings.panes.group.core": "基本",
  "settings.panes.group.connect": "接続",
  "settings.panes.group.security": "セキュリティ",
  "settings.panes.group.system": "システム",
  "settings.common.loadingWhat": "{what}を読み込み中",
  "settings.common.couldNotLoad": "{what}を読み込めませんでした",
  "settings.common.notAvailableYet": "{title}はまだ利用できません",
  "settings.aboutPane.checkOff": "確認はオフです",
  "settings.aboutPane.notChecked": "まだ確認していません",
  "settings.aboutPane.firstCheck": "最初の確認はまもなく実行されます",
  "settings.aboutPane.available": "バージョン {latest} が利用可能です",
  "settings.aboutPane.upToDate": "最新です ({version})",
  "settings.aboutPane.noInfo": "リリース情報はまだありません",
  "settings.aboutPane.releaseNotes": "リリースノート",
  "settings.aboutPane.lastChecked": "最終確認: {when}",
  "settings.aboutPane.lastCheckedFailed":
    "最終確認: {when}。リリースサーバーに接続できませんでした",
  "settings.aboutPane.what": "バージョンの詳細",
  "settings.aboutPane.checkOn": "アップデートの確認をオンにしました",
  "settings.aboutPane.checkTurnedOff": "アップデートの確認をオフにしました",
  "settings.aboutPane.alertTitle": "Gonzo {latest} が利用可能です",
  "settings.aboutPane.alertBody": "現在のバージョンは {version} です。",
  "settings.aboutPane.backUpNow": "今すぐバックアップ",
  "settings.aboutPane.backUpPassphrase": "パスフレーズでバックアップ",
  "settings.aboutPane.installsNothing":
    "Gonzo は自分では何もインストールしません。先にバックアップを取り、新しいイメージはご自身で再デプロイしてください。",
  "settings.aboutPane.version.title": "バージョン",
  "settings.aboutPane.version.description": "現在実行中のビルド",
  "settings.aboutPane.commit": "コミット",
  "settings.aboutPane.buildDate": "ビルド日",
  "settings.aboutPane.goVersion": "Go のバージョン",
  "settings.aboutPane.platform": "プラットフォーム",
  "settings.aboutPane.data.title": "データのクレジット",
  "settings.aboutPane.data.description":
    "Gonzo に同梱されるデータと、そのライセンスが求める表示です。",
  "settings.aboutPane.geoCredit": "IP ジオロケーション提供: {source}",
  "settings.aboutPane.geo": "IP から国へ",
  "settings.aboutPane.geo.hint":
    "外部サービスに問い合わせずに、torrent のピアを国に割り当てます。ライセンスは CC BY 4.0 です。",
  "settings.aboutPane.geoBuilt": "{month} 版のデータベース",
  "settings.aboutPane.geoMissing": "このビルドには含まれていません",
  "settings.aboutPane.updates.title": "アップデート",
  "settings.aboutPane.updates.description":
    "新しいリリースが公開されたら確認します",
  "settings.aboutPane.check": "新しいリリースを確認",
  "settings.aboutPane.check.hint":
    "既定ではオフです。オンにすると、Gonzo は 1 日 1 回プロジェクトの GitHub リリースを確認します。送信プロキシが設定されていればそれを経由します。リクエストには gonzo/<version> のみが含まれ、あなたやこのインストールに関する情報は含まれません。通知を受け取るには、通知で「アップデートあり」イベントをオンにしてください",
  "settings.aboutPane.latest": "最新リリース",
  "settings.appearancePane.theme.system": "システム",
  "settings.appearancePane.theme.light": "ライト",
  "settings.appearancePane.theme.dark": "ダーク",
  "settings.appearancePane.density.comfortable": "標準",
  "settings.appearancePane.density.compact": "コンパクト",
  "settings.appearancePane.saved": "外観を保存しました",
  "settings.appearancePane.title": "外観",
  "settings.appearancePane.description":
    "Gonzo の見た目を設定します。ユーザーごとに保持されます",
  "settings.appearancePane.save": "外観を保存",
  "settings.appearancePane.footerNote": "アカウントに保存されます",
  "settings.appearancePane.theme": "テーマ",
  "settings.appearancePane.theme.hint":
    "システムを選ぶと、この端末のライト/ダーク設定に従います",
  "settings.appearancePane.density": "表示密度",
  "settings.appearancePane.density.hint":
    "コンパクトにすると 1 画面に表示できる行が増えます",
  "settings.appearancePane.showResources": "トップバーに CPU とメモリを表示",
  "settings.appearancePane.showResources.hint":
    "広い画面でダウンロード速度の横に表示します。クリックすると診断が開きます",
  "settings.appearancePane.showTorrentFiles":
    "トレントの追加時にファイルを選ぶ",
  "settings.appearancePane.showTorrentFiles.hint":
    "「ダウンロードを追加」ダイアログに、トレントのファイル（マグネットリンクはメタデータの到着後）を表示します。オフにすると、API 経由の追加と同様に、不要な拡張子のルールで除外されるファイルを除くすべてのファイルを追加します。",
  "settings.appSection.qrTooLong": "アドレスが長すぎて QR コードにできません。",
  "settings.appSection.loadFailed": "プッシュ設定を読み込めませんでした",
  "settings.appSection.pushOn": "この端末のプッシュはオンです",
  "settings.appSection.pushOnBody": "{device} に通知が届きます。",
  "settings.appSection.pushOff": "この端末のプッシュはオフです",
  "settings.appSection.turnOnFailed": "プッシュをオンにできませんでした",
  "settings.appSection.turnOffFailed": "プッシュをオフにできませんでした",
  "settings.appSection.testSent":
    "{count, plural, other {# 台}}の端末にテストを送信しました",
  "settings.appSection.testPartial":
    "テストは {total} 台中 {sent} 台に届きました",
  "settings.appSection.testPartialBody":
    "到達できない端末は、プッシュサービスが期限切れと通知した時点で削除されます。",
  "settings.appSection.testFailed": "テストプッシュに失敗しました",
  "settings.appSection.removed": "{device} を削除しました",
  "settings.appSection.removeFailed": "{device} を削除できませんでした",
  "settings.appSection.quietSaved": "おやすみ時間を保存しました",
  "settings.appSection.quietOff": "おやすみ時間をオフにしました",
  "settings.appSection.noDevice":
    "登録されている端末はありません。オンにすると、ここで通知を受け取れます。",
  "settings.appSection.devicesSubscribed":
    "{count, plural, other {# 台}}の端末が登録済み · {names}",
  "settings.appSection.title": "スマートフォン・デスクトップアプリ",
  "settings.appSection.description":
    "ブラウザから Gonzo をインストールできます。アプリストアは不要です",
  "settings.appSection.install": "アプリとしてインストール",
  "settings.appSection.install.hint":
    "スマートフォンでこのページを開き、「ホーム画面に追加」を選んでください",
  "settings.appSection.showQr": "QR コードを表示",
  "settings.appSection.push": "プッシュ通知",
  "settings.appSection.sendTest": "テストを送信",
  "settings.appSection.pushAria": "プッシュ",
  "settings.appSection.quiet": "おやすみ時間",
  "settings.appSection.quiet.hint":
    "この時間帯は、失敗を除いてプッシュ通知を送りません",
  "settings.appSection.thisDevice": "{device} (この端末)",
  "settings.appSection.lastPush": "最後のプッシュ: {time}",
  "settings.appSection.lastPushFailed": "最後のプッシュに失敗: {error}",
  "settings.appSection.noAnswer": "応答なし",
  "settings.appSection.noPushYet": "プッシュは未送信",
  "settings.appSection.removeDevice": "{device} を削除",
  "settings.appSection.qr.description":
    "スマートフォンのカメラでスキャンし、「ホーム画面に追加」を選んでください。",
  "settings.appSection.qr.aria": "{address} の QR コード",
  "settings.appSection.notHttps":
    "このアドレスは HTTPS ではないため、スマートフォンではブックマークとして追加され、プッシュを受信できません。完全なアプリとして使うには HTTPS で Gonzo を開いてください。",
  "settings.backupKeyCard.copied": "バックアップキーをコピーしました",
  "settings.backupKeyCard.couldNotCopy": "コピーできませんでした",
  "settings.backupKeyCard.couldNotShow":
    "バックアップキーを表示できませんでした",
  "settings.backupKeyCard.copyByHand":
    "キーを選択して手動でコピーしてください。",
  "settings.backupKeyCard.title": "バックアップキー",
  "settings.backupKeyCard.keyId": "キー ID {id}",
  "settings.backupKeyCard.download": "ダウンロード",
  "settings.backupKeyCard.keepCopy": "別の場所にもコピーを保管してください",
  "settings.backupKeyCard.keepCopy.body":
    "このキーは、パスワードマネージャーなどこのサーバーの外に保管してください。キーがないと、このキーで保護されたバックアップは、別のマシンや状態フォルダを失った後には復元できません。",
  "settings.backupKeyCard.sub":
    "すべてのバックアップには、このインスタンスのバックアップキーで暗号化されたシークレットが含まれます",
  "settings.backupKeyCard.showButton": "バックアップキーを表示",
  "settings.backupKeyCard.keyIdNote": "キー ID",
  "settings.backupKeyCard.note":
    "キーのコピーをこのサーバー以外の場所に保管してください。キーがないと、バックアップ内のシークレットは別のマシンや状態フォルダを失った後には復元できません。パスフレーズで保護したバックアップには、代わりにそのパスフレーズが必要です。",
  "settings.backup.kind.manual": "手動",
  "settings.backup.kind.nightly": "夜間",
  "settings.backup.kind.before_upgrade": "アップグレード前",
  "settings.backup.kind.before_import": "インポート前",
  "settings.backup.kind.before_restore": "復元前",
  "settings.backup.today": "今日 {time}",
  "settings.backup.yesterday": "昨日 {time}",
  "settings.backup.dayTime": "{date} {time}",
  "settings.backup.andMore": "{shown}、ほか {count} 件",
  "settings.backup.cmp.counts": "バックアップ {backup} 件 · 現在 {now} 件",
  "settings.backup.cmp.wouldBeRemoved": "{names} が削除されます",
  "settings.backup.cmp.wouldComeBack": "{names} が戻ります",
  "settings.backup.cmp.keysChanged":
    "バックアップ {backup} 件 · 現在 {now} 件: {changed} 件が変更されます",
  "settings.backup.cmp.catsChanged":
    "バックアップ {backup} 件 · 現在 {now} 件、{changed} 件が変更",
  "settings.backup.cmp.history": "バックアップ {backup} 行 · 現在 {now} 行",
  "settings.backup.cmp.servers": "サーバー",
  "settings.backup.cmp.categories": "カテゴリ",
  "settings.backup.cmp.apiKeys": "API キー",
  "settings.backup.cmp.historyLabel": "履歴",
  "settings.backupPane.step.check": "ファイルを確認",
  "settings.backupPane.step.compare": "比較",
  "settings.backupPane.step.restore": "復元",
  "settings.backupPane.step.recheck": "キューを再確認",
  "settings.backupPane.passphrase.tooShort": "{min} 文字以上にしてください。",
  "settings.backupPane.passphrase.mismatch":
    "2 つのパスフレーズが一致しません。",
  "settings.backupPane.passphrase.title": "パスフレーズで保護",
  "settings.backupPane.passphrase.confirm": "パスフレーズでバックアップ",
  "settings.backupPane.passphrase.note":
    "このバックアップ内のサーバーのパスワードと API キーは、このインスタンスのバックアップキーの代わりに、このパスフレーズから作ったキーで暗号化されます。そのため、別のマシンでも復元できます。Gonzo はパスフレーズを保存しません。パスフレーズがないと、これらのシークレットは復元できません。バックアップのそれ以外の内容は暗号化されません。",
  "settings.backupPane.passphrase": "パスフレーズ",
  "settings.backupPane.passphrase.repeat": "パスフレーズを再入力",
  "settings.backupPane.made": "バックアップを作成しました",
  "settings.backupPane.madeSealed":
    "{name} (シークレットはパスフレーズで保護されています)",
  "settings.backupPane.failed": "バックアップに失敗しました",
  "settings.backupPane.couldNotDownload": "ダウンロードできませんでした",
  "settings.backupPane.deleted": "バックアップを削除しました",
  "settings.backupPane.couldNotDelete": "削除できませんでした",
  "settings.backupPane.restored": "バックアップを復元しました",
  "settings.backupPane.title": "バックアップ",
  "settings.backupPane.sub":
    "設定、サーバー、キー、カテゴリ、スケジュール、履歴を含みます。シークレットはこのインスタンスのバックアップキーで暗号化されます。ダウンロードしたファイル自体は含まれません。",
  "settings.backupPane.sealInstead": "代わりにパスフレーズで保護",
  "settings.backupPane.backUpNow": "今すぐバックアップ",
  "settings.backupPane.what": "バックアップ",
  "settings.backupPane.empty":
    "バックアップはまだありません。「今すぐバックアップ」で最初のバックアップを作成します。",
  "settings.backupPane.newestFirst": "バックアップ (新しい順)",
  "settings.backupPane.col.file": "ファイル",
  "settings.backupPane.col.made": "作成日時",
  "settings.backupPane.col.size": "サイズ",
  "settings.backupPane.col.kind": "種類",
  "settings.backupPane.col.actions": "操作",
  "settings.backupPane.downloadFile": "{name} をダウンロード",
  "settings.backupPane.restoreFile": "{name} を復元",
  "settings.backupPane.deleteFile": "{name} を削除",
  "settings.backupPane.restoreTitle": "{name} を復元しますか?",
  "settings.backupPane.restoreMeta": "作成: {when} · Gonzo v{version}",
  "settings.backupPane.restoreButton": "復元",
  "settings.backupPane.checking": "ファイルを確認しています…",
  "settings.backupPane.cannotRestore": "このバックアップは復元できません",
  "settings.backupPane.pauseTitle": "復元中はダウンロードが一時停止します",
  "settings.backupPane.pauseBody":
    "約 {seconds} 秒かかります。現在キューにあるジョブは保持され、復元後に再確認されます。ディスク上のファイルには触れません。先に現在の状態のバックアップが作成されます。",
  "settings.backupPane.plainTitle":
    "このバックアップにはシークレットが含まれます",
  "settings.backupPane.plainBody":
    "サーバーのパスワードと API キーが、暗号化されずに平文でファイルに含まれています。古い Gonzo で作成されたものです。復元すると、現在使用中のものが置き換えられます。",
  "settings.backupPane.secretsBackTitle": "シークレットも復元されます",
  "settings.backupPane.secretsBackBody":
    "このインスタンスのバックアップキーで暗号化されているため、サーバーのパスワードと API キーは確認なしで復元されます。",
  "settings.backupPane.keyForSecrets": "シークレット用のバックアップキー",
  "settings.backupPane.keyForSecrets.placeholder":
    "バックアップキーを貼り付けます。空にするとシークレット以外をすべて復元します",
  "settings.backupPane.passForSecrets": "シークレット用のパスフレーズ",
  "settings.backupPane.passForSecrets.placeholder":
    "空にするとシークレット以外をすべて復元します",
  "settings.backupPane.restoring":
    "復元中です。完了するまでダウンロードは一時停止されます。",
  "settings.backupPane.doneTitle": "復元しました",
  "settings.backupPane.doneBody":
    "以前の状態のバックアップは {previous} です。キュー内の {count, plural, other {# 件のジョブ}}を再確認しました{pause, select, paused {。ダウンロードは以前のとおり一時停止のままです。} resumed {。ダウンロードを再開しました。} other {。}}{secrets, select, restored {サーバーのパスワードと API キーはバックアップから復元されました。} kept {以前使用していたサーバーのパスワードと API キーは保持されました。} other {}}",
  "settings.backupPane.keptWord": "保持",
  "settings.backupPane.deleteTitle": "{name} を削除しますか?",
  "settings.backupPane.deleteButton": "バックアップを削除",
  "settings.backupPane.deleteBody":
    "アーカイブはこのサーバーから削除されます。ダウンロード済みのファイルには影響しません。",
  "settings.backupPane.auto.what": "自動バックアップの設定",
  "settings.backupPane.auto.timeError":
    "24 時間形式の HH:MM で入力してください (例: 12:00)。",
  "settings.backupPane.auto.daysError":
    "1 以上の整数の日数を入力してください。",
  "settings.backupPane.auto.folderError":
    "/ で始まる絶対パスを入力してください。",
  "settings.backupPane.auto.saved": "自動バックアップを保存しました",
  "settings.backupPane.auto.title": "自動バックアップ",
  "settings.backupPane.auto.saveAria": "自動バックアップを保存",
  "settings.backupPane.auto.nightly": "夜間の実行時刻",
  "settings.backupPane.auto.nightly.hint":
    "空にすると夜間バックアップを行いません。インポートや復元の前にも作成されます",
  "settings.backupPane.auto.timeAria": "バックアップ時刻",
  "settings.backupPane.auto.keep": "保持期間",
  "settings.backupPane.auto.keep.hint":
    "夜間バックアップを保持する日数です。手動バックアップは削除するまで残ります",
  "settings.backupPane.auto.daysAria": "保持する日数",
  "settings.backupPane.auto.folder": "フォルダ",
  "settings.backupPane.auto.folder.hint":
    "別のフォルダを選ばない限り、状態ボリュームに保存されます",
  "settings.backupPane.auto.folderAria": "バックアップフォルダ",
  "settings.backupPane.import.none": "インポートはまだありません。",
  "settings.backupPane.import.rolledBack": "ロールバック済み",
  "settings.backupPane.import.rollbackKept": "ロールバック用コピーあり",
  "settings.backupPane.import.noRollback": "ロールバックできなくなりました",
  "settings.backupPane.import.last":
    "前回のインポート: {when} · サーバー {servers} 件、キー {keys} 件、カテゴリ {categories} 件 · {state}",
  "settings.backupPane.import.loadFailed":
    "前回のインポートを読み込めませんでした。",
  "settings.backupPane.import.title": "SABnzbd からインポート",
  "settings.backupPane.import.sub":
    "サーバー、キー、カテゴリ、パスが対象です。キューや履歴は含まれません",
  "settings.backupPane.import.open": "インポートを開く",
  "settings.categoriesCard.noCap": "上限なし",
  "settings.categoriesCard.custom": "カスタム…",
  "settings.categoriesCard.aliases.tooMany":
    "1 つのカテゴリに設定できるエイリアスは最大 50 個です。",
  "settings.categoriesCard.aliases.tooLong":
    "「{alias}…」は 100 文字を超えています。",
  "settings.categoriesCard.aliases.twice": "「{alias}」が重複しています。",
  "settings.categoriesCard.couldNotReorder": "並べ替えできませんでした",
  "settings.categoriesCard.nameRequired":
    "カテゴリの名前を入力してください (例: tv、movies)。",
  "settings.categoriesCard.nameExists":
    "同じ名前のカテゴリが既にあります。一覧から編集してください。",
  "settings.categoriesCard.capError":
    "{unit} で速度を入力してください (例: {example})。",
  "settings.categoriesCard.saved": "カテゴリ {name} を保存しました",
  "settings.categoriesCard.deleted": "カテゴリ {name} を削除しました",
  "settings.categoriesCard.moved":
    "{count, plural, other {# 件のジョブ}}を {target} に移動しました。",
  "settings.categoriesCard.movedDefault":
    "{count, plural, other {# 件のジョブ}}を既定のカテゴリに移動しました。",
  "settings.categoriesCard.couldNotDelete": "{name} を削除できませんでした",
  "settings.categoriesCard.what": "カテゴリ",
  "settings.categoriesCard.title": "カテゴリ",
  "settings.categoriesCard.sub":
    "ジョブが複数のカテゴリに一致する場合は、順序が優先順位になります。ドラッグして並べ替えられます。API を使うアプリは名前でカテゴリを指定します。",
  "settings.categoriesCard.add": "カテゴリを追加",
  "settings.categoriesCard.byPrecedence": "カテゴリ (優先順位順)",
  "settings.categoriesCard.col.order": "順序",
  "settings.categoriesCard.col.category": "カテゴリ",
  "settings.categoriesCard.col.folder": "フォルダ",
  "settings.categoriesCard.col.priority": "優先度",
  "settings.categoriesCard.col.pp": "後処理",
  "settings.categoriesCard.col.cap": "速度上限",
  "settings.categoriesCard.col.unpack": "展開",
  "settings.categoriesCard.col.actions": "操作",
  "settings.categoriesCard.defaultChip": "* 既定",
  "settings.categoriesCard.completeFolder": "(完了フォルダ)",
  "settings.categoriesCard.directUnpack": "ダイレクト展開",
  "settings.categoriesCard.editCategory": "カテゴリ {name} を編集",
  "settings.categoriesCard.deleteCategory": "カテゴリ {name} を削除",
  "settings.categoriesCard.newCategory": "新しいカテゴリ",
  "settings.categoriesCard.editTitle": "カテゴリを編集 · {name}",
  "settings.categoriesCard.defaultWord": "既定",
  "settings.categoriesCard.editor.description":
    "新しいジョブに適用されます。実行中のジョブは現在の設定のままです",
  "settings.categoriesCard.moveUp": "上へ移動",
  "settings.categoriesCard.moveDown": "下へ移動",
  "settings.categoriesCard.saveAria": "カテゴリを保存",
  "settings.categoriesCard.name": "名前",
  "settings.categoriesCard.name.defaultHint":
    "既定のカテゴリは名前の変更も削除もできません",
  "settings.categoriesCard.name.hint":
    "カテゴリの名前は変更できません。削除して新しく追加してください",
  "settings.categoriesCard.outputFolder": "出力フォルダ",
  "settings.categoriesCard.outputFolder.hint": "完了フォルダの中に作成されます",
  "settings.categoriesCard.defaultPriority": "既定の優先度",
  "settings.categoriesCard.capLabel": "このカテゴリの速度上限",
  "settings.categoriesCard.capHint": "全体の制限も引き続き適用されます",
  "settings.categoriesCard.customCap": "カスタム速度上限 ({unit})",
  "settings.categoriesCard.pp": "後処理",
  "settings.categoriesCard.encrypted": "暗号化アーカイブ",
  "settings.categoriesCard.duplicates": "重複",
  "settings.categoriesCard.followDefault": "既定に従う ({value})",
  "settings.categoriesCard.debrid": "トレントを debrid に送る",
  "settings.categoriesCard.debrid.none": "debrid を使わない",
  "settings.categoriesCard.debrid.hint":
    "このカテゴリーのトレントとマグネットリンクは、拒否されずにこの debrid アカウントに送られます。",
  "settings.categoriesCard.torbox": "TorBox Usenet",
  "settings.categoriesCard.torbox.hint":
    "NZB とその名前を TorBox に送ります。TorBox が取得し、ファイルを HTTPS で提供します。フォールバックは、自分のサーバーでジョブを完了できないとき、またはサーバーが未設定のときだけ送ります。",
  "settings.categoriesCard.torbox.off": "オフ",
  "settings.categoriesCard.torbox.fallback": "フォールバック",
  "settings.categoriesCard.torbox.always": "常に",
  "settings.categoriesCard.torboxAccount": "TorBox アカウント",
  "settings.categoriesCard.torboxAccount.auto": "自動",
  "settings.categoriesCard.debridUncached": "キャッシュにない場合",
  "settings.categoriesCard.debridUncached.hint":
    "debrid サービスがキャッシュに持っていない場合、このカテゴリの torrent をどうするか。",
  "settings.categoriesCard.debridUnknown": "サービスが判断できない場合",
  "settings.categoriesCard.debridUnknown.hint":
    "サービスにキャッシュ確認がない(Real-Debrid、AllDebrid)、確認に失敗した、または torrent に情報ハッシュがない場合も同じです。ダウンロードが止められることはありません。",
  "settings.categoriesCard.debridPolicy.debrid": "それでも debrid に送る",
  "settings.categoriesCard.debridPolicy.torrent":
    "BitTorrent クライアントでダウンロードする",
  "settings.categoriesCard.debridPolicy.refuse": "拒否する",
  "settings.categoriesCard.debridPolicy.asUncached":
    "キャッシュにないものとして扱う",
  "settings.categoriesCard.debridPolicy.custom": "カスタムの順序(API で設定)",
  "settings.categoriesCard.matchNames": "一致する名前",
  "settings.categoriesCard.matchNames.hint":
    "カテゴリなしで届いたジョブに使われます",
  "settings.categoriesCard.aliasesLabel": "エイリアス",
  "settings.categoriesCard.aliases.hint":
    "このカテゴリの別名です (インデクサーのカテゴリ名や番号など)。* は任意の文字列、? は任意の 1 文字に一致し、大文字と小文字は区別しません。カテゴリ名が完全に一致するものが優先され、次に一覧の上から順に、エイリアスが一致する最初のカテゴリが選ばれます。",
  "settings.categoriesCard.direct": "ダイレクト展開",
  "settings.categoriesCard.direct.hint":
    "残りをダウンロードしている間にアーカイブを展開します。大きなジョブは早く完了しますが、ディスク I/O が増えます",
  "settings.categoriesCard.direct.followHint":
    "後処理ペインの既定に従います。残りをダウンロードしている間にアーカイブを展開します。大きなジョブは早く完了しますが、ディスク I/O が増えます",
  "settings.categoriesCard.deobfuscate": "難読化されたファイルの名前を復元",
  "settings.categoriesCard.deobfuscate.hint":
    "アーカイブのヘッダー、NZB の件名、ファイルの種類から本来の名前を復元します",
  "settings.categoriesCard.deobfuscate.followHint":
    "後処理ペインの既定に従います。アーカイブのヘッダー、NZB の件名、ファイルの種類から本来の名前を復元します",
  "settings.categoriesCard.samples": "サンプルファイルを削除",
  "settings.categoriesCard.samples.hint":
    "メインの動画よりはるかに小さいサンプルやプルーフのファイルを削除します",
  "settings.categoriesCard.samples.followHint":
    "後処理ペインの既定に従います。メインの動画よりはるかに小さいサンプルやプルーフのファイルを削除します",
  "settings.categoriesCard.hardlink":
    "完了したファイルをダウンロード中にハードリンク",
  "settings.categoriesCard.hardlink.notPossible":
    "現在は利用できません: {reason}",
  "settings.categoriesCard.hardlink.hint":
    "残りをダウンロードしている間に、検証済みでアーカイブではないファイルを、完了フォルダ内のジョブのフォルダにリンクします。ジョブが失敗した場合は再び削除されます",
  "settings.categoriesCard.hardlink.followHint":
    "後処理ペインの既定に従います。残りをダウンロードしている間に、検証済みでアーカイブではないファイルを、完了フォルダ内のジョブのフォルダにリンクします。ジョブが失敗した場合は再び削除されます",
  "settings.categoriesCard.sbl": "優先度の低いカテゴリより常に先に開始",
  "settings.categoriesCard.deleteTitle": "カテゴリ {name} を削除しますか?",
  "settings.categoriesCard.deleteButton": "カテゴリを削除",
  "settings.categoriesCard.deleteBody":
    "完了済みのダウンロードには影響しません。このカテゴリの待機中または実行中のダウンロードは、次のカテゴリに移動します:",
  "settings.categoriesCard.moveTo": "待機中のダウンロードの移動先",
  "settings.categoriesCard.defaultCategory": "既定のカテゴリ",
  "settings.clientKeysBox.couldNotCopy": "コピーできませんでした",
  "settings.clientKeysBox.copied": "キーをコピーしました",
  "settings.clientKeysBox.copyByHand":
    "キーを選択して手動でコピーしてください。",
  "settings.clientKeysBox.newKeyFor": "{name} の新しいキー",
  "settings.clientKeysBox.keyFor": "{name} のキー",
  "settings.clientKeysBox.shownOnce":
    "今すぐコピーしてください。表示されるのは一度だけです。Gonzo はハッシュのみを保持するため、再表示できません。",
  "settings.clientKeysBox.copyKey": "キーをコピー",
  "settings.clientKeysBox.apiKey": "API キー",
  "settings.clientKeysBox.rotatedHint":
    "古いキーは無効になりました。このキーをアプリに設定してください。",
  "settings.clientKeysBox.newHint":
    "このキーをアプリの API キーとして設定してください。",
  "settings.clientKeysBox.nameRequired":
    "このキーを使うアプリの名前を入力してください",
  "settings.clientKeysBox.new.title": "新しいキー",
  "settings.clientKeysBox.new.description":
    "アプリごとに 1 つのキーを作成するため、それぞれ個別に無効化やローテーションができます。",
  "settings.clientKeysBox.create": "キーを作成",
  "settings.clientKeysBox.app": "アプリ",
  "settings.clientKeysBox.app.placeholder": "ツールまたはアプリ",
  "settings.clientKeysBox.can": "権限",
  "settings.clientKeysBox.couldNotEnable": "{name} を有効にできませんでした",
  "settings.clientKeysBox.couldNotDisable": "{name} を無効にできませんでした",
  "settings.clientKeysBox.revokedToast": "{name} のキーを失効させました",
  "settings.clientKeysBox.title": "アプリごとの API キー",
  "settings.clientKeysBox.sub":
    "クライアントごとに 1 つのキーを使うため、あるアプリが別のアプリの追加したものを削除することはありません。フルアクセスがない限り、各キーは自分のジョブだけを表示・変更できます。",
  "settings.clientKeysBox.newKey": "新しいキー",
  "settings.clientKeysBox.what": "API キー",
  "settings.clientKeysBox.empty":
    "アプリごとのキーはまだありません。「新しいキー」で最初のキーを作成します。",
  "settings.clientKeysBox.col.app": "アプリ",
  "settings.clientKeysBox.col.key": "キー",
  "settings.clientKeysBox.col.can": "権限",
  "settings.clientKeysBox.col.lastUsed": "最終使用",
  "settings.clientKeysBox.col.on": "有効",
  "settings.clientKeysBox.col.actions": "操作",
  "settings.clientKeysBox.neverUsed": "未使用",
  "settings.clientKeysBox.enable": "{name} を有効にする",
  "settings.clientKeysBox.rotate": "{name} をローテーション",
  "settings.clientKeysBox.revoke": "{name} を失効",
  "settings.clientKeysBox.rotateTitle":
    "{name} のキーをローテーションしますか?",
  "settings.clientKeysBox.rotateButton": "キーをローテーション",
  "settings.clientKeysBox.rotateBody":
    "現在のキーはすぐに使えなくなります。{name} に新しいキーを設定する必要があります。",
  "settings.clientKeysBox.revokeTitle": "{name} のキーを失効させますか?",
  "settings.clientKeysBox.revokeButton": "キーを失効",
  "settings.clientKeysBox.revokeBody":
    "キーはすぐに使えなくなり、元に戻せません。{name} が再びアクセスする必要がある場合は、新しいキーを作成してください。",
  "settings.apiTokensBox.copied": "{what}をコピーしました",
  "settings.apiTokensBox.couldNotCopy": "コピーできませんでした",
  "settings.apiTokensBox.copyByHand":
    "{what}を選択して手動でコピーしてください。",
  "settings.apiTokensBox.whatToken": "トークン",
  "settings.apiTokensBox.whatTokenLower": "トークン",
  "settings.apiTokensBox.tokenTitle": "トークン {name}",
  "settings.apiTokensBox.shownOnce":
    "今すぐコピーしてください。表示されるのは一度だけです。Gonzo はハッシュのみを保持するため、再表示できません。",
  "settings.apiTokensBox.copyToken": "トークンをコピー",
  "settings.apiTokensBox.apiToken": "API トークン",
  "settings.apiTokensBox.bearerHint":
    "Authorization: Bearer として送信してください。アドレスには含めないでください。",
  "settings.apiTokensBox.tryIt": "試してみる",
  "settings.apiTokensBox.nameRequired":
    "このトークンを使うものの名前を入力してください",
  "settings.apiTokensBox.new.title": "新しいトークン",
  "settings.apiTokensBox.new.description":
    "トークンはあなたとして動作し、ロールで許可された以上のことはできません。",
  "settings.apiTokensBox.create": "トークンを作成",
  "settings.apiTokensBox.name": "名前",
  "settings.apiTokensBox.name.placeholder": "スクリプトまたはツール",
  "settings.apiTokensBox.can": "権限",
  "settings.apiTokensBox.viewerHint":
    "閲覧者は読み取り用トークンのみ作成できます。",
  "settings.apiTokensBox.expires": "有効期限",
  "settings.apiTokensBox.revokedToast": "トークン {name} を失効させました",
  "settings.apiTokensBox.title": "個人用 API トークン",
  "settings.apiTokensBox.sub":
    "あなたとしてネイティブ API を呼び出すスクリプトやツール用です。各トークンにはスコープがあり、個別に失効させられます。",
  "settings.apiTokensBox.everyone": "全員のトークン",
  "settings.apiTokensBox.newToken": "新しいトークン",
  "settings.apiTokensBox.what": "API トークン",
  "settings.apiTokensBox.emptyEveryone":
    "まだ誰もトークンを作成していません。「新しいトークン」で最初のトークンを作成します。",
  "settings.apiTokensBox.emptyMine":
    "トークンはまだありません。「新しいトークン」で最初のトークンを作成します。",
  "settings.apiTokensBox.col.name": "名前",
  "settings.apiTokensBox.col.user": "ユーザー",
  "settings.apiTokensBox.col.token": "トークン",
  "settings.apiTokensBox.col.can": "権限",
  "settings.apiTokensBox.col.lastUsed": "最終使用",
  "settings.apiTokensBox.col.expires": "有効期限",
  "settings.apiTokensBox.col.actions": "操作",
  "settings.apiTokensBox.limitedTo": "{scope} に限定",
  "settings.apiTokensBox.neverUsed": "未使用",
  "settings.apiTokensBox.expired": "期限切れ",
  "settings.apiTokensBox.revoke": "{name} を失効",
  "settings.apiTokensBox.revokeTitle": "{name} を失効させますか?",
  "settings.apiTokensBox.revokeButton": "トークンを失効",
  "settings.apiTokensBox.revokeBody":
    "トークンはすぐに使えなくなり、開いているイベントストリームも終了します。元に戻せません。まだアクセスが必要なものがある場合は、新しいトークンを作成してください。",
  "settings.destinations.kind.folder": "フォルダまたはマウント",
  "settings.destinations.kind.folder.hint":
    "Gonzo が書き込めるフォルダです。ローカルディスク、またはコンテナにマウントした NFS や SMB 共有を指定できます",
  "settings.destinations.kind.sftp": "SFTP",
  "settings.destinations.kind.sftp.hint": "SSH ファイル転送 (ホストキーを固定)",
  "settings.destinations.kind.ftp": "FTP / FTPS",
  "settings.destinations.kind.ftp.hint": "通常の FTP、または TLS 上の FTP",
  "settings.destinations.kind.smb": "SMB",
  "settings.destinations.kind.smb.hint":
    "Windows または Samba の共有 (SMB 2 と 3)",
  "settings.destinations.kind.s3": "S3 ストレージ",
  "settings.destinations.kind.s3.hint":
    "AWS、MinIO、Backblaze B2、Wasabi、Cloudflare R2 などの S3 互換ストア",
  "settings.destinations.kind.webdav": "WebDAV",
  "settings.destinations.kind.webdav.hint":
    "http または https 上の WebDAV コレクション",
  "settings.destinations.err.name": "保存先の名前を入力してください。",
  "settings.destinations.err.number":
    "整数を入力してください。制限しない場合は空にします。",
  "settings.destinations.err.path": "/ で始まる絶対パスを入力してください。",
  "settings.destinations.err.bucket": "バケット名を入力してください。",
  "settings.destinations.err.accessKey": "アクセスキーを入力してください。",
  "settings.destinations.err.secretKey": "シークレットキーを入力してください。",
  "settings.destinations.err.url":
    "アドレスを入力してください (例: https://dav.example.com/backups)。",
  "settings.destinations.err.host":
    "サーバーのホスト名またはアドレスを入力してください。",
  "settings.destinations.err.port":
    "ポートは 1 から 65535 の間で指定してください。",
  "settings.destinations.err.share": "共有名を入力してください。",
  "settings.destinations.err.username": "ユーザー名を入力してください。",
  "settings.destinations.err.password":
    "パスワードを入力するか、秘密鍵を使用してください。",
  "settings.destinations.err.privateKey": "秘密鍵を貼り付けてください。",
  "settings.destinations.keepsBoth":
    "最新 {count} 件、または {days} 日以内のものを保持",
  "settings.destinations.keepsCount": "最新 {count} 件を保持",
  "settings.destinations.keepsDays": "{days} 日以内のものを保持",
  "settings.destinations.keepsAll": "すべて保持",
  "settings.destinations.notUploaded": "未アップロード",
  "settings.destinations.uploaded": "アップロード済み",
  "settings.destinations.failed": "失敗",
  "settings.destinationsCard.fetched": "バックアップをダウンロードしました",
  "settings.destinationsCard.fetchedBody":
    "{name} がバックアップ一覧に追加されました。確認して復元してください。",
  "settings.destinationsCard.couldNotDownload": "ダウンロードできませんでした",
  "settings.destinationsCard.remote.title": "{name} のバックアップ",
  "settings.destinationsCard.remote.description":
    "バックアップ一覧にダウンロードしてから、通常どおり復元します。",
  "settings.destinationsCard.couldNotList":
    "そこにあるバックアップを一覧表示できませんでした",
  "settings.destinationsCard.connecting": "{name} に接続しています…",
  "settings.destinationsCard.noneStored":
    "この保存先には Gonzo のバックアップがまだ保存されていません。",
  "settings.destinationsCard.remote.newestFirst":
    "{name} のバックアップ (新しい順)",
  "settings.destinationsCard.col.file": "ファイル",
  "settings.destinationsCard.col.made": "作成日時",
  "settings.destinationsCard.col.size": "サイズ",
  "settings.destinationsCard.col.kind": "種類",
  "settings.destinationsCard.col.actions": "操作",
  "settings.destinationsCard.restore": "復元",
  "settings.destinationsCard.download": "ダウンロード",
  "settings.destinationsCard.restoreFile": "{name} を復元",
  "settings.destinationsCard.downloadFile": "{name} をダウンロード",
  "settings.destinationsCard.uploadStarted": "アップロードを開始しました",
  "settings.destinationsCard.uploadStartedBody":
    "最新のバックアップを {name} にコピーしています。",
  "settings.destinationsCard.couldNotUpload": "アップロードできませんでした",
  "settings.destinationsCard.removed": "保存先を削除しました",
  "settings.destinationsCard.couldNotRemove": "削除できませんでした",
  "settings.destinationsCard.title": "リモート保存先",
  "settings.destinationsCard.sub":
    "バックアップは作成後にここへコピーされるため、ディスクを失ってもバックアップは失われません。",
  "settings.destinationsCard.add": "保存先を追加",
  "settings.destinationsCard.what": "保存先",
  "settings.destinationsCard.empty":
    "リモート保存先がありません。SFTP、FTP、SMB、S3、WebDAV、またはマウント済みフォルダの保存先を追加すると、このサーバーの外にコピーを保管できます。",
  "settings.destinationsCard.col.destination": "保存先",
  "settings.destinationsCard.col.type": "種類",
  "settings.destinationsCard.col.lastUpload": "最終アップロード",
  "settings.destinationsCard.off": "オフ",
  "settings.destinationsCard.uploadNewest":
    "最新のバックアップを {name} にアップロード",
  "settings.destinationsCard.backupsOn": "{name} のバックアップ",
  "settings.destinationsCard.edit": "{name} を編集",
  "settings.destinationsCard.remove": "{name} を削除",
  "settings.destinationsCard.removeTitle": "{name} を削除しますか?",
  "settings.destinationsCard.removeButton": "保存先を削除",
  "settings.destinationsCard.removeBody":
    "Gonzo はそこへのバックアップのコピーを停止します。保存先に既にあるバックアップは削除されません。",
  "settings.destinationEditor.step.connect": "接続してログイン",
  "settings.destinationEditor.step.write": "テストファイルを書き込み",
  "settings.destinationEditor.step.read": "読み戻し",
  "settings.destinationEditor.step.delete": "削除",
  "settings.destinationEditor.hostKeyFirst":
    "先に接続をテストしてください。表示されたホストキーが固定されます。",
  "settings.destinationEditor.added": "保存先を追加しました",
  "settings.destinationEditor.savedToast": "保存先を保存しました",
  "settings.destinationEditor.addTitle": "保存先を追加",
  "settings.destinationEditor.editTitle": "保存先を編集 · {name}",
  "settings.destinationEditor.couldNotSave": "保存先を保存できませんでした",
  "settings.destinationEditor.name": "名前",
  "settings.destinationEditor.name.placeholder": "NAS、オフサイトのバケット",
  "settings.destinationEditor.type": "種類",
  "settings.destinationEditor.folder": "フォルダ",
  "settings.destinationEditor.folder.hint":
    "NFS の場合は、エクスポートをコンテナにマウント (Docker ボリュームまたは Kubernetes ボリューム) し、ここでそのマウントを選択してください",
  "settings.destinationEditor.host": "ホスト",
  "settings.destinationEditor.port": "ポート",
  "settings.destinationEditor.share": "共有",
  "settings.destinationEditor.domain": "ドメイン",
  "settings.destinationEditor.optional": "任意",
  "settings.destinationEditor.userName": "ユーザー名",
  "settings.destinationEditor.userName.ftpHint":
    "空にすると匿名ログインになります",
  "settings.destinationEditor.dirInShare": "共有内のディレクトリ",
  "settings.destinationEditor.dir": "ディレクトリ",
  "settings.destinationEditor.dir.hint": "存在しない場合は作成されます",
  "settings.destinationEditor.signInWith": "ログイン方法",
  "settings.destinationEditor.auth.password": "パスワード",
  "settings.destinationEditor.auth.key": "秘密鍵",
  "settings.destinationEditor.password": "パスワード",
  "settings.destinationEditor.password.stored":
    "保存済みです。置き換えるには新しいパスワードを入力してください",
  "settings.destinationEditor.keyPassphrase": "鍵のパスフレーズ",
  "settings.destinationEditor.keyPassphrase.hint":
    "鍵が暗号化されている場合のみ",
  "settings.destinationEditor.privateKey": "秘密鍵",
  "settings.destinationEditor.privateKey.stored":
    "保存済みです。置き換えるには新しい鍵を貼り付けてください",
  "settings.destinationEditor.privateKey.hint":
    "シークレットとして保存され、二度と表示されません",
  "settings.destinationEditor.pinned": "固定されたホストキー",
  "settings.destinationEditor.forget": "固定を解除",
  "settings.destinationEditor.notPinned":
    "まだ固定されていません。接続をテストしてください。サーバーが示したキーが固定され、以後は異なるキーは拒否されます。",
  "settings.destinationEditor.security": "セキュリティ",
  "settings.destinationEditor.tls.none": "なし (通常の FTP)",
  "settings.destinationEditor.tls.explicit": "明示的 TLS (AUTH TLS)",
  "settings.destinationEditor.tls.implicit": "暗黙的 TLS (FTPS、ポート 990)",
  "settings.destinationEditor.tls.plainHint":
    "通常の FTP はパスワードを暗号化せずに送信します",
  "settings.destinationEditor.tls.checkedHint":
    "証明書はシステムのルート証明書で検証されます",
  "settings.destinationEditor.endpoint": "エンドポイント",
  "settings.destinationEditor.endpoint.hint":
    "AWS の場合は空にします。MinIO、Backblaze B2、Wasabi、Cloudflare R2 にはそれぞれ専用のものがあります",
  "settings.destinationEditor.region": "リージョン",
  "settings.destinationEditor.region.hint": "Cloudflare R2 の場合は auto",
  "settings.destinationEditor.bucket": "バケット",
  "settings.destinationEditor.prefix": "プレフィックス",
  "settings.destinationEditor.prefix.hint":
    "バックアップはこのキープレフィックスの下に保存されます",
  "settings.destinationEditor.accessKey": "アクセスキー",
  "settings.destinationEditor.secretKey": "シークレットキー",
  "settings.destinationEditor.pathStyle": "パススタイルのアドレス指定",
  "settings.destinationEditor.address": "アドレス",
  "settings.destinationEditor.address.hint":
    "バックアップを保管するコレクションです。存在しない場合は作成されます",
  "settings.destinationEditor.certPin": "証明書ピン",
  "settings.destinationEditor.certPin.placeholder": "サーバー証明書の SHA-256",
  "settings.destinationEditor.certPin.hint":
    "任意。自己署名証明書のサーバー向けに、この証明書だけを信頼します",
  "settings.destinationEditor.skipVerify": "証明書を検証しない",
  "settings.destinationEditor.skipVerify.hint":
    "ネットワーク上の誰でも通信内容を読み取れるようになります",
  "settings.destinationEditor.keepNewest": "最新のものを保持",
  "settings.destinationEditor.noLimit": "制限なし",
  "settings.destinationEditor.keepNewest.hint": "バックアップ",
  "settings.destinationEditor.keepFor": "保持期間",
  "settings.destinationEditor.keepFor.hint":
    "日数です。両方を設定した場合、どちらかの条件で保持されるバックアップは残ります",
  "settings.destinationEditor.retention.proxy":
    "保持ポリシーはそこにある Gonzo 自身のバックアップファイルだけを削除し、最新のものやアップグレード前のバックアップは削除しません。この保存先は送信プロキシを経由します。",
  "settings.destinationEditor.retention.folder":
    "保持ポリシーはそこにある Gonzo 自身のバックアップファイルだけを削除し、最新のものやアップグレード前のバックアップは削除しません。フォルダには直接書き込まれます。",
  "settings.destinationEditor.retention.direct":
    "保持ポリシーはそこにある Gonzo 自身のバックアップファイルだけを削除し、最新のものやアップグレード前のバックアップは削除しません。この保存先には直接接続し、送信プロキシは適用されません。",
  "settings.destinationEditor.enabled": "有効",
  "settings.destinationEditor.beforeUpgrade":
    "アップグレード前に作成されたバックアップもアップロード",
  "settings.destinationEditor.testing": "テスト中…",
  "settings.destinationEditor.testConnection": "接続をテスト",
  "settings.destinationEditor.testResult": "接続テストの結果",
  "settings.destinationEditor.works":
    "保存先は正常に動作しています。テストファイルの書き込み、読み戻し、削除ができました。",
  "settings.destinationEditor.hostKeyPinned":
    "ホストキー {key} が固定されています。",
  "settings.destinationEditor.hostKeyShown": "ホストキー {key}。",
  "settings.destinationEditor.hostKeyChanged":
    "サーバーのホストキーが変更されました",
  "settings.destinationEditor.hostKeyChanged.body":
    "固定されているキーとは異なるキーが提示されました。サーバーを再インストールした場合は新しいキーを固定してください。そうでない場合は、接続が傍受されている可能性があります。",
  "settings.destinationEditor.pinNewKey": "新しいキーを固定",
  "settings.destinationEditor.certNotTrusted": "証明書が信頼されていません",
  "settings.destinationEditor.certNotTrusted.body":
    "サーバーの証明書の SHA-256 は {fingerprint} です。想定どおりの証明書であれば、固定して信頼してください。",
  "settings.destinationEditor.pinCert": "この証明書を固定",
  "settings.downloadsPane.couldNotLoad": "読み込めませんでした",
  "settings.downloadsPane.couldNotLoadLimit": "制限を読み込めませんでした",
  "settings.downloadsPane.limitError":
    "0 以上の数値を入力してください。0 は制限なしです。",
  "settings.downloadsPane.limitRemoved": "帯域幅の制限を解除しました",
  "settings.downloadsPane.limitSaved": "帯域幅の制限を保存しました",
  "settings.downloadsPane.bandwidth.title": "帯域幅の制限",
  "settings.downloadsPane.bandwidth.description":
    "すべてのダウンロードを合わせて使用できる上限です。スケジュールルールや一時停止ボタンで一時的に変更されますが、次の時刻になるとスケジュールが再び優先されます。",
  "settings.downloadsPane.bandwidth.save": "帯域幅の制限を保存",
  "settings.speedLimits.title": "プロトコルごとの制限",
  "settings.speedLimits.description":
    "各プロトコルには、上のグローバル制限の範囲内で個別の制限を設定できます。グローバル制限はすべてのプロトコルの合計に適用され、それを超える制限はその値に引き下げられ、制限のないプロトコルもその制限を受けます。BitTorrent のアップロードはダウンロードではないため、グローバル制限の対象外です。0 は制限なしです。",
  "settings.speedLimits.alt": "{name}、代替",
  "settings.speedLimits.altGlobal": "グローバル制限、代替",
  "settings.speedLimits.altOn": "代替速度",
  "settings.speedLimits.altOn.hint":
    "オンの間は、設定されている (0 より大きい) 代替値が通常の値の代わりに使われます。スケジュールのルールで、特定の時間帯にオンにできます。",
  "settings.speedLimits.hint": "上のすべての値に適用されます。",
  "settings.speedLimits.save": "プロトコルごとの制限を保存",
  "settings.speedLimits.saved": "プロトコルごとの制限を保存しました",
  "settings.speedLimits.couldNotLoad":
    "プロトコルごとの制限を読み込めませんでした",
  "settings.downloadsPane.limit": "制限",
  "settings.downloadsPane.limit.hint": "0 は制限なしです。",
  "settings.downloadsPane.unit": "単位",
  "settings.downloadsPane.cancelSaved": "キャンセル時の動作を保存しました",
  "settings.downloadsPane.cancel.title": "ダウンロードをキャンセルしたとき",
  "settings.downloadsPane.cancel.save": "キャンセル時の動作を保存",
  "settings.downloadsPane.files": "ダウンロード済みのファイル",
  "settings.downloadsPane.files.hint":
    "キャンセルのリクエストで指定がない場合に適用されます。完了したダウンロードには影響しません。",
  "settings.downloadsPane.files.retain": "ダウンロード済みのファイルを保持",
  "settings.downloadsPane.files.delete": "ダウンロード済みのファイルを削除",
  "settings.downloadsPane.delayError":
    "0 から 1440 の整数 (分) を入力してください。",
  "settings.downloadsPane.delayOff": "新しい投稿を保留しなくなりました",
  "settings.downloadsPane.delaySaved": "伝播遅延を保存しました",
  "settings.downloadsPane.delay.title": "ごく新しい投稿を保留",
  "settings.downloadsPane.delay.description":
    "最新の記事の投稿からこの時間が経っていないジョブは、すべてのサーバーに行き渡るまでキューで待機します。開始時刻はキューに表示されます。強制優先度と強制開始は待機をスキップします。",
  "settings.downloadsPane.delay.save": "伝播遅延を保存",
  "settings.downloadsPane.delay": "伝播遅延 (分)",
  "settings.downloadsPane.delay.hint": "0 は保留なしです",
  "settings.downloadsPane.jobsError": "1 から 8 の整数を入力してください。",
  "settings.downloadsPane.jobsSaved":
    "同時ダウンロードのジョブ数を保存しました",
  "settings.downloadsPane.jobs.title": "同時にダウンロードするジョブ数",
  "settings.downloadsPane.jobs.description":
    "キューの順に、同時にダウンロードするジョブの数です。接続を使っているジョブだけが数えられます。数秒間データを取得していないジョブは停滞とみなされ、再び取得を始めるまで数に含まれないため、常にこの数までの有効なジョブが動きます。この数にかかわらず、実行中のジョブがそのサーバーから取得するものがなくなってサーバーの接続が数秒間遊んでいる場合は、次のジョブも自動的に開始されるので、遅いジョブや停滞したジョブがキューを止めることはありません。サーバーの接続数の上限はすべてのジョブ全体に適用され、キューで先頭にあるジョブが先に接続を得ます。",
  "settings.downloadsPane.jobs.save": "同時ジョブ数を保存",
  "settings.downloadsPane.jobs": "同時にダウンロードするジョブ数",
  "settings.downloadsPane.jobs.hint": "1 から 8。既定は 1 です",
  "settings.downloadsPane.hopelessSaved": "保存しました",
  "settings.downloadsPane.hopeless.title": "完了できないジョブ",
  "settings.downloadsPane.hopeless.description":
    "すべてのサーバーで欠落している記事が、ジョブのリカバリデータで修復できる量を超えた場合、残りをダウンロードせずにジョブを停止してすぐに失敗させます。それまでにダウンロードしたファイルは再試行用に保持されます。",
  "settings.downloadsPane.hopeless": "完了できないジョブを失敗にする",
  "settings.downloadsPane.hopeless.hint":
    "SABnzbd の fail_hopeless_jobs と同様に、既定でオンです。欠落した記事が 5 個までならジョブは停止しません。",
  "settings.downloadsPane.wholeError": "0 以上の整数を入力してください。",
  "settings.downloadsPane.retentionSaved": "履歴の保持期間を保存しました",
  "settings.downloadsPane.retention.title": "履歴の保持期間",
  "settings.downloadsPane.retention.description":
    "古いエントリは履歴から自動的に削除されます。完了フォルダにあるダウンロード済みのファイルは削除されません。0 はすべて保持します。",
  "settings.downloadsPane.retention.save": "履歴の保持期間を保存",
  "settings.downloadsPane.keepDays": "エントリの保持日数",
  "settings.downloadsPane.keepDays.hint": "これより古いエントリは削除されます",
  "settings.downloadsPane.keepCount": "保持する最大数 (エントリ)",
  "settings.downloadsPane.keepCount.hint": "古いエントリから削除されます",
  "settings.downloadsPane.web.title": "Web ファイルのダウンロード",
  "settings.downloadsPane.web.description":
    "Web ファイルとして追加したリンクは HTTP または HTTPS でダウンロードされ、サーバーが許可していれば複数の部分を同時に取得します。上の帯域幅制限もこれらに適用されます。",
  "settings.downloadsPane.web.save": "Web ファイルの設定を保存",
  "settings.downloadsPane.web.saved": "Web ファイルの設定を保存しました",
  "settings.downloadsPane.web.conns": "ホストごとの接続数",
  "settings.downloadsPane.web.conns.hint":
    "1 つのホストに同時に開く接続数です（すべてのジョブの合計）。",
  "settings.downloadsPane.web.connsError":
    "1 から 16 までの整数を入力してください。",
  "settings.downloadsPane.sites.title": "Web ファイルサイトのログイン情報",
  "settings.downloadsPane.sites.description":
    "サイトから Web ファイルをダウンロードするときにそのサイトへ送るヘッダーと Cookie です（例: Authorization ヘッダー）。そのサイトにだけ送られます。ここではマスクして表示されます。マスクは暗号化ではありません。",
  "settings.downloadsPane.sites.none": "ログイン情報のあるサイトはありません。",
  "settings.downloadsPane.sites.summary":
    "ヘッダー: {headers} · Cookie: {cookie, select, yes {設定済み} other {なし}}",
  "settings.downloadsPane.sites.remove": "削除",
  "settings.downloadsPane.sites.removeAria": "{host} のログイン情報を削除",
  "settings.downloadsPane.sites.removed": "ログイン情報を削除しました",
  "settings.downloadsPane.sites.saved": "ログイン情報を保存しました",
  "settings.downloadsPane.sites.host": "サイト",
  "settings.downloadsPane.sites.host.hint":
    "files.example.org のようなホスト名です。既定でないポートはポートも付けてください。同じサイトをもう一度保存すると、ログイン情報が置き換わります。",
  "settings.downloadsPane.sites.hostError":
    "サイトのホスト名を入力してください。",
  "settings.downloadsPane.sites.headers": "ヘッダー",
  "settings.downloadsPane.sites.headers.hint": "1 行に 1 つ、名前: 値 の形式",
  "settings.downloadsPane.sites.headerError":
    "各ヘッダーを 名前: 値 の形式で書いてください。",
  "settings.downloadsPane.sites.cookie": "Cookie",
  "settings.downloadsPane.sites.cookie.hint": "例: session=abc123",
  "settings.downloadsPane.sites.save": "ログイン情報を保存",
  "settings.debridRules.title": "ルーティングルール",
  "settings.debridRules.description":
    "ルールは順にダウンロードの行き先を決めます。最初に一致したルールが優先され、どのルールにも一致しないダウンロードはカテゴリの設定に従います。",
  "settings.debridRules.none":
    "ルールはまだありません。すべてのダウンロードはカテゴリの設定に従います。",
  "settings.debridRules.matchesAll": "すべてのダウンロードに一致",
  "settings.debridRules.off": "オフ",
  "settings.debridRules.up": "上へ",
  "settings.debridRules.down": "下へ",
  "settings.debridRules.edit": "編集",
  "settings.debridRules.remove": "削除",
  "settings.debridRules.upAria": "ルール {name} を上へ移動",
  "settings.debridRules.downAria": "ルール {name} を下へ移動",
  "settings.debridRules.editAria": "ルール {name} を編集",
  "settings.debridRules.removeAria": "ルール {name} を削除",
  "settings.debridRules.add": "ルールを追加",
  "settings.debridRules.formAria": "ルーティングルール",
  "settings.debridRules.name": "名前",
  "settings.debridRules.nameError": "ルールに名前を付けてください。",
  "settings.debridRules.numberError": "サイズと待ち時間は 0 以上の数値です。",
  "settings.debridRules.enabled": "ルールは有効です",
  "settings.debridRules.categories": "カテゴリ",
  "settings.debridRules.list.hint": "カンマ区切り。空欄はすべてに一致します。",
  "settings.debridRules.minSize": "最小サイズ (GiB)",
  "settings.debridRules.maxSize": "最大サイズ (GiB)",
  "settings.debridRules.size.hint":
    "空欄または 0 は制限なしです。サイズが不明なダウンロードはサイズ制限に一致しません。",
  "settings.debridRules.indexers": "インデクサーまたはフィード",
  "settings.debridRules.trackers": "トラッカー",
  "settings.debridRules.trackers.hint":
    "ホスト名をカンマで区切ります。サブドメインにも一致します。",
  "settings.debridRules.kinds": "ダウンロードの種類",
  "settings.debridRules.kind.torrent_file": ".torrent ファイル",
  "settings.debridRules.kind.magnet": "マグネットリンク",
  "settings.debridRules.kind.hoster_link": "ファイルホスターへのリンク",
  "settings.debridRules.send": "送り先",
  "settings.debridRules.send.follow": "カテゴリのアカウント",
  "settings.debridRules.send.accounts": "これらの debrid アカウント",
  "settings.debridRules.send.direct": "debrid アカウントなし（直接）",
  "settings.debridRules.account": "アカウント {n}",
  "settings.debridRules.noAccount": "なし",
  "settings.debridRules.onlyCached": "キャッシュにある場合のみ",
  "settings.debridRules.onlyCached.hint":
    "サービスがキャッシュしているものにだけアカウントを使います。それ以外は下の手順、または BitTorrent クライアントに従います。",
  "settings.debridRules.routes": "手順",
  "settings.debridRules.routes.follow": "カテゴリの手順",
  "settings.debridRules.wait": "キャッシュにないアイテムの最長待ち時間（分）",
  "settings.debridRules.wait.hint":
    "この時間が過ぎるとジョブは次の手順に進み、残りがなければ失敗します。0 なら下の既定値に従います。",
  "settings.debridRules.saveRule": "ルールを保存",
  "settings.debridRules.cancel": "キャンセル",
  "settings.debridRules.saved": "ルーティングルールを保存しました",
  "settings.debridRules.defaultWait": "既定の最長待ち時間（分）",
  "settings.debridRules.defaultWait.hint":
    "サービス自身が取得する必要があるアイテム用です。0 ならサービスが終わるまで待ちます。",
  "settings.debridRules.saveWait": "既定の待ち時間を保存",
  "settings.debridRules.testTitle": "サンプルのダウンロードをテスト",
  "settings.debridRules.sample.category": "サンプルのカテゴリ",
  "settings.debridRules.sample.size": "サンプルのサイズ (GiB)",
  "settings.debridRules.sample.indexer": "サンプルのインデクサー",
  "settings.debridRules.sample.tracker": "サンプルのトラッカー",
  "settings.debridRules.test": "ルールをテスト",
  "settings.debridRules.testBad": "ルールをテストできませんでした",
  "settings.debridRules.result.rule": "ルール {position}: {name}",
  "settings.debridRules.result.category":
    "一致するルールがありません。カテゴリの設定が適用されます。",
  "settings.debridRules.result.none":
    "一致するルールがなく、適用される debrid アカウントもありません。",
  "settings.debridRules.result.accounts": "アカウント: {list}",
  "settings.debridRules.result.wait": "最長 {minutes} 分待機",
  "settings.debridRules.cache.any": "指定なし",
  "settings.debridRules.cache.cached": "キャッシュあり",
  "settings.debridRules.cache.not_cached": "キャッシュなし",
  "settings.debridRules.cache.unknown": "判定不可",
  "settings.debridRules.route.debrid": "debrid サービスに送信",
  "settings.debridRules.route.torrent": "BitTorrent クライアント",
  "settings.debridRules.route.refuse": "拒否",
  "settings.debrid.title": "debrid アカウント",
  "settings.debrid.description":
    "debrid サービスはトレント、マグネットリンク、ホスターのリンクを向こう側で取得し、ダウンロード用の HTTPS リンクを Gonzo に渡します。受信ポートは不要で、ピアにあなたのアドレスは見えません。ダウンロードするものはご自身の責任であり、各サービスの規約に従います。",
  "settings.debrid.none": "debrid アカウントはまだありません。",
  "settings.debrid.name": "名前",
  "settings.debrid.service": "サービス",
  "settings.debrid.token": "API トークン",
  "settings.debrid.token.hint":
    "サービスのアカウントページからコピーしてください。シークレットとして保存され、マスク表示され、ログや診断には含まれず、バックアップでは封印されたエントリーにのみ含まれます。",
  "settings.debrid.nameError": "アカウント名を入力してください。",
  "settings.debrid.tokenError": "API トークンを入力してください。",
  "settings.debrid.save": "アカウントを追加",
  "settings.debrid.saved": "debrid アカウントを追加しました",
  "settings.debrid.removed": "debrid アカウントを削除しました",
  "settings.debrid.remove": "削除",
  "settings.debrid.removeAria": "debrid アカウント {name} を削除",
  "settings.debrid.test": "テスト",
  "settings.debrid.testAria": "debrid アカウント {name} をテスト",
  "settings.debrid.testToken": "トークンをテスト",
  "settings.debrid.testOk": "{service} がトークンを受け付けました",
  "settings.debrid.testBody": "アカウント {user}。{plan}",
  "settings.debrid.testPremium": "プレミアムは {date} まで。",
  "settings.debrid.testPremiumOpen": "プレミアム。",
  "settings.debrid.testFree": "有効なプレミアム契約はありません。",
  "settings.debrid.testBad": "トークンが受け付けられませんでした",
  "settings.clientKeysBox.owner": "所有者",
  "settings.clientKeysBox.owner.none": "なし (グローバルキー)",
  "settings.clientKeysBox.owner.hint":
    "このキーで追加されたジョブは所有者のものになり、キーは所有者のジョブだけを表示します。",
  "settings.clientKeysBox.owner.noneHint":
    "グローバルキーはすべてのジョブを表示でき、システムのジョブを追加します。",
  "settings.clientKeysBox.ownedBy": "所有者: {name}",
  "settings.torrentNet.title": "トレントのネットワーク",
  "settings.torrentNet.description":
    "トレントの通信がどこから出るか。ピアとトラッカーは通信元のアドレスを見ます。VPN インターフェースまたは SOCKS5 プロキシに結び付けると、自分のアドレスをスウォームに出さずに済みます。その経路が落ちると、トレントはただちに停止します（キルスイッチ）。",
  "settings.torrentNet.mode": "経路",
  "settings.torrentNet.mode.direct": "既定のルート（アドレスが見える）",
  "settings.torrentNet.mode.interface": "ネットワークインターフェース（VPN）",
  "settings.torrentNet.mode.socks5": "SOCKS5 プロキシ",
  "settings.torrentNet.directWarning":
    "トレントの通信はこのマシンの既定のルートを使い、すべてのピアとトラッカーにそのアドレスが見えます。インターフェースかプロキシを選ぶか、VPN コンテナの内側で Gonzo を動かしてください。",
  "settings.torrentNet.interface": "インターフェース",
  "settings.torrentNet.interface.choose": "インターフェースを選択",
  "settings.torrentNet.interface.up": "稼働中",
  "settings.torrentNet.interface.down": "停止中",
  "settings.torrentNet.interface.saved": "{name}（ここには見つかりません）",
  "settings.torrentNet.interface.hint":
    "ソケット、ピア接続、DHT、トラッカーはこのインターフェースのアドレスに結び付けられます。停止したりアドレスを失ったりすると、トレントは止まります。",
  "settings.torrentNet.proxy": "SOCKS5 アドレス",
  "settings.torrentNet.proxy.hint":
    "ピアと HTTP トラッカーはプロキシ経由になります。このモードでは DHT、uTP、UDP トラッカーは無効で、着信接続を待ち受けるものもありません。パスワードは秘密情報として保存され、マスクして表示されます。",
  "settings.torrentNet.status.direct":
    "トレントの通信は既定のルートを使っています（アドレスが見える）。",
  "settings.torrentNet.status.up": "{route} に結び付けています。",
  "settings.torrentNet.status.down":
    "キルスイッチ作動中：トレントは一時停止しています。{reason}。経路が戻ると自動的に再開します。",
  "settings.torrentNet.port": "待ち受けポート",
  "settings.torrentNet.port.hint":
    "TCP と UDP、1024 から 65535。ルーターや VPN で自分で転送するか、下の自動マッピングをオンにしてください。",
  "settings.torrentNet.port.provisioned":
    "コンテナの GONZO_TORRENT_PORT で設定されています。このポートをマッピングの両側で TCP と UDP の両方で公開してください (例: 51413:51413 と 51413:51413/udp)。変更もそこで行います。",
  "settings.torrentNet.portMapping": "UPnP と NAT-PMP でポートをマッピング",
  "settings.torrentNet.portMapping.hint":
    "既定ではオフ。既定のルートでのみ有効で、インターフェースやプロキシでは効果がありません。",
  "settings.torrentNet.checkPort": "ポートを確認",
  "settings.torrentNet.check.listening":
    "ポート {port} はこのマシンで開いています。トレントクライアントが待ち受けています。",
  "settings.torrentNet.check.free":
    "ポート {port} は空いていて使えます。クライアントは最初のトレントと共に起動します。",
  "settings.torrentNet.check.in_use":
    "ポート {port} は別のプログラムが使用しています。",
  "settings.torrentNet.check.no_listener":
    "SOCKS5 モードでは何も待ち受けないため、確認するポートはありません。",
  "settings.torrentNet.check.path_down":
    "ネットワーク経路が停止しているため、何も結び付けられていません。",
  "settings.torrentNet.check.cannot_bind":
    "ポート {port} はここでは結び付けできません。",
  "settings.torrentNet.check.external":
    "このチェックは外部サービスを呼び出さないため、ポートがインターネットから開いているかどうかは分かりません。それにはインターネットからのテストを使ってください。",
  "settings.torrentNet.check.inbound":
    "着信ピア接続を {count} 件確認しました。",
  "settings.torrentNet.external": "インターネットからテスト",
  "settings.torrentNet.external.hint":
    "外部サービスにあなたのポートへ接続してもらいます。ボタンを押すまで何も送信されません。",
  "settings.torrentNet.external.socks5":
    "SOCKS5 モードでは使用できません。待ち受けるものがありません。",
  "settings.torrentNet.external.service": "ポートテストのサービス",
  "settings.torrentNet.external.service.hint":
    "あなたのポートへ接続する外部サービスのアドレスです。{placeholder} がポート番号の位置を表します。空欄の場合は既定値を使います。",
  "settings.torrentNet.external.confirm.title":
    "インターネットからポートをテストしますか?",
  "settings.torrentNet.external.confirm.body":
    "ポートをテストするため、Gonzo は外部サービスの {host} に、あなたの公開アドレスのポート {port} へ接続するよう依頼します。{host} はあなたの公開アドレスとそのポートを知ることになります。リクエストはトレントの通信と同じ経路で送信されます。確認するまで何も送信されず、サービスを変更した場合は再度確認します。",
  "settings.torrentNet.external.confirm.ok": "{host} でテスト",
  "settings.torrentNet.external.open":
    "ポート {port} はインターネットから開いています。テストしたアドレス: {address}。",
  "settings.torrentNet.external.closed":
    "ポート {port} はインターネットから閉じています。テストしたアドレス: {address}。ルーターまたは VPN のポート転送を確認してください。",
  "settings.torrentNet.external.notTested": "テストできませんでした: {reason}",
  "settings.torrentNet.external.reason.socks5":
    "SOCKS5 モードでは待ち受けるものがありません。",
  "settings.torrentNet.external.reason.path_down":
    "ネットワーク経路が停止しています({detail})。",
  "settings.torrentNet.external.reason.not_running":
    "トレントが実行されていないため、ポートを保持しているものがありません。トレントを開始してからもう一度お試しください。",
  "settings.torrentNet.external.reason.bad_url":
    "サービスのアドレスが使用できません。",
  "settings.torrentNet.external.reason.unreached":
    "{host} に接続できませんでした。",
  "settings.torrentNet.external.reason.bad_answer":
    "{host} が Gonzo の理解できない応答を返しました。",
  "settings.torrentNet.save": "トレントのネットワークを保存",
  "settings.torrentNet.saved": "トレントのネットワークを保存しました",
  "settings.categoriesCard.seedRatio": "シードの共有率上限",
  "settings.categoriesCard.seedRatio.hint":
    "このカテゴリーの完了したトレントは、この共有率（アップロード済み / サイズ）に達するとシードを止め、シード用のコピーが削除されます。0 は上限なし、空欄は「ダウンロード」の設定に従います。",
  "settings.categoriesCard.seedRatio.error":
    "0 から 1000 の共有率を入力するか、空欄にしてください",
  "settings.categoriesCard.seedMinutes": "シード時間の上限（分）",
  "settings.categoriesCard.seedMinutes.hint":
    "このカテゴリーの完了したトレントは、公開からこの時間が経つとシードを止めます。0 は上限なし、空欄は「ダウンロード」の設定に従います。",
  "settings.categoriesCard.seedMinutes.error":
    "整数の分を入力するか、空欄にしてください",
  "settings.categoriesCard.seedFollow": "「ダウンロード」の設定",
  "settings.downloadsPane.seeding.title": "トレントのシード",
  "settings.downloadsPane.seeding.description":
    "完了したトレントは他のダウンロードと同様に公開され、上限に達するまで自身のファイルからアップロードを続けます。その後、それらのファイルは削除されます。公開済みのコピーには一切手を付けません。カテゴリーごとに独自の上限を設定できます。",
  "settings.downloadsPane.seeding.enabled": "完了したトレントのシードを続ける",
  "settings.downloadsPane.seeding.enabled.hint":
    "オフ：完了したトレントは公開後に停止します。",
  "settings.downloadsPane.seeding.ratio": "共有率の上限",
  "settings.downloadsPane.seeding.ratio.hint":
    "この共有率（アップロード済み / サイズ）で停止します。0 は上限なし。",
  "settings.downloadsPane.seeding.minutes": "シード時間の上限（分）",
  "settings.downloadsPane.seeding.minutes.hint":
    "公開からこの時間が経つと停止します。0 は上限なし。",
  "settings.downloadsPane.seeding.save": "シード設定を保存",
  "settings.downloadsPane.seeding.saved": "シード設定を保存しました",
  "settings.downloadsPane.seeding.ratioError":
    "0 から 1000 の共有率を入力してください",
  "settings.downloadsPane.seeding.minutesError": "整数の分を入力してください",
  "settings.debrid.state.ok": "正常",
  "settings.debrid.state.unknown": "未確認",
  "settings.debrid.state.refused": "トークンが拒否されました",
  "settings.debrid.state.expired": "プレミアムなし",
  "settings.debrid.state.down": "サービス障害",
  "settings.debrid.state.rateLimited": "レート制限中",
  "settings.debrid.state.full": "すべてのスロットが使用中",
  "settings.debrid.premiumUntil":
    "プレミアムは{date}まで（{days, plural, other {残り#日}}）。",
  "settings.debrid.premiumEnded": "プレミアムは{date}に終了しました。",
  "settings.debrid.premiumNone": "有効なプレミアムはありません。",
  "settings.debrid.premiumSoon": "プレミアムがまもなく終了します",
  "settings.debrid.slotsUsed": "{slots}スロット中{used}を使用中",
  "settings.debrid.slotsRunning":
    "このアカウントで実行中のジョブ：{used, plural, other {#件}}",
  "settings.debrid.backoff": "Gonzoは{time}にこのアカウントを再試行します。",
  "settings.debrid.errors": "最近のエラー",
  "settings.debrid.slots": "スロット",
  "settings.debrid.slots.hint":
    "このアカウントで同時に実行できるジョブ数です。0にするとGonzo側の上限はありません。満杯のアカウントは、複数アカウントのカテゴリがアカウントを選ぶときにスキップされます。",
  "settings.debrid.slotsAria": "debridアカウント{name}のスロット",
  "settings.debrid.slotsError": "0から1000までの整数を入力してください。",
  "settings.categoriesCard.debrid.fallback": "予備アカウント{n}",
  "settings.categoriesCard.debrid.fallback.hint":
    "ジョブは、正常に動作していて空きスロットがある最初のアカウントに送られます。ダウンロード開始前にアカウントが失敗すると、ジョブは次のアカウントに移ります。",
  "settings.categoriesCard.debrid.fallback.remove": "この予備アカウントを削除",
  "settings.categoriesCard.debrid.fallback.add": "予備アカウントを追加",
  "settings.categoriesCard.debrid.fallback.pick": "アカウントを選択",
  "settings.debrid.premiumUnknown":
    "サービスはプレミアムの終了日を返しません。",
  "settings.panes.protocols": "プロトコル",
  "settings.panes.arr": "Sonarr と Radarr",
  "settings.panes.notify": "通知と Webhook",
} satisfies Record<keyof typeof settingsA, string>;
