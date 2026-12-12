import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import type { Job } from "../api/types.ts";
import { Shell } from "../shell/Shell.tsx";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";

const job = (id: string, over: Partial<Job> = {}): Job => ({
  id,
  name: `Show ${id}`,
  category: "tv",
  priority: 0,
  state: "queued",
  bytes: 1000,
  created_at: "2026-01-01T00:00:00Z",
  updated_at: "2026-01-01T00:00:00Z",
  ...over,
});

const queue = {
  total: 3,
  limit: 50,
  offset: 0,
  jobs: [
    job("a", { state: "downloading" }),
    job("b"),
    job("c", { state: "paused" }),
  ],
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/queue": queue,
    "GET /api/v1/history": { total: 0, limit: 10, offset: 0, jobs: [] },
    "GET /api/v1/status": {
      downloads_paused: false,
      postprocessing_paused: false,
      bandwidth_limit: 0,
    },
    "POST /api/v1/jobs/b/pause": job("b", { state: "paused" }),
    "POST /api/v1/jobs/c/resume": job("c"),
    "POST /api/v1/jobs/b/cancel": job("b", { state: "cancelled" }),
    "PATCH /api/v1/jobs/b": job("b"),
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

const queueGets = (calls: { method: string; path: string }[]) =>
  calls.filter((c) => c.method === "GET" && c.path === "/api/v1/queue").length;

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/queue"; // the default route is the dashboard
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Queue actions", () => {
  // Pausing via the wrong verb or path, or not reloading afterwards, would break this.
  it("pause POSTs to /pause and refetches the queue", async () => {
    const { calls } = setup();
    await screen.findByText("Show b");
    const before = queueGets(calls);
    await userEvent.click(screen.getByRole("button", { name: "Pause Show b" }));
    await waitFor(() => expect(queueGets(calls)).toBeGreaterThan(before));
    const post = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs/b/pause",
    )!;
    expect(post.headers["X-CSRF-Token"]).toBe("tok");
  });

  // A paused job offering Pause instead of Resume would strand it.
  it("resume POSTs to /resume for a paused job", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Resume Show c" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.path === "/api/v1/jobs/c/resume")).toBe(true),
    );
  });

  // Cancelling without the in-page confirmation (or ignoring the delete option) would break this.
  it("cancel asks in a dialog and sends delete_data from the checkbox", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Cancel Show b" }),
    );
    const dialog = screen.getByRole("dialog", {
      name: "Cancel this download?",
    });
    expect(calls.some((c) => c.path.endsWith("/cancel"))).toBe(false);
    await userEvent.click(
      within(dialog).getByLabelText("Also delete the data downloaded so far"),
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Cancel download" }),
    );
    await waitFor(() =>
      expect(
        calls.some(
          (c) =>
            c.path === "/api/v1/jobs/b/cancel" &&
            c.search === "?delete_data=true",
        ),
      ).toBe(true),
    );
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  // Dismissing must not cancel anything.
  it("closing the dialog with Escape sends nothing", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Cancel Show b" }),
    );
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(calls.some((c) => c.path.endsWith("/cancel"))).toBe(false);
  });

  // Move buttons must PATCH the zero-based position: bottom is total-1, up is index-1.
  it("move buttons PATCH the target position", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Move Show b to bottom" }),
    );
    await waitFor(() =>
      expect(calls.filter((c) => c.method === "PATCH")).toHaveLength(1),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Move Show b up" }),
    );
    await waitFor(() =>
      expect(calls.filter((c) => c.method === "PATCH")).toHaveLength(2),
    );
    const bodies = calls
      .filter((c) => c.method === "PATCH")
      .map((c) => JSON.parse(c.body as string));
    expect(bodies).toEqual([{ position: 2 }, { position: 0 }]);
  });

  // The priority select must send the chosen number, not the label.
  it("priority select PATCHes the priority", async () => {
    const { calls } = setup();
    await userEvent.selectOptions(
      await screen.findByLabelText("Priority for Show b"),
      "High",
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PATCH")).toBe(true),
    );
    expect(
      JSON.parse(calls.find((c) => c.method === "PATCH")!.body as string),
    ).toEqual({ priority: 1 });
  });

  // Uploading under any field name but "nzb" would be rejected by the API.
  it("uploads NZB files as multipart field nzb", async () => {
    const { calls } = setup({
      "POST /api/v1/jobs": { ids: ["x", "y"], jobs: [] },
    });
    await screen.findByText("Show b");
    const input = screen.getByLabelText("NZB files") as HTMLInputElement;
    const files = [
      new File(["<nzb/>"], "one.nzb"),
      new File(["<nzb/>"], "two.nzb"),
    ];
    await userEvent.upload(input, files);
    await waitFor(() =>
      expect(
        calls.some((c) => c.method === "POST" && c.path === "/api/v1/jobs"),
      ).toBe(true),
    );
    const body = calls.find((c) => c.path === "/api/v1/jobs")!.body as FormData;
    expect(body.getAll("nzb")).toHaveLength(2);
    expect(await screen.findByText("Added 2 NZBs to the queue.")).toBeTruthy();
  });
});

