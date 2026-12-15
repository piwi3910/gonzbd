import { useEffect, useRef } from "react";
import type { Incoming } from "../shell/incoming.ts";
import { planShare, shareIdOf, shareIncoming, takeShare } from "./share.ts";

// The page a share lands on (GONZBD-240). The service worker redirects the
// share sheet's POST to "?share=<id>#/add"; this reads the share out of the
// cache once, takes the id out of the address (a reload must not reopen it) and
// hands the sorted share to Add download. It renders nothing, and it sits in
// the signed-in shell, so a share that arrives signed out waits for the sign-in.
// The bookmarklet for iOS (docs/mobile.md) opens "?add=<page address>#/add": the
// same path, with the address as the shared url. It carries no key or token.

const taken = new Set<string>();

/** Whether the app is the page itself and not a frame inside another site. */
const topLevel = () => window.self === window.top;

export function ShareTarget({
  onShare,
}: {
  onShare: (incoming: Incoming) => void;
}) {
  const cb = useRef(onShare);
  cb.current = onShare;
  useEffect(() => {
    const add = new URLSearchParams(window.location.search).get("add");
    if (add !== null) {
      const clean = new URL(window.location.href);
      clean.searchParams.delete("add");
      window.history.replaceState(window.history.state, "", clean.href);
      if (topLevel() && add.length <= 4096)
        cb.current(
          shareIncoming(
            planShare({ title: "", text: "", url: add, files: [] }),
          ),
        );
      return;
    }
    const id = shareIdOf(window.location.search);
    if (!id || taken.has(id)) return;
    taken.add(id);
    const clean = new URL(window.location.href);
    clean.searchParams.delete("share");
    window.history.replaceState(window.history.state, "", clean.href);
    // A share is for the page the user opened, never for a frame.
    if (!topLevel()) return;
    void takeShare(id).then((item) => {
      if (item) cb.current(shareIncoming(planShare(item)));
    });
    // Once per page load: the id is gone from the address after the first run.
  }, []);
  return null;
}
