import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { AddDownload } from "./AddDownload.tsx";
import {
  detectKind,
  linkLines,
  type LinkListResult,
  type Source,
} from "./actions.ts";

const categories = [
  { name: "*", dir: "", priority: 0, post_process: 3 },
  { name: "tv", dir: "tv", priority: 0, post_process: 3 },
];

const answer: LinkListResult = {
  added: 1,
  duplicates: 2,
  invalid: 1,
  unsupported: 1,
  ids: ["nzo_1", "nzo_2"],
  max: 100,
  items: [
    {
      line: 1,
      url: "https://x.test/a.nzb",
      status: "added",
      id: "nzo_1",
      name: "Show.S01E01",
    },
    {
      line: 2,
      url: "https://x.test/b.nzb",
      status: "duplicate",
      existing_id: "nzo_0",
      existing_name: "Show.S01E02",
      duplicate_action: "refuse",
    },
    {
      line: 3,
      url: "https://x.test/c.nzb",
      status: "duplicate",
      id: "nzo_2",
      name: "Show.S01E03",
      existing_id: "nzo_0",
      existing_name: "Show.S01E03.old",
      duplicate_action: "pause",
    },
    {
      line: 4,
      url: "magnet:?xt=urn:btih:abc",
      status: "unsupported",
      reason: "not supported yet",
    },
    {
      line: 5,
      url: "https://x.test/gone",
      status: "invalid",
      reason: "the server answered 404 Not Found",
    },
  ],
};

