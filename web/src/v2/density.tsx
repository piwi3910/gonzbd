import type { ReactNode } from "react";
import { usePrefs, type Density } from "../prefs/prefs.tsx";

export type { Density } from "../prefs/prefs.tsx";

/**
 * The density in force: the user's preference (comfortable by default). The page already carries it as
 * data-density on <html>, which the v2 CSS reads; this is for logic that needs the value.
 */
export function useDensity(): Density {
  return usePrefs().prefs.density;
}

/** Pins the density of a part of the page (a preview, a dense table inside a comfortable page). */
export function DensityScope({
  density,
  children,
}: {
  density: Density;
  children: ReactNode;
}) {
  return <div data-density={density}>{children}</div>;
}
