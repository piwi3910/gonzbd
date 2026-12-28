import type { Protocol } from "../api/types.ts";

/** The icon of each protocol (GONZBD-274). */
export const PROTOCOL_ICONS: Record<Protocol, string> = {
  nzb: "newspaper",
  torrent: "magnet",
  debrid: "cloud-download",
  http: "globe",
  remote: "server",
};

/** The protocols in the order they are listed. */
export const PROTOCOLS: Protocol[] = [
  "nzb",
  "torrent",
  "debrid",
  "http",
  "remote",
];

/** A source kind from a link or a hand-edited address, or "" when it is none. */
export const asProtocol = (v: string): Protocol | "" =>
  (PROTOCOLS as string[]).includes(v) ? (v as Protocol) : "";
