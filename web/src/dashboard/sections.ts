import type { Protocol } from "../api/types.ts";
import type { PlainKey } from "../i18n/index.ts";
import type { ProtocolHealth } from "../protocols/health.tsx";
import { protocolInUse } from "../protocols/inUse.ts";
import type { SourcesTab } from "../router.ts";

/**
 * The sections of the dashboard below the protocol-neutral cards (GONZBD-281): one per protocol in
 * use, holding the cards that only that protocol has. Web files and remote files share one section.
 */
export type SectionId = "usenet" | "torrent" | "debrid" | "web";

export interface SectionDef {
  id: SectionId;
  icon: string;
  title: Extract<
    PlainKey,
    `app.route.${string}` | `dashboard.section.${string}`
  >;
  /** The source kinds of the jobs the section is about. */
  protocols: Protocol[];
  /** The ids of the dashboard cards of the section. */
  cards: string[];
}

export const SECTIONS: SectionDef[] = [
  {
    id: "usenet",
    icon: "newspaper",
    title: "app.route.usenet",
    protocols: ["nzb"],
    cards: ["connections", "health", "servers", "quota", "server-volume"],
  },
  {
    id: "torrent",
    icon: "magnet",
    title: "app.route.bittorrent",
    protocols: ["torrent"],
    cards: [
      "torrent-peers",
      "torrent-upload",
      "torrent-ratio",
      "torrent-seeding",
    ],
  },
  {
    id: "debrid",
    icon: "cloud-download",
    title: "app.route.debrid",
    protocols: ["debrid"],
    cards: ["debrid-conversions", "debrid-usage"],
  },
  {
    id: "web",
    icon: "globe",
    title: "dashboard.section.web",
    protocols: ["http", "remote"],
    cards: ["web-transfers", "web-sources"],
  },
];

/** The section a card belongs to; undefined for a protocol-neutral card. */
export const sectionOfCard = (id: string): SectionDef | undefined =>
  SECTIONS.find((s) => s.cards.includes(id));

/**
 * The pages of the protocols of a section that are in use, in the order of the navigation; empty
 * when the section is not in use ([protocolInUse] decides which protocols are).
 */
export function sectionRoutes(
  id: SectionId,
  health: ProtocolHealth | null,
): SourcesTab[] {
  const on = (p: Protocol) => protocolInUse(health, p);
  switch (id) {
    case "usenet":
      return on("nzb") ? ["usenet"] : [];
    case "torrent":
      return on("torrent") ? ["bittorrent"] : [];
    case "debrid":
      return on("debrid") ? ["debrid"] : [];
    case "web":
      return [
        ...(on("http") ? (["web-sites"] as SourcesTab[]) : []),
        ...(on("remote") ? (["remote-sources"] as SourcesTab[]) : []),
      ];
  }
}

/** The sections in use, in the order of the navigation. */
export const sectionsInUse = (health: ProtocolHealth | null): SectionDef[] =>
  SECTIONS.filter((s) => sectionRoutes(s.id, health).length > 0);

/** The protocols in use. */
export const protocolsInUse = (health: ProtocolHealth | null): Protocol[] =>
  SECTIONS.flatMap((s) => s.protocols).filter((p) => protocolInUse(health, p));
