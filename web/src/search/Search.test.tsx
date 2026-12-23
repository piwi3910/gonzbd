import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { Search } from "./Search.tsx";
import {
  applyFilters,
  NO_FILTERS,
  searchPath,
  sortHits,
  EMPTY_QUERY,
  type Hit,
  type SearchResponse,
} from "./search.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const hoursAgo = (h: number) => new Date(Date.now() - h * 36e5).toISOString();
const GIB = 1024 ** 3;

const hits: Hit[] = [
  {
    id: "r1",
    title: "Show.S02E04.1080p.WEB-DL",
    size: 2 * GIB,
    grabs: 40,
    published: hoursAgo(3),
    indexers: [
      { id: "a", name: "Alpha" },
      { id: "b", name: "Beta" },
    ],
    categories: [{ id: 5040, name: "TV > HD" }],
    details_url: "https://alpha.example/details/1",
  },
  {
    id: "r2",
    title: "Show.S02E04.2160p.REMUX",
    size: 48 * GIB,
    grabs: 3,
    published: hoursAgo(80),
    indexers: [{ id: "a", name: "Alpha" }],
    categories: [{ id: 5045, name: "TV > UHD" }],
  },
  {
    id: "r3",
    title: "Film.2020.1080p",
    size: 8 * GIB,
    grabs: 12,
    published: hoursAgo(500),
    indexers: [{ id: "b", name: "Beta" }],
    categories: [{ id: 2040, name: "Movies > HD" }],
  },
];

const response: SearchResponse = {
  results: hits,
  total: 3,
  indexers: [
    { id: "a", name: "Alpha", status: "ok", count: 2, elapsed_ms: 120 },
    { id: "b", name: "Beta", status: "ok", count: 2, elapsed_ms: 90 },
    {
      id: "c",
      name: "Gamma",
      status: "error",
      count: 0,
      error: "the server answered 503 Service Unavailable",
      elapsed_ms: 5,
    },
    {
      id: "d",
      name: "Delta",
      status: "limit",
      count: 0,
      error: "the limit of 50 requests per hour is used up",
      elapsed_ms: 0,
    },
  ],
};

const indexer = (id: string, name: string) => ({
  id,
  name,
  type: "newznab",
  url: "https://x.example/api",
  api_key: "********",
  categories: [],
  limit_hour: 0,
  limit_day: 0,
  enabled: true,
  source: "",
  caps: null,
  last_status: "ok",
  used_hour: 0,
  used_day: 0,
});

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/indexers": {
      indexers: [indexer("a", "Alpha"), indexer("b", "Beta")],
    },
    "GET /api/v1/categories": {
      categories: [
        { name: "tv", dir: "", priority: 0, post_process: 3 },
        { name: "movies", dir: "", priority: 0, post_process: 3 },
      ],
    },
    "GET /api/v1/indexers/search": response,
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Search />);
  return api;
}

async function runSearch(text = "show") {
  await userEvent.type(await screen.findByLabelText("Search text"), text);
  await userEvent.click(screen.getByRole("button", { name: "Search" }));
  return screen.findByRole("table", { name: "Search results" });
}

