# Completion forecast and provider ranking

Gonzo measures what each of your servers delivers, uses it to forecast whether a job will complete, and can order servers by it. All of it is a prediction or a suggestion drawn from counted articles; none of it stops a job from being added or started.

## What is measured

Every article outcome is counted per server and per **age band**, the time between the post date the NZB gives for the article and now: under a day, under a week, under a month, under a year, under three years, older. An article without a date is not counted.

- **Found, missing, error.** A missing article (the server answered 430, 423, 451 or 411) is counted apart from a transient error such as a timeout or a dropped connection. The success rate of a server in a band is found over found plus missing; an error is not held against it.
- **First lookups and backup lookups.** A lookup made when no other server had failed the article is a first lookup, and the success rate rests on those only. A lookup made after another server could not supply the article is a backup lookup; the articles a server then supplied are its **unique** contribution.
- **Bounded.** Counters live in memory and are written to SQLite once a minute and at shutdown, never per article. They are kept per day for 13 months. A crash loses at most the last minute.
- **Fading.** A rate weighs a day's counts by 0.5 raised to the day's age over 14 days, and looks back 60 days, so evidence from a provider that has changed fades.

_Forget server statistics_ in Settings also clears these counts.

## Ranking servers by success

Servers, Rank servers by success (off by default) orders servers by the rate measured for the age of the article, best first.

- It compares only servers of the same priority tier (primary or fallback, and priority) **and** the same role (required, optional, normal). A server never moves across a tier or a role.
- It applies to such a group only when every server in it has at least 100 weighted first lookups in that band. Otherwise the configured order stands. Equal rates keep the configured order.
- The ranking is a preference order, not a queue. An article goes to the best ranked server of its group that has a free connection; when the best ranked server has none, the next one takes it at once, without waiting. A miss still falls through the normal fallback path. Every connection of the group stays in use, so total throughput with ranking on is not below ranking off; what changes is which server carries the articles it is best at.
- Evidence survives restarts, and measuring goes on while ranking is off, so you can look at the numbers first.

## Completion forecast

Before a job downloads, Gonzo forecasts **likely**, **doubtful** or **unlikely** to complete, with reasons. It is shown in Add download, under each file, from the same check that gives the health figure, and in the detail of a queued job, which keeps the forecast made when the job was added. The forecast of a job is made in the background after the job is recorded and never delays adding. It asks the servers about articles only when the health check before download (Settings, Post-processing) is on, and then it uses that check's own sample (taken once, not again for the forecast). If no server could be asked while the check is on, the forecast says _No server could be asked about this NZB right now_ and reports no sampled articles. With that check off no server is asked (no STAT): the forecast rests on the age of the NZB, its PAR2 blocks and the measured rates, and says _Not sampled_ among its reasons. The check in Add download, which you start yourself, does sample a few articles.

It combines:

- the **sample**: a few articles asked of every eligible server with STAT, and how many no server has;
- **PAR2**: the recovery blocks the NZB offers against the share of articles that look missing;
- the **age** of the NZB (the median post date of its articles) and the chance an article is on at least one of your servers at that age. It is counted per article: of the articles whose first lookup got an answer, the share a server supplied at once or after another server had failed it, so servers that hold different parts of the articles add up (one with 70 % and one with the other 30 % give 100 %). It needs 100 weighted first lookups at that age on the enabled servers; without that, the per-server success rates are combined assuming the servers fail independently (servers on the same backbone often do not), and only when every enabled server has enough evidence, or when the servers that have it already reach 80 %. A rate that rests on some servers only is a lower bound, and a low bound is no forecast.

| Forecast    | When                                                                                                                                                                                                                                                                                                         |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Unlikely    | The sample misses articles, PAR2 blocks cover less than the expected missing articles, and even the low end of the missing share (95 % Wilson interval) is above what PAR2 can rebuild. Without a sample: the measured rates alone leave more missing than the larger of twice the PAR2 share and a quarter. |
| Doubtful    | PAR2 covers the expected missing articles once but not twice over, or the low end of the missing share is within what PAR2 can rebuild, or the sample is clean but your servers measured under 80 % success at that age.                                                                                     |
| Likely      | The sample is clean (and the measured age rate is 80 % or more), or PAR2 covers the expected missing articles at least twice over. Without a sample: the expected missing share is 1 % or less, or at most half the PAR2 share.                                                                              |
| No forecast | No server could be asked and no rates exist for the age.                                                                                                                                                                                                                                                     |

Reasons are codes with figures, shown in your language, for example _34 of 40 sampled articles missing on all servers_, _PAR2 covers 8 % but 12 % missing_, _Posted 9 years ago; your servers have 61 % success at that age_, _No PAR2 recovery data_. When the recovery volumes are there but their names give no block count (`x.vol-01.par2`; names such as `x.vol07+08.par2` and `x.vol001-003.par2` do), the reason is _PAR2 recovery data is there, but its size is not known yet_ (`par2_unknown`, `par2_unknown: true` in the forecast): the forecast then assumes a typical 5 % instead of none, and `par2_coverage` is not a measure. A busy server is asked again until the check's deadline instead of giving up, and a server with several endpoints is asked on an endpoint that is up. In the queue list, a job that is downloading and whose fetched articles show missing ones the PAR2 blocks cover loses its badge, because the row already says so from real evidence; the forecast in the job's detail stays. The codes are listed with `GET /api/v1/jobs/{id}/forecast` in the API reference.

### Accuracy

Each forecast is recorded with the job, and when the job ends its outcome is recorded too. Statistics, Forecast accuracy shows a table of forecast against outcome (completed, failed, cancelled, not finished), the share of likely jobs that completed, the share of unlikely jobs that failed, and both over time. Cancelled jobs count in neither share. A retried job counts with its last outcome.

## Reading the drop suggestion

Statistics, Provider contribution lists per server the success per age band and how many articles only that server supplied. When a server adds little, a suggestion names it with the numbers.

A suggestion appears only when all of these hold in the chosen range:

1. the server is enabled and at least two servers are enabled;
2. it was asked at least 200 times as a backup, so there is evidence it was really tried;
3. all servers delivered at least 10,000 articles together;
4. the articles only it supplied are under 0.1 % of everything delivered.

How to read it: unique articles are a lower bound. A server that is asked first and has everything shows none, because nobody else was asked, which is why condition 2 exists. A suggestion does not say the server is useless: it may still protect older articles that did not turn up in the range, and PAR2 may have covered the few it supplied. It is for you to weigh against what the server costs. Widen the range before acting on a suggestion.
