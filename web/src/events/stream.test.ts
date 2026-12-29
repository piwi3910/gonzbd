import { describe, expect, it } from "vitest";
import type { Job } from "../api/types.ts";
import { applyJobUpdates } from "../queue/model.ts";
import {
  backoffMs,
  initialStream,
  reduceStream,
  STALE_MS,
  downloadSpeed,
  type StreamEvent,
} from "./stream.ts";

const prog = (id: string, speed: number) => ({
  JobID: id,
  BytesDone: 50,
  BytesTotal: 200,
  Speed: speed,
  ETA: 4_000_000_000,
  ArticlesTotal: 10,
  ArticlesOK: 7,
  ArticlesMissing: 2,
  ArticlesFailed: 1,
  Waiting: false,
  Paused: false,
});
const batch = (
  seq: number,
  ...items: { topic: string; key: string; data: unknown }[]
): StreamEvent => ({
  type: "batch",
  seq,
  items,
});

describe("reduceStream", () => {
  // Reading the wrong JSON keys (the engine has no tags) would leave rows without progress.
  it("applies job progress batches to the state", () => {
    const hello = reduceStream(
      initialStream,
      { type: "hello", seq: 4, gap: false },
      0,
    );
    const out = reduceStream(
      hello.state,
      batch(5, { topic: "job", key: "j1", data: prog("j1", 1000) }),
      100,
    );
    const p = out.state.progress["j1"]!;
    expect(p).toMatchObject({
      bytesDone: 50,
      bytesTotal: 200,
      speed: 1000,
      etaSeconds: 4,
      articlesOk: 7,
      articlesMissing: 2,
      articlesFailed: 1,
      paused: false,
    });
    expect(out.refetch).toBe(false);
  });

  // Ignoring a seq jump would leave the queue stale after the server dropped a batch.
  it("asks for a refetch when the sequence jumps", () => {
    const hello = reduceStream(
      initialStream,
      { type: "hello", seq: 4, gap: false },
      0,
    );
    const ok = reduceStream(hello.state, batch(5), 0);
    expect(ok.refetch).toBe(false);
    const gap = reduceStream(ok.state, batch(7), 0);
    expect(gap.refetch).toBe(true);
    expect(gap.state.seq).toBe(7);
  });

  // Skipping the refetch on hello would miss everything that changed while disconnected.
  it("asks for a refetch on every hello", () => {
    expect(
      reduceStream(initialStream, { type: "hello", seq: 0, gap: false }, 0)
        .refetch,
    ).toBe(true);
    const again = reduceStream(
      { ...initialStream, seq: 9 },
      { type: "hello", seq: 2, gap: true },
      0,
    );
    expect(again.refetch).toBe(true);
    expect(again.state.seq).toBe(2);
  });

  // Counting a finished job's last progress forever would show a phantom speed.
  it("expires stale progress from the speed total", () => {
    let s = reduceStream(
      initialStream,
      { type: "hello", seq: 0, gap: false },
      0,
    ).state;
    s = reduceStream(
      s,
      batch(1, { topic: "job", key: "a", data: prog("a", 100) }),
      1000,
    ).state;
    s = reduceStream(
      s,
      batch(2, { topic: "job", key: "b", data: prog("b", 50) }),
      1000 + STALE_MS,
    ).state;
    expect(downloadSpeed(s, 1000 + STALE_MS)).toBe(150);
    expect(downloadSpeed(s, 1000 + STALE_MS + 1)).toBe(50);
  });

  // Dropping the "jobs" and "status" topics would hide pauses made from other clients.
  it("keeps job snapshots and global status from a batch", () => {
    const hello = reduceStream(
      initialStream,
      { type: "hello", seq: 0, gap: false },
      0,
    ).state;
    const job = { id: "j1", state: "paused" } as Job;
    const out = reduceStream(
      hello,
      batch(
        1,
        { topic: "jobs", key: "j1", data: job },
        {
          topic: "status",
          key: "global",
          data: {
            downloads_paused: true,
            postprocessing_paused: false,
            bandwidth_limit: 0,
          },
        },
      ),
      0,
    );
    expect(out.state.jobUpdates).toEqual([job]);
    expect(out.state.status?.downloads_paused).toBe(true);
  });
});

