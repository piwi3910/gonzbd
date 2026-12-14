import { afterEach, describe, expect, it, vi } from "vitest";
import { act, cleanup, render, screen } from "@testing-library/react";
import { ZoneClock } from "./TimeZoneField.tsx";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("ZoneClock", () => {
  // Fails if the clock reads the browser's zone instead of the chosen one, or
  // does not tick, or keeps the old zone after the zone changes.
  it("ticks every second in the chosen zone", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2026-12-14T00:00:00Z"));
    const { rerender } = render(<ZoneClock zone="Asia/Tokyo" />);
    expect(screen.getByRole("timer").textContent).toContain("09:00:00");
    act(() => {
      vi.advanceTimersByTime(1000);
    });
    expect(screen.getByRole("timer").textContent).toContain("09:00:01");
    rerender(<ZoneClock zone="America/New_York" />);
    expect(screen.getByRole("timer").textContent).toContain("19:00:01");
  });

  it("shows nothing for a zone the browser does not know", () => {
    render(<ZoneClock zone="Nowhere/City" />);
    expect(screen.queryByRole("timer")).toBeNull();
  });
});
