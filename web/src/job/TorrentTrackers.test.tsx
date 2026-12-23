import {
  act,
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Tracker, TrackerList } from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { TorrentTrackers } from "./TorrentTrackers.tsx";

const tr = (over: Partial<Tracker>): Tracker => ({
  id: "t1",
  url: "https://tracker.example.org/REDACTED/announce",
  tier: 0,
  status: "working",
  peers: 12,
  seeds: 340,
  leeches: 5,
  ...over,
});

const list: TrackerList = {
  running: true,
  trackers: [
    tr({}),
    tr({
      id: "t2",
      url: "udp://open.example.net:6969/announce",
      tier: 1,
      status: "error",
      message: "tracker said: unregistered torrent",
      peers: null,
      seeds: null,
      leeches: null,
    }),
    tr({
      id: "t3",
      url: "http://old.example.com/announce",
      tier: 2,
      status: "not_contacted",
      peers: null,
      seeds: null,
      leeches: null,
    }),
  ],
};

const base = "/api/v1/jobs/nzo_1/torrent";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

function renderIt(
  routes: Parameters<typeof mockApi>[0],
  state: "downloading" | "cancelled" | "paused" = "downloading",
) {
  const api = mockApi(routes);
  vi.stubGlobal("fetch", api.fetch);
  const notify = vi.fn();
  render(<TorrentTrackers jobId="nzo_1" state={state} notify={notify} />);
  return { api, notify };
}

