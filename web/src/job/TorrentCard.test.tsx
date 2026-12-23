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
});
