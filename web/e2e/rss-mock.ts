// Fixtures for the RSS feeds pane (GONZBD-190), used by mock.ts: two feeds,
// the rules of the first one, a preview and the taken items. State is per test:
// mockApi calls resetRssMock().

interface Reply {
  body: unknown;
  status: number;
}

const ok = (body: unknown, status = 200): Reply => ({ body, status });

const ago = (minutes: number): string =>
  new Date(Date.now() - minutes * 60_000).toISOString();

const GIB = 1024 ** 3;

const initialFeeds = () => [
  {
    id: "tv",
    name: "Indexer TV",
    url: "https://indexer.example/api?t=tvsearch&cat=5040&apikey=REDACTED",
    interval_minutes: 15,
    category: "tv",
    priority: null,
    enabled: true,
    take_backlog: false,
    rules: 3,
    last_fetch_at: ago(6),
    last_status: "ok",
    last_items: 100,
    last_taken: 2,
    failures: 0,
  },
  {
    id: "movies",
    name: "Indexer movies",
    url: "https://movies.example/rss?r=REDACTED&t=2040",
    interval_minutes: 60,
    category: "movies",
    priority: 1,
    enabled: true,
    take_backlog: false,
    rules: 0,
    last_fetch_at: ago(41),
    last_status: "error",
    last_error: "the server answered 403 Forbidden",
    last_items: 0,
    last_taken: 0,
    failures: 2,
  },
];

const initialRules = () => [
  {
    id: "r1",
    feed_id: "tv",
    position: 0,
    action: "reject",
    name: "No cams",
    title: "re:\\b(cam|hdts|telesync)\\b",
  },
  {
    id: "r2",
    feed_id: "tv",
    position: 1,
    action: "require",
    size_max: 12 * GIB,
    max_age_hours: 72,
  },
  {
    id: "r3",
    feed_id: "tv",
    position: 2,
    action: "accept",
    name: "1080p episodes",
    title: "*1080p*",
    category: "TV*",
    set_category: "tv-hd",
    set_priority: 1,
  },
];

const previewItems = () => [
  {
    title: "Example.Show.S02E04.1080p.WEB-DL.DDP5.1.x264",
    link: "https://indexer.example/getnzb/aa11.nzb?apikey=REDACTED",
    size: 2.4 * GIB,
    categories: ["TV > HD"],
    published: ago(95),
    decision: { outcome: "accept", rule: 3, reason: "accepted by rule 3" },
    would: true,
  },
  {
    title: "Example.Show.S02E04.CAM.x264",
    link: "https://indexer.example/getnzb/bb22.nzb?apikey=REDACTED",
    size: 0.7 * GIB,
    categories: ["TV > SD"],
    published: ago(130),
    decision: { outcome: "reject", rule: 1, reason: "rejected by rule 1" },
    would: false,
  },
  {
    title: "Another.Series.S05E11.2160p.UHD.BluRay.REMUX",
    link: "https://indexer.example/getnzb/cc33.nzb?apikey=REDACTED",
    size: 48 * GIB,
    categories: ["TV > UHD"],
    published: ago(200),
    decision: {
      outcome: "reject",
      rule: 2,
      reason: "does not meet required rule 2",
    },
    would: false,
  },
  {
    title: "Example.Show.S02E03.1080p.WEB-DL.DDP5.1.x264",
    link: "https://indexer.example/getnzb/dd44.nzb?apikey=REDACTED",
    size: 2.2 * GIB,
    categories: ["TV > HD"],
    published: ago(1500),
    decision: { outcome: "accept", rule: 3, reason: "accepted by rule 3" },
    remembered: "taken",
    would: false,
  },
  {
    title: "Documentary.Nature.S01E02.720p.HDTV.x264",
    link: "https://indexer.example/getnzb/ee55.nzb?apikey=REDACTED",
    size: 1.1 * GIB,
    categories: ["TV > HD"],
    published: ago(300),
    decision: { outcome: "ignore", rule: 0, reason: "no accept rule matches" },
    would: false,
  },
];

