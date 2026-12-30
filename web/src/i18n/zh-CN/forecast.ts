import type { forecast } from "../en/forecast.ts";

// Chinese (Simplified). Typed against the English keys: a key missing here fails tsc.
export const zhCNForecast = {
  "forecast.class.likely": "很可能完成",
  "forecast.class.doubtful": "存疑",
  "forecast.class.unlikely": "不太可能完成",
  "forecast.class.unknown": "无预测",
  "forecast.classShort.likely": "很可能",
  "forecast.classShort.doubtful": "存疑",
  "forecast.classShort.unlikely": "不太可能",
  "forecast.classShort.unknown": "未知",
  "forecast.reason.sample_missing":
    "{sampled} 篇抽样文章中有 {missing} 篇在所有服务器上缺失",
  "forecast.reason.sample_complete":
    "全部 {sampled} 篇抽样文章都在某个服务器上",
  "forecast.reason.sample_unavailable": "目前无法向任何服务器查询此 NZB",
  "forecast.reason.not_sampled":
    "未抽样：没有向任何服务器查询此 NZB，预测依据其发布时间、PAR2 块数以及您的服务器的实测数据",
  "forecast.reason.par2_short":
    "PAR2 覆盖 {coverage_pct} %，但看起来缺失 {missing_pct} %",
  "forecast.reason.par2_covers":
    "PAR2 覆盖 {coverage_pct} %，看起来缺失 {missing_pct} %",
  "forecast.reason.par2_none": "没有 PAR2 恢复数据",
  "forecast.reason.par2_unknown":
    "PAR2 recovery data is there, but its size is not known yet",
  "forecast.reason.age_rate":
    "发布于 {age}前；您的服务器在该时间段的成功率为 {rate_pct} %",
  "forecast.reason.age_old": "发布于 {age}前；尚未测得该时间段的成功率",
  "forecast.reason.no_evidence": "暂无可作为预测依据的数据",
  "forecast.age.days": "{count, plural, other {# 天}}",
  "forecast.age.months": "{count, plural, other {# 个月}}",
  "forecast.age.years": "{count, plural, other {# 年}}",
  "forecast.reasons.aria": "{name} 的预测原因",
  "forecast.note": "基于少量文章样本的预测，并非保证。",
  "forecast.queue.label": "完成预测：{class}。{reason}",
  "forecast.card.title": "完成预测",
  "forecast.card.sub": "添加任务时根据其文章样本得出。",
  "forecast.card.outcome": "实际结果：{what}",
  "forecast.outcome.completed": "任务已完成",
  "forecast.outcome.failed": "任务失败",
  "forecast.outcome.cancelled": "任务已取消",
  "forecast.stats.title": "预测准确度",
  "forecast.stats.sub": "此范围内添加的任务，其完成预测与实际结果的对比",
  "forecast.stats.col.forecast": "预测",
  "forecast.stats.col.completed": "已完成",
  "forecast.stats.col.failed": "失败",
  "forecast.stats.col.cancelled": "已取消",
  "forecast.stats.col.pending": "未结束",
  "forecast.stats.likelyCompleted":
    "{pct} 的“很可能”任务已完成（{done}/{total}）。",
  "forecast.stats.unlikelyFailed":
    "{pct} 的“不太可能”任务失败（{done}/{total}）。",
  "forecast.stats.noneEnded": "此范围内尚无预测与结果的对比。",
  "forecast.stats.overTime": "随时间变化",
  "forecast.stats.legend.likely": "已完成的“很可能”任务",
  "forecast.stats.legend.unlikely": "失败的“不太可能”任务",
  "forecast.stats.chartAria":
    "每天“很可能”任务的完成比例和“不太可能”任务的失败比例",
  "forecast.stats.table": "预测与结果对比",
  "forecast.band.lt_1d": "<1 天",
  "forecast.band.lt_7d": "<1 周",
  "forecast.band.lt_30d": "<1 个月",
  "forecast.band.lt_1y": "<1 年",
  "forecast.band.lt_3y": "<3 年",
  "forecast.band.older": "更早",
  "forecast.providers.title": "提供商贡献",
  "forecast.providers.sub":
    "按文章发布时间的成功率，以及仅由各服务器提供的文章",
  "forecast.providers.col.server": "服务器",
  "forecast.providers.col.unique": "独有",
  "forecast.providers.col.backup": "作为备用被询问",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} 篇独有",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "后备",
  "forecast.providers.off": "关闭",
  "forecast.providers.removed": "已移除",
  "forecast.providers.empty": "此范围内尚无测量数据。",
  "forecast.providers.footnote":
    "成功率是服务器拥有的文章数除以首次询问时它拥有或缺少的文章数；超时或连接中断不计入。独有文章是在其他服务器无法提供后由某服务器提供的文章，因此首先被询问且拥有全部文章的服务器不会有独有文章。",
  "forecast.providers.table": "按文章发布时间的提供商成功率和独有贡献",
  "forecast.providers.drop.title": "{name} 在此范围内贡献很小",
  "forecast.providers.drop.body":
    "{articles} 篇文章中有 {unique} 篇（{share}）仅来自此服务器，且它作为备用被询问了 {lookups} 次。这是根据这些数字得出的建议，而非定论：它仍可能保护此范围内未出现的文章。如果它让您花钱，您可以考虑是否保留。",
  "forecast.providers.drop.rule":
    "对于已启用且作为备用至少被询问 {lookups} 次的服务器，当各服务器共交付至少 {articles} 篇文章且它单独提供的不足 {share} 时，会显示建议。",
  "forecast.ranking.title": "按成功率排列服务器",
  "forecast.ranking.help":
    "对优先级和角色相同的服务器，按在该文章发布时间下拥有文章的频率排序。服务器永远不会跨越优先级层级或角色，且在测量足够之前按配置的顺序排列并用于打破平局。该顺序仅是偏好：文章会分配给有空闲连接的排名最高的服务器，最佳服务器没有空闲连接时立即分配给下一个，因此所有连接都保持使用，总速度不会下降。",
  "forecast.ranking.switch": "按实测成功率排列优先级相同的服务器",
  "forecast.ranking.evidence":
    "服务器在某个发布时间段内需要 {min} 次查询才会在该段内进行比较。",
  "forecast.ranking.error": "无法更改排序",
} satisfies Record<keyof typeof forecast, string>;
