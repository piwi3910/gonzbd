// The completion forecast and the provider ranking (GONZBD-203, GONZBD-204).

let rankingOn = false;

/** Mocks keep per-test state: the ranking switch starts off in every test. */
export function resetForecastMock() {
  rankingOn = false;
}

/** The forecast the Add download check gives the n-th file: the first is fine, the third is doubtful. */
export function addForecast(i: number) {
  const base = {
    sampled: 12,
    par2_coverage: 0.1,
    created_at: "2026-12-12T10:00:00Z",
  };
  if (i === 2)
    return {
      ...base,
      class: "doubtful",
      missing_share: 1 / 12,
      age_days: 3300,
      age_rate: 0.61,
      reasons: [
        {
          code: "age_rate",
          severity: "bad",
          params: { age_days: 3300, rate_pct: 61 },
        },
        {
          code: "sample_missing",
          severity: "warn",
          params: { missing: 1, sampled: 12 },
        },
      ],
    };
  return {
    ...base,
    class: "likely",
    missing_share: 0,
    age_days: 2,
    age_rate: null,
    reasons: [
      { code: "sample_complete", severity: "info", params: { sampled: 12 } },
    ],
  };
}

const band = (
  name: string,
  found: number,
  missing: number,
  unique = 0,
  fill = 0,
) => ({
  band: name,
  found,
  missing,
  errors: 0,
  success_rate: found + missing ? found / (found + missing) : null,
  fill_lookups: fill,
  unique,
});

const BANDS = ["lt_1d", "lt_7d", "lt_30d", "lt_1y", "lt_3y", "older"];

function providers(from: string, to: string) {
  return {
    from,
    to,
    bands: BANDS,
    articles: 1_250_000,
    min_samples: 100,
    thresholds: {
      min_fill_lookups: 200,
      min_articles: 10000,
      share_below: 0.001,
    },
    servers: [
      {
        server_id: "s1",
        name: "Alpha EU",
        fallback: false,
        configured: true,
        enabled: true,
        unique_share: 0.011,
        suggest_drop: false,
        total: band("", 860_000, 4_000, 13_800, 9_000),
        bands: [
          band("lt_1d", 400_000, 400),
          band("lt_7d", 220_000, 600, 2_000, 800),
          band("lt_30d", 150_000, 900, 4_000, 2_000),
          band("lt_1y", 70_000, 1_200, 5_000, 3_700),
          band("lt_3y", 15_000, 700, 2_800, 2_500),
          band("older", 5_000, 200),
        ],
      },
      {
        server_id: "s2",
        name: "Bravo US",
        fallback: false,
        configured: true,
        enabled: true,
        unique_share: 0.004,
        suggest_drop: false,
        total: band("", 370_000, 5_000, 5_000, 3_400),
        bands: [
          band("lt_1d", 180_000, 300),
          band("lt_7d", 100_000, 700),
          band("lt_30d", 60_000, 1_200, 1_900, 1_400),
          band("lt_1y", 25_000, 1_800, 2_100, 1_300),
          band("lt_3y", 4_000, 1_000, 1_000, 700),
          band("older", 1_000, 0),
        ],
      },
      {
        server_id: "s3",
        name: "Charlie block",
        fallback: true,
        configured: true,
        enabled: true,
        unique_share: 0.00004,
        suggest_drop: true,
        total: band("", 0, 0, 50, 600),
        bands: [
          band("lt_1d", 0, 0),
          band("lt_7d", 0, 0, 0, 10),
          band("lt_30d", 0, 0, 20, 100),
          band("lt_1y", 0, 0, 20, 200),
          band("lt_3y", 0, 0, 10, 290),
          band("older", 0, 0),
        ],
      },
    ],
  };
}

function accuracy(from: string, to: string) {
  const days: string[] = [];
  const end = new Date(`${to}T00:00:00`);
  const d = new Date(`${to}T00:00:00`);
  d.setDate(d.getDate() - 9);
  while (d <= end) {
    days.push(
      `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`,
    );
    d.setDate(d.getDate() + 1);
  }
  return {
    from,
    to,
    ended: 29,
    likely_completed: 18 / 20,
    unlikely_failed: 6 / 7,
    confusion: [
      { class: "likely", completed: 18, failed: 2, cancelled: 1, pending: 3 },
      { class: "doubtful", completed: 1, failed: 1, cancelled: 0, pending: 0 },
      { class: "unlikely", completed: 1, failed: 6, cancelled: 0, pending: 1 },
      { class: "unknown", completed: 0, failed: 0, cancelled: 0, pending: 2 },
    ],
    series: days.map((day, i) => ({
      day,
      completed: {
        likely: 2 - (i % 4 === 3 ? 1 : 0),
        unlikely: i % 5 === 0 ? 1 : 0,
      },
      failed: { likely: i % 4 === 3 ? 1 : 0, unlikely: i % 3 === 0 ? 1 : 0 },
    })),
  };
}

/** Answers the forecast and ranking endpoints; undefined for any other. */
export function forecastRoute(
  method: string,
  path: string,
  url: URL,
  body: string | null,
): { body: unknown; status?: number } | undefined {
  if (method === "GET" && path === "/api/v1/stats/providers") {
    const q = url.searchParams;
    return { body: providers(q.get("from") ?? "", q.get("to") ?? "") };
  }
  if (method === "GET" && path === "/api/v1/stats/forecast-accuracy") {
    const q = url.searchParams;
    return {
      body: accuracy(q.get("from") ?? "", q.get("to") ?? q.get("from") ?? ""),
    };
  }
  if (path === "/api/v1/servers/ranking") {
    if (method === "PUT")
      rankingOn = (JSON.parse(body ?? "{}") as { enabled: boolean }).enabled;
    return { body: { enabled: rankingOn, min_samples: 100 } };
  }
  const m = /^\/api\/v1\/jobs\/([^/]+)\/forecast$/.exec(path);
  if (method === "GET" && m) {
    // The queued job of the design gets a doubtful forecast; others none yet.
    if (m[1] !== "1" && m[1] !== "9") return { body: { forecast: null } };
    return {
      body: {
        forecast: {
          job_id: m[1],
          class: m[1] === "1" ? "likely" : "unlikely",
          sampled: 40,
          missing_share: m[1] === "1" ? 0 : 0.85,
          par2_coverage: 0.08,
          age_days: 3300,
          age_rate: 0.61,
          created_at: "2026-12-12T10:00:00Z",
          outcome: m[1] === "9" ? "failed" : "",
          finished_at: null,
          reasons:
            m[1] === "1"
              ? [
                  {
                    code: "sample_complete",
                    severity: "info",
                    params: { sampled: 40 },
                  },
                  {
                    code: "age_rate",
                    severity: "warn",
                    params: { age_days: 3300, rate_pct: 61 },
                  },
                ]
              : [
                  {
                    code: "sample_missing",
                    severity: "bad",
                    params: { missing: 34, sampled: 40 },
                  },
                  {
                    code: "par2_short",
                    severity: "bad",
                    params: { coverage_pct: 8, missing_pct: 85 },
                  },
                  {
                    code: "age_rate",
                    severity: "warn",
                    params: { age_days: 3300, rate_pct: 61 },
                  },
                ],
        },
      },
    };
  }
  return undefined;
}
