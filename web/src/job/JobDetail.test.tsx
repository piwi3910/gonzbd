import {
  act,
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { setCsrfToken } from "../api/client.ts";
import type {
  ArticleCell,
  JobFile,
  JobState,
  Protocol,
  QueueJob,
  QueueStage,
} from "../api/types.ts";
import { Shell } from "../shell/Shell.tsx";
import {
  idleStatus,
  queueJob,
  queueList,
  queueSummary,
} from "../test/fixtures.ts";
import { formatSpeed } from "../format.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";
import { ppAfter, ppOn, stageIndex } from "./model.ts";

const GIB = 1024 ** 3;

const cell = (over: Partial<ArticleCell> = {}): ArticleCell => ({
  done: 0,
  in_flight: 0,
  missing_recoverable: 0,
  missing: 0,
  pending: 0,
  ...over,
});

const file = (name: string, over: Partial<JobFile> = {}): JobFile => ({
  name,
  size: 400 * 1024 ** 2,
  bytes_done: 0,
  segments: 100,
  segments_done: 0,
  missing_articles: 0,
  status: "queued",
  is_par2: false,
  held_back: false,
  ...over,
});

function running(state: JobState = "downloading"): QueueJob {
  return queueJob("a", {
    name: "Blender.Open.Movie",
    category: "movies",
    priority: 1,
    state,
    bytes: 38 * GIB,
    bytes_total: 38 * GIB,
    bytes_done: 27 * GIB,
    progress: 0.72,
    speed: 51 * 1024 ** 2,
    eta_seconds: 190,
    stage: POST_STAGE[state] ?? "download",
    stage_progress: POST_STAGE[state] ? 0.64 : 0,
    files_total: 4,
    position: 2,
  });
}

const POST_STAGE: Partial<Record<JobState, QueueStage>> = {
  verifying: "verify",
  repairing: "repair",
  extracting: "extract",
};

const settings = (over: Record<string, unknown> = {}) => ({
  output_dir: "movies",
  post_process: 3,
  has_password: true,
  source: { kind: "url", client: "radarr" },
  nzb_hash: "9f3c1d2e4b5a69788796a5b4c3d2e1f0a41e",
  incomplete_dir: "/downloads/incomplete/a",
  output_path: "/downloads/complete/movies/Blender.Open.Movie",
  space_needed_bytes: 76 * GIB,
  retries: 0,
  direct_unpack: true,
  direct_unpack_override: null,
  notify_on_completion: true,
  ...over,
});

const files = [
  file("movie.par2", {
    status: "done",
    is_par2: true,
    segments_done: 100,
    bytes_done: 400,
  }),
  file("movie.r00", { status: "done", segments_done: 100 }),
  file("movie.r01", {
    status: "missing",
    segments_done: 70,
    missing_articles: 30,
  }),
  file("movie.r02", { status: "downloading", segments_done: 40 }),
  file("movie.r03"),
  file("movie.vol000+10.par2", {
    status: "held_back",
    is_par2: true,
    held_back: true,
  }),
  file("movie.r04"),
  file("movie.r05"),
  file("movie.r06"),
  file("movie.r07"),
];

function setup(
  state: JobState = "downloading",
  extra: Record<string, unknown> = {},
  over: Record<string, unknown> = {},
  kind?: Protocol,
) {
  const qj = kind ? { ...running(state), source_kind: kind } : running(state);
  const { progress: _drop, ...job } = qj;
  void _drop;
  const api = mockApi({
    "GET /api/v1/queue": queueList([qj]),
    "GET /api/v1/queue/summary": queueSummary({ total: 1 }),
    "GET /api/v1/history": { total: 0, limit: 5, offset: 0, jobs: [] },
    "GET /api/v1/status": idleStatus,
    "GET /api/v1/categories": {
      categories: [
        { name: "*", dir: "", priority: 0, post_process: 3 },
        { name: "tv", dir: "tv", priority: 0, post_process: 3 },
        { name: "movies", dir: "movies", priority: 1, post_process: 3 },
      ],
    },
    "GET /api/v1/jobs/a": {
      job,
      transitions: [
        { from: "", to: "submitted", at: "2026-01-01T10:00:01Z" },
        {
          from: "queued",
          to: "downloading",
          explanation: "3 servers, 112 connections",
          at: "2026-01-01T10:00:14Z",
        },
      ],
      detail: { ...settings(over), progress: qj },
    },
    "GET /api/v1/jobs/a/files": ({ url }: { url: URL }) => {
      const limit = Number(url.searchParams.get("limit"));
      return {
        job_id: "a",
        live: true,
        total: files.length,
        offset: 0,
        limit,
        files: files.slice(0, limit),
      };
    },
    "GET /api/v1/jobs/a/articles": {
      job_id: "a",
      live: true,
      total_articles: 1000,
      buckets: 6,
      per_bucket: 167,
      totals: cell({
        done: 600,
        in_flight: 20,
        missing_recoverable: 10,
        missing: 5,
        pending: 365,
      }),
      cells: [
        cell({ done: 167 }),
        cell({ done: 150, missing_recoverable: 10 }),
        cell({ done: 160, missing: 5 }),
        cell({ done: 123, in_flight: 20 }),
        cell({ pending: 167 }),
        cell({ pending: 167 }),
      ],
      recovery_blocks: 1240,
      worst_files: [{ name: "movie.r01", missing: 15 }],
    },
    "GET /api/v1/jobs/a/servers": {
      job_id: "a",
      live: true,
      total_bytes: 27 * GIB,
      servers: [
        {
          id: "s1",
          name: "Alpha EU",
          bytes: 19 * GIB,
          articles: 100,
          missing: 3,
          share: 0.71,
          series: [
            { t: 1000, bps: 20 * 1024 ** 2 },
            { t: 1060, bps: 30 * 1024 ** 2 },
            { t: 1120, bps: 36 * 1024 ** 2 },
          ],
        },
        {
          id: "s2",
          name: "Bravo US",
          bytes: 8 * GIB,
          articles: 40,
          missing: 0,
          share: 0.29,
          series: [{ t: 1060, bps: 8 * 1024 ** 2 }],
        },
      ],
    },
    "GET /api/v1/jobs/a/explain": {
      job_id: "a",
      state,
      speed: 51 * 1024 ** 2,
      share_of_bandwidth: 0.61,
      limit: "providers",
      title: "Why 51.0 MB/s",
      summary:
        "This job gets 61% of the bandwidth. The limit is the providers.",
      evidence: [],
    },
    "GET /api/v1/jobs/a/logs": {
      job_id: "a",
      output_path: "",
      stages: [
        {
          stage: "verify",
          attempt: 1,
          started_at: "2026-01-01T10:20:00Z",
          ok: true,
          exit_code: 0,
          log: "all files verified",
        },
      ],
    },
    "GET /api/v1/jobs/a/password/reveal": { job_id: "a", password: "hunter2" },
    "POST /api/v1/jobs/a/pause": { ...job, state: "paused" },
    "POST /api/v1/jobs/a/resume": job,
    "PATCH /api/v1/jobs/a": job,
    "POST /api/v1/jobs/a/retry": { ...job, state: "queued" },
    "POST /api/v1/jobs/a/healthcheck": {
      job_id: "a",
      sampled: 40,
      servers: [
        { id: "s1", name: "Alpha EU", sampled: 40, present: 39, missing: 1 },
      ],
      predicted_completeness: 0.975,
      predicted_missing: 874,
      par2_blocks: 1240,
      par2_coverage: 1.42,
      verdict: "repairable",
      detail: "Some articles are missing everywhere.",
    },
    "POST /api/v1/jobs/bulk": {
      action: "cancel",
      ok: 1,
      failed: 0,
      results: [{ id: "a", ok: true }],
    },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

type Calls = { method: string; path: string; body: unknown }[];
const sent = (calls: Calls, method: string, path: string) =>
  calls
    .filter((c) => c.method === method && c.path === path)
    .map((c) => (c.body ? JSON.parse(c.body as string) : null));

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/job/a";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

/** The stepper's list: the breadcrumbs of the header are a list too. */
const stepperList = () =>
  screen.getAllByRole("list").find((el) => !el.closest("nav"))!;

describe("Job detail screen", () => {
  // GONZBD-274: the page names the protocol of the job.
  it("shows the protocol badge of the job in the header", async () => {
    setup("downloading", {}, {}, "torrent");
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    expect(
      document.querySelector(".gz2-head [data-kind=torrent]")?.textContent,
    ).toBe("BitTorrent");
  });

  // GONZBD-141: a running verify, repair or extract shows how far it is.
  it("shows the progress of the running stage in the stepper", async () => {
    setup("repairing");
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    const stages = stepperList();
    const repair = within(stages).getByText("Repair").closest("li");
    expect(repair?.getAttribute("aria-current")).toBe("step");
    expect(within(repair as HTMLElement).getByText("64%")).toBeTruthy();
    // The stream is fresher than the fetch.
    act(() => {
      FakeEventSource.last.emit("hello", { seq: 1, gap: false });
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "job",
            key: "a",
            data: { job_id: "a", stage: "repair", stage_progress: 0.9 },
          },
        ],
      });
    });
    expect(await within(repair as HTMLElement).findByText("90%")).toBeTruthy();
    expect(within(stages).queryByText("Extract 90%")).toBeNull();
  });

  // The numbers of every card come from the job API.
  it("shows the stages, the explanation, the stat cards and the details", async () => {
    setup();
    expect(
      await screen.findByRole("heading", {
        name: "Blender.Open.Movie",
        level: 1,
      }),
    ).toBeTruthy();
    // Stepper: queued and fetched are done, downloading is the current stage.
    const stages = stepperList();
    expect(
      within(stages)
        .getByText("Downloading")
        .closest("li")
        ?.getAttribute("aria-current"),
    ).toBe("step");
    expect(screen.getByText("Why 51.0 MB/s")).toBeTruthy();
    expect(screen.getByText(/The limit is the providers/)).toBeTruthy();
    expect(
      screen.getByText("71", { selector: ".az-stat__value" }),
    ).toBeTruthy(); // progress card
    expect(screen.getByText(/27.0 GiB of 38.0 GiB/)).toBeTruthy();
    expect(screen.getByText("61% of total bandwidth")).toBeTruthy();
    expect(
      screen.getByText(/^97\.56/, { selector: ".az-stat__value" }),
    ).toBeTruthy(); // 600 / (600 + 15) done of answered
    expect(screen.getByText(/15 missing · 1,240 par2 blocks/)).toBeTruthy();
    // Details card.
    expect(screen.getByText("/downloads/incomplete/a")).toBeTruthy();
    expect(screen.getByText("76.0 GiB incl. extraction")).toBeTruthy();
    expect(screen.getByText("radarr · nzb url")).toBeTruthy();
    expect(screen.getByText("High")).toBeTruthy();
    expect(screen.getByText("Submitted")).toBeTruthy();
    expect(screen.getByText("3 servers, 112 connections")).toBeTruthy();
    expect(screen.getByText("verify.log")).toBeTruthy();
  });

  // The map draws one cell per bucket; the worst thing in a cell sets its colour.
  it("draws the article map and says where articles are missing", async () => {
    setup();
    const map = await screen.findByRole("img", {
      name: /Article map: 600 of 1000/,
    });
    const cells = [...map.querySelectorAll(".gz-job-cell")].map((c) =>
      c.className.replace("gz-job-cell gz-job-cell--", ""),
    );
    expect(cells).toEqual(["good", "warn", "bad", "info", "none", "none"]);
    expect(screen.getByText(/Each cell is 167 articles of 1,000/)).toBeTruthy();
    expect(
      screen.getByText(
        /cluster in movie.r01. 15 missing; 10 are recoverable from par2 \(1,240 blocks available\)/,
      ),
    ).toBeTruthy();
    expect(screen.getByText("Alpha EU 71% · Bravo US 29%")).toBeTruthy();
  });

  // GONZBD-152: the job's cost comes from the bytes each server delivered and its block price.
  it("shows what the job cost on the servers with a block price", async () => {
    // Fails if the cost is left out, shown for a server without a price, or shown as zero for a job with none.
    setup("downloading", {
      "GET /api/v1/jobs/a/servers": {
        job_id: "a",
        live: false,
        total_bytes: 27 * GIB,
        cost: 0.93,
        currency: "USD",
        servers: [
          {
            id: "s1",
            name: "Alpha EU",
            bytes: 19 * GIB,
            articles: 100,
            missing: 3,
            share: 0.71,
            cost: null,
            series: [],
          },
          {
            id: "s3",
            name: "Charlie block",
            bytes: 8 * GIB,
            articles: 40,
            missing: 0,
            share: 0.29,
            cost: 0.93,
            currency: "USD",
            series: [],
          },
        ],
      },
    });
    const total = await screen.findByTestId("job-cost");
    expect(total.textContent).toContain("$0.93");
    const card = total.closest("section")!;
    expect(card.textContent).toMatch(/Charlie block.*\$0\.93/);
    expect(card.textContent).toContain("Alpha EU19.0 GiBCharlie block");
  });

  // A server's replies for this job (a 451 takedown) show in the job's server panel.
  // Fails if the per-job replies of GET /jobs/{id}/servers are not rendered.
  it("shows the replies a server gave for the job", async () => {
    setup("downloading", {
      "GET /api/v1/jobs/a/servers": {
        job_id: "a",
        live: true,
        total_bytes: GIB,
        cost: null,
        servers: [
          {
            id: "s1",
            name: "Giganews",
            bytes: GIB,
            articles: 10,
            missing: 3263,
            share: 1,
            cost: null,
            series: [],
            replies: [
              {
                code: 451,
                kind: "removed",
                text: "0 <x@y>",
                count_hour: 3263,
                count_total: 3263,
                first_seen: "2026-05-01T14:00:00Z",
                last_seen: "2026-05-01T15:00:00Z",
                last_job_id: "a",
              },
            ],
          },
        ],
      },
    });
    expect(
      await screen.findByText("Errors: 451 removed ×3,263 in the last hour"),
    ).toBeTruthy();
  });

  it("shows no cost for a job that used no priced server", async () => {
    // Fails if a null cost is rendered as a price.
    setup();
    await screen.findByText("Alpha EU 71% · Bravo US 29%");
    expect(screen.queryByTestId("job-cost")).toBeNull();
  });

  // Only eight files show until asked; the filter and "Show all files" load more from the API.
  it("lists eight files, shows all on request and filters by name", async () => {
    const { calls } = setup();
    await screen.findByText("movie.par2");
    expect(screen.getAllByRole("row")).toHaveLength(1 + 8);
    expect(screen.getByText("30 missing")).toBeTruthy();
    expect(screen.getByText("Held back")).toBeTruthy();
    expect(screen.getByText(/Showing 8 of 10/)).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Show all files" }),
    );
    await screen.findByText("movie.r07");
    expect(screen.getByText(/Showing 10 of 10/)).toBeTruthy();
    expect(
      calls.some(
        (c) =>
          c.path === "/api/v1/jobs/a/files" && c.search.includes("limit=500"),
      ),
    ).toBe(true);
    await userEvent.type(screen.getByLabelText("Filter files"), "r01");
    await waitFor(() => expect(screen.getAllByRole("row")).toHaveLength(2));
    expect(screen.getByText("movie.r01")).toBeTruthy();
    await userEvent.clear(screen.getByLabelText("Filter files"));
    await userEvent.type(screen.getByLabelText("Filter files"), "zzz");
    expect(await screen.findByText("No file matches the filter.")).toBeTruthy();
  });

  // Every control of the header goes to the API.
  it("pauses, moves to top, edits and removes through the API", async () => {
    const { calls } = setup();
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    await userEvent.click(screen.getByRole("button", { name: "Pause" }));
    await waitFor(() =>
      expect(sent(calls, "POST", "/api/v1/jobs/a/pause")).toHaveLength(1),
    );
    await userEvent.click(screen.getByRole("button", { name: "Move to top" }));
    await waitFor(() =>
      expect(sent(calls, "PATCH", "/api/v1/jobs/a")).toContainEqual({
        position: 0,
      }),
    );

    await userEvent.click(screen.getByRole("button", { name: "Edit" }));
    const dlg = await screen.findByRole("dialog", { name: "Edit job" });
    const name = within(dlg).getByLabelText("Name");
    await userEvent.clear(name);
    await userEvent.type(name, "Renamed");
    await userEvent.selectOptions(within(dlg).getByLabelText("Category"), "tv");
    const dir = within(dlg).getByLabelText("Output directory");
    await userEvent.clear(dir);
    await userEvent.type(dir, "Films/4K");
    await userEvent.selectOptions(within(dlg).getByLabelText("Priority"), "2");
    await userEvent.selectOptions(
      within(dlg).getByLabelText("Pause this job for"),
      "60",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Save changes" }),
    );
    await waitFor(() =>
      expect(screen.queryByRole("dialog", { name: "Edit job" })).toBeNull(),
    );
    const edit = sent(calls, "PATCH", "/api/v1/jobs/a").find((b) => b?.name);
    expect(edit).toMatchObject({
      name: "Renamed",
      category: "tv",
      output_dir: "Films/4K",
      priority: 2,
    });
    expect(Date.parse(edit.paused_until) - Date.now()).toBeGreaterThan(
      59 * 60_000,
    );

    await userEvent.click(screen.getByRole("button", { name: "Remove" }));
    await userEvent.click(
      await screen.findByRole("button", { name: "Remove download" }),
    );
    await waitFor(() =>
      expect(sent(calls, "POST", "/api/v1/jobs/bulk")).toContainEqual({
        ids: ["a"],
        action: "cancel",
        delete_data: false,
      }),
    );
  });

  // A refused field shows next to the field and keeps the dialog open.
  // GONZBD-252: the details card shows the job's speed limit and changes it from the same presets as the header.
  it("sets the speed limit of the job from the details card", async () => {
    const { calls } = setup();
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    const card = screen.getByRole("region", { name: "Details" });
    await userEvent.click(
      within(card).getByRole("button", { name: "No limit" }),
    );
    await userEvent.click(screen.getByRole("menuitem", { name: "50 MiB/s" }));
    await waitFor(() =>
      expect(sent(calls, "PATCH", "/api/v1/jobs/a")).toContainEqual({
        speed_limit: 50 * 1024 ** 2,
      }),
    );
  });

  it("shows the server's field error in the edit dialog", async () => {
    setup("queued", {
      "PATCH /api/v1/jobs/a": new Response(
        JSON.stringify({
          error: "invalid output_dir",
          field: "output_dir",
          detail: "outside the complete directory",
        }),
        { status: 400 },
      ),
    });
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    await userEvent.click(screen.getByRole("button", { name: "Edit" }));
    const dlg = await screen.findByRole("dialog", { name: "Edit job" });
    await userEvent.type(
      within(dlg).getByLabelText("Output directory"),
      "/../x",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Save changes" }),
    );
    expect(
      await within(dlg).findByText(/outside the complete directory/),
    ).toBeTruthy();
    expect(screen.getByRole("dialog", { name: "Edit job" })).toBeTruthy();
  });

  // The password stays masked until Reveal asks the API, and Save writes it back.
  it("reveals the password through the API and saves a new one", async () => {
    const { calls } = setup();
    const box = await screen.findByLabelText("Archive password", {
      selector: "input",
    });
    expect((box as HTMLInputElement).type).toBe("password");
    expect(sent(calls, "GET", "/api/v1/jobs/a/password/reveal")).toHaveLength(
      0,
    );
    await userEvent.click(screen.getByRole("button", { name: "Reveal" }));
    await waitFor(() =>
      expect(
        (
          screen.getByLabelText("Archive password", {
            selector: "input",
          }) as HTMLInputElement
        ).value,
      ).toBe("hunter2"),
    );
    expect(
      (
        screen.getByLabelText("Archive password", {
          selector: "input",
        }) as HTMLInputElement
      ).type,
    ).toBe("text");
    expect(sent(calls, "GET", "/api/v1/jobs/a/password/reveal")).toHaveLength(
      1,
    );
    await userEvent.clear(
      screen.getByLabelText("Archive password", { selector: "input" }),
    );
    await userEvent.type(
      screen.getByLabelText("Archive password", { selector: "input" }),
      "new-secret",
    );
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(calls, "PATCH", "/api/v1/jobs/a")).toContainEqual({
        password: "new-secret",
      }),
    );
  });

  // The switches set the post-processing level of the job.
  it("turns post-processing steps on and off through PATCH post_process", async () => {
    const { calls } = setup();
    const extract = await screen.findByRole("switch", {
      name: "Extract archives",
    });
    expect((extract as HTMLInputElement).checked).toBe(true);
    await userEvent.click(extract);
    await waitFor(() =>
      expect(sent(calls, "PATCH", "/api/v1/jobs/a")).toContainEqual({
        post_process: 1,
      }),
    );
    await userEvent.click(
      screen.getByRole("switch", { name: "Verify and repair" }),
    );
    await waitFor(() =>
      expect(sent(calls, "PATCH", "/api/v1/jobs/a")).toContainEqual({
        post_process: 0,
      }),
    );
  });

  // GONZBD-158: direct unpack and notify are the job's own flags.
  it("shows the direct unpack and notify switches with the artboard's hints and names the client", async () => {
    setup(
      "downloading",
      {},
      { direct_unpack: true, notify_on_completion: true },
    );
    const direct = await screen.findByRole("switch", { name: /Direct unpack/ });
    expect((direct as HTMLInputElement).checked).toBe(true);
    expect(
      screen.getByText("Extract finished volumes while the rest downloads"),
    ).toBeTruthy();
    const notify = screen.getByRole("switch", {
      name: /Notify the app that added it on completion/,
    });
    expect((notify as HTMLInputElement).checked).toBe(true);
    expect(
      screen.getByText("Via its history poll; no push needed"),
    ).toBeTruthy();
  });

  it("sets direct_unpack and notify_on_completion through PATCH", async () => {
    const { calls } = setup(
      "downloading",
      {},
      { direct_unpack: true, notify_on_completion: true },
    );
    await userEvent.click(
      await screen.findByRole("switch", { name: /Direct unpack/ }),
    );
    await waitFor(() =>
      expect(sent(calls, "PATCH", "/api/v1/jobs/a")).toContainEqual({
        direct_unpack: false,
      }),
    );
    await userEvent.click(
      screen.getByRole("switch", {
        name: /Notify the app that added it on completion/,
      }),
    );
    await waitFor(() =>
      expect(sent(calls, "PATCH", "/api/v1/jobs/a")).toContainEqual({
        notify_on_completion: false,
      }),
    );
  });

  it("keeps notify editable on a finished job and disables direct unpack without extraction", async () => {
    const { calls } = setup(
      "completed",
      {},
      { direct_unpack: true, notify_on_completion: true },
    );
    const direct = await screen.findByRole("switch", { name: /Direct unpack/ });
    expect((direct as HTMLInputElement).disabled).toBe(true);
    const notify = screen.getByRole("switch", {
      name: /Notify the app that added it on completion/,
    });
    expect((notify as HTMLInputElement).disabled).toBe(false);
    await userEvent.click(notify);
    await waitFor(() =>
      expect(sent(calls, "PATCH", "/api/v1/jobs/a")).toContainEqual({
        notify_on_completion: false,
      }),
    );
  });

  it("turns direct unpack off and disables it when the job does not extract", async () => {
    setup("downloading", {}, { post_process: 1, direct_unpack: true });
    const none = await screen.findByRole("switch", { name: /Direct unpack/ });
    expect((none as HTMLInputElement).disabled).toBe(true);
    expect((none as HTMLInputElement).checked).toBe(false);
  });

  // Failed jobs get the two retries; each is one call with its mode.
  it("retries a failed job in either mode", async () => {
    const { calls } = setup("failed");
    await userEvent.click(
      await screen.findByRole("button", { name: "Retry download" }),
    );
    await waitFor(() =>
      expect(sent(calls, "POST", "/api/v1/jobs/a/retry")).toContainEqual({
        mode: "download",
      }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Retry post-processing" }),
    );
    await waitFor(() =>
      expect(sent(calls, "POST", "/api/v1/jobs/a/retry")).toContainEqual({
        mode: "postprocess",
      }),
    );
    expect(screen.queryByRole("button", { name: "Remove" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Pause" })).toBeNull();
  });

  // GONZBD-212: the toast of a download retry says how many articles are kept and fetched.
  it("shows the retry plan in the toast after a download retry", async () => {
    const { qj } = { qj: running("failed") };
    const { progress: _drop, ...job } = qj;
    void _drop;
    setup("failed", {
      "POST /api/v1/jobs/a/retry": {
        ...job,
        state: "queued",
        retry: {
          mode: "resume",
          articles_total: 4200,
          articles_kept: 4120,
          articles_download: 80,
          text: "4120 of 4200 articles are kept; 80 will download.",
        },
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Retry download" }),
    );
    await screen.findByText("Queued for another download");
    expect(
      screen.getByText("4120 of 4200 articles are kept; 80 will download."),
    ).toBeTruthy();
  });

  it("says in the toast that a retry downloads everything again", async () => {
    const { qj } = { qj: running("failed") };
    const { progress: _drop, ...job } = qj;
    void _drop;
    setup("failed", {
      "POST /api/v1/jobs/a/retry": {
        ...job,
        state: "queued",
        retry: {
          mode: "full",
          articles_total: 4200,
          articles_kept: 0,
          articles_download: 4200,
          text: "The earlier files are gone or unusable, so all 4200 articles download again.",
        },
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Retry download" }),
    );
    await screen.findByText(/so all 4200 articles download again/);
  });

  // A finished job is fixed: no pause, edit or switches.
  it("locks a completed job", async () => {
    setup("completed");
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    expect(screen.queryByRole("button", { name: "Edit" })).toBeNull();
    expect(
      (
        screen.getByRole("switch", {
          name: "Extract archives",
        }) as HTMLInputElement
      ).disabled,
    ).toBe(true);
    expect(
      (
        screen.getByLabelText("Archive password", {
          selector: "input",
        }) as HTMLInputElement
      ).disabled,
    ).toBe(true);
  });

  // The health check is one POST; its verdict and numbers show under the map.
  it("runs the health check and shows the verdict", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Check health" }),
    );
    expect(
      await screen.findByText("Health check: repairable with PAR2"),
    ).toBeTruthy();
    expect(sent(calls, "POST", "/api/v1/jobs/a/healthcheck")).toHaveLength(1);
    expect(
      screen.getByText(/Predicted completeness 97.5%, PAR2 coverage 142%/),
    ).toBeTruthy();
    expect(screen.getByText(/Alpha EU has 39 of 40/)).toBeTruthy();
  });

  // A server without the job views still shows the job: the cards without data say so.
  // GONZBD-203: a queued job shows its completion forecast and the reasons.
  it("shows the completion forecast of a queued job with its reasons", async () => {
    // Fails if the forecast card is missing from the job detail, leaves out a reason, or shows
    // a forecast for a job that has none yet.
    setup("queued", {
      "GET /api/v1/jobs/a/forecast": {
        forecast: {
          job_id: "a",
          class: "unlikely",
          sampled: 40,
          missing_share: 0.85,
          par2_coverage: 0,
          age_days: 3300,
          age_rate: 0.61,
          created_at: "2026-12-12T10:00:00Z",
          outcome: "",
          finished_at: null,
          reasons: [
            {
              code: "sample_missing",
              severity: "bad",
              params: { missing: 34, sampled: 40 },
            },
            { code: "par2_none", severity: "bad" },
          ],
        },
      },
    });
    const card = await screen.findByRole("heading", {
      name: "Completion forecast",
    });
    const panel = within(card.closest("section")!);
    expect(await panel.findByText("Unlikely to complete")).toBeTruthy();
    expect(
      panel.getByText("34 of 40 sampled articles missing on all servers"),
    ).toBeTruthy();
    expect(panel.getByText("No PAR2 recovery data")).toBeTruthy();
  });

  it("shows no forecast card while the forecast is still being made", async () => {
    // Fails if an empty forecast leaves a card behind.
    setup("queued", { "GET /api/v1/jobs/a/forecast": { forecast: null } });
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    expect(
      screen.queryByRole("heading", { name: "Completion forecast" }),
    ).toBeNull();
  });

  it("still renders when the extra views are missing", async () => {
    setup("downloading", {
      "GET /api/v1/jobs/a/files": new Response("{}", { status: 501 }),
      "GET /api/v1/jobs/a/articles": new Response("{}", { status: 501 }),
      "GET /api/v1/jobs/a/servers": new Response("{}", { status: 501 }),
      "GET /api/v1/jobs/a/explain": new Response("{}", { status: 501 }),
    });
    expect(
      await screen.findByRole("heading", {
        name: "Blender.Open.Movie",
        level: 1,
      }),
    ).toBeTruthy();
    expect(await screen.findByText("Loading the article map…")).toBeTruthy();
  });

  // Job events from the stream refresh the screen without waiting for the poll.
  it("reloads when the stream reports a change of the job", async () => {
    const { calls } = setup();
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    const before = sent(calls, "GET", "/api/v1/jobs/a/files").length;
    act(() => {
      FakeEventSource.last.emit("hello", { seq: 0, gap: false });
      FakeEventSource.last.emit("batch", {
        seq: 1,
        items: [{ topic: "jobs", key: "a", data: running("paused") }],
      });
    });
    await waitFor(() =>
      expect(sent(calls, "GET", "/api/v1/jobs/a/files").length).toBeGreaterThan(
        before,
      ),
    );
  });

  it("explains an unknown job", async () => {
    setup("downloading", {
      "GET /api/v1/jobs/a": new Response(
        JSON.stringify({ error: "job not found" }),
        { status: 404 },
      ),
    });
    expect(await screen.findByText("Could not load the job")).toBeTruthy();
    expect(screen.getByText(/job not found/)).toBeTruthy();
  });
});

describe("Job detail: play while downloading", () => {
  const streamFiles = {
    job_id: "a",
    files: [
      {
        name: "movie.mp4",
        size: 400 * 1024 ** 2,
        ready_bytes: 100 * 1024 ** 2,
        state: "downloading",
        content_type: "video/mp4",
        kind: "video",
        playable: "yes",
        source: "download",
      },
      {
        name: "movie.mkv",
        size: 900 * 1024 ** 2,
        ready_bytes: 900 * 1024 ** 2,
        state: "ready",
        content_type: "video/x-matroska",
        kind: "video",
        playable: "maybe",
        source: "unpacked",
      },
      {
        name: "movie.avi",
        size: 100,
        ready_bytes: 100,
        state: "ready",
        content_type: "video/x-msvideo",
        kind: "video",
        playable: "no",
        source: "output",
      },
    ],
  };

  // GONZBD-205: a file that can be played has a Play button, a player with the range endpoint as its source, and a note when the container may not play.
  it("plays a file in a video element and notes containers a browser may not play", async () => {
    setup("downloading", { "GET /api/v1/jobs/a/stream": streamFiles });
    const card = await screen.findByRole("region", { name: "Play" });
    expect(within(card).getByText("Downloading 25%")).toBeTruthy();
    expect(within(card).getAllByText("Ready")).toHaveLength(2);
    // MKV may not play, AVI never does: a note for each, and no Play button for AVI.
    expect(within(card).getByText(/may not play MKV/)).toBeTruthy();
    expect(
      within(card).getByText(/cannot play some of these formats/),
    ).toBeTruthy();
    expect(within(card).getAllByRole("button", { name: "Play" })).toHaveLength(
      2,
    );
    await userEvent.click(
      within(card).getAllByRole("button", { name: "Play" })[0],
    );
    const video = card.querySelector("video");
    expect(video).toBeTruthy();
    expect(video?.getAttribute("src")).toMatch(
      /\/api\/v1\/jobs\/a\/stream\/file\?name=movie\.mp4$/,
    );
    expect(within(card).getByText(/Playing while it downloads/)).toBeTruthy();
    await userEvent.click(
      within(card).getByRole("button", { name: "Close player" }),
    );
    expect(card.querySelector("video")).toBeNull();
  });

  // GONZBD-205: the external player gets a signed link to copy and an .m3u, never a key.
  it("copies a signed link and offers the playlist for an external player", async () => {
    const writeText = vi.fn(async () => undefined);
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: { writeText },
    });
    const signed =
      "http://localhost:8080/api/v1/jobs/a/stream/file?name=movie.mp4&exp=1&sig=abc";
    const api = setup("downloading", {
      "GET /api/v1/jobs/a/stream": streamFiles,
      "GET /api/v1/jobs/a/stream-link": {
        name: "movie.mp4",
        url: "/api/v1/jobs/a/stream/file?name=movie.mp4&exp=1&sig=abc",
        absolute_url: signed,
        playlist_url: "/api/v1/jobs/a/stream-playlist?name=movie.mp4",
        expires_at: "2026-01-01T16:00:00Z",
      },
    });
    const card = await screen.findByRole("region", { name: "Play" });
    await userEvent.click(
      within(card).getAllByRole("button", { name: "Copy link" })[0],
    );
    await waitFor(() => expect(writeText).toHaveBeenCalledWith(signed));
    const link = api.calls.find((c) => c.path === "/api/v1/jobs/a/stream-link");
    expect(link?.search).toBe("?name=movie.mp4");
    expect(await screen.findByText("Link copied")).toBeTruthy();
    const m3u = within(card).getAllByRole("link", { name: ".m3u playlist" })[0];
    expect(m3u.getAttribute("href")).toMatch(
      /\/api\/v1\/jobs\/a\/stream-playlist\?name=movie\.mp4$/,
    );
    // The page itself never holds the signed link in its markup.
    expect(card.innerHTML).not.toContain("sig=");
  });

  it("shows no play card when the job has nothing to play", async () => {
    setup("downloading", {
      "GET /api/v1/jobs/a/stream": { job_id: "a", files: [] },
    });
    await screen.findByRole("heading", {
      name: "Blender.Open.Movie",
      level: 1,
    });
    await waitFor(() => expect(screen.getByText("Files")).toBeTruthy());
    expect(screen.queryByRole("region", { name: "Play" })).toBeNull();
  });
});

// GONZBD-276: a job's detail shows what its kind has.
describe("Job detail per kind", () => {
  const GET_ARTICLES = "/api/v1/jobs/a/articles";
  const GET_SERVERS = "/api/v1/jobs/a/servers";
  const torrentLive = (over: Record<string, unknown> = {}) => ({
    peers: 12,
    seeds: 3,
    download_rate: 2 * 1024 ** 2,
    upload_rate: 512 * 1024,
    downloaded_bytes: 4000,
    uploaded_bytes: 2000,
    ratio: 0.5,
    availability: 2.5,
    pieces: 8,
    pieces_done: 2,
    piece_map: [100, 100, 40, 0, -1],
    ...over,
  });
  const torrent = (live: unknown = torrentLive()) => ({
    torrent: {
      info_hash: "0123456789abcdef0123456789abcdef01234567",
      sequential: false,
      upload_limit: 0,
      max_peers: 0,
      files: [
        {
          index: 0,
          path: "Show/a.mkv",
          size: 100,
          selected: true,
          done: 60,
          priority: "normal",
        },
      ],
      ...(live ? { live } : {}),
    },
  });
  const paths = (api: { calls: { path: string }[] }) =>
    api.calls.map((c) => c.path);
  const heading = () =>
    screen.findByRole("heading", { name: "Blender.Open.Movie", level: 1 });

  it("keeps a Usenet job's detail: article health, article map, bytes by server and its stages", async () => {
    const api = setup("downloading", {}, {}, "nzb");
    await heading();
    expect(await screen.findByText("Article health")).toBeTruthy();
    expect(await screen.findByText("Article map")).toBeTruthy();
    expect(await screen.findByText("Where the bytes came from")).toBeTruthy();
    expect(screen.getByText("Verify and repair")).toBeTruthy();
    expect(screen.queryByText("Peers and pieces")).toBeNull();
    const labels = within(stepperList())
      .getAllByRole("listitem")
      .map((li) => li.textContent);
    expect(labels).toHaveLength(7);
    expect(paths(api)).toContain(GET_ARTICLES);
    expect(paths(api)).toContain(GET_SERVERS);
  });

  it("asks a job from an older server, which names no kind, for its articles and servers", async () => {
    const api = setup();
    await heading();
    expect(await screen.findByText("Article map")).toBeTruthy();
    expect(paths(api)).toContain(GET_ARTICLES);
    expect(paths(api)).toContain(GET_SERVERS);
  });

  it("shows a torrent's peers and pieces and nothing of the news servers", async () => {
    const api = setup("downloading", {}, torrent(), "torrent");
    await heading();
    const card = (
      await screen.findByRole("heading", {
        name: "Peers and pieces",
      })
    ).closest("section") as HTMLElement;
    const row = (label: string) =>
      within(card).getByText(label).parentElement?.textContent;
    expect(row("Peers")).toContain("12");
    expect(row("Seeds")).toContain("3");
    expect(row("Download rate")).toContain(formatSpeed(2 * 1024 ** 2));
    expect(row("Upload rate")).toContain(formatSpeed(512 * 1024));
    expect(row("Ratio")).toContain("0.50");
    expect(row("Availability")).toContain("2.50");
    const map = within(card).getByRole("img", { name: /2 of 8 pieces/ });
    expect(map.children).toHaveLength(5);
    // The cards and the requests of Usenet are not there.
    for (const gone of [
      "Article health",
      "Article map",
      "Where the bytes came from",
      "Verify and repair",
      "NZB hash",
    ])
      expect(screen.queryByText(gone)).toBeNull();
    await waitFor(() => expect(paths(api)).toContain("/api/v1/jobs/a/files"));
    expect(paths(api)).not.toContain(GET_ARTICLES);
    expect(paths(api)).not.toContain(GET_SERVERS);
    // Its stepper is the torrent's.
    const stepper = stepperList();
    expect(within(stepper).getAllByRole("listitem")).toHaveLength(5);
    for (const step of ["Queued", "Downloading", "Check", "Extract", "Seed"])
      expect(within(stepper).getByText(step)).toBeTruthy();
    for (const step of ["Fetched", "Verify", "Repair", "Finalize"])
      expect(within(stepper).queryByText(step)).toBeNull();
    // The files and their priorities are the torrent card's, whatever the settings say.
    expect(screen.getByText("Show/a.mkv")).toBeTruthy();
  });

  it("shows the compact screen of a torrent with its peers, and of a Usenet job with its servers", async () => {
    const narrow = (q: string) => ({
      matches: q.includes("600px"),
      media: q,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    });
    vi.stubGlobal("matchMedia", narrow);
    const compact = () =>
      within(document.querySelector(".gz-job-m") as HTMLElement);
    setup("downloading", {}, torrent(), "torrent");
    await heading();
    expect(await compact().findByText("Availability")).toBeTruthy();
    expect(compact().getByText("Ratio")).toBeTruthy();
    for (const gone of ["Servers", "Health", "Par2"])
      expect(compact().queryByText(gone)).toBeNull();
    cleanup();
    setup("downloading", {}, {}, "nzb");
    await heading();
    expect(await compact().findByText("Servers")).toBeTruthy();
    expect(compact().getByText("Par2")).toBeTruthy();
    expect(compact().queryByText("Availability")).toBeNull();
  });

  const noUsenet = (api: { calls: { path: string }[] }) => {
    for (const gone of [
      "Article health",
      "Article map",
      "Where the bytes came from",
      "Verify and repair",
      "NZB hash",
      "Peers and pieces",
    ])
      expect(screen.queryByText(gone)).toBeNull();
    expect(screen.queryByText(/par2 recovery files/)).toBeNull();
    expect(paths(api)).not.toContain(GET_ARTICLES);
    expect(paths(api)).not.toContain(GET_SERVERS);
  };
  const stepper = () => within(stepperList());
  const card = async (name: string) =>
    within(
      (await screen.findByRole("heading", { name })).closest(
        "section",
      ) as HTMLElement,
    );

  it("shows where a web file comes from, its mirrors, resume, retries and checksum, and no Usenet card", async () => {
    const api = setup(
      "downloading",
      {},
      {
        http: {
          url: "https://REDACTED@files.example.com/a/disk.iso?token=REDACTED",
          host: "files.example.com",
          filename: "disk.iso",
          size: 4 * 1024 ** 3,
          resume: true,
          mirrors: [
            {
              host: "m1.example.org",
              url: "https://m1.example.org/disk.iso",
              priority: 1,
              state: "dropped",
              reason: "served a file that does not match its hashes",
            },
            {
              host: "m2.example.org",
              url: "https://m2.example.org/disk.iso",
              priority: 2,
              state: "active",
            },
          ],
          checksum: {
            algorithm: "sha256",
            value: "ab".repeat(32),
            state: "pending",
          },
          live: { connections: 3, retries: 2 },
        },
      },
      "http",
    );
    await heading();
    const src = await card("Web file");
    expect(
      src.getByText(/files\.example\.com\/a\/disk\.iso\?token=REDACTED/),
    ).toBeTruthy();
    expect(
      src.getByText("Yes, an interrupted download continues"),
    ).toBeTruthy();
    expect(src.getByText("Requests tried again").nextSibling?.textContent).toBe(
      "2",
    );
    expect(src.getByText("Connections").nextSibling?.textContent).toBe("3");
    expect(src.getByText(/sha256:abab/)).toBeTruthy();
    expect(src.getByText("not checked yet")).toBeTruthy();
    const rows = src.getAllByRole("row").slice(1);
    expect(rows).toHaveLength(2);
    expect(within(rows[0]!).getByText("Dropped")).toBeTruthy();
    expect(
      within(rows[0]!).getByText(/does not match its hashes/),
    ).toBeTruthy();
    expect(within(rows[1]!).getByText("In use")).toBeTruthy();
    noUsenet(api);
    for (const step of ["Queued", "Downloading", "Extract", "Finalize"])
      expect(stepper().getByText(step)).toBeTruthy();
    expect(stepper().getAllByRole("listitem")).toHaveLength(4);
    // Direct unpack and repair are Usenet's.
    expect(screen.queryByText("Verify and repair")).toBeNull();
    expect(screen.queryByText("Direct unpack")).toBeNull();
  });

  it("shows a checksum that does not match", async () => {
    setup(
      "failed",
      {},
      {
        http: {
          url: "https://files.example.com/a.iso",
          host: "files.example.com",
          size: 0,
          resume: null,
          checksum: {
            algorithm: "sha256",
            value: "cd".repeat(32),
            state: "mismatch",
          },
        },
      },
      "http",
    );
    await heading();
    const src = await card("Web file");
    expect(src.getByText("does not match")).toBeTruthy();
    // Nothing is known of the server before the first answer.
    expect(src.getAllByText("Not known yet").length).toBeGreaterThan(0);
  });

  it("shows the remote source and path of a remote file, and no Usenet card", async () => {
    const api = setup(
      "downloading",
      {},
      {
        remote: {
          source: "Seedbox",
          kind: "sftp",
          host: "seedbox.example.net",
          path: "incoming/a.mkv",
          delete_remote: true,
          files: 4,
          files_done: 1,
          bytes: 4 * 1024 ** 3,
          bytes_done: 1024 ** 3,
        },
      },
      "remote",
    );
    await heading();
    const src = await card("Remote file");
    expect(src.getByText("Seedbox · SFTP")).toBeTruthy();
    expect(src.getByText("seedbox.example.net")).toBeTruthy();
    expect(src.getByText("incoming/a.mkv")).toBeTruthy();
    expect(src.getByText(/1 of 4 · 1\.0 GiB of 4\.0 GiB/)).toBeTruthy();
    expect(src.getByText("Deleted once the output is published")).toBeTruthy();
    noUsenet(api);
    expect(stepper().getAllByRole("listitem")).toHaveLength(4);
  });

  it("shows the debrid service, account, conversion progress and links, and no Usenet card", async () => {
    const api = setup(
      "downloading",
      {},
      {
        debrid: {
          service: "realdebrid",
          service_label: "Real-Debrid",
          account: "Main account",
          moved_from: ["Spare", "Old"],
          input: "magnet",
          status: "downloading",
          percent: 42.5,
          remote_deleted: false,
          files: [
            { name: "Some.Show.S01E01.mkv", size: 700 * 1024 ** 2, done: true },
            { name: "Some.Show.S01E01.nfo", size: 3000, done: false },
          ],
          files_done: 1,
        },
      },
      "debrid",
    );
    await heading();
    const src = await card("Debrid download");
    expect(src.getByText("Real-Debrid")).toBeTruthy();
    expect(src.getByText("Main account")).toBeTruthy();
    // GONZBD-295: the accounts the job moved on from are named.
    expect(src.getByText("Spare, Old")).toBeTruthy();
    expect(src.getByText("Magnet link")).toBeTruthy();
    expect(src.getByText("Fetching the files")).toBeTruthy();
    expect(src.getByRole("meter").getAttribute("aria-valuenow")).toBe("43");
    expect(src.getByText("Some.Show.S01E01.mkv")).toBeTruthy();
    expect(src.getAllByText("Fetched")).toHaveLength(1);
    noUsenet(api);
    // The service is working on it: the stepper is at its Service step.
    const steps = stepper().getAllByRole("listitem");
    expect(steps).toHaveLength(5);
    expect(
      stepper()
        .getByText("Service")
        .closest("li")
        ?.getAttribute("aria-current"),
    ).toBe("step");
    expect(stepper().getByText("43%")).toBeTruthy();
  });

  it("shows no links yet for a debrid item the service has not finished", async () => {
    setup(
      "downloading",
      {},
      {
        debrid: {
          input: "link",
          status: "queued",
          percent: 0,
          remote_deleted: false,
          files: [],
          files_done: 0,
        },
      },
      "debrid",
    );
    await heading();
    const src = await card("Debrid download");
    expect(
      src.getByText(/the service has not finished with the item/),
    ).toBeTruthy();
    expect(src.getByText("Hoster link")).toBeTruthy();
  });

  it("says a torrent that is not in the client has no peers", async () => {
    setup("paused", {}, torrent(null), "torrent");
    await heading();
    expect(await screen.findByText(/not connected to peers now/)).toBeTruthy();
  });

  it("updates the live numbers with the refresh of the job", async () => {
    let n = 0;
    setup(
      "downloading",
      {
        "GET /api/v1/jobs/a": () => {
          n++;
          const qj = { ...running(), source_kind: "torrent" as const };
          const { progress: _p, ...job } = qj;
          void _p;
          return {
            job,
            transitions: [],
            detail: {
              ...settings(torrent(torrentLive({ peers: n === 1 ? 12 : 31 }))),
              progress: qj,
            },
          };
        },
      },
      {},
      "torrent",
    );
    await heading();
    const card = (
      await screen.findByRole("heading", {
        name: "Peers and pieces",
      })
    ).closest("section") as HTMLElement;
    expect(
      within(card).getByText("Peers").parentElement?.textContent,
    ).toContain("12");
    act(() => {
      FakeEventSource.last.emit("hello", { seq: 1, gap: false });
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [{ topic: "job", key: "a", data: { job_id: "a" } }],
      });
    });
    await waitFor(() =>
      expect(
        within(card).getByText("Peers").parentElement?.textContent,
      ).toContain("31"),
    );
  });
});

describe("job model", () => {
  it("maps states to stepper stages", () => {
    expect(stageIndex("queued")).toBe(2);
    expect(stageIndex("repairing")).toBe(4);
    expect(stageIndex("completed")).toBe(7);
    expect(
      stageIndex("failed", [{ from: "extracting", to: "failed", at: "" }]),
    ).toBe(5);
  });
  it("sets the post-processing level from the switches", () => {
    expect(ppOn(2, "extract")).toBe(true);
    expect(ppOn(2, "delete")).toBe(false);
    expect(ppAfter("extract", false)).toBe(1);
    expect(ppAfter("delete", true)).toBe(3);
    expect(ppAfter("repair", false)).toBe(0);
  });
});
