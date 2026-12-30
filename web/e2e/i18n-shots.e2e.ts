import { test } from "@playwright/test";
import { mockApi } from "./mock.ts";

// Screenshots of the Dutch interface for review; written only when SHOTS_DIR is set.
const dir = process.env.SHOTS_DIR;

test.use({ locale: "nl-NL", viewport: { width: 1440, height: 900 } });

for (const [name, hash] of [
  ["queue", "#/downloads"],
  ["history", "#/history"],
  ["settings-general", "#/settings/general"],
  ["usenet", "#/usenet"],
] as const) {
  test(`dutch ${name}`, async ({ page }) => {
    test.skip(!dir, "set SHOTS_DIR to take screenshots");
    await mockApi(page);
    await page.goto(`/${hash}`);
    await page.waitForTimeout(800);
    await page.screenshot({ path: `${dir}/nl-${name}.png` });
  });
}
