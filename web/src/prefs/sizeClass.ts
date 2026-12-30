import { useEffect, useState } from "react";
import type { SizeClass } from "./prefs.tsx";

/** The widths the size classes of the dashboard layouts begin and end at (the grid of cards.css). */
export const COMPACT_QUERY = "(max-width: 1100px)";
export const WIDE_QUERY = "(min-width: 1600px)";

function current(): SizeClass {
  if (typeof window.matchMedia !== "function") return "regular";
  if (window.matchMedia(COMPACT_QUERY).matches) return "compact";
  return window.matchMedia(WIDE_QUERY).matches ? "wide" : "regular";
}

/** The size class of the window; follows a resize, so the dashboard switches layout without a reload. */
export function useSizeClass(): SizeClass {
  const [size, setSize] = useState(current);
  useEffect(() => {
    if (typeof window.matchMedia !== "function") return;
    const queries = [
      window.matchMedia(COMPACT_QUERY),
      window.matchMedia(WIDE_QUERY),
    ];
    const on = () => setSize(current());
    on();
    queries.forEach((q) => q.addEventListener("change", on));
    return () => queries.forEach((q) => q.removeEventListener("change", on));
  }, []);
  return size;
}