function setup(
  reply: (body: Record<string, unknown>) => unknown = () => answer,
) {
  const onAdded = vi.fn();
  const onClose = vi.fn();
  const api = mockApi({
    "GET /api/v1/categories": { categories },
    "GET /api/v1/storage": { dirs: [] },
    "POST /api/v1/jobs/links": ({ init }: { init: RequestInit | undefined }) =>
      reply(JSON.parse(String(init?.body))),
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<AddDownload open onClose={onClose} onAdded={onAdded} />);
  return { ...api, onAdded, onClose };
}

const posts = (calls: { method: string; path: string; body: unknown }[]) =>
  calls.filter((c) => c.method === "POST" && c.path === "/api/v1/jobs/links");

async function openLinks() {
  await userEvent.click(screen.getByRole("tab", { name: "Link list" }));
}

async function paste(text: string) {
  await userEvent.click(screen.getByLabelText("Links"));
  await userEvent.paste(text);
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("linkLines", () => {
  it("keeps one link per line and drops blank and # lines", () => {
    expect(
      linkLines("﻿# list\r\nhttp://a/1\r\n\r\n  http://b/2  \n#x\n"),
    ).toEqual(["http://a/1", "http://b/2"]);
  });
});

describe("Add download: link list", () => {
  it("counts the links, sends one request with the shared options and lists every line", async () => {
    const { calls, onAdded } = setup();
    await screen.findByRole("option", { name: "tv" });
    await openLinks();
    expect(
      (screen.getByRole("button", { name: "Add 0 links" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    await paste(
      "# my season\nhttps://x.test/a.nzb\n\nhttps://x.test/b.nzb\nmagnet:?xt=urn:btih:abc\n",
    );
    expect(screen.getByText("3 links")).toBeTruthy();
    await userEvent.selectOptions(screen.getByLabelText("Category"), "tv");
    await userEvent.click(screen.getByRole("radio", { name: "High" }));
    await userEvent.click(screen.getByRole("button", { name: "Add 3 links" }));

    const list = await screen.findByRole("list", { name: "Result per link" });
    const sent = JSON.parse(String(posts(calls)[0]!.body)) as Record<
      string,
      unknown
    >;
    expect(sent.category).toBe("tv");
    expect(sent.priority).toBe(1);
    expect(sent.text).toContain("magnet:");
    expect(sent.start_paused).toBeUndefined();

    const rows = within(list).getAllByRole("listitem");
    expect(rows).toHaveLength(5);
    expect(within(rows[0]!).getByText("Added")).toBeTruthy();
    expect(
      within(rows[0]!).getByRole("link", { name: "Show.S01E01" }),
    ).toBeTruthy();
    expect(within(rows[1]!).getByText("Skipped, duplicate")).toBeTruthy();
    expect(
      within(rows[1]!).getByText("Skipped: a copy of Show.S01E02"),
    ).toBeTruthy();
    expect(within(rows[2]!).getByText("Added, duplicate")).toBeTruthy();
    expect(
      within(rows[2]!).getByText(/Added paused: a copy of Show.S01E03.old/),
    ).toBeTruthy();
    expect(within(rows[3]!).getByText("Not supported yet")).toBeTruthy();
    expect(within(rows[4]!).getByText("Invalid")).toBeTruthy();
    expect(
      within(rows[4]!).getByText("the server answered 404 Not Found"),
    ).toBeTruthy();
    expect(screen.getByRole("status").textContent).toContain("2 jobs added");
    expect(screen.getByRole("status").textContent).toContain("3 lines skipped");
    // Only the jobs that exist are announced, once.
    expect(onAdded).toHaveBeenCalledTimes(1);
    expect(onAdded).toHaveBeenCalledWith(2, false);
    // The dialog stays open on the result until the user is done.
    expect(screen.getByRole("button", { name: "Done" })).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Back to the list" }),
    );
    expect(
      (screen.getByLabelText("Links") as HTMLTextAreaElement).value,
    ).toContain("https://x.test/a.nzb");
  });

  it("reads a .txt file into the list and adds it paused", async () => {
    const { calls, onAdded } = setup(() => ({
      ...answer,
      ids: ["nzo_1"],
      items: [answer.items[0]!],
    }));
    await openLinks();
    const file = new File(
      ["https://x.test/a.nzb\nhttps://x.test/b.nzb\n"],
      "season.txt",
      { type: "text/plain" },
    );
    fireEvent.change(screen.getByLabelText("Text file with links"), {
      target: { files: [file] },
    });
    await screen.findByText("2 links");
    await userEvent.click(screen.getByRole("button", { name: "Add paused" }));
    await screen.findByRole("list", { name: "Result per link" });
    const sent = JSON.parse(String(posts(calls)[0]!.body)) as Record<
      string,
      unknown
    >;
    expect(sent.start_paused).toBe(true);
    expect(String(sent.text)).toContain("b.nzb");
    expect(onAdded).toHaveBeenCalledWith(1, true);
  });

  it("refuses a list over the limit before sending it", async () => {
    const { calls } = setup();
    await openLinks();
    await paste(
      Array.from({ length: 101 }, (_, i) => `https://x.test/${i}.nzb`).join(
        "\n",
      ),
    );
    expect(
      screen.getByText(/101 links; a list takes at most 100/),
    ).toBeTruthy();
    expect(
      (
        screen.getByRole("button", {
          name: "Add 101 links",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    expect(posts(calls)).toHaveLength(0);
  });

  it("shows the server's refusal and keeps the list", async () => {
    setup(
      () =>
        new Response(JSON.stringify({ error: "no links" }), { status: 400 }),
    );
    await openLinks();
    await paste("https://x.test/a.nzb");
    await userEvent.click(screen.getByRole("button", { name: "Add 1 link" }));
    await waitFor(() =>
      expect(screen.getByText("Could not add the downloads")).toBeTruthy(),
    );
    expect(
      (screen.getByLabelText("Links") as HTMLTextAreaElement).value,
    ).toContain("a.nzb");
  });
});

// GONZBD-223: every download has a source kind, detected and shown before it is added.
describe("detectKind", () => {
  const url = (u: string): Source => ({ kind: "url", url: u });
  const file = (name: string): Source => ({
    kind: "file",
    file: new File(["x"], name),
  });
  it("tells an NZB, an NZB URL, a torrent and a remote file apart", () => {
    // Fails if a magnet link or a .torrent is taken for an NZB, or an http(s) URL for anything but the NZB-URL path.
    expect(detectKind(file("a.nzb"))).toEqual({ kind: "nzb", supported: true });
    expect(detectKind(file("a.NZB.gz"))).toEqual({
      kind: "nzb",
      supported: true,
    });
    expect(detectKind(url("https://x.test/getnzb/abc?apikey=k"))).toEqual({
      kind: "nzb",
      supported: true,
      viaUrl: true,
    });
    // A link whose path names a file starts as a web file (GONZBD-224); an NZB name never does.
    expect(detectKind(url("https://x.test/files/movie.mkv"))).toMatchObject({
      kind: "http",
      supported: true,
      viaUrl: true,
    });
    expect(detectKind(url("https://x.test/files/a.nzb.gz"))).toMatchObject({
      kind: "nzb",
    });
    for (const torrent of [
      file("show.torrent"),
      url("magnet:?xt=urn:btih:abc"),
      url("  MAGNET:?xt=urn:btih:abc"),
      url("https://t.test/dl/show.TORRENT?pk=1"),
    ])
      expect(detectKind(torrent)).toMatchObject({
        kind: "torrent",
        supported: true,
      });
    for (const remote of [
      "ftp://h.test/a",
      "sftp://h.test/a",
      "s3://bucket/key",
      "webdavs://h.test/a",
    ])
      expect(detectKind(url(remote))).toMatchObject({
        kind: "remote",
        supported: true,
      });
  });
});

describe("Add download: Metalink", () => {
  const url = (u: string): Source => ({ kind: "url", url: u });
  it("takes a .meta4 or .metalink file or link for a Metalink, not for an NZB or a web file", () => {
    // Fails if a Metalink is checked as an NZB, offered the web file switch, or told apart by anything but its name.
    expect(
      detectKind({ kind: "file", file: new File(["x"], "files.META4") }),
    ).toMatchObject({ kind: "http", supported: true, metalink: true });
    expect(
      detectKind({ kind: "file", file: new File(["x"], "old.metalink") }),
    ).toMatchObject({ metalink: true });
    expect(
      detectKind(url("https://x.test/dl/files.meta4?token=1")),
    ).toMatchObject({ kind: "http", metalink: true, viaUrl: true });
    expect(
      detectKind({ kind: "file", file: new File(["x"], "a.nzb") }),
    ).toEqual({ kind: "nzb", supported: true });
    expect(
      detectKind(url("https://x.test/files/movie.mkv")).metalink,
    ).toBeUndefined();
  });
});

describe("Add download: source kind", () => {
  function kindSetup() {
    const onAdded = vi.fn();
    const checked: string[][] = [];
    const api = mockApi({
      "GET /api/v1/categories": { categories },
      "GET /api/v1/storage": { dirs: [] },
      "POST /api/v1/jobs/check-health": ({ init }: { init?: RequestInit }) => {
        const f = init?.body as FormData;
        return {
          items: [...f.getAll("nzb"), ...f.getAll("url")].map((_, i) => ({
            index: i,
            checked: false,
            health: null,
            verdict: "unknown",
            sampled: 0,
            par2_blocks: 0,
          })),
        };
      },
      "POST /api/v1/jobs/check-duplicates": ({
        init,
      }: {
        init?: RequestInit;
      }) => {
        const f = init?.body as FormData;
        const names = [
          ...f.getAll("nzb").map((x) => (x as File).name),
          ...f.getAll("url").map(String),
        ];
        checked.push(names);
        return {
          items: names.map((n, i) => ({
            index: i,
            name: n,
            bytes: 1000,
            hash: n,
            category_guess: "",
            matches: [],
          })),
          duplicate_actions: {},
        };
      },
      "POST /api/v1/jobs": () =>
        new Response(JSON.stringify({ ids: ["a"], jobs: [], items: [] }), {
          status: 201,
        }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<AddDownload open onClose={() => undefined} onAdded={onAdded} />);
    return { ...api, onAdded, checked };
  }

  const rowOf = (text: string) =>
    within(screen.getByRole("list", { name: "Files to add" }))
      .getAllByRole("listitem")
      .find((li) => li.textContent?.includes(text))!;

  it("is the Add download dialog and names the kinds it takes", async () => {
    // Fails if the dialog is still called Add NZBs or does not offer .torrent files and magnet links.
    kindSetup();
    expect(screen.getByRole("dialog", { name: "Add download" })).toBeTruthy();
    expect(screen.getByText(/torrent/)).toBeTruthy();
    const input = screen.getByLabelText("Download files") as HTMLInputElement;
    expect(input.accept).toContain(".torrent");
  });

  it("adds a remote file from a saved source and a path, and a pasted remote address as its own kind", async () => {
    // Fails if a remote file is checked as an NZB, is sent with anything but the source id and the path (a pasted
    // address keeps its credentials out of the request body), or a pasted ftp address is sent as an NZB URL.
    const onAdded = vi.fn();
    const api = mockApi({
      "GET /api/v1/categories": { categories },
      "GET /api/v1/storage": { dirs: [] },
      "GET /api/v1/remote-sources": {
        sources: [
          { id: "rs_1", name: "Seedbox" },
          { id: "rs_2", name: "Bucket" },
        ],
      },
      "POST /api/v1/jobs": () =>
        new Response(JSON.stringify({ ids: ["a", "b"], jobs: [], items: [] }), {
          status: 201,
        }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<AddDownload open onClose={() => undefined} onAdded={onAdded} />);
    await userEvent.click(screen.getByRole("tab", { name: "Remote" }));
    await userEvent.selectOptions(
      await screen.findByLabelText("Remote source"),
      "rs_2",
    );
    await userEvent.type(screen.getByLabelText("Path"), "/Show/Season 1/");
    await userEvent.click(screen.getByRole("button", { name: "Add to list" }));
    await userEvent.click(screen.getByRole("tab", { name: "From URL" }));
    await userEvent.click(screen.getByLabelText("URLs and magnet links"));
    await userEvent.paste("sftp://seed.example.net/files/a.mkv");
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    const list = await screen.findByRole("list", { name: "Files to add" });
    expect(within(list).getAllByRole("listitem")).toHaveLength(2);
    expect(within(list).getByText("Bucket: Show/Season 1")).toBeTruthy();
    expect(within(list).getAllByText("Remote file")).toHaveLength(2);
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 2 downloads" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalledWith(2, false));
    const post = api.calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!;
    const sent = post.body as FormData;
    expect(sent.getAll("remote")).toEqual([
      JSON.stringify({ source_id: "rs_2", path: "Show/Season 1" }),
    ]);
    expect(sent.getAll("url")).toEqual(["sftp://seed.example.net/files/a.mkv"]);
    // The picked remote file has no address to check; the pasted address is checked for a duplicate (by
    // address), never as an NZB: no health is sampled for either.
    const checks = api.calls.filter(
      (c) => c.path === "/api/v1/jobs/check-duplicates",
    );
    expect(checks).toHaveLength(1);
    const asked = checks[0]!.body as FormData;
    expect(asked.getAll("url")).toEqual([
      "sftp://seed.example.net/files/a.mkv",
    ]);
    expect(asked.getAll("remote")).toHaveLength(0);
    expect(
      api.calls.filter((c) => c.path === "/api/v1/jobs/check-health"),
    ).toHaveLength(0);
    // The server numbers the URLs before the remote files.
    expect(JSON.parse(String(sent.get("items")))).toEqual([
      { category: "", kind: "remote" },
      { category: "" },
    ]);
  });

  it("shows the kind of each URL before adding and sends the torrents as links, with the download order they ask for", async () => {
    // Fails if a magnet link is sent as an NZB URL, is refused as not supported (torrents have a downloader),
    // is looked at by the NZB checks, loses the download order, or an NZB URL loses its kind.
    const { calls, checked, onAdded } = kindSetup();
    await userEvent.click(screen.getByRole("tab", { name: "From URL" }));
    await userEvent.click(screen.getByLabelText("URLs and magnet links"));
    await userEvent.paste(
      "https://x.test/getnzb/abc\nmagnet:?xt=urn:btih:abc\nhttps://t.test/a.torrent",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    const list = await screen.findByRole("list", { name: "Files to add" });
    const rows = within(list).getAllByRole("listitem");
    expect(rows).toHaveLength(3);
    const nzbRow = rowOf("x.test/getnzb/abc");
    expect(within(nzbRow).getByText("NZB from URL")).toBeTruthy();
    const magnet = rowOf("magnet:");
    expect(within(magnet).getByText("Torrent")).toBeTruthy();
    expect(within(magnet).queryByText("Not supported yet")).toBeNull();
    expect(within(rowOf("t.test/a.torrent")).getByText("Torrent")).toBeTruthy();
    await waitFor(() =>
      expect(
        screen.getByRole("button", { name: "Add 3 downloads" }),
      ).toBeTruthy(),
    );
    // Every link is checked for a duplicate (the torrents by info hash); only the NZB URL is sampled for health.
    expect(checked).toEqual([
      [
        "https://x.test/getnzb/abc",
        "magnet:?xt=urn:btih:abc",
        "https://t.test/a.torrent",
      ],
    ]);
    const sampled = calls
      .filter((c) => c.path === "/api/v1/jobs/check-health")
      .flatMap((c) => (c.body as FormData).getAll("url"));
    expect(sampled).toEqual(["https://x.test/getnzb/abc"]);
    expect(screen.queryByText(/not supported yet/i)).toBeNull();
    await userEvent.click(
      within(magnet).getByRole("switch", { name: /Download in order/ }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Add 3 downloads" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalledWith(3, false));
    const post = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!;
    const sent = post.body as FormData;
    expect(sent.getAll("url")).toEqual([
      "https://x.test/getnzb/abc",
      "magnet:?xt=urn:btih:abc",
      "https://t.test/a.torrent",
    ]);
    expect(sent.getAll("nzb")).toHaveLength(0);
    const items = JSON.parse(String(sent.get("items"))) as {
      sequential?: boolean;
    }[];
    expect(items.map((i) => i.sequential)).toEqual([
      undefined,
      true,
      undefined,
    ]);
  });

  it("sends a link switched to a web file as kind http with its checksum, and does not check it as an NZB", async () => {
    // Fails if a web file is sampled for health (it is not an NZB), is not checked for a duplicate, is sent without
    // its kind or checksum, or the switch of a row does not change what is sent.
    const { calls, checked, onAdded } = kindSetup();
    await userEvent.click(screen.getByRole("tab", { name: "From URL" }));
    await userEvent.click(screen.getByLabelText("URLs and magnet links"));
    await userEvent.paste(
      "https://x.test/files/movie.mkv\nhttps://x.test/getnzb/abc",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await screen.findByRole("list", { name: "Files to add" });
    // The file name starts as a web file, the NZB link as an NZB.
    const web = rowOf("x.test/files/movie.mkv");
    expect(within(web).getByText("Web file")).toBeTruthy();
    expect(
      within(rowOf("x.test/getnzb/abc")).getByText("NZB from URL"),
    ).toBeTruthy();
    await waitFor(() =>
      expect(
        screen.getByRole("button", { name: "Add 2 downloads" }),
      ).toBeTruthy(),
    );
    // Both links were checked for duplicates when they came in; only the NZB link was sampled for health.
    expect(checked).toEqual([
      ["https://x.test/files/movie.mkv", "https://x.test/getnzb/abc"],
    ]);
    expect(
      calls
        .filter((c) => c.path === "/api/v1/jobs/check-health")
        .flatMap((c) => (c.body as FormData).getAll("url")),
    ).toEqual(["https://x.test/getnzb/abc"]);
    await userEvent.type(
      within(web).getByLabelText("Checksum of x.test/files/movie.mkv"),
      " sha256:" + "ab".repeat(32),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Add 2 downloads" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalledWith(2, false));
    const post = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!;
    const sent = post.body as FormData;
    expect(sent.getAll("url")).toEqual([
      "https://x.test/files/movie.mkv",
      "https://x.test/getnzb/abc",
    ]);
    const items = JSON.parse(String(sent.get("items"))) as {
      kind?: string;
      checksum?: string;
    }[];
    expect(items[0]).toMatchObject({
      kind: "http",
      checksum: "sha256:" + "ab".repeat(32),
    });
    expect(items[1]!.kind).toBeUndefined();
  });

  it("switches an NZB link to a web file and back", async () => {
    // Fails if the switch of a link row does not change its kind or still sends a checksum for an NZB.
    kindSetup();
    await userEvent.click(screen.getByRole("tab", { name: "From URL" }));
    await userEvent.click(screen.getByLabelText("URLs and magnet links"));
    await userEvent.paste("https://x.test/download?id=7");
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await screen.findByRole("list", { name: "Files to add" });
    const row = rowOf("x.test/download");
    expect(within(row).getByText("NZB from URL")).toBeTruthy();
    const sw = within(row).getByRole("switch", {
      name: /Download as a web file/,
    });
    await userEvent.click(sw);
    expect(within(rowOf("x.test/download")).getByText("Web file")).toBeTruthy();
    expect(
      within(rowOf("x.test/download")).getByLabelText(
        "Checksum of x.test/download",
      ),
    ).toBeTruthy();
    await userEvent.click(
      within(rowOf("x.test/download")).getByRole("switch", {
        name: /Download as a web file/,
      }),
    );
    expect(
      within(rowOf("x.test/download")).getByText("NZB from URL"),
    ).toBeTruthy();
    expect(
      within(rowOf("x.test/download")).queryByLabelText(
        "Checksum of x.test/download",
      ),
    ).toBeNull();
  });

  it("shows a .torrent file as a torrent that can be added, and an NZB file as an NZB", async () => {
    // Fails if a .torrent file is sampled as an NZB, is not checked for a duplicate, is shown as not supported, or an NZB file shows no kind.
    const { checked } = kindSetup();
    const torrent = new File(["d4:infod4:name1:xee"], "show.torrent");
    const nzb = new File(["<nzb/>"], "show.nzb");
    fireEvent.drop(window, {
      dataTransfer: { files: [torrent], types: ["Files"] },
    });
    await screen.findByRole("list", { name: "Files to add" });
    expect(within(rowOf("show.torrent")).getByText("Torrent")).toBeTruthy();
    expect(
      within(rowOf("show.torrent")).queryByText("Not supported yet"),
    ).toBeNull();
    expect(
      (
        screen.getByRole("button", {
          name: "Add 1 download",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(false);
    // A torrent is checked for a duplicate (by info hash), not sampled as an NZB.
    expect(checked).toEqual([["show.torrent"]]);
    fireEvent.drop(window, {
      dataTransfer: { files: [nzb], types: ["Files"] },
    });
    await waitFor(() =>
      expect(within(rowOf("show.nzb")).getByText("NZB")).toBeTruthy(),
    );
    expect(checked).toEqual([["show.torrent"], ["show.nzb"]]);
  });

  it("shows the refusal of the server for a kind it cannot take", async () => {
    // Fails if a 422 from the API is swallowed instead of being shown with its reason.
    const api = mockApi({
      "GET /api/v1/categories": { categories },
      "GET /api/v1/storage": { dirs: [] },
      "POST /api/v1/jobs/check-health": {
        items: [
          {
            index: 0,
            checked: false,
            health: null,
            verdict: "unknown",
            sampled: 0,
            par2_blocks: 0,
          },
        ],
      },
      "POST /api/v1/jobs/check-duplicates": {
        items: [
          {
            index: 0,
            name: "a",
            bytes: 1,
            hash: "a",
            category_guess: "",
            matches: [],
          },
        ],
        duplicate_actions: {},
      },
      "POST /api/v1/jobs": () =>
        new Response(
          JSON.stringify({
            error: "torrent downloads are not supported yet",
            detail: "only NZB downloads are supported yet",
            reason: "kind_not_supported",
          }),
          { status: 422 },
        ),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(
      <AddDownload open onClose={() => undefined} onAdded={() => undefined} />,
    );
    fireEvent.drop(window, {
      dataTransfer: {
        files: [new File(["<nzb/>"], "a.nzb")],
        types: ["Files"],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 1 download" }),
    );
    expect(
      await screen.findByText(/torrent downloads are not supported yet/),
    ).toBeTruthy();
  });
});
