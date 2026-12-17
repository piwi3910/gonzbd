import { describe, expect, it } from "vitest";
import type { MetricsSeries } from "../api/types.ts";
import type { MetricsSummary } from "../diagnostics/types.ts";
import { extendSeries, newAcc, pollMsFor } from "./liveSeries.ts";

const base = (): MetricsSeries => ({
  start: "2026-01-01T11:00:00.000Z",
  window_seconds: 300,
  step_seconds: 60,
  points: 5,
  network_bytes_per_sec: [1, 1, 1, 1, 1],
  decoded_bytes_per_sec: [1, 1, 1, 1, 1],
  connections: [1, 1, 1, 1, 1],
});
const digest = (time: string, net: number) =>
  ({
    time,
    network_bytes_per_sec: net,
    decoded_bytes_per_sec: net,
    servers: [{ active_connections: 2 }, { active_connections: 3 }],
    process: {},
    local: {},
  }) as unknown as MetricsSummary;

describe("extendSeries", () => {
  // The newest bucket is the mean of the digests in it; the length never grows.
  it("averages the digests of the newest bucket", () => {
    const acc = newAcc();
    let s = extendSeries(base(), digest("2026-01-01T11:04:10Z", 10), acc);
    s = extendSeries(s, digest("2026-01-01T11:04:12Z", 20), acc);
    expect(s.network_bytes_per_sec).toEqual([1, 1, 1, 1, 15]);
    expect(s.connections).toEqual([1, 1, 1, 1, 5]);
    expect(s.points).toBe(5);
    expect(s.network_bytes_per_sec).toHaveLength(5);
  });

  // A digest past the end opens a new bucket: the oldest leaves, nothing is duplicated.
  it("shifts the window when a new bucket starts", () => {
    const acc = newAcc();
    let s = extendSeries(base(), digest("2026-01-01T11:04:50Z", 10), acc);
    s = extendSeries(s, digest("2026-01-01T11:05:02Z", 40), acc);
    expect(s.start).toBe("2026-01-01T11:01:00.000Z");
    expect(s.network_bytes_per_sec).toEqual([1, 1, 1, 10, 40]);
    s = extendSeries(s, digest("2026-01-01T11:05:04Z", 20), acc);
    expect(s.network_bytes_per_sec).toEqual([1, 1, 1, 10, 30]);
    expect(s.network_bytes_per_sec).toHaveLength(5);
  });

  it("ignores a digest the fetched series already covers or is far from", () => {
    const acc = newAcc();
    const b = base();
    expect(extendSeries(b, digest("2026-01-01T11:00:10Z", 9), acc)).toBe(b);
    expect(extendSeries(b, digest("2026-01-01T13:00:00Z", 9), acc)).toBe(b);
  });
});

describe("pollMsFor", () => {
  it("polls short ranges faster than long ones", () => {
    expect(pollMsFor(900)).toBe(10000);
    expect(pollMsFor(3600)).toBe(10000);
    expect(pollMsFor(6 * 3600)).toBe(30000);
    expect(pollMsFor(86400)).toBe(60000);
    expect(pollMsFor(30 * 86400)).toBe(60000);
  });
});
