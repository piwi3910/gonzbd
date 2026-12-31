import { expect, test } from "@playwright/test";
import { mockApi } from "./mock.ts";

// The design claims the compact density fits the Overview on one 1440 x 900 screen. The layout is
// the one of the artboard: a row of totals, the throughput, what is downloading by protocol and the
// queue. The cards of the protocol sections are left out, as in the design.
const design = [
  { id: "speed", width: "s", hidden: false },
  { id: "remaining", width: "s", hidden: false },
  { id: "running", width: "s", hidden: false },
  { id: "completed", width: "s", hidden: false },
  { id: "downloads", width: "s", hidden: false },
  { id: "throughput", width: "m", hidden: false },
  { id: "queue", width: "l", hidden: false },
];

test("compact density fits the Overview on one 1440 x 900 screen", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await mockApi(page);
  const prefs = {
    theme: "system",
    density: "compact",
    speed_units: "bytes",
    language: "auto",
    time_range: "1h",
    show_resources: true,
    show_torrent_files: true,
    dashboard: {
      cards: design,
      layouts: { compact: design, regular: design, wide: design },
    },
  };
  await page.route("**/api/v1/me/preferences", (route) =>
    route.request().method() === "GET"
      ? route.fulfill({ json: prefs })
      : route.fallback(),
  );
  await page.goto("/#/overview");
  await expect(page.getByRole("heading", { name: "Throughput" })).toBeVisible();
  await expect(
    page.getByText("Example.Show.S01E01.1080p.WEB-DL"),
  ).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-density", "compact");
  // Let the masonry rows settle after the chart and the table drew.
  await page.waitForTimeout(500);
  const bottom = await page.evaluate(() => {
    // A healthy system shows no banner: the mock's reconnecting and low-space notices are not part of the claim.
    document
      .querySelectorAll("main .az-alert, main [role='alert']")
      .forEach((e) => e.remove());
    const cards = [...document.querySelectorAll("[data-card]")];
    return Math.max(...cards.map((c) => c.getBoundingClientRect().bottom));
  });
  console.log("bottom of the last card:", Math.round(bottom));
  expect(bottom).toBeLessThanOrEqual(900);
});
