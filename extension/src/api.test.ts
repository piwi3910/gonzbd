import { describe, expect, it, vi } from "vitest";
import { ApiError, GonzbdClient, normalizeBase } from "./api.ts";

function json(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function client(
  handler: (url: string, init: RequestInit) => Response | Promise<Response>,
) {
  const f = vi.fn(async (url: string | URL | Request, init?: RequestInit) =>
    handler(String(url), init ?? {}),
  );
  return {
    c: new GonzbdClient(
      "https://g.example/",
      "KEY123",
      f as unknown as typeof fetch,
    ),
    f,
  };
}

const header = (init: RequestInit, name: string) =>
  new Headers(init.headers).get(name);

describe("normalizeBase", () => {
  it("keeps the origin and a path, drops the trailing slash", () => {
    expect(normalizeBase("https://g.example:8080/")).toEqual({
      base: "https://g.example:8080",
      origin: "https://g.example:8080",
    });
    expect(normalizeBase(" http://g.example/gonzbd/ ")).toEqual({
      base: "http://g.example/gonzbd",
      origin: "http://g.example",
    });
  });

  it.each([
    "",
    "g.example",
    "ftp://g.example",
    "https://u:p@g.example",
    "javascript:alert(1)",
  ])("refuses %j", (a) => {
    expect(() => normalizeBase(a)).toThrow(ApiError);
  });
});

describe("GonzbdClient", () => {
  it("sends the key in X-Api-Key, never in the URL, and sends no cookies", async () => {
    const { c, f } = client(() => json(200, { categories: [] }));
    await c.listCategories();
    const [url, init] = f.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("https://g.example/api/v1/categories");
    expect(url).not.toContain("KEY123");
    expect(header(init, "X-Api-Key")).toBe("KEY123");
    expect(init.credentials).toBe("omit");
  });

  it("lists categories without the default one", async () => {
    const { c } = client(() =>
      json(200, {
        categories: [{ name: "*" }, { name: "tv" }, { name: "movies" }],
      }),
    );
    expect(await c.listCategories()).toEqual(["tv", "movies"]);
  });

  it("test: an add-only key passes and sees the categories", async () => {
    const { c, f } = client((url) =>
      url.endsWith("/jobs/check-duplicates")
        ? json(200, { items: [] })
        : json(200, { categories: [{ name: "tv" }] }),
    );
    expect(await c.test()).toEqual({
      canListCategories: true,
      categories: ["tv"],
    });
    const [url, init] = f.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("https://g.example/api/v1/jobs/check-duplicates");
    expect(init.method).toBe("POST");
    expect((init.body as FormData).get("url")).toContain("example.invalid");
  });

  it("test: an NZB-only key passes but cannot list categories", async () => {
    const { c } = client((url) =>
      url.endsWith("/jobs/check-duplicates")
        ? json(200, { items: [] })
        : json(403, { error: "forbidden" }),
    );
    expect(await c.test()).toEqual({
      canListCategories: false,
      categories: [],
    });
  });

  it("test: reports an unknown key, a key without the add scope, a wrong address and a down server", async () => {
    await expect(
      client(() => json(401, { error: "unauthorized" })).c.test(),
    ).rejects.toMatchObject({ code: "unauthorized" });
    await expect(
      client(() => json(403, { error: "no" })).c.test(),
    ).rejects.toMatchObject({ code: "forbidden" });
    await expect(
      client(() => json(500, { error: "boom" })).c.test(),
    ).rejects.toMatchObject({ code: "server", status: 500 });
    await expect(
      client(() => new Response("<html>", { status: 404 })).c.test(),
    ).rejects.toMatchObject({ code: "server", status: 404 });
    await expect(
      client(() => {
        throw new TypeError("failed to fetch");
      }).c.test(),
    ).rejects.toMatchObject({ code: "network" });
  });

  it("addUrl posts the link and the category as a form", async () => {
    const { c, f } = client(() => json(201, { ids: ["j1"] }));
    expect(await c.addUrl("https://i.example/a.nzb", "tv")).toMatchObject({
      added: 1,
    });
    const [url, init] = f.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("https://g.example/api/v1/jobs");
    expect(init.method).toBe("POST");
    const form = init.body as FormData;
    expect(form.get("url")).toBe("https://i.example/a.nzb");
    expect(form.get("category")).toBe("tv");
  });

  it("addUrl leaves the category out when none is chosen, and reads a 409 as a duplicate", async () => {
    const { c, f } = client(() =>
      json(409, { error: "duplicate", reason: "duplicate", existing_id: "j0" }),
    );
    expect(await c.addUrl("https://i.example/a.nzb")).toMatchObject({
      added: 0,
      duplicates: 1,
    });
    const body = f.mock.calls[0]?.[1]?.body as FormData;
    expect(body.has("category")).toBe(false);
  });

  it("addLinks posts JSON to /jobs/links and reads the counts", async () => {
    const { c, f } = client(() =>
      json(200, {
        items: [
          { status: "added" },
          { status: "unsupported", reason: "not supported yet" },
        ],
        added: 1,
        unsupported: 1,
      }),
    );
    const r = await c.addLinks(
      ["https://i.example/a.nzb", "magnet:?xt=urn:btih:a"],
      "movies",
    );
    expect(r).toMatchObject({
      added: 1,
      unsupported: 1,
      reason: "not supported yet",
    });
    const [url, init] = f.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("https://g.example/api/v1/jobs/links");
    expect(header(init, "Content-Type")).toBe("application/json");
    expect(JSON.parse(String(init.body))).toEqual({
      links: ["https://i.example/a.nzb", "magnet:?xt=urn:btih:a"],
      category: "movies",
    });
  });

  it("addLinks refuses an answer that is not a link list", async () => {
    await expect(
      client(() => json(200, { hello: 1 })).c.addLinks([
        "https://i.example/a.nzb",
      ]),
    ).rejects.toMatchObject({ code: "bad_response" });
  });

  it("send: a single NZB or plain link uses the URL add endpoint", async () => {
    for (const link of [
      "https://i.example/a.nzb",
      "https://i.example/api?id=1",
    ]) {
      const { c, f } = client(() => json(201, {}));
      await c.send([link]);
      expect(f.mock.calls[0]?.[0]).toBe("https://g.example/api/v1/jobs");
    }
  });

  it("send: several links, magnet and .torrent use the link list", async () => {
    const answer = () => json(200, { items: [], added: 0 });
    for (const links of [
      ["https://i.example/a.nzb", "https://i.example/b.nzb"],
      ["magnet:?xt=urn:btih:a"],
      ["https://i.example/a.torrent"],
    ]) {
      const { c, f } = client(answer);
      await c.send(links);
      expect(f.mock.calls[0]?.[0]).toBe("https://g.example/api/v1/jobs/links");
    }
  });

  it("does not follow redirects (the key would go along)", async () => {
    const { c, f } = client(() => json(200, { categories: [] }));
    await c.listCategories();
    expect(f.mock.calls[0]?.[1]?.redirect).toBe("error");
  });

  it("works below a path prefix", async () => {
    const f = vi.fn(async (_url: string) => json(200, { categories: [] }));
    await new GonzbdClient(
      "https://g.example/gonzbd/",
      "K",
      f as unknown as typeof fetch,
    ).listCategories();
    expect(f.mock.calls[0]?.[0]).toBe(
      "https://g.example/gonzbd/api/v1/categories",
    );
  });
});
