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
import type { Job } from "../api/types.ts";
import { LiveContext, type LiveView } from "../events/useEventStream.ts";
import { initialStream } from "../events/stream.ts";
import { mockApi } from "../test/helpers.ts";
import { History } from "./History.tsx";

const job = (id: string, over: Partial<Job> = {}): Job => ({
  id,
  name: `Release ${id}`,
  category: "tv",
  priority: 0,
  state: "completed",
  bytes: 1_048_576,
  created_at: "2026-03-01T10:00:00Z",
  updated_at: "2026-03-01T10:30:00Z",
  ...over,
});

const TOTAL = 5000;
const categories = [
  { name: "tv", dir: "", priority: 0, post_process: 3 },
  { name: "movies", dir: "", priority: 0, post_process: 3 },
];

/** Answers history queries from a 5,000-row set so paging and filters are exercised end to end. */
function page({ url }: { url: URL }) {
  const limit = Number(url.searchParams.get("limit"));
  const offset = Number(url.searchParams.get("offset"));
  const total = url.searchParams.has("q") ? 3 : TOTAL;
  const n = Math.max(0, Math.min(limit, total - offset));
  return {
    total,
    limit,
    offset,
    jobs: Array.from({ length: n }, (_, i) => job(String(offset + i + 1))),
  };
}

const failed = job("f1", {
  state: "failed",
  explanation:
    "Too many articles are missing, so the files cannot be repaired.",
});
const detail = {
  job: failed,
  transitions: [
    { from: "", to: "submitted", at: "2026-03-01T10:00:00Z" },
    {
      from: "repairing",
      to: "failed",
      explanation: "par2: not enough recovery blocks",
      at: "2026-03-01T10:30:00Z",
    },
  ],
};
const logs = {
  job_id: "f1",
  output_path: "",
  stages: [
    {
      stage: "repair",
      attempt: 1,
      started_at: "2026-03-01T10:20:00Z",
      finished_at: "2026-03-01T10:30:00Z",
      ok: false,
      exit_code: 2,
      error: "exit 2",
      log: "Repair is not possible.\nNeed 12 more blocks.",
    },
  ],
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/history": page,
    "GET /api/v1/categories": { categories },
    "GET /api/v1/history/retention": {
      history_retention_days: 0,
      history_retention_count: 0,
    },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<History />);
  return api;
}

