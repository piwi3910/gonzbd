import { afterEach, describe, expect, it } from "vitest";
import { act, cleanup, render, screen } from "@testing-library/react";
import { formatSpeed, setSpeedMode } from "../format.ts";
import type { SpeedTestResult } from "./health.ts";
import { SpeedTestRow } from "./SpeedTestRow.tsx";

afterEach(() => {
  cleanup();
  setSpeedMode("bytes");
});

const done: SpeedTestResult = {
  id: "st-9",
  kind: "http",
  protocol: "http",
  state: "done",
  started_at: "2026-05-01T12:00:00Z",
  finished_at: "2026-05-01T12:00:04Z",
  paused_downloads: false,
  bytes: 12_500_000,
  seconds: 2,
  bytes_per_sec: 6_250_000,
  probe: {
    target: "https://files.example/big.bin",
    bytes: 12_500_000,
    first_byte_ms: 40,
    seconds: 2,
    bytes_per_sec: 6_250_000,
    capped: false,
  },
};

// Fails if the rate is drawn in a fixed unit instead of the user's bytes or bits setting, or does not
// follow a change of the setting while shown.
describe("SpeedTestRow", () => {
  it("shows the speed in the unit of the bytes/bits setting and follows a change", () => {
    setSpeedMode("bytes");
    render(<SpeedTestRow result={done} />);
    expect(screen.getByText(formatSpeed(6_250_000, "bytes"))).toBeTruthy();
    expect(screen.getByText("https://files.example/big.bin")).toBeTruthy();
    expect(formatSpeed(6_250_000, "bytes")).not.toBe(
      formatSpeed(6_250_000, "bits"),
    );
    act(() => setSpeedMode("bits"));
    expect(screen.getByText(formatSpeed(6_250_000, "bits"))).toBeTruthy();
    expect(screen.queryByText(formatSpeed(6_250_000, "bytes"))).toBeNull();
  });

  // Fails if the sentence of a code is not written from its parameters, or an unknown code shows nothing.
  it("writes a failure from its code and parameters, with no server text", () => {
    render(
      <SpeedTestRow
        result={{
          ...done,
          state: "failed",
          bytes: 0,
          seconds: 0,
          bytes_per_sec: 0,
          probe: undefined,
          error_code: "speedtest_fetch_failed",
          error_params: { protocol: "http", reason: "dns_failed" },
        }}
      />,
    );
    expect(screen.getByRole("alert").textContent).toBe(
      "The fetch failed: the host name was not found.",
    );
  });

  it("writes the busy and the status codes, and falls back to the server's text for a code it does not know", () => {
    const failed = {
      ...done,
      state: "failed" as const,
      bytes: 0,
      probe: undefined,
    };
    const { rerender } = render(
      <SpeedTestRow
        result={{ ...failed, error_code: "speedtest_slots_busy" }}
      />,
    );
    expect(screen.getByRole("alert").textContent).toMatch(
      /using every connection this protocol allows/,
    );
    rerender(
      <SpeedTestRow
        result={{
          ...failed,
          error_code: "speedtest_http_status",
          error_params: { status: 403 },
        }}
      />,
    );
    expect(screen.getByRole("alert").textContent).toBe(
      "The server answered 403.",
    );
    rerender(
      <SpeedTestRow
        result={{
          ...failed,
          error_code: "speedtest_new",
          error: "Server text",
        }}
      />,
    );
    expect(screen.getByRole("alert").textContent).toBe("Server text");
  });
});
