import type { auth } from "../en/auth.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaAuth = {
  "auth.forms.passwordShort": "パスワードは8文字以上にしてください",
  "auth.forms.passwordMismatch": "パスワードが一致しません",
  "auth.forms.title": "Gonzo のセットアップ",
  "auth.forms.intro": "管理者アカウントを作成します。",
  "auth.forms.username": "ユーザー名",
  "auth.forms.password": "パスワード",
  "auth.forms.confirm": "パスワードの確認",
  "auth.forms.create": "アカウントを作成",
  "auth.login.noPasskeys":
    "このブラウザーはパスキーに対応していません。パスワードを使用してください。",
  "auth.login.title": "Gonzo にログイン",
  "auth.login.passkey": "パスキーでログイン",
  "auth.login.orPassword": "またはパスワードで",
  "auth.login.username": "ユーザー名",
  "auth.login.password": "パスワード",
  "auth.login.totpNote":
    "認証アプリに表示される6桁のコードを入力してください。",
  "auth.login.recoveryNote":
    "保存しておいたリカバリーコードのいずれかを入力してください。各コードは1回のみ使用できます。",
  "auth.login.totpCode": "2段階認証コード",
  "auth.login.recoveryCode": "リカバリーコード",
  "auth.login.useRecovery": "リカバリーコードを使用",
  "auth.login.useTotp": "認証アプリのコードを使用",
  "auth.login.remember": "このデバイスで30日間ログインしたままにする",
  "auth.login.verify": "確認",
  "auth.login.signIn": "ログイン",
  "auth.login.forgot":
    "お忘れの場合は、コンテナー内で {command} を実行してください。",
  "auth.webauthn.noneChosen": "パスキーが選択されませんでした",
  "auth.webauthn.noneCreated": "パスキーが作成されませんでした",
  "auth.login.tagline":
    "Usenet、トレント、debrid、HTTP、リモートファイルを一か所で",
} satisfies Record<keyof typeof auth, string>;
