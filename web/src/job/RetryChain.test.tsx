import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { RetryLink } from "../api/types.ts";
import { eventText, type ActivityEvent } from "../activity/model.ts";
import { RetryChain, retryRows } from "./RetryChain.tsx";

const link = (over: Partial<RetryLink> = {}): RetryLink => ({
  job_id: "nzo_1",
  name: "Show.S01E01.nzb",
  source_kind: "nzb",
  deleted: false,
  code: "cross_protocol",
  params: { from_kind: "nzb", to_kind: "torrent", release: "Show.S01E01" },
  ...over,
});

afterEach(cleanup);

describe("RetryChain (GONZBD-320)", () => {
  it("links a retried job to the job it replaces, worded from the code and params", () => {
    // Fails if the origin is not a link to its job, or the words come from anything but the code and params.
    render(<RetryChain retryOf={link()} retriedAs={[]} />);
    const a = screen.getByRole("link", { name: "Show.S01E01.nzb" });
    expect(a.getAttribute("href")).toBe("#/job/nzo_1");
    expect(screen.getByText("Retry of")).toBeTruthy();
    expect(screen.getByText("Usenet to BitTorrent")).toBeTruthy();
  });

  it("links a failed job to the jobs added in its place", () => {
    // Fails if the way back is missing or the jobs are mixed with the origin.
    render(
      <RetryChain
        retriedAs={[
          link({
            job_id: "nzo_2",
            name: "Show.S01E01.torrent",
            source_kind: "torrent",
          }),
        ]}
      />,
    );
    expect(screen.getByText("Retried as")).toBeTruthy();
    expect(screen.queryByText("Retry of")).toBeNull();
    expect(
      screen
        .getByRole("link", { name: "Show.S01E01.torrent" })
        .getAttribute("href"),
    ).toBe("#/job/nzo_2");
  });

  it("names a deleted job without a link", () => {
    // Fails if a deleted job is still a link to nowhere, or loses its name.
    render(<RetryChain retryOf={link({ deleted: true })} />);
    expect(screen.queryByRole("link")).toBeNull();
    expect(screen.getByText("Show.S01E01.nzb")).toBeTruthy();
    expect(screen.getByText(/deleted/)).toBeTruthy();
  });

  it("shows nothing for a job outside a chain, and words a code it does not know generically", () => {
    // Fails if an empty card is drawn, or an unknown code shows as raw text.
    const { container } = render(<RetryChain retryOf={null} retriedAs={[]} />);
    expect(container.innerHTML).toBe("");
    expect(retryRows(null, undefined)).toEqual([]);
    render(<RetryChain retryOf={link({ code: "future_kind" })} />);
    expect(screen.getByText("Retry")).toBeTruthy();
  });
});

describe("eventText for the activity log (GONZBD-320)", () => {
  const base: ActivityEvent = {
    id: 1,
    at: "2026-12-30T10:00:00Z",
    type: "job.retry_added",
    source: "job",
    level: "info",
    title: "English title",
    detail: "English detail",
    target_type: "job",
    target_id: "nzo_1",
    read: false,
  };

  it("words a retry that added a release and names the new job", () => {
    // Fails if the text is the server's English instead of the catalogue's, or the new job is lost.
    const t = eventText({
      ...base,
      params: {
        name: "Show",
        to_kind: "torrent",
        release: "Show.1080p",
        new_job_id: "nzo_2",
      },
    });
    expect(t.title).toBe(
      "Show failed; another release was added as BitTorrent",
    );
    expect(t.detail).toBe("Show.1080p");
    expect(t.newJobId).toBe("nzo_2");
  });

  it("words why none was added from the code, and keeps the English for a code it does not know", () => {
    // Fails if the reason is not looked up by code, or an unknown code shows nothing.
    const none = { ...base, type: "job.retry_none" };
    expect(
      eventText({ ...none, params: { name: "Show", code: "no_match" } }).detail,
    ).toBe("None of the results was the same release");
    expect(
      eventText({ ...none, params: { name: "Show", code: "new_code" } }).detail,
    ).toBe("English detail");
  });

  it("leaves every other entry as it is", () => {
    // Fails if an entry without retry params is reworded.
    expect(eventText({ ...base, type: "job.failed" })).toEqual({
      title: "English title",
      detail: "English detail",
    });
  });
});
