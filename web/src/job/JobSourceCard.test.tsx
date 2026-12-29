import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { JobSettings } from "../api/types.ts";
import { JobSourceCard } from "./JobSourceCard.tsx";

const settings = (torbox: JobSettings["torbox"]) =>
  ({ torbox }) as unknown as JobSettings;

describe("JobSourceCard for an NZB job that went to TorBox (GONZBD-296)", () => {
  it("shows the route, what the own servers lacked and where TorBox is", () => {
    // Fails if the second attempt is not shown on the one job, or the first attempt's reason is lost.
    render(
      <JobSourceCard
        kind="nzb"
        settings={settings({
          route: "fallback",
          account: "TB",
          own_failure: "2 of 40 articles missing on all servers",
          own_reason: "download.articles_missing",
          status: "downloading",
          percent: 40,
          remote_deleted: false,
          files: [],
          files_done: 0,
        })}
      />,
    );
    expect(screen.getByText("TorBox Usenet")).toBeTruthy();
    expect(screen.getByText("Own servers first, then TorBox")).toBeTruthy();
    expect(
      screen.getByText("2 of 40 articles missing on all servers"),
    ).toBeTruthy();
    expect(screen.getByText("TB")).toBeTruthy();
  });

  it("shows nothing for an NZB job that stayed on its own servers", () => {
    // Fails if every Usenet job gets a source card.
    const { container } = render(
      <JobSourceCard kind="nzb" settings={settings(undefined)} />,
    );
    expect(container.textContent).toBe("");
  });
});