const historyCalls = (
  calls: { method: string; path: string; search: string }[],
) =>
  calls
    .filter((c) => c.path === "/api/v1/history")
    .map((c) => new URLSearchParams(c.search));

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("History list", () => {
  // Page arithmetic: a wrong offset would repeat or skip rows of a 5,000-entry history.
  it("pages with limit and offset and shows the range", async () => {
    const { calls } = setup();
    await screen.findByText("Release 1");
    expect(screen.getByText(/1.50 of 5,000/)).toBeTruthy();
    const prev = screen.getByRole("button", {
      name: "Previous",
    }) as HTMLButtonElement;
    expect(prev.disabled).toBe(true);

    await userEvent.click(screen.getByRole("button", { name: "Next" }));
    await screen.findByText("Release 51");
    expect(screen.getByText(/51.100 of 5,000/)).toBeTruthy();
    expect(historyCalls(calls).at(-1)!.get("offset")).toBe("50");

    await userEvent.click(screen.getByRole("button", { name: "Previous" }));
    await screen.findByText("Release 1");
    expect(historyCalls(calls).at(-1)!.get("offset")).toBe("0");
  });

  // A filter that did not reset to the first page would show an empty page 80 of a 3-row result.
  it("sends search, state, category and dates and returns to the first page", async () => {
    const { calls } = setup();
    await screen.findByText("Release 1");
    await userEvent.click(screen.getByRole("button", { name: "Next" }));
    await screen.findByText("Release 51");

    await userEvent.type(screen.getByLabelText("Search by name"), "show");
    await waitFor(() =>
      expect(historyCalls(calls).at(-1)!.get("q")).toBe("show"),
    );
    expect(historyCalls(calls).at(-1)!.get("offset")).toBe("0");

    await userEvent.selectOptions(screen.getByLabelText("Outcome"), "failed");
    await screen.findByRole("option", { name: "movies" });
    await userEvent.selectOptions(screen.getByLabelText("Category"), "movies");
    await userEvent.type(screen.getByLabelText("Finished from"), "2026-02-01");
    await userEvent.type(screen.getByLabelText("Finished until"), "2026-02-28");
    await waitFor(() =>
      expect(historyCalls(calls).at(-1)!.get("to")).toBe("2026-02-28"),
    );
    const q = historyCalls(calls).at(-1)!;
    expect([
      q.get("q"),
      q.get("state"),
      q.get("category"),
      q.get("from"),
      q.get("to"),
      q.get("offset"),
    ]).toEqual(["show", "failed", "movies", "2026-02-01", "2026-02-28", "0"]);
    // The tiny result needs no pager.
    expect(
      screen.queryByRole("navigation", { name: "History pages" }),
    ).toBeNull();

    await userEvent.click(
      screen.getByRole("button", { name: "Clear filters" }),
    );
    await waitFor(() =>
      expect(historyCalls(calls).at(-1)!.has("q")).toBe(false),
    );
    expect(
      (screen.getByLabelText("Search by name") as HTMLInputElement).value,
    ).toBe("");
  });

  // Typing must not fire one query per keystroke.
  it("waits for a pause in typing before searching", async () => {
    const { calls } = setup();
    await screen.findByText("Release 1");
    const before = historyCalls(calls).length;
    await userEvent.type(screen.getByLabelText("Search by name"), "abcd");
    await waitFor(() =>
      expect(historyCalls(calls).at(-1)!.get("q")).toBe("abcd"),
    );
    expect(historyCalls(calls).length - before).toBeLessThanOrEqual(2);
  });

  it("says so when nothing matches", async () => {
    setup({
      "GET /api/v1/history": { total: 0, limit: 50, offset: 0, jobs: [] },
    });
    expect(await screen.findByText("Nothing has finished yet.")).toBeTruthy();
  });
});

