import type { forecast } from "../en/forecast.ts";

// Japanese. Typed against the English keys: a key missing here fails tsc.
export const jaForecast = {
  "forecast.class.likely": "完了の見込みあり",
  "forecast.class.doubtful": "不確か",
  "forecast.class.unlikely": "完了は困難",
  "forecast.class.unknown": "予測なし",
  "forecast.classShort.likely": "見込みあり",
  "forecast.classShort.doubtful": "不確か",
  "forecast.classShort.unlikely": "困難",
  "forecast.classShort.unknown": "不明",
  "forecast.reason.sample_missing":
    "サンプリングした {sampled} 件中 {missing} 件の記事がすべてのサーバーで欠落",
  "forecast.reason.sample_complete":
    "サンプリングした {sampled} 件の記事はすべてサーバー上にあります",
  "forecast.reason.sample_unavailable":
    "現在、この NZB について問い合わせできるサーバーがありません",
  "forecast.reason.not_sampled":
    "サンプリングなし: この NZB についてサーバーに問い合わせていないため、予測は投稿からの経過期間、PAR2 ブロック、サーバーの実測値に基づいています",
  "forecast.reason.par2_short":
    "PAR2 は {coverage_pct} % をカバーしますが、{missing_pct} % が欠落していると見られます",
  "forecast.reason.par2_covers":
    "PAR2 は {coverage_pct} % をカバーし、{missing_pct} % が欠落していると見られます",
  "forecast.reason.par2_none": "PAR2 の復旧データなし",
  "forecast.reason.par2_unknown":
    "PAR2 recovery data is there, but its size is not known yet",
  "forecast.reason.age_rate":
    "{age}前に投稿。この経過期間でのサーバーの成功率は {rate_pct} % です",
  "forecast.reason.age_old":
    "{age}前に投稿。この経過期間の成功率はまだ計測されていません",
  "forecast.reason.no_evidence": "予測の根拠となるデータがまだありません",
  "forecast.age.days": "{count, plural, other {# 日}}",
  "forecast.age.months": "{count, plural, other {# か月}}",
  "forecast.age.years": "{count, plural, other {# 年}}",
  "forecast.reasons.aria": "{name} の予測の理由",
  "forecast.note": "少数の記事サンプルに基づく予測であり、保証ではありません。",
  "forecast.queue.label": "完了予測: {class}。{reason}",
  "forecast.card.title": "完了予測",
  "forecast.card.sub": "ジョブの追加時に、記事のサンプルから算出しました。",
  "forecast.card.outcome": "結果: {what}",
  "forecast.outcome.completed": "ジョブは完了しました",
  "forecast.outcome.failed": "ジョブは失敗しました",
  "forecast.outcome.cancelled": "ジョブはキャンセルされました",
  "forecast.stats.title": "予測の精度",
  "forecast.stats.sub":
    "この期間に追加されたジョブについて、完了予測と実際の結果を比較します",
  "forecast.stats.col.forecast": "予測",
  "forecast.stats.col.completed": "完了",
  "forecast.stats.col.failed": "失敗",
  "forecast.stats.col.cancelled": "キャンセル",
  "forecast.stats.col.pending": "未完了",
  "forecast.stats.likelyCompleted":
    "完了の見込みありのジョブの {pct} が完了しました ({total} 件中 {done} 件)。",
  "forecast.stats.unlikelyFailed":
    "完了は困難としたジョブの {pct} が失敗しました ({total} 件中 {done} 件)。",
  "forecast.stats.noneEnded":
    "この期間には、結果と比較された予測がまだありません。",
  "forecast.stats.overTime": "推移",
  "forecast.stats.legend.likely": "完了した見込みありのジョブ",
  "forecast.stats.legend.unlikely": "失敗した完了困難のジョブ",
  "forecast.stats.chartAria":
    "日ごとの、完了した見込みありのジョブと失敗した完了困難のジョブの割合",
  "forecast.stats.table": "予測と結果",
  "forecast.band.lt_1d": "1 日未満",
  "forecast.band.lt_7d": "1 週間未満",
  "forecast.band.lt_30d": "1 か月未満",
  "forecast.band.lt_1y": "1 年未満",
  "forecast.band.lt_3y": "3 年未満",
  "forecast.band.older": "それ以前",
  "forecast.providers.title": "プロバイダーの貢献度",
  "forecast.providers.sub":
    "記事の経過期間別の成功率と、各サーバーだけが提供した記事",
  "forecast.providers.col.server": "サーバー",
  "forecast.providers.col.unique": "固有",
  "forecast.providers.col.backup": "バックアップ照会",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "固有 {count} 件",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "フォールバック",
  "forecast.providers.off": "無効",
  "forecast.providers.removed": "削除済み",
  "forecast.providers.empty": "この期間にはまだ計測データがありません。",
  "forecast.providers.footnote":
    "成功率は、サーバーが最初に照会されたときに、記事を持っていた件数を、持っていた件数と持っていなかった件数の合計で割った値です。タイムアウトや接続切断は含まれません。固有の記事とは、他のサーバーが提供できなかった後にそのサーバーが提供した記事です。最初に照会されてすべてを持っているサーバーには、固有の記事は表示されません。",
  "forecast.providers.table":
    "プロバイダーの成功率と固有の貢献度 (記事の経過期間別)",
  "forecast.providers.drop.title": "{name} はこの期間ほとんど寄与していません",
  "forecast.providers.drop.body":
    "{articles} 件中 {unique} 件 ({share}) の記事がこのサーバーからのみ提供され、バックアップとして {lookups} 回照会されました。これらの数値に基づく提案であり、結論ではありません。この期間に現れなかった記事を守っている可能性があります。費用がかかっている場合は、維持するかどうか見直すことをおすすめします。",
  "forecast.providers.drop.rule":
    "有効なサーバーがバックアップとして {lookups} 回以上照会され、サーバー全体で {articles} 件以上の記事を配信し、そのサーバー単独の提供が {share} 未満の場合に提案を表示します。",
  "forecast.ranking.title": "成功率でサーバーを順位付け",
  "forecast.ranking.help":
    "同じ優先度と役割のサーバーを、記事の経過期間ごとに、記事を持っていた頻度の順に並べます。優先度の階層や役割をまたいで移動することはありません。同順位の場合は設定した順序が優先され、十分な計測データが集まるまでは設定した順序が適用されます。この順序はあくまで優先傾向です。記事は空き接続のある最上位のサーバーに割り当てられ、最上位に空きがなければ直ちに次のサーバーに割り当てられるため、すべての接続が使われ、全体の速度は低下しません。",
  "forecast.ranking.switch": "同じ優先度のサーバーを計測した成功率で順位付け",
  "forecast.ranking.evidence":
    "経過期間の区分内で比較するには、サーバーあたり {min} 回の照会が必要です。",
  "forecast.ranking.error": "順位付けを変更できませんでした",
} satisfies Record<keyof typeof forecast, string>;
