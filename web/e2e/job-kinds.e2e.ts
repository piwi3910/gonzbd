import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { KIND_JOBS, routeKindJob, type KindId } from "./job-kinds-mock.ts";
import { mockApi } from "./mock.ts";

// GONZBD-276, GONZBD-277: the job's page shows what its protocol has, with the axe audit. Set DESIGN_SHOTS
// to a directory to also save a screenshot per kind, on a desktop and on a phone.

async function audit(page: Page) {
  const results = await new AxeBuilder({ page }).analyze();
  const bad = results.violations.filter(
    (v) => v.impact === "serious" || v.impact === "critical",
  );
  expect(
    bad.map((v) => ({
      id: v.id,
      nodes: v.nodes.map((n) => n.target.join(" ")),
    })),
  ).toEqual([]);
}

async function shot(page: Page, name: string) {
  const dir = process.env.DESIGN_SHOTS;
  // The mocked event stream ends at once, so the screen says it reconnects: not part of the picture.
  await page.evaluate(() => {
    for (const el of document.querySelectorAll("[role=alert],[role=status]"))
      if (el.textContent?.includes("Reconnecting to Gonzo")) el.remove();
  });
  if (dir)
    await page.screenshot({ path: `${dir}/${name}.png`, fullPage: true });
}

const USENET_ONLY = [
  "Article health",
  "Article map",
  "Where the bytes came from",
];

async function open(page: Page, which: KindId, width: number) {
  await page.setViewportSize({ width, height: width < 600 ? 844 : 1000 });
  await mockApi(page);
  const asked = await routeKindJob(page, which);
  await page.goto(`/#/job/${KIND_JOBS[which].id}`);
  await expect(
    page.getByRole("heading", { name: KIND_JOBS[which].name, level: 1 }),
  ).toBeVisible();
  return asked;
}

test("job detail / a torrent shows its peers and pieces and no article card", async ({
  page,
}) => {
  const asked = await open(page, "torrent", 1440);
  await expect(
    page.getByRole("heading", { name: "Peers and pieces" }),
  ).toBeVisible();
  await expect(
    page.getByRole("img", { name: /3.?460 of 4.?800 pieces/ }),
  ).toBeVisible();
  for (const gone of USENET_ONLY)
    await expect(page.getByText(gone)).toHaveCount(0);
  const stepper = page.getByRole("region", { name: "Stages" });
  for (const step of ["Queued", "Downloading", "Check", "Extract", "Seed"])
    await expect(stepper.getByText(step, { exact: true })).toBeVisible();
  expect(
    asked.some((p) => p.endsWith("/articles") || p.endsWith("/servers")),
  ).toBe(false);
  await shot(page, "job-torrent-desktop");
  await audit(page);
});

test("job detail / a torrent on a phone shows its peers without the news servers", async ({
  page,
}) => {
  await open(page, "torrent", 390);
  await expect(page.getByText("Availability")).toBeVisible();
  await expect(page.getByText("Par2")).toHaveCount(0);
  await shot(page, "job-torrent-phone");
  await audit(page);
});

const SOURCE_CARDS: { which: KindId; card: string; texts: string[] }[] = [
  {
    which: "http",
    card: "Web file",
    texts: [
      "Yes, an interrupted download continues",
      "mirror.example.net",
      "not checked yet",
      "Dropped",
    ],
  },
  {
    which: "remote",
    card: "Remote file",
    texts: [
      "Seedbox · SFTP",
      "incoming/Show.S01E04",
      "Deleted once the output is published",
    ],
  },
  {
    which: "debrid",
    card: "Debrid download",
    texts: [
      "Real-Debrid",
      "Main account",
      "Magnet link",
      "Some.Show.S01E01.2160p.mkv",
    ],
  },
];

for (const c of SOURCE_CARDS) {
  test(`job detail / a ${c.which} job shows its source and no Usenet card`, async ({
    page,
  }) => {
    const asked = await open(page, c.which, 1440);
    const card = page
      .getByRole("heading", { name: c.card })
      .locator("xpath=ancestor::section[1]");
    await expect(card).toBeVisible();
    for (const text of c.texts)
      await expect(card.getByText(text).first()).toBeVisible();
    for (const gone of [...USENET_ONLY, "Peers and pieces"])
      await expect(page.getByText(gone)).toHaveCount(0);
    expect(
      asked.some((p) => p.endsWith("/articles") || p.endsWith("/servers")),
    ).toBe(false);
    await shot(page, `job-${c.which}-desktop`);
    await audit(page);
  });

  test(`job detail / a ${c.which} job on a phone`, async ({ page }) => {
    await open(page, c.which, 390);
    await expect(page.getByRole("heading", { name: c.card })).toBeVisible();
    await expect(page.getByText("Par2")).toHaveCount(0);
    await shot(page, `job-${c.which}-phone`);
    await audit(page);
  });
}
