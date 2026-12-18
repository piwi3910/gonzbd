import { t } from "../i18n/index.ts";

/** The four kinds of traffic gonzbd marks. */
export type DscpClassId = "usenet" | "download" | "api" | "web";

export type DscpEffect = "off" | "pending" | "ok" | "refused";

/** One class in GET /api/v1/settings/network/dscp. */
export interface DscpClass {
  class: DscpClassId;
  /** The class name (CS1, AF21, EF, LE) or the number as text; empty when not marked. */
  dscp: string;
  value: number;
  on: boolean;
  effect: DscpEffect;
  error?: string;
  marked: number;
  refused: number;
}

export interface DscpSettings {
  enabled: boolean;
  classes: DscpClass[];
}

/** The named classes (RFC 2474, 2597, 3246, 8622) with their numbers, in the order the menu lists them. */
export const DSCP_NAMES: { name: string; value: number }[] = [
  { name: "CS0", value: 0 },
  { name: "LE", value: 1 },
  { name: "CS1", value: 8 },
  { name: "AF11", value: 10 },
  { name: "AF12", value: 12 },
  { name: "AF13", value: 14 },
  { name: "CS2", value: 16 },
  { name: "AF21", value: 18 },
  { name: "AF22", value: 20 },
  { name: "AF23", value: 22 },
  { name: "CS3", value: 24 },
  { name: "AF31", value: 26 },
  { name: "AF32", value: 28 },
  { name: "AF33", value: 30 },
  { name: "CS4", value: 32 },
  { name: "AF41", value: 34 },
  { name: "AF42", value: 36 },
  { name: "AF43", value: 38 },
  { name: "CS5", value: 40 },
  { name: "EF", value: 46 },
  { name: "CS6", value: 48 },
  { name: "CS7", value: 56 },
];

/** Whether text is a DSCP number from 0 to 63. */
export function validDscpNumber(s: string): boolean {
  return /^\d{1,2}$/.test(s) && Number(s) <= 63;
}

export function dscpClassLabel(c: DscpClassId): string {
  switch (c) {
    case "usenet":
      return t("dscp.class.usenet");
    case "download":
      return t("dscp.class.download");
    case "api":
      return t("dscp.class.api");
    case "web":
      return t("dscp.class.web");
  }
}

export function dscpClassHint(c: DscpClassId): string {
  switch (c) {
    case "usenet":
      return t("dscp.class.usenet.hint");
    case "download":
      return t("dscp.class.download.hint");
    case "api":
      return t("dscp.class.api.hint");
    case "web":
      return t("dscp.class.web.hint");
  }
}

/** The state of a class as text for a badge: its tone and words. */
export function dscpEffectLabel(c: DscpClass): {
  tone: "neutral" | "good" | "warn" | "bad";
  text: string;
} {
  if (!c.on) return { tone: "neutral", text: t("dscp.status.off") };
  switch (c.effect) {
    case "ok":
      return { tone: "good", text: t("dscp.status.ok") };
    case "refused":
      return { tone: "bad", text: t("dscp.status.refused") };
    default:
      return { tone: "warn", text: t("dscp.status.pending") };
  }
}
