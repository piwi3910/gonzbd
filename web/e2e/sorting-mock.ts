// Fixtures for the Sorting pane (GONZBD-191), used by mock.ts: two sorters, a preview that
// reads the sample name the way the server does for the few names the tests use. State is per
// test: mockApi calls resetSortingMock().

interface Reply {
  body: unknown;
  status: number;
}

const ok = (body: unknown, status = 200): Reply => ({ body, status });

const MIB = 1024 * 1024;

interface Sorter {
  id: string;
  name: string;
  position: number;
  enabled: boolean;
  categories: string[];
  types: string[];
  min_size: number;
  multipart_label: string;
  format: string;
  include_api: boolean;
}

const initial = (): Sorter[] => [
  {
    id: "tv",
    name: "TV shows",
    position: 0,
    enabled: true,
    categories: ["tv"],
    types: ["tv", "date"],
    min_size: 50 * MIB,
    multipart_label: "",
    format: "%sn/Season %s/%sn - S%0sE%0e.%ext",
    include_api: false,
  },
  {
    id: "movies",
    name: "Movies",
    position: 1,
    enabled: true,
    categories: ["movies"],
    types: ["movie"],
    min_size: 100 * MIB,
    multipart_label: " - CD%1",
    format: "%sn (%y)/%sn (%y).%ext",
    include_api: true,
  },
];

let sorters = initial();
let nextId = 10;

export function resetSortingMock(): void {
  sorters = initial();
  nextId = 10;
}

/** The few tokens the sample names of the tests need; the server knows them all. */
function fill(format: string, kind: string): string {
  const tv = kind === "tv";
  const values: [string, string][] = [
    ["%ext", "ext"],
    ["%sn", tv ? "Some Show" : "Some Movie"],
    ["%y", tv ? "" : "2020"],
    ["%0s", tv ? "02" : ""],
    ["%0e", tv ? "05" : ""],
    ["%en", tv ? "The Reckoning" : ""],
    ["%s", tv ? "2" : ""],
    ["%e", tv ? "5" : ""],
    ["%r", "1080p"],
  ];
  let out = format;
  for (const [k, v] of values) out = out.split(k).join(v);
  return out.replace(/\(\)/g, "").replace(/ +/g, " ");
}

function preview(body: Record<string, unknown>): unknown {
  const name = String(body.name ?? "");
  const tv = /S\d\dE\d\d/i.test(name);
  const kind = tv ? "tv" : /\b(19|20)\d\d\b/.test(name) ? "movie" : "unknown";
  const out = {
    kind,
    title: tv ? "Some Show" : kind === "movie" ? "Some Movie" : "",
    season: tv ? 2 : 0,
    episodes: tv ? [5] : [],
    year: kind === "movie" ? 2020 : 0,
    resolution: /1080p/i.test(name) ? "1080p" : "",
    episode_title: tv ? "The Reckoning" : "",
    season_pack: false,
  };
  const render = (format: string) => {
    const p = fill(format, kind);
    return format.endsWith(".%ext")
      ? { path: p.replace(/\.ext$/, "") + ".ext", renames_files: true }
      : { path: p + "/", renames_files: false };
  };
  if (typeof body.format === "string")
    return { ...out, matched: null, skipped: [], ...render(body.format) };
  const category = String(body.category ?? "");
  const skipped: { id: string; name: string; reason: string }[] = [];
  for (const s of sorters) {
    const why = !s.enabled
      ? "disabled"
      : s.categories.length > 0 && !s.categories.includes(category || "*")
        ? "category"
        : s.types.length > 0 && !s.types.includes(kind)
          ? "type"
          : body.via_api === true && !s.include_api
            ? "api"
            : "";
    if (why) {
      skipped.push({ id: s.id, name: s.name, reason: why });
      continue;
    }
    return {
      ...out,
      matched: { id: s.id, name: s.name },
      skipped,
      ...render(s.format),
    };
  }
  return {
    ...out,
    matched: null,
    skipped,
    path: "",
    renames_files: false,
  };
}

export function sortingRoute(
  method: string,
  path: string,
  body: string | null,
): Reply | undefined {
  if (!path.startsWith("/api/v1/sorters")) return undefined;
  const parts = path.split("/"); // "", api, v1, sorters, {id}
  const json = (): Record<string, unknown> => JSON.parse(body ?? "{}");
  const list = () => ({
    sorters,
    types: ["tv", "date", "movie", "unknown"],
  });
  switch (`${method} ${path}`) {
    case "GET /api/v1/sorters":
      return ok(list());
    case "POST /api/v1/sorters": {
      const s = {
        ...initial()[0]!,
        ...json(),
        id: `sorter-${nextId++}`,
        position: sorters.length,
      } as Sorter;
      sorters = [...sorters, s];
      return ok(s, 201);
    }
    case "PUT /api/v1/sorters/order": {
      const ids = json().ids as string[];
      sorters = [
        ...ids.map((id) => sorters.find((s) => s.id === id)!),
        ...sorters.filter((s) => !ids.includes(s.id)),
      ].map((s, i) => ({ ...s, position: i }));
      return ok(list());
    }
    case "POST /api/v1/sorters/preview":
      return ok(preview(json()));
  }
  const s = sorters.find((x) => x.id === parts[4]);
  if (!s) return { body: { error: "not found" }, status: 404 };
  if (method === "GET") return ok(s);
  if (method === "PUT") {
    Object.assign(s, json());
    return ok(s);
  }
  if (method === "DELETE") {
    sorters = sorters.filter((x) => x !== s);
    return { body: null, status: 204 };
  }
  return undefined;
}