describe("Queue live updates", () => {
  // Not refetching on hello would show a stale queue after a reconnect.
  it("refetches on hello and on a sequence gap but not on the next batch", async () => {
    const { calls } = setup();
    await screen.findByText("Show b");
    const es = FakeEventSource.last;
    let n = queueGets(calls);
    act(() => es.emit("hello", { seq: 10, gap: false }));
    await waitFor(() => expect(queueGets(calls)).toBeGreaterThan(n));
    n = queueGets(calls);
    act(() => es.emit("batch", { seq: 11, items: [] }));
    await new Promise((r) => setTimeout(r, 50));
    expect(queueGets(calls)).toBe(n);
    act(() => es.emit("batch", { seq: 13, items: [] }));
    await waitFor(() => expect(queueGets(calls)).toBeGreaterThan(n));
  });

  // Progress batches must reach the row and the header speed, without a refetch.
  it("shows progress, speed and ETA from a batch", async () => {
    setup();
    await screen.findByText("Show b");
    const es = FakeEventSource.last;
    act(() => {
      es.emit("hello", { seq: 1, gap: false });
      es.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "job",
            key: "a",
            data: {
              JobID: "a",
              BytesDone: 512,
              BytesTotal: 1024,
              Speed: 2048,
              ETA: 90_000_000_000,
              ArticlesOK: 5,
              ArticlesMissing: 2,
            },
          },
        ],
      });
    });
    expect(await screen.findByText(/512 B of 1.0 KiB \(50%\)/)).toBeTruthy();
    expect(screen.getByText(/ETA 1m 30s/)).toBeTruthy();
    expect(screen.getByText(/5 articles ok, 2 missing/)).toBeTruthy();
    expect(
      screen
        .getByRole("progressbar", { name: "Progress of Show a" })
        .getAttribute("aria-valuenow"),
    ).toBe("50");
    expect(screen.getByText("2.0 KiB/s")).toBeTruthy();
  });

  // A dropped stream must say so, then reconnect on its own.
  it("shows a reconnecting indicator and reopens the stream", async () => {
    setup();
    await screen.findByText("Show b");
    expect(FakeEventSource.instances).toHaveLength(1);
    act(() => FakeEventSource.last.fail());
    // The topbar indicator and the offline banner both announce it.
    const hits = await screen.findAllByText(/Reconnecting/);
    expect(hits.some((h) => h.getAttribute("role") === "status")).toBe(true);
    expect(hits.length).toBeGreaterThanOrEqual(2);
    expect(FakeEventSource.instances[0]!.closed).toBe(true);
    await waitFor(() => expect(FakeEventSource.instances).toHaveLength(2), {
      timeout: 2500,
    });
  });
});

describe("Failed jobs", () => {
  // The plain-language explanation must be visible; the transitions only on demand.
  it("shows the explanation and loads technical details when opened", async () => {
    const failed = job("f", {
      state: "failed",
      explanation: "Too many articles are missing to repair this download.",
    });
    const { calls } = setup({
      "GET /api/v1/history": { total: 1, limit: 10, offset: 0, jobs: [failed] },
      "GET /api/v1/jobs/f": {
        job: failed,
        transitions: [
          {
            from: "downloading",
            to: "failed",
            explanation: "par2 repair impossible",
            at: "2026-01-01T01:00:00Z",
          },
        ],
      },
    });
    const section = (
      await screen.findByRole("heading", { name: "Recently failed" })
    ).closest("section")!;
    expect(
      within(section).getByText(
        "Too many articles are missing to repair this download.",
      ),
    ).toBeTruthy();
    expect(calls.some((c) => c.path === "/api/v1/jobs/f")).toBe(false);
    await userEvent.click(within(section).getByText("Technical details"));
    expect(
      await within(section).findByText(/par2 repair impossible/),
    ).toBeTruthy();
  });
});
