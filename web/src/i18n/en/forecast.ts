// Messages of the completion forecast and the provider ranking (GONZBD-203, GONZBD-204).
// Keys: forecast.<component>.<name>, camelCase (docs/translations.md).
export const forecast = {
  "forecast.class.likely": "Likely to complete",
  "forecast.class.doubtful": "Doubtful",
  "forecast.class.unlikely": "Unlikely to complete",
  "forecast.class.unknown": "No forecast",
  "forecast.classShort.likely": "Likely",
  "forecast.classShort.doubtful": "Doubtful",
  "forecast.classShort.unlikely": "Unlikely",
  "forecast.classShort.unknown": "Unknown",
  "forecast.reason.sample_missing":
    "{missing} of {sampled} sampled articles missing on all servers",
  "forecast.reason.sample_complete":
    "All {sampled} sampled articles are on a server",
  "forecast.reason.sample_unavailable":
    "No server could be asked about this NZB right now",
  "forecast.reason.not_sampled":
    "Not sampled: no server was asked about this NZB, the forecast rests on its age, its PAR2 blocks and what your servers measured",
  "forecast.reason.par2_short":
    "PAR2 covers {coverage_pct} % but {missing_pct} % look missing",
  "forecast.reason.par2_covers":
    "PAR2 covers {coverage_pct} % and {missing_pct} % look missing",
  "forecast.reason.par2_none": "No PAR2 recovery data",
  "forecast.reason.par2_unknown":
    "PAR2 recovery data is there, but its size is not known yet",
  "forecast.reason.age_rate":
    "Posted {age} ago; your servers have {rate_pct} % success at that age",
  "forecast.reason.age_old":
    "Posted {age} ago; no success rate is measured for that age yet",
  "forecast.reason.no_evidence": "Nothing to base a forecast on yet",
  "forecast.age.days": "{count, plural, one {# day} other {# days}}",
  "forecast.age.months": "{count, plural, one {# month} other {# months}}",
  "forecast.age.years": "{count, plural, one {# year} other {# years}}",
  "forecast.reasons.aria": "Reasons for the forecast of {name}",
  "forecast.note":
    "A prediction from a small sample of articles, not a promise.",
  "forecast.queue.label": "Completion forecast: {class}. {reason}",
  "forecast.card.title": "Completion forecast",
  "forecast.card.sub":
    "Made when the job was added, from a sample of its articles.",
  "forecast.card.outcome": "What happened: {what}",
  "forecast.outcome.completed": "the job completed",
  "forecast.outcome.failed": "the job failed",
  "forecast.outcome.cancelled": "the job was cancelled",
  "forecast.stats.title": "Forecast accuracy",
  "forecast.stats.sub":
    "How the completion forecasts compared with what happened, for jobs added in this range",
  "forecast.stats.col.forecast": "Forecast",
  "forecast.stats.col.completed": "Completed",
  "forecast.stats.col.failed": "Failed",
  "forecast.stats.col.cancelled": "Cancelled",
  "forecast.stats.col.pending": "Not finished",
  "forecast.stats.likelyCompleted":
    "{pct} of the likely jobs completed ({done} of {total}).",
  "forecast.stats.unlikelyFailed":
    "{pct} of the unlikely jobs failed ({done} of {total}).",
  "forecast.stats.noneEnded":
    "No forecast has been compared with an outcome in this range yet.",
  "forecast.stats.overTime": "Over time",
  "forecast.stats.legend.likely": "Likely jobs that completed",
  "forecast.stats.legend.unlikely": "Unlikely jobs that failed",
  "forecast.stats.chartAria":
    "Share of likely jobs that completed and of unlikely jobs that failed, per day",
  "forecast.stats.table": "Forecast against outcome",
  "forecast.band.lt_1d": "<1 day",
  "forecast.band.lt_7d": "<1 week",
  "forecast.band.lt_30d": "<1 month",
  "forecast.band.lt_1y": "<1 year",
  "forecast.band.lt_3y": "<3 years",
  "forecast.band.older": "Older",
  "forecast.providers.title": "Provider contribution",
  "forecast.providers.sub":
    "Success by the age of the article, and the articles only each server supplied",
  "forecast.providers.col.server": "Server",
  "forecast.providers.col.unique": "Unique",
  "forecast.providers.col.backup": "Asked as backup",
  "forecast.providers.rate": "{rate} %",
  "forecast.providers.cellUnique": "{count} unique",
  "forecast.providers.noRate": "—",
  "forecast.providers.fallback": "fallback",
  "forecast.providers.off": "off",
  "forecast.providers.removed": "removed",
  "forecast.providers.empty": "Nothing has been measured in this range yet.",
  "forecast.providers.footnote":
    "Success is the articles a server had over the articles it had or lacked when it was asked first; a timeout or a dropped connection is not held against it. Unique articles are the ones a server supplied after another server could not, so a server that is asked first and has everything shows none.",
  "forecast.providers.table":
    "Provider success and unique contribution by article age",
  "forecast.providers.drop.title": "{name} adds little in this range",
  "forecast.providers.drop.body":
    "{unique} of {articles} articles ({share}) came only from this server, and it was asked {lookups} times as a backup. This is a suggestion drawn from those numbers, not a verdict: it may still protect articles that did not turn up in this range. If it costs you money, you may want to review keeping it.",
  "forecast.providers.drop.rule":
    "A suggestion appears for an enabled server that was asked at least {lookups} times as a backup, when the servers delivered at least {articles} articles together and it alone supplied under {share} of them.",
  "forecast.ranking.title": "Rank servers by success",
  "forecast.ranking.help":
    "Order servers of the same priority and role by how often they had the article, for the age of the article. A server never moves across a priority tier or a role, and the configured order breaks ties and applies until enough has been measured. The order is a preference only: an article goes to the best ranked server that has a free connection, and to the next one at once when the best has none, so every connection stays in use and total speed does not drop.",
  "forecast.ranking.switch":
    "Rank servers of the same priority by measured success",
  "forecast.ranking.evidence":
    "A server needs {min} lookups in an age band before it is compared there.",
  "forecast.ranking.error": "Could not change the ranking",
} as const;
