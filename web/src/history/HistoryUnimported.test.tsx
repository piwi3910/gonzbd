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
import type { HistoryJob, HistorySummary } from "../api/types.ts";
import { mockApi, type Call } from "../test/helpers.ts";
import { History } from "./History.tsx";

const iso = (minutesAgo: number) =>
  new Date(Date.now() - minutesAgo * 60000).toISOString();

const row = (id: string, over: Partial<HistoryJob> = {}): HistoryJob => ({
  id,
  name: `Release ${id}`,
  category: "tv",
  priority: 0,
  state: "completed",
  outcome: "completed",
  bytes: 8 * 1024 ** 3,
  created_at: iso(600),
  updated_at: iso(300),
  download_seconds: 540,
  postprocess_seconds: 122,
  output_path: `/downloads/complete/tv/Release.${id}`,
  failure: null,
  reported_to: "",
  cost: null,
  downloaded_bytes: 0,
  ...over,
});

const stuck = row("n1", { not_imported: true, bytes: 8 * 1024 ** 3 });
const fine = row("ok1", { bytes: 1024 ** 3 });

const summary: HistorySummary = {
  completed: 2,
  failed: 0,
  cancelled: 0,
  total: 2,
  repaired: 0,
  success_rate: 100,
  median_done_seconds: 840,
  median_download_seconds: 540,
  median_postprocess_seconds: 300,
  bytes_delivered: 9 * 1024 ** 3,
  bytes_per_day: 1024 ** 3,
  previous: null,
  daily: [],
};

/** Answers the history query like the server: not_imported=true keeps only the marked jobs. */
function list({ url }: { url: URL }) {
  const only = url.searchParams.get("not_imported") === "true";
  const jobs = only ? [stuck] : [stuck, fine];
  return { total: jobs.length, limit: 10, offset: 0, jobs };
}

function setup() {
  const api = mockApi({
    "GET /api/v1/history": list,
    "GET /api/v1/history/summary": summary,
    "GET /api/v1/categories": { categories: [{ name: "tv" }] },
    "GET /api/v1/history/retention": {
      history_retention_days: 90,
      history_retention_count: 10000,
    },
    "GET /api/v1/jobs/n1": { job: stuck, transitions: [] },
    "GET /api/v1/jobs/n1/logs": { job_id: "n1", output_path: "", stages: [] },
    "DELETE /api/v1/history": { deleted: 1, files_removed: 1, failed: [] },
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<History />);
  return api;
}

const listCalls = (calls: Call[]) =>
  calls
    .filter((c) => c.method === "GET" && c.path === "/api/v1/history")
    .map((c) => new URLSearchParams(c.search));
const tr = (name: string) =>
  screen.getByRole("button", { name }).closest("tr") as HTMLElement;

beforeEach(() => {
  setCsrfToken("tok");
  window.location.hash = "";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("History: not imported", () => {
  // The badge carries the size of the output; a job that was picked up has none.
  it("badges a job whose output nobody imported, with its size", async () => {
    setup();
    await screen.findByText("Release n1");
    expect(
      within(tr("Release n1")).getByText(/Not imported · 8.0 GiB/),
    ).toBeTruthy();
    expect(within(tr("Release ok1")).queryByText(/Not imported/)).toBeNull();
  });

  // The filter must reach the list as not_imported=true and narrow the rows to the marked jobs.
  it("filters to the jobs not imported", async () => {
    const { calls } = setup();
    await screen.findByText("Release ok1");
    await userEvent.selectOptions(
      screen.getByLabelText("Import status"),
      "not_imported",
    );
    await waitFor(() =>
      expect(
        listCalls(calls).some((p) => p.get("not_imported") === "true"),
      ).toBe(true),
    );
    await waitFor(() => expect(screen.queryByText("Release ok1")).toBeNull());
    expect(screen.getByText("Release n1")).toBeTruthy();
  });

  // The Storage settings link opens History with the filter on.
  it("starts with the filter on when the link asks for it", async () => {
    window.location.hash = "#/history?not_imported=1";
    const { calls } = setup();
    await screen.findByText("Release n1");
    expect(listCalls(calls)[0]?.get("not_imported")).toBe("true");
    expect(screen.queryByText("Release ok1")).toBeNull();
  });

  // The warning in the drawer names the folder and offers the existing delete action, which
  // asks before it removes anything: nothing is removed by the page itself.
  it("explains the warning and leaves the delete to the existing action", async () => {
    const { calls } = setup();
    await screen.findByText("Release n1");
    await userEvent.click(screen.getByRole("button", { name: "Release n1" }));
    const alert = await screen.findByText("Not imported", {
      selector: "b, strong, div, span",
    });
    expect(alert).toBeTruthy();
    expect(
      screen.getByText(/no app picked it up/, { exact: false }),
    ).toBeTruthy();
    expect(calls.some((c) => c.method === "DELETE")).toBe(false);
    await userEvent.click(screen.getByRole("button", { name: /Delete files/ }));
    expect(calls.some((c) => c.method === "DELETE")).toBe(false); // it asks first
    expect(
      await screen.findByLabelText(/Also delete the files on disk/),
    ).toBeTruthy();
  });
});
