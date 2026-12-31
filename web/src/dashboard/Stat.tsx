import { StatCard as V2StatCard, type StatCardProps } from "../v2/index.ts";

/** A single-figure card of the Overview: the v2 StatCard with its own border, so it sits on the grid as a card. */
export const StatCard = (p: StatCardProps) => <V2StatCard card {...p} />;