describe("Search page", () => {
  it("searches the indexers and lists the merged results with every column", async () => {
    const api = setup();
    const table = await runSearch();
    const call = api.calls.find((c) => c.path === "/api/v1/indexers/search")!;
    expect(new URLSearchParams(call.search).get("q")).toBe("show");
    expect(new URLSearchParams(call.search).get("type")).toBe("search");
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(4);
    const first = within(rows[1]!);
    expect(first.getByText("Show.S02E04.1080p.WEB-DL")).toBeTruthy();
    expect(first.getByText("TV > HD")).toBeTruthy();
    expect(first.getByText("2.0 GiB")).toBeTruthy();
    expect(first.getByText("3 h")).toBeTruthy();
    expect(first.getByText("40")).toBeTruthy();
    expect(first.getByText("Alpha, Beta")).toBeTruthy();
    const details = first.getByRole("link", {
      name: "Details of Show.S02E04.1080p.WEB-DL at the indexer",
    });
    expect(details.getAttribute("href")).toBe(
      "https://alpha.example/details/1",
    );
    expect(details.getAttribute("rel")).toContain("noopener");
  });

  it("reports an indexer that failed or hit its limit without hiding the others", async () => {
    setup();
    await runSearch();
    const status = screen.getByRole("status", {
      name: "How each indexer answered",
    });
    expect(within(status).getByText("Alpha: 2 results")).toBeTruthy();
    expect(within(status).getByText("Gamma: failed")).toBeTruthy();
    expect(within(status).getByText("Delta: limit reached")).toBeTruthy();
    expect(
      screen.getByText(/Gamma: the server answered 503 Service Unavailable/),
    ).toBeTruthy();
    expect(screen.getByText(/the limit of 50 requests per hour/)).toBeTruthy();
  });

  it("uses tvsearch parameters for a TV search and imdbid for a movie search", async () => {
    const api = setup();
    await userEvent.click(await screen.findByRole("radio", { name: "TV" }));
    await userEvent.type(screen.getByLabelText("Search text"), "Show");
    await userEvent.type(screen.getByLabelText("Season"), "2");
    await userEvent.type(screen.getByLabelText("Episode"), "4");
    await userEvent.type(screen.getByLabelText("TVDB id"), "12345");
    await userEvent.click(screen.getByRole("button", { name: "Search" }));
    await screen.findByRole("table", { name: "Search results" });
    let p = new URLSearchParams(
      api.calls.filter((c) => c.path === "/api/v1/indexers/search").at(-1)!
        .search,
    );
    expect(Object.fromEntries(p)).toEqual({
      type: "tv",
      q: "Show",
      season: "2",
      episode: "4",
      tvdbid: "12345",
    });
    await userEvent.click(screen.getByRole("radio", { name: "Movies" }));
    await userEvent.clear(screen.getByLabelText("Search text"));
    await userEvent.type(screen.getByLabelText("IMDb id"), "tt0113277");
    await userEvent.click(screen.getByRole("button", { name: "Search" }));
    await waitFor(() =>
      expect(
        api.calls.filter((c) => c.path === "/api/v1/indexers/search"),
      ).toHaveLength(2),
    );
    p = new URLSearchParams(
      api.calls.filter((c) => c.path === "/api/v1/indexers/search").at(-1)!
        .search,
    );
    expect(Object.fromEntries(p)).toEqual({
      type: "movie",
      imdbid: "tt0113277",
    });
  });

  it("filters by category, indexer, age and size, and sorts by a column", async () => {
    setup();
    const table = await runSearch();
    const titles = () =>
      within(table)
        .getAllByRole("row")
        .slice(1)
        .map((r) => within(r).getAllByRole("cell")[0]!.textContent ?? "");
    expect(titles()[0]).toContain("Show.S02E04.1080p"); // newest first

    await userEvent.selectOptions(screen.getByLabelText("Category"), "TV");
    expect(titles()).toHaveLength(2);
    await userEvent.selectOptions(screen.getByLabelText("Indexer"), "Beta");
    expect(titles()).toHaveLength(1);
    await userEvent.selectOptions(
      screen.getByLabelText("Indexer"),
      "All indexers",
    );
    await userEvent.selectOptions(
      screen.getByLabelText("Category"),
      "All categories",
    );
    await userEvent.selectOptions(
      screen.getByLabelText("Age"),
      "Within 7 days",
    );
    expect(titles()).toHaveLength(2); // the film is 500 hours old
    await userEvent.selectOptions(
      screen.getByLabelText("Largest size"),
      "Up to 5.0 GiB",
    );
    expect(titles()).toHaveLength(1);
    await userEvent.selectOptions(
      screen.getByLabelText("Largest size"),
      "No upper size",
    );
    await userEvent.selectOptions(screen.getByLabelText("Age"), "Any age");

    await userEvent.click(within(table).getByRole("button", { name: "Size" }));
    expect(titles()[0]).toContain("REMUX"); // largest first
    await userEvent.click(within(table).getByRole("button", { name: "Size" }));
    expect(titles()[0]).toContain("Show.S02E04.1080p"); // smallest first
  });

  it("adds a result with the chosen category and priority, paused or not", async () => {
    const api = setup({
      "POST /api/v1/indexers/results/r1/add": {
        id: "job-1",
        name: "Show.S02E04.1080p.WEB-DL",
        category: "tv",
        paused: false,
      },
      "POST /api/v1/indexers/results/r2/add": {
        id: "job-2",
        name: "Show.S02E04.2160p.REMUX",
        category: "",
        paused: true,
      },
    });
    await runSearch();
    await userEvent.selectOptions(
      screen.getByLabelText("Add to category"),
      "tv",
    );
    await userEvent.selectOptions(screen.getByLabelText("Priority"), "High");
    await userEvent.click(
      screen.getByRole("button", { name: "Add Show.S02E04.1080p.WEB-DL" }),
    );
    await waitFor(() =>
      expect(api.calls.find((c) => c.path.endsWith("/r1/add"))).toBeTruthy(),
    );
    expect(
      JSON.parse(
        String(api.calls.find((c) => c.path.endsWith("/r1/add"))!.body),
      ),
    ).toEqual({
      category: "tv",
      priority: 1,
      paused: false,
      allow_duplicate: false,
    });
    expect(
      await screen.findByText("Added Show.S02E04.1080p.WEB-DL"),
    ).toBeTruthy();
    expect(
      screen.getByRole("link", { name: "In the queue" }).getAttribute("href"),
    ).toBe("#/job/job-1");

    await userEvent.click(
      screen.getByRole("button", {
        name: "Add Show.S02E04.2160p.REMUX paused",
      }),
    );
    await waitFor(() =>
      expect(api.calls.find((c) => c.path.endsWith("/r2/add"))).toBeTruthy(),
    );
    expect(
      JSON.parse(
        String(api.calls.find((c) => c.path.endsWith("/r2/add"))!.body),
      ),
    ).toMatchObject({ paused: true });
  });

  it("asks before adding a duplicate and adds it when allowed", async () => {
    let n = 0;
    const api = setup({
      "POST /api/v1/indexers/results/r1/add": () =>
        n++ === 0
          ? new Response(
              JSON.stringify({
                error: "duplicate NZB",
                detail: "the same download is in the queue",
                existing_id: "job-0",
                reason: "duplicate",
              }),
              { status: 409 },
            )
          : { id: "job-5", name: "x", category: "tv", paused: false },
    });
    await runSearch();
    await userEvent.click(
      screen.getByRole("button", { name: "Add Show.S02E04.1080p.WEB-DL" }),
    );
    const dialog = await screen.findByRole("dialog", {
      name: "Already added?",
    });
    expect(
      within(dialog).getByText(/the same download is in the queue/),
    ).toBeTruthy();
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Add anyway" }),
    );
    await waitFor(() =>
      expect(api.calls.filter((c) => c.path.endsWith("/r1/add"))).toHaveLength(
        2,
      ),
    );
    const second = api.calls.filter((c) => c.path.endsWith("/r1/add"))[1]!;
    expect(JSON.parse(String(second.body)).allow_duplicate).toBe(true);
  });

  it("checks the health of a result before it is added", async () => {
    const api = setup({
      "POST /api/v1/indexers/results/r1/health": {
        checked: true,
        health: 97.5,
        verdict: "healthy",
      },
    });
    await runSearch();
    await userEvent.click(
      screen.getByRole("button", {
        name: "Check the health of Show.S02E04.1080p.WEB-DL",
      }),
    );
    expect(await screen.findByText("Health 98%")).toBeTruthy();
    expect(api.calls.some((c) => c.path.endsWith("/r1/health"))).toBe(true);
    expect(api.calls.some((c) => c.path.endsWith("/add"))).toBe(false);
  });

  it("says so when an expired result is added, and when there is nothing to search", async () => {
    setup({
      "POST /api/v1/indexers/results/r1/add": () =>
        new Response(
          JSON.stringify({ error: "result expired", reason: "expired" }),
          {
            status: 410,
          },
        ),
    });
    await runSearch();
    await userEvent.click(
      screen.getByRole("button", { name: "Add Show.S02E04.1080p.WEB-DL" }),
    );
    expect(await screen.findByText("This result has expired")).toBeTruthy();
    cleanup();

    const empty = mockApi({
      "GET /api/v1/indexers": { indexers: [] },
      "GET /api/v1/categories": { categories: [] },
    });
    vi.stubGlobal("fetch", empty.fetch);
    render(<Search />);
    expect(await screen.findByText("No indexers to search")).toBeTruthy();
    expect(
      screen
        .getByRole("link", { name: "Set up indexers" })
        .getAttribute("href"),
    ).toBe("#/settings/indexers");
  });
});

