import { beforeEach, describe, expect, it, vi } from "vitest";
import { resetBadge, setBadge } from "./badge.ts";

beforeEach(resetBadge);

describe("setBadge", () => {
  it("sets the count and clears it when the queue is empty", () => {
    const nav = {
      setAppBadge: vi.fn(() => Promise.resolve()),
      clearAppBadge: vi.fn(() => Promise.resolve()),
    };
    setBadge(3, nav);
    setBadge(3, nav); // unchanged: not sent again
    setBadge(5, nav);
    setBadge(0, nav);
    expect(nav.setAppBadge.mock.calls).toEqual([[3], [5]]);
    expect(nav.clearAppBadge).toHaveBeenCalledTimes(1);
  });

  it("does nothing, and does not throw, where the Badging API does not exist", () => {
    expect(() => setBadge(2, {})).not.toThrow();
    expect(() => setBadge(0, {})).not.toThrow();
  });

  it("swallows a refusal, as outside an installed app", () => {
    const refused = {
      setAppBadge: vi.fn(() => Promise.reject(new Error("not allowed"))),
    };
    expect(() => setBadge(4, refused)).not.toThrow();
    const broken = {
      setAppBadge: () => {
        throw new Error("boom");
      },
    };
    expect(() => setBadge(6, broken)).not.toThrow();
  });
});
