import { afterEach, describe, expect, it } from "vitest";
import { formatSpeed, localizeRates, setSpeedMode } from "../format.ts";
import { parseLimit } from "../queue/order.ts";
import { joinSpeed, parseSpeed, speedUnitLabels, splitSpeed } from "./units.ts";

const MIB = 1024 * 1024;

afterEach(() => setSpeedMode("bytes"));

describe("speed units", () => {
  // A wrong factor would throttle a download to the wrong speed.
  it("converts both ways: bits are decimal, bytes are binary", () => {
    expect(joinSpeed("1", "Mbit/s")).toBe(125_000);
    expect(joinSpeed("1", "Gbit/s")).toBe(125_000_000);
    expect(joinSpeed("8", "Kbit/s")).toBe(1000);
    expect(joinSpeed("1", "MiB/s")).toBe(MIB);
    expect(joinSpeed("0.5", "GiB/s")).toBe(512 * MIB);
    expect(joinSpeed("-1", "Mbit/s")).toBeNull();
    expect(splitSpeed(12_500_000, "bits")).toEqual({
      amount: "100",
      unit: "Mbit/s",
    });
    expect(splitSpeed(125_000_000, "bits")).toEqual({
      amount: "1",
      unit: "Gbit/s",
    });
    expect(splitSpeed(40 * MIB, "bytes")).toEqual({
      amount: "40",
      unit: "MiB/s",
    });
    expect(splitSpeed(0, "bits")).toEqual({ amount: "0", unit: "Mbit/s" });
  });

  it("shows a value that is not round with up to two decimals", () => {
    expect(splitSpeed(40 * MIB, "bits")).toEqual({
      amount: "335.54",
      unit: "Mbit/s",
    });
    expect(splitSpeed(1_500_000, "bytes")).toEqual({
      amount: "1.43",
      unit: "MiB/s",
    });
  });

  it("offers the units of the chosen mode", () => {
    expect(speedUnitLabels("bytes")).toEqual(["KiB/s", "MiB/s", "GiB/s"]);
    expect(speedUnitLabels("bits")).toEqual(["Kbit/s", "Mbit/s", "Gbit/s"]);
  });

  it("parses a bare number in the unit of the mode and explicit units in either", () => {
    expect(parseSpeed("300", "bits")).toBe(37_500_000);
    expect(parseSpeed("300", "bytes")).toBe(300 * MIB);
    expect(parseSpeed("300 Mbit/s", "bytes")).toBe(37_500_000);
    expect(parseSpeed("300mbps", "bytes")).toBe(37_500_000);
    expect(parseSpeed("1.5 Gbit/s", "bytes")).toBe(187_500_000);
    expect(parseSpeed("40 MB/s", "bits")).toBe(40 * MIB);
    expect(parseSpeed("40MiB", "bits")).toBe(40 * MIB);
    expect(parseSpeed("512 kb", "bytes")).toBe(512 * 1024);
    expect(parseSpeed("512 kb", "bits")).toBe(64_000);
    expect(parseSpeed("fast", "bits")).toBeNull();
    expect(parseSpeed("40 Mibit/s", "bits")).toBeNull();
    expect(parseSpeed("40 furlongs", "bytes")).toBeNull();
  });

  it("parses a limit as a speed or a percent", () => {
    expect(parseLimit("300", "bits")).toEqual({ bytes: 37_500_000 });
    expect(parseLimit("300 Mbit/s", "bytes")).toEqual({ bytes: 37_500_000 });
    expect(parseLimit("60%", "bits")).toEqual({ percent: 60 });
    expect(parseLimit("101%", "bits")).toBeNull();
  });

  it("formats a rate in the chosen mode", () => {
    expect(formatSpeed(12_500_000, "bits")).toBe("100 Mbit/s");
    expect(formatSpeed(125_000_000, "bits")).toBe("1.0 Gbit/s");
    expect(formatSpeed(5 * MIB, "bytes")).toBe("5.0 MiB/s");
    setSpeedMode("bits");
    expect(formatSpeed(12_500_000)).toBe("100 Mbit/s");
    expect(formatSpeed(0)).toBe("0 bit/s");
  });

  it("turns the rates in server prose into bits only in bits mode", () => {
    expect(localizeRates("Limited to 50.0 MiB/s", "bytes")).toBe(
      "Limited to 50.0 MiB/s",
    );
    expect(localizeRates("Limited to 12.5 MB/s", "bits")).toBe(
      "Limited to 100 Mbit/s",
    );
  });
});
