import type { Protocol } from "../api/types.ts";
import type { ProtocolHealth } from "./health.tsx";

/**
 * Whether a protocol is in use (GONZBD-281): the one rule of the dashboard sections, the dashboard cards
 * that count by protocol and the Statistics page. The state is the answer of
 * GET /api/v1/protocols/health, where a protocol that is neither configured nor used by a job is
 * absent. Until the answer arrives (null, or a server that has none) Usenet, the default protocol, is
 * the one in use.
 */
export function protocolInUse(
  health: ProtocolHealth | null,
  protocol: Protocol,
): boolean {
  switch (protocol) {
    case "nzb":
      return !health || !!health.usenet;
    case "torrent":
      return !!health?.bittorrent;
    case "debrid":
      return !!health?.debrid;
    case "http":
      return !!health?.web_sites;
    case "remote":
      return !!health?.remote_sources;
  }
}
