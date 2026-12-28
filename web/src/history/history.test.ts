import { describe, expect, it } from "vitest";
import type { HistoryFailure, Protocol } from "../api/types.ts";
import { failureTitle, rerunRefusal, retryHint, stageLabel } from "./model.ts";

// GONZBD-278: a failure names its protocol's own cause and action.
describe("failure texts per kind", () => {
  it("keeps the Usenet words for a Usenet job", () => {
    expect(failureTitle("fetch_failed")).toBe("The NZB could not be fetched");
    expect(failureTitle("fetch_failed", "nzb")).toBe(
      "The NZB could not be fetched",
    );
    expect(failureTitle("articles_missing", "nzb")).toBe(
      "Articles missing on every server",
    );
    expect(stageLabel("fetch")).toBe("Fetch NZB");
    expect(rerunRefusal("nzb", "Nothing to process.")).toBe(
      "Nothing to process. Retry the download instead, or add the NZB again.",
    );
    expect(retryHint("nzb")).toBe("");
  });

  it("names a torrent's own cause and action, with no NZB in them", () => {
    expect(failureTitle("fetch_failed", "torrent")).toBe(
      "The torrent could not be fetched",
    );
    expect(failureTitle("verify_failed", "torrent")).toBe(
      "The pieces failed their check",
    );
    expect(failureTitle("failed", "torrent")).toBe(
      "The torrent download failed",
    );
    expect(stageLabel("fetch", "torrent")).toBe("Fetch torrent");
    expect(stageLabel("verify", "torrent")).toBe("Check pieces");
    expect(rerunRefusal("torrent", "Nothing to process.")).toBe(
      "Nothing to process. Retry the download instead, or add the torrent again.",
    );
    expect(retryHint("torrent")).toMatch(/swarm/);
  });

  it("names a web file's checksum and its link", () => {
    expect(failureTitle("verify_failed", "http")).toBe(
      "The checksum does not match",
    );
    expect(failureTitle("failed", "http")).toBe("The web download failed");
    expect(failureTitle("fetch_failed", "http")).toBe(
      "The source could not be reached",
    );
    expect(stageLabel("verify", "http")).toBe("Checksum");
    expect(rerunRefusal("http", "x")).toMatch(/add the link again/);
    expect(retryHint("http")).toMatch(/resuming/);
  });

  it("names a remote file's transfer and a debrid job's service", () => {
    expect(failureTitle("failed", "remote")).toBe("The remote transfer failed");
    expect(rerunRefusal("remote", "x")).toMatch(/add the file again/);
    expect(failureTitle("failed", "debrid")).toBe("The debrid download failed");
    expect(rerunRefusal("debrid", "x")).toMatch(/add the link again/);
    expect(retryHint("debrid")).toMatch(/service/);
  });

  it("falls back to the generic title for a code a kind has no words of its own for", () => {
    expect(failureTitle("no_space", "torrent")).toBe("Out of disk space");
    expect(failureTitle("interrupted", "http")).toBe("Interrupted");
  });

  it("has no Usenet word in any text of the other kinds", () => {
    const codes: HistoryFailure["code"][] = [
      "fetch_failed",
      "verify_failed",
      "extract_failed",
      "publish_failed",
      "no_space",
      "interrupted",
      "failed",
    ];
    const stages: HistoryFailure["stage"][] = [
      "fetch",
      "download",
      "verify",
      "extract",
      "publish",
    ];
    for (const kind of ["torrent", "http", "remote", "debrid"] as Protocol[]) {
      const texts = [
        ...codes.map((c) => failureTitle(c, kind)),
        ...stages.map((s) => stageLabel(s, kind)),
        rerunRefusal(kind, ""),
        retryHint(kind),
      ];
      for (const text of texts)
        expect(text, `${kind}: ${text}`).not.toMatch(/nzb|par2|article/i);
    }
  });
});
