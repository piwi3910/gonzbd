import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import type {
  HistoryJob,
  HistorySummary,
  Job,
  JobState,
} from "../api/types.ts";
import { LiveContext, type LiveView } from "../events/useEventStream.ts";
import { initialStream } from "../events/stream.ts";
import { mockApi, type Call } from "../test/helpers.ts";
import { History } from "./History.tsx";
import { lastDays, rangeBounds } from "./model.ts";

const iso = (minutesAgo: number) =>
  new Date(Date.now() - minutesAgo * 60000).toISOString();

const row = (id: string, over: Partial<HistoryJob> = {}): HistoryJob => ({
  id,
  name: `Release ${id}`,
  category: "tv",
  priority: 0,
  state: "completed",
  outcome: "completed",
  bytes: 3 * 1024 ** 3,
  created_at: iso(60),
  updated_at: iso(10),
  download_seconds: 540,
  postprocess_seconds: 122,
  output_path: `/downloads/complete/tv/Release.${id}`,
  failure: null,
  reported_to: "",
  cost: null,
  downloaded_bytes: 0,
  ...over,
});

const failed = row("f1", {
  state: "failed",
  outcome: "failed",
  output_path: "",
  reported_to: "Sonarr",
  explanation: "3.1% of articles were missing on all 3 servers",
  failure: {
    stage: "verify",
    reason: "3.1% of articles were missing on all 3 servers",
    code: "repair_insufficient",
    detail: {
      code: "repair.insufficient",
      params: { bad: 1214, available: 1000, short: 214 },
      text: "1214 blocks are damaged or missing but only 1000 recovery blocks exist",
    },
    short_blocks: 214,
    missing_by_server: [
      { server: "Alpha EU", missing: 31, total: 1000, percent: 3.1 },
      { server: "Bravo US", missing: 34, total: 1000, percent: 3.4 },
    ],
  },
});
const repaired = row("r1", { outcome: "repaired" });
const cancelled = row("c1", {
  state: "cancelled",
  outcome: "cancelled",
  output_path: "",
});
const rows = [row("a"), repaired, failed, cancelled];

const summary: HistorySummary = {
  completed: 1261,
  failed: 23,
  cancelled: 4,
  total: 1288,
  repaired: 12,
  success_rate: 98.2,
  median_done_seconds: 840,
  median_download_seconds: 540,
  median_postprocess_seconds: 300,
  bytes_delivered: 9.8 * 1024 ** 4,
  bytes_per_day: 326 * 1024 ** 3,
  previous: { completed: 1200, failed: 32, cancelled: 3 },
  daily: [
    { day: "2026-12-01", completed: 38, failed: 1 },
    { day: "2026-12-02", completed: 41, failed: 0 },
    { day: "2026-12-03", completed: 44, failed: 2 },
  ],
};

const logs = {
  job_id: "f1",
  output_path: "",
  stages: [
    {
      stage: "verify",
      attempt: 1,
      started_at: iso(30),
      finished_at: iso(29),
      ok: false,
      exit_code: 2,
      error: "exit 2",
      log: "Repair is not possible.\nNeed 214 more blocks.",
    },
  ],
};

/** Answers a history query from the fixed rows, narrowed by the outcome tab. */
function list({ url }: { url: URL }) {
  const outcome = url.searchParams.get("outcome");
  const jobs = outcome ? rows.filter((j) => j.state === outcome) : rows;
  return { total: jobs.length, limit: 10, offset: 0, jobs };
}

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/history": list,
    "GET /api/v1/history/summary": summary,
    "GET /api/v1/categories": {
      categories: [
        { name: "tv", dir: "", priority: 0, post_process: 3 },
        { name: "movies", dir: "", priority: 0, post_process: 3 },
      ],
    },
    "GET /api/v1/history/retention": {
      history_retention_days: 90,
      history_retention_count: 10000,
    },
    "GET /api/v1/jobs/f1": { job: failed, transitions: [] },
    "GET /api/v1/jobs/f1/logs": logs,
    "POST /api/v1/jobs/bulk": {
      action: "retry",
      ok: 1,
      failed: 0,
      results: [{ id: "f1", ok: true }],
    },
    "DELETE /api/v1/history": { deleted: 1, files_removed: 0, failed: [] },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<History />);
  return api;
}

const listCalls = (calls: Call[], path = "/api/v1/history") =>
  calls
    .filter((c) => c.method === "GET" && c.path === path)
    .map((c) => new URLSearchParams(c.search));
const tr = (name: string) =>
  screen.getByRole("button", { name }).closest("tr") as HTMLElement;
const body = (calls: Call[], method: string, path: string) =>
  JSON.parse(
    calls.find((c) => c.method === method && c.path === path)!.body as string,
  );

