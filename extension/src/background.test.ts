import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { installFakeChrome } from "./fakechrome.ts";

const SETTINGS = {
  address: "https://g.example",
  key: "K",
  catchNzb: true,
  catchTorrent: false,
  catchMagnet: false,
};
const ORIGIN = "https://g.example/*";

function reply(status: number, body: unknown) {
  return vi.fn(async () => new Response(JSON.stringify(body), { status }));
}

async function boot(
  opts: {
    origins?: string[];
    permissions?: string[];
    settings?: Partial<typeof SETTINGS>;
  } = {},
) {
  vi.resetModules();
  const f = installFakeChrome({
    granted: {
      origins: opts.origins ?? [ORIGIN],
      permissions: opts.permissions ?? ["downloads"],
    },
  });
  Object.assign(f.store, SETTINGS, opts.settings);
  const bg = await import("./background.ts");
  return { f, bg };
}

afterEach(() => vi.unstubAllGlobals());

describe("context menu", () => {
  it("offers a category submenu when the key can list categories", async () => {
    vi.stubGlobal(
      "fetch",
      reply(200, {
        categories: [{ name: "*" }, { name: "tv" }, { name: "movies" }],
      }),
    );
    const { f, bg } = await boot();
    await bg.rebuildMenus();
    const link = f.created.filter((c) =>
      String(c.id).startsWith("gonzbd-link"),
    );
    expect(link.map((c) => c.id)).toEqual([
      "gonzbd-link",
      "gonzbd-link:",
      "gonzbd-link:tv",
      "gonzbd-link:movies",
    ]);
    expect(link[0]?.contexts).toEqual(["link"]);
    expect(
      f.created.some(
        (c) => c.id === "gonzbd-selection" && c.contexts?.[0] === "selection",
      ),
    ).toBe(true);
  });

  it("is a single entry when the key cannot list categories (NZB-only key)", async () => {
    vi.stubGlobal("fetch", reply(403, { error: "forbidden" }));
    const { f, bg } = await boot();
    await bg.rebuildMenus();
    expect(f.created.map((c) => c.id)).toEqual([
      "gonzbd-link",
      "gonzbd-selection",
    ]);
  });

  it("is a single entry before setup, and asks gonzbd nothing", async () => {
    const fetchMock = reply(200, {});
    vi.stubGlobal("fetch", fetchMock);
    const { f, bg } = await boot({ settings: { address: "", key: "" } });
    await bg.rebuildMenus();
    expect(f.created).toHaveLength(2);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("reads a menu id back into the menu and the category", async () => {
    const { bg } = await boot();
    expect(bg.parseMenuId("gonzbd-link")).toEqual({
      menu: "gonzbd-link",
      category: "",
    });
    expect(bg.parseMenuId("gonzbd-link:")).toEqual({
      menu: "gonzbd-link",
      category: "",
    });
    expect(bg.parseMenuId("gonzbd-link:tv:hd")).toEqual({
      menu: "gonzbd-link",
      category: "tv:hd",
    });
    expect(bg.parseMenuId("gonzbd-selection:movies")).toEqual({
      menu: "gonzbd-selection",
      category: "movies",
    });
    expect(bg.parseMenuId("other")).toBeNull();
  });

  it("a click on a link sends that link with the chosen category and notifies", async () => {
    const fetchMock = reply(201, {});
    vi.stubGlobal("fetch", fetchMock);
    const { f } = await boot();
    await f.fake.contextMenus.onClicked.emit({
      menuItemId: "gonzbd-link:tv",
      linkUrl: "https://i.example/a.nzb",
    });
    await vi.waitFor(() => expect(f.notifications).toHaveLength(1));
    const [url, init] = fetchMock.mock.calls[0] as unknown as [
      string,
      RequestInit,
    ];
    expect(url).toBe("https://g.example/api/v1/jobs");
    expect((init.body as FormData).get("category")).toBe("tv");
    expect(f.notifications[0]?.message).toBe("sent|1");
  });

  it("a click on a selection sends the links of the selected text only", async () => {
    const fetchMock = reply(200, {
      items: [{ status: "added" }, { status: "added" }],
      added: 2,
    });
    vi.stubGlobal("fetch", fetchMock);
    const { f } = await boot();
    await f.fake.contextMenus.onClicked.emit({
      menuItemId: "gonzbd-selection",
      selectionText:
        "a https://i.example/1.nzb and https://i.example/2.nzb done",
    });
    await vi.waitFor(() => expect(f.notifications).toHaveLength(1));
    const [url, init] = fetchMock.mock.calls[0] as unknown as [
      string,
      RequestInit,
    ];
    expect(url).toBe("https://g.example/api/v1/jobs/links");
    expect(JSON.parse(String(init.body))).toEqual({
      links: ["https://i.example/1.nzb", "https://i.example/2.nzb"],
    });
  });
});

describe("downloads", () => {
  const item = {
    id: 7,
    url: "https://i.example/get/a.nzb",
    finalUrl: "https://i.example/get/a.nzb",
  };

  it("an .nzb download is cancelled, erased and handed to gonzbd when catching is on", async () => {
    vi.stubGlobal("fetch", reply(201, {}));
    const { f } = await boot();
    await f.fake.downloads.onCreated.emit(item);
    await vi.waitFor(() => expect(f.notifications).toHaveLength(1));
    expect(f.downloads.cancel).toHaveBeenCalledWith(7);
    expect(f.downloads.erase).toHaveBeenCalledWith({ id: 7 });
    expect(f.downloads.download).not.toHaveBeenCalled();
  });

  it("is left alone when catching is off", async () => {
    const fetchMock = reply(201, {});
    vi.stubGlobal("fetch", fetchMock);
    const { f } = await boot({ settings: { catchNzb: false } });
    await f.fake.downloads.onCreated.emit(item);
    await new Promise((r) => setTimeout(r, 20));
    expect(f.downloads.cancel).not.toHaveBeenCalled();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("a .torrent download follows its own switch", async () => {
    vi.stubGlobal(
      "fetch",
      reply(200, { items: [{ status: "unsupported" }], unsupported: 1 }),
    );
    const { f } = await boot({
      settings: { catchNzb: true, catchTorrent: false },
    });
    await f.fake.downloads.onCreated.emit({
      id: 8,
      url: "https://i.example/a.torrent",
    });
    await new Promise((r) => setTimeout(r, 20));
    expect(f.downloads.cancel).not.toHaveBeenCalled();
  });

  it("gives the file back to the browser when gonzbd does not take it, and does not catch it twice", async () => {
    vi.stubGlobal("fetch", reply(401, { error: "unauthorized" }));
    const { f } = await boot();
    await f.fake.downloads.onCreated.emit(item);
    await vi.waitFor(() =>
      expect(f.downloads.download).toHaveBeenCalledWith({ url: item.url }),
    );
    expect(f.notifications[0]?.message).toBe("errUnauthorized");
    // The browser starts the new download: it is not caught again.
    await f.fake.downloads.onCreated.emit({ ...item, id: 9 });
    await new Promise((r) => setTimeout(r, 20));
    expect(f.downloads.cancel).toHaveBeenCalledTimes(1);
  });

  it("listens only when the downloads permission is granted", async () => {
    const { f } = await boot({ permissions: [] });
    expect(f.fake.downloads.onCreated.addListener).not.toHaveBeenCalled();
  });
});

describe("magnet click script", () => {
  beforeEach(() => vi.resetModules());

  it("is registered only when switched on and permitted, and removed after", async () => {
    const { f, bg } = await boot({
      settings: { catchMagnet: true },
      permissions: ["scripting"],
      origins: [ORIGIN, "http://*/*", "https://*/*"],
    });
    await bg.syncMagnetScript();
    expect(f.fake.scripting.registerContentScripts).toHaveBeenCalledTimes(1);
    f.store.catchMagnet = false;
    f.fake.scripting.getRegisteredContentScripts.mockResolvedValue([
      { id: "gonzbd-magnet" },
    ]);
    await bg.syncMagnetScript();
    expect(f.fake.scripting.unregisterContentScripts).toHaveBeenCalledWith({
      ids: ["gonzbd-magnet"],
    });
  });

  it("is not registered without the permission", async () => {
    const { f, bg } = await boot({
      settings: { catchMagnet: true },
      permissions: [],
    });
    await bg.syncMagnetScript();
    expect(f.fake.scripting.registerContentScripts).not.toHaveBeenCalled();
  });

  it("sends a magnet link from the page script, and refuses messages from elsewhere", async () => {
    const fetchMock = reply(200, {
      items: [{ status: "unsupported", reason: "not supported yet" }],
      unsupported: 1,
    });
    vi.stubGlobal("fetch", fetchMock);
    const { f } = await boot({ settings: { catchMagnet: true } });
    const respond = vi.fn();
    const listener = f.fake.runtime.onMessage.addListener.mock
      .calls[0]?.[0] as unknown as (...a: unknown[]) => boolean;
    expect(
      listener(
        { type: "add", links: ["magnet:?xt=urn:btih:a"] },
        { id: "someone-else" },
        respond,
      ),
    ).toBe(false);
    expect(fetchMock).not.toHaveBeenCalled();
    expect(
      listener(
        {
          type: "add",
          links: ["magnet:?xt=urn:btih:a", "javascript:alert(1)"],
        },
        { id: "test-extension" },
        respond,
      ),
    ).toBe(true);
    await vi.waitFor(() => expect(respond).toHaveBeenCalled());
    const [url, init] = fetchMock.mock.calls[0] as unknown as [
      string,
      RequestInit,
    ];
    expect(url).toBe("https://g.example/api/v1/jobs/links");
    expect(JSON.parse(String(init.body)).links).toEqual([
      "magnet:?xt=urn:btih:a",
    ]);
    expect(f.notifications[0]?.message).toBe("unsupported");
  });
});
