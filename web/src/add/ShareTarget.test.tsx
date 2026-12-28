import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { AddDownload } from "./AddDownload.tsx";
import { ShareTarget } from "./ShareTarget.tsx";
import {
  planShare,
  shareIdOf,
  shareIncoming,
  SHARE_CACHE,
  SHARE_KEY,
  takeShare,
  type SharedItem,
} from "./share.ts";
import type { Incoming } from "../shell/incoming.ts";

const file = (name: string, type = "") => new File(["<nzb/>"], name, { type });
const item = (p: Partial<SharedItem>): SharedItem => ({
  title: "",
  text: "",
  url: "",
  files: [],
  ...p,
});

/** A small in-memory CacheStorage: jsdom has none. */
function fakeCaches() {
  const stores = new Map<string, Map<string, Response>>();
  const open = async (name: string) => {
    const m = stores.get(name) ?? new Map<string, Response>();
    stores.set(name, m);
    return {
      match: async (k: string | Request) =>
        m.get(typeof k === "string" ? k : k.url)?.clone(),
      put: async (k: string, r: Response) => void m.set(k, r),
      delete: async (k: string | Request) =>
        m.delete(typeof k === "string" ? k : k.url),
      keys: async () => [...m.keys()].map((url) => ({ url }) as Request),
    };
  };
  vi.stubGlobal("caches", { open });
  return stores;
}

async function stash(
  id: string,
  meta: Record<string, unknown>,
  files: File[] = [],
) {
  const c = await caches.open(SHARE_CACHE);
  for (const [i, f] of files.entries())
    await c.put(`${SHARE_KEY}${id}/${i}`, new Response(f));
  await c.put(`${SHARE_KEY}${id}`, new Response(JSON.stringify(meta)));
}

const ID = "0123456789abcdef-0123456789abcdef";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, "", "/");
});

describe("planShare", () => {
  it("puts one shared URL in the URL tab", () => {
    const p = planShare(item({ url: "https://idx.test/getnzb/abc.nzb?k=1" }));
    expect(p.urlText).toBe("https://idx.test/getnzb/abc.nzb?k=1");
    expect(p.linkText).toBe("");
  });

  it("finds the link an app appends to the text, without trailing punctuation", () => {
    const p = planShare(
      item({ title: "Show", text: "Get it here: https://idx.test/a.nzb." }),
    );
    expect(p.urlText).toBe("https://idx.test/a.nzb");
  });

  it("counts the same link in url and text once", () => {
    const p = planShare(
      item({ url: "https://idx.test/a", text: "see https://idx.test/a" }),
    );
    expect(p.urlText).toBe("https://idx.test/a");
    expect(p.linkText).toBe("");
  });

  it("puts a text with several links in the Link list tab, one per line", () => {
    const p = planShare(
      item({
        text: "https://a.test/1.nzb\nhttps://a.test/2.nzb https://a.test/3",
      }),
    );
    expect(p.urlText).toBe("");
    expect(p.linkText).toBe(
      "https://a.test/1.nzb\nhttps://a.test/2.nzb\nhttps://a.test/3",
    );
  });

  it("keeps an NZB file for the upload list", () => {
    const p = planShare(
      item({ files: [file("Show.nzb", "application/x-nzb")] }),
    );
    expect(p.files.map((f) => f.name)).toEqual(["Show.nzb"]);
    expect(p.empty).toBe(false);
  });

  it("takes magnet links, torrent files and torrent links like any other link and file", () => {
    const p = planShare(
      item({
        text: "magnet:?xt=urn:btih:abc https://t.test/x.torrent",
        files: [file("a.torrent", "application/x-bittorrent"), file("b.nzb")],
      }),
    );
    expect(p.unsupported).toBe(0);
    expect(p.files.map((f) => f.name)).toEqual(["a.torrent", "b.nzb"]);
    expect(p.urlText).toBe("");
    expect(p.linkText.split("\n")).toEqual([
      "magnet:?xt=urn:btih:abc",
      "https://t.test/x.torrent",
    ]);
    expect(p.empty).toBe(false);
  });

  it("ignores other schemes and other files; a share of only those is empty", () => {
    const p = planShare(
      item({
        text: "javascript:alert(1) ftp://x.test/a.nzb file:///etc/passwd",
        files: [file("cat.png", "image/png")],
      }),
    );
    expect(p.empty).toBe(true);
    expect(p.urlText + p.linkText).toBe("");
  });
});

describe("shareIdOf", () => {
  it("accepts only a well-formed id", () => {
    expect(shareIdOf(`?share=${ID}`)).toBe(ID);
    expect(shareIdOf("?share=../../x")).toBe("");
    expect(shareIdOf("")).toBe("");
  });
});

describe("takeShare", () => {
  it("returns the share once and removes it", async () => {
    const stores = fakeCaches();
    await stash(
      ID,
      { at: Date.now(), text: "hello", files: [{ name: "a.nzb", type: "" }] },
      [file("ignored")],
    );
    const got = await takeShare(ID);
    expect(got?.text).toBe("hello");
    expect(got?.files.map((f) => f.name)).toEqual(["a.nzb"]);
    expect(stores.get(SHARE_CACHE)?.size).toBe(0);
    expect(await takeShare(ID)).toBeNull();
  });

  it("refuses a share older than ten minutes and drops it", async () => {
    const stores = fakeCaches();
    await stash(ID, { at: Date.now() - 11 * 60 * 1000, text: "old" });
    expect(await takeShare(ID)).toBeNull();
    expect(stores.get(SHARE_CACHE)?.size).toBe(0);
  });

  it("drops other shares nobody opened in time", async () => {
    const stores = fakeCaches();
    await stash("aaaaaaaaaaaaaaaa-1", { at: 1, text: "stale" });
    await stash(ID, { at: Date.now(), text: "fresh" });
    await takeShare(ID);
    expect(stores.get(SHARE_CACHE)?.size).toBe(0);
  });
});

