import { useEffect, useState } from "react";

/** The width at and below which the phone layout of the design applies. */
export const MOBILE_QUERY = "(max-width: 600px)";

/**
 * A window narrower than this is not a device: Chromium reports a width of 1 px for a moment while it
 * resizes for a full-page screenshot, and a collapsed frame reports 0. The layout stays as it was then, so the
 * page is not swapped for the phone one (and its state lost) by a window that has no size.
 */
export const MIN_REAL_WIDTH = 200;

/** True on phone widths; follows the window. Without matchMedia it is false. */
export function useIsMobile(): boolean {
  const [mobile, setMobile] = useState(
    () => window.matchMedia?.(MOBILE_QUERY).matches ?? false,
  );
  useEffect(() => {
    const mq = window.matchMedia?.(MOBILE_QUERY);
    if (!mq) return;
    const on = () => {
      if (window.innerWidth < MIN_REAL_WIDTH) return;
      setMobile(mq.matches);
    };
    on();
    mq.addEventListener("change", on);
    return () => mq.removeEventListener("change", on);
  }, []);
  return mobile;
}
