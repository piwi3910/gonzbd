// GET /api/v1/stats/* for the Statistics screen: the numbers of the design
// artboard, laid over the range the page asks for.

const GIB = 1024 ** 3;
const TIB = 1024 * GIB;

const pad = (n: number) => String(n).padStart(2, "0");
const day = (d: Date) =>
  `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;

function buckets(from: string, to: string, bucket: string): string[] {
  const out: string[] = [];
  const end = new Date(`${to}T00:00:00`);
  const d = new Date(`${from}T00:00:00`);
  if (bucket === "week") d.setDate(d.getDate() - ((d.getDay() + 6) % 7));
  if (bucket === "month") d.setDate(1);
  while (d <= end && out.length < 500) {
    out.push(day(d));
    if (bucket === "month") d.setMonth(d.getMonth() + 1);
    else d.setDate(d.getDate() + (bucket === "week" ? 7 : 1));
  }
  return out;
}

const servers = [
  { key: "s1", label: "Alpha EU", share: 0.69, miss: 0.0005 },
  { key: "s2", label: "Bravo US", share: 0.28, miss: 0.0029 },
  {
    key: "s3",
    label: "Charlie block",
    share: 0.03,
    miss: 0.0071,
    fallback: true,
  },
];

export function statsRoute(url: URL): unknown | undefined {
  const q = url.searchParams;
  const to = q.get("to") ?? day(new Date());
  const from = q.get("from") ?? to;
  switch (url.pathname) {
    case "/api/v1/stats/summary":
      return {
        from,
        to,
        bytes: 9.8 * TIB,
        previous_bytes: 8.6 * TIB,
        jobs: 1284,
        succeeded: 1261,
        failed: 23,
        success_rate: 1261 / 1284,
        avg_mbps: 71.4,
        repaired: 117,
        articles: 1_000_000,
        fallback_articles: 4100,
        fallback_bytes: 38 * GIB,
        fallback_share: 0.0041,
      };
    case "/api/v1/stats/volume": {
      const bucket = q.get("bucket") ?? "day";
      const by = q.get("by") ?? "server";
      const bs = buckets(from, to, bucket);
      const total = (i: number) =>
        (220 + 140 * Math.sin(i / 2.7) + (i % 7 === 5 ? 160 : 0) + i * 3) * GIB;
      const series =
        by === "server"
          ? servers.map((s) => ({
              key: s.key,
              label: s.label,
              fallback: s.fallback,
              values: bs.map((_, i) => Math.round(total(i) * s.share)),
              missing_rate: bs.map((_, i) => s.miss * (1 + 0.15 * Math.sin(i))),
              missing_rate_total: s.miss,
              total: Math.round(
                bs.reduce((a, _, i) => a + total(i) * s.share, 0),
              ),
            }))
          : by === "protocol"
            ? [
                ["nzb", 0.78],
                ["torrent", 0.15],
                ["debrid", 0.07],
              ].map(([k, f]) => ({
                key: k as string,
                label: k as string,
                values: bs.map((_, i) => Math.round(total(i) * (f as number))),
                total: Math.round(
                  bs.reduce((a, _, i) => a + total(i) * (f as number), 0),
                ),
              }))
            : [
                ["movies", 0.62],
                ["tv", 0.21],
                ["software", 0.09],
                ["audio", 0.05],
                ["documentary", 0.03],
              ].map(([k, f]) => ({
                key: k as string,
                label: k as string,
                values: bs.map((_, i) => Math.round(total(i) * (f as number))),
                total: Math.round(
                  bs.reduce((a, _, i) => a + total(i) * (f as number), 0),
                ),
              }));
      return {
        from,
        to,
        bucket,
        by,
        buckets: bs,
        totals: bs.map((_, i) => Math.round(total(i))),
        series,
      };
    }
    // GONZBD-282: bytes, jobs and success rate per protocol, the same for every range in this mock.
    case "/api/v1/stats/protocols":
      return {
        from,
        to,
        protocols: [
          ["nzb", 6.9, 1190, 1170],
          ["torrent", 1.2, 64, 60],
          ["debrid", 0.4, 30, 30],
        ].map(([protocol, tib, jobs, ok]) => ({
          protocol,
          bytes: Math.round((tib as number) * 1024 * GIB),
          jobs,
          succeeded: ok,
          failed: (jobs as number) - (ok as number),
          success_rate: (ok as number) / (jobs as number),
        })),
      };
    case "/api/v1/stats/heatmap":
      return {
        from,
        to,
        cells: Array.from({ length: 7 }, (_, d) =>
          Array.from({ length: 24 }, (_, h) => {
            if (h < 7) return 85 - h * 5;
            if (d >= 5 && h >= 9 && h < 18) return 60;
            if (h >= 18 && h < 23) return 25;
            return h % 5 === 0
              ? null
              : 8 + 12 * Math.max(0, Math.sin(((h - 6) / 24) * Math.PI * 2));
          }),
        ),
        max_mbps: 85,
        mean_mbps: 71.4,
        samples: 120000,
      };
    case "/api/v1/stats/durations": {
      const jobs = [210, 318, 284, 241, 129, 54, 31, 12, 5];
      const edges = [0, 2, 5, 10, 20, 40, 60, 120, 360];
      return {
        from,
        to,
        total: jobs.reduce((a, b) => a + b, 0),
        buckets: jobs.map((n, i) => ({
          min_minutes: edges[i],
          max_minutes: edges[i + 1] ?? null,
          jobs: n,
        })),
      };
    }
    case "/api/v1/stats/failures":
      return {
        from,
        to,
        total: 23,
        reasons: [
          { reason: "missing_articles", jobs: 12 },
          { reason: "password", jobs: 5 },
          { reason: "nzb_fetch", jobs: 3 },
          { reason: "no_space", jobs: 2 },
          { reason: "cancelled", jobs: 1 },
        ],
      };
    case "/api/v1/stats/categories":
      return {
        from,
        to,
        categories: [
          ["movies", 6.1, 0.62, 412, 0.991],
          ["tv", 2.0, 0.21, 688, 0.98],
          ["software", 0.9, 0.09, 96, 1],
          ["audio", 0.5, 0.05, 71, 0.972],
          ["documentary", 0.3, 0.03, 17, 0.941],
        ].map(([c, tb, share, jobs, rate]) => ({
          category: c,
          label: c,
          bytes: (tb as number) * TIB,
          share,
          jobs,
          succeeded: Math.round((jobs as number) * (rate as number)),
          failed:
            (jobs as number) - Math.round((jobs as number) * (rate as number)),
          success_rate: rate,
        })),
      };
    case "/api/v1/stats/cost":
      return {
        from,
        to,
        available: true,
        currency: "USD",
        total_cost: 1.24,
        top_job: {
          id: "job-sprite",
          name: "sprite.fright.2160p",
          cost: 0.28,
          currency: "USD",
          bytes: 9 * GIB,
        },
        block_advice: {
          kind: "raise_connections",
          server_id: "s2",
          name: "Bravo US",
          share: 0.61,
          lookups: 940,
          pushed: 573,
          connections: 40,
          suggested_connections: 60,
          message:
            "Raise Bravo US to 60 connections: 61% of block lookups were for articles Bravo had but timed out on.",
        },
        servers: [
          {
            server_id: "s3",
            name: "Charlie block",
            fallback: true,
            bytes: 38 * GIB,
            cost: 1.24,
            currency: "USD",
            per: "block",
          },
        ],
        months: [],
        quota: [
          {
            server_id: "s3",
            name: "Charlie block",
            fallback: true,
            quota_bytes: 500 * GIB,
            used_bytes: 412 * GIB,
            daily_rate_bytes: 1.3 * GIB,
            days_left: 68,
            runs_out: "2027-02-18",
          },
        ],
      };
  }
  return undefined;
}
