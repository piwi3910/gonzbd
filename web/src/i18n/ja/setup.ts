import type { setup } from "../en/setup.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaSetup = {
  "setup.pill.account": "アカウント",
  "setup.pill.server": "サーバー",
  "setup.pill.storage": "ストレージ",
  "setup.pill.apps": "アプリ",
  "setup.pill.done": "完了",
  "setup.loadFailed": "セットアップを読み込めませんでした",
  "setup.continue": "続ける",
  "setup.skipForNow": "今はスキップ",
  "setup.server.import.title": "SABnzbd からの移行ですか?",
  "setup.server.import.body":
    "sabnzbd.ini をアップロードすると、すべてのサーバーを認証情報ごとインポートします。保存前にプレビューが表示されます。",
  "setup.server.import.upload": "sabnzbd.ini をアップロード",
  "setup.server.host": "ホスト",
  "setup.server.port": "ポート",
  "setup.server.username": "ユーザー名",
  "setup.server.password": "パスワード",
  "setup.server.maxConns": "最大接続数",
  "setup.server.maxConns.hint":
    "ご契約プランの上限です。最適な接続数はチューナーが見つけます",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "証明書を検証",
  "setup.server.added": "サーバーを追加してテストしました",
  "setup.server.addedHint":
    "サーバー、フォールバック、ブロックアカウントの追加は、サーバー画面でできます。",
  "setup.server.testing": "テスト中…",
  "setup.server.testContinue": "テストして続ける",
  "setup.storage.categoryNameRequired": "カテゴリ名を入力してください。",
  "setup.storage.incomplete": "未完了フォルダ",
  "setup.storage.complete": "完了フォルダ",
  "setup.storage.lead":
    "gonzbd は両方のフォルダーに書き込めること、および空き容量を確認します。この確認で何かが作成されたり書き込まれたりすることはありません。",
  "setup.storage.checkFailed": "フォルダーを確認できませんでした",
  "setup.storage.categories": "カテゴリ",
  "setup.storage.categoriesLead":
    "カテゴリを使うと、完了したダウンロードがカテゴリごとのフォルダーに振り分けられます。ダウンロードを追加するアプリが独自のカテゴリを送るため、使用するもの (例: tv、movies) を追加してください。",
  "setup.storage.noCategory": "カテゴリはまだありません。",
  "setup.storage.category": "カテゴリ",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "フォルダ",
  "setup.apps.lead":
    "ほかのツールは API 経由で gonzbd に接続します。ツール側でこのアドレスと Full API キー (設定の API アクセスにあります) を使ってダウンロードクライアントを追加してください。ダウンロードクライアントの種類には SABnzbd を選択します。",
  "setup.apps.hostPort": "ホストとポート",
  "setup.apps.apiKey": "APIキー",
  "setup.apps.showKey": "APIキーを表示",
  "setup.apps.connected": "クライアントが接続されました",
  "setup.apps.connectedBody":
    "{client} が Full API キーで API を呼び出しました。",
  "setup.apps.waiting":
    "API への最初の呼び出しを待っています。このページは自動で検知します。",
  "setup.done.ready":
    "ダウンロードの準備ができました。ここでの内容は、あとから設定で変更できます。",
  "setup.done.readyNamed":
    "{username} さん、ダウンロードの準備ができました。ここでの内容は、あとから設定で変更できます。",
  "setup.done.stepDone": "完了",
  "setup.done.stepSkipped": "スキップ",
  "setup.done.stepNotDone": "未完了",
  "setup.done.open": "ダッシュボードを開く",
  "setup.account.exists": "管理者アカウントは作成済みです",
  "setup.account.signedInAs": "{username} としてログインしています。",
  "setup.account.body": "キーは、設定のユーザーで管理します。",
  "setup.title.account": "管理者アカウント",
  "setup.title.server": "最初の Usenet サーバーを追加",
  "setup.title.storage": "フォルダの確認とカテゴリの追加",
  "setup.title.apps": "アプリを接続",
  "setup.title.done": "準備完了です",
  "setup.main.free": "空き {size}",
  "setup.main.firstRun": "初回起動",
  "setup.main.heading": "約2分で gonzbd をセットアップ",
  "setup.main.intro":
    "SABnzbd の設定を用意すると、サーバー、キー、カテゴリ、パスのほとんどが自動入力されます。キューと履歴はインポートされません。",
  "setup.main.stateFolder": "状態フォルダ",
  "setup.main.step": "ステップ {step} / {total}",
  "setup.main.skipSetup": "セットアップをスキップ",
  "setup.main.loading": "セットアップを読み込み中…",
} satisfies Record<keyof typeof setup, string>;
