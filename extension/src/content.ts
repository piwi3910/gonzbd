// Magnet click catcher. It exists only while "catch magnet clicks" is on (the
// background registers it then). It looks at the target of a click and nothing
// else on the page: if that is a magnet: link it hands the link to the
// background script and stops the browser from asking for a handler.

import { api } from "./browser.ts";

document.addEventListener(
  "click",
  (ev) => {
    if (!ev.isTrusted || ev.defaultPrevented || ev.button !== 0) return;
    const el =
      ev.target instanceof Element ? ev.target.closest("a[href]") : null;
    if (!(el instanceof HTMLAnchorElement)) return;
    const href = el.getAttribute("href") ?? "";
    if (!/^magnet:\?/i.test(href)) return;
    ev.preventDefault();
    ev.stopPropagation();
    void api().runtime.sendMessage({ type: "add", links: [href] });
  },
  true,
);