const initialHistory = () => [
  {
    feed_id: "tv",
    feed_name: "Indexer TV",
    title: "Example.Show.S02E03.1080p.WEB-DL.DDP5.1.x264",
    state: "taken",
    job_id: "1",
    rule: 3,
    at: ago(24),
  },
  {
    feed_id: "tv",
    feed_name: "Indexer TV",
    title: "Example.Show.S02E02.1080p.WEB-DL.DDP5.1.x264",
    state: "taken",
    job_id: "2",
    rule: 3,
    at: ago(1450),
  },
];

let feeds = initialFeeds();
let rules = initialRules();
let nextId = 10;

export function resetRssMock(): void {
  feeds = initialFeeds();
  rules = initialRules();
  nextId = 10;
}

export function rssRoute(
  method: string,
  path: string,
  body: string | null,
): Reply | undefined {
  if (!path.startsWith("/api/v1/rss/")) return undefined;
  const parts = path.split("/"); // "", api, v1, rss, feeds, {id}, rules, {rid}
  const json = (): Record<string, unknown> => JSON.parse(body ?? "{}");
  const feed = feeds.find((f) => f.id === parts[5]);
  switch (`${method} ${path}`) {
    case "GET /api/v1/rss/feeds":
      return ok({
        feeds: feeds.map((f) => ({
          ...f,
          rules: rules.filter((r) => r.feed_id === f.id).length,
        })),
      });
    case "POST /api/v1/rss/feeds": {
      const f = {
        ...initialFeeds()[0]!,
        ...json(),
        id: `feed-${nextId++}`,
        rules: 0,
        last_status: "",
        last_items: 0,
        last_taken: 0,
        last_fetch_at: undefined,
        url: String(json().url ?? "").replace(/(apikey=)[^&]*/, "$1REDACTED"),
      };
      feeds = [...feeds, f];
      return ok(f, 201);
    }
    case "POST /api/v1/rss/preview":
      return ok({
        total: 100,
        would: 1,
        items: previewItems(),
      });
    case "GET /api/v1/rss/history":
      return ok({ items: initialHistory() });
    case "POST /api/v1/rss/fetch":
      return ok({ started: true }, 202);
  }
  if (!feed) return { body: { error: "not found" }, status: 404 };
  if (method === "GET" && parts[6] === "url" && parts[7] === "reveal")
    return ok({
      feed_id: feed.id,
      url: feed.url.replace("REDACTED", "k3y-v4lue"),
    });
  if (method === "POST" && parts[6] === "fetch")
    return ok({
      items: 100,
      taken: 0,
      failed: 0,
      not_modified: false,
      seeded: false,
      feed,
    });
  if (parts.length === 6) {
    if (method === "GET") return ok(feed);
    if (method === "PUT") {
      const { url: _sent, ...rest } = json(); // the stored address stays
      void _sent;
      Object.assign(feed, rest);
      return ok(feed);
    }
    if (method === "DELETE") {
      feeds = feeds.filter((f) => f !== feed);
      return { body: null, status: 204 };
    }
  }
  if (parts[6] === "rules") {
    const mine = () => rules.filter((r) => r.feed_id === feed.id);
    if (parts.length === 7) {
      if (method === "GET") return ok({ rules: mine() });
      if (method === "POST") {
        const r = {
          ...json(),
          id: `rule-${nextId++}`,
          feed_id: feed.id,
          position: mine().length,
        } as (typeof rules)[number];
        rules = [...rules, r];
        return ok(r, 201);
      }
    }
    if (parts[7] === "order" && method === "PUT") {
      const ids = json().ids as string[];
      const others = rules.filter((r) => r.feed_id !== feed.id);
      const ordered = ids.map((id, i) => ({
        ...rules.find((r) => r.id === id)!,
        position: i,
      }));
      rules = [...others, ...ordered];
      return ok({ rules: ordered });
    }
    const rule = rules.find((r) => r.id === parts[7]);
    if (rule && method === "PUT") {
      Object.assign(rule, json());
      return ok(rule);
    }
    if (rule && method === "DELETE") {
      rules = rules.filter((r) => r !== rule);
      return { body: null, status: 204 };
    }
  }
  return undefined;
}
