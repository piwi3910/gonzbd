import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { setCsrfToken } from "../api/client.ts";
import type { JobState, Protocol } from "../api/types.ts";
import { queueJob } from "../test/fixtures.ts";
import { FakeEventSource, mockApi } from "../test/helpers.ts";
import { JobPane } from "./JobPane.tsx";

const GIB = 1024 ** 3;

const empty = (extra: Record<string, unknown> = {}) => ({
  job_id: "a",
  live: false,
  total: 0,
  offset: 0,
  limit: 8,
  files: [],
  ...extra,
});

/** Mounts the pane for one job of a kind; `detail` is the "detail" block of GET /jobs/a. */
function setup(
  kind: Protocol,
  detail: Record<string, unknown>,
  state: JobState = "downloading",
) {
  const qj = queueJob("a", {
    name: "Blender.Open.Movie",
    category: "movies",
    state,
    source_kind: kind,
    bytes: 10 * GIB,
    bytes_total: 10 * GIB,
    bytes_done: 4 * GIB,
    progress: 0.4,
    speed: 20 * 1024 ** 2,
    eta_seconds: 240,
    files_total: 2,
  });
  const { progress: _p, ...job } = qj;
  void _p;
  const onClose = vi.fn();
  const api = mockApi({
    "GET /api/v1/jobs/a": {
      job,
      transitions: [],
      detail: {
        output_dir: "movies",
        post_process: 3,
        has_password: false,
        source: { kind: "url", client: "sonarr" },
        nzb_hash: "",
        incomplete_dir: "/i",
        output_path: "/downloads/complete/movies/Blender",
        space_needed_bytes: 0,
        retries: 1,
        ...detail,
        progress: qj,
      },
    },
    "GET /api/v1/jobs/a/files": empty(),
    "GET /api/v1/jobs/a/articles": {
      job_id: "a",
      live: true,
      total_articles: 100,
      buckets: 1,
      per_bucket: 100,
      totals: {
        done: 99,
        in_flight: 0,
        missing_recoverable: 0,
        missing: 1,
        pending: 0,
      },
      cells: [],
      recovery_blocks: 1240,
      worst_files: [],
    },
    "GET /api/v1/jobs/a/servers": {
      job_id: "a",
      live: true,
      total_bytes: 0,
      servers: [],
    },
    "GET /api/v1/jobs/a/explain": {
      job_id: "a",
      state,
      speed: 0,
      share_of_bandwidth: 0.5,
      limit: "providers",
      title: "Why 20 MB/s",
      summary: "The limit is the providers.",
      evidence: [],
    },
    "GET /api/v1/jobs/a/logs": { job_id: "a", output_path: "", stages: [] },
    "GET /api/v1/jobs/a/forecast": { status: 404 },
    "POST /api/v1/jobs/a/pause": { ...job, state: "paused" },
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<JobPane id="a" onClose={onClose} />);
  return { onClose, api };
}

const nums = () => document.querySelector(".gz-jp__nums") as HTMLElement;

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/downloads/a";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Job pane", () => {
  it("shows the same four blocks for a Usenet job, with its health and par2 numbers", async () => {
    setup("nzb", {});
    await screen.findByRole("heading", { name: "Blender.Open.Movie" });
    expect(document.querySelector("[data-kind=nzb]")).not.toBeNull();
    expect(screen.getByText("movies")).toBeTruthy();
    await waitFor(() => expect(within(nums()).getByText("1,240")).toBeTruthy());
    expect(within(nums()).getByText("Health")).toBeTruthy();
    expect(within(nums()).getByText("Par2")).toBeTruthy();
    expect(screen.getByText("Pipeline")).toBeTruthy();
    expect(screen.getByText("Details")).toBeTruthy();
    // The explanation is part of the overview.
    expect(await screen.findByText("Why 20 MB/s")).toBeTruthy();
  });

  it("shows upload and ratio for a torrent", async () => {
    setup("torrent", {
      torrent: {
        info_hash: "abc",
        sequential: false,
        upload_limit: 0,
        max_peers: 0,
        files: [],
        live: {
          peers: 38,
          seeds: 112,
          download_rate: 1,
          upload_rate: 2 * 1024 ** 2,
          downloaded_bytes: 1,
          uploaded_bytes: 1,
          ratio: 0.21,
          availability: 1.5,
          pieces: 10,
          pieces_done: 4,
          piece_map: [100, 0],
        },
      },
    });
    await screen.findByRole("heading", { name: "Blender.Open.Movie" });
    expect(document.querySelector("[data-kind=torrent]")).not.toBeNull();
    await waitFor(() =>
      expect(within(nums()).getByText("Upload rate")).toBeTruthy(),
    );
    expect(within(nums()).getByText("Ratio")).toBeTruthy();
    expect(within(nums()).getByText("0.21")).toBeTruthy();
    expect(screen.getByText("Peers and pieces")).toBeTruthy();
  });

  it("shows mirrors and retries for a web file", async () => {
    setup("http", {
      http: {
        url: "https://example.org/a.iso",
        host: "example.org",
        size: 10,
        resume: true,
        retries: 3,
        mirrors: [
          { host: "m1", url: "https://m1/a", priority: 1, state: "active" },
          { host: "m2", url: "https://m2/a", priority: 2, state: "standby" },
        ],
      },
    });
    await screen.findByRole("heading", { name: "Blender.Open.Movie" });
    expect(within(nums()).getByText("Mirrors")).toBeTruthy();
    expect(within(nums()).getByText("Retries")).toBeTruthy();
    expect(within(nums()).getByText("3")).toBeTruthy();
    expect(document.querySelector("[data-kind=http]")).not.toBeNull();
  });

  it("shows links and the service for a debrid job", async () => {
    setup("debrid", {
      debrid: {
        service: "realdebrid",
        service_label: "Real-Debrid",
        input: "magnet",
        status: "ready",
        percent: 100,
        remote_deleted: false,
        files: [{ name: "a.mkv", size: 5, done: true }],
        files_done: 1,
      },
    });
    await screen.findByRole("heading", { name: "Blender.Open.Movie" });
    expect(within(nums()).getByText("Links")).toBeTruthy();
    expect(within(nums()).getByText("Real-Debrid")).toBeTruthy();
  });

  it("shows files and retry for a remote job", async () => {
    setup("remote", {
      remote: {
        source: "nas",
        kind: "sftp",
        host: "nas.lan",
        path: "/x",
        delete_remote: false,
        files: 212,
        files_done: 38,
        bytes: 10,
        bytes_done: 4,
      },
    });
    await screen.findByRole("heading", { name: "Blender.Open.Movie" });
    expect(within(nums()).getByText("38 / 212")).toBeTruthy();
    expect(within(nums()).getByText("Retry")).toBeTruthy();
  });

  it("reaches files, log and edit in tabs, and the full page and close from the header", async () => {
    const user = userEvent.setup();
    const { onClose, api } = setup("nzb", {});
    await screen.findByRole("heading", { name: "Blender.Open.Movie" });
    await user.click(screen.getByRole("tab", { name: "Files" }));
    expect(await screen.findByRole("heading", { name: "Files" })).toBeTruthy();
    await user.click(screen.getByRole("tab", { name: "Log" }));
    await user.click(screen.getByRole("tab", { name: "Edit" }));
    expect(await screen.findByRole("button", { name: "Edit" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Open full page" }));
    expect(window.location.hash).toBe("#/job/a");
    await user.click(screen.getByRole("button", { name: "Close" }));
    expect(onClose).toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "Pause" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c: { method: string; path: string }) =>
            c.method === "POST" && c.path === "/api/v1/jobs/a/pause",
        ),
      ).toBe(true),
    );
  });
});
