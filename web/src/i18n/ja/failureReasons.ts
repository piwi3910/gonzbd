import type { failureReasons } from "../en/failureReasons.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaFailureReasons = {
  "history.reason.intake.fetch_failed": "NZB を URL から取得できませんでした。",
  "history.reason.intake.nzb_invalid":
    "NZB が不正か、gonzbd が対応していない内容を含んでいます。",
  "history.reason.intake.nzb_empty": "NZB にファイルが含まれていません。",
  "history.reason.intake.nzb_too_large": "NZB がサイズ上限を超えています。",
  "history.reason.intake.duplicate":
    "同じ内容または同じ名前のダウンロードが既にあります: {original}。",
  "history.reason.download.articles_missing":
    "{total} 件中 {missing} 件の記事がすべてのサーバーで欠落しており、復旧データでも補えません。",
  "history.reason.download.health_check":
    "ダウンロード前の正常性チェックで、サーバー上に記事が約 {percent}% しか見つかりませんでした。",
  "history.reason.download.cannot_complete":
    "{total} 件中 {missing} 件の記事がすべてのサーバーで欠落しているため、ジョブを完了できず、途中で停止しました。",
  "history.reason.download.nzb_gaps":
    "NZB に記事が不足しているか、ファイルが宣言より短いため、出力に欠損が生じます。",
  "history.reason.download.past_retention":
    "このリリースはすべてのサーバーの保持期間より古くなっています。",
  "history.reason.download.server_auth":
    "サーバーにログインを拒否されたため、記事を取得できませんでした: {servers}。",
  "history.reason.download.servers_unavailable":
    "サーバーに接続できなかったため、記事を取得できませんでした: {servers}。",
  "history.reason.download.disk_full":
    "ダウンロード中にディスクがいっぱいになったか、書き込みできませんでした。",
  "history.reason.download.failed": "ダウンロードがエラーで停止しました。",
  "history.reason.download.checksum_mismatch":
    "ダウンロードしたファイルがチェックサムと一致しないため、何も公開されませんでした。",
  "history.reason.verify.failed":
    "ダウンロードしたファイルの検証に失敗しました。",
  "history.reason.repair.insufficient":
    "{bad} ブロックが破損または欠落していますが、復旧ブロックは {available} 個しかありません。",
  "history.reason.repair.failed": "PAR2 の修復に失敗しました。",
  "history.reason.repair.par2_invalid":
    "PAR2 ファイルが不正なため、ファイルを検証も修復もできません。",
  "history.reason.unpack.password_wrong": "アーカイブのパスワードが違います。",
  "history.reason.unpack.password_missing":
    "アーカイブにはパスワードが必要です。",
  "history.reason.unpack.encrypted":
    "アーカイブは暗号化されており、既知のパスワードでは開けません。",
  "history.reason.unpack.crc":
    "アーカイブが破損しています (チェックサムエラー)。",
  "history.reason.unpack.volume_missing":
    "アーカイブのボリュームが欠落しています: {name}。",
  "history.reason.unpack.unsupported":
    "アーカイブの形式または方式に対応していません。",
  "history.reason.unpack.limit": "アーカイブが展開の上限を超えています。",
  "history.reason.unpack.no_files": "アーカイブにファイルが含まれていません。",
  "history.reason.unpack.disk_full":
    "展開中にディスクがいっぱいになったか、書き込みできませんでした。",
  "history.reason.unpack.unwanted_extension":
    "不要な拡張子のファイルが見つかりました。",
  "history.reason.unpack.failed": "展開に失敗しました。",
  "history.reason.publish.nothing": "公開するものがありません。",
  "history.reason.publish.plugin_refused":
    "公開前にプラグインがジョブを拒否しました。",
  "history.reason.publish.plugin_emptied":
    "プラグインがすべてのファイルを削除したため、公開するものが残っていません。",
  "history.reason.publish.sorter_failed":
    "ソーターが出力を配置できませんでした。",
  "history.reason.publish.disk_full":
    "公開中にディスクがいっぱいになったか、書き込みできませんでした。",
  "history.reason.publish.failed": "出力を公開できませんでした。",
  "history.reason.plugin.job_failed": "プラグインがジョブを失敗させました。",
  "history.reason.system.interrupted":
    "ジョブの実行中に gonzbd が停止または再起動しました。",
  "history.reason.system.unknown": "ジョブが失敗しました。",
  "history.reason.user.cancelled": "ユーザーがキャンセルしました。",
} satisfies Record<keyof typeof failureReasons, string>;
