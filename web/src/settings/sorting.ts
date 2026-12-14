// Sorting (GONZBD-191): the shapes of /api/v1/sorters and the words the pane uses.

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

export const TYPES: { value: SortType; label: string; hint: string }[] = [
  { value: "tv", label: "TV episodes", hint: "Show.S02E05 or a season" },
  { value: "date", label: "Dated episodes", hint: "Show.2021.03.07" },
  { value: "movie", label: "Movies", hint: "Title.2020.1080p" },
  { value: "unknown", label: "Other names", hint: "No show or movie found" },
];

export const typeLabel = (t: string): string =>
  TYPES.find((x) => x.value === t)?.label ?? t;

export const typesText = (types: string[]): string =>
  types.length === 0 ? "Every kind" : types.map(typeLabel).join(", ");

export const categoriesText = (cats: string[]): string =>
  cats.length === 0
    ? "Every category"
    : cats.map((c) => (c === "*" ? "Default" : c)).join(", ");

export const SKIP_TEXT: Record<SorterSkip["reason"], string> = {
  disabled: "switched off",
  category: "another category",
  type: "another kind of release",
  api: "skips jobs added through an API",
};

export const DEFAULT_MIN_MB = 50;

/** The tokens a format reads, as in SABnzbd's sorters. */
export const TOKENS: { token: string; meaning: string }[] = [
  { token: "%sn  %s.n  %s_n", meaning: "Show or movie title, title cased" },
  { token: "%title  %.title  %_title", meaning: "Title as written" },
  { token: "%y", meaning: "Year" },
  { token: "%decade  %0decade", meaning: "Decade: 10 or 2010" },
  { token: "%s  %0s", meaning: "Season: 2 or 02" },
  { token: "%e  %0e", meaning: "Episode: 5 or 05, several as 5-6" },
  { token: "%en  %e.n  %e_n", meaning: "Episode title" },
  { token: "%m  %0m  %d  %0d", meaning: "Air date month and day" },
  { token: "%r", meaning: "Resolution, such as 1080p" },
  { token: "%dn", meaning: "Name of the job" },
  { token: "%fn", meaning: "Name of the file, without its extension" },
  { token: "%ext", meaning: "Extension of the file" },
  { token: "{text}", meaning: "Lower case for the text inside" },
];

export const EXAMPLE_FORMAT = "%sn/Season %s/%sn - S%0sE%0e.%ext";
export const EXAMPLE_NAME =
  "Some.Show.S02E05.The.Reckoning.1080p.WEB-DL.x264-GRP";
