import { afterEach, describe, expect, it } from "vitest";
import {
  formatBytes,
  formatClock,
  formatDate,
  formatDuration,
  formatEta,
  formatList,
  formatMoney,
  formatNumber,
  formatPercent,
  formatSpeed,
  formatSpeedNumber,
} from "./format.ts";
import { setCatalogueForTest } from "./i18n/index.ts";
import nl from "./i18n/nl/index.ts";

afterEach(() => setCatalogueForTest("en", {}));
const dutch = () => setCatalogueForTest("nl", nl);

describe("formats for the language in force", () => {
  it("English keeps the formats the interface always had", () => {
    expect(formatBytes(1536)).toBe("1.5 KiB");
    expect(formatBytes(5 * 1024 ** 3)).toBe("5.0 GiB");
    expect(formatSpeed(12.5 * 1024 ** 2)).toBe("12.5 MiB/s");
    expect(formatSpeed(12_500_000, "bits")).toBe("100 Mbit/s");
    expect(formatSpeedNumber(95.4 * 1024 ** 2)).toBe("95.4");
    expect(formatEta(252)).toBe("4m 12s");
    expect(formatEta(3780)).toBe("1h 03m");
    expect(formatDuration(3 * 86400 + 4 * 3600)).toBe("3d 4h");
    expect(formatNumber(1234567.891)).toBe("1,234,567.891");
    expect(formatPercent(0.425, 1)).toBe("42.5%");
    expect(formatMoney(1.24, "USD")).toBe("$1.24");
    expect(formatDate("2026-12-14T15:42:00Z")).toContain("2026");
  });

  it("Dutch uses a decimal comma, dot-grouped thousands and its own unit letters", () => {
    dutch();
    expect(formatBytes(1536)).toBe("1,5 KiB");
    expect(formatSpeed(12.5 * 1024 ** 2)).toBe("12,5 MiB/s");
    expect(formatSpeed(1.5 * 125_000 * 1000, "bits")).toBe("1,5 Gbit/s");
    expect(formatSpeedNumber(95.4 * 1024 ** 2)).toBe("95,4");
    expect(formatNumber(1234567.891)).toBe("1.234.567,891");
    expect(formatPercent(0.425, 1)).toBe("42,5%");
    expect(formatEta(3780)).toBe("1u 03m");
    expect(formatDuration(3 * 86400 + 4 * 3600)).toBe("3d 4u");
    expect(formatEta(252)).toBe("4m 12s");
  });

  it("writes dates and clock times the way the language does", () => {
    const iso = "2026-12-14T15:42:00";
    const en = formatDate(iso);
    dutch();
    const nlText = formatDate(iso);
    expect(en).toMatch(/12\/14\/2026/);
    expect(nlText).toMatch(/14-12-2026/);
    expect(formatClock(iso)).toBe("15:42");
  });

  it("writes amounts of money in the language, with the currency kept", () => {
    dutch();
    expect(formatMoney(1234.5, "EUR").replace(/\s/g, " ")).toBe("€ 1.234,50");
  });

  it("keeps the unknown values an em dash", () => {
    dutch();
    expect(formatEta(NaN)).toBe("—");
    expect(formatDuration(-1)).toBe("—");
    expect(formatDate("not a date")).toBe("—");
    expect(formatBytes(-1)).toBe("0 B");
  });

  it("joins a list the way the language does", () => {
    expect(formatList(["a", "b", "c"])).toBe("a, b, and c");
    expect(formatList(["a"])).toBe("a");
    dutch();
    expect(formatList(["a", "b", "c"])).toBe("a, b en c");
  });
});
