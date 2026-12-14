// Sorting (GONZBD-191): the shapes of /api/v1/sorters and the words the pane uses.
import { t } from "../i18n/index.ts";

export type SortType = "tv" | "date" | "movie" | "unknown";

export interface Sorter {
  id: string;
  name: string;
  position: number;
  enabled: boolean;
  /** Category names; empty is every category. */
  categories: string[];
  /** Kinds of release; empty is every kind. */
  types: SortType[];
  /** Bytes. A smaller file is moved but not renamed. */
  min_size: number;
  multipart_label: string;
  format: string;
  include_api: boolean;
}

export interface SorterSkip {
  id: string;
  name: string;
  reason: "disabled" | "category" | "type" | "api";
}

export interface SorterPreview {
  kind: SortType;
  title: string;
  season: number;
  episodes: number[];
  year: number;
  resolution: string;
  episode_title: string;
  season_pack: boolean;
  matched: { id: string; name: string } | null;
  skipped: SorterSkip[];
  path: string;
  renames_files: boolean;
}

/** The kinds of release a sorter can be for, with the words the pane shows for each. */
export const TYPES: { value: SortType; label: string; hint: string }[] = [
  {
    value: "tv",
    get label() {
      return t("settings.sorting.type.tv");
    },
    get hint() {
      return t("settings.sorting.type.tv.hint");
    },
  },
  {
    value: "date",
    get label() {
      return t("settings.sorting.type.date");
    },
    get hint() {
      return t("settings.sorting.type.date.hint");
    },
  },
  {
    value: "movie",
    get label() {
      return t("settings.sorting.type.movie");
    },
    get hint() {
      return t("settings.sorting.type.movie.hint");
    },
  },
  {
    value: "unknown",
    get label() {
      return t("settings.sorting.type.unknown");
    },
    get hint() {
      return t("settings.sorting.type.unknown.hint");
    },
  },
];

export const typeLabel = (kind: string): string =>
  TYPES.find((x) => x.value === kind)?.label ?? kind;

export const typesText = (types: string[]): string =>
  types.length === 0
    ? t("settings.sorting.everyKind")
    : types.map(typeLabel).join(", ");

export const categoriesText = (cats: string[]): string =>
  cats.length === 0
    ? t("settings.sorting.everyCategory")
    : cats
        .map((c) => (c === "*" ? t("settings.sorting.defaultCategory") : c))
        .join(", ");

/** Why a sorter did not take a job, as a phrase. */
export function skipText(reason: SorterSkip["reason"]): string {
  switch (reason) {
    case "disabled":
      return t("settings.sorting.skip.disabled");
    case "category":
      return t("settings.sorting.skip.category");
    case "type":
      return t("settings.sorting.skip.type");
    case "api":
      return t("settings.sorting.skip.api");
  }
}

export const DEFAULT_MIN_MB = 50;

/** The tokens a format reads, as in SABnzbd's sorters. The tokens are code and stay as they are. */
export function tokens(): { token: string; meaning: string }[] {
  return [
    { token: "%sn  %s.n  %s_n", meaning: t("settings.sorting.token.title") },
    {
      token: "%title  %.title  %_title",
      meaning: t("settings.sorting.token.titleAsWritten"),
    },
    { token: "%y", meaning: t("settings.sorting.token.year") },
    { token: "%decade  %0decade", meaning: t("settings.sorting.token.decade") },
    { token: "%s  %0s", meaning: t("settings.sorting.token.season") },
    { token: "%e  %0e", meaning: t("settings.sorting.token.episode") },
    {
      token: "%en  %e.n  %e_n",
      meaning: t("settings.sorting.token.episodeTitle"),
    },
    {
      token: "%m  %0m  %d  %0d",
      meaning: t("settings.sorting.token.airDate"),
    },
    { token: "%r", meaning: t("settings.sorting.token.resolution") },
    { token: "%dn", meaning: t("settings.sorting.token.jobName") },
    { token: "%fn", meaning: t("settings.sorting.token.fileName") },
    { token: "%ext", meaning: t("settings.sorting.token.extension") },
    { token: "{text}", meaning: t("settings.sorting.token.lower") },
  ];
}

export const EXAMPLE_FORMAT = "%sn/Season %s/%sn - S%0sE%0e.%ext";
export const EXAMPLE_NAME =
  "Some.Show.S02E05.The.Reckoning.1080p.WEB-DL.x264-GRP";
