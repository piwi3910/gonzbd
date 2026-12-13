import { describe, expect, it } from "vitest";
import {
  formatFactor,
  formatThreshold,
  parseFactor,
  parseThreshold,
} from "./storageSettings.ts";

const GIB = 1024 ** 3;

describe("pause threshold words", () => {
  // Fails if a share and a size stop being told apart, or a typo becomes a threshold.
  it("reads a share, a size and off", () => {
    expect(parseThreshold("8%")).toEqual({ bytes: 0, percent: 8 });
    expect(parseThreshold("20 GB")).toEqual({ bytes: 20 * GIB, percent: 0 });
    expect(parseThreshold("1.5gib")).toEqual({
      bytes: 1.5 * GIB,
      percent: 0,
    });
    expect(parseThreshold("512")).toEqual({ bytes: 512, percent: 0 });
    expect(parseThreshold("Off")).toEqual({ bytes: 0, percent: 0 });
    expect(parseThreshold("Not set")).toEqual({ bytes: 0, percent: 0 });
    expect(parseThreshold("")).toEqual({ bytes: 0, percent: 0 });
  });

  it("refuses what is neither", () => {
    expect(parseThreshold("lots")).toBeNull();
    expect(parseThreshold("80%")).toBeNull();
    expect(parseThreshold("5 parsecs")).toBeNull();
    expect(parseThreshold("-1")).toBeNull();
  });

  it("shows the share when there is one, else the size", () => {
    expect(formatThreshold({ bytes: 0, percent: 8 })).toBe("8%");
    expect(formatThreshold({ bytes: 20 * GIB, percent: 0 })).toBe("20.0 GiB");
    expect(formatThreshold({ bytes: 0, percent: 0 })).toBe("Off");
  });
});

describe("extraction reserve words", () => {
  it("reads and shows a factor", () => {
    expect(parseFactor("1.1 ×")).toBe(1.1);
    expect(parseFactor("2")).toBe(2);
    expect(parseFactor("1.5x")).toBe(1.5);
    expect(parseFactor("lots")).toBeNull();
    expect(formatFactor(1.1)).toBe("1.1 ×");
    expect(formatFactor(2)).toBe("2 ×");
  });
});
