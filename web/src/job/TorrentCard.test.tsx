import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { TorrentInfo } from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { TorrentCard } from "./TorrentCard.tsx";

const torrent: TorrentInfo = {
  info_hash: "0123456789abcdef0123456789abcdef01234567",
  sequential: false,
  upload_limit: 0,
  max_peers: 0,
  files: [
    {
      index: 0,
      path: "Show/ep1.mkv",
      size: 1000,
      selected: true,
      done: 500,
      priority: "normal",
    },
    {
      index: 1,
      path: "Show/sample.mkv",
      size: 50,
      selected: false,
      done: 0,
      priority: "skip",
    },
  ],
};

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("TorrentCard", () => {
  it("lists the files with the selection and sends the download order when it is switched", async () => {
    // Fails if an unselected file looks selected, the progress is not the verified bytes, or the switch does not PATCH sequential.
    const api = mockApi({
      "PATCH /api/v1/jobs/nzo_1/torrent": () => ({
        ...torrent,
        sequential: true,
      }),
    });
    vi.stubGlobal("fetch", api.fetch);
    const changed = vi.fn();
    render(
      <TorrentCard
        jobId="nzo_1"
        state="downloading"
        torrent={torrent}
        notify={() => undefined}
        onChanged={changed}
      />,
    );
    const rows = screen.getAllByRole("row");
    expect(within(rows[1]!).getByText("Show/ep1.mkv")).toBeTruthy();
    expect(
      (
        within(rows[1]!).getByRole("combobox", {
          name: "Priority of Show/ep1.mkv",
        }) as HTMLSelectElement
      ).value,
    ).toBe("normal");
    expect(
      (
        within(rows[2]!).getByRole("combobox", {
          name: "Priority of Show/sample.mkv",
        }) as HTMLSelectElement
      ).value,
    ).toBe("skip");
    expect(within(rows[1]!).getByRole("meter")).toBeTruthy();
    expect(within(rows[2]!).queryByRole("meter")).toBeNull();
    expect(
      screen.getByText("1 of 2 files selected", { exact: false }),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("switch", { name: /Download in order/ }),
    );
    await waitFor(() => expect(changed).toHaveBeenCalled());
    const call = api.calls.find((c) => c.method === "PATCH")!;
    expect(JSON.parse(String(call.body))).toEqual({ sequential: true });
  });

  it("sends the priority of the one file that was changed and shows the server's reason when it is refused", async () => {
    // Fails if the select PATCHes anything but { file_priorities: { index: priority } }, or a refusal (the last file cannot be skipped) is swallowed.
    let refuse = false;
    const api = mockApi({
      "PATCH /api/v1/jobs/nzo_1/torrent": () =>
        refuse
          ? new Response(
              JSON.stringify({
                error: "Bad request",
                detail: "Keep at least one file to download",
                field: "file_priorities",
              }),
              { status: 400 },
            )
          : torrent,
    });
    vi.stubGlobal("fetch", api.fetch);
    const notify = vi.fn();
    const changed = vi.fn();
    render(
      <TorrentCard
        jobId="nzo_1"
        state="downloading"
        torrent={torrent}
        notify={notify}
        onChanged={changed}
      />,
    );
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Priority of Show/sample.mkv" }),
      "high",
    );
    await waitFor(() => expect(changed).toHaveBeenCalledTimes(1));
    expect(JSON.parse(String(api.calls.at(-1)!.body))).toEqual({
      file_priorities: { "1": "high" },
    });
    refuse = true;
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Priority of Show/ep1.mkv" }),
      "skip",
    );
    await waitFor(() =>
      expect(notify).toHaveBeenCalledWith({
        tone: "bad",
        title: "Could not change the file priority",
        body: "Keep at least one file to download",
      }),
    );
  });

  it("saves the three limits with the right requests and sends none for an unchanged one", async () => {
    // Fails if the download limit does not go to the job's speed_limit, the upload limit and peers do not go to /torrent as bytes and null for none, or an unchanged field is sent again.
    const api = mockApi({
      "PATCH /api/v1/jobs/nzo_1": () => ({}),
      "PATCH /api/v1/jobs/nzo_1/torrent": () => torrent,
    });
    vi.stubGlobal("fetch", api.fetch);
    const changed = vi.fn();
    render(
      <TorrentCard
        jobId="nzo_1"
        state="downloading"
        torrent={{ ...torrent, upload_limit: 2048, max_peers: 50 }}
        speedLimit={1024 * 512}
        notify={() => undefined}
        onChanged={changed}
      />,
    );
    const down = screen.getByLabelText("Download limit (KiB/s)");
    const up = screen.getByLabelText("Upload limit (KiB/s)");
    const peers = screen.getByLabelText("Maximum peers");
    expect((down as HTMLInputElement).value).toBe("512");
    expect((up as HTMLInputElement).value).toBe("2");
    expect((peers as HTMLInputElement).value).toBe("50");
    await userEvent.clear(down);
    await userEvent.type(down, "1.5");
    await userEvent.clear(up);
    await userEvent.clear(peers);
    await userEvent.click(screen.getByRole("button", { name: "Save limits" }));
    await waitFor(() => expect(changed).toHaveBeenCalledTimes(1));
    const patches = api.calls.filter((c) => c.method === "PATCH");
    expect(patches.map((c) => [c.path, JSON.parse(String(c.body))])).toEqual([
      ["/api/v1/jobs/nzo_1", { speed_limit: 1536 }],
      ["/api/v1/jobs/nzo_1/torrent", { upload_limit: null, max_peers: null }],
    ]);
  });

  it("refuses a bad limit before sending and locks the limits of a cancelled job", async () => {
    // Fails if a non-number or more than 2000 peers can be saved, or a cancelled job can change its limits.
    const api = mockApi({});
    vi.stubGlobal("fetch", api.fetch);
    const { rerender } = render(
      <TorrentCard
        jobId="nzo_1"
        state="downloading"
        torrent={torrent}
        notify={() => undefined}
        onChanged={() => undefined}
      />,
    );
    await userEvent.type(screen.getByLabelText("Maximum peers"), "2001");
    expect(
      screen.getByText("Enter a whole number from 0 to 2000"),
    ).toBeTruthy();
    expect(
      (screen.getByRole("button", { name: "Save limits" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    rerender(
      <TorrentCard
        jobId="nzo_1"
        state="cancelled"
        torrent={torrent}
        notify={() => undefined}
        onChanged={() => undefined}
      />,
    );
    expect(
      (screen.getByLabelText("Download limit (KiB/s)") as HTMLInputElement)
        .disabled,
    ).toBe(true);
    expect(api.calls).toEqual([]);
  });

  it("shows the trackers on their own tab", async () => {
    // Fails if the Trackers tab does not load the trackers of the job or the Files tab does not come back.
    const api = mockApi({
      "GET /api/v1/jobs/nzo_1/torrent/trackers": () => ({
        trackers: [],
        running: true,
      }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(
      <TorrentCard
        jobId="nzo_1"
        state="downloading"
        torrent={torrent}
        notify={() => undefined}
        onChanged={() => undefined}
      />,
    );
    await userEvent.click(screen.getByRole("tab", { name: "Trackers" }));
    expect(
      await screen.findByText("This torrent has no trackers."),
    ).toBeTruthy();
    expect(screen.queryByText("Show/ep1.mkv")).toBeNull();
    await userEvent.click(screen.getByRole("tab", { name: "Files" }));
    expect(screen.getByText("Show/ep1.mkv")).toBeTruthy();
  });

  it("says when the files are not known yet and locks the switch of a finished job", () => {
    // Fails if a magnet link that waits for metadata shows an empty table, or a finished job can change its order.
    render(
      <TorrentCard
        jobId="nzo_1"
        state="completed"
        torrent={{ ...torrent, files: [] }}
        notify={() => undefined}
        onChanged={() => undefined}
      />,
    );
    expect(
      screen.getByText(/once the torrent's metadata has arrived/),
    ).toBeTruthy();
    expect(
      (
        screen.getByRole("switch", {
          name: /Download in order/,
        }) as HTMLInputElement
      ).disabled,
    ).toBe(true);
  });

  it("shows the upload of a seeding torrent and stops it, keeping or removing the seeding copy as chosen", async () => {
    // Fails if the upload, the ratio against its limit or the time is not shown, or the buttons POST anything but remove_files=true / false.
    const seeding = {
      state: "seeding" as const,
      uploaded_bytes: 1500,
      size_bytes: 1000,
      ratio: 1.5,
      seconds: 90,
      seed_seconds: 90,
      started_at: "2026-12-23T10:00:00Z",
      ended_at: null,
      peers: 2,
      ratio_limit: 2,
      minutes_limit: 0,
    };
    const api = mockApi({
      "POST /api/v1/jobs/nzo_1/seeding/stop": () => ({
        ...seeding,
        state: "done",
      }),
    });
    vi.stubGlobal("fetch", api.fetch);
    const changed = vi.fn();
    render(
      <TorrentCard
        jobId="nzo_1"
        state="completed"
        torrent={{ ...torrent, seeding }}
        notify={() => undefined}
        onChanged={changed}
      />,
    );
    const group = screen.getByRole("group", { name: "Seeding" });
    expect(
      within(group).getByText(
        /Uploaded 1\.5 KiB, ratio 1\.50 of 2\.00, seeding for 1m 30s, peers 2/,
      ),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Stop and keep the files" }),
    );
    await waitFor(() => expect(changed).toHaveBeenCalledTimes(1));
    await userEvent.click(
      screen.getByRole("button", { name: "Stop and remove the seeding copy" }),
    );
    await waitFor(() => expect(changed).toHaveBeenCalledTimes(2));
    const posts = api.calls
      .filter((c) => c.method === "POST")
      .map((c) => c.search);
    expect(posts).toEqual(["?remove_files=false", "?remove_files=true"]);
  });

  it("says why a finished seeding ended and offers no stop", () => {
    // Fails if an ended seeding still offers to stop, or does not name the limit that ended it.
    render(
      <TorrentCard
        jobId="nzo_1"
        state="completed"
        torrent={{
          ...torrent,
          seeding: {
            state: "done",
            reason: "ratio",
            uploaded_bytes: 2000,
            size_bytes: 1000,
            ratio: 2,
            seconds: 3600,
            seed_seconds: 3600,
            started_at: "2026-12-23T10:00:00Z",
            ended_at: "2026-12-23T11:00:00Z",
            peers: 0,
            ratio_limit: 0,
            minutes_limit: 0,
          },
        }}
        notify={() => undefined}
        onChanged={() => undefined}
      />,
    );
    expect(screen.getByText(/Stopped at the ratio limit/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Stop and/ })).toBeNull();
  });
});
