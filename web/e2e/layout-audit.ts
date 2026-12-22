import type { Page } from "@playwright/test";

// A layout audit for the translated interface (GONZBD-216): text that is cut
// off, text that overlaps other text, and a page wider than the screen. It
// runs in the page, on what the browser laid out, so it needs no knowledge of
// the language. A text may be shortened with an ellipsis only when the element
// carries the whole text in a title (or aria-label), as the interface does for
// names.

export interface LayoutIssue {
  kind: "truncated" | "clipped" | "overlap" | "page-overflow";
  where: string;
  text: string;
}

export async function layoutIssues(page: Page): Promise<LayoutIssue[]> {
  return page.evaluate(() => {
    const out: { kind: string; where: string; text: string }[] = [];
    const skipTag = new Set([
      "SCRIPT",
      "STYLE",
      "SVG",
      "CANVAS",
      "NOSCRIPT",
      "OPTION",
    ]);
    const visible = (el: Element) => {
      const s = getComputedStyle(el);
      if (s.visibility === "hidden" || s.display === "none") return false;
      if (Number(s.opacity) === 0) return false;
      for (let p: Element | null = el; p; p = p.parentElement)
        if (
          p.hasAttribute("hidden") ||
          p.getAttribute("aria-hidden") === "true"
        )
          if (p.tagName !== "BODY") return false;
      // The body of a closed <details> is not shown.
      const closed = el.closest("details:not([open])");
      if (closed && !el.closest("summary")) return false;
      const r = el.getBoundingClientRect();
      // A box of a pixel or two is a visually hidden label for screen readers.
      return r.width > 2 && r.height > 2;
    };
    const path = (el: Element) => {
      const parts: string[] = [];
      for (
        let p: Element | null = el;
        p && p !== document.body && parts.length < 3;
        p = p.parentElement
      ) {
        const cls = [...p.classList]
          .filter((c) => c.startsWith("gz-") || c.startsWith("az-"))
          .slice(0, 2)
          .join(".");
        parts.unshift(p.tagName.toLowerCase() + (cls ? "." + cls : ""));
      }
      return parts.join(" > ");
    };
    const own = (el: Element) =>
      [...el.childNodes]
        .filter((n) => n.nodeType === 3 && /\S/.test(n.textContent ?? ""))
        .map((n) => n.textContent!.trim())
        .join(" ");
    const hasTitle = (el: Element) => {
      for (let p: Element | null = el; p; p = p.parentElement)
        if (p.getAttribute("title") || p.getAttribute("aria-label"))
          return true;
      return false;
    };

    const leaves: { el: Element; rects: DOMRect[]; text: string }[] = [];
    for (const el of document.body.querySelectorAll("*")) {
      if (skipTag.has(el.tagName.toUpperCase()) || el.closest("svg")) continue;
      const text = own(el);
      if (!text || !visible(el)) continue;
      const s = getComputedStyle(el);
      const he = el as HTMLElement;
      const clipX = s.overflowX === "hidden" || s.overflowX === "clip";
      const clipY = s.overflowY === "hidden" || s.overflowY === "clip";
      if (clipX && he.scrollWidth > he.clientWidth + 1 && he.clientWidth > 0) {
        const ellipsis = s.textOverflow === "ellipsis";
        if (!(ellipsis && hasTitle(el)))
          out.push({
            kind: "truncated",
            where: path(el),
            text: text.slice(0, 70),
          });
      }
      if (
        clipY &&
        he.scrollHeight > he.clientHeight + 2 &&
        he.clientHeight > 0
      ) {
        // A -webkit-line-clamp box with a title is a deliberate cut.
        if (!(s.webkitLineClamp !== "none" && hasTitle(el)))
          out.push({
            kind: "clipped",
            where: path(el),
            text: text.slice(0, 70),
          });
      }
      // The area the element's own text occupies (not its children's).
      const rects: DOMRect[] = [];
      for (const n of el.childNodes) {
        if (n.nodeType !== 3 || !/\S/.test(n.textContent ?? "")) continue;
        const range = document.createRange();
        range.selectNodeContents(n);
        rects.push(
          ...[...range.getClientRects()].filter(
            (r) => r.width > 1 && r.height > 1,
          ),
        );
      }
      // Keep what an ancestor with its own overflow (a scrolling table) shows.
      const shown: DOMRect[] = [];
      for (const r0 of rects) {
        let [l, t, rt, b] = [r0.left, r0.top, r0.right, r0.bottom];
        for (
          let p: Element | null = el;
          p && p !== document.body;
          p = p.parentElement
        ) {
          const ps = getComputedStyle(p);
          const box = p.getBoundingClientRect();
          if (ps.overflowX !== "visible") {
            l = Math.max(l, box.left);
            rt = Math.min(rt, box.right);
          }
          if (ps.overflowY !== "visible") {
            t = Math.max(t, box.top);
            b = Math.min(b, box.bottom);
          }
        }
        if (rt - l > 1 && b - t > 1)
          shown.push(new DOMRect(l, t, rt - l, b - t));
      }
      if (shown.length === 0) continue;
      leaves.push({ el, rects: shown, text });
    }

    // Text boxes of two unrelated elements that cover each other.
    for (let i = 0; i < leaves.length; i++) {
      for (let j = i + 1; j < leaves.length; j++) {
        const a = leaves[i]!,
          c = leaves[j]!;
        if (a.el.contains(c.el) || c.el.contains(a.el)) continue;
        // A fixed or sticky bar (bottom navigation, top bar) sits over scrolled content.
        const pinned = (e: Element) => {
          for (
            let p: Element | null = e;
            p && p !== document.body;
            p = p.parentElement
          ) {
            const pos = getComputedStyle(p).position;
            if (pos === "fixed" || pos === "sticky") return true;
          }
          return false;
        };
        if (pinned(a.el) !== pinned(c.el)) continue;
        // A dialog sits over the page: the page behind it is not overlapped text.
        if (
          !!a.el.closest('[role="dialog"]') !==
          !!c.el.closest('[role="dialog"]')
        )
          continue;
        const hit = a.rects.some((x) =>
          c.rects.some((y) => {
            const w = Math.min(x.right, y.right) - Math.max(x.left, y.left);
            const h = Math.min(x.bottom, y.bottom) - Math.max(x.top, y.top);
            if (w <= 2 || h <= 2) return false;
            return (
              (w * h) / Math.min(x.width * x.height, y.width * y.height) >= 0.25
            );
          }),
        );
        if (!hit) continue;
        out.push({
          kind: "overlap",
          where: path(a.el) + "  X  " + path(c.el),
          text: `${a.text.slice(0, 40)} | ${c.text.slice(0, 40)}`,
        });
      }
    }
    const de = document.documentElement;
    if (de.scrollWidth > de.clientWidth + 1)
      out.push({
        kind: "page-overflow",
        where: "html",
        text: `${de.scrollWidth} > ${de.clientWidth}`,
      });
    return out;
  }) as Promise<LayoutIssue[]>;
}
