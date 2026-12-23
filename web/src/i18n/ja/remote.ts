import type { remote } from "../en/remote.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaRemote = {
  "settings.remoteSources.title": "リモートソース",
  "settings.remoteSources.description":
    "FTP、FTPS、SFTP、WebDAV、S3 でファイルやフォルダーをダウンロードするサーバーです。認証情報はここではマスク表示で、暗号化ではなく、バックアップでは封印されます。",
  "settings.remoteSources.add": "ソースを追加",
  "settings.remoteSources.empty": "リモートソースはまだありません。",
  "settings.remoteSources.what": "リモートソース",
  "settings.remoteSources.col.source": "ソース",
  "settings.remoteSources.col.type": "種類",
  "settings.remoteSources.col.actions": "操作",
  "settings.remoteSources.edit": "{name} を編集",
  "settings.remoteSources.remove": "{name} を削除",
  "settings.remoteSources.removeTitle": "{name} を削除しますか？",
  "settings.remoteSources.removeBody":
    "ソースは、監視フォルダーが記憶していた内容とともに忘れられます。サーバー上のものには一切触れません。このソースを使うダウンロードは、再度追加するまで失敗します。",
  "settings.remoteSources.removeButton": "ソースを削除",
  "settings.remoteSources.removed": "リモートソースを削除しました",
  "settings.remoteSources.couldNotRemove": "ソースを削除できませんでした",
  "settings.remoteSources.addTitle": "リモートソースを追加",
  "settings.remoteSources.editTitle": "リモートソースを編集 · {name}",
  "settings.remoteSources.added": "リモートソースを追加しました",
  "settings.remoteSources.saved": "リモートソースを保存しました",
  "settings.remoteSources.couldNotSave": "リモートソースを保存できませんでした",
  "settings.remoteSources.err.name": "ソースに名前を付けてください。",
  "settings.remoteSources.root": "開始フォルダー",
  "settings.remoteSources.root.hint":
    "ダウンロードのパスはここから始まります。空欄はログインフォルダーです。",
  "settings.remoteSources.prefix.hint":
    "ダウンロードのパスはこのキー接頭辞の下から始まります。",
  "settings.remoteSources.parallel": "並列転送数",
  "settings.remoteSources.parallel.hint":
    "このサーバーに同時に開く数で、すべてのダウンロードの合計です（1 から 8）。",
  "settings.remoteSources.parallel.error":
    "1 から 8 の整数を入力してください。",
  "settings.remoteSources.watch.enable": "フォルダーを監視",
  "settings.remoteSources.watch.enable.hint":
    "フォルダー内の新しい項目はそれぞれダウンロードになります。サイズと時刻が 2 回連続のチェックで同じだった項目だけが対象になるので、書き込み中のファイルには手を付けません。",
  "settings.remoteSources.watch.path": "監視するフォルダー",
  "settings.remoteSources.watch.path.hint":
    "開始フォルダーからの相対パス。空欄は開始フォルダー自体です。",
  "settings.remoteSources.watch.category": "カテゴリ",
  "settings.remoteSources.watch.interval": "確認間隔（秒）",
  "settings.remoteSources.watch.interval.error":
    "10 から 86400 の整数を入力してください。",
  "settings.remoteSources.watch.delete":
    "ダウンロードの公開後にリモートのコピーを削除",
  "settings.remoteSources.watch.delete.hint":
    "既定ではオフです。サーバー上のそのダウンロードのファイルだけを、出力が公開された後で、変更されていない間だけ削除します。フォルダーはそのまま残ります。",
  "settings.remoteSources.watch.error": "前回のチェックに失敗しました：{error}",
  "settings.remoteSources.step.list": "開始フォルダーを一覧表示",
  "settings.remoteSources.step.watch": "監視フォルダーを一覧表示",
  "settings.remoteSources.works": "ソースに接続できます。",
  "settings.remoteSources.limit.title": "リモートファイルのダウンロード",
  "settings.remoteSources.limit.description":
    "リモートソースのファイルは、ソースごとに複数の転送を同時に使ってダウンロードされます。全体の速度制限もそのまま適用されます。",
  "settings.remoteSources.limit.save": "速度制限を保存",
  "settings.remoteSources.limit.saved": "リモートの速度制限を保存しました",
  "add.tabs.remote": "リモート",
  "add.remote.source": "リモートソース",
  "add.remote.path": "パス",
  "add.remote.path.hint":
    "ソースの開始フォルダーからの相対パスで、ファイルまたはフォルダー。空欄はすべてです。",
  "add.remote.add": "リストに追加",
  "add.remote.none":
    "リモートソースはまだありません。設定のダウンロードで追加してから、ここで選んでください。",
  "add.remote.loading": "リモートソースを読み込み中…",
  "add.remote.loadFailed": "リモートソースを読み込めませんでした",
  "add.remote.row": "{source}：{path}",
  "add.remote.all": "すべて",
} satisfies Record<keyof typeof remote, string>;
