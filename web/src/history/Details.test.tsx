import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { setCsrfToken } from "../api/client.ts";
import type { HistoryJob, JobSettings, Protocol } from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { Details } from "./Details.tsx";

// GONZBD-278: the details of a finished job show the fields of its own protocol and no other's.

const iso = (minutesAgo: number) =>
  new Date(Date.now() - minutesAgo * 60000).toISOString();

const GIB = 1024 ** 3;

const job = (kind: Protocol, over: Partial<HistoryJob> = {}): HistoryJob => ({
  id: "j1",
  name: "Release j1",
  category: "tv",
  priority: 0,
  state: "completed",
  outcome: "completed",
  bytes: 3 * GIB,
  created_at: iso(60),
  updated_at: iso(10),
  download_seconds: 540,
  postprocess_seconds: 12,
  output_path: "/downloads/complete/tv/Release.j1",
  failure: null,
  reported_to: "",
  cost: null,
  downloaded_bytes: 0,
  source_kind: kind,
  ...over,
});

const settings = (over: Record<string, unknown>) =>
  ({
    output_dir: "tv",
    post_process: 3,
    has_password: false,
    source: { kind: "url", client: "sonarr" },
    nzb_hash: "",
    incomplete_dir: "",
    output_path: "",
    space_needed_bytes: 0,
    retries: 0,
    ...over,
  }) as unknown as JobSettings;

function open(j: HistoryJob, detail: JobSettings) {
  const api = mockApi({
    "GET /api/v1/jobs/j1": { job: j, transitions: [], detail },
    "GET /api/v1/jobs/j1/logs": { job_id: "j1", output_path: "", stages: [] },
  });
  vi.stubGlobal("fetch", api.fetch);
  const noop = () => undefined;
  render(
    <Details
      job={j}
      onClose={noop}
      onRetry={noop}
      onMarkCompleted={noop}
      onRemove={noop}
      onChanged={noop}
    />,
  );
  return api;
}

const dialog = () => screen.getByRole("dialog", { name: "Release j1" });

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const seeding = (over: Record<string, unknown> = {}) => ({
  state: "done",
  reason: "ratio",
  uploaded_bytes: 5 * GIB,
  size_bytes: 3 * GIB,
  ratio: 1.67,
  seconds: 86400,
  started_at: iso(2000),
  ended_at: iso(100),
  peers: 0,
  ratio_limit: 1.5,
  time_limit: 0,
  ...over,
});