describe("search model", () => {
  it("builds the request from the type and leaves empty fields out", () => {
    expect(searchPath({ ...EMPTY_QUERY, q: " x " })).toBe(
      "/api/v1/indexers/search?type=search&q=x",
    );
    expect(
      searchPath({
        ...EMPTY_QUERY,
        kind: "tv",
        q: "x",
        season: "1",
        imdb: "tt1",
      }),
    ).toBe("/api/v1/indexers/search?type=tv&q=x&season=1&imdbid=tt1");
    // A season is not sent with a plain search.
    expect(searchPath({ ...EMPTY_QUERY, q: "x", season: "1" })).not.toContain(
      "season",
    );
  });

  it("sorts by the natural direction of a column and the other way", () => {
    expect(sortHits(hits, "size", false).map((h) => h.id)).toEqual([
      "r2",
      "r3",
      "r1",
    ]);
    expect(sortHits(hits, "size", true).map((h) => h.id)).toEqual([
      "r1",
      "r3",
      "r2",
    ]);
    expect(sortHits(hits, "grabs", false)[0]!.id).toBe("r1");
    expect(sortHits(hits, "title", true)[0]!.id).toBe("r3");
    expect(sortHits(hits, "age", false)[0]!.id).toBe("r1");
  });

  it("filters", () => {
    expect(
      applyFilters(hits, { ...NO_FILTERS, category: "5000" }),
    ).toHaveLength(2);
    expect(
      applyFilters(hits, { ...NO_FILTERS, minSize: String(10 * GIB) }),
    ).toHaveLength(1);
    expect(applyFilters(hits, { ...NO_FILTERS, age: "1" })).toHaveLength(1);
  });
});

