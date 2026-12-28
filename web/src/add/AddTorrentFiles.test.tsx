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
import {
  DEFAULT_PREFS,
  PrefsContext,
  type Preferences,
} from "../prefs/prefs.tsx";
import { mockApi } from "../test/helpers.ts";
import { AddDownload } from "./AddDownload.tsx";
import type { TorrentPreview } from "./actions.ts";

const categories = [{ name: "*", dir: "", priority: 0, post_process: 3 }];

const preview: TorrentPreview = {
  source: "file",
  info_hash: "ab".repeat(20),
  name: "Show.S01",
  total: 3_000_000_000 + 20_000 + 5_000,
  files: [
    { index: 0, path: "Show.S01E01.mkv", size: 1_500_000_000, unwanted: false },
    { index: 1, path: "Show.S01E02.mkv", size: 1_500_000_000, unwanted: false },
    { index: 2, path: "Extras/readme.txt", size: 5_000, unwanted: false },
    { index: 3, path: "Extras/setup.exe", size: 20_000, unwanted: true },
  ],
  rules: { mode: "block", extensions: ["exe", "lnk"] },
};

type Reply = () => unknown | Promise<unknown>;

function setup(reply: Reply, show = true) {
  const onAdded = vi.fn();
  const api = mockApi({
    "GET /api/v1/categories": { categories },
    "GET /api/v1/storage": { dirs: [] },
    "POST /api/v1/jobs": () =>
      new Response(JSON.stringify({ ids: ["a"], jobs: [], items: [] }), {
        status: 201,
      }),
  });
  // The lookup of a magnet link is slow: this fetch lets a test hold the answer back, and ends with the
  // caller's signal like the real one.
  const signals: AbortSignal[] = [];
  vi.stubGlobal("fetch", async (input: string | URL, init?: RequestInit) => {
    const url = new URL(String(input), "http://localhost/");
    if (url.pathname !== "/api/v1/torrents/preview")
      return api.fetch(input, init);
    api.calls.push({
      method: "POST",
      path: url.pathname,
      search: "",
      body: (init?.body as FormData | undefined) ?? null,
      headers: {},
    });
    const signal = init?.signal;
    if (signal) signals.push(signal);
    const ended = new Promise<never>((_, reject) => {
      if (signal)
        signal.addEventListener("abort", () =>
          reject(new DOMException("aborted", "AbortError")),
        );
    });
    const out = await Promise.race([Promise.resolve(reply()), ended]);
    return out instanceof Response
      ? out
      : new Response(JSON.stringify(out), { status: 200 });
  });
  const prefs: Preferences = { ...DEFAULT_PREFS, show_torrent_files: show };
  render(
    <PrefsContext.Provider
      value={{ prefs, loaded: true, save: () => Promise.resolve() }}
    >
      <AddDownload open onClose={() => undefined} onAdded={onAdded} />
    </PrefsContext.Provider>,
  );
  return { ...api, onAdded, signals };
}

const dropTorrent = () =>
  fireEvent.drop(window, {
    dataTransfer: {
      files: [new File(["d4:infod4:name1:xee"], "Show.S01.torrent")],
      types: ["Files"],
    },
  });

async function pasteMagnet() {
  await userEvent.click(screen.getByRole("tab", { name: "From URL" }));
  await userEvent.click(screen.getByLabelText("URLs and magnet links"));
  await userEvent.paste("magnet:?xt=urn:btih:abc&dn=Show.S01");
  await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
}

