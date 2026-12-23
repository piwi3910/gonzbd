// Fixtures for the Indexers pane (GONZBD-201) and the Search page (GONZBD-202),
// used by mock.ts: three indexers (one imported from Prowlarr, one failing), a
// search answer in which one indexer fails and one has hit its limit, and the
// calls that add a result. State is per test: mockApi calls resetIndexersMock().

interface Reply {
  body: unknown;
  status: number;
}

const ok = (body: unknown, status = 200): Reply => ({ body, status });

const hoursAgo = (h: number): string =>
  new Date(Date.now() - h * 3_600_000).toISOString();

const GIB = 1024 ** 3;

const caps = {
  title: "Alpha Indexer",
  limit_max: 100,
  limit_default: 50,
  retention_days: 3000,
  search: { available: true, params: ["q"] },
  tv: { available: true, params: ["q", "season", "ep", "tvdbid", "imdbid"] },
  movie: { available: true, params: ["q", "imdbid"] },
  categories: [
    { id: 2000, name: "Movies" },
    { id: 2040, name: "Movies > HD", parent: 2000 },
    { id: 5000, name: "TV" },
    { id: 5030, name: "TV > SD", parent: 5000 },
    { id: 5040, name: "TV > HD", parent: 5000 },
  ],
};

const initialIndexers = () => [
  {
    id: "alpha",
    name: "Alpha",
    url: "https://api.alpha.example/api",
    api_key: "********",
    categories: [5000, 2040],
    limit_hour: 50,
    limit_day: 500,
    enabled: true,
    source: "",
    caps,
    last_status: "ok",
    last_request_at: hoursAgo(0.2),
    used_hour: 6,
    used_day: 41,
  },
  {
    id: "beta",
    name: "Beta via Prowlarr",
    url: "http://prowlarr:9696/4/api",
    api_key: "********",
    categories: [],
    limit_hour: 0,
    limit_day: 0,
    enabled: true,
    source: "prowlarr",
    caps: { ...caps, title: "Beta", tv: { available: false, params: [] } },
    last_status: "ok",
    last_request_at: hoursAgo(0.5),
    used_hour: 0,
    used_day: 0,
  },
  {
    id: "gamma",
    name: "Gamma",
    url: "https://gamma.example/api",
    api_key: "********",
    categories: [],
    limit_hour: 20,
    limit_day: 0,
    enabled: true,
    source: "",
    caps: null,
    last_status: "error",
    last_error: "the server answered 503 Service Unavailable",
    last_request_at: hoursAgo(1),
    used_hour: 20,
    used_day: 20,
  },
];

const results = () => [
  {
    id: "res-1",
    title: "Example.Show.S02E04.1080p.WEB-DL.DDP5.1.x264-GRP",
    size: 2.4 * GIB,
    grabs: 112,
    published: hoursAgo(3),
    indexers: [
      { id: "alpha", name: "Alpha" },
      { id: "beta", name: "Beta via Prowlarr" },
    ],
    categories: [{ id: 5040, name: "TV > HD" }],
    details_url: "https://api.alpha.example/details/aa11",
    season: "2",
    episode: "4",
  },
  {
    id: "res-2",
    title: "Example.Show.S02E04.2160p.UHD.BluRay.REMUX-GRP",
    size: 48 * GIB,
    grabs: 9,
    published: hoursAgo(52),
    indexers: [{ id: "alpha", name: "Alpha" }],
    categories: [{ id: 5045, name: "TV > UHD" }],
    details_url: "https://api.alpha.example/details/bb22",
  },
  {
    id: "res-3",
    title: "Example.Film.2021.1080p.BluRay.x264-GRP",
    size: 9.1 * GIB,
    grabs: 58,
    published: hoursAgo(400),
    indexers: [{ id: "beta", name: "Beta via Prowlarr" }],
    categories: [{ id: 2040, name: "Movies > HD" }],
  },
  {
    id: "res-4",
    title: "Example.Show.S02E04.720p.HDTV.x264-GRP",
    size: 0.9 * GIB,
    grabs: 30,
    published: hoursAgo(5),
    indexers: [{ id: "beta", name: "Beta via Prowlarr" }],
    categories: [{ id: 5040, name: "TV > HD" }],
  },
];

const outcomes = () => [
  { id: "alpha", name: "Alpha", status: "ok", count: 2, elapsed_ms: 180 },
  {
    id: "beta",
    name: "Beta via Prowlarr",
    status: "ok",
    count: 2,
    elapsed_ms: 420,
  },
  {
    id: "gamma",
    name: "Gamma",
    status: "limit",
    count: 0,
    error: "the limit of 20 requests per hour is used up",
    elapsed_ms: 0,
  },
  {
    id: "delta",
    name: "Delta",
    status: "error",
    count: 0,
    error: "the server answered 503 Service Unavailable",
    elapsed_ms: 12,
  },
];

let indexers = initialIndexers();
let nextId = 10;
/** The Search page asks Prowlarr instead of the indexers above (GONZBD-245). */
let viaProwlarr = false;

/** Makes the Search page ask Prowlarr, per test (reset with the rest). */
export function searchThroughProwlarr(): void {
  viaProwlarr = true;
}

