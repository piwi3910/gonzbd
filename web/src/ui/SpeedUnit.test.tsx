import { afterEach, describe, expect, it } from "vitest";
import { act, cleanup, render, screen } from "@testing-library/react";
import { formatSpeed, formatSpeedSpoken, setSpeedMode } from "../format.ts";
import { setCatalogueForTest } from "../i18n/index.ts";
import nl from "../i18n/nl/index.ts";
import { Speed, SpeedUnit } from "./SpeedUnit.tsx";

afterEach(() => {
  cleanup();
  setSpeedMode("bytes");
  setCatalogueForTest("en", {});
});

const MIB = 1024 * 1024;

describe("a speed is drawn short and read in full (GONZBD-354)", () => {
  // Fails if the unit stays abbreviated for a screen reader, or the short text is lost.
  it("reads the byte units in full and draws them short", () => {
    render(<SpeedUnit unit="MiB/s" />);
    expect(screen.getByText("MiB/s").getAttribute("aria-hidden")).toBe("true");
    expect(screen.getByText("mebibytes per second")).toBeTruthy();
  });

  it("reads the bit units in full", () => {
    render(<SpeedUnit unit="Mbit/s" />);
    expect(screen.getByText("Mbit/s")).toBeTruthy();
    expect(screen.getByText(/megabits per second/)).toBeTruthy();
  });

  // Fails if the component keeps the unit it first rendered when the setting changes.
  it("follows the setting in both modes", () => {
    render(<Speed bps={12.5 * MIB} />);
    expect(screen.getByText("12.5 MiB/s")).toBeTruthy();
    expect(screen.getByText("12.5 mebibytes per second")).toBeTruthy();
    act(() => setSpeedMode("bits"));
    expect(screen.getByText("105 Mbit/s")).toBeTruthy();
    expect(screen.getByText(/^105 megabits per second$/)).toBeTruthy();
  });

  it("speaks the formatter's number with the unit's name, in both modes and in Dutch", () => {
    expect(formatSpeedSpoken(2 * MIB, "bytes")).toBe(
      "2.0 mebibytes per second",
    );
    expect(formatSpeedSpoken(12_500_000, "bits")).toBe(
      "100 megabits per second",
    );
    expect(formatSpeed(12_500_000, "bits")).toBe("100 Mbit/s");
    setCatalogueForTest("nl", nl);
    expect(formatSpeedSpoken(2 * MIB, "bytes")).toBe(
      "2,0 mebibytes per seconde",
    );
  });
});
