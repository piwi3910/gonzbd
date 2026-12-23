import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-240: the queue, the job page and Add download on a phone (390 px),
// with touch targets of at least 44 px (the size Apple's guidelines name and
// WCAG 2.5.5 asks for), no horizontal scrolling and no serious axe violations.
// Set DESIGN_SHOTS to a directory to save a screenshot of each screen.

type Theme = "light" | "dark";

const MIN = 44;

async function open(page: Page, theme: Theme, hash: string) {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzbd.theme", t),
    theme,
  );
  await mockApi(page);
  await page.goto("/" + hash);
}

/**
 * The controls a finger has to hit that are smaller than 44 px either way.
 * Controls that are hidden, disabled, part of a sentence (a link inside a
 * paragraph) or a hidden file input are not counted.
 */
async function smallTargets(page: Page, within?: string) {
  return page.evaluate(
    ({ min, within }) => {
      const root = within ? document.querySelector(within) : document.body;
      if (!root) return ["no root " + within];
      const sel =
        'a[href], button, [role="button"], [role="tab"], [role="radio"], [role="checkbox"], [role="switch"], [role="menuitem"], input:not([type="hidden"]), select, textarea, summary';
      const out: string[] = [];
      for (const el of root.querySelectorAll<HTMLElement>(sel)) {
        if (
          (el as HTMLInputElement).disabled ||
          el.getAttribute("aria-disabled") === "true" ||
          el.hidden ||
          el.closest("[hidden]") ||
          el.closest("[inert]")
        )
          continue;
        const style = getComputedStyle(el);
        if (style.visibility === "hidden" || style.display === "none") continue;
        // An input hidden behind its label (a file input, a checkbox drawn by
        // its label) is hit through the label, which is measured itself.
        const labelled = (el as HTMLInputElement).labels?.[0];
        let r = el.getBoundingClientRect();
        if (r.width === 0 || r.height === 0) continue;
        if (labelled && style.opacity === "0")
          r = labelled.getBoundingClientRect();
        // A link in running text is exempt (WCAG 2.5.8 "inline").
        if (
          el.tagName === "A" &&
          style.display === "inline" &&
          el.parentElement &&
          /\S/.test(
            Array.from(el.parentElement.childNodes)
              .filter((n) => n.nodeType === 3)
              .map((n) => n.textContent)
              .join(""),
          )
        )
          continue;
        if (r.width < min - 0.5 || r.height < min - 0.5) {
          const name =
            el.getAttribute("aria-label") ||
            el.textContent?.trim().slice(0, 30) ||
            el.getAttribute("placeholder") ||
            "";
          out.push(
            `${el.tagName.toLowerCase()}[${el.getAttribute("role") ?? el.getAttribute("type") ?? ""}] "${name}" ${Math.round(r.width)}x${Math.round(r.height)} .${el.className.toString().split(" ")[0]}`,
          );
        }
      }
      return out;
    },
    { min: MIN, within },
  );
}

async function noOverflow(page: Page) {
  const w = await page.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    inner: window.innerWidth,
  }));
  expect(w.scroll).toBeLessThanOrEqual(w.inner);
}

async function audit(page: Page) {
  const r = await new AxeBuilder({ page }).analyze();
  const bad = r.violations.filter(
    (v) => v.impact === "serious" || v.impact === "critical",
  );
  expect(
    bad.map((v) => `${v.id}: ${v.nodes.map((n) => n.target).join(" | ")}`),
  ).toEqual([]);
}

async function shot(page: Page, name: string, theme: Theme) {
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({
      path: `${dir}/${name}-390-${theme}.png`,
      fullPage: true,
    });
}

for (const theme of ["dark", "light"] as Theme[]) {
  test(`queue / ${theme} / 390px has touch targets of 44 px, no overflow and no serious axe violations`, async ({
    page,
  }) => {
    await open(page, theme, "#/queue");
    await expect(
      page.getByRole("heading", { name: "Queue", level: 1 }),
    ).toBeVisible();
    await expect(
      page.getByText("Example.Show.S01E01.1080p.WEB-DL").first(),
    ).toBeVisible();
    await page.waitForTimeout(500);
    await noOverflow(page);
    await audit(page);
    expect(await smallTargets(page)).toEqual([]);
    await shot(page, "queue", theme);
  });

  test(`job detail / ${theme} / 390px has touch targets of 44 px, no overflow and no serious axe violations`, async ({
    page,
  }) => {
    await open(page, theme, "#/job/1");
    await expect(page.getByText("Stages", { exact: true })).toBeVisible();
    await page.waitForTimeout(500);
    await noOverflow(page);
    await audit(page);
    expect(await smallTargets(page)).toEqual([]);
    await shot(page, "job", theme);
  });

  test(`add download / ${theme} / 390px has touch targets of 44 px, no overflow and no serious axe violations`, async ({
    page,
  }) => {
    await open(page, theme, "#/add");
    const dialog = page.getByRole("dialog", { name: "Add download" });
    await expect(dialog).toBeVisible();
    await page.waitForTimeout(500);
    await noOverflow(page);
    await audit(page);
    expect(await smallTargets(page, '[role="dialog"]')).toEqual([]);
    await shot(page, "add", theme);
    // The other tabs are as large.
    for (const tab of ["From URL", "Paste NZB", "Link list"]) {
      await dialog.getByRole("tab", { name: tab }).click();
      expect(await smallTargets(page, '[role="dialog"]')).toEqual([]);
    }
    await shot(page, "add-links", theme);
  });
}