beforeEach(() => {
  setCsrfToken("tok");
  window.location.hash = "#/history";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("History summary and table", () => {
  // Each card reads its own field of the summary: swapped fields or units show up here.
  it("shows the summary strip, the outcome tabs with counts and a row per job", async () => {
    setup();
    await screen.findByText("Release a");
    expect(screen.getByText("1,261")).toBeTruthy();
    expect(screen.getByText("98.2% success")).toBeTruthy();
    expect(screen.getAllByText("23").length).toBe(2); // the card and the tab
    expect(screen.getByText("−9")).toBeTruthy();
    expect(screen.getByText(/vs. previous 30 days/)).toBeTruthy();
    expect(screen.getByText("14")).toBeTruthy();
    expect(screen.getByText("min")).toBeTruthy();
    expect(
      screen.getByText("download 9 min · post-process 5 min"),
    ).toBeTruthy();
    expect(screen.getByText("9.8")).toBeTruthy();
    expect(screen.getByText("TiB")).toBeTruthy();
    expect(screen.getByText("326 GiB a day")).toBeTruthy();
    expect(screen.getByText(/1,288 jobs in the last 30 days/)).toBeTruthy();
    const tabs = screen.getByRole("tablist");
    expect(within(tabs).getByRole("tab", { name: /All\s*1288/ })).toBeTruthy();
    expect(within(tabs).getByRole("tab", { name: /Failed\s*23/ })).toBeTruthy();

    const a = within(tr("Release a"));
    expect(a.getByText("Completed")).toBeTruthy();
    expect(a.getByText("3.0 GiB")).toBeTruthy();
    expect(a.getByText("11 m 02 s")).toBeTruthy();
    expect(a.getByText("/downloads/complete/tv/Release.a")).toBeTruthy();
    expect(within(tr("Release r1")).getByText("Repaired")).toBeTruthy();
    const f = within(tr("Release f1"));
    expect(f.getByText("Failed")).toBeTruthy();
    expect(f.getByText(/Sonarr notified/)).toBeTruthy();
    const c = within(tr("Release c1"));
    expect(c.getByText("Cancelled")).toBeTruthy();
    expect(c.getByText("files kept in incomplete")).toBeTruthy();
  });

  // GONZBD-274: every row names its protocol; a job without a kind is an NZB.
  it("shows the protocol badge of each kind in the rows", async () => {
    const kinds = ["nzb", "torrent", "debrid", "http", "remote"] as const;
    const names = ["Usenet", "BitTorrent", "Debrid", "HTTP", "Remote files"];
    const js = [
      ...kinds.map((k) => row(`k-${k}`, { source_kind: k })),
      row("k-old"),
    ];
    setup({
      "GET /api/v1/history": {
        total: js.length,
        limit: 10,
        offset: 0,
        jobs: js,
      },
    });
    await screen.findByText("Release k-nzb");
    kinds.forEach((k, i) => {
      const badge = tr(`Release k-${k}`).querySelector(`[data-protocol=${k}]`);
      expect(badge?.textContent, k).toBe(names[i]);
    });
    expect(
      tr("Release k-old").querySelector("[data-protocol=nzb]")?.textContent,
    ).toBe("Usenet");
  });

  // The protocol filter lists every protocol (even those without a job), narrows the list and lives in the address.
  it("filters by protocol, keeps the choice in the address and keeps it over a reload", async () => {
    const mixed = [
      row("n1", { source_kind: "nzb" }),
      row("t1", { source_kind: "torrent" }),
      row("d1", { source_kind: "debrid" }),
    ];
    const answer = ({ url }: { url: URL }) => {
      const k = url.searchParams.get("kind");
      const jobs = mixed.filter((j) => !k || j.source_kind === k);
      return {
        total: jobs.length,
        limit: 10,
        offset: 0,
        jobs,
        kinds: ["nzb", "torrent", "debrid"],
      };
    };
    const first = setup({ "GET /api/v1/history": answer });
    await screen.findByText("Release n1");
    const select = screen.getByRole("combobox", {
      name: "Protocol",
    }) as HTMLSelectElement;
    expect([...select.options].map((o) => o.textContent)).toEqual([
      "All protocols",
      "Usenet",
      "BitTorrent",
      "Debrid",
      "HTTP",
      "Remote files",
    ]);
    await userEvent.selectOptions(select, "torrent");
    await waitFor(() =>
      expect(listCalls(first.calls).at(-1)!.get("kind")).toBe("torrent"),
    );
    // The summary and the export follow the same filter.
    await waitFor(() =>
      expect(
        listCalls(first.calls, "/api/v1/history/summary").at(-1)!.get("kind"),
      ).toBe("torrent"),
    );
    await waitFor(() => expect(screen.queryByText("Release n1")).toBeNull());
    expect(screen.getByText("Release t1")).toBeTruthy();
    expect(window.location.hash).toBe("#/history?kind=torrent");

    cleanup();
    const again = setup({ "GET /api/v1/history": answer });
    await screen.findByText("Release t1");
    expect(listCalls(again.calls)[0]!.get("kind")).toBe("torrent");
    expect(
      (screen.getByRole("combobox", { name: "Protocol" }) as HTMLSelectElement)
        .value,
    ).toBe("torrent");
    expect(screen.queryByText("Release n1")).toBeNull();
  });

  it("sends the protocol with a removal by filter, as a list", async () => {
    window.location.hash = "#/history?kind=torrent";
    const failedT = row("ft", {
      state: "failed",
      outcome: "failed",
      source_kind: "torrent",
      output_path: "",
    });
    const { calls } = setup({
      "GET /api/v1/history": {
        total: 1,
        limit: 10,
        offset: 0,
        jobs: [failedT],
        kinds: ["nzb", "torrent"],
      },
    });
    await screen.findByText("Release ft");
    await userEvent.click(screen.getByRole("button", { name: "Clear failed" }));
    const dlg = await screen.findByRole("dialog", {
      name: /^Remove .* from history\?$/,
    });
    expect(within(dlg).getByText(/of the chosen protocol/)).toBeTruthy();
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Remove from history" }),
    );
    await waitFor(() =>
      expect(body(calls, "DELETE", "/api/v1/history").filter.kind).toEqual([
        "torrent",
      ]),
    );
  });

  // The tab, the debounced search, the category, a date preset and the sort must reach both the list and the summary.
  it("sends outcome, search, category, range and sort, and goes back to page one", async () => {
    const { calls } = setup();
    await screen.findByText("Release a");
    await userEvent.click(screen.getByRole("tab", { name: /Failed/ }));
    await waitFor(() =>
      expect(listCalls(calls).some((p) => p.get("outcome") === "failed")).toBe(
        true,
      ),
    );
    await userEvent.type(screen.getByLabelText("Search history"), "elephant");
    await waitFor(() =>
      expect(listCalls(calls).some((p) => p.get("q") === "elephant")).toBe(
        true,
      ),
    );
    await userEvent.selectOptions(screen.getByLabelText("Category"), "movies");
    await waitFor(() =>
      expect(listCalls(calls).some((p) => p.get("category") === "movies")).toBe(
        true,
      ),
    );
    await userEvent.click(screen.getByRole("button", { name: /–/ }));
    await userEvent.click(screen.getByRole("button", { name: "Last 7 days" }));
    const want = rangeBounds(lastDays(7));
    await waitFor(() =>
      expect(
        listCalls(calls).some(
          (p) => p.get("from") === want.from && p.get("to") === want.to,
        ),
      ).toBe(true),
    );
    await userEvent.click(screen.getByRole("button", { name: "Size" }));
    await waitFor(() =>
      expect(listCalls(calls).some((p) => p.get("sort") === "size")).toBe(true),
    );
    const last = listCalls(calls).at(-1)!;
    expect(last.get("offset")).toBe("0");
    // The summary gets the same range and search, but not the outcome (the tabs show every count).
    const s = listCalls(calls, "/api/v1/history/summary").at(-1)!;
    expect(s.get("q")).toBe("elephant");
    expect(s.get("from")).toBe(want.from);
    expect(s.has("outcome")).toBe(false);
  });

  // Picking a failure reason must reach the list as code=, return to page one,
  // and leave the summary alone so the tabs keep counting every outcome.
  it("filters by failure reason", async () => {
    const { calls } = setup();
    await screen.findByText("Release a");
    const select = screen.getByLabelText("Failure reason");
    expect(
      within(select)
        .getAllByRole("option")
        .map((o) => o.textContent),
    ).toContain("Not enough repair data");
    await userEvent.selectOptions(select, "repair_insufficient");
    await waitFor(() =>
      expect(
        listCalls(calls).some((p) => p.get("code") === "repair_insufficient"),
      ).toBe(true),
    );
    const last = listCalls(calls).at(-1)!;
    expect(last.get("offset")).toBe("0");
    const s = listCalls(calls, "/api/v1/history/summary").at(-1)!;
    expect(s.has("code")).toBe(false);
    await userEvent.selectOptions(select, "");
    await waitFor(() =>
      expect(listCalls(calls).at(-1)!.has("code")).toBe(false),
    );
  });

  // Typing must not query on every keystroke.
  it("waits for a pause in typing before searching", async () => {
    const { calls } = setup();
    await screen.findByText("Release a");
    const before = listCalls(calls).length;
    await userEvent.type(screen.getByLabelText("Search history"), "abc", {
      delay: 10,
    });
    expect(listCalls(calls).length).toBe(before);
    await waitFor(() => expect(listCalls(calls).length).toBe(before + 1));
  });

  it("says so when nothing matches the filters", async () => {
    setup({
      "GET /api/v1/history": { total: 0, limit: 10, offset: 0, jobs: [] },
    });
    await userEvent.type(await screen.findByLabelText("Search history"), "zzz");
    await screen.findByText("No finished jobs match these filters.");
  });

  // The export is a plain download of the same filters, authorised by the session cookie.
  it("links the CSV export with the active filters", async () => {
    setup();
    await screen.findByText("Release a");
    await userEvent.click(screen.getByRole("tab", { name: /Failed/ }));
    const link = screen.getByRole("link", {
      name: /Export CSV/,
    }) as HTMLAnchorElement;
    await waitFor(() =>
      expect(link.getAttribute("href")).toContain("outcome=failed"),
    );
    expect(link.getAttribute("href")).toContain("/api/v1/history/export.csv?");
    expect(link.getAttribute("href")).toContain("from=");
    expect(link.hasAttribute("download")).toBe(true);
  });
});

describe("History failure details", () => {
  // The drawer is where a failed job explains itself: reason, per-server misses and the next step.
  it("opens the failure with its reason, short blocks and missing by server", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Release f1" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Release f1" });
    expect(within(dlg).getByText("Not enough repair data")).toBeTruthy();
    // The precise reason is worded from its code and parameters, with the code beside it.
    expect(
      within(dlg).getByText(
        /1,214 blocks are damaged or missing, but only 1,000 recovery blocks exist\./,
      ),
    ).toBeTruthy();
    expect(within(dlg).getByText("repair.insufficient")).toBeTruthy();
    expect(
      within(dlg).getByText(/3.1% of articles were missing on all 3 servers/),
    ).toBeTruthy();
    expect(within(dlg).getByText(/still short by 214 blocks/)).toBeTruthy();
    expect(within(dlg).getByText(/Failed at verify/)).toBeTruthy();
    expect(within(dlg).getByText("Alpha EU")).toBeTruthy();
    expect(within(dlg).getByText("3.1% missing")).toBeTruthy();
    expect(within(dlg).getByText("3.4% missing")).toBeTruthy();
    expect(within(dlg).getByText("Sonarr · status Failed")).toBeTruthy();
    expect(within(dlg).getByText("What happens next")).toBeTruthy();
    expect(
      await within(dlg).findByText(/verify, attempt 1: failed/),
    ).toBeTruthy();
    expect(within(dlg).getByText("Verify · attempt 1 of 1")).toBeTruthy();
  });

  // GONZBD-152: the drawer shows what the job cost on servers with a block price, and nothing when none.
  it("shows the job's cost, and no cost line for a job without one", async () => {
    // Fails if a null cost is shown as a price or a recorded cost is not shown.
    setup({
      "GET /api/v1/history": () => ({
        total: 2,
        limit: 10,
        offset: 0,
        jobs: [row("a", { cost: 0.93, currency: "USD" }), row("b")],
      }),
      "GET /api/v1/jobs/a": { job: row("a"), transitions: [] },
      "GET /api/v1/jobs/b": { job: row("b"), transitions: [] },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Release a" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Release a" });
    expect(within(dlg).getByText("Cost")).toBeTruthy();
    expect(within(dlg).getByText("$0.93")).toBeTruthy();
    await userEvent.click(within(dlg).getByRole("button", { name: /close/i }));
    await userEvent.click(
      await screen.findByRole("button", { name: "Release b" }),
    );
    const dlg2 = await screen.findByRole("dialog", { name: "Release b" });
    expect(within(dlg2).queryByText("Cost")).toBeNull();
  });

  // Retrying the download is the bulk retry action on that one job.
  it("retries the download through the bulk retry action", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Release f1" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Release f1" });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Retry download" }),
    );
    await screen.findByText("1 job queued again");
    expect(body(calls, "POST", "/api/v1/jobs/bulk")).toEqual({
      ids: ["f1"],
      action: "retry",
    });
  });

  it("retries post-processing and explains a refusal", async () => {
    const { calls } = setup({
      "POST /api/v1/jobs/f1/postprocess": new Response(
        JSON.stringify({
          error: "cannot retry",
          detail: "the job's downloaded files are gone",
        }),
        { status: 409 },
      ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Release f1" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Release f1" });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Retry post-processing" }),
    );
    await within(dlg).findByText(/Cannot run post-processing again/);
    expect(within(dlg).getByText(/downloaded files are gone/)).toBeTruthy();
    expect(
      calls.some(
        (c) => c.method === "POST" && c.path === "/api/v1/jobs/f1/postprocess",
      ),
    ).toBe(true);
  });

  it("closes with the close button", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Release f1" }),
    );
    await userEvent.click(
      within(await screen.findByRole("dialog")).getByRole("button", {
        name: "Close",
      }),
    );
    expect(screen.queryByRole("dialog", { name: "Release f1" })).toBeNull();
  });
});

