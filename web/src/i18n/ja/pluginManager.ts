import type { pluginManager } from "../en/pluginManager.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaPluginManager = {
  "settings.panes.plugins": "プラグイン",
  "settings.pluginMgr.what": "プラグイン",
  "settings.pluginMgr.title": "プラグイン",
  "settings.pluginMgr.sub":
    "ジョブの進行中の決まったタイミングで gonzbd が呼び出す小さなプログラムです。プラグインは有効にするまで何も行わず、有効にしても承認した内容のみ実行します。",
  "settings.pluginMgr.install": "プラグインをインストール",
  "settings.pluginMgr.keys": "信頼する鍵",
  "settings.pluginMgr.rescan": "フォルダーを再スキャン",
  "settings.pluginMgr.empty":
    "プラグインはまだありません。ファイル、カタログ、またはリモートプラグインのアドレスからインストールしてください。",
  "settings.pluginMgr.col.plugin": "プラグイン",
  "settings.pluginMgr.col.kind": "種類",
  "settings.pluginMgr.col.state": "状態",
  "settings.pluginMgr.col.source": "入手元",
  "settings.pluginMgr.col.on": "有効",
  "settings.pluginMgr.col.actions": "操作",
  "settings.pluginMgr.details.aria": "{name} の詳細",
  "settings.pluginMgr.enable.aria": "{name} を有効にする",
  "settings.pluginMgr.failed": "{name} を変更できませんでした",
  "settings.pluginMgr.kind.js": "JavaScript",
  "settings.pluginMgr.kind.wasm": "WebAssembly",
  "settings.pluginMgr.kind.remote": "リモート",
  "settings.pluginMgr.state.enabled": "実行中",
  "settings.pluginMgr.state.disabled": "オフ",
  "settings.pluginMgr.state.unusable": "使用不可",
  "settings.pluginMgr.state.switchedOff": "無効化済み",
  "settings.pluginMgr.state.needsApproval": "承認が必要",
  "settings.pluginMgr.source.manual": "手動で追加",
  "settings.pluginMgr.source.file": "ファイル",
  "settings.pluginMgr.source.catalogue": "カタログ",
  "settings.pluginMgr.source.url": "アドレス",
  "settings.pluginMgr.sig.valid": "{signer} が署名",
  "settings.pluginMgr.sig.validAnon": "署名済み",
  "settings.pluginMgr.sig.unsigned": "未署名",
  "settings.pluginMgr.sig.unknown_key": "不明な鍵",
  "settings.pluginMgr.sig.manual": "未検証",
  "settings.pluginMgr.cap.events": "イベントの受信",
  "settings.pluginMgr.cap.events.hint":
    "登録したフックが発生すると通知を受け取ります。",
  "settings.pluginMgr.cap.job.read": "ジョブの読み取り",
  "settings.pluginMgr.cap.job.read.hint":
    "ジョブの名前、カテゴリ、状態、優先度、サイズを参照できます。NZB、パスワード、取得元の完全なアドレスは参照できません。要求した場合に限り、取得元のホストと、パスワードを除いた NZB のメタタグのみ参照できます。",
  "settings.pluginMgr.cap.job.write": "ジョブの変更",
  "settings.pluginMgr.cap.job.write.hint":
    "ジョブの名前変更、別カテゴリへの移動、優先度の変更、保留、失敗扱いにすることができます。",
  "settings.pluginMgr.cap.http": "他のサーバーへのアクセス",
  "settings.pluginMgr.cap.http.hint":
    "下に挙げたホストにのみ Web リクエストを送信します。ジョブの名前とカテゴリを送信する場合があります。",
  "settings.pluginMgr.cap.kv": "独自データの保持",
  "settings.pluginMgr.cap.kv.hint":
    "専用の小さなストア: 最大 256 キー、1 MiB。",
  "settings.pluginMgr.cap.files": "ジョブの出力ファイルの一覧表示と削除",
  "settings.pluginMgr.cap.files.hint":
    "ジョブの出力が公開される直前に、その中のファイルを参照し、一部を削除できます。対象はそのジョブ自身の出力フォルダー内のみで、ダウンロード済みのファイルや、それ以外の場所には触れません。",
  "settings.pluginMgr.cap.log": "ログの書き込み",
  "settings.pluginMgr.cap.log.hint": "ページに表示される行です (最大 200 行)。",
  "settings.pluginMgr.detail.about": "{name} について",
  "settings.pluginMgr.detail.asks": "許可される操作",
  "settings.pluginMgr.detail.source": "入手元",
  "settings.pluginMgr.detail.usage": "リソース使用量",
  "settings.pluginMgr.detail.log": "ログ",
  "settings.pluginMgr.detail.noDescription": "説明はありません。",
  "settings.pluginMgr.detail.id": "ID",
  "settings.pluginMgr.detail.version": "バージョン",
  "settings.pluginMgr.detail.kind": "種類",
  "settings.pluginMgr.detail.entry": "イベントの送信先",
  "settings.pluginMgr.detail.limits": "呼び出しごとの上限",
  "settings.pluginMgr.detail.limits.value": "{ms} ms、{mb} MB",
  "settings.pluginMgr.detail.lastCall": "最終呼び出し",
  "settings.pluginMgr.detail.never": "なし",
  "settings.pluginMgr.detail.reason": "オフの理由",
  "settings.pluginMgr.detail.error": "使用できない理由",
  "settings.pluginMgr.detail.lastError": "直近の失敗",
  "settings.pluginMgr.detail.key": "認証情報",
  "settings.pluginMgr.detail.key.value": "キー {prefix}…",
  "settings.pluginMgr.detail.noKey":
    "まだありません。有効にすると作成されます。",
  "settings.pluginMgr.detail.installedFrom":
    "{source} からインストール、バージョン {version}",
  "settings.pluginMgr.detail.signature": "署名",
  "settings.pluginMgr.detail.checksum": "SHA-256",
  "settings.pluginMgr.detail.handPlaced":
    "このプラグインは手動でプラグインフォルダーに置かれました。gonzbd には入手元の記録がなく、署名も検証していません。",
  "settings.pluginMgr.detail.moreAsked":
    "ファイルが、承認済みの内容より多くを要求しています: {what}。プラグインを有効にするときに承認してください。",
  "settings.pluginMgr.close": "閉じる",
  "settings.pluginMgr.stats.calls": "呼び出し回数",
  "settings.pluginMgr.stats.failures": "失敗",
  "settings.pluginMgr.stats.time": "所要時間",
  "settings.pluginMgr.stats.longest": "最長の呼び出し",
  "settings.pluginMgr.stats.memory": "メモリ (最大)",
  "settings.pluginMgr.stats.memoryRemote":
    "計測なし: 独自のプロセスで動作しています",
  "settings.pluginMgr.stats.storage": "ストレージ",
  "settings.pluginMgr.stats.storage.value":
    "{total} (ストア {kv}、ファイル {files})",
  "settings.pluginMgr.stats.ms": "{n} ms",
  "settings.pluginMgr.log.refresh": "更新",
  "settings.pluginMgr.log.empty": "まだログはありません。",
  "settings.pluginMgr.log.host": "gonzbd",
  "settings.pluginMgr.log.plugin": "プラグイン",
  "settings.pluginMgr.action.enable": "有効にする",
  "settings.pluginMgr.action.disable": "無効にする",
  "settings.pluginMgr.action.update": "アップデート",
  "settings.pluginMgr.action.remove": "削除",
  "settings.pluginMgr.action.newKey": "認証情報を再発行",
  "settings.pluginMgr.enabled": "{name} を実行中です",
  "settings.pluginMgr.disabled": "{name} はオフです",
  "settings.pluginMgr.removed": "{name} を削除しました",
  "settings.pluginMgr.installed": "{name} {version} をインストールしました",
  "settings.pluginMgr.installedNotEnabled":
    "{name} をインストールしましたが、有効にできませんでした: {why}",
  "settings.pluginMgr.upToDate": "{name} は最新です",
  "settings.pluginMgr.updateFailed": "{name} をアップデートできませんでした",
  "settings.pluginMgr.remove.title": "{name} を削除しますか？",
  "settings.pluginMgr.remove.body":
    "プラグインのファイルと、gonzbd が保存したすべてのデータ (データ、状態、認証情報) が削除されます。元に戻すことはできません。ジョブには影響しません。",
  "settings.pluginMgr.remove.confirm": "プラグインとデータを削除",
  "settings.pluginMgr.install.title": "プラグインをインストール",
  "settings.pluginMgr.install.sub":
    "まだ何もインストールされません。先にプラグインが要求する内容を確認できます。",
  "settings.pluginMgr.install.tab.file": "ファイルから",
  "settings.pluginMgr.install.tab.catalogue": "カタログから",
  "settings.pluginMgr.install.tab.url": "リモートプラグイン",
  "settings.pluginMgr.install.file": "プラグインパッケージ",
  "settings.pluginMgr.install.file.hint":
    "32 MiB 以下の .zip または .tar.gz ファイル。",
  "settings.pluginMgr.install.sigFile": "署名ファイル (任意)",
  "settings.pluginMgr.install.sigFile.hint":
    "作者から提供されている場合は、パッケージの .sig ファイル。",
  "settings.pluginMgr.install.chooseFile": "先にパッケージを選択してください。",
  "settings.pluginMgr.install.check": "パッケージを確認",
  "settings.pluginMgr.install.checking": "確認中…",
  "settings.pluginMgr.install.catalogueUrl": "カタログのアドレス",
  "settings.pluginMgr.install.catalogueUrl.hint":
    "プラグインの JSON カタログのアドレス。",
  "settings.pluginMgr.install.load": "カタログを読み込む",
  "settings.pluginMgr.install.catalogue.empty":
    "カタログにプラグインがありません。",
  "settings.pluginMgr.install.catalogue.signed": "署名済み",
  "settings.pluginMgr.install.catalogue.unsigned": "未署名",
  "settings.pluginMgr.install.catalogue.installed":
    "インストール済み: {version}",
  "settings.pluginMgr.install.catalogue.update": "{version} にアップデート",
  "settings.pluginMgr.install.catalogue.pick": "{version} をインストール",
  "settings.pluginMgr.install.catalogue.aria": "カタログ内のプラグイン",
  "settings.pluginMgr.install.url": "マニフェストのアドレス",
  "settings.pluginMgr.install.url.hint":
    "リモートプラグインは別のマシンで動作します。ここには gonzbd-plugin.json のアドレスを入力してください。署名はできません。",
  "settings.pluginMgr.install.fetch": "マニフェストを読み込む",
  "settings.pluginMgr.install.needUrl": "先にアドレスを入力してください。",
  "settings.pluginMgr.approve.title.install":
    "{name} {version} をインストールしますか？",
  "settings.pluginMgr.approve.title.update":
    "{name} を {from} から {version} にアップデートしますか？",
  "settings.pluginMgr.approve.title.enable": "{name} を有効にしますか？",
  "settings.pluginMgr.approve.asks": "要求する内容",
  "settings.pluginMgr.approve.new": "新規",
  "settings.pluginMgr.approve.newIntro":
    "このバージョンは、以前承認した内容より多くを要求しています: {what}。",
  "settings.pluginMgr.approve.nothing": "要求する権限はありません。",
  "settings.pluginMgr.approve.hosts": "アクセスできるホスト",
  "settings.pluginMgr.approve.hooks": "通知を受けるフック",
  "settings.pluginMgr.approve.ui": "インターフェースへの追加",
  "settings.pluginMgr.approve.entry": "イベントは {entry} に送信されます。",
  "settings.pluginMgr.approve.check":
    "このプラグインが要求する内容を承認します。",
  "settings.pluginMgr.approve.checkMore":
    "新しい項目を含め、このバージョンが要求する内容を承認します。",
  "settings.pluginMgr.approve.enableAfter": "インストール後に有効にする",
  "settings.pluginMgr.approve.confirmInstall": "インストール",
  "settings.pluginMgr.approve.confirmUpdate": "アップデート",
  "settings.pluginMgr.approve.confirmEnable": "有効にする",
  "settings.pluginMgr.approve.wasRunning":
    "現在実行中で、データは保持されます。新しいバージョンが起動しない場合は、以前のバージョンに戻されます。",
  "settings.pluginMgr.sigBox.valid":
    "署名は有効です。このパッケージは {signer} (鍵 {id}) により署名され、改変されていません。",
  "settings.pluginMgr.sigBox.unsigned.title":
    "このパッケージは署名されていません",
  "settings.pluginMgr.sigBox.unsigned":
    "gonzbd には、作成者や途中で改変されたかどうかを確認できません。入手元を信頼できる場合のみインストールしてください。",
  "settings.pluginMgr.sigBox.unknown.title":
    "信頼していない鍵で署名されています",
  "settings.pluginMgr.sigBox.unknown":
    "パッケージには鍵 {id} の署名が付いていますが、これは公式の鍵でも、追加済みの鍵でもありません。gonzbd は検証できません。次回から検証するには、「信頼する鍵」に鍵を追加してください。",
  "settings.pluginMgr.sigBox.accept":
    "内容を理解したうえで、署名を検証できない状態でインストールします。",
  "settings.pluginMgr.sigBox.remote":
    "リモートプラグインは別のマシンで動作し、署名されません。購読したイベントを受信し、取得した API キーは、その権限で許可された範囲にのみ到達します。",
  "settings.pluginMgr.creds.title": "{name} の認証情報",
  "settings.pluginMgr.creds.body":
    "一度しか表示されないため、今のうちにコピーしてください。保存されるのはキーのハッシュのみです。gonzbd が送信するイベントを検証するには、署名シークレットが必要です。",
  "settings.pluginMgr.creds.key": "API キー",
  "settings.pluginMgr.creds.secret": "署名シークレット",
  "settings.pluginMgr.keys.title": "信頼する鍵",
  "settings.pluginMgr.keys.sub":
    "プラグインの署名は、これらの公開鍵と照合されます。公式の鍵は gonzbd に含まれています。信頼できる作者のプラグインも検証するには、その作者の鍵を追加してください。",
  "settings.pluginMgr.keys.firstParty": "公式",
  "settings.pluginMgr.keys.id": "鍵 {id}",
  "settings.pluginMgr.keys.add": "鍵を追加",
  "settings.pluginMgr.keys.public": "公開鍵",
  "settings.pluginMgr.keys.public.hint":
    "`gonzbd plugin keygen` が出力する、32 バイトの公開鍵の base64 テキスト。",
  "settings.pluginMgr.keys.label": "ラベル",
  "settings.pluginMgr.keys.label.placeholder": "鍵の持ち主",
  "settings.pluginMgr.keys.added": "鍵を追加しました",
  "settings.pluginMgr.keys.removed": "鍵を削除しました",
  "settings.pluginMgr.keys.remove.aria": "{label} を信頼しない",
  "settings.pluginMgr.keys.noLabel": "名前のない鍵",
} satisfies Record<keyof typeof pluginManager, string>;
