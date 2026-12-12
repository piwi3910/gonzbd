import { expect, test, type Locator, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

/** Presses Tab until `target` has focus; fails if it is not reachable. */
async function tabTo(page: Page, target: Locator, key = "Tab", max = 80) {
  for (let i = 0; i < max; i++) {
    const focused = await target
      .evaluate((el) => el === document.activeElement)
      .catch(() => false);
    if (focused) return;
    await page.keyboard.press(key);
  }
  throw new Error(`could not reach ${target} with the keyboard`);
}

test("the shell, a queue action and the server form work with the keyboard only", async ({
  page,
}) => {
  // A control unreachable by Tab, a missing focus move on navigation, or a mouse-only form would fail here.
  const writes = await mockApi(page);
  await page.goto("/#/queue");
  await expect(page.getByRole("heading", { name: "Queue" })).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Example.Show.S01E03.1080p.WEB-DL" }),
  ).toBeVisible();

  // First Tab is the skip link; it moves focus into main.
  await page.keyboard.press("Tab");
  const skip = page.getByRole("link", { name: "Skip to main content" });
  await expect(skip).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.locator("main")).toBeFocused();

  // A queue action: pause the queued job.
  await tabTo(
    page,
    page.getByRole("button", { name: /^Pause Example.Show.S01E03/ }),
  );
  await page.keyboard.press("Enter");
  await expect
    .poll(() =>
      writes.some(
        (w) => w.method === "POST" && w.path === "/api/v1/jobs/3/pause",
      ),
    )
    .toBe(true);

  // Remove is in the row menu; it asks in a dialog that closes on Escape without sending anything.
  await tabTo(
    page,
    page.getByRole("button", { name: /^More actions for Example.Show.S01E03/ }),
  );
  await page.keyboard.press("Enter");
  await tabTo(page, page.getByRole("menuitem", { name: "Remove…" }));
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog", { name: "Remove this download?" });
  await expect(dialog).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  expect(writes.some((w) => w.path === "/api/v1/jobs/bulk")).toBe(false);

  // Navigate to Servers with the keyboard; focus lands on the new view.
  await tabTo(
    page,
    page
      .getByRole("navigation", { name: "Primary" })
      .getByRole("link", { name: "Servers" }),
    "Shift+Tab",
  );
  await page.keyboard.press("Enter");
  await expect(
    page.getByRole("heading", { name: "Servers", level: 1 }),
  ).toBeVisible();
  await expect(page.locator("main")).toBeFocused();

  // Open the form, fill host and port, submit.
  await tabTo(page, page.getByRole("button", { name: "Add server" }));
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: "Add server" })).toBeFocused();
  await tabTo(page, page.getByLabel("Host"));
  await page.keyboard.type("news.keyboard.example");
  await tabTo(
    page,
    page.getByRole("button", { name: "Test connection", exact: true }),
  );
  await page.keyboard.press("Enter");
  await expect(page.getByText(/Connected: Connected to news/)).toBeVisible();
  await tabTo(page, page.getByRole("button", { name: "Save server" }));
  await page.keyboard.press("Enter");
  await expect
    .poll(
      () =>
        writes.find((w) => w.method === "POST" && w.path === "/api/v1/servers")
          ?.body ?? "",
    )
    .toContain("news.keyboard.example");
  // The form closes and focus returns to the control that opened it.
  await expect(page.getByRole("heading", { name: "Add server" })).toBeHidden();
  await expect(page.getByRole("button", { name: "Add server" })).toBeFocused();
});
