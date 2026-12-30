import type { settingsB } from "../en/settingsB.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaSettingsB = {
  "settings.import.neverMigrated": "仕様上、移行されません",
  "settings.import.queueAndHistory": "キューと履歴",
  "settings.import.summaryMore": "{list}、ほか {count} 件",
  "settings.importPage.backupMade":
    "先に {name} という名前のバックアップを作成しました。",
  "settings.importPage.cancel": "インポートをキャンセル",
  "settings.importPage.changeHost":
    "API を使っているアプリのホストをこのホストに変更すると、Gonzo を使うようになります。",
  "settings.importPage.check.connected": "接続しました。",
  "settings.importPage.check.failed": "失敗しました。",
  "settings.importPage.check.ok": "OK。",
  "settings.importPage.check.problem": "問題があります。",
  "settings.importPage.check.skipped": "スキップしました。",
  "settings.importPage.checks.folders": "フォルダのチェック",
  "settings.importPage.checks.servers": "サーバー接続のチェック",
  "settings.importPage.chooseFile":
    "先に sabnzbd.ini ファイルを選択してください。",
  "settings.importPage.col.item": "項目",
  "settings.importPage.col.outcome": "結果",
  "settings.importPage.eyebrow": "設定",
  "settings.importPage.finished": "インポートが完了しました。",
  "settings.importPage.imported": "インポートされた内容",
  "settings.importPage.kind.apiKey": "API キー",
  "settings.importPage.kind.category": "カテゴリ",
  "settings.importPage.kind.folder": "フォルダ",
  "settings.importPage.kind.rssFeed": "RSS フィード",
  "settings.importPage.kind.server": "サーバー",
  "settings.importPage.kind.speedLimit": "速度制限",
  "settings.importPage.last.noRollback":
    "その後に設定が変更されたため、ロールバックはできません。",
  "settings.importPage.last.sub": "{when} に適用されました。",
  "settings.importPage.last.title": "前回のインポート",
  "settings.importPage.preview": "インポートをプレビュー",
  "settings.importPage.progress": "進行状況",
  "settings.importPage.reading": "読み込み中…",
  "settings.importPage.rollback": "このインポートをロールバック",
  "settings.importPage.rollbackFailed": "ロールバックできませんでした: {error}",
  "settings.importPage.step.apply": "適用",
  "settings.importPage.step.mapPaths": "パスを対応付け",
  "settings.importPage.step.review": "確認",
  "settings.importPage.step.upload": "sabnzbd.ini をアップロード",
  "settings.importPage.sub":
    "適用するまでは何も保存されません。現在の設定のロールバック用コピーが保持されます。",
  "settings.importPage.title": "SABnzbd からインポート",
  "settings.importPage.unavailable.body":
    "このサーバーでは SABnzbd のインポートを利用できません。",
  "settings.importPage.unavailable.title": "インポートは利用できません",
  "settings.importPage.undo":
    "いつでも「設定」›「バックアップとインポート」から元に戻せます。",
  "settings.importPage.upload.aria": "sabnzbd.ini をアップロード",
  "settings.importPage.upload.label": "SABnzbd の設定ファイル (sabnzbd.ini)",
  "settings.importPage.upload.sub":
    "sabnzbd.ini ファイルから、サーバー、カテゴリ、API キー、フィルター付きの RSS フィード、ソーター、フォルダ、速度制限を取り込みます。キューと履歴はインポートされず、スクリプトも実行されません。",
  "settings.importPage.upload.title": "設定をアップロード",
  "settings.importPage.wrong": "問題が発生しました",
  "settings.importReview.all.caption": "SABnzbd のすべての設定と、その扱い",
  "settings.importReview.all.summary": "ファイル内のすべての設定 ({count})",
  "settings.importReview.apply": "{count, plural, other {# 件の設定}}を適用",
  "settings.importReview.categories.aria": "ファイル内のカテゴリ",
  "settings.importReview.categories.title": "カテゴリ",
  "settings.importReview.category.changes": "{list} を変更",
  "settings.importReview.category.changes.fallback": "カテゴリ",
  "settings.importReview.category.completeFolder": "(完了フォルダ)",
  "settings.importReview.category.import.aria": "カテゴリ {name} をインポート",
  "settings.importReview.col.action": "操作",
  "settings.importReview.col.category": "カテゴリ",
  "settings.importReview.col.check": "チェック",
  "settings.importReview.col.connections": "接続数",
  "settings.importReview.col.detail": "詳細",
  "settings.importReview.col.feed": "フィード",
  "settings.importReview.col.folder": "フォルダ",
  "settings.importReview.col.import": "インポート",
  "settings.importReview.col.key": "キー",
  "settings.importReview.col.mapsTo": "対応先",
  "settings.importReview.col.result": "結果",
  "settings.importReview.col.rules": "ルール",
  "settings.importReview.col.sabPath": "SABnzbd のパス",
  "settings.importReview.col.scope": "スコープ",
  "settings.importReview.col.server": "サーバー",
  "settings.importReview.col.setting": "設定",
  "settings.importReview.col.status": "状態",
  "settings.importReview.conflicts.title": "適用前に次の点を確認してください",
  "settings.importReview.count.category":
    "{count, plural, other {# 件のカテゴリ}}",
  "settings.importReview.count.duplicateServer":
    "{count, plural, other {# 件の重複サーバー}}",
  "settings.importReview.count.feed":
    "{count, plural, other {# 件の RSS フィード}}",
  "settings.importReview.count.key": "{count, plural, other {# 件のキー}}",
  "settings.importReview.count.path": "{count, plural, other {# 件のパス}}",
  "settings.importReview.count.pathToMap":
    "{count, plural, other {# 件の対応付けが必要なパス}}",
  "settings.importReview.count.server":
    "{count, plural, other {# 件のサーバー}}",
  "settings.importReview.dup.addSecond": "2 つ目のエントリとして追加",
  "settings.importReview.dup.replace": "現在のものを置き換える",
  "settings.importReview.dup.skip": "スキップして現在のものを保持",
  "settings.importReview.endNote":
    "先に現在の設定のバックアップが作成され、「設定」›「バックアップとインポート」に表示されます。いつでもそこから元に戻せます。",
  "settings.importReview.failed": "インポートに失敗しました",
  "settings.importReview.feed.alreadyHere": "{name} として既にあります",
  "settings.importReview.feed.alreadyHere.fallback": "フィード",
  "settings.importReview.feed.import.aria": "フィード {name} をインポート",
  "settings.importReview.feed.new": "新規",
  "settings.importReview.feed.newOff": "新規 (オフ)",
  "settings.importReview.feed.notImported": "インポートされません: {reason}",
  "settings.importReview.feeds.aria": "ファイル内の RSS フィード",
  "settings.importReview.feeds.sub":
    "アドレスにはインデクサーのキーが含まれるため、ここでは非表示です。フィードのオン/オフの状態は維持され、現在掲載されているものは既読として扱われるため、初回の実行時には何もダウンロードされません。",
  "settings.importReview.feeds.title": "RSS フィード",
  "settings.importReview.importing": "インポート中…",
  "settings.importReview.item.changed": "変更",
  "settings.importReview.item.supported": "対応",
  "settings.importReview.key.import.aria": "{scope} キーをインポート",
  "settings.importReview.key.replaces": "現在のキーを置き換える",
  "settings.importReview.key.same": "現在と同じ",
  "settings.importReview.keys.aria": "ファイル内の API キー",
  "settings.importReview.keys.sub":
    "API を使うアプリが、ホストを変更した後も動作し続けるように保持されます",
  "settings.importReview.keys.title": "API キー",
  "settings.importReview.notImported.row": "{label} ({count})",
  "settings.importReview.notImported.sub":
    "これらの SABnzbd の設定は Gonzo に相当するものがないか、対象外です",
  "settings.importReview.notImported.title": "未インポート",
  "settings.importReview.note.noTls": "TLS なし",
  "settings.importReview.note.priority": "優先度 {n}",
  "settings.importReview.note.role": "ロール: {role}",
  "settings.importReview.note.tls": "TLS",
  "settings.importReview.note.user": "ユーザー {name}",
  "settings.importReview.nothingSelected": "何も選択されていません",
  "settings.importReview.path.free": " · 空き {size}",
  "settings.importReview.path.mapsTo.aria": "{path} の対応先",
  "settings.importReview.path.notMapped": "未対応付け",
  "settings.importReview.path.placeholder": "フォルダを選択",
  "settings.importReview.paths.aria": "対応付けるフォルダ",
  "settings.importReview.paths.sub":
    "SABnzbd のフォルダは別のマシンまたはコンテナのものです。それぞれを Gonzo が書き込めるフォルダに対応付けてください。",
  "settings.importReview.paths.title": "パス",
  "settings.importReview.scope.main": "フルアクセス",
  "settings.importReview.scope.nzb": "追加のみ",
  "settings.importReview.server.addAs": "{name} として追加",
  "settings.importReview.server.addFallback":
    "フォールバックとして追加 (優先度 {n})",
  "settings.importReview.server.cannotBeImported": "インポートできません",
  "settings.importReview.server.cannotImport": "インポート不可",
  "settings.importReview.server.changes": "{list} を変更",
  "settings.importReview.server.duplicate.aria": "{name} の重複時の操作",
  "settings.importReview.server.import.aria": "サーバー {name} をインポート",
  "settings.importReview.server.matches": "{name} と一致",
  "settings.importReview.server.matches.fallback": "サーバー",
  "settings.importReview.server.new": "新規",
  "settings.importReview.servers.aria": "ファイル内のサーバー",
  "settings.importReview.servers.sub":
    "パスワードはマスクされたままです。そのままインポートされます",
  "settings.importReview.servers.title": "サーバー",
  "settings.importReview.speed.apply": "速度制限を適用",
  "settings.importReview.speed.noLimit": "制限なし",
  "settings.importReview.speed.none": "なし",
  "settings.importReview.speed.sub":
    "SABnzbd の制限 {raw} は {limit} になります",
  "settings.importReview.speed.subCurrent":
    "SABnzbd の制限 {raw} は {limit} になります (現在: {current})",
  "settings.importReview.speed.title": "速度制限",
  "settings.importReview.stat.allSupported": "すべて対応しています",
  "settings.importReview.stat.needsDecision": "判断が必要",
  "settings.importReview.stat.notSupported": "非対応",
  "settings.importReview.stat.nothingWaits": "確認待ちはありません",
  "settings.importReview.stat.settings": "件の設定",
  "settings.importReview.stat.willImport": "インポートされる",
  "settings.importReview.stillSab.body":
    "API キーをインポートしても、アプリは移行されません。適用後、各アプリのホストをこのホストに変更するか、SABnzbd を停止して Gonzo にそのポートを割り当ててください。",
  "settings.importReview.stillSab.title":
    "API を使うアプリは、まだ SABnzbd を指しています",
  "settings.integrationsPane.addFolder": "フォルダを追加",
  "settings.integrationsPane.addMapping": "パス対応を追加",
  "settings.integrationsPane.anotherPath": "別のパス",
  "settings.integrationsPane.anotherPath.hint":
    "最も長く一致する Gonzo のパスが優先されます",
  "settings.integrationsPane.clientsSeen": "確認されたクライアント",
  "settings.integrationsPane.clientsSeen.hint":
    "過去 {hours} 時間に API を呼び出したツール",
  "settings.integrationsPane.description":
    "他のツールは、下のキーを使って {where} の API から Gonzo にアクセスします。",
  "settings.integrationsPane.extraFolder": "追加フォルダ",
  "settings.integrationsPane.extraFolder.n": "追加フォルダ {n}",
  "settings.integrationsPane.extraFolders":
    "API がファイルを追加できる追加フォルダ",
  "settings.integrationsPane.extraFolders.hint":
    "監視フォルダ、未完了フォルダ、完了フォルダに加えて指定します。パスで NZB ファイルを追加するツール向けです",
  "settings.integrationsPane.gonzoPath.n": "Gonzo のパス {n}",
  "settings.integrationsPane.host": "ホスト {host}、ポート {port}",
  "settings.integrationsPane.keysFailed": "API キーを読み込めませんでした",
  "settings.integrationsPane.lastSeen": "最終確認: {list}",
  "settings.integrationsPane.noClient":
    "確認されたクライアントはまだありません",
  "settings.integrationsPane.noneYet": "まだありません",
  "settings.integrationsPane.pathSeen": "ツールから見えるパス",
  "settings.integrationsPane.pathSeen.hint":
    "ツールのコンテナがダウンロード先を別の場所にマウントしている場合に指定します",
  "settings.integrationsPane.pathSeen.n": "ツールから見えるパス {n}",
  "settings.integrationsPane.removeFolder": "追加フォルダ {n} を削除",
  "settings.integrationsPane.removeMapping": "パス対応 {n} を削除",
  "settings.integrationsPane.report": "失敗を報告",
  "settings.integrationsPane.report.hint":
    "失敗したジョブは API を通じて失敗として報告されるため、追加したツールが別のリリースを選べます",
  "settings.integrationsPane.save.aria": "API アクセス設定を保存",
  "settings.integrationsPane.saved": "API アクセス設定を保存しました",
  "settings.integrationsPane.settingsFailed": "この設定を読み込めませんでした",
  "settings.integrationsPane.title": "API アクセス",
  "settings.kioskDialogs.copyFailed": "コピーできませんでした",
  "settings.kioskDialogs.copyFailed.body":
    "リンクを選択して手動でコピーしてください。",
  "settings.kioskDialogs.copyLink": "リンクをコピー",
  "settings.kioskDialogs.link.description":
    "今すぐコピーしてください。表示されるのは一度だけです。Gonzo はハッシュのみを保持するため、再表示できません。",
  "settings.kioskDialogs.link.hint":
    "ディスプレイで一度だけ開いてください。閲覧者としてログインし、その後アドレスからトークンが取り除かれます。",
  "settings.kioskDialogs.link.hintRotated":
    "古いリンクは使えなくなり、キオスクはログアウトされました。ディスプレイでこのリンクを開いてください。",
  "settings.kioskDialogs.link.label": "ログインリンク",
  "settings.kioskDialogs.link.title": "{username} のログインリンク",
  "settings.kioskDialogs.linkCopied": "リンクをコピーしました",
  "settings.kioskDialogs.newLink.title": "{username} の新しいログインリンク",
  "settings.kioskDialogs.revoke.action": "トークンを失効",
  "settings.kioskDialogs.revoke.body":
    "{username} はすぐにログアウトされ、トークンをローテーションして新しいリンクを作成するまでログインできません。",
  "settings.kioskDialogs.revoke.title":
    "{username} のトークンを失効させますか?",
  "settings.kioskDialogs.revoked": "{username} のトークンを失効させました",
  "settings.kioskDialogs.rotate.action": "トークンをローテーション",
  "settings.kioskDialogs.rotate.body":
    "現在のリンクは使えなくなり、{username} はすぐにログアウトされます。ディスプレイで開く新しいリンクが発行されます。",
  "settings.kioskDialogs.rotate.title":
    "{username} のトークンをローテーションしますか?",
  "settings.mcp.access": "アクセス",
  "settings.mcp.access.hint":
    "MCP スコープを持つキー (アプリごとの API キー) または個人用トークン (個人用 API トークン) を Bearer ヘッダーで送信してください。それ以外は、アドレスに含める方法も含めて受け付けられません。",
  "settings.mcp.address": "アドレス",
  "settings.mcp.address.hint":
    "このアドレスをアシスタントの MCP クライアントに設定してください",
  "settings.mcp.claudeCode": "Claude Code: ターミナルから追加",
  "settings.mcp.claudeConfig": "Claude Code: mcpServers のエントリ (.mcp.json)",
  "settings.mcp.description":
    "AI アシスタントが、キュー、履歴、ジョブが待機または失敗した理由を読み取れるようにします。読み取り専用で、キューを変更することはできず、すべての応答からシークレットが取り除かれます。",
  "settings.mcp.desktop":
    "Claude Desktop の設定ファイルはローカルのプログラムを起動する形式で、ヘッダーを指定する項目がないため、このアドレスに転送するプログラムを経由して接続してください。YOUR_KEY_OR_TOKEN はキーまたはトークンに置き換えてください。",
  "settings.mcp.enable": "MCP サーバーを有効にする",
  "settings.mcp.enable.hint":
    "既定ではオフです。オフの間、このアドレスは 404 を返します。",
  "settings.mcp.generic": "その他のクライアント: アドレスとヘッダー",
  "settings.mcp.loadFailed": "MCP サーバーの設定を読み込めませんでした",
  "settings.mcp.off": "MCP サーバーはオフです",
  "settings.mcp.on": "MCP サーバーはオンです",
  "settings.mcp.saveFailed": "MCP サーバーの設定を保存できませんでした",
  "settings.mcp.title": "MCP サーバー",
  "settings.mcp.tools": "ツール: {tools}",
  "settings.qbit.address": "アドレス",
  "settings.qbit.address.hint":
    "次の値でアプリに Gonzo を qBittorrent ダウンロードクライアントとして追加します",
  "settings.qbit.credentials": "サインイン",
  "settings.qbit.enable": "qBittorrent 互換 API を有効にする",
  "settings.qbit.enable.hint":
    "既定ではオンです。オフの間、API は 404 を返します。",
  "settings.qbit.host": "ホスト",
  "settings.qbit.keys":
    "ユーザー名: 任意。パスワード: API キー (メインまたはアプリごと。そのスコープがアプリにできることを制限します)。",
  "settings.qbit.loadFailed": "qBittorrent API の設定を読み込めませんでした",
  "settings.qbit.off": "qBittorrent 互換 API はオフです",
  "settings.qbit.on": "qBittorrent 互換 API はオンです",
  "settings.qbit.port": "ポート",
  "settings.qbit.saveFailed": "qBittorrent API の設定を保存できませんでした",
  "settings.qbit.urlBase": "URL ベース",
  "settings.qbit.urlBase.empty": "（空）",
  "settings.metricsSection.description":
    "Grafana などのスクレイパー向けに、/metrics で Prometheus 形式を提供します",
  "settings.metricsSection.expose": "/metrics を公開",
  "settings.metricsSection.expose.hint":
    "メトリクスキーが必要です。信頼するネットワークからは不要です",
  "settings.metricsSection.getDashboard": "ダッシュボードの JSON を取得",
  "settings.metricsSection.grafana": "Grafana ダッシュボード",
  "settings.metricsSection.grafana.aria": "Grafana のアドレス",
  "settings.metricsSection.grafana.hint": "診断に表示されるリンクです",
  "settings.metricsSection.grafanaCleared": "Grafana のアドレスを削除しました",
  "settings.metricsSection.grafanaSaved": "Grafana のアドレスを保存しました",
  "settings.metricsSection.loadFailed":
    "メトリクスの設定を読み込めませんでした",
  "settings.metricsSection.off": "/metrics はオフです",
  "settings.metricsSection.on": "/metrics はオンです",
  "settings.metricsSection.saveFailed":
    "メトリクスの設定を保存できませんでした",
  "settings.metricsSection.title": "メトリクス",
  "settings.metricsSection.trusted": "信頼するネットワーク",
  "settings.metricsSection.trusted.aria": "信頼するネットワークではキー不要",
  "settings.metricsSection.trusted.hint":
    "ローカルアドレスはキーなしで /metrics を読み取れます。プロキシの背後にある場合は、先に信頼するプロキシとして登録してください",
  "settings.model.noLimit": "制限なし",
  "settings.model.pp.downloadOnly": "ダウンロードのみ",
  "settings.model.pp.repairExtract": "修復と展開",
  "settings.model.pp.repairExtractDelete": "修復、展開、アーカイブ削除",
  "settings.model.pp.repairOnly": "修復のみ",
  "settings.model.ppShort.downloadOnly": "ダウンロードのみ",
  "settings.model.ppShort.repairExtract": "修復、展開",
  "settings.model.ppShort.repairExtractDelete": "修復、展開、削除",
  "settings.model.ppShort.repairOnly": "修復のみ",
  "settings.model.priority.force": "強制",
  "settings.model.priority.high": "高",
  "settings.model.priority.low": "低",
  "settings.model.priority.normal": "標準",
  "settings.networkPane.listen": "待ち受けアドレス",
  "settings.networkPane.listen.hint":
    "GONZO_LISTEN で設定します。変更には再起動が必要です",
  "settings.networkPane.news.description":
    "ニュースサーバーへの接続に使う SOCKS5 プロキシです。サーバーごとの設定で個別のプロキシを指定でき、そちらが優先されます。TLS はエンドツーエンドのままで、サーバー証明書はニュースサーバーの名前に対して検証されます",
  "settings.networkPane.news.footerNote":
    "サーバーはすぐにこれを経由して再接続します",
  "settings.networkPane.news.hint":
    "socks5:// の形式です。ログインが必要な場合は user:password@ を付けます。パスワードはここでは伏せて表示されますが、これは見えなくするだけで暗号化ではありません。使わない場合は空にします",
  "settings.networkPane.news.removed":
    "ニュースサーバー用プロキシを削除しました",
  "settings.networkPane.news.save": "ニュースサーバー用プロキシを保存",
  "settings.networkPane.news.saved": "ニュースサーバー用プロキシを保存しました",
  "settings.networkPane.news.title": "ニュースサーバー用プロキシ",
  "settings.networkPane.proxyAddress": "プロキシのアドレス",
  "settings.networkPane.publicUrl": "公開 URL",
  "settings.networkPane.publicUrl.hint":
    "ユーザーが Gonzo にアクセスするアドレスです。リバースプロキシの背後でパスキーを使うには必要です。再起動後に反映されます",
  "settings.networkPane.publicUrl.locked":
    "GONZO_PUBLIC_URL または設定ファイルで指定されています。変更はそちらで行ってください",
  "settings.networkPane.restartBody":
    "信頼するプロキシと公開 URL は Gonzo の起動時に読み込まれます。保存された値が使用中の値と異なります。",
  "settings.verifyTls.title": "証明書の確認",
  "settings.verifyTls.description":
    "すべての呼び出しでサーバーの証明書を確認します。信頼できる自己署名証明書の接続先に限ってオフにしてください。通信は暗号化されたままですが、どの証明書も受け入れられます。",
  "settings.verifyTls.class.indexers": "インデクサー",
  "settings.verifyTls.class.webhooks": "Webhook",
  "settings.verifyTls.class.remote": "リモートソース",
  "settings.verifyTls.hint.indexers":
    "インデクサーと Prowlarr への検索とダウンロード。影響するのはインデクサー自身のアドレスだけです。",
  "settings.verifyTls.hint.webhooks":
    "通知 Webhook への呼び出し。影響するのは Webhook 自身のアドレスだけです。",
  "settings.verifyTls.hint.remote":
    "FTPS、WebDAV、S3 のリモートソース。ソースに固定した証明書は引き続き一致する必要があります。",
  "settings.verifyTls.confirm": "リスクを理解しました",
  "settings.verifyTls.confirm.hint":
    "{classes} の呼び出しはどの証明書も受け入れるため、経路上の第三者が内容を読み取ったり変更したり、含まれるキーを見たりできます。",
  "settings.verifyTls.save": "証明書の確認を保存",
  "settings.verifyTls.saved": "証明書の確認を保存しました",
  "settings.verifyTls.footerNote":
    "debrid サービス、更新の確認、プラグインのインストール、バックアップ先は常に確認します。変更はすべてアクティビティログに記録されます。",
  "settings.verifyTls.warning.title": "証明書の確認がオフです",
  "settings.verifyTls.warning.body":
    "{classes} では証明書を確認していません。{count, plural, other {確認をオンに戻すまで、これらの呼び出しはどの証明書も受け入れます。}}",
  "settings.networkPane.restartTitle":
    "これらの設定を反映するには Gonzo を再起動してください",
  "settings.networkPane.reverse.description":
    "Gonzo の前段にあるプロキシについて Gonzo が前提とする内容です",
  "settings.networkPane.reverse.footerNote": "Gonzo の再起動後に反映されます",
  "settings.networkPane.reverse.save": "リバースプロキシ設定を保存",
  "settings.networkPane.reverse.saved": "リバースプロキシ設定を保存しました",
  "settings.networkPane.reverse.title": "リバースプロキシ",
  "settings.networkPane.trusted": "信頼するプロキシ",
  "settings.networkPane.trusted.hint":
    "X-Forwarded-For と X-Forwarded-Proto を信頼するアドレスまたは CIDR 範囲を、1 行に 1 つ入力します。再起動後に反映されます",
  "settings.networkPane.trusted.locked":
    "GONZO_TRUSTED_PROXIES または設定ファイルで指定されています。変更はそちらで行ってください",
  "settings.networkPane.web.description":
    "リンクの取得、Webhook、アップデートの確認に使うプロキシです。Usenet サーバーはこれを経由しません。下のニュースサーバー用プロキシを参照してください",
  "settings.networkPane.web.footerNote": "すぐに反映されます",
  "settings.networkPane.web.hint":
    "http://、https://、socks5:// のいずれかの形式です。ログインが必要な場合は user:password@ を付けます。使わない場合は空にします",
  "settings.networkPane.web.removed": "Web リクエスト用プロキシを削除しました",
  "settings.networkPane.web.save": "Web リクエスト用プロキシを保存",
  "settings.networkPane.web.saved": "Web リクエスト用プロキシを保存しました",
  "settings.networkPane.web.title": "Web リクエスト用プロキシ",
  "settings.networkPane.what": "ネットワーク設定",
  "settings.notifLog.event.backupUploadFailed":
    "バックアップのアップロード失敗",
  "settings.notifLog.event.diskLow": "空き容量不足",
  "settings.notifLog.event.jobAdded": "ジョブ追加",
  "settings.notifLog.event.jobCompleted": "ジョブ完了",
  "settings.notifLog.event.jobFailed": "ジョブ失敗",
  "settings.notifLog.event.jobNotImported": "出力が未インポート",
  "settings.notifLog.event.jobHeld": "ジョブ保留",
  "settings.notifLog.event.queueFinished": "キュー完了",
  "settings.notifLog.event.queuePaused": "キュー一時停止",
  "settings.notifLog.event.queueResumed": "キュー再開",
  "settings.notifLog.event.quotaLow": "サーバーのクォータ",
  "settings.notifLog.event.serverDown": "サーバー停止",
  "settings.notifLog.event.test": "テスト",
  "settings.notifLog.event.updateAvailable": "アップデートあり",
  "settings.notifLog.method.email": "メール",
  "settings.notifLog.method.push": "Web プッシュ",
  "settings.notifLog.result.failed": "失敗",
  "settings.notifLog.result.ok": "送信済み",
  "settings.notifLog.result.retrying": "再試行中",
  "settings.notifLog.result.skipped": "スキップ",
  "settings.notificationLog.allChannels": "すべてのチャンネル",
  "settings.notificationLog.allEvents": "すべてのイベント",
  "settings.notificationLog.allResults": "すべての結果",
  "settings.notificationLog.attempt": "{n} 回目の試行",
  "settings.notificationLog.channel": "チャンネル",
  "settings.notificationLog.days": "{count, plural, other {# 日}}",
  "settings.notificationLog.description":
    "発生したすべてのイベントと、その配信の各試行を新しい順に表示します",
  "settings.notificationLog.empty":
    "まだ何も発生していません。イベントが発生するとここに表示されます。",
  "settings.notificationLog.event": "イベント",
  "settings.notificationLog.footerNote":
    "シークレットと Webhook のアドレスに含まれるトークンは保存されません。古いエントリは保持期間を過ぎると削除されます。",
  "settings.notificationLog.keepFor": "保持期間",
  "settings.notificationLog.loadMore": "さらに読み込む",
  "settings.notificationLog.noChannel":
    "このイベントを購読しているチャンネルはありませんでした。",
  "settings.notificationLog.noMatch":
    "これらの条件に一致するイベントはありません。",
  "settings.notificationLog.queuedAgain": "再送信のためキューに追加しました。",
  "settings.notificationLog.resend": "再送信",
  "settings.notificationLog.resend.aria": "{name} に再送信",
  "settings.notificationLog.resend.theDestination": "送信先",
  "settings.notificationLog.result": "結果",
  "settings.notificationLog.skipped": "スキップ: {reason}",
  "settings.notificationLog.title": "通知ログ",
  "settings.notificationsSection.accessToken": "アクセストークン (任意)",
  "settings.notificationsSection.addChannel": "チャンネルを追加",
  "settings.notificationsSection.appriseUrl": "Apprise API の URL",
  "settings.notificationsSection.configure": "設定",
  "settings.notificationsSection.configure.aria": "{name} を設定",
  "settings.notificationsSection.description":
    "失敗、空き容量不足、サーバー停止を Gonzo がお知らせする宛先です",
  "settings.notificationsSection.documentation": "{type} のドキュメント",
  "settings.notificationsSection.editor.addTitle": "{type} チャンネルを追加",
  "settings.notificationsSection.editor.description":
    "通知は Gonzo 自身から送信されます。シークレットは保存されますが、二度と表示されません。",
  "settings.notificationsSection.editor.editTitle": "{type} チャンネルを編集",
  "settings.notificationsSection.editor.saveFailed":
    "チャンネルを保存できませんでした",
  "settings.notificationsSection.empty":
    "チャンネルはまだありません。追加すると、失敗、空き容量不足、サーバー停止の通知を受け取れます。",
  "settings.notificationsSection.enabled.aria": "{name} を有効化",
  "settings.notificationsSection.failed": "{time} に失敗",
  "settings.notificationsSection.footerNote":
    "配信は数回再試行されます。失敗はアクティビティログに表示されます。",
  "settings.notificationsSection.from": "送信元",
  "settings.notificationsSection.optional": "{label} (任意)",
  "settings.notificationsSection.password": "パスワード",
  "settings.notificationsSection.port": "ポート",
  "settings.notificationsSection.security": "セキュリティ",
  "settings.notificationsSection.security.none":
    "なし (パスワードは送信されません)",
  "settings.notificationsSection.sendFor": "送信するイベント",
  "settings.notificationsSection.sent": "{time} に送信",
  "settings.notificationsSection.serverUrl": "サーバー URL",
  "settings.notificationsSection.signingSecret":
    "署名シークレット (HMAC-SHA256)",
  "settings.notificationsSection.smtpHost": "SMTP ホスト",
  "settings.notificationsSection.stored":
    "保存済みです。置き換えるには新しい値を入力してください。",
  "settings.notificationsSection.tag": "タグ (任意)",
  "settings.notificationsSection.test.aria": "{name} 経由でテストを送信",
  "settings.notificationsSection.testSent":
    "{name} 経由でテスト通知を送信しました。",
  "settings.notificationsSection.title": "通知",
  "settings.notificationsSection.to": "宛先",
  "settings.notificationsSection.to.hint":
    "複数のアドレスはカンマで区切ってください。",
  "settings.notificationsSection.topic": "トピック",
  "settings.notificationsSection.url": "URL",
  "settings.notificationsSection.urlStored":
    "保存済みです。置き換えるには新しい URL を入力してください。",
  "settings.notificationsSection.username": "ユーザー名",
  "settings.postProcessSection.action.download": "そのままダウンロード",
  "settings.postProcessSection.action.fail": "早期に失敗させて API で報告",
  "settings.postProcessSection.action.pause": "一時停止して確認",
  "settings.postProcessSection.check": "新しいジョブをチェック",
  "settings.postProcessSection.check.aria": "正常性チェック",
  "settings.postProcessSection.check.hint":
    "有効な全サーバーで、記事の {percent} (最低 {min} 件) をサンプリングします",
  "settings.postProcessSection.deobfuscate": "難読化されたファイルの名前を復元",
  "settings.postProcessSection.deobfuscate.hint":
    "ハッシュのような名前のファイルに、アーカイブのヘッダー、NZB の件名、ファイルの種類から本来の名前を付け、最大のメディアファイルにはジョブの名前を付けます。名前の変更はすべてジョブのログに記録されます",
  "settings.postProcessSection.directUnpack": "既定でダイレクト展開",
  "settings.postProcessSection.directUnpack.hint":
    "残りをダウンロードしている間にアーカイブを展開します。大きなジョブは早く完了しますが、ディスク I/O が増えます",
  "settings.postProcessSection.failEarly": "早期失敗のしきい値",
  "settings.postProcessSection.failEarly.hint": "API ですぐに失敗を報告します",
  "settings.postProcessSection.hardlink":
    "完了したファイルをダウンロード中にハードリンク",
  "settings.postProcessSection.hardlink.hint":
    "完了して検証済みのファイル (アーカイブと復旧ファイルを除く) は、完了次第、完了フォルダ内のジョブのフォルダにリンクされます。最終的な出力にもリンクが残り、ジョブが失敗した場合は再び削除されます。未完了フォルダと完了フォルダが同じファイルシステム上にある必要があります。",
  "settings.postProcessSection.hardlink.notPossible":
    "現在は利用できません: {reason}",
  "settings.postProcessSection.health.description":
    "帯域幅を使う前に、記事のサンプルが存在するかを各サーバーに問い合わせます",
  "settings.postProcessSection.health.title": "ダウンロード前の正常性チェック",
  "settings.postProcessSection.healthNote":
    "正常性チェックの設定は{link}にあります。",
  "settings.postProcessSection.healthNote.link": "ストレージとカテゴリ",
  "settings.postProcessSection.incomplete": "ジョブが不完全に見えるとき",
  "settings.postProcessSection.incomplete.aria": "不完全時の動作",
  "settings.postProcessSection.incomplete.hint":
    "par2 を使っても修復可能なしきい値を下回る場合",
  "settings.postProcessSection.removeSamples": "サンプルファイルを削除",
  "settings.postProcessSection.removeSamples.hint":
    "メインの動画よりはるかに小さい、sample または proof という名前のファイルと、それによって空になったフォルダを削除します。ジョブに含まれないファイルには触れません",
  "settings.postProcessSection.sampleRateError":
    "0.1% から 100% の割合を入力してください。",
  "settings.postProcessSection.sampleSize": "サンプルサイズ",
  "settings.postProcessSection.sampleSize.hint":
    "問い合わせるジョブの記事の割合です",
  "settings.postProcessSection.saveHealth.aria": "正常性チェックを保存",
  "settings.postProcessSection.saveUnpacking.aria": "展開設定を保存",
  "settings.postProcessSection.saved": "後処理の設定を保存しました",
  "settings.postProcessSection.skipExt": "対象外にする拡張子",
  "settings.postProcessSection.skipExt.aria": "対象外にする拡張子",
  "settings.postProcessSection.skipExt.hint":
    "これらの拡張子のファイルはジョブ名に変更されません (例: .iso .avi)",
  "settings.postProcessSection.threshold.aria": "しきい値",
  "settings.postProcessSection.thresholdError":
    "0% から 100% で入力してください。",
  "settings.postProcessSection.unpacking.description":
    "カテゴリごとに、ストレージとカテゴリのペインで上書きできます",
  "settings.postProcessSection.unpacking.title": "展開",
  "settings.postProcessSection.what": "後処理の設定",
  "settings.push.blocked":
    "このサイトの通知はブロックされています。ブラウザのサイト設定で許可してから、もう一度お試しください。",
  "settings.push.needsBrowser": "プッシュにはブラウザが必要です。",
  "settings.push.needsHttps":
    "プッシュには HTTPS (または localhost) が必要です。オンにするには HTTPS で Gonzo を開いてください。",
  "settings.push.unsupported":
    "このブラウザは Web プッシュに対応していません。",
  "push.action.open": "開く",
  "push.action.remove": "履歴から削除",
  "push.action.resume": "再開",
  "push.action.retry": "再試行",
  "push.result.remove":
    "{name} を履歴から削除しました。ファイルは保持されます。",
  "push.result.resume": "ダウンロードを再開しました。",
  "push.result.resumeJob": "{name} を再開しました。",
  "push.result.retry": "{name} を再びキューに追加しました。",
  "push.result.unreachable":
    "Gonzo に接続できませんでした。アプリを開いてもう一度お試しください。",
  "settings.quotaAlerts.alertAt": "通知する割合",
  "settings.quotaAlerts.alertAt.hint":
    "サーバーのクォータに対する割合 (%) を、カンマで区切って指定します (1 から 100、最大 6 個)",
  "settings.quotaAlerts.description":
    "サーバーのクォータが減ってきたら通知します",
  "settings.quotaAlerts.enabled": "クォータの減少を通知",
  "settings.quotaAlerts.enabled.aria": "クォータ通知を有効化",
  "settings.quotaAlerts.enabled.hint":
    "オフにするとすべてのクォータ通知が止まります。割合の設定は保持されます",
  "settings.quotaAlerts.footerNote":
    "各通知はクォータの期間ごとに 1 回送信されます。チャンネルごとに、イベント「サーバーのクォータ」を受け取るかどうかを選べます。",
  "settings.quotaAlerts.off": "クォータ通知はオフです。",
  "settings.quotaAlerts.on": "クォータ通知はオンです。",
  "settings.quotaAlerts.percentages.aria": "通知する割合",
  "settings.quotaAlerts.percentages.error":
    "1 から 100 の整数の割合を入力してください",
  "settings.quotaAlerts.saved": "クォータ通知の割合を保存しました。",
  "settings.quotaAlerts.title": "クォータ通知",
  "settings.resetSection.clearFailed": "履歴を消去できませんでした",
  "settings.resetSection.clearHistory": "履歴を消去",
  "settings.resetSection.clearHistory.hint":
    "完了したすべてのジョブを履歴から削除します。ダウンロード済みのファイルはディスクに残ります",
  "settings.resetSection.clearHistory.hintCount":
    "{count, plural, other {# 行}}を削除します。ファイルはディスクに残ります",
  "settings.resetSection.clearModal.all":
    "完了したすべてのジョブが履歴から削除されます。",
  "settings.resetSection.clearModal.count":
    "履歴から{count, plural, other {# 行}}を削除します。",
  "settings.resetSection.clearModal.files":
    "完了フォルダ内のファイルには触れません。",
  "settings.resetSection.clearModal.title": "履歴をすべて消去しますか?",
  "settings.resetSection.description": "これらの操作は元に戻せません",
  "settings.resetSection.forgetModal.body":
    "統計のグラフを空にし、各サーバーのカウンターをゼロにして、接続チューナーを最初から学習し直します。ジョブ、履歴、クォータの使用量、手動の接続数制限は保持されます。元に戻せません。",
  "settings.resetSection.forgetModal.title": "サーバー統計を消去しますか?",
  "settings.resetSection.forgetStats": "サーバー統計を消去",
  "settings.resetSection.forgetStats.hint":
    "カウンターとチューナーの学習をリセットします",
  "settings.resetSection.removed":
    "履歴から {n} {count, plural, other {行}}を削除しました",
  "settings.resetSection.removed.body":
    "ディスク上のファイルには触れていません。",
  "settings.resetSection.resetStats": "統計をリセット",
  "settings.resetSection.statsFailed": "統計をリセットできませんでした",
  "settings.resetSection.statsReset": "サーバー統計をリセットしました",
  "settings.resetSection.statsReset.body":
    "集計、サーバーのカウンター、チューナーの学習を消去しました。",
  "settings.resetSection.title": "リセット",
  "settings.rss.action.accept": "承認",
  "settings.rss.action.accept.hint":
    "一致したらアイテムを追加し、そこで終了します",
  "settings.rss.action.reject": "拒否",
  "settings.rss.action.reject.hint":
    "一致したらアイテムをスキップし、そこで終了します",
  "settings.rss.action.require": "必須",
  "settings.rss.action.require.hint":
    "一致しない場合はアイテムをスキップします。一致した場合は次のルールに進みます",
  "settings.rss.decision.accept": "承認 · ルール {rule}",
  "settings.rss.decision.ignored": "無視",
  "settings.rss.decision.reject": "拒否",
  "settings.rss.decision.rejectRule": "拒否 · ルール {rule}",
  "settings.rss.interval.days": "{n} 日",
  "settings.rss.interval.hours": "{n} 時間",
  "settings.rss.interval.minutes": "{n} 分",
  "settings.rss.priority.category": "カテゴリの優先度",
  "settings.rss.priority.force": "強制",
  "settings.rss.priority.high": "高",
  "settings.rss.priority.low": "低",
  "settings.rss.priority.normal": "標準",
  "settings.rss.sets.category": "カテゴリ {value}",
  "settings.rss.sets.paused": "一時停止で追加",
  "settings.rss.sets.priority": "優先度: {priority}",
  "settings.rss.tests.atLeast": "{size} 以上",
  "settings.rss.tests.atMost": "{size} 以下",
  "settings.rss.tests.category": "カテゴリ {value}",
  "settings.rss.tests.everyItem": "すべてのアイテム",
  "settings.rss.tests.maxAge": "{hours} 時間以内",
  "settings.rss.tests.sizeRange": "{min} ～ {max}",
  "settings.rss.tests.title": "タイトル {value}",
  "settings.rssFeedEditor.addTitle": "フィードを追加",
  "settings.rssFeedEditor.added": "フィードを追加しました",
  "settings.rssFeedEditor.added.body":
    "まもなく読み込まれます。現在掲載されているものは既読として扱われるため、ルールを追加して新しいアイテムが現れるまでは何も追加されません。",
  "settings.rssFeedEditor.address": "アドレス",
  "settings.rssFeedEditor.address.hint":
    "キーは表示されません。保存済みのアドレスを保持する場合はそのままにし、変更する場合は新しいアドレスを貼り付けてください",
  "settings.rssFeedEditor.address.hintNew":
    "含まれるキーはシークレットとして保存され、伏せて表示されます",
  "settings.rssFeedEditor.address.hintRevealed":
    "キーを含めて表示しています。保存してもそのまま保持されます",
  "settings.rssFeedEditor.answers":
    "フィードの応答は {count, plural, other {# 件のアイテム}}です。",
  "settings.rssFeedEditor.backlog": "初回の取得で過去分を取り込む",
  "settings.rssFeedEditor.backlog.hint":
    "オフの場合、初回の取得ではフィードに掲載されているものを既読にするだけです。オンの場合、掲載されているアイテムが新着であるかのようにルールで判定されます (1 回の取得につき最大 100 件)。",
  "settings.rssFeedEditor.torrent": "torrent を受け付ける",
  "settings.rssFeedEditor.torrent.hint":
    "既定ではオフです。torrent を含むフィード（Torznab フィード、または magnet リンクや .torrent ファイルを含むフィード）でオンにします。ルールが受け入れた項目は torrent のダウンロードを開始し、スウォームに参加します。この設定がないフィードは torrent を開始しません。",
  "settings.rssFeedEditor.category": "カテゴリ",
  "settings.rssFeedEditor.category.hint": "ルールで別のカテゴリを指定できます",
  "settings.rssFeedEditor.category.none": "なし (カテゴリの照合で決定)",
  "settings.rssFeedEditor.check": "フィードをチェック",
  "settings.rssFeedEditor.checkEvery": "チェック間隔",
  "settings.rssFeedEditor.deleteConfirm": "フィードとそのルールを削除",
  "settings.rssFeedEditor.deleted": "{name} を削除しました",
  "settings.rssFeedEditor.editTitle": "フィードを編集 · {name}",
  "settings.rssFeedEditor.name.placeholder": "インデクサー、TV",
  "settings.rssFeedEditor.priority": "優先度",
  "settings.rssFeedEditor.revealFailed": "アドレスを表示できませんでした",
  "settings.rssFeedEditor.saveFailed": "フィードを保存できませんでした",
  "settings.rssFeedEditor.saved": "フィードを保存しました",
  "settings.rssFeedEditor.showKey": "キーを表示",
  "settings.rssHistory.caption": "フィードから取り込まれたアイテム",
  "settings.rssHistory.col.feed": "フィード",
  "settings.rssHistory.col.item": "アイテム",
  "settings.rssHistory.col.rule": "ルール",
  "settings.rssHistory.col.when": "日時",
  "settings.rssHistory.couldNotAdd": "追加できませんでした",
  "settings.rssHistory.empty": "フィードから追加されたものはまだありません。",
  "settings.rssHistory.notAdded": "未追加",
  "settings.rssHistory.sub":
    "フィードが追加したアイテムはすべて記憶されるため、フィードに再び掲載されても二重に追加されることはありません。",
  "settings.rssHistory.title": "取り込み済みアイテム",
  "settings.rssHistory.what": "取り込み済みアイテム",
  "settings.rssPane.addFeed": "フィードを追加",
  "settings.rssPane.added": "{n} 件追加",
  "settings.rssPane.changeFailed": "{name} を変更できませんでした",
  "settings.rssPane.col.actions": "操作",
  "settings.rssPane.col.every": "間隔",
  "settings.rssPane.col.feed": "フィード",
  "settings.rssPane.col.lastFetch": "最終取得",
  "settings.rssPane.col.on": "有効",
  "settings.rssPane.col.rules": "ルール",
  "settings.rssPane.couldNotBeRead": "読み込めませんでした",
  "settings.rssPane.edit.aria": "{name} を編集",
  "settings.rssPane.empty":
    "フィードはまだありません。インデクサーの RSS アドレスを追加し、取り込む対象のルールを設定してください。",
  "settings.rssPane.enable.aria": "{name} を有効化",
  "settings.rssPane.fetchAll": "今すぐすべて取得",
  "settings.rssPane.fetchFailed": "{name} を取得できませんでした",
  "settings.rssPane.fetchNow.aria": "{name} を今すぐ取得",
  "settings.rssPane.fetchStartFailed": "取得を開始できませんでした",
  "settings.rssPane.fetchingAll": "すべてのフィードを取得しています",
  "settings.rssPane.fetchingAll.body": "結果はまもなく一覧に表示されます。",
  "settings.rssPane.noRules": "なし",
  "settings.rssPane.notFetched": "未取得",
  "settings.rssPane.read": "{name} を読み込みました",
  "settings.rssPane.readResult":
    "{items, plural, other {# 件のアイテム}}、{taken} 件を追加しました。",
  "settings.rssPane.seeded":
    "{count, plural, other {# 件のアイテム}}を既読にしました。今後の新着はルールで判定されます。",
  "settings.rssPane.status.items":
    "{count, plural, other {# 件のアイテム}} · {time}",
  "settings.rssPane.statusError": "エラー",
  "settings.rssPane.sub":
    "Gonzo は各フィードを設定された間隔で読み込み、ルールが承認したアイテムを追加します。どの承認ルールにも該当しないアイテムは無視されるため、ルールのないフィードは何も追加しません。フィードの初回の取得では、掲載されているものが既読になります。",
  "settings.rssPane.title": "RSS フィード",
  "settings.rssPane.unavailable": "RSS フィードは利用できません",
  "settings.rssPane.unreadable": "{name} を読み込めませんでした",
  "settings.rssPane.what": "RSS フィード",
  "settings.rssPreview.caption": "フィード内のアイテム",
  "settings.rssPreview.col.age": "経過時間",
  "settings.rssPreview.col.decidedBy": "判定したルール",
  "settings.rssPreview.col.fetchNow": "今すぐ取得した場合",
  "settings.rssPreview.col.item": "アイテム",
  "settings.rssPreview.col.size": "サイズ",
  "settings.rssPreview.empty":
    "プレビューを実行すると、保存済みのルールに対するフィードのアイテムを確認できます。",
  "settings.rssPreview.ignored": " · 無視: {count}",
  "settings.rssPreview.notAdded": "未追加",
  "settings.rssPreview.remembered.failed": "追加できませんでした",
  "settings.rssPreview.remembered.seen": "ルールの実行前に既読",
  "settings.rssPreview.remembered.taken": "追加済み",
  "settings.rssPreview.rule": "ルール {n}: {count}",
  "settings.rssPreview.run": "プレビューを実行",
  "settings.rssPreview.runAgain": "再実行",
  "settings.rssPreview.sub":
    "今フィードを読み込み、各アイテムに対して各ルールがどう働くかを表示します。何も追加されません。",
  "settings.rssPreview.summary":
    "{total, plural, other {# 件のアイテム}}、{would} 件が追加される見込みです。",
  "settings.rssPreview.title": "プレビュー",
  "settings.rssPreview.wouldAdd": "追加される見込み",
  "settings.rssRules.accepted":
    "承認されたアイテムに、フィード自体の設定の代わりに適用する内容です。変更しない項目は、そのままにしておくとフィードの設定が使われます。",
  "settings.rssRules.action": "操作",
  "settings.rssRules.addPaused": "ジョブを一時停止で追加",
  "settings.rssRules.addRule": "ルールを追加",
  "settings.rssRules.addTitle": "{name} にルールを追加",
  "settings.rssRules.added": "ルールを追加しました",
  "settings.rssRules.caption": "{name} のルール",
  "settings.rssRules.category": "カテゴリ",
  "settings.rssRules.category.feed": "フィードのカテゴリ",
  "settings.rssRules.categoryMatches": "カテゴリが一致",
  "settings.rssRules.categoryMatches.hint":
    "フィード自身のカテゴリです (例: TV > HD)。構文は同じです",
  "settings.rssRules.col.action": "操作",
  "settings.rssRules.col.actions": "操作",
  "settings.rssRules.col.drag": "ドラッグ",
  "settings.rssRules.col.gets": "適用内容",
  "settings.rssRules.col.matches": "アイテムが一致する条件",
  "settings.rssRules.default": "どの承認ルールにも該当しないアイテム",
  "settings.rssRules.defaultNoRules":
    "どの承認ルールにも該当しないアイテム。このフィードにはルールがないため、何も追加されません",
  "settings.rssRules.delete": "ルール {n} を削除",
  "settings.rssRules.deleteFailed": "ルールを削除できませんでした",
  "settings.rssRules.deleted": "ルール {n} を削除しました",
  "settings.rssRules.editTitle": "ルールを編集",
  "settings.rssRules.hoursError": "整数の時間を入力してください。",
  "settings.rssRules.ignore": "無視",
  "settings.rssRules.largest": "最大サイズ",
  "settings.rssRules.moveDown": "ルール {n} を下へ移動",
  "settings.rssRules.moveUp": "ルール {n} を上へ移動",
  "settings.rssRules.name": "名前 (任意)",
  "settings.rssRules.name.placeholder": "1080p のエピソード",
  "settings.rssRules.oldest": "最大経過時間 (時間)",
  "settings.rssRules.oldest.hint":
    "フィードに日付のないアイテムは条件を満たしません",
  "settings.rssRules.priority": "優先度",
  "settings.rssRules.priority.feed": "フィードの優先度",
  "settings.rssRules.reorderFailed": "ルールを並べ替えできませんでした",
  "settings.rssRules.saveFailed": "ルールを保存できませんでした",
  "settings.rssRules.saveRule": "ルールを保存",
  "settings.rssRules.saved": "ルールを保存しました",
  "settings.rssRules.sizeError":
    "500 MB や 2 GB のようにサイズを入力してください。",
  "settings.rssRules.smallest": "最小サイズ",
  "settings.rssRules.smallest.hint":
    "フィードにサイズのないアイテムは、サイズの条件を満たしません",
  "settings.rssRules.sub":
    "ルールは上から順に実行されます。最初に一致した承認ルールまたは拒否ルールが結果を決めます。必須ルールは、一致しないアイテムをスキップし、一致した場合は次のルールに進みます。どの承認ルールにも該当しないアイテムは無視されます。ドラッグして並べ替えられます。",
  "settings.rssRules.syntax":
    "値全体に一致するワイルドカード (* は任意の文字列、? は任意の 1 文字)、または re: に続けて、一部に一致する正規表現を指定します。大文字と小文字は区別しません",
  "settings.rssRules.title": "ルール · {name}",
  "settings.rssRules.titleMatches": "タイトルが一致",
  "settings.rssRules.what": "ルール",
  "settings.settings.backUpNow": "今すぐバックアップ",
  "settings.settings.backupFailed": "バックアップに失敗しました",
  "settings.settings.backupMade": "バックアップを作成しました",
  "settings.settings.backupMade.body":
    "{name} は「バックアップとインポート」の一覧にあります。",
  "settings.settings.eyebrow": "設定",
  "settings.settings.importIni": "sabnzbd.ini をインポート",
  "settings.settings.notBuilt": "このペインはまだ作成されていません。",
  "settings.settings.sub":
    "変更は保存すると反映されます。各セクションに影響範囲が表示されます",
  "settings.settings.title": "設定",
  "settings.notifLog.event.debridPremium": "debridのプレミアムが終了間近",
  "settings.notifLog.event.seedingGoal": "シード目標に到達しました",
  "settings.notifLog.event.killSwitch": "トレントのキルスイッチ",
  "settings.notifLog.event.sourceDown": "ソースの停止・復旧",
} satisfies Record<keyof typeof settingsB, string>;
