import type { dscp } from "../en/dscp.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaDscp = {
  "dscp.title": "トラフィックマーキング (DSCP)",
  "dscp.description":
    "gonzbd が送信するトラフィックの種類ごとに DSCP 値を付けます。クラスごとにキューイングするルーターが、ポートやアドレスを照合しなくてもダウンロードの優先度を下げられます。マーキングされるのは gonzbd が送信するパケットのみです。受信データのマーキングにはルーターの設定が必要です (ドキュメントを参照)。",
  "dscp.enable": "トラフィックをマーキング",
  "dscp.enable.hint":
    "既定ではオフです。オフの間、gonzbd はソケットオプションを設定しません。変更は再起動なしで新しい接続に適用され、開いている接続は作成時の値のままです。ダウンロードには CS1 (低優先度) を推奨します。",
  "dscp.class.usenet": "Usenet ダウンロード",
  "dscp.class.usenet.hint":
    "代替エンドポイントを含む、すべてのニュースサーバー接続です。プロキシ経由の場合、gonzbd がプロキシに対して開く接続のみがマーキングされます。",
  "dscp.class.download": "その他の送信ダウンロード",
  "dscp.class.download.hint":
    "アドレス指定による NZB ファイルの取得と、今後追加される他のダウンロードソースです。",
  "dscp.class.api": "インデクサーと連携の呼び出し",
  "dscp.class.api.hint": "インデクサー、連携先、Webhook への呼び出しです。",
  "dscp.class.web": "Web UI と API の応答",
  "dscp.class.web.hint":
    "gonzbd がブラウザーや API を使うアプリに提供する内容です。",
  "dscp.value.none": "マーキングなし",
  "dscp.value.number": "数値 (0〜63)",
  "dscp.number.aria": "{class}: 0〜63 の DSCP 数値",
  "dscp.number.invalid": "0〜63 の整数を入力してください",
  "dscp.save": "トラフィックマーキングを保存",
  "dscp.saved": "トラフィックマーキングを保存しました",
  "dscp.footerNote": "変更は新しい接続にすぐ適用されます",
  "dscp.loadFailed": "トラフィックマーキングを読み込めませんでした",
  "dscp.status.off": "オフ",
  "dscp.status.pending": "接続待ち",
  "dscp.status.ok": "マーキング済み",
  "dscp.status.refused": "システムに拒否されました",
  "dscp.refused.detail":
    "システムの応答: {error}。gonzbd はマーキングなしで動作を続けます。",
  "diagnostics.dscp.title": "トラフィックマーキング (DSCP)",
  "diagnostics.dscp.sub":
    "トラフィックの種類ごとにマーキングされているか、システムがマークを受け付けたかを示します。",
  "diagnostics.dscp.off":
    "マーキングはオフです。設定のネットワークでオンにしてください。",
  "diagnostics.dscp.value": "値",
  "diagnostics.dscp.counts": "マーキング済み {marked} 件、拒否 {refused} 件",
  "diagnostics.dscp.settings": "設定",
} satisfies Record<keyof typeof dscp, string>;