describe("History bulk actions", () => {
  async function select(...names: string[]) {
    await screen.findByText("Release a");
    for (const n of names)
      await userEvent.click(
        screen.getByRole("checkbox", { name: `Select ${n}` }),
      );
  }

  // Only failed jobs can be retried; the others in the selection must not be sent.
  it("retries only the failed jobs of a selection", async () => {
    const { calls } = setup();
    await select("Release a", "Release f1");
    const bar = screen.getByRole("toolbar", {
      name: "Actions for the selected jobs",
    });
    expect(within(bar).getByText("2 selected")).toBeTruthy();
    await userEvent.click(within(bar).getByRole("button", { name: /Retry 1/ }));
    await screen.findByText("1 job queued again");
    expect(body(calls, "POST", "/api/v1/jobs/bulk").ids).toEqual(["f1"]);
  });

  // Removing from history must leave files alone unless the box is ticked.
  it("removes rows from history without deleting files by default", async () => {
    const { calls } = setup();
    await select("Release a", "Release c1");
    await userEvent.click(
      screen.getByRole("button", { name: "Remove from history" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Remove 2 jobs from history?",
    });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Remove from history" }),
    );
    await screen.findByText("Removed 1 job from history");
    expect(body(calls, "DELETE", "/api/v1/history")).toEqual({
      ids: ["a", "c1"],
      delete_files: false,
    });
    expect(screen.getByText("Files on disk were left alone.")).toBeTruthy();
  });

  it("deletes files only when asked and says which rows stayed", async () => {
    const { calls } = setup({
      "DELETE /api/v1/history": {
        deleted: 0,
        files_removed: 0,
        failed: [{ id: "a", error: "refusing to delete outside the folders" }],
      },
    });
    await select("Release a");
    await userEvent.click(screen.getByRole("button", { name: "Delete files" }));
    const dlg = await screen.findByRole("dialog");
    expect(
      (
        within(dlg).getByLabelText(
          /Also delete the files on disk/,
        ) as HTMLInputElement
      ).checked,
    ).toBe(true);
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Delete files and remove" }),
    );
    await screen.findByText(/kept because their files could not be deleted/);
    expect(body(calls, "DELETE", "/api/v1/history")).toEqual({
      ids: ["a"],
      delete_files: true,
    });
  });

  // Clear failed removes every failed job of the range by filter, not just the page.
  it("clears failed jobs by filter", async () => {
    const { calls } = setup();
    await screen.findByText("Release a");
    await userEvent.click(screen.getByRole("button", { name: "Clear failed" }));
    const dlg = await screen.findByRole("dialog", {
      name: "Remove 23 failed jobs from history?",
    });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Remove from history" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "DELETE")).toBe(true),
    );
    const sent = body(calls, "DELETE", "/api/v1/history");
    expect(sent.filter.outcome).toBe("failed");
    expect(sent.filter.from).toBeTruthy();
    expect(sent.delete_files).toBe(false);
  });
});

