// Fixtures for the password list sources (GONZBD-235), used by mock.ts: a web
// address with a header that works, a file that is gone (its last copy kept)
// and the calls that add, change, refresh and remove a source. No password is
// ever in an answer. State is per test: mockApi calls resetPasswordSourcesMock().

interface Reply {
  body: unknown;
  status: number;
}

const ok = (body: unknown, status = 200): Reply => ({ body, status });

const hoursAgo = (h: number): string =>
  new Date(Date.now() - h * 3_600_000).toISOString();

interface Source {
  id: string;
  name: string;
  kind: "url" | "file";
  url: string;
  path: string;
  header_name: string;
  header_value: string;
  interval: string;
  enabled: boolean;
  count: number;
  fetched_at?: string;
  attempted_at?: string;
  last_error?: string;
}

const initial = (): Source[] => [
  {
    id: "community",
    name: "Community list",
    kind: "url",
    url: "https://lists.example/passwords.txt?REDACTED",
    path: "",
    header_name: "Authorization",
    header_value: "********",
    interval: "daily",
    enabled: true,
    count: 1842,
    fetched_at: hoursAgo(5),
    attempted_at: hoursAgo(5),
  },
  {
    id: "mine",
    name: "My own file",
    kind: "file",
    url: "",
    path: "passwords/mine.txt",
    header_name: "",
    header_value: "",
    interval: "weekly",
    enabled: true,
    count: 36,
    fetched_at: hoursAgo(70),
    attempted_at: hoursAgo(2),
    last_error: "the file does not exist",
  },
];

let sources = initial();
let retry = false;
let nextId = 1;

/** Puts the sources back as a test starts. */
export function resetPasswordSourcesMock(): void {
  sources = initial();
  retry = false;
  nextId = 1;
}

const view = () => ({
  sources,
  retry_encrypted: retry,
  config_dir: "/config",
  max_entries: 10000,
  max_bytes: 1048576,
});

const BASE = "/api/v1/settings/postprocess/password-sources";

/** The routes of the password list sources; null for any other path. */
export function passwordSourcesRoute(
  method: string,
  path: string,
  body: string | null,
): Reply | null {
  if (path !== BASE && !path.startsWith(BASE + "/")) return null;
  const rest = path.slice(BASE.length + 1);
  const input = body ? (JSON.parse(body) as Partial<Source>) : {};
  if (rest === "" && method === "GET") return ok(view());
  if (rest === "" && method === "POST") {
    const s: Source = {
      id: `new-${nextId++}`,
      name: String(input.name ?? ""),
      kind: input.kind ?? "url",
      url: input.url ? input.url.split("?")[0] + "?REDACTED" : "",
      path: input.path ?? "",
      header_name: input.header_name ?? "",
      header_value: input.header_value ? "********" : "",
      interval: input.interval ?? "daily",
      enabled: input.enabled ?? true,
      count: 12,
      fetched_at: new Date().toISOString(),
      attempted_at: new Date().toISOString(),
    };
    sources = [...sources, s];
    return ok(s, 201);
  }
  if (rest === "refresh" && method === "POST")
    return ok({ refreshed: 1, failed: 1, added: 4, retried: 0, sources });
  if (rest === "options" && method === "PUT") {
    retry = Boolean(
      (JSON.parse(body ?? "{}") as { retry_encrypted?: boolean })
        .retry_encrypted,
    );
    return ok(view());
  }
  const [id, action] = rest.split("/");
  const i = sources.findIndex((s) => s.id === id);
  if (i < 0) return ok({ error: "not found" }, 404);
  const cur = sources[i]!;
  if (action === "refresh" && method === "POST") {
    sources = sources.map((s) =>
      s.id === id
        ? {
            ...s,
            fetched_at: new Date().toISOString(),
            attempted_at: new Date().toISOString(),
            last_error: undefined,
          }
        : s,
    );
    return ok(sources[i]);
  }
  if (method === "PUT") {
    const next = { ...cur, ...input, id: cur.id } as Source;
    sources = sources.map((s) => (s.id === id ? next : s));
    return ok(next);
  }
  if (method === "DELETE") {
    sources = sources.filter((s) => s.id !== id);
    return { body: null, status: 204 };
  }
  return null;
}
