import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-240: a share from the system share sheet is a multipart POST to
// share-target, which the service worker answers itself. These tests post the
// same form the browser posts and check where the share lands. The page is the
// production build with its real service worker.
test.use({ serviceWorkers: "allow" });

async function ready(page: Page) {
  await mockApi(page);
  await page.goto("/#/downloads");
  await expect(
    page.getByRole("heading", { name: "Downloads", level: 1 }),
  ).toBeVisible();
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
  });
  await expect
    .poll(() => page.evaluate(() => !!navigator.serviceWorker.controller))
    .toBe(true);
}

/** Posts what the share sheet posts: a multipart form with title, text, url and files. */
async function share(
  page: Page,
  fields: { title?: string; text?: string; url?: string },
  files: { name: string; type: string; body: string }[] = [],
) {
  await Promise.all([
    page.waitForURL(/#\/add$/),
    page.evaluate(
      ({ fields, files }) => {
        const f = document.createElement("form");
        f.method = "POST";
        f.enctype = "multipart/form-data";
        f.action = "share-target";
        for (const [k, v] of Object.entries(fields)) {
          const i = document.createElement("input");
          i.name = k;
          i.value = v;
          f.append(i);
        }
        if (files.length > 0) {
          const i = document.createElement("input");
          i.type = "file";
          i.name = "files";
          i.multiple = true;
          const dt = new DataTransfer();
          for (const x of files)
            dt.items.add(new File([x.body], x.name, { type: x.type }));
          i.files = dt.files;
          f.append(i);
        }
        document.body.append(f);
        f.submit();
      },
      { fields, files },
    ),
  ]);
}

test("several shared links land in the Link list tab and nothing is sent", async ({
  page,
}) => {
  await ready(page);
  const writes: string[] = [];
  page.on("request", (r) => {
    if (r.method() !== "GET" && r.url().includes("/api/"))
      writes.push(r.method() + " " + r.url());
  });
  await share(page, {
    title: "Two releases",
    text: "https://idx.test/getnzb/a.nzb https://idx.test/getnzb/b.nzb",
  });
  const dialog = page.getByRole("dialog", { name: "Add download" });
  await expect(dialog).toBeVisible();
  await expect(dialog.getByLabel("Links", { exact: true })).toHaveValue(
    "https://idx.test/getnzb/a.nzb\nhttps://idx.test/getnzb/b.nzb",
  );
  await expect(dialog.getByText("Shared to Gonzo")).toBeVisible();
  expect(page.url()).not.toContain("share=");
  expect(writes).toEqual([]);
  // A reload does not open the share a second time.
  await page.reload();
  await expect(
    page.getByRole("dialog", { name: "Add download" }),
  ).toBeVisible();
  await expect(
    page.getByRole("dialog").getByText("Shared to Gonzo"),
  ).toHaveCount(0);
});

test("one shared URL lands in the URL tab", async ({ page }) => {
  await ready(page);
  await share(page, { title: "Show", url: "https://idx.test/getnzb/a.nzb" });
  const dialog = page.getByRole("dialog", { name: "Add download" });
  await expect(
    dialog.locator("textarea, input:not([type=file])").first(),
  ).toHaveValue("https://idx.test/getnzb/a.nzb");
});

test("a shared NZB file and a torrent file land in the upload list", async ({
  page,
}) => {
  await ready(page);
  await share(page, {}, [
    { name: "Show.S01E01.nzb", type: "application/x-nzb", body: "<nzb/>" },
    { name: "x.torrent", type: "application/x-bittorrent", body: "d8:" },
  ]);
  const dialog = page.getByRole("dialog", { name: "Add download" });
  await expect(
    dialog.getByRole("list", { name: "Files to add" }),
  ).toContainText("Show.S01E01.nzb");
  await expect(
    dialog.getByRole("list", { name: "Files to add" }),
  ).toContainText("x.torrent");
  await expect(dialog.getByText(/not supported yet/)).toHaveCount(0);
});

test("a shared magnet link is put in the URL field like any link", async ({
  page,
}) => {
  await ready(page);
  await share(page, { text: "magnet:?xt=urn:btih:0123456789abcdef" });
  const dialog = page.getByRole("dialog", { name: "Add download" });
  await expect(
    dialog.locator("textarea, input:not([type=file])").first(),
  ).toHaveValue("magnet:?xt=urn:btih:0123456789abcdef");
  await expect(dialog.getByText(/not supported yet/)).toHaveCount(0);
});

test("the iOS bookmarklet address opens Add download with the page address and no key", async ({
  page,
}) => {
  await mockApi(page);
  const addr = "https://idx.test/details/42?x=1";
  await page.goto(`/?add=${encodeURIComponent(addr)}#/add`);
  const dialog = page.getByRole("dialog", { name: "Add download" });
  await expect(
    dialog.locator("textarea, input:not([type=file])").first(),
  ).toHaveValue(addr);
  expect(page.url()).not.toContain("add=");
});