describe("History retention", () => {
  // Both limits must be PUT together; 0 days is "Forever".
  it("saves the limits as they are changed", async () => {
    const { calls } = setup({
      "PUT /api/v1/history/retention": {
        history_retention_days: 365,
        history_retention_count: 10000,
      },
    });
    await screen.findByText("Release a");
    await userEvent.selectOptions(
      await screen.findByLabelText("Keep history for"),
      "1 year",
    );
    await screen.findByText("Retention saved.");
    expect(body(calls, "PUT", "/api/v1/history/retention")).toEqual({
      history_retention_days: 365,
      history_retention_count: 10000,
    });
    const max = screen.getByLabelText("Maximum rows");
    await userEvent.clear(max);
    await userEvent.type(max, "500{Enter}");
    await waitFor(() =>
      expect(calls.filter((c) => c.method === "PUT").length).toBe(2),
    );
    expect(
      JSON.parse(calls.filter((c) => c.method === "PUT")[1]!.body as string),
    ).toEqual({ history_retention_days: 365, history_retention_count: 500 });
  });

  it("rejects a count that is not a whole number", async () => {
    const { calls } = setup();
    const max = await screen.findByLabelText("Maximum rows");
    await userEvent.clear(max);
    await userEvent.type(max, "12x{Enter}");
    await screen.findByText("Enter a whole number, 0 or more.");
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
  });
});

