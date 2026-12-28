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

/**
 * The protocols the filter lists: those the server offers, in the order of PROTOCOLS, and the one
 * chosen even when it is not on offer. Fewer than two protocols leave nothing to choose between,
 * so then the list is empty (the filter is not drawn) unless one is chosen.
 */
export function protocolChoices(
  offered: readonly string[] | undefined,
  chosen: string,
): Protocol[] {
  const out = PROTOCOLS.filter((p) => offered?.includes(p) || p === chosen);
  return out.length > 1 || chosen ? out : [];
}
