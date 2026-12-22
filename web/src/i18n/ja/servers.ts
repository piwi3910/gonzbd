import type { servers } from "../en/servers.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaServers = {
  "servers.page.eyebrow": "ソース",
  "servers.page.title": "サーバー",
  "servers.page.sub":
    "{servers, plural, other {# 台のサーバー}} · 許可される接続数 {conns} · チューナー{tuner, select, on {オン} other {オフ}} · 欠落した記事は優先度順にフォールバックサーバーで再試行します",
  "servers.page.import": "SABnzbd からインポート",
  "servers.page.testAll": "すべてテスト",
  "servers.page.add": "サーバーを追加",
  "servers.page.loading": "サーバーを読み込み中",
  "servers.page.empty.title": "サーバーはまだありません",
  "servers.page.empty.description":
    "ダウンロードを始めるには Usenet プロバイダーを追加してください。",
  "servers.page.error.delete": "{name} を削除できませんでした: {error}",
  "servers.page.error.deleteAccount":
    "アカウント {name} を削除できませんでした: {error}",
  "servers.page.error.change": "{name} を変更できませんでした: {error}",
  "servers.page.delete.server.title": "このサーバーを削除しますか？",
  "servers.page.delete.server.confirm": "サーバーを削除",
  "servers.page.delete.server.body":
    "を削除します。ダウンロード済みのジョブには影響しません。",
  "servers.page.delete.account.title": "このアカウントを削除しますか？",
  "servers.page.delete.account.confirm": "アカウントを削除",
  "servers.page.delete.account.bodyBefore": "アカウント",
  "servers.page.delete.account.bodyAfter":
    "を削除します。そのサーバーは残り、それぞれ独自の接続数制限を使用します。",
  "servers.serverCard.primary": "プライマリ",
  "servers.serverCard.fallback": "フォールバック",
  "servers.serverCard.noTls": "TLS なし",
  "servers.serverCard.priority": "優先度 {n}",
  "servers.serverCard.required": "必須",
  "servers.serverCard.optional": "任意",
  "servers.serverCard.group": "グループ {name}",
  "servers.serverCard.skipped": "スキップ中",
  "servers.serverCard.down": "停止中",
  "servers.replies.title": "サーバーの応答",
  "servers.replies.line": "エラー: {top} ×{count}（過去 1 時間）",
  "servers.replies.lineMore":
    "エラー: {top} ×{count}（過去 1 時間）、ほか {more, plural, other {# 件の応答}}",
  "servers.replies.details": "詳細",
  "servers.replies.hide": "非表示",
  "servers.replies.col.reply": "応答",
  "servers.replies.col.what": "意味",
  "servers.replies.col.hour": "過去 1 時間",
  "servers.replies.col.total": "起動後",
  "servers.replies.col.last": "最終確認",
  "servers.replies.erroring": "エラー",
  "servers.replies.kind.not_found": "見つからない",
  "servers.replies.kind.removed": "削除済み",
  "servers.replies.kind.error": "エラー",
  "servers.replies.kind.connection": "接続",
  "servers.replies.explain.400":
    "サーバーがシャットダウン中、または後で試すよう求めています（サービスが一時的に利用できません）。",
  "servers.replies.explain.411":
    "サーバーに記事がありません（そのようなニュースグループまたは記事は存在しません）。",
  "servers.replies.explain.423":
    "サーバーに記事がありません（その番号の記事は存在しません）。",
  "servers.replies.explain.430":
    "サーバーに記事がありません。期限切れか、受信されなかった可能性があります。",
  "servers.replies.explain.451":
    "法的な理由で削除されました。プロバイダーが記事を取り下げました（テイクダウン）。別のプロバイダーにはまだある可能性があります。",
  "servers.replies.explain.480":
    "サーバーが応答する前にログインを求めています。",
  "servers.replies.explain.481":
    "サーバーがユーザー名またはパスワードを拒否しました。",
  "servers.replies.explain.482":
    "ログインが拒否されました。アカウントがブロックされているか、認証の順序が正しくありません。",
  "servers.replies.explain.502":
    "サーバーが接続またはログインを拒否しました。アカウントの接続数が多すぎるか、アカウントが許可されていません。",
  "servers.replies.explain.503":
    "サーバーは現在処理できません（プログラムの不具合、または未対応の機能）。",
  "servers.replies.explain.other":
    "gonzbd が知らないコードでサーバーが応答しました。サーバー自身のテキストを表示しています。",
  "servers.replies.explain.timeout":
    "サーバーが時間内に応答しませんでした（タイムアウト）。",
  "servers.replies.explain.reset":
    "サーバーまたはネットワークによって接続がリセットまたは切断されました。",
  "servers.replies.explain.refused":
    "サーバーが接続を拒否しました。ホストとポートを確認してください。",
  "servers.replies.explain.tls":
    "セキュア（TLS）接続に失敗しました。証明書と TLS の設定を確認してください。",
  "servers.replies.explain.dns": "ホスト名を解決できませんでした。",
  "servers.replies.explain.eof": "サーバーが応答の途中で接続を閉じました。",
  "servers.serverCard.healthy": "正常",
  "servers.serverCard.enable": "{name} を有効にする",
  "servers.serverCard.speed": "速度",
  "servers.serverCard.latency": "レイテンシ p95",
  "servers.serverCard.ms": "{n} ms",
  "servers.serverCard.missing": "欠落",
  "servers.serverCard.recovered": "回復",
  "servers.serverCard.articles": "{n} 記事",
  "servers.serverCard.today": "今日",
  "servers.serverCard.connections": "接続",
  "servers.serverCard.connections.tuner": "接続 · チューナー: {word}",
  "servers.serverCard.connections.fallback": "接続 · 欠落した記事にのみ使用",
  "servers.serverCard.quotaUsed": "クォータを使い切りました。",
  "servers.serverCard.forecast": "{when} · 1 日 {rate} で残り {days} 日",
  "servers.serverCard.forecast.renews": "なくなる前に更新されます",
  "servers.serverCard.forecast.runsOut": "{date} になくなります",
  "servers.serverCard.test.aria": "{name} をテスト",
  "servers.serverCard.edit.aria": "{name} を編集",
  "servers.serverCard.tuningLog": "チューニングログ",
  "servers.serverCard.tuningLog.aria": "{name} のチューニングログ",
  "servers.serverCard.more": "{name} のその他の操作",
  "servers.serverCard.requiredNote":
    "必須サーバーです。応答するまでダウンロードは一時停止されます。",
  "servers.model.cost.block": "ブロックのコスト · {amount}",
  "servers.model.cost.blockFor": "ブロックのコスト · {size} で {amount}",
  "servers.model.cost.blockUsed": "{perGb} / GiB · 使用済み {used}",
  "servers.model.cost.monthly": "月額コスト · {amount}",
  "servers.model.cost.fullQuota": "クォータ全体で {perGb} / GiB",
  "servers.model.tuner.starting": "開始中",
  "servers.model.tuner.probing": "探索中",
  "servers.model.tuner.holding": "維持中",
  "servers.model.tuner.settled": "安定",
  "servers.model.tuner.idle": "処理待ち",
  "servers.model.tuner.pinned": "固定",
  "servers.model.tuner.at": "{word}（{n}）",
  "servers.model.decision.start": "開始",
  "servers.model.decision.cap": "上限",
  "servers.model.decision.pin": "固定",
  "servers.model.decision.auto": "自動",
  "servers.model.decision.grow": "増加",
  "servers.model.decision.shrink": "減少",
  "servers.model.decision.hold": "維持",
  "servers.model.down.retryNow": "今すぐ再試行しています。",
  "servers.model.down.retryIn": "{time} 後に再試行します。",
  "servers.model.down.failed": "接続に失敗しました",
  "servers.model.down.askedNow": "今すぐ再確認しています。",
  "servers.model.down.askedAt": "{at} に再確認します（{time} 後）。",
  "servers.model.down.skipped":
    "任意サーバーです。{failures, plural, other {# 回の失敗}}の後、{since} からスキップしています。{when}",
  "servers.model.down.body":
    "{failures, plural, other {# 回の失敗}}の後、{since} から停止しています。{retry} ユーザー名とパスワード、またはアカウントの有効期限を確認してください。",
  "servers.model.quota.block": "ブロッククォータ · リセットなし",
  "servers.model.quota": "クォータ",
  "servers.model.quota.period":
    "{period, select, daily {日次クォータ} weekly {週次クォータ} other {月次クォータ}}",
  "servers.model.quota.periodReset":
    "{period, select, daily {日次クォータ} weekly {週次クォータ} other {月次クォータ}} · リセット: {reset}",
  "servers.testAlert.dns": "サーバーが見つかりません",
  "servers.testAlert.tcp": "接続できませんでした",
  "servers.testAlert.proxy": "プロキシに失敗しました",
  "servers.testAlert.tls": "セキュア接続に失敗しました",
  "servers.testAlert.auth": "認証に失敗しました",
  "servers.testAlert.failed": "テストに失敗しました",
  "servers.testAlert.error": "テストを実行できませんでした",
  "servers.testAlert.testing": "接続をテスト中…",
  "servers.testAlert.connected": "接続しました",
  "servers.testAlert.connectedIn": "{ms} ms で接続しました",
  "servers.testAlert.pipelining.ok":
    "パイプライニング: 対応（使用した深さ: {depth}）。",
  "servers.testAlert.pipelining.no":
    "パイプライニング: 未対応（使用した深さ: {depth}）。",
  "servers.endpoints.pipeline.ok": "パイプライニングの深さ {depth}",
  "servers.endpoints.pipeline.lowered":
    "パイプライニング未対応: 設定 {configured} のうち深さ {depth}。{reason}",
  "servers.testAlert.noRetention": "サーバーが保持期間を報告していません。",
  "servers.testAlert.retention": "保持期間: {days, plural, other {# 日}}。",
  "servers.testAlert.used":
    "使用: {family}{address}{asSet, select, yes {（設定どおり）} other {}}",
  "servers.testAlert.familySet": "アドレスファミリーを {family} に設定しました",
  "servers.testAlert.proxyUsed": "SOCKS5 プロキシ {proxy} 経由",
  "servers.testAlert.noProxy": "プロキシなし",
  "servers.testAlert.certExpired": "証明書は {date} に期限切れになりました",
  "servers.testAlert.certValid": "証明書の有効期限: {date}",
  "servers.tunerCard.title": "チューナーの判断 · {name}",
  "servers.tunerCard.sub":
    "ヒステリシスを持たせて {seconds} 秒ごとに測定します。上書きすると接続数が固定されます",
  "servers.tunerCard.pinned.aria": "{name} の固定接続数",
  "servers.tunerCard.set": "設定",
  "servers.tunerCard.set.aria": "{name} をこの接続数に固定",
  "servers.tunerCard.mode.aria": "チューニングモード",
  "servers.tunerCard.mode.auto": "自動",
  "servers.tunerCard.mode.pin": "固定",
  "servers.tunerCard.error.range": "1 から {max} までの整数を入力してください",
  "servers.tunerCard.error.rangeNoCeiling":
    "1 から上限までの整数を入力してください",
  "servers.tunerCard.notRunning":
    "このサーバーでは適応チューニングが動作していません。",
  "servers.tunerCard.disabled":
    "このサーバーが無効の間、チューニングは一時停止します。",
  "servers.tunerCard.none": "チューニングの判断はまだありません。",
  "servers.tunerCard.table.aria": "{name} のチューニングの判断",
  "servers.tunerCard.col.time": "時刻",
  "servers.tunerCard.col.connections": "接続",
  "servers.tunerCard.col.decision": "判断",
  "servers.tunerCard.col.reason": "理由",
  "servers.tunerCard.col.goodput": "実効スループット",
  "servers.tunerCard.fewer": "表示を減らす",
  "servers.tunerCard.older": "さらに {count} 件の古い項目を表示",
  "servers.accountsCard.title": "共有アカウント",
  "servers.accountsCard.sub":
    "1 つのプロバイダーアカウントを共有するエントリーは、接続数の割り当てを分け合います",
  "servers.accountsCard.new": "新しいアカウント",
  "servers.accountsCard.none":
    "共有アカウントはありません。同じプロバイダーアカウントの 2 つのエントリーに同じ割り当てを与えるには、アカウントに追加してください。",
  "servers.accountsCard.meter": "{name} · {members}",
  "servers.accountsCard.noServers": "サーバーはまだありません",
  "servers.accountsCard.connections": "{used} / {max} 接続",
  "servers.accountsCard.edit": "アカウント {name} を編集",
  "servers.accountsCard.error.name": "アカウント名は必須です",
  "servers.accountsCard.error.max":
    "アカウントには 1 以上の共有接続数制限が必要です",
  "servers.accountsCard.name": "アカウント名",
  "servers.accountsCard.shared": "共有接続数",
  "servers.accountsCard.shared.hint": "すべてのエントリーの合計",
  "servers.accountsCard.members": "このアカウントのサーバー",
  "servers.accountsCard.addFirst": "先にサーバーを追加してください。",
  "servers.accountsCard.save": "アカウントを保存",
  "servers.form.error.host": "ホスト名は必須です",
  "servers.form.error.port": "ポートは 1 から 65535 の間で指定してください",
  "servers.form.error.maxConns": "接続数は 1 以上が必要です",
  "servers.form.error.pipelineDepth":
    "パイプラインの深さは 1 以上にしてください",
  "servers.form.error.priority": "優先度は整数で指定してください",
  "servers.form.error.retention": "保持期間は負の値にできません",
  "servers.form.error.providerGroup":
    "グループ名は 64 文字以内で指定してください",
  "servers.form.error.proxy":
    "socks5:// 形式のアドレスを指定してください（例: socks5://proxy.lan:1080）",
  "servers.form.error.accountName": "アカウント名は必須です",
  "servers.form.error.accountMax":
    "アカウントには 1 以上の共有接続数制限が必要です",
  "servers.form.error.costNegative": "コストは負の値にできません",
  "servers.form.error.currency":
    "通貨は USD のような 3 文字のコードで指定してください",
  "servers.form.error.quotaNegative": "クォータは負の値にできません",
  "servers.form.error.quotaPeriod":
    "クォータには日次、週次、月次のいずれかを選択してください",
  "servers.form.error.weekday": "曜日は日曜日から土曜日で指定してください",
  "servers.form.error.monthDay": "日は 1 から 28 の間で指定してください",
  "servers.serverForm.error.save": "サーバーを保存できませんでした",
  "servers.serverForm.edit": "{name} を編集",
  "servers.serverForm.description":
    "テストに合格した場合のみ保存されます（そのまま保存を選んだ場合を除く）",
  "servers.serverForm.saveChanges": "変更を保存",
  "servers.serverForm.saveServer": "サーバーを保存",
  "servers.serverForm.saveAnyway": "そのまま保存",
  "servers.serverForm.name": "表示名",
  "servers.serverForm.host": "ホスト",
  "servers.serverForm.port": "ポート",
  "servers.serverForm.tls": "証明書検証付き TLS",
  "servers.serverForm.username": "ユーザー名",
  "servers.serverForm.password": "パスワード",
  "servers.serverForm.password.stored":
    "パスワードは保存済みで、再表示はできません。置き換えるには新しいパスワードを入力してください。変更しなければそのまま保持されます。",
  "servers.serverForm.password.hint":
    "このサーバーに保存され、UI ではマスクされます。マスクは暗号化ではありません。",
  "servers.serverForm.password.show": "表示",
  "servers.serverForm.password.hide": "非表示",
  "servers.serverForm.maxConns": "最大接続数",
  "servers.serverForm.maxConns.hint":
    "上限値です。最適な接続数はチューナーが見つけます",
  "servers.serverForm.pipelineDepth": "パイプラインの深さ",
  "servers.serverForm.ipVersion": "アドレスファミリー",
  "servers.serverForm.ipVersion.hint":
    "自動ではシステムが優先する方を使用します。もう一方の経路に問題がある場合は、どちらかを選択してください",
  "servers.serverForm.ipVersion.auto": "自動",
  "servers.serverForm.ipVersion.v4": "IPv4 のみ",
  "servers.serverForm.ipVersion.v6": "IPv6 のみ",
  "servers.serverForm.proxy": "SOCKS5 プロキシ",
  "servers.serverForm.proxy.placeholder": "ニュースサーバーのプロキシを使用",
  "servers.serverForm.proxy.hint":
    "socks5://[user:password@]host:port。空欄の場合は、設定されていれば設定画面のニュースサーバー用プロキシを使用します。TLS はエンドツーエンドのままです",
  "servers.serverForm.role": "役割",
  "servers.serverForm.account": "プロバイダーアカウント",
  "servers.serverForm.account.hint":
    "同じアカウントの他のエントリーと割り当てを共有します",
  "servers.serverForm.account.own": "独自のアカウント",
  "servers.serverForm.account.new": "新しい共有アカウント…",
  "servers.serverForm.group": "プロバイダーグループ",
  "servers.serverForm.group.hint":
    "同じグループのエントリーは 1 つのプロバイダーとして扱われます。1 つが欠落と報告した記事は、他のエントリーには問い合わせません。同じ共有アカウントのエントリーはすでにグループ化されています。",
  "servers.serverForm.whenDown": "到達できないとき",
  "servers.serverForm.whenDown.hint":
    "必須にすると、再び応答するまでダウンロードを一時停止します。任意にすると、接続の失敗が続いた後、一定期間スキップします。",
  "servers.serverForm.whenDown.normal": "迂回する",
  "servers.serverForm.whenDown.required": "必須: ダウンロードを一時停止",
  "servers.serverForm.whenDown.optional": "任意: しばらくスキップ",
  "servers.serverForm.quota": "クォータ",
  "servers.serverForm.quota.placeholder": "クォータなし",
  "servers.serverForm.retention": "保持期間（日）",
  "servers.serverForm.retention.hint":
    "古い記事は他のサーバーの後でこのサーバーに問い合わせます。0 は不明または無制限を意味します",
  "servers.serverForm.skipRetention": "保持期間より古い記事をスキップ",
  "servers.serverForm.skipRetention.hint":
    "オフの場合、保持期間は順序の決定にのみ使われます。オンの場合、保持期間より古い記事はこのサーバーに問い合わせないため、成功しないリクエストは行われません。保持期間が 0 より大きい必要があります。",
  "servers.serverForm.quotaUnit": "クォータの単位",
  "servers.serverForm.quotaPeriod": "クォータの期間",
  "servers.serverForm.period.none": "クォータなし",
  "servers.serverForm.period.block": "ブロック（リセットなし）",
  "servers.serverForm.period.daily": "日次",
  "servers.serverForm.period.weekly": "週次",
  "servers.serverForm.period.monthly": "月次",
  "servers.serverForm.resetsOn": "リセット日",
  "servers.serverForm.resetsDay": "リセットする日（毎月）",
  "servers.serverForm.resetsDay.hint": "1 から 28",
  "servers.serverForm.priority": "優先度",
  "servers.serverForm.priority.hint": "番号が小さいほど先に試します",
  "servers.serverForm.cost": "コスト",
  "servers.serverForm.cost.placeholder": "コストなし",
  "servers.serverForm.currency": "通貨",
  "servers.serverForm.costPer": "コストの扱い",
  "servers.serverForm.costPer.block": "クォータ分を一度だけ支払い",
  "servers.serverForm.costPer.month": "毎月支払い",
  "servers.endpoints.primaryLabel": "このアドレスのラベル",
  "servers.endpoints.label": "ラベル",
  "servers.endpoints.label.hint":
    "例: US、EU。統計ではアドレスの横に表示されます",
  "servers.endpoints.row": "代替アドレス {n}",
  "servers.endpoints.add": "代替アドレスを追加",
  "servers.endpoints.hint":
    "同じアカウントの別のホスト名またはポート（別のリージョンなど）です。このアドレスが失敗するか性能が悪いときに、同じ接続数制限の範囲内で使用します",
  "servers.endpoints.makePrimary": "プライマリにする",
  "servers.endpoints.makePrimary.aria": "プライマリにする: 代替アドレス {n}",
  "servers.endpoints.moveUp": "代替アドレス {n} を上へ移動",
  "servers.endpoints.moveDown": "代替アドレス {n} を下へ移動",
  "servers.endpoints.remove": "代替アドレス {n} を削除",
  "servers.endpoints.mode": "アドレスの使い方",
  "servers.endpoints.mode.failover": "フェイルオーバー",
  "servers.endpoints.mode.failover.hint":
    "すべての接続は最初の正常なアドレスを使用します。それが失敗するか明らかに性能が落ちると、接続は次のアドレスに移り、最初のアドレスがしばらくプローブに応答すれば元に戻ります",
  "servers.endpoints.mode.balance": "負荷分散",
  "servers.endpoints.mode.balance.hint":
    "接続は、各アドレスの転送量とエラーの頻度に応じて、正常なアドレスに分散されます。異常なアドレスには、プローブが成功するまで接続が割り当てられません",
  "servers.endpoints.tuning": "チューニングによるアドレスの並べ替えを許可",
  "servers.endpoints.tuning.hint":
    "代替アドレスが最初のアドレスより安定している状態が続くか、転送速度が明らかに高い場合、チューニングがそれを先頭に移動し、理由を記録します。元に戻すこともでき、その場合は現在の順序が維持されます",
  "servers.endpoints.spools": "アドレスごとに保持する記事が異なる",
  "servers.endpoints.spools.hint":
    "同じプロバイダーのリージョン間ではオフにします。1 つのアドレスが欠落と答えた記事は、他のアドレスには問い合わせません。別々のストアである場合はオンにしてください",
  "servers.endpoints.ceiling":
    "接続数制限とアカウントの共有制限は、接続がアドレス間を移動している間も含め、すべてのアドレスの合計に対して適用されます",
  "servers.endpoints.state.down": "停止中",
  "servers.endpoints.state.using": "使用中",
  "servers.endpoints.state.balancing": "ローテーション中",
  "servers.endpoints.state.standby": "待機中",
  "servers.endpoints.weight": "割合 {pct}",
  "servers.endpoints.downSince":
    "{since} から停止中: {error}。次のプローブ: {next}、{ok} 回連続で成功",
  "servers.endpoints.fig.connections": "接続",
  "servers.endpoints.fig.data": "データ",
  "servers.endpoints.fig.articles": "記事",
  "servers.endpoints.fig.answers":
    "見つかった {ok}、欠落 {missing}、失敗 {failed}",
  "servers.endpoints.fig.articles.title": "応答の {pct} が欠落でした",
  "servers.endpoints.fig.latency": "レイテンシ p95",
  "servers.endpoints.stats.aria": "{name} のアドレス",
  "servers.endpoints.stats.failover": "アドレス、フェイルオーバー",
  "servers.endpoints.stats.balance": "アドレス、負荷分散",
  "servers.serverCard.endpoints.failover": "{n} アドレス、フェイルオーバー",
  "servers.serverCard.endpoints.balance": "{n} アドレス、負荷分散",
  "servers.form.error.endpointLabel": "ラベルは 32 文字以内で指定してください",
  "servers.form.error.endpointTwice": "このアドレスは 2 回記載されています",
  "servers.replies.col.endpoint": "アドレス",
  "servers.testAlert.endpoints.allOk": "{n} 件のアドレスすべてに接続できます",
  "servers.testAlert.endpoints.failed":
    "{n} 件中 {bad} 件のアドレスに接続できません",
  "servers.testAlert.endpoints.row.ok": "{ms} ms で接続、{tls}。{message}",
  "servers.testAlert.endpoints.noTls": "TLS なし",
  "servers.endpointTuner.title": "{name} のアドレス順序",
  "servers.endpointTuner.sub":
    "チューニングは、アドレスが最初のアドレスより少なくとも 15 分間（3 サンプル）安定して優れている場合にのみ、先頭へ移動します（エラーが少ない、より安定している、または転送速度が明らかに高い）。移動ごとにその数値が記録されます",
  "servers.endpointTuner.none":
    "チューニングはアドレスの順序を変更していません",
  "servers.endpointTuner.locked":
    "順序はロックされています。チューニングは現在の順序を変更しません",
  "servers.endpointTuner.table.aria": "{name} のアドレス順序の変更",
  "servers.endpointTuner.col.order": "新しい順序",
  "servers.endpointTuner.figure":
    "{name}: リクエスト {requests}、エラー {errors}、接続あたり {speed}、停止 {downs} 回",
  "servers.endpointTuner.undone": "元に戻しました",
  "servers.endpointTuner.undo": "元に戻す",
  "servers.endpointTuner.undo.aria":
    "{name} のアドレスの直近の並べ替えを元に戻す",
  "servers.hours.title": "{name} のプロバイダー時間帯",
  "servers.hours.sub":
    "gonzbd は、過去 4 週間の各曜日と時間帯を、そのサーバーの他の時間帯と比較します。曜日と時間帯はスケジュールのタイムゾーン（{zone}）です",
  "servers.hours.server": "サーバー",
  "servers.hours.mode.label": "{name} のプロバイダー時間帯",
  "servers.hours.mode.off": "オフ",
  "servers.hours.mode.suggest": "提案のみ",
  "servers.hours.mode.apply": "適用",
  "servers.hours.mode.hint.off":
    "オフ: このサーバーの時間帯は確認せず、何も変更しません",
  "servers.hours.mode.hint.suggest":
    "提案のみ: 悪い時間帯をここに表示し、何も変更しません",
  "servers.hours.mode.hint.apply":
    "適用: 悪い時間帯には、このサーバーの新しい記事に対する優先度を下げ、他のサーバーを先に使用します。変更はすべて記録され、元に戻せます",
  "servers.hours.hold": "悪い時間帯はこのサーバーを保留する",
  "servers.hours.hold.hint":
    "優先度を下げるだけでなく保留します。保留中のサーバーも、他のどのサーバーにもない記事には問い合わせます。代わりを務められるサーバーがない場合は保留されません",
  "servers.hours.notEnough.title": "データがまだ不足しています",
  "servers.hours.notEnough.body":
    "これまでの履歴は {days} 日分です。何かを印付けするには、約 3 週間分と、それぞれ 3 回以上観測された 6 つ以上の曜日と時間帯が必要です",
  "servers.hours.now.none":
    "{day} {hour} は、このサーバーにとって悪い時間帯ではありません",
  "servers.hours.now.lowered":
    "{day} {hour} は悪い時間帯です。終了するまでこのサーバーの優先度が下がります",
  "servers.hours.now.held":
    "{day} {hour} は悪い時間帯です。終了するまでこのサーバーは保留されます",
  "servers.hours.now.wouldLower":
    "{day} {hour} は悪い時間帯です。適用にすると、このサーバーの優先度が下がります",
  "servers.hours.now.wouldHold":
    "{day} {hour} は悪い時間帯です。適用にすると、このサーバーは保留されます",
  "servers.hours.now.blocked":
    "{day} {hour} は悪い時間帯ですが、何も変更されません。この時間帯に代わりを務められるサーバーがありません",
  "servers.hours.grid.region": "{name} の曜日と時間帯のマップ",
  "servers.hours.grid.aria":
    "{name} のプロバイダー時間帯、{zone} の曜日と時間帯。矢印キーで移動し、Enter で時間帯を選択します",
  "servers.hours.corner": "曜日と時間帯",
  "servers.hours.legend.aria": "セルの意味",
  "servers.hours.kind.none": "データなし",
  "servers.hours.kind.ok": "正常",
  "servers.hours.kind.slow": "低速",
  "servers.hours.kind.failing": "失敗",
  "servers.hours.kind.both": "低速かつ失敗",
  "servers.hours.glyph.slow": "低",
  "servers.hours.glyph.failing": "失",
  "servers.hours.glyph.both": "低失",
  "servers.hours.cell.detail":
    "{speed}（通常は {typical}）、記事の {failed} が失敗、観測 {n} 回",
  "servers.hours.cell.aria": "{day} {hour}: {state}。{detail}",
  "servers.hours.detail.none":
    "数値を見るには、マップで時間帯を選択してください",
  "servers.hours.detail.title": "{day}、{from} から {to}",
  "servers.hours.detail.noData":
    "過去 4 週間で、この時間帯にサーバーが配信した量が少なすぎて、判断できません",
  "servers.hours.detail.speed": "転送中の速度",
  "servers.hours.detail.fail": "失敗した記事",
  "servers.hours.detail.obs": "観測回数",
  "servers.hours.detail.vs": "{value}（通常は {typical}）",
  "servers.hours.detail.obsValue": "4 週間で {n} 回",
  "servers.hours.detail.fine":
    "印なし: この時間帯はサーバーの他の時間帯に近い値です",
  "servers.hours.rule.button": "スケジューラのルールにする",
  "servers.hours.rule.aria":
    "スケジューラのルールにする: {name} の {day}、{from} から {to}",
  "servers.hours.rule.hint":
    "{day}、{from} から {to} にサーバーをオフにするルールを追加します",
  "servers.hours.rule.added":
    "スケジューラのルール「{name}」を追加しました。設定のスケジュールで編集または削除できます",
  "servers.hours.marked.title": "悪いと印付けされた時間帯",
  "servers.hours.marked.none":
    "このサーバーで明らかに悪いと印付けされた曜日と時間帯はありません",
  "servers.hours.marked.aria": "{name} で悪いと印付けされた時間帯",
  "servers.hours.col.when": "曜日と時間帯",
  "servers.hours.col.kind": "種類",
  "servers.hours.col.change": "変更",
  "servers.hours.log.title": "チューニングによる変更",
  "servers.hours.log.none":
    "チューニングはこのサーバーの時間帯について何も変更していません",
  "servers.hours.log.aria": "{name} のプロバイダー時間帯の変更",
  "servers.hours.change.lower": "優先度を下げた",
  "servers.hours.change.hold": "保留",
  "servers.hours.change.restore": "終了",
  "servers.hours.undone": "元に戻しました",
  "servers.hours.undo": "元に戻す",
  "servers.hours.undo.aria":
    "{name} のプロバイダー時間帯の変更を元に戻す。サーバーは提案のみになります",
} satisfies Record<keyof typeof servers, string>;