describe("TorrentTrackers", () => {
  it("lists the trackers with tier, redacted address, status, peers, seeds and leeches, and a dash where no announce worked", async () => {
    // Fails if a status or its error text is lost, the seeds or leeches the tracker answered are not shown, a tracker that never answered shows 0 instead of a dash, or the hint is missing.
    renderIt({ [`GET ${base}/trackers`]: () => list });
    const row1 = (
      await screen.findByText("https://tracker.example.org/REDACTED/announce")
    ).closest("tr")!;
    const cells = within(row1).getAllByRole("cell");
    expect(cells.map((c) => c.textContent)).toEqual([
      "0",
      "https://tracker.example.org/REDACTED/announce",
      "Working",
      "12",
      "340",
      "5",
      "EditRemove",
    ]);
    const row2 = screen
      .getByText("udp://open.example.net:6969/announce")
      .closest("tr")!;
    expect(within(row2).getByText("Error")).toBeTruthy();
    expect(
      within(row2).getByText("tracker said: unregistered torrent"),
    ).toBeTruthy();
    expect(within(row2).getAllByRole("cell")[3]!.textContent).toBe("–");
    const row3 = screen
      .getByText("http://old.example.com/announce")
      .closest("tr")!;
    expect(within(row3).getByText("Not contacted")).toBeTruthy();
    expect(
      screen.getByText(
        /what the tracker answered to the last announce that worked/,
      ),
    ).toBeTruthy();
  });

  it("adds a tracker and shows the server's reason when the address is refused", async () => {
    // Fails if the POST body is not the typed address, the new list is not shown, or a 400 detail from the server is not displayed next to the field.
    let refuse = true;
    const added = {
      ...list,
      trackers: [
        ...list.trackers,
        tr({ id: "t4", url: "udp://new.example/a" }),
      ],
    };
    const { api } = renderIt({
      [`GET ${base}/trackers`]: () => list,
      [`POST ${base}/trackers`]: () =>
        refuse
          ? new Response(
              JSON.stringify({
                error: "Bad request",
                detail: "Only http, https and udp addresses are accepted",
                field: "url",
              }),
              { status: 400 },
            )
          : new Response(JSON.stringify(added), { status: 201 }),
    });
    await screen.findByText("http://old.example.com/announce");
    const input = screen.getByLabelText("Tracker address");
    await userEvent.type(input, "ftp://nope");
    await userEvent.click(screen.getByRole("button", { name: "Add tracker" }));
    expect(
      await screen.findByText(
        "Only http, https and udp addresses are accepted",
      ),
    ).toBeTruthy();
    refuse = false;
    await userEvent.clear(input);
    await userEvent.type(input, "udp://new.example/a");
    await userEvent.click(screen.getByRole("button", { name: "Add tracker" }));
    expect(await screen.findByText("udp://new.example/a")).toBeTruthy();
    const posts = api.calls.filter((c) => c.method === "POST");
    expect(posts.map((c) => JSON.parse(String(c.body)))).toEqual([
      { url: "ftp://nope" },
      { url: "udp://new.example/a" },
    ]);
    expect((input as HTMLInputElement).value).toBe("");
  });

  it("edits a tracker by asking for the whole new address and shows a duplicate as an error in the dialog", async () => {
    // Fails if the dialog prefills the redacted address, the PATCH goes to another tracker id, or the 409 text is lost.
    let refuse = true;
    const { api } = renderIt({
      [`GET ${base}/trackers`]: () => list,
      [`PATCH ${base}/trackers/t2`]: () =>
        refuse
          ? new Response(
              JSON.stringify({
                error: "Conflict",
                detail: "That tracker is already in the torrent",
              }),
              { status: 409 },
            )
          : {
              ...list,
              trackers: [tr({ id: "t2", url: "udp://fixed.example/a" })],
            },
    });
    await userEvent.click(
      await screen.findByRole("button", {
        name: "Edit tracker udp://open.example.net:6969/announce",
      }),
    );
    const dialog = screen.getByRole("dialog", { name: "Edit tracker" });
    expect(
      within(dialog).getByText(/udp:\/\/open\.example\.net:6969\/announce/),
    ).toBeTruthy();
    const input = within(dialog).getByLabelText("New tracker address");
    expect((input as HTMLInputElement).value).toBe("");
    await userEvent.type(input, "udp://dup.example/a");
    await userEvent.click(within(dialog).getByRole("button", { name: "Save" }));
    expect(
      await within(dialog).findByText("That tracker is already in the torrent"),
    ).toBeTruthy();
    refuse = false;
    await userEvent.clear(input);
    await userEvent.type(input, "udp://fixed.example/a");
    await userEvent.click(within(dialog).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(screen.getByText("udp://fixed.example/a")).toBeTruthy();
    const patches = api.calls.filter((c) => c.method === "PATCH");
    expect(patches.map((c) => JSON.parse(String(c.body)))).toEqual([
      { url: "udp://dup.example/a" },
      { url: "udp://fixed.example/a" },
    ]);
  });

  it("removes a tracker only after the confirmation", async () => {
    // Fails if Remove deletes without asking, Cancel still deletes, or the DELETE targets another id.
    const { api } = renderIt({
      [`GET ${base}/trackers`]: () => list,
      [`DELETE ${base}/trackers/t3`]: () => ({
        ...list,
        trackers: list.trackers.slice(0, 2),
      }),
    });
    const open = async () =>
      userEvent.click(
        await screen.findByRole("button", {
          name: "Remove tracker http://old.example.com/announce",
        }),
      );
    await open();
    let dialog = screen.getByRole("dialog", { name: "Remove tracker?" });
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Cancel" }),
    );
    expect(api.calls.some((c) => c.method === "DELETE")).toBe(false);
    await open();
    dialog = screen.getByRole("dialog", { name: "Remove tracker?" });
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Remove" }),
    );
    await waitFor(() =>
      expect(screen.queryByText("http://old.example.com/announce")).toBeNull(),
    );
    expect(api.calls.filter((c) => c.method === "DELETE")).toHaveLength(1);
  });

  it("re-announces a running torrent and disables the button while it is not running", async () => {
    // Fails if Re-announce does not POST, a 409 is swallowed silently, or the button stays enabled for a torrent that is not in the client.
    const { api, notify } = renderIt({
      [`GET ${base}/trackers`]: () => list,
      [`POST ${base}/reannounce`]: () =>
        new Response(JSON.stringify(list), { status: 202 }),
    });
    const button = await screen.findByRole("button", { name: "Re-announce" });
    await userEvent.click(button);
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === `${base}/reannounce`)).toBe(true),
    );
    cleanup();
    const stopped = renderIt(
      {
        [`GET ${base}/trackers`]: () => ({ ...list, running: false }),
        [`POST ${base}/reannounce`]: () =>
          new Response(
            JSON.stringify({
              error: "Conflict",
              detail: "Torrent is not running",
            }),
            { status: 409 },
          ),
      },
      "paused",
    );
    const off = await screen.findByRole("button", { name: "Re-announce" });
    expect((off as HTMLButtonElement).disabled).toBe(true);
    expect(screen.getByText(/The torrent is not running/)).toBeTruthy();
    expect(stopped.notify).not.toHaveBeenCalled();
    expect(notify).not.toHaveBeenCalled();
  });

  it("tells why a re-announce failed when the server refuses it", async () => {
    // Fails if a 409 for a torrent that stopped between two refreshes is not reported with the server's detail.
    const { notify } = renderIt({
      [`GET ${base}/trackers`]: () => list,
      [`POST ${base}/reannounce`]: () =>
        new Response(
          JSON.stringify({
            error: "Conflict",
            detail: "Torrent is not running",
          }),
          { status: 409 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Re-announce" }),
    );
    await waitFor(() =>
      expect(notify).toHaveBeenCalledWith({
        tone: "bad",
        title: "Could not re-announce",
        body: "Torrent is not running",
      }),
    );
  });

  it("refreshes the list while the torrent runs and stops when it does not", async () => {
    // Fails if the list never refreshes, the timer keeps polling a torrent that is not running, or it keeps running after the tab is left.
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let running = true;
    let peers = 1;
    const api = mockApi({
      [`GET ${base}/trackers`]: () => ({
        running,
        trackers: [tr({ peers })],
      }),
    });
    vi.stubGlobal("fetch", api.fetch);
    const view = render(
      <TorrentTrackers jobId="nzo_1" state="downloading" notify={vi.fn()} />,
    );
    await screen.findByText("1");
    const gets = () => api.calls.filter((c) => c.method === "GET").length;
    peers = 7;
    await act(async () => {
      await vi.advanceTimersByTimeAsync(5100);
    });
    expect(await screen.findByText("7")).toBeTruthy();
    running = false;
    await act(async () => {
      await vi.advanceTimersByTimeAsync(5100);
    });
    const afterStop = gets();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(20000);
    });
    expect(gets()).toBe(afterStop);
    view.unmount();
  });

  it("is read-only for a cancelled job", async () => {
    // Fails if a cancelled job can add, edit, remove or re-announce a tracker (the server answers 409 to all of them).
    renderIt({ [`GET ${base}/trackers`]: () => list }, "cancelled");
    await screen.findByText("http://old.example.com/announce");
    const disabled = (el: HTMLElement) => (el as HTMLButtonElement).disabled;
    expect(disabled(screen.getByRole("button", { name: "Add tracker" }))).toBe(
      true,
    );
    expect(disabled(screen.getByRole("button", { name: "Re-announce" }))).toBe(
      true,
    );
    for (const b of screen.getAllByRole("button", {
      name: /^(Edit|Remove) tracker /,
    }))
      expect(disabled(b)).toBe(true);
    expect(
      (screen.getByLabelText("Tracker address") as HTMLInputElement).disabled,
    ).toBe(true);
  });
});
