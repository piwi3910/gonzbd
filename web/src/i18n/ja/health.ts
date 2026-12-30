import type { health } from "../en/health.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaHealth = {
  "shell.update.title": "アップデートがあります",
  "shell.update.reload": "再読み込み",
  "shell.update.body":
    "Gonzo の新しいバージョンが利用可能です。再読み込みすると反映されます。ダウンロードは継続されます。",
  "settings.appSection.install.installed":
    "Gonzo はこのデバイスにインストール済みです",
  "settings.appSection.install.ios":
    "Safari で共有をタップし、「ホーム画面に追加」を選択してください",
  "settings.appSection.install.prompt":
    "Gonzo をこのデバイスのアプリとして、専用ウィンドウで追加します",
  "settings.appSection.installButton": "アプリをインストール",
  "settings.appSection.install.started": "Gonzo をインストールしています",
  "settings.appSection.install.failed": "アプリをインストールできませんでした",
  "diagnostics.health.title": "システムの正常性",
  "diagnostics.health.sub":
    "競合する設定、データが露出する設定、ダウンロードを妨げる設定",
  "diagnostics.health.attention": "要確認 {count} 件",
  "diagnostics.health.ok": "問題なし",
  "diagnostics.health.checked": "ディスクとクロックを{ago}にチェックしました",
  "diagnostics.health.recheck": "再チェック",
  "diagnostics.health.checking": "チェック中…",
  "diagnostics.health.findings.aria": "検出事項",
  "diagnostics.health.nothing": "対処は不要です。確認した項目: {checks}。",
  "diagnostics.health.fine": "問題なし: {checks}。",
  "diagnostics.health.pending":
    "ディスクとクロックのチェックはまだ実行されていません。起動後数秒以内に完了します。",
  "diagnostics.health.badge": "{count, plural, other {正常性の問題 # 件}}",
  "diagnostics.health.badge.title": "診断でシステムの正常性チェックを開く",
  "diagnostics.health.severity.info": "注意",
  "diagnostics.health.severity.warning": "警告",
  "diagnostics.health.severity.error": "エラー",
  "diagnostics.health.check.servers": "サーバー",
  "diagnostics.health.check.servers_tls": "サーバーの暗号化",
  "diagnostics.health.check.servers_setup": "サーバーの設定",
  "diagnostics.health.check.folders_writable": "フォルダーの書き込み可否",
  "diagnostics.health.check.folders_distinct": "フォルダーの重複なし",
  "diagnostics.health.check.disk_speed": "ディスクの書き込み速度",
  "diagnostics.health.check.folders_filesystem": "公開用の単一ファイルシステム",
  "diagnostics.health.check.hardlinks_filesystem": "ハードリンク",
  "diagnostics.health.check.connections_for_line": "回線に対する接続数",
  "diagnostics.health.check.clock": "クロック",
  "diagnostics.health.check.tls_verify": "証明書の確認",
  "diagnostics.health.check.destinations_tls": "バックアップ先の証明書チェック",
  "diagnostics.health.fix.servers": "サーバーを開く",
  "diagnostics.health.fix.storage": "ストレージ設定を開く",
  "diagnostics.health.fix.pp": "後処理の設定を開く",
  "diagnostics.health.fix.backup": "バックアップ先を開く",
  "diagnostics.health.fix.general": "一般設定を開く",
  "diagnostics.health.fix.network": "ネットワーク設定を開く",
  "diagnostics.health.fix.speed": "サーバーの速度テストを実行",
  "diagnostics.health.folder.incomplete": "未完了フォルダー",
  "diagnostics.health.folder.complete": "完了フォルダー",
  "diagnostics.health.folder.temp": "一時フォルダー",
  "diagnostics.health.folderAt": "{folder} ({path})",
  "diagnostics.health.folderPair": "{a} と {b}",
  "diagnostics.health.folderError": "{folder}: {error}",
  "diagnostics.health.connections": "{count, plural, other {# 接続}}",
  "diagnostics.health.servers_none.title": "サーバーが設定されていません",
  "diagnostics.health.servers_none.detail":
    "ニュースサーバーがないと何もダウンロードできません。Usenet プロバイダーのサーバーを追加してください。",
  "diagnostics.health.servers_all_off.title": "有効なサーバーがありません",
  "diagnostics.health.servers_all_off.detail":
    "すべてのサーバーが無効、または接続数が 0 のため、キュー内のジョブをダウンロードできません。",
  "diagnostics.health.servers_only_fallback.title":
    "有効なのはフォールバックサーバーのみです",
  "diagnostics.health.servers_only_fallback.detail":
    "フォールバックサーバーには、プライマリサーバーが提供できなかった記事のみ問い合わせます。プライマリサーバーを有効にするか、追加してください。",
  "diagnostics.health.servers_no_tls.title":
    "TLS を使用していないサーバーがあります",
  "diagnostics.health.servers_no_tls.detail":
    "{names} ({count, plural, other {# 件}}) は TLS なしで接続しているため、ユーザー名、パスワード、すべての記事が暗号化されずにネットワークを流れます。TLS を有効にし、プロバイダーの TLS ポート (多くは 563) を使用してください。",
  "diagnostics.health.server_no_username.title":
    "ユーザー名のないサーバーがあります",
  "diagnostics.health.server_no_username.detail":
    "{names} ({count, plural, other {# 件}}) にはユーザー名がありません。ほとんどのプロバイダーで必須であり、ないと通常は接続に失敗します。",
  "diagnostics.health.server_few_connections.title":
    "接続数の少ないサーバーがあります",
  "diagnostics.health.server_few_connections.detail":
    "{names} ({count, plural, other {# 件}}) の許可接続数が {limit} 未満です。契約の接続数が少ない場合は問題ありませんが、多い場合は回線を使い切れるよう引き上げてください。上限は目標値ではなく、実際に使う数は Gonzo が決定します。",
  "diagnostics.health.server_low_retention.title":
    "保持期間の短いサーバーがあります",
  "diagnostics.health.server_low_retention.detail":
    "{names} ({count, plural, other {# 件}}) の保持期間が {days} 日未満に設定されています。スキップが有効でない限り、この値はサーバーの順序付けにのみ使われますが、古い投稿は存在する可能性が低くなります。",
  "diagnostics.health.backup_no_verify.title":
    "証明書を検証しないバックアップ先があります",
  "diagnostics.health.backup_no_verify.detail":
    "{names} ({count, plural, other {# 件}}) はどの証明書も受け入れるため、経路上の第三者が、送信されたバックアップを読み取ったり差し替えたりできます。証明書のフィンガープリントを固定するか、システムが信頼する証明書を使用して、検証を再び有効にしてください。",
  "diagnostics.health.tls_verify_off.title": "証明書の検証がオフです",
  "diagnostics.health.tls_verify_off.detail":
    "{names} では証明書を検証していません (設定、ネットワーク)。経路上の第三者がこれらの呼び出しを読み取ったり差し替えたりできます。接続先の証明書を固定するか信頼できる証明書を導入して、検証を再びオンにしてください。",
  "diagnostics.health.folders_overlap.title": "フォルダーが重複しています",
  "diagnostics.health.folders_overlap.detail":
    "{pairs}: 同じフォルダーか、一方がもう一方の内側にあります。一方のクリーンアップがもう一方のファイルに及ぶ可能性があるため、それぞれ別のフォルダーにしてください。",
  "diagnostics.health.folder_unwritable.title":
    "書き込みできないフォルダーがあります",
  "diagnostics.health.folder_unwritable.detail":
    "{items}。そこではジョブのダウンロードも公開もできません。フォルダーが存在することと、Gonzo のユーザーが書き込めることを確認してください。",
  "diagnostics.health.folder_very_slow.title":
    "{folder}の書き込みが非常に遅くなっています",
  "diagnostics.health.folder_very_slow.detail":
    "{path} への短い同期書き込みの速度は {rate} でした。ダウンロードはこれより速く書き込めません。フォルダーをローカルディスクまたは SSD に変更してください。ネットワーク共有や SD カードが原因であることが多いです。",
  "diagnostics.health.folder_slow.title":
    "{folder}の書き込みが遅くなっています",
  "diagnostics.health.folder_slow.detail":
    "{path} への短い同期書き込みの速度は {rate} でした。ダウンロードが回線速度を下回る場合は、診断ページでディスクテストを実行してください。",
  "diagnostics.health.folder_slow.detailLine":
    "{path} への短い同期書き込みの速度は {rate} で、計測した回線速度は {line} です。ダウンロードが回線速度を下回る場合は、診断ページでディスクテストを実行してください。",
  "diagnostics.health.folders_split_filesystem.title":
    "未完了フォルダーと完了フォルダーが別のファイルシステムにあります",
  "diagnostics.health.folders_split_filesystem.detail":
    "完了したジョブをリネームで所定の場所に移動できません。Gonzo はコピーし、コピーを検証してから公開するため、余分な時間と、ジョブ 1 件分ほどの追加の空き容量が必要です。リネームで公開するには、両方のフォルダーを同じファイルシステムに置いてください。",
  "diagnostics.health.hardlinks_split_filesystem.title":
    "ハードリンクが有効ですが、フォルダーが別のファイルシステムにあります",
  "diagnostics.health.hardlinks_split_filesystem.detail":
    "検証済みファイルを出力フォルダーにハードリンクするには、両方のフォルダーが同じファイルシステムにある必要があるため、この設定は効果がありません ({error})。フォルダーを同じファイルシステムに置くか、ハードリンクを無効にしてください。",
  "diagnostics.health.connections_too_few.title":
    "回線速度に対して接続数が不足しています",
  "diagnostics.health.connections_too_few.detail":
    "計測した回線速度は {line} です。許可接続数 {total}、{basis}という条件では、回線を使い切るのに約 {need} 接続が必要です。プロバイダーが許可するなら接続数を増やすか、ダウンロードが回線速度を下回ることを許容してください。",
  "diagnostics.health.connections_too_few.assumed":
    "1 接続あたり約 {rate} と仮定した場合 (仮定値です。サーバーの速度テストで実測できます)",
  "diagnostics.health.connections_too_few.measured":
    "サーバーテストで 1 接続あたり約 {rate} を計測した場合",
  "diagnostics.health.clock_unknown.title": "クロックを比較できませんでした",
  "diagnostics.health.clock_unknown.detail":
    "時刻を返したサーバーや Web アドレスがなかったため ({error})、クロックをチェックしませんでした。",
  "diagnostics.health.clock_off.title": "クロックがずれています",
  "diagnostics.health.clock_far_off.title": "クロックが大きくずれています",
  "diagnostics.health.clock.detailAhead":
    "このマシンのクロックは {source} より {offset} 進んでいます。証明書、スケジュール、RSS 項目の日付に影響します。ホストで時刻同期 (NTP) を設定してください。",
  "diagnostics.health.clock.detailBehind":
    "このマシンのクロックは {source} より {offset} 遅れています。証明書、スケジュール、RSS 項目の日付に影響します。ホストで時刻同期 (NTP) を設定してください。",
  "diagnostics.speed.title": "速度テスト",
  "diagnostics.speed.sub":
    "サーバー、ディスク、ネットワークを必要に応じて計測します。テストは 1 つずつ実行され、それぞれ時間とバイト数に上限があり、キャンセルもできます。",
  "diagnostics.speed.running": "実行中",
  "diagnostics.speed.idle": "待機中",
  "diagnostics.speed.cancel": "テストをキャンセル",
  "diagnostics.speed.pause": "テスト中はダウンロードを一時停止",
  "diagnostics.speed.pause.hint":
    "テストが終わるとダウンロードが再開します。オフの場合は何も停止されず、結果には実行中のダウンロードの使用分が含まれます。",
  "diagnostics.speed.running.server": "サーバーから記事をダウンロード中…",
  "diagnostics.speed.running.disk": "フォルダーに書き込み中…",
  "diagnostics.speed.running.network": "テストファイルをダウンロード中…",
  "diagnostics.speed.running.serverPaused":
    "サーバーから記事をダウンロード中 (ダウンロードを一時停止中)…",
  "diagnostics.speed.running.diskPaused":
    "フォルダーに書き込み中 (ダウンロードを一時停止中)…",
  "diagnostics.speed.running.networkPaused":
    "テストファイルをダウンロード中 (ダウンロードを一時停止中)…",
  "diagnostics.speed.server.title": "ニュースサーバー",
  "diagnostics.speed.server.note":
    "接続テストと同様に接続した後、最近のジョブの記事を最大 40 件、最大 4 接続で、最長 10 秒間ダウンロードします。",
  "diagnostics.speed.server.pick": "サーバー",
  "diagnostics.speed.server.off": "{name} (オフ)",
  "diagnostics.speed.server.test": "サーバーをテスト",
  "diagnostics.speed.disk.title": "ディスク",
  "diagnostics.speed.disk.note":
    "未完了フォルダーと完了フォルダーに、最大 32 MB の一時ファイルを書き込んで同期し、その後削除します。",
  "diagnostics.speed.disk.test": "ディスクをテスト",
  "diagnostics.speed.network.title": "ネットワーク",
  "diagnostics.speed.network.note":
    "送信プロキシ経由で、公開されているテストファイルを最大 64 MB ダウンロードします。このテストを省略するには、アドレスを空にしてください。",
  "diagnostics.speed.network.url": "テストファイルのアドレス",
  "diagnostics.speed.network.url.none":
    "アドレスが設定されていないため、ネットワークテストは省略されます。",
  "diagnostics.speed.network.test": "ネットワークをテスト",
  "diagnostics.speed.network.skipped":
    "テストファイルのアドレスが設定されていないため、ネットワークテストを省略しました。ダウンロードするファイルのアドレスを入力するか、このテストを行わないでください。",
  "diagnostics.speed.state.done": "完了",
  "diagnostics.speed.state.failed": "失敗",
  "diagnostics.speed.state.cancelled": "キャンセル",
  "diagnostics.speed.state.skipped": "省略",
  "diagnostics.speed.state.ago": "{state} {ago}",
  "diagnostics.speed.state.paused": "{state} (ダウンロードを一時停止)",
  "diagnostics.speed.kv.download": "ダウンロード",
  "diagnostics.speed.kv.perConnection": "1 接続あたり ({count})",
  "diagnostics.speed.kv.articles": "記事",
  "diagnostics.speed.kv.articlesValue": "{seconds}で {articles} 件、{size}",
  "diagnostics.speed.kv.articlesMissing":
    "{seconds}で {articles} 件、{size}、{missing} 件欠落",
  "diagnostics.speed.kv.connect": "接続とログイン",
  "diagnostics.speed.kv.write": "書き込み、{folder}",
  "diagnostics.speed.kv.writeError": "書き込めません: {error}",
  "diagnostics.speed.kv.writeValue": "{rate}、同期 {ms} ms",
  "diagnostics.speed.kv.firstByte": "最初のバイト",
  "diagnostics.speed.kv.firstByteValue": "{ms} ms",
  "diagnostics.speed.kv.firstByteProxy": "{ms} ms ({proxy} 経由)",
  "diagnostics.speed.kv.transferred": "転送量",
  "diagnostics.speed.kv.transferredValue": "{seconds}で {size}",
  "diagnostics.speed.kv.transferredCapped": "{seconds}で {size} (上限で停止)",
  "diagnostics.speed.seconds": "{seconds} 秒",
  "diagnostics.speed.running.http": "アドレスを取得中…",
  "diagnostics.speed.running.httpPaused":
    "アドレスを取得中（ダウンロードは一時停止中）…",
  "diagnostics.speed.running.remote": "リモートソースから読み込み中…",
  "diagnostics.speed.running.remotePaused":
    "リモートソースから読み込み中（ダウンロードは一時停止中）…",
  "diagnostics.speed.http.title": "Webアドレス",
  "diagnostics.speed.http.note":
    "入力したアドレスを、Webダウンロードと同じ方法（そのプロキシ、アドレスのルール、保存済みのログイン）で取得します。15秒間に最大64 MBを読み込み、何も書き込まず、統計にも計上されません。アドレスが自動で選ばれることはありません。",
  "diagnostics.speed.http.url": "取得するアドレス",
  "diagnostics.speed.http.test": "アドレスをテスト",
  "diagnostics.speed.remote.title": "リモートソース",
  "diagnostics.speed.remote.note":
    "ソースのフォルダー内で最大のファイルを、ソースの転送枠を1つ使って、15秒間に最大64 MB読み込みます。何も書き込まず、統計にも計上されません。",
  "diagnostics.speed.remote.none": "リモートソースが設定されていません。",
  "diagnostics.speed.remote.pick": "リモートソース",
  "diagnostics.speed.remote.test": "ソースをテスト",
  "diagnostics.speed.unsupported":
    "DebridサービスとBitTorrentには速度テストがありません。信頼できる数値を得るには、ご自身で選んだファイルまたはスウォームが必要です。",
  "diagnostics.speed.kv.target": "テスト対象",
  "diagnostics.speed.note.no_articles":
    "ダウンロードできる記事がなかったため、接続時間のみを計測しました。",
  "diagnostics.speed.note.no_job":
    "履歴に記事を含むジョブがまだないため、接続時間のみを計測しました。ジョブを追加してもう一度テストしてください。",
  "diagnostics.speed.code.not_supported":
    "{protocol} の速度テストはありません。",
  "diagnostics.speed.code.target_required": "テスト対象を選んでください。",
  "diagnostics.speed.code.target_invalid":
    "アドレスは http または https である必要があります。",
  "diagnostics.speed.code.no_such_target":
    "そのサーバーまたはソースはもう存在しません。",
  "diagnostics.speed.code.invalid": "このリクエストは実行できません。",
  "diagnostics.speed.code.busy":
    "速度テストはすでに実行中です。終了を待つか、キャンセルしてください。",
  "diagnostics.speed.code.slots_busy":
    "ダウンロードがこのプロトコルで許可されている接続をすべて使用しているため、テストは実行されませんでした。ダウンロードが終わってからもう一度お試しください。",
  "diagnostics.speed.code.unavailable": "このテストは利用できません。",
  "diagnostics.speed.code.connect_failed": "接続できませんでした: {reason}。",
  "diagnostics.speed.code.no_articles":
    "記事をダウンロードできませんでした: {reason}。",
  "diagnostics.speed.code.fetch_failed": "取得に失敗しました: {reason}。",
  "diagnostics.speed.code.http_status": "サーバーが {status} を返しました。",
  "diagnostics.speed.code.empty": "何も受信しませんでした。",
  "diagnostics.speed.code.no_file":
    "リモートソースに読み込めるファイルがありません。",
  "diagnostics.speed.code.failed": "テストに失敗しました。",
  "diagnostics.speed.reason.timeout": "接続がタイムアウトしました",
  "diagnostics.speed.reason.dns_failed": "ホスト名が見つかりませんでした",
  "diagnostics.speed.reason.connection_refused": "接続が拒否されました",
  "diagnostics.speed.reason.tls_failed": "セキュア接続に失敗しました",
  "diagnostics.speed.reason.connection_lost": "接続が切断されました",
  "diagnostics.speed.reason.auth_failed": "ログインが拒否されました",
  "diagnostics.speed.reason.blocked_address":
    "プライベートアドレスはブロックされています（Webダウンロードの設定を参照）",
  "diagnostics.speed.reason.articles_missing":
    "サーバーに記事がもう残っていません",
  "diagnostics.speed.reason.failed": "エラーが発生しました",
} satisfies Record<keyof typeof health, string>;