describe("TestProwlarrSearch: searching through Prowlarr", () => {
  const prowlarrHits: Hit[] = [
    {
      id: "p1",
      title: "Show.Name.S01E01.1080p.WEB.H264-GRP",
      size: 2 * GIB,
      grabs: 3,
      published: hoursAgo(25),
      indexers: [{ id: "prowlarr:1", name: "NZBgeek" }],
      categories: [{ id: 5040, name: "TV/HD" }],
    },
    {
      id: "p2",
      title: "Show.Name.S01E02.1080p.WEB.H264-GRP",
      size: 3 * GIB,
      grabs: 6,
      published: hoursAgo(26),
      indexers: [{ id: "prowlarr:2", name: "DrunkenSlug" }],
      categories: [{ id: 5040, name: "TV/HD" }],
    },
  ];
  const viaProwlarr = {
    "GET /api/v1/indexers": {
      indexers: [],
      search: { mode: "prowlarr", name: "Prowlarr" },
    },
    "GET /api/v1/indexers/search": {
      results: prowlarrHits,
      total: 2,
      indexers: [
        {
          id: "prowlarr",
          name: "Prowlarr",
          status: "ok",
          count: 2,
          elapsed_ms: 80,
        },
      ],
    } satisfies SearchResponse,
  };

  it("offers the search with no indexer of its own, says where it asks and sends one request", async () => {
    const api = setup(viaProwlarr);
    expect(
      await screen.findByText(
        "Searching through Prowlarr, which asks its indexers",
      ),
    ).toBeTruthy();
    expect(screen.queryByText("No indexers to search")).toBeNull();
    const table = await runSearch();
    expect(
      api.calls.filter((c) => c.path === "/api/v1/indexers/search"),
    ).toHaveLength(1);
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(3);
    // Each result names the Prowlarr indexer it came from.
    expect(within(rows[1]!).getByText("NZBgeek")).toBeTruthy();
    expect(within(rows[2]!).getByText("DrunkenSlug")).toBeTruthy();
    // The indexer filter lists the indexers the results came from, not the one source.
    const filter = screen.getByLabelText("Indexer") as HTMLSelectElement;
    expect(
      within(filter)
        .getAllByRole("option")
        .map((o) => o.textContent),
    ).toEqual(["All indexers", "DrunkenSlug", "NZBgeek"]);
    await userEvent.selectOptions(filter, "prowlarr:2");
    expect(within(table).getAllByRole("row")).toHaveLength(2);
  });

  it("adds a result through the normal route", async () => {
    const api = setup({
      ...viaProwlarr,
      "POST /api/v1/indexers/results/p1/add": {
        id: "j1",
        name: prowlarrHits[0]!.title,
        category: "tv",
      },
    });
    const table = await runSearch();
    await userEvent.click(
      within(table).getByRole("button", {
        name: `Add ${prowlarrHits[0]!.title}`,
      }),
    );
    await waitFor(() =>
      expect(
        api.calls.some((c) => c.path === "/api/v1/indexers/results/p1/add"),
      ).toBe(true),
    );
    expect(await screen.findByText("In the queue")).toBeTruthy();
  });

  it("shows Prowlarr's own message when it did not answer", async () => {
    setup({
      ...viaProwlarr,
      "GET /api/v1/indexers/search": {
        results: [],
        total: 0,
        indexers: [
          {
            id: "prowlarr",
            name: "Prowlarr",
            status: "error",
            count: 0,
            error:
              "Prowlarr answered 400 Bad Request: Search failed due to all selected indexers being unavailable",
            elapsed_ms: 40,
          },
        ],
      } satisfies SearchResponse,
    });
    await userEvent.type(await screen.findByLabelText("Search text"), "show");
    await userEvent.click(screen.getByRole("button", { name: "Search" }));
    expect(
      await screen.findByText("Prowlarr did not answer the search"),
    ).toBeTruthy();
    expect(
      screen.getByText(
        /Search failed due to all selected indexers being unavailable/,
      ),
    ).toBeTruthy();
    const status = screen.getByRole("status", {
      name: "How each indexer answered",
    });
    expect(within(status).getByText("Prowlarr: failed")).toBeTruthy();
  });
});