const sentItems = (
  calls: { method: string; path: string; body: unknown }[],
) => {
  const post = calls.find(
    (c) => c.method === "POST" && c.path === "/api/v1/jobs",
  );
  return JSON.parse(String((post!.body as FormData).get("items"))) as {
    files?: number[];
  }[];
};

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Add download: the files of a torrent", () => {
  it("shows the file tree of a .torrent at once, with sizes, the total, collapsible folders and select all or none", async () => {
    // Fails if the tree is not shown for a .torrent, a folder cannot be collapsed, a size or the selected total is
    // missing, or select all and none do not change the selection.
    setup(() => preview);
    dropTorrent();
    const tree = await screen.findByRole("tree", {
      name: "Files of Show.S01.torrent",
    });
    expect(within(tree).getByText("Show.S01E01.mkv")).toBeTruthy();
    expect(within(tree).getByText("Extras")).toBeTruthy();
    expect(within(tree).getByText("readme.txt")).toBeTruthy();
    // 3 of 4 files are selected: the unwanted one is not.
    expect(screen.getByText(/3 of 4 files selected/)).toBeTruthy();
    expect(screen.getByText(/2\.8 \S+ of 2\.8 /)).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Hide Extras" }));
    expect(within(tree).queryByText("readme.txt")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Show Extras" }));
    expect(within(tree).getByText("readme.txt")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Select none" }));
    expect(screen.getByText(/0 of 4 files selected/)).toBeTruthy();
    expect(
      screen.getByText("Select at least one file to add this torrent."),
    ).toBeTruthy();
    expect(
      (
        screen.getByRole("button", {
          name: /^Add 0 downloads$/,
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    await userEvent.click(screen.getByRole("button", { name: "Select all" }));
    expect(screen.getByText(/4 of 4 files selected/)).toBeTruthy();
  });

  it("sends the chosen files, and a folder box takes its files along", async () => {
    // Fails if the selection is not sent as file indexes, or a folder checkbox does not select all its files.
    const { calls, onAdded } = setup(() => preview);
    dropTorrent();
    await screen.findByRole("tree");
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Select Show.S01E02.mkv" }),
    );
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Select Extras" }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 1 download" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalled());
    expect(sentItems(calls)[0]!.files).toEqual([0, 2, 3]);
  });

  it("unselects the files of the unwanted-extension rules and says which and why", async () => {
    // Fails if a file the rules refuse is selected, or the note names neither the file nor the rule.
    setup(() => preview);
    dropTorrent();
    await screen.findByRole("tree");
    expect(
      (
        screen.getByRole("checkbox", {
          name: "Select setup.exe",
        }) as HTMLInputElement
      ).checked,
    ).toBe(false);
    const note = screen.getByRole("note");
    expect(note.textContent).toContain("block list");
    expect(note.textContent).toContain("exe");
    expect(note.textContent).toContain("Extras/setup.exe");
    // Ticking the file again is the person's choice: the note goes.
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Select setup.exe" }),
    );
    expect(screen.queryByRole("note")).toBeNull();
  });

  it("waits for the file list of a magnet link with an indicator, and shows it when it arrives", async () => {
    // Fails if a magnet link shows no wait indicator, the Add buttons are live while it waits, or the tree does not replace it.
    let resolve: (v: unknown) => void = () => undefined;
    const waiting = new Promise((r) => (resolve = r));
    const { calls } = setup(() =>
      waiting.then(() => ({ ...preview, source: "magnet" })),
    );
    await pasteMagnet();
    expect(
      await screen.findByText(/Waiting for the file list from the swarm/),
    ).toBeTruthy();
    expect(
      screen
        .getByRole("button", { name: "Add 1 download" })
        .hasAttribute("disabled"),
    ).toBe(true);
    resolve(undefined);
    await screen.findByRole("tree");
    expect(screen.queryByText(/Waiting for the file list/)).toBeNull();
    expect(
      calls.filter((c) => c.path === "/api/v1/torrents/preview"),
    ).toHaveLength(1);
    expect(
      (
        calls.find((c) => c.path === "/api/v1/torrents/preview")!
          .body as FormData
      ).getAll("url"),
    ).toEqual(["magnet:?xt=urn:btih:abc&dn=Show.S01"]);
  });

  it("lets the person stop waiting and add without choosing, and sends no files then", async () => {
    // Fails if the wait cannot be given up, the lookup is not aborted, or files are sent for a skipped list.
    const { calls, onAdded, signals } = setup(
      () => new Promise(() => undefined), // never answers
    );
    await pasteMagnet();
    await userEvent.click(
      await screen.findByRole("button", { name: "Add without choosing files" }),
    );
    expect(signals.map((x) => x.aborted)).toEqual([true]);
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 1 download" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalled());
    expect(sentItems(calls)[0]!.files).toBeUndefined();
  });

  it("says when the torrent network is down or no metadata arrives, and still adds with every file", async () => {
    // Fails if a refusal of the kill switch or a timeout is hidden, or blocks adding the torrent.
    const down = () =>
      new Response(
        JSON.stringify({
          error: "the torrent network is down",
          detail: "the VPN interface is gone",
        }),
        { status: 503 },
      );
    const { calls, onAdded } = setup(down);
    await pasteMagnet();
    expect(
      await screen.findByText(
        /The torrent network is down \(the VPN interface is gone\)/,
      ),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy();
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 1 download" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalled());
    expect(sentItems(calls)[0]!.files).toBeUndefined();
  });

  it("says when no metadata arrived in time", async () => {
    // Fails if the timeout of the lookup is shown as a generic error.
    setup(
      () =>
        new Response(
          JSON.stringify({ error: "no metadata arrived", detail: "x" }),
          { status: 504 },
        ),
    );
    await pasteMagnet();
    expect(
      await screen.findByText(/No file list arrived from the swarm in time/),
    ).toBeTruthy();
  });

  it("does not ask for the file list when the preference is off, and sends no choice", async () => {
    // Fails if the dialog looks up a torrent although the user turned the file choice off.
    const { calls, onAdded } = setup(() => preview, false);
    dropTorrent();
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 1 download" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalled());
    expect(
      calls.filter((c) => c.path === "/api/v1/torrents/preview"),
    ).toHaveLength(0);
    expect(screen.queryByRole("tree")).toBeNull();
    expect(sentItems(calls)[0]!.files).toBeUndefined();
  });
});
