import type { Protocol } from "../api/types.ts";
import { Icon } from "../ds/index.ts";
import { protocolName } from "../statistics/model.ts";

/** The five protocols; "web" is the design's word for http and is accepted as such. */
export type ProtocolKind = Protocol;

/** The icon of each protocol in the v2 design. */
export const KIND_ICON: Record<ProtocolKind, string> = {
  nzb: "newspaper",
  torrent: "magnet",
  debrid: "cloud-download",
  http: "globe",
  remote: "folder-sync",
};

/** The kinds in the order the design lists them. */
export const KINDS: ProtocolKind[] = [
  "nzb",
  "torrent",
  "debrid",
  "http",
  "remote",
];

/** A kind as the API or a link writes it: an unknown or empty value is an NZB, "web" is http. */
export function asKind(v?: string): ProtocolKind {
  if (v === "web") return "http";
  return (KINDS as string[]).includes(v ?? "") ? (v as ProtocolKind) : "nzb";
}

export interface ProtocolChipProps {
  kind?: ProtocolKind | "web" | (string & {});
  /** Only the icon, with the name as its text alternative (a table's narrow column). */
  iconOnly?: boolean;
}

/**
 * The protocol of a job or a source: an icon and its name, never a colour alone. One chip everywhere
 * (the design's `gz-kind`).
 */
export function ProtocolChip({ kind, iconOnly }: ProtocolChipProps) {
  const k = asKind(kind);
  const name = protocolName(k);
  return (
    <span
      className={"gz2-kind" + (iconOnly ? " gz2-kind--icon" : "")}
      data-kind={k}
      title={name}
      role={iconOnly ? "img" : undefined}
      aria-label={iconOnly ? name : undefined}
    >
      <Icon name={KIND_ICON[k]} size={13} />
      {!iconOnly && name}
    </span>
  );
}