describe("TestTorznabSearch: torrent results next to usenet ones", () => {
  const mixed: Hit[] = [
    {
      id: "u1",
      title: "Show.S03E01.1080p.NZB",
      protocol: "usenet",
      size: 2 * GIB,
      grabs: 9,
      published: hoursAgo(5),
      indexers: [{ id: "a", name: "Alpha" }],
      categories: [{ id: 5040, name: "TV > HD" }],
    },
    {
      id: "t1",
      title: "Show.S03E01.1080p.WEB-SWARM",
      protocol: "torrent",
      seeders: 120,
      peers: 150,
      size: 3 * GIB,
      grabs: 0,
      published: hoursAgo(4),
      indexers: [{ id: "t", name: "Tracker" }],
      categories: [{ id: 5040, name: "TV > HD" }],
    },
    {
      id: "t2",
      title: "Show.S03E01.720p.WEB-THIN",
      protocol: "torrent",
      seeders: 4,
      peers: 6,
      size: GIB,
      grabs: 0,
      published: hoursAgo(6),
      indexers: [{ id: "t", name: "Tracker" }],
      categories: [{ id: 5030, name: "TV > SD" }],
    },
    {
      id: "t3",
      title: "Show.S03E01.480p.WEB-UNKNOWN",
      protocol: "torrent",
      size: GIB / 2,
      grabs: 0,
      published: hoursAgo(7),
      indexers: [{ id: "t", name: "Tracker" }],
      categories: [{ id: 5030, name: "TV > SD" }],
    },
  ];
  const outcome: SearchResponse = {
    results: mixed,
    total: 4,
    indexers: [
      { id: "a", name: "Alpha", status: "ok", count: 1, elapsed_ms: 20 },
      { id: "t", name: "Tracker", status: "ok", count: 3, elapsed_ms: 30 },
    ],
  };

  it("shows the protocol, the seeders and the peers of every result", async () => {
    setup({ "GET /api/v1/indexers/search": outcome });
    const table = await runSearch();
    const rows = within(table).getAllByRole("row");
    expect(rows).toHaveLength(5);
    const head = within(rows[0]!);
    expect(head.getByRole("columnheader", { name: /Protocol/ })).toBeTruthy();
    expect(head.getByRole("button", { name: "Seeders" })).toBeTruthy();
    expect(head.getByRole("columnheader", { name: "Peers" })).toBeTruthy();
    const nzb = within(rows[2]!); // the newest first: the swarm, then the NZB
    expect(nzb.getByText("Usenet")).toBeTruthy();
    expect(nzb.queryByText("Torrent")).toBeNull();
    const swarm = within(rows[1]!);
    expect(swarm.getByText("Show.S03E01.1080p.WEB-SWARM")).toBeTruthy();
    expect(swarm.getByText("Torrent")).toBeTruthy();
    expect(swarm.getByText("120")).toBeTruthy();
    expect(swarm.getByText("150")).toBeTruthy();
    // A torrent has no articles to sample: no health check for it, one for the NZB.
    expect(
      nzb.getByRole("button", {
        name: /Check the health of Show.S03E01.1080p.NZB/,
      }),
    ).toBeTruthy();
    expect(
      swarm.queryByRole("button", { name: /Check the health of/ }),
    ).toBeNull();
  });

  it("sorts by seeders, the largest swarm first and a usenet result last", async () => {
    setup({ "GET /api/v1/indexers/search": outcome });
    const table = await runSearch();
    await userEvent.click(
      within(table).getByRole("button", { name: "Seeders" }),
    );
    const titlesOf = () =>
      within(table)
        .getAllByRole("row")
        .slice(1)
        .map((r) => within(r).getAllByRole("cell")[0]!.textContent ?? "");
    await waitFor(() =>
      expect(titlesOf()[0]).toContain("Show.S03E01.1080p.WEB-SWARM"),
    );
    const order = titlesOf();
    expect(order[1]).toContain("WEB-THIN");
    expect(order[2]).toContain("WEB-UNKNOWN");
    expect(order[3]).toContain("NZB");
    await userEvent.click(
      within(table).getByRole("button", { name: "Seeders" }),
    );
    await waitFor(() => expect(titlesOf()[0]).toContain("NZB"));
  });

  it("adds a torrent through the same route as any result", async () => {
    const api = setup({
      "GET /api/v1/indexers/search": outcome,
      "POST /api/v1/indexers/results/t1/add": {
        id: "job-t",
        name: "Show.S03E01.1080p.WEB-SWARM",
        category: "tv",
        paused: false,
      },
    });
    await runSearch();
    await userEvent.click(
      screen.getByRole("button", { name: "Add Show.S03E01.1080p.WEB-SWARM" }),
    );
    await waitFor(() =>
      expect(api.calls.find((c) => c.path.endsWith("/t1/add"))).toBeTruthy(),
    );
    expect(
      await screen.findByText("Added Show.S03E01.1080p.WEB-SWARM"),
    ).toBeTruthy();
  });

  it("sorts by seeders in the model: a torrent without a figure is above a usenet result", () => {
    const order = sortHits(mixed, "seeders", false).map((h) => h.id);
    expect(order).toEqual(["t1", "t2", "t3", "u1"]);
    expect(sortHits(mixed, "seeders", true).map((h) => h.id)[0]).toBe("u1");
  });
});
