import { describe, expect, it } from "vitest";
import {
  codedText,
  eventDetail,
  eventTitle,
  lookOf,
  type ActivityEvent,
} from "./model.ts";

const ev = (over: Partial<ActivityEvent>): ActivityEvent => ({
  id: 1,
  at: "2026-12-30T12:00:00Z",
  type: "x",
  source: "job",
  level: "info",
  title: "",
  read: false,
  ...over,
});

describe("entries with a code and params (GONZBD-327)", () => {
  it("words a seeding goal from its params, by ratio and by time", () => {
    const ratio = ev({
      type: "seeding.goal_reached",
      params: { name: "Show", reason: "ratio", ratio: 2.01, minutes: 90 },
    });
    expect(eventTitle(ratio)).toBe("Show reached its seeding goal");
    expect(eventDetail(ratio)).toBe("Ratio 2.01 reached.");
    const time = ev({
      type: "seeding.goal_reached",
      params: { name: "Show", reason: "time", ratio: 0.5, minutes: 120 },
    });
    expect(eventDetail(time)).toBe("Seeded for 120 min.");
  });

  it("words the kill switch going down with its reason, and coming back", () => {
    const down = ev({
      type: "torrent.killswitch",
      level: "warn",
      params: { state: "down", reason: "interface_down", interface: "wg0" },
    });
    expect(eventTitle(down)).toBe("Torrent network down: torrents are paused");
    expect(eventDetail(down)).toBe("Interface wg0 is down.");
    expect(lookOf(down).tone).toBe("warn");
    const up = ev({ type: "torrent.killswitch", params: { state: "up" } });
    expect(eventTitle(up)).toBe("Torrent network is back: torrents continue");
    expect(eventDetail(up)).toBeUndefined();
    expect(lookOf(up).tone).toBe("good");
  });

  it("falls back to a general reason for a code it does not know", () => {
    const e = codedText("torrent.killswitch", {
      state: "down",
      reason: "from_the_future",
    });
    expect(e?.detail).toBe("The network path is not usable.");
  });

  it("keeps the text the server wrote for every other entry", () => {
    const e = ev({ type: "job.failed", title: "X failed", detail: "why" });
    expect(eventTitle(e)).toBe("X failed");
    expect(eventDetail(e)).toBe("why");
    expect(codedText("job.failed", undefined)).toBeUndefined();
  });
});

describe("debrid premium entries (GONZBD-328)", () => {
  const params = {
    account_id: "deb_1",
    name: "main",
    service: "torbox",
    expires_at: "2030-01-01T00:00:00Z",
    days_left: 3,
    state: "expiring",
  };

  it("words the warning, the last day and the end from the params", () => {
    const warn = ev({ type: "debrid.premium_expiring", params });
    expect(eventTitle(warn)).toBe("main: the premium ends in 3 days");
    expect(eventDetail(warn)).toContain("TorBox account main, premium until");
    const today = ev({
      type: "debrid.premium_expiring",
      params: { ...params, days_left: 0 },
    });
    expect(eventTitle(today)).toBe("main: the premium ends today");
    const ended = ev({
      type: "debrid.premium_expiring",
      params: { ...params, days_left: -1, state: "ended" },
    });
    expect(eventTitle(ended)).toBe("main: the premium has ended");
  });

  it("keeps the sentence of an entry written before the event was coded", () => {
    const old = ev({
      type: "debrid.premium_expiring",
      title: "main: the premium ends in 3 days",
      detail: "old",
    });
    expect(eventTitle(old)).toBe("main: the premium ends in 3 days");
    expect(eventDetail(old)).toBe("old");
  });
});

describe("source entries (GONZBD-329)", () => {
  const params = {
    kind: "debrid",
    id: "debrid:deb_1",
    name: "main",
    reason: "token_refused",
  };

  it("words a source going down with its reason, and coming back", () => {
    const down = ev({ type: "source.down", level: "warn", params });
    expect(eventTitle(down)).toBe("Debrid account main is down");
    expect(eventDetail(down)).toBe("The service refused the API token.");
    expect(lookOf(down).tone).toBe("bad");
    const up = ev({
      type: "source.up",
      params: { kind: "remote", id: "remote:r1", name: "nas" },
    });
    expect(eventTitle(up)).toBe("Remote source nas works again");
    expect(eventDetail(up)).toBeUndefined();
    expect(lookOf(up).tone).toBe("good");
  });

  it("falls back to a general reason for a code it does not know", () => {
    const e = codedText("source.down", {
      ...params,
      reason: "from_the_future",
    });
    expect(e?.detail).toBe("It is not working.");
  });
});
