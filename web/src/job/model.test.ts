import { describe, expect, it } from "vitest";
import { stageIndex, stageKeys, stages } from "./model.ts";

// GONZBD-276: each kind has the steps of its own download.
describe("the stage stepper per kind", () => {
  it("has fetch, verify, repair and extract for Usenet", () => {
    expect(stageKeys("nzb")).toEqual([
      "queued",
      "fetched",
      "downloading",
      "verify",
      "repair",
      "extract",
      "finalize",
    ]);
    expect(stages("nzb")).toEqual([
      "Queued",
      "Fetched",
      "Downloading",
      "Verify",
      "Repair",
      "Extract",
      "Finalize",
    ]);
    // The default is Usenet: an older server has no other kind.
    expect(stages()).toEqual(stages("nzb"));
  });

  it("has download, check, extract and seed for a torrent, and no Usenet step", () => {
    expect(stageKeys("torrent")).toEqual([
      "queued",
      "downloading",
      "check",
      "extract",
      "seed",
    ]);
    expect(stages("torrent")).toEqual([
      "Queued",
      "Downloading",
      "Check",
      "Extract",
      "Seed",
    ]);
    for (const usenet of ["fetched", "repair"])
      expect(stageKeys("torrent")).not.toContain(usenet);
  });

  it("places a Usenet job on its step", () => {
    expect(stageIndex("submitted")).toBe(0);
    expect(stageIndex("fetching_nzb")).toBe(1);
    expect(stageIndex("downloading")).toBe(2);
    expect(stageIndex("verifying")).toBe(3);
    expect(stageIndex("repairing")).toBe(4);
    expect(stageIndex("extracting")).toBe(5);
    expect(stageIndex("finalizing")).toBe(6);
    expect(stageIndex("completed")).toBe(7);
  });

  it("places a torrent on its step", () => {
    expect(stageIndex("submitted", [], "torrent")).toBe(0);
    expect(stageIndex("downloading", [], "torrent")).toBe(1);
    expect(stageIndex("paused", [], "torrent")).toBe(1);
    expect(stageIndex("verifying", [], "torrent")).toBe(2);
    expect(stageIndex("extracting", [], "torrent")).toBe(3);
    // A finished torrent that still uploads is at Seed; one that does not is past it.
    expect(stageIndex("completed", [], "torrent", { seeding: true })).toBe(4);
    expect(stageIndex("completed", [], "torrent")).toBe(5);
    expect(
      stageIndex(
        "failed",
        [{ from: "extracting", to: "failed", at: "" }],
        "torrent",
      ),
    ).toBe(3);
  });

  it("has download, extract and finalize for a web or remote file, and the service step for debrid", () => {
    for (const kind of ["http", "remote"] as const)
      expect(stageKeys(kind)).toEqual([
        "queued",
        "downloading",
        "extract",
        "finalize",
      ]);
    expect(stageKeys("debrid")).toEqual([
      "queued",
      "service",
      "downloading",
      "extract",
      "finalize",
    ]);
    expect(stageIndex("downloading", [], "http")).toBe(1);
    expect(stageIndex("extracting", [], "remote")).toBe(2);
    expect(stageIndex("completed", [], "http")).toBe(4);
    // A debrid job is at the service until the service has the files.
    expect(stageIndex("downloading", [], "debrid", { atService: true })).toBe(
      1,
    );
    expect(stageIndex("downloading", [], "debrid")).toBe(2);
    expect(
      stageIndex(
        "failed",
        [{ from: "downloading", to: "failed", at: "" }],
        "debrid",
        { atService: true },
      ),
    ).toBe(1);
  });
});
