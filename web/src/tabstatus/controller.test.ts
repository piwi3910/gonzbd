import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { MIN_INTERVAL_MS, TabStatusController } from "./controller.ts";
import type { TabStatus } from "./model.ts";
import {
  getTabStatusPref,
  setTabStatusPref,
  setTabStatusUser,
} from "./pref.ts";

const dl = (percent: number): TabStatus => ({
  kind: "downloading",
  speed: 0,
  queued: 2,
  percent,
});

function make() {
  const sinks = {
    title: vi.fn(),
    favicon: { apply: vi.fn(), restore: vi.fn() },
    badge: vi.fn(),
  };
  return { sinks, c: new TabStatusController(sinks) };
}

describe("TabStatusController", () => {
  it("shows the newest state when a push that waited for the throttle is applied", () => {
    const { sinks, c } = make();
    c.setBase("Queue");
    c.push(dl(10), 2);
    c.push(dl(11), 2);
    let latest = 12;
    c.follow(() => ({ status: dl(latest), count: 3 }));
    latest = 40; // the state moves on while the flush waits
    vi.advanceTimersByTime(MIN_INTERVAL_MS);
    expect(sinks.title).toHaveBeenLastCalledWith("↓ 2 queued · 40% — Queue");
    expect(sinks.badge).toHaveBeenLastCalledWith(3);
  });

  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("applies the first push at once and at most once a second after that", () => {
    const { sinks, c } = make();
    c.setBase("Queue");
    c.push(dl(10), 2);
    expect(sinks.title).toHaveBeenLastCalledWith("↓ 2 queued · 10% — Queue");
    expect(sinks.badge).toHaveBeenLastCalledWith(2);
    c.push(dl(11), 2);
    c.push(dl(12), 2);
    expect(sinks.favicon.apply).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(MIN_INTERVAL_MS);
    expect(sinks.favicon.apply).toHaveBeenCalledTimes(2);
    expect(sinks.title).toHaveBeenLastCalledWith("↓ 2 queued · 12% — Queue");
  });

  it("applies a push that arrives after a quiet second without a timer", () => {
    const { sinks, c } = make();
    c.setBase("Queue");
    c.push(dl(10), 2);
    vi.setSystemTime(Date.now() + 1500);
    c.push(dl(20), 2);
    expect(sinks.title).toHaveBeenLastCalledWith("↓ 2 queued · 20% — Queue");
  });

  it("returns title, icon and badge to normal at once when switched off", () => {
    const { sinks, c } = make();
    c.setBase("Queue");
    c.push(dl(10), 2);
    c.setEnabled(false);
    expect(sinks.title).toHaveBeenLastCalledWith("Queue");
    expect(sinks.favicon.restore).toHaveBeenCalled();
    expect(sinks.badge).toHaveBeenLastCalledWith(0);
    c.setEnabled(true);
    expect(sinks.title).toHaveBeenLastCalledWith("↓ 2 queued · 10% — Queue");
  });

  it("a new page title keeps the status in front", () => {
    const { sinks, c } = make();
    c.setBase("Queue");
    c.push(dl(10), 2);
    c.setBase("History");
    expect(sinks.title).toHaveBeenLastCalledWith("↓ 2 queued · 10% — History");
  });
});

describe("the preference", () => {
  beforeEach(() => {
    const m = new Map<string, string>();
    Object.defineProperty(window, "localStorage", {
      configurable: true,
      value: {
        getItem: (k: string) => m.get(k) ?? null,
        setItem: (k: string, v: string) => void m.set(k, v),
        removeItem: (k: string) => void m.delete(k),
      },
    });
    setTabStatusUser("admin");
  });

  it("is on by default, and kept per user", () => {
    expect(getTabStatusPref()).toBe(true);
    setTabStatusPref(false);
    expect(getTabStatusPref()).toBe(false);
    setTabStatusUser("viewer");
    expect(getTabStatusPref()).toBe(true);
    setTabStatusUser("admin");
    expect(getTabStatusPref()).toBe(false);
    setTabStatusPref(true);
    expect(getTabStatusPref()).toBe(true);
  });
});
