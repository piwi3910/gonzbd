import type { https } from "../en/https.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaHttps = {
  "https.title": "HTTPS 証明書",
  "https.description":
    "Gonzo は、リバースプロキシのない構成向けに、Let's Encrypt の無料証明書で自ら HTTPS を提供できます。リバースプロキシが通常の構成です。すでに使っている場合はオフのままにしてください。",
  "https.enable": "証明書で HTTPS を提供する",
  "https.enable.hint":
    "既定ではオフです。オフの間、Gonzo は追加のポートを開かず、認証局にも接続しません。",
  "https.status": "証明書",
  "https.state.off": "オフ",
  "https.state.pending": "証明書を待っています",
  "https.state.issuing": "証明書を要求しています",
  "https.state.ready": "証明書は有効です",
  "https.state.failed": "前回の試行に失敗しました",
  "https.nextAttempt": "次の試行：{when}",
  "https.cert.names": "証明書の名前",
  "https.cert.issuer": "発行者",
  "https.cert.expires": "有効期限",
  "https.domains": "ドメイン名",
  "https.domains.hint":
    "1 行に 1 つ。*.example.com（ワイルドカード）のような名前には DNS による証明が必要です。",
  "https.email": "メールアドレス（任意）",
  "https.email.hint": "認証局が有効期限の通知を送る宛先です。",
  "https.directory": "認証局",
  "https.directory.hint":
    "まず staging を試してください。制限がはるかに緩い一方、ブラウザはその証明書を信頼しません。",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging（テスト用証明書）",
  "https.directory.custom": "別の認証局：{url}",
  "https.listen": "HTTPS アドレス",
  "https.listen.hint":
    "Gonzo が HTTPS を提供するアドレスです（例：:8443）。公開ポート 443 をここへ転送してください。",
  "https.challenge": "ドメインの証明方法",
  "https.challenge.hint":
    "HTTP では公開ポート 80 が Gonzo に届く必要があります。DNS は受信ポートが不要で、ワイルドカード名も使えます。",
  "https.challenge.http": "HTTP（ポート 80）",
  "https.challenge.dns": "DNS（受信ポート不要）",
  "https.challengeListen": "HTTP 証明用の追加アドレス",
  "https.challengeListen.hint":
    "任意です（例：:80）。空の場合は Gonzo のメインアドレスだけが応答します。",
  "https.dnsProvider": "DNS プロバイダー",
  "https.provider.none": "プロバイダーを選択",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "RFC 2136 ネームサーバー",
  "https.dnsZone": "DNS ゾーン",
  "https.dnsZone.hint":
    "名前を含むゾーン（例：example.com）。空の場合 Cloudflare が自動で探します。RFC 2136 では必須です。",
  "https.dnsServer": "ネームサーバー",
  "https.dnsServer.hint":
    "更新を受け付けるホストまたは ホスト:ポート。既定のポートは 53 です。",
  "https.dnsKeyName": "TSIG キー名",
  "https.dnsKeyAlgorithm": "TSIG アルゴリズム",
  "https.dnsSecret.cloudflare": "Cloudflare API トークン",
  "https.dnsSecret.rfc2136": "TSIG シークレット（base64）",
  "https.dnsSecret.hint":
    "シークレットです。別に保存され、再表示されず、ログでも伏せられます。保存済みの値を残すには、点をそのままにしてください。",
  "https.save": "HTTPS 設定を保存",
  "https.saved": "HTTPS 設定を保存しました",
  "https.footerNote": "変更は再起動なしで反映されます",
  "https.loadFailed": "HTTPS 設定を読み込めませんでした",
  "https.confirm.title": "HTTPS をオンにしますか？",
  "https.confirm.body":
    "Gonzo は上記の名前の証明書を認証局に要求し、期限前に更新します。認証局の利用規約が適用されます。",
  "https.confirm.termsLink": "利用規約を読む",
  "https.confirm.customTerms": "利用規約は {url} の認証局が公開しています。",
  "https.confirm.terms": "利用規約に同意します",
  "https.confirm.staging":
    "最初は staging をお勧めします。Let's Encrypt は本番の認証局での失敗した試行を制限します。証明書が発行されるまで staging を使い、その後本番に切り替えてください。",
  "https.confirm.useStaging": "staging でオンにする",
  "https.confirm.turnOn": "HTTPS をオンにする",
  "https.problem.directory_unreachable": "認証局に接続できませんでした。",
  "https.problem.account_failed": "認証局にアカウントを登録できませんでした。",
  "https.problem.order_failed": "認証局が証明書の要求を拒否しました。",
  "https.problem.challenge_failed": "認証局がドメインを確認できませんでした。",
  "https.problem.finalize_failed": "証明書は発行されませんでした。",
  "https.problem.store_failed":
    "証明書を状態フォルダーに保存できませんでした。",
  "https.problem.rate_limited": "認証局が後で再試行するよう求めました。",
  "https.problem.no_solver": "この種類の証明は利用できません。",
  "https.problem.dns_provider_failed":
    "DNS プロバイダー {provider} が更新を拒否しました（ステータス {status}）：{detail}",
  "https.problem.listen_failed": "{address} で待ち受けできません：{detail}",
  "https.problem.unknown": "試行に失敗しました（{code}）。",
  "https.err.terms_not_accepted": "先に認証局の利用規約に同意してください。",
  "https.err.no_domain": "ドメインを 1 つ以上指定してください。",
  "https.err.too_many_domains": "証明書に含められる名前は最大 100 個です。",
  "https.err.invalid_domain":
    "gonzo.example.com のようなホスト名、または DNS 証明付きの *.example.com を使ってください。",
  "https.err.invalid_email":
    "admin@example.com のような通常のアドレスを使ってください。",
  "https.err.invalid_directory":
    "production、staging、または ACME ディレクトリの https アドレスを使ってください。",
  "https.err.invalid_address":
    "ホスト:ポート または :ポート を使ってください。",
  "https.err.invalid_challenge": "HTTP または DNS を選んでください。",
  "https.err.dns_provider_missing": "DNS プロバイダーを選んでください。",
  "https.err.invalid_dns_provider":
    "Cloudflare または RFC 2136 を選んでください。",
  "https.err.invalid_dns_zone":
    "example.com のようなゾーン名を使ってください。",
  "https.err.invalid_dns_server":
    "ホスト名またはアドレスを使ってください（ポートは任意）。",
  "https.err.invalid_dns_key_name": "キーには有効な DNS 名を使ってください。",
  "https.err.invalid_dns_key_algorithm":
    "一覧のアルゴリズムから選んでください。",
  "https.err.invalid_dns_secret": "TSIG シークレットは base64 テキストです。",
  "https.err.dns_secret_missing":
    "DNS プロバイダーの認証情報を入力してください。",
  "https.err.dns_server_missing": "ネームサーバーを入力してください。",
  "https.err.dns_key_name_missing": "TSIG キー名を入力してください。",
  "https.err.dns_zone_missing": "DNS ゾーンを入力してください。",
} satisfies Record<keyof typeof https, string>;
