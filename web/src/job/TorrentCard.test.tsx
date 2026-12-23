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
  files: [
    { index: 0, path: "Show/ep1.mkv", size: 1000, selected: true, done: 500 },
    { index: 1, path: "Show/sample.mkv", size: 50, selected: false, done: 0 },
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
    expect(within(rows[1]!).getByText("Selected")).toBeTruthy();
    expect(within(rows[2]!).getByText("Not downloaded")).toBeTruthy();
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
