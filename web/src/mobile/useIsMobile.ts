import { useEffect, useState } from "react";

/** The width at and below which the phone layout of the design applies. */
export const MOBILE_QUERY = "(max-width: 600px)";

/** True on phone widths; follows the window. Without matchMedia it is false. */
export function useIsMobile(): boolean {
  const [mobile, setMobile] = useState(
    () => window.matchMedia?.(MOBILE_QUERY).matches ?? false,
  );
  useEffect(() => {
    const mq = window.matchMedia?.(MOBILE_QUERY);
    if (!mq) return;
    const on = () => setMobile(mq.matches);
    on();
    mq.addEventListener("change", on);
    return () => mq.removeEventListener("change", on);
  }, []);
  return mobile;
}