describe("History detail drawer", () => {
  function openFailed(extra: Record<string, unknown> = {}) {
    const api = setup({
      "GET /api/v1/history": { total: 1, limit: 50, offset: 0, jobs: [failed] },
      "GET /api/v1/jobs/f1": detail,
      "GET /api/v1/jobs/f1/logs": logs,
      ...extra,
    });
    return api;
  }

  // The drawer is where outcome, timings, output path and stage logs must all appear.
  it("shows outcome, timings, output path and stage logs", async () => {
    openFailed();
    await userEvent.click(
      await screen.findByRole("button", { name: "Details for Release f1" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Release f1" });
    expect(within(dlg).getByText(/Too many articles are missing/)).toBeTruthy();
    expect(
      within(dlg).getByText("Total time").nextElementSibling!.textContent,
    ).toBe("30m 00s");
    expect(
      await within(dlg).findByText(/par2: not enough recovery blocks/),
    ).toBeTruthy();
    expect(
      await within(dlg).findByText("No output was published for this job."),
    ).toBeTruthy();
    const summary = within(dlg).getByText(/repair, attempt 1: failed/);
    await userEvent.click(summary);
    expect(
      within(dlg).getByLabelText("Log of repair, attempt 1").textContent,
    ).toContain("Need 12 more blocks.");
  });

  it("shows the published output path of a completed job", async () => {
    setup({
      "GET /api/v1/history": {
        total: 1,
        limit: 50,
        offset: 0,
        jobs: [job("c1")],
      },
      "GET /api/v1/jobs/c1": { job: job("c1"), transitions: [] },
      "GET /api/v1/jobs/c1/logs": {
        job_id: "c1",
        output_path: "/data/complete/tv/Release c1",
        stages: [],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Details for Release c1" }),
    );
    expect(
      await screen.findByText("/data/complete/tv/Release c1"),
    ).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Run post-processing again" }),
    ).toBeNull();
  });

  // Retry must POST to /postprocess and report success; a missing call or silent failure would strand the job.
  it("retries post-processing from retained files", async () => {
    const { calls } = openFailed({
      "POST /api/v1/jobs/f1/postprocess": new Response(
        JSON.stringify({ ...failed, state: "verifying" }),
        { status: 202 },
      ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Details for Release f1" }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Run post-processing again" }),
    );
    expect(
      await screen.findByText(/Post-processing started again/),
    ).toBeTruthy();
    expect(
      calls.some(
        (c) => c.method === "POST" && c.path === "/api/v1/jobs/f1/postprocess",
      ),
    ).toBe(true);
  });

  // With nothing retained the user must see why, and what they can do instead.
  it("explains a 409 when the files are gone", async () => {
    openFailed({
      "POST /api/v1/jobs/f1/postprocess": new Response(
        JSON.stringify({
          error: "nothing to post-process",
          detail: "the job's downloaded files are gone; submit it again",
        }),
        { status: 409 },
      ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Details for Release f1" }),
    );
    await userEvent.click(
      await screen.findByRole("button", { name: "Run post-processing again" }),
    );
    const alert = await screen.findByText(/Cannot run post-processing again/);
    expect(alert.textContent).toContain("the job's downloaded files are gone");
    const add = screen.getByRole("link", {
      name: "Add the NZB again",
    }) as HTMLAnchorElement;
    expect(add.getAttribute("href")).toBe("#/add");
  });

  it("closes with Escape", async () => {
    openFailed();
    await userEvent.click(
      await screen.findByRole("button", { name: "Details for Release f1" }),
    );
    await screen.findByRole("dialog");
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});

describe("History retention", () => {
  // Saving must PUT both limits, 0 meaning keep everything.
  it("saves the limits", async () => {
    const { calls } = setup({
      "PUT /api/v1/history/retention": {
        history_retention_days: 30,
        history_retention_count: 0,
      },
    });
    await userEvent.click(await screen.findByText("History retention"));
    const days = screen.getByLabelText("Keep entries for (days)");
    await userEvent.clear(days);
    await userEvent.type(days, "30");
    await userEvent.click(
      screen.getByRole("button", { name: "Save retention" }),
    );
    await screen.findByText("Retention saved.");
    const put = calls.find((c) => c.method === "PUT")!;
    expect(JSON.parse(put.body as string)).toEqual({
      history_retention_days: 30,
      history_retention_count: 0,
    });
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

  function liveApi() {
    const api = mockApi({
      "GET /api/v1/history": page,
      "GET /api/v1/categories": { categories },
      "GET /api/v1/history/retention": {
        history_retention_days: 0,
        history_retention_count: 0,
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    return api;
  }

  // The event stream replaces jobUpdates on every batch, so a finished job is
  // only visible for one batch. Dropping the reload when the next batch
  // arrives (a 250 ms progress event) would leave History stale.
  it("reloads after a job finished on the stream even when the next batch no longer carries it", async () => {
    const { calls } = liveApi();
    const ui = (v: LiveView) => (
      <LiveContext.Provider value={v}>
        <History />
      </LiveContext.Provider>
    );
    const { rerender } = render(ui(view({})));
    await screen.findByText("Release 1");
    const before = historyCalls(calls).length;

    rerender(ui(view({ batchTick: 1 }, [job("9", { state: "cancelled" })])));
    rerender(ui(view({ batchTick: 2 })));
    await waitFor(() => expect(historyCalls(calls).length).toBe(before + 1), {
      timeout: 2000,
    });
  });

  // After a stream interruption the client cannot know what finished.
  it("reloads when the stream reconnects", async () => {
    const api = liveApi();
    const ui = (v: LiveView) => (
      <LiveContext.Provider value={v}>
        <History />
      </LiveContext.Provider>
    );
    const { rerender } = render(ui(view({})));
    await screen.findByText("Release 1");
    const before = historyCalls(api.calls).length;
    rerender(ui(view({ refetchTick: 1, batchTick: 1 })));
    await waitFor(
      () => expect(historyCalls(api.calls).length).toBe(before + 1),
      { timeout: 2000 },
    );
  });
});
