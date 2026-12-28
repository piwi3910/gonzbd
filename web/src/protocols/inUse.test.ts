import { describe, expect, it } from "vitest";
import type { Protocol } from "../api/types.ts";
import type { ProtocolHealth } from "./health.tsx";
import { protocolInUse } from "./inUse.ts";

const ALL: Protocol[] = ["nzb", "torrent", "debrid", "http", "remote"];
const inUse = (h: ProtocolHealth | null) =>
  ALL.filter((p) => protocolInUse(h, p));

// The one rule of which protocols are in use, shared by the dashboard and the Statistics page.
// Fails if a protocol is read from another key of the health answer, or if Usenet is not the
// default before the answer arrives.
describe("protocolInUse", () => {
  it("takes Usenet as the one in use until the state of the protocols arrives", () => {
    expect(inUse(null)).toEqual(["nzb"]);
  });
  it("follows the keys of the health answer, which has only the protocols in use", () => {
    expect(inUse({})).toEqual([]);
    expect(inUse({ usenet: { total: 1, enabled: 1, up: 1 } })).toEqual(["nzb"]);
    expect(
      inUse({ bittorrent: { mode: "direct", state: "direct", indexers: 0 } }),
    ).toEqual(["torrent"]);
    expect(
      inUse({
        debrid: { total: 1, valid: 1, invalid: 0, untested: 0 },
        web_sites: { sites: 0 },
        remote_sources: { total: 1, reachable: 1, unreachable: 0, untested: 0 },
      }),
    ).toEqual(["debrid", "http", "remote"]);
  });
});
