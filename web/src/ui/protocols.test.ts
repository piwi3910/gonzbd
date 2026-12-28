import { describe, expect, it } from "vitest";
import { asProtocol, PROTOCOLS } from "./protocols.ts";

describe("asProtocol", () => {
  it("takes a source kind and nothing else", () => {
    expect(asProtocol("torrent")).toBe("torrent");
    expect(asProtocol("usenet")).toBe("");
    expect(asProtocol("")).toBe("");
  });
});

describe("PROTOCOLS", () => {
  // The protocol filter lists all of them, in this order, whatever jobs exist.
  it("lists every protocol in the fixed order of the badges", () => {
    expect(PROTOCOLS).toEqual(["nzb", "torrent", "debrid", "http", "remote"]);
  });
});