/** Adds the indexers a Prowlarr sync owns: one on, one switched off because Prowlarr dropped it. */
export function addSyncedIndexers(): void {
  const base = initialIndexers()[1]!;
  indexers = [
    ...indexers,
    {
      ...base,
      id: "synced-1",
      name: "NZBgeek",
      url: "http://prowlarr:9696/1/api",
      categories: [5040],
      limit_hour: 20,
      managed: true,
      managed_by: "prowlarr",
    } as (typeof indexers)[number],
    {
      ...base,
      id: "synced-2",
      name: "DrunkenSlug",
      url: "http://prowlarr:9696/2/api",
      enabled: false,
      last_status: "",
      managed: true,
      managed_by: "prowlarr",
      disabled_reason: "removed in Prowlarr",
    } as (typeof indexers)[number],
  ];
}

const prowlarrResults = () => [
  {
    id: "prow-1",
    title: "Example.Show.S02E04.1080p.WEB.H264-GRP",
    size: 2.1 * GIB,
    grabs: 31,
    published: hoursAgo(5),
    indexers: [{ id: "prowlarr:1", name: "NZBgeek" }],
    categories: [{ id: 5040, name: "TV/HD" }],
  },
  {
    id: "prow-2",
    title: "Example.Show.S02E05.1080p.WEB.H264-GRP",
    size: 2.3 * GIB,
    grabs: 12,
    published: hoursAgo(30),
    indexers: [{ id: "prowlarr:2", name: "DrunkenSlug" }],
    categories: [{ id: 5040, name: "TV/HD" }],
  },
];
/** Results already added once: a second add answers 409, like a duplicate. */
let added = new Set<string>();

export function resetIndexersMock(): void {
  viaProwlarr = false;
  indexers = initialIndexers();
  nextId = 10;
  added = new Set();
}

export function indexersRoute(
  method: string,
  path: string,
  body: string | null,
): Reply | undefined {
  if (!path.startsWith("/api/v1/indexers")) return undefined;
  const parts = path.split("/"); // "", api, v1, indexers, {id|search|test|...}, ...
  const json = (): Record<string, unknown> => JSON.parse(body ?? "{}");
  switch (`${method} ${path}`) {
    case "GET /api/v1/indexers":
      return ok(
        viaProwlarr
          ? { indexers: [], search: { mode: "prowlarr", name: "Prowlarr" } }
          : { indexers },
      );
    case "POST /api/v1/indexers": {
      const i = {
        ...initialIndexers()[1]!,
        ...json(),
        id: `indexer-${nextId++}`,
        api_key: "********",
        source: "",
        caps: null,
        last_status: "",
      };
      indexers = [...indexers, i as (typeof indexers)[number]];
      return ok(i, 201);
    }
    case "POST /api/v1/indexers/test":
      return ok({ ok: true, caps });
    case "POST /api/v1/indexers/prowlarr/list":
      return ok({
        indexers: [
          {
            id: 1,
            name: "NZBGeek",
            enabled: true,
            implementation: "Newznab",
            protocol: "usenet",
            imported: false,
          },
          {
            id: 4,
            name: "Beta via Prowlarr",
            enabled: true,
            implementation: "Newznab",
            protocol: "usenet",
            imported: true,
          },
          {
            id: 7,
            name: "DrunkenSlug",
            enabled: false,
            implementation: "Newznab",
            protocol: "usenet",
            imported: false,
          },
        ],
      });
    case "POST /api/v1/indexers/prowlarr/import":
      return ok({ imported: [], skipped: 0 });
    case "GET /api/v1/indexers/search":
      if (viaProwlarr)
        return ok({
          results: prowlarrResults(),
          indexers: [
            {
              id: "prowlarr",
              name: "Prowlarr",
              status: "ok",
              count: 2,
              elapsed_ms: 310,
            },
          ],
          total: 2,
        });
      return ok({ results: results(), indexers: outcomes(), total: 4 });
  }
  if (parts[4] === "results" && method === "POST") {
    const id = parts[5]!;
    if (parts[6] === "health")
      return ok({
        index: 0,
        checked: true,
        health: 99.2,
        verdict: "healthy",
        servers: [],
      });
    if (parts[6] === "add") {
      const dup = added.has(id) && json().allow_duplicate !== true;
      if (dup)
        return ok(
          {
            error: "duplicate NZB",
            detail: "The same download is already in the queue.",
            existing_id: "1",
            reason: "duplicate",
          },
          409,
        );
      added.add(id);
      return ok(
        {
          id: "1",
          name: results().find((r) => r.id === id)?.title ?? id,
          category: String(json().category || "tv"),
          paused: json().paused === true,
        },
        201,
      );
    }
  }
  const one = indexers.find((i) => i.id === parts[4]);
  if (!one) return { body: { error: "not found" }, status: 404 };
  if (method === "POST" && parts[5] === "test") return ok({ ok: true, caps });
  if (parts.length === 5) {
    if (method === "GET") return ok(one);
    if (method === "PUT") {
      Object.assign(one, json(), { api_key: "********" });
      return ok(one);
    }
    if (method === "DELETE") {
      indexers = indexers.filter((i) => i !== one);
      return { body: null, status: 204 };
    }
  }
  return undefined;
}