// GONZBD-158: what a failed job downloaded and kept, keeping failed jobs, and the row keys.
describe("History failed rows, retention switch and keys", () => {
  const GIB = 1024 ** 3;
  const partial = row("f1", {
    ...failed,
    bytes: 8.8 * GIB,
    downloaded_bytes: 8.6 * GIB,
    kept: {
      dir: "/downloads/incomplete/job_01JF8PN2B9QX",
      files: 41,
      bytes: 8.6 * GIB,
    },
  });

  it("shows downloaded of total and the kept files of a failed job", async () => {
    setup({
      "GET /api/v1/history": () => ({
        total: 1,
        limit: 10,
        offset: 0,
        jobs: [partial],
      }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Release f1" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Release f1" });
    expect(within(dlg).getByText("Downloaded")).toBeTruthy();
    expect(within(dlg).getByText("8.6 of 8.8 GiB")).toBeTruthy();
    expect(within(dlg).getByText("Kept files")).toBeTruthy();
    expect(
      within(dlg).getByText(/\/downloads\/incomplete\/job_01JF8PN2B9QX/),
    ).toBeTruthy();
    expect(within(dlg).getByText(/41 files · 8\.6 GiB/)).toBeTruthy();
    expect(
      within(dlg).getByText(/re-uses the 8\.6 GiB already downloaded/),
    ).toBeTruthy();
  });

  it("shows neither line for a failed job that kept nothing", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Release f1" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Release f1" });
    expect(within(dlg).queryByText("Downloaded")).toBeNull();
    expect(within(dlg).queryByText("Kept files")).toBeNull();
  });

  it("switches keeping failed jobs on and off through the retention PUT", async () => {
    const { calls } = setup({
      "GET /api/v1/history/retention": {
        history_retention_days: 90,
        history_retention_count: 10000,
        history_keep_failed: false,
      },
      "PUT /api/v1/history/retention": {
        history_retention_days: 90,
        history_retention_count: 10000,
        history_keep_failed: true,
      },
    });
    const sw = await screen.findByRole("switch", {
      name: "Keep failed jobs until handled",
    });
    expect((sw as HTMLInputElement).checked).toBe(false);
    await userEvent.click(sw);
    await waitFor(() =>
      expect(body(calls, "PUT", "/api/v1/history/retention")).toEqual({
        history_retention_days: 90,
        history_retention_count: 10000,
        history_keep_failed: true,
      }),
    );
    await waitFor(() =>
      expect(
        (
          screen.getByRole("switch", {
            name: "Keep failed jobs until handled",
          }) as HTMLInputElement
        ).checked,
      ).toBe(true),
    );
  });

  // J and K move a cursor, X selects the row under it, Space opens its details.
  it("moves with J and K, selects with X and opens the details with Space", async () => {
    setup();
    await screen.findByText("Release a");
    const cursorRows = () =>
      [...document.querySelectorAll("tr.gz-cursor")].map((r) =>
        r.getAttribute("data-job"),
      );
    expect(cursorRows()).toEqual([]);
    await userEvent.keyboard("j");
    expect(cursorRows()).toEqual(["a"]);
    await userEvent.keyboard("jj");
    expect(cursorRows()).toEqual(["f1"]);
    await userEvent.keyboard("k");
    expect(cursorRows()).toEqual(["r1"]);
    // Stops at the ends.
    await userEvent.keyboard("kkkk");
    expect(cursorRows()).toEqual(["a"]);
    await userEvent.keyboard("jjjjjj");
    expect(cursorRows()).toEqual(["c1"]);

    // X selects and unselects the row under the cursor.
    await userEvent.keyboard("x");
    expect(screen.getByText("1 selected")).toBeTruthy();
    expect(
      (
        screen.getByRole("checkbox", {
          name: "Select Release c1",
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
    await userEvent.keyboard("x");
    expect(screen.queryByText("1 selected")).toBeNull();

    // Space opens the details of the row under the cursor.
    await userEvent.keyboard("k");
    expect(screen.queryByRole("dialog", { name: "Release f1" })).toBeNull();
    await userEvent.keyboard(" ");
    expect(
      await screen.findByRole("dialog", { name: "Release f1" }),
    ).toBeTruthy();
  });

  it("ignores the keys while typing in a field", async () => {
    setup();
    await screen.findByText("Release a");
    await userEvent.type(screen.getByLabelText("Search history"), "jjx k ");
    expect(document.querySelectorAll("tr.gz-cursor")).toHaveLength(0);
    expect(screen.queryByText(/selected/)).toBeNull();
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("History live updates", () => {
  const view = (over: Partial<LiveView>, jobUpdates: Job[] = []): LiveView => ({
    stream: { ...initialStream, jobUpdates },
    connection: "open",
    refetchTick: 0,
    batchTick: 0,
    ...over,
  });
  const done = (state: JobState): Job => ({ ...rows[0]!, id: "9", state });

  function liveApi() {
    const api = mockApi({
      "GET /api/v1/history": list,
      "GET /api/v1/history/summary": summary,
      "GET /api/v1/categories": { categories: [] },
      "GET /api/v1/history/retention": {
        history_retention_days: 0,
        history_retention_count: 0,
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    return api;
  }
  const ui = (v: LiveView) => (
    <LiveContext.Provider value={v}>
      <History />
    </LiveContext.Provider>
  );

  // The event stream replaces jobUpdates on every batch, so a finished job is
  // only visible for one batch. Dropping the reload when the next batch
  // arrives (a 250 ms progress event) would leave History stale.
  it("reloads after a job finished on the stream even when the next batch no longer carries it", async () => {
    const { calls } = liveApi();
    const { rerender } = render(ui(view({})));
    await screen.findByText("Release a");
    const before = listCalls(calls).length;
    rerender(ui(view({ batchTick: 1 }, [done("cancelled")])));
    rerender(ui(view({ batchTick: 2 })));
    await waitFor(() => expect(listCalls(calls).length).toBe(before + 1), {
      timeout: 2000,
    });
    expect(listCalls(calls, "/api/v1/history/summary").length).toBe(before + 1);
  });

  // After a stream interruption the client cannot know what finished.
  it("reloads when the stream reconnects", async () => {
    const { calls } = liveApi();
    const { rerender } = render(ui(view({})));
    await screen.findByText("Release a");
    const before = listCalls(calls).length;
    rerender(ui(view({ refetchTick: 1, batchTick: 1 })));
    await waitFor(() => expect(listCalls(calls).length).toBe(before + 1), {
      timeout: 2000,
    });
  });
});

// GONZBD-163: every row shows how much of the job arrived out of its size.
describe("History downloaded of total", () => {
  const GIB = 1024 ** 3;
  it("shows downloaded of total in each row's Size cell and the plain size without a record", async () => {
    // Fails if a row with a recorded delivery shows only the total, a row without one shows a made-up figure,
    // or a job of unknown size shows anything but the dash.
    setup({
      "GET /api/v1/history": () => ({
        total: 3,
        limit: 10,
        offset: 0,
        jobs: [
          row("d1", { bytes: 8.8 * GIB, downloaded_bytes: 8.6 * GIB }),
          row("d2", { bytes: 2 * GIB, downloaded_bytes: 0 }),
          row("d3", { bytes: 0, downloaded_bytes: 0 }),
        ],
      }),
    });
    const sizeOf = async (name: string) =>
      (await screen.findByRole("button", { name }))
        .closest("tr")!
        .querySelector("td.gz-num")!.textContent;
    expect(await sizeOf("Release d1")).toBe("8.6 of 8.8 GiB");
    expect(await sizeOf("Release d2")).toBe("2.0 GiB");
    expect(await sizeOf("Release d3")).toBe("—");
  });
});

// GONZBD-189: mark a failed job completed by hand, and the archive view.
describe("History mark as completed and archive", () => {
  const archivedRow = row("o1", {
    name: "Old release",
    archived: true,
    updated_at: new Date(Date.now() - 60 * 864e5).toISOString(),
  });
  const marked = row("m1", {
    marked_completed: true,
    output_path: "/downloads/incomplete/m1",
  });

  /** The list answers the archive query with the archived rows, the rest with the usual ones. */
  function archiveList({ url }: { url: URL }) {
    if (url.searchParams.get("archived") === "true") {
      const q = url.searchParams.get("q") ?? "";
      const jobs = [archivedRow].filter((j) => j.name.includes(q));
      return { total: jobs.length, limit: 10, offset: 0, jobs };
    }
    return list({ url });
  }

  // Fails if the action is sent without the confirmation, to the wrong ids, or with another action name.
  it("marks a failed job completed from its details after a confirmation", async () => {
    const { calls } = setup({
      "POST /api/v1/jobs/bulk": {
        action: "mark_completed",
        ok: 1,
        failed: 0,
        results: [{ id: "f1", ok: true }],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Release f1" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Release f1" });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Mark as completed" }),
    );
    const ask = await screen.findByRole("dialog", {
      name: "Mark this failed job as completed?",
    });
    expect(
      calls.some((c) => c.method === "POST" && c.path === "/api/v1/jobs/bulk"),
    ).toBe(false);
    expect(within(ask).getByText(/stay where they are/)).toBeTruthy();
    await userEvent.click(
      within(ask).getByRole("button", { name: "Mark as completed" }),
    );
    await screen.findByText("1 job marked as completed");
    expect(body(calls, "POST", "/api/v1/jobs/bulk")).toEqual({
      ids: ["f1"],
      action: "mark_completed",
    });
  });

  // Only failed jobs of the selection are sent, as with retry.
  it("marks only the failed jobs of a selection as completed", async () => {
    const { calls } = setup({
      "POST /api/v1/jobs/bulk": {
        action: "mark_completed",
        ok: 1,
        failed: 0,
        results: [{ id: "f1", ok: true }],
      },
    });
    await screen.findByText("Release a");
    for (const n of ["Release a", "Release f1"])
      await userEvent.click(
        screen.getByRole("checkbox", { name: `Select ${n}` }),
      );
    const bar = screen.getByRole("toolbar", {
      name: "Actions for the selected jobs",
    });
    await userEvent.click(
      within(bar).getByRole("button", { name: /Mark completed 1/ }),
    );
    const ask = await screen.findByRole("dialog", {
      name: "Mark this failed job as completed?",
    });
    await userEvent.click(
      within(ask).getByRole("button", { name: "Mark as completed" }),
    );
    await screen.findByText("1 job marked as completed");
    expect(body(calls, "POST", "/api/v1/jobs/bulk").ids).toEqual(["f1"]);
  });

  it("says in the row and the details that a job was marked by hand", async () => {
    setup({
      "GET /api/v1/history": () => ({
        total: 1,
        limit: 10,
        offset: 0,
        jobs: [marked],
      }),
      "GET /api/v1/jobs/m1": { job: marked, transitions: [] },
      "GET /api/v1/jobs/m1/logs": { ...logs, job_id: "m1" },
    });
    await screen.findByText(/marked as completed by hand/);
    const r = within(tr("Release m1"));
    expect(r.getByText("Completed")).toBeTruthy();
    expect(r.getByText("/downloads/incomplete/m1")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Release m1" }));
    const dlg = await screen.findByRole("dialog", { name: "Release m1" });
    expect(within(dlg).getByText("Marked as completed by hand")).toBeTruthy();
    expect(
      within(dlg).queryByRole("button", { name: "Mark as completed" }),
    ).toBeNull();
  });

  // Fails if the archive view still sends the date range, forgets archived on the summary, or ignores the search.
  it("lists the archive without a date range, searchable, and moves a job back", async () => {
    const { calls } = setup({
      "GET /api/v1/history": archiveList,
      "POST /api/v1/jobs/bulk": {
        action: "unarchive",
        ok: 1,
        failed: 0,
        results: [{ id: "o1", ok: true }],
      },
    });
    await screen.findByText("Release a");
    expect(listCalls(calls)[0]!.get("archived")).toBeNull();
    await userEvent.click(screen.getByRole("radio", { name: "Archive" }));
    await screen.findByText("Old release");
    expect(screen.queryByText("Release a")).toBeNull();
    const last = listCalls(calls).at(-1)!;
    expect(last.get("archived")).toBe("true");
    expect(last.get("from")).toBeNull();
    expect(last.get("to")).toBeNull();
    expect(
      listCalls(calls, "/api/v1/history/summary").at(-1)!.get("archived"),
    ).toBe("true");
    expect(screen.getByText(/archived job/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Clear failed" })).toBeNull();

    await userEvent.type(
      screen.getByRole("searchbox", { name: "Search the archive" }),
      "nothing",
    );
    await screen.findByText("No finished jobs match these filters.");
    expect(listCalls(calls).at(-1)!.get("q")).toBe("nothing");
    await userEvent.clear(
      screen.getByRole("searchbox", { name: "Search the archive" }),
    );
    await screen.findByText("Old release");

    await userEvent.click(
      screen.getByRole("button", { name: "More actions for Old release" }),
    );
    await userEvent.click(
      await screen.findByRole("menuitem", { name: "Move back to history" }),
    );
    await screen.findByText("1 job moved back to history");
    expect(body(calls, "POST", "/api/v1/jobs/bulk")).toEqual({
      ids: ["o1"],
      action: "unarchive",
    });
  });

  it("removes a job from the archive", async () => {
    const { calls } = setup({ "GET /api/v1/history": archiveList });
    await screen.findByText("Release a");
    await userEvent.click(screen.getByRole("radio", { name: "Archive" }));
    await screen.findByText("Old release");
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Select Old release" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Remove from archive" }),
    );
    const dlg = await screen.findByRole("dialog", {
      name: "Remove this job from the archive?",
    });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Remove from history" }),
    );
    await screen.findByText("Removed 1 job from the archive");
    expect(body(calls, "DELETE", "/api/v1/history")).toEqual({
      ids: ["o1"],
      delete_files: false,
    });
  });

  it("archives a history row by hand", async () => {
    const { calls } = setup({
      "POST /api/v1/jobs/bulk": {
        action: "archive",
        ok: 1,
        failed: 0,
        results: [{ id: "a", ok: true }],
      },
    });
    await screen.findByText("Release a");
    await userEvent.click(
      screen.getByRole("button", { name: "More actions for Release a" }),
    );
    await userEvent.click(
      await screen.findByRole("menuitem", { name: "Move to archive" }),
    );
    await screen.findByText("1 job moved to the archive");
    expect(body(calls, "POST", "/api/v1/jobs/bulk")).toEqual({
      ids: ["a"],
      action: "archive",
    });
  });

  it("sets the archive age through the retention PUT", async () => {
    const { calls } = setup({
      "GET /api/v1/history/retention": {
        history_retention_days: 90,
        history_retention_count: 10000,
        history_archive_days: 0,
      },
      "PUT /api/v1/history/retention": {
        history_retention_days: 90,
        history_retention_count: 10000,
        history_archive_days: 30,
      },
    });
    const sel = await screen.findByRole("combobox", { name: "Archive after" });
    expect((sel as HTMLSelectElement).value).toBe("0");
    await userEvent.selectOptions(sel, "30");
    await screen.findByText("Retention saved.");
    expect(body(calls, "PUT", "/api/v1/history/retention")).toEqual({
      history_retention_days: 90,
      history_retention_count: 10000,
      history_archive_days: 30,
    });
  });
});

// GONZBD-189: the switch that makes SABnzbd deletes permanent.
describe("History keep deleted jobs in the archive", () => {
  const limits = (keep?: boolean) => ({
    history_retention_days: 90,
    history_retention_count: 10000,
    history_archive_days: 0,
    ...(keep === undefined ? {} : { history_keep_deleted: keep }),
  });

  it("is on when the server does not say, and saves the change through the retention PUT", async () => {
    const { calls } = setup({
      "GET /api/v1/history/retention": limits(),
      "PUT /api/v1/history/retention": limits(false),
    });
    const sw = await screen.findByRole("switch", {
      name: "Keep deleted jobs in the archive",
    });
    expect((sw as HTMLInputElement).checked).toBe(true);
    await userEvent.click(sw);
    await screen.findByText("Retention saved.");
    expect(
      body(calls, "PUT", "/api/v1/history/retention").history_keep_deleted,
    ).toBe(false);
  });

  // Fails if the archive view stays silent while deletes are permanent, or says so when they are kept.
  it("tells in the archive view that archiving is off", async () => {
    setup({ "GET /api/v1/history/retention": limits(false) });
    await screen.findByText("Release a");
    await userEvent.click(screen.getByRole("radio", { name: "Archive" }));
    await screen.findByText("Archiving of deleted jobs is off");
    expect(screen.getByText(/No archive age is set either/)).toBeTruthy();
  });

  it("does not say so while deletes are kept", async () => {
    setup({ "GET /api/v1/history/retention": limits(true) });
    await screen.findByText("Release a");
    await userEvent.click(screen.getByRole("radio", { name: "Archive" }));
    await screen.findByText(/archived job|The archive is empty/);
    expect(screen.queryByText("Archiving of deleted jobs is off")).toBeNull();
  });
});