describe("History details per kind", () => {
  it("shows what a torrent uploaded and how its seeding ended, and nothing of Usenet", async () => {
    open(
      job("torrent"),
      settings({
        torrent: {
          info_hash: "0".repeat(40),
          sequential: false,
          upload_limit: 0,
          max_peers: 0,
          files: [],
          seeding: seeding(),
        },
      }),
    );
    const dlg = dialog();
    expect(await within(dlg).findByText("Uploaded")).toBeTruthy();
    expect(within(dlg).getByText("5.0 GiB")).toBeTruthy();
    expect(within(dlg).getByText("Ratio")).toBeTruthy();
    expect(within(dlg).getByText("Seeding")).toBeTruthy();
    expect(within(dlg).getByText(/Stopped at the ratio limit/)).toBeTruthy();
    for (const gone of ["Missing by server", "Downloaded from", "Debrid"])
      expect(within(dlg).queryByText(gone)).toBeNull();
    expect(within(dlg).queryByText(/par2/i)).toBeNull();
  });

  it("shows no seeding rows for a torrent that never seeded", async () => {
    open(
      job("torrent"),
      settings({
        torrent: {
          info_hash: "0".repeat(40),
          sequential: false,
          upload_limit: 0,
          max_peers: 0,
          files: [],
        },
      }),
    );
    const dlg = dialog();
    await waitFor(() => expect(screen.getByText("Release j1")).toBeTruthy());
    expect(within(dlg).queryByText("Uploaded")).toBeNull();
    expect(within(dlg).queryByText("Seeding")).toBeNull();
  });

  it("shows where a web file came from, its retries and its checksum", async () => {
    open(
      job("http"),
      settings({
        http: {
          url: "https://files.example.com/a.iso",
          host: "files.example.com",
          size: 3 * GIB,
          resume: true,
          served_by: ["mirror.example.net"],
          retries: 2,
          mirrors: [
            {
              host: "old.example.org",
              url: "https://old.example.org/a.iso",
              priority: 2,
              state: "dropped",
              reason: "served a file that does not match its hashes",
            },
          ],
          checksum: {
            algorithm: "sha256",
            value: "ab".repeat(32),
            state: "verified",
          },
        },
      }),
    );
    const dlg = dialog();
    expect(await within(dlg).findByText("Downloaded from")).toBeTruthy();
    expect(within(dlg).getByText("mirror.example.net")).toBeTruthy();
    expect(
      within(dlg).getByText("Requests tried again").nextSibling?.textContent,
    ).toBe("2");
    expect(
      within(dlg).getByText(/old\.example\.org: served a file/),
    ).toBeTruthy();
    expect(within(dlg).getByText(/sha256:abab.* · matches/)).toBeTruthy();
    for (const gone of ["Uploaded", "Seeding", "Missing by server"])
      expect(within(dlg).queryByText(gone)).toBeNull();
  });

  it("shows the source, path and files of a remote file", async () => {
    open(
      job("remote"),
      settings({
        remote: {
          source: "Seedbox",
          kind: "ftp",
          path: "incoming/a.mkv",
          delete_remote: false,
          files: 2,
          files_done: 2,
          bytes: 3 * GIB,
          bytes_done: 3 * GIB,
        },
      }),
    );
    const dlg = dialog();
    expect(await within(dlg).findByText("Seedbox · FTP")).toBeTruthy();
    expect(within(dlg).getByText("incoming/a.mkv")).toBeTruthy();
    expect(within(dlg).getByText("Kept")).toBeTruthy();
    expect(within(dlg).queryByText("Downloaded from")).toBeNull();
  });

  // GONZBD-293: a torrent that went through the cache check says which way it went and why.
  it("shows the route and the reason of a torrent that took the BitTorrent client", async () => {
    // Fails if the route or its reason is missing from the details.
    open(
      job("torrent"),
      settings({
        route: {
          route: "torrent",
          cache: "not_cached",
          reason_code: "not_cached",
          reason:
            "not cached at TorBox: downloading it with the BitTorrent client",
          service: "TorBox",
        },
      }),
    );
    const dlg = dialog();
    expect(await within(dlg).findByText("BitTorrent client")).toBeTruthy();
    expect(within(dlg).getByText("Not cached at TorBox")).toBeTruthy();
  });

  it("shows the service and account of a debrid job", async () => {
    open(
      job("debrid"),
      settings({
        debrid: {
          service: "realdebrid",
          service_label: "Real-Debrid",
          account: "Main account",
          input: "magnet",
          status: "ready",
          percent: 100,
          remote_deleted: false,
          files: [{ name: "a.mkv", size: 3 * GIB, done: true }],
          files_done: 1,
        },
      }),
    );
    const dlg = dialog();
    expect(await within(dlg).findByText("Real-Debrid")).toBeTruthy();
    expect(within(dlg).getByText("Main account")).toBeTruthy();
    expect(within(dlg).getByText("Magnet link")).toBeTruthy();
    expect(within(dlg).queryByText("Uploaded")).toBeNull();
  });

  it("shows none of these for a Usenet job, which keeps its per-server numbers", async () => {
    open(
      job("nzb", {
        state: "failed",
        outcome: "failed",
        output_path: "",
        failure: {
          stage: "download",
          reason: "3% of articles were missing",
          code: "articles_missing",
          short_blocks: 0,
          missing_by_server: [
            { server: "Alpha EU", missing: 3, total: 100, percent: 3 },
          ],
        },
      }),
      settings({ nzb_hash: "abc" }),
    );
    const dlg = dialog();
    expect(
      within(dlg).getByText("Articles missing on every server"),
    ).toBeTruthy();
    expect(within(dlg).getByText("Missing by server")).toBeTruthy();
    expect(within(dlg).getByText(/Failed at download/)).toBeTruthy();
    for (const gone of [
      "Uploaded",
      "Seeding",
      "Downloaded from",
      "Real-Debrid",
    ])
      expect(within(dlg).queryByText(gone)).toBeNull();
  });

  it("names the torrent's own cause and action when it fails", async () => {
    open(
      job("torrent", {
        state: "failed",
        outcome: "failed",
        output_path: "",
        reported_to: "Sonarr",
        failure: {
          stage: "fetch",
          reason: "no metadata arrived",
          code: "fetch_failed",
          // Numbers only a Usenet job has: a torrent does not show them even if the server sent some.
          short_blocks: 5,
          missing_by_server: [
            { server: "Alpha EU", missing: 3, total: 100, percent: 3 },
          ],
        },
      }),
      settings({}),
    );
    const dlg = dialog();
    expect(
      within(dlg).getByText("The torrent could not be fetched"),
    ).toBeTruthy();
    expect(within(dlg).getByText(/Failed at fetch torrent/)).toBeTruthy();
    expect(within(dlg).getByText(/no metadata arrived/)).toBeTruthy();
    expect(within(dlg).getByText(/joins the swarm again/)).toBeTruthy();
    expect(within(dlg).queryByText(/NZB/)).toBeNull();
    expect(within(dlg).queryByText("Missing by server")).toBeNull();
    expect(within(dlg).queryByText(/par2/i)).toBeNull();
  });
});
