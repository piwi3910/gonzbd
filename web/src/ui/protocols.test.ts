import { describe, expect, it } from "vitest";
import { asProtocol, protocolChoices } from "./protocols.ts";

describe("protocolChoices", () => {
  // GONZBD-275: the filter lists the protocols the server offers, in the order of the badges.
  it("lists the offered protocols in a fixed order", () => {
    expect(protocolChoices(["remote", "nzb", "torrent"], "")).toEqual([
      "nzb",
      "torrent",
      "remote",
    ]);
  });

  it("leaves a protocol out that is not offered", () => {
    expect(protocolChoices(["nzb", "http"], "")).toEqual(["nzb", "http"]);
  });

  it("draws no filter when there is nothing to choose between", () => {
    expect(protocolChoices(["nzb"], "")).toEqual([]);
    expect(protocolChoices(undefined, "")).toEqual([]);
  });

  it("keeps the chosen protocol on offer, so it can be cleared", () => {
    expect(protocolChoices(["nzb"], "torrent")).toEqual(["nzb", "torrent"]);
  });
});

describe("asProtocol", () => {
  it("takes a source kind and nothing else", () => {
    expect(asProtocol("torrent")).toBe("torrent");
    expect(asProtocol("usenet")).toBe("");
    expect(asProtocol("")).toBe("");
  });
});