describe("metrics topic", () => {
  // Dropping the "metrics" topic would freeze the Diagnostics view on its first fetch.
  it("keeps the latest digest and carries it across batches without one", () => {
    const hello = reduceStream(
      initialStream,
      { type: "hello", seq: 0, gap: false },
      0,
    ).state;
    const m = { time: "t1", decoded_bytes_per_sec: 5 };
    let s = reduceStream(
      hello,
      batch(1, { topic: "metrics", key: "summary", data: m }),
      0,
    ).state;
    expect(s.metrics).toEqual(m);
    s = reduceStream(
      s,
      batch(2, { topic: "job", key: "a", data: prog("a", 1) }),
      0,
    ).state;
    expect(s.metrics).toEqual(m);
  });
});

describe("backoffMs", () => {
  // A constant or unbounded delay would hammer the server or leave the UI offline for minutes.
  it("doubles from one second up to a cap", () => {
    expect([1, 2, 3, 4, 5, 6].map(backoffMs)).toEqual([
      1000, 2000, 4000, 8000, 15000, 15000,
    ]);
  });
});

describe("applyJobUpdates", () => {
  const row = (id: string, state: Job["state"]) =>
    ({ id, state, name: id }) as Job;

  // Replacing in place keeps the order the server gave; reordering would misplace rows.
  it("replaces known rows in place", () => {
    const out = applyJobUpdates(
      [row("a", "queued"), row("b", "queued")],
      [row("b", "paused")],
    );
    expect(out.rows.map((r) => r.state)).toEqual(["queued", "paused"]);
    expect(out.refetch).toBe(false);
  });

  // An unknown or finished job cannot be placed locally, so the queue must be reloaded.
  it("refetches for unknown or finished jobs", () => {
    expect(
      applyJobUpdates([row("a", "queued")], [row("z", "queued")]).refetch,
    ).toBe(true);
    expect(
      applyJobUpdates([row("a", "queued")], [row("a", "failed")]).refetch,
    ).toBe(true);
  });
});

describe("downloadSpeed", () => {
  const digest = (decoded: number) => ({
    topic: "metrics",
    key: "summary",
    data: { decoded_bytes_per_sec: decoded },
  });
  const withJobs = (at: number) =>
    reduceStream(
      initialStream,
      batch(
        1,
        { topic: "job", key: "a", data: prog("a", 100) },
        { topic: "job", key: "b", data: prog("b", 50) },
        digest(400),
      ),
      at,
    ).state;

  it("takes the engine-wide digest rate over the job sum", () => {
    expect(downloadSpeed(withJobs(1000), 1000)).toBe(400);
  });

  it("uses the job sum when no digest arrived or it is older than 6 s", () => {
    const none = reduceStream(
      initialStream,
      batch(1, { topic: "job", key: "a", data: prog("a", 100) }),
      1000,
    ).state;
    expect(downloadSpeed(none, 1000)).toBe(100);
    const s = withJobs(1000);
    expect(downloadSpeed(s, 7000)).toBe(400);
    expect(downloadSpeed(s, 7001)).toBe(0); // progress is stale too
    const fresh = reduceStream(
      s,
      batch(2, { topic: "job", key: "a", data: prog("a", 70) }),
      7001,
    ).state;
    expect(downloadSpeed(fresh, 7001)).toBe(70);
  });

  it("is 0 while downloads are paused", () => {
    const s = withJobs(1000);
    expect(
      downloadSpeed(
        { ...s, status: { downloads_paused: true } as never },
        1000,
      ),
    ).toBe(0);
  });
});

describe("the peers by country topic", () => {
  // Fails if the body of "torrents.peer_countries" is not kept, or a malformed one replaces a good one.
  it("keeps the latest body and ignores one without countries", () => {
    const body = {
      countries: [{ country: "BE", peers: 3, up_bps: 0, down_bps: 0 }],
      attribution: { available: true },
    };
    const a = reduceStream(
      { ...initialStream, seq: 1 },
      batch(2, { topic: "torrents.peer_countries", key: "global", data: body }),
      0,
    ).state;
    expect(a.peerCountries).toEqual(body);
    const b = reduceStream(
      a,
      batch(3, {
        topic: "torrents.peer_countries",
        key: "global",
        data: { nope: 1 },
      }),
      0,
    ).state;
    expect(b.peerCountries).toEqual(body);
  });
});
