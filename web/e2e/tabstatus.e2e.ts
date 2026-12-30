import { expect, test } from "@playwright/test";
import { mockApi } from "./mock.ts";

// The tab says what the queue is doing: speed, jobs and progress in the title
// and a ring on the favicon while something downloads.
test("the title and the favicon follow the downloading queue, and the preference turns them off", async ({
  page,
}) => {
  await mockApi(page);
  await page.goto("/#/downloads");
  await expect
    .poll(() => page.title(), { timeout: 10_000 })
    .toMatch(/^↓ .+ · 2 queued · \d+% — Downloads · /);
  const icon = page.locator('link[rel~="icon"]');
  await expect(icon).toHaveAttribute("href", /^data:image\/png;base64,/);

  await page.goto("/#/settings/appearance");
  const toggle = page.getByRole("switch", {
    name: "Show download status in the browser tab and app icon",
  });
  await expect(toggle).toBeChecked();
  await toggle.click({ force: true });
  await expect.poll(() => page.title()).toMatch(/^Settings · /);
  await expect(icon).toHaveAttribute("href", /icons\/favicon-32\.png$/);

  await toggle.click({ force: true });
  await expect.poll(() => page.title()).toMatch(/^↓ /);
});