describe("ShareTarget", () => {
  it("hands the share to the app once and takes the id out of the address", async () => {
    fakeCaches();
    await stash(ID, { at: Date.now(), url: "https://idx.test/a.nzb" });
    window.history.replaceState(null, "", `/?share=${ID}#/add`);
    const got: Incoming[] = [];
    render(<ShareTarget onShare={(i) => got.push(i)} />);
    await waitFor(() => expect(got).toHaveLength(1));
    expect(got[0]!.shared?.urlText).toBe("https://idx.test/a.nzb");
    expect(window.location.search).toBe("");
    expect(window.location.hash).toBe("#/add");
  });

  it("opens Add download with the address a bookmarklet passes, and drops it from the address", async () => {
    window.history.replaceState(
      null,
      "",
      `/?add=${encodeURIComponent("https://idx.test/details/1?x=1")}#/add`,
    );
    const got: Incoming[] = [];
    render(<ShareTarget onShare={(i) => got.push(i)} />);
    await waitFor(() => expect(got).toHaveLength(1));
    expect(got[0]!.shared?.urlText).toBe("https://idx.test/details/1?x=1");
    expect(window.location.search).toBe("");
  });

  it("does nothing without a share id", async () => {
    fakeCaches();
    const onShare = vi.fn();
    render(<ShareTarget onShare={onShare} />);
    await new Promise((r) => setTimeout(r, 20));
    expect(onShare).not.toHaveBeenCalled();
  });

  it("does nothing inside a frame, where another site could have put it", async () => {
    fakeCaches();
    const id = "fedcba9876543210-fedcba9876543210";
    await stash(id, { at: Date.now(), url: "https://idx.test/a" });
    window.history.replaceState(null, "", `/?share=${id}`);
    const top = Object.getOwnPropertyDescriptor(window, "top");
    Object.defineProperty(window, "top", { value: {}, configurable: true });
    const onShare = vi.fn();
    render(<ShareTarget onShare={onShare} />);
    await new Promise((r) => setTimeout(r, 20));
    if (top) Object.defineProperty(window, "top", top);
    expect(onShare).not.toHaveBeenCalled();
  });
});

describe("Add download with a share", () => {
  function open(i: Incoming) {
    const api = mockApi({
      "GET /api/v1/categories": { categories: [] },
      "GET /api/v1/storage": { dirs: [] },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(
      <AddDownload open onClose={() => {}} onAdded={() => {}} incoming={i} />,
    );
    return api;
  }

  it("fills the Link list tab with several links and sends nothing", async () => {
    const api = open(
      shareIncoming(
        planShare(item({ text: "https://a.test/1\nhttps://a.test/2" })),
      ),
    );
    const box = await screen.findByLabelText("Links", { exact: true });
    expect((box as HTMLTextAreaElement).value).toBe(
      "https://a.test/1\nhttps://a.test/2",
    );
    expect(screen.getByText("Shared to Gonzo")).toBeTruthy();
    expect(api.calls.filter((c) => c.method === "POST")).toEqual([]);
  });

  it("fills the URL tab with one link and does not check or fetch it", async () => {
    const api = open(
      shareIncoming(planShare(item({ url: "https://idx.test/getnzb/a.nzb" }))),
    );
    const box = await screen.findByDisplayValue(
      "https://idx.test/getnzb/a.nzb",
    );
    expect(box).toBeTruthy();
    expect(api.calls.filter((c) => c.method === "POST")).toEqual([]);
  });

  it("puts a shared NZB file in the upload list and submits nothing", async () => {
    const api = mockApi({
      "GET /api/v1/categories": { categories: [] },
      "GET /api/v1/storage": { dirs: [] },
      "POST /api/v1/jobs/check-duplicates": {
        items: [
          {
            index: 0,
            name: "Show",
            bytes: 1,
            hash: "h",
            category_guess: "",
            matches: [],
          },
        ],
        duplicate_actions: {},
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(
      <AddDownload
        open
        onClose={() => {}}
        onAdded={() => {}}
        incoming={shareIncoming(planShare(item({ files: [file("Show.nzb")] })))}
      />,
    );
    await screen.findByRole("list", { name: "Files to add" });
    expect(api.calls.some((c) => c.path === "/api/v1/jobs")).toBe(false);
  });

  it("puts a shared magnet link in the URL tab like any link", async () => {
    open(shareIncoming(planShare(item({ text: "magnet:?xt=urn:btih:abc" }))));
    expect(
      await screen.findByDisplayValue(/magnet:\?xt=urn:btih:abc/),
    ).toBeTruthy();
    expect(screen.queryByText(/not supported yet/)).toBeNull();
  });

  it("says so when nothing in the share could be added", async () => {
    open(shareIncoming(planShare(item({ text: "just words" }))));
    expect(
      await screen.findByText(/Nothing in the share could be added/),
    ).toBeTruthy();
  });
});
