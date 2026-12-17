import { afterEach, describe, expect, it } from "vitest";
import {
  downloadSpeed,
  type Progress,
  type StreamState,
} from "../events/stream.ts";
import { setSpeedMode } from "../format.ts";
import { setCatalogueForTest } from "../i18n/index.ts";
import nl from "../i18n/nl/index.ts";
import { queueSummary } from "../test/fixtures.ts";
import { badgeCount, composeTitle, deriveStatus, IDLE } from "./model.ts";

afterEach(() => {
  setCatalogueForTest("en", {});
  setSpeedMode("bytes");
});

const NOW = 1_000_000;
const counts = (over: Record<string, number>) => ({
  submitted: 0,
  fetching_nzb: 0,
  queued: 0,
  downloading: 0,
  verifying: 0,
  repairing: 0,
  extracting: 0,
  finalizing: 0,
  paused: 0,
  waiting_for_space: 0,
  ...over,
});
const prog = (over: Partial<Progress>): Record<string, Progress> => ({
  a: {
    jobId: "a",
    bytesDone: 0,
    bytesTotal: 0,
    speed: 0,
    etaSeconds: 0,
    articlesTotal: 0,
    articlesOk: 0,
    articlesMissing: 0,
    articlesFailed: 0,
    waiting: false,
    paused: false,
    stage: "download",
    stageProgress: 0,
    filesTotal: 0,
    filesDone: 0,
    at: NOW,
    ...over,
  },
});

const downloading = queueSummary({
  counts: counts({ downloading: 1, queued: 2 }),
  bytes_total: 1000,
  bytes_remaining: 390,
});

describe("deriveStatus and composeTitle", () => {
  it("shows speed, jobs and progress while downloading", () => {
    const s = deriveStatus(downloading, prog({ speed: 42.1 * 1024 ** 2 }), NOW);
    expect(s).toEqual({
      kind: "downloading",
      speed: 42.1 * 1024 ** 2,
      queued: 3,
      percent: 61,
    });
    expect(composeTitle("Queue · gonzbd", s)).toBe(
      "↓ 42.1 MiB/s · 3 queued · 61% — Queue · gonzbd",
    );
  });

  it("follows the speed unit of the user", () => {
    setSpeedMode("bits");
    const s = deriveStatus(downloading, prog({ speed: 12_500_000 }), NOW);
    expect(composeTitle("Queue", s)).toBe(
      "↓ 100 Mbit/s · 3 queued · 61% — Queue",
    );
  });

  it("leaves the speed out when no job reports one, and ignores stale progress", () => {
    const stale = prog({ speed: 5_000_000, at: NOW - 10_000 });
    const s = deriveStatus({ ...downloading, speed: 0 }, stale, NOW);
    expect(composeTitle("Queue", s)).toBe("↓ 3 queued · 61% — Queue");
  });

  it("says paused with the jobs waiting", () => {
    const s = deriveStatus({ ...downloading, downloads_paused: true }, {}, NOW);
    expect(composeTitle("Queue", s)).toBe("⏸ Paused · 3 queued — Queue");
  });

  it("says what post-processing is doing when nothing downloads", () => {
    const summary = queueSummary({ counts: counts({ extracting: 1 }) });
    const s = deriveStatus(
      summary,
      prog({ stage: "extract", stageProgress: 0.4 }),
      NOW,
    );
    expect(composeTitle("Queue", s)).toBe("⚙ Extracting 40% — Queue");
    // Without live progress the stage comes from the job states and has no percentage.
    expect(composeTitle("Queue", deriveStatus(summary, {}, NOW))).toBe(
      "⚙ Extracting — Queue",
    );
  });

  it("keeps the normal title when the queue is idle", () => {
    expect(deriveStatus(null, {}, NOW)).toBe(IDLE);
    const empty = queueSummary({ counts: counts({ paused: 1 }), total: 1 });
    const s = deriveStatus(empty, {}, NOW);
    expect(s).toEqual(IDLE);
    expect(composeTitle("Queue · gonzbd", s)).toBe("Queue · gonzbd");
  });

  it("is worded and formatted in the language in force", () => {
    setCatalogueForTest("nl", nl);
    const s = deriveStatus(downloading, prog({ speed: 42.1 * 1024 ** 2 }), NOW);
    expect(composeTitle("Wachtrij", s)).toBe(
      "↓ 42,1 MiB/s · 3 in wachtrij · 61% — Wachtrij",
    );
    const paused = deriveStatus(
      { ...downloading, downloads_paused: true },
      {},
      NOW,
    );
    expect(composeTitle("Wachtrij", paused)).toBe(
      "⏸ Gepauzeerd · 3 in wachtrij — Wachtrij",
    );
  });
});

describe("badgeCount", () => {
  it("counts the jobs downloading, waiting or processed", () => {
    expect(badgeCount(downloading)).toBe(3);
    expect(
      badgeCount(queueSummary({ counts: counts({ repairing: 2, paused: 4 }) })),
    ).toBe(2);
    expect(badgeCount(queueSummary({ counts: counts({ paused: 1 }) }))).toBe(0);
    expect(badgeCount(null)).toBe(0);
  });

  it("shows the same speed as the top bar for the same progress", () => {
    const fresh = prog({ speed: 7_000_000, at: NOW - 1000 });
    const mixed = {
      ...fresh,
      b: { ...fresh.a, jobId: "b", speed: 3_000_000, at: NOW - 5000 },
      c: { ...fresh.a, jobId: "c", speed: 9_000_000, paused: true },
    };
    for (const p of [fresh, mixed, {}]) {
      const s = deriveStatus({ ...downloading, speed: 123 }, p, NOW);
      expect(s.kind === "downloading" && s.speed).toBe(
        downloadSpeed({ progress: p } as StreamState, NOW),
      );
    }
  });

  it("does not fall back to the summary speed when the progress is stale", () => {
    const stale = prog({ speed: 5_000_000, at: NOW - 10_000 });
    const s = deriveStatus({ ...downloading, speed: 999 }, stale, NOW);
    expect(s.kind === "downloading" && s.speed).toBe(0);
  });
});
