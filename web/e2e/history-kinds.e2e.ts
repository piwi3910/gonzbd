import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { mockApi } from "./mock.ts";

// GONZBD-278: the details of a finished job show the fields of its own protocol. One job of each kind,
// finished or failed, opened in the history, with the axe audit. Set DESIGN_SHOTS to a directory to also
// save a screenshot per kind.

const GB = 1024 ** 3;

const base = (
  id: string,
  name: string,
  kind: string,
  over: Record<string, unknown> = {},
) => ({
  id,
  name,
  category: "tv",
  priority: 0,
  state: "completed",
  outcome: "completed",
  bytes: 3 * GB,
  created_at: "2026-05-01T09:00:00Z",
  updated_at: "2026-05-01T10:00:00Z",
  download_seconds: 540,
  postprocess_seconds: 12,
  output_path: `/downloads/complete/tv/${name}`,
  failure: null,
  reported_to: "Sonarr",
  cost: null,
  downloaded_bytes: 0,
  source_kind: kind,
  ...over,
});

const settings = (over: Record<string, unknown>) => ({
  output_dir: "tv",
  post_process: 3,
  has_password: false,
  source: { kind: "url", client: "sonarr" },
  nzb_hash: "",
  incomplete_dir: "",
  output_path: "",
  space_needed_bytes: 0,
  retries: 0,
  ...over,
});

const noFailure = { short_blocks: 0, missing_by_server: [] as unknown[] };

const KINDS = [
  {
    id: "hk-torrent",
    name: "Show.S01E01.2160p.torrent",
    kind: "torrent",
    over: {},
    detail: {
      torrent: {
        info_hash: "0123456789abcdef0123456789abcdef01234567",
        sequential: false,
        upload_limit: 0,
        max_peers: 0,
        files: [],
        seeding: {
          state: "done",
          reason: "ratio",
          uploaded_bytes: 5 * GB,
          size_bytes: 3 * GB,
          ratio: 1.67,
          seconds: 172800,
          started_at: "2026-05-01T10:00:00Z",
          ended_at: "2026-05-03T10:00:00Z",
          peers: 0,
          ratio_limit: 1.5,
          time_limit: 0,
        },
      },
    },
    shows: [
      "Uploaded",
      "5.0 GiB",
      "Ratio",
      "Seeding",
      /Stopped at the ratio limit/,
    ],
    hidden: ["Missing by server", "Downloaded from"],
  },
  {
    id: "hk-http",
    name: "ubuntu-26.04-desktop.iso",
    kind: "http",
    over: {},
    detail: {
      http: {
        url: "https://REDACTED@releases.example.org/ubuntu.iso",
        host: "releases.example.org",
        size: 6 * GB,
        resume: true,
        served_by: ["mirror.example.net"],
        retries: 2,
        mirrors: [
          {
            host: "old.example.org",
            url: "https://old.example.org/u.iso",
            priority: 2,
            state: "dropped",
            reason: "served a file that does not match its hashes",
          },
        ],
        checksum: {
          algorithm: "sha256",
          value:
            "9f3c1d2e4b5a69788796a5b4c3d2e1f0a41e0b7c8d9e6f5a4b3c2d1e0f9a8b7c",
          state: "verified",
        },
      },
    },
    shows: [
      "Downloaded from",
      "mirror.example.net",
      "Requests tried again",
      "Dropped mirrors",
      /· matches/,
    ],
    hidden: ["Uploaded", "Missing by server"],
  },
  {
    id: "hk-http-failed",
    name: "broken.iso",
    kind: "http",
    over: {
      state: "failed",
      outcome: "failed",
      output_path: "",
      failure: {
        stage: "verify",
        reason: "the sha256 checksum of the downloaded file does not match",
        code: "verify_failed",
        detail: {
          code: "download.checksum_mismatch",
          params: {},
          text: "The downloaded file does not match its checksum, so nothing was published",
        },
        ...noFailure,
      },
    },
    detail: {
      http: {
        url: "https://files.example.com/broken.iso",
        host: "files.example.com",
        size: 0,
        resume: null,
        retries: 0,
        checksum: {
          algorithm: "sha256",
          value: "cd".repeat(32),
          state: "mismatch",
        },
      },
    },
    shows: ["The checksum does not match", /does not match/, "Checksum"],
    hidden: ["Missing by server"],
  },
  {
    id: "hk-remote",
    name: "incoming-Show.S01E04",
    kind: "remote",
    over: {},
    detail: {
      remote: {
        source: "Seedbox",
        kind: "sftp",
        host: "seedbox.example.net",
        path: "incoming/Show.S01E04",
        delete_remote: true,
        files: 3,
        files_done: 3,
        bytes: 3 * GB,
        bytes_done: 3 * GB,
      },
    },
    shows: [
      "Seedbox · SFTP",
      "incoming/Show.S01E04",
      "Deleted once the output is published",
    ],
    hidden: ["Uploaded", "Downloaded from"],
  },
  {
    id: "hk-debrid",
    name: "Some.Show.S01E01.2160p",
    kind: "debrid",
    over: {
      state: "failed",
      outcome: "failed",
      output_path: "",
      failure: {
        stage: "download",
        reason: "the service reported an error",
        code: "failed",
        ...noFailure,
      },
    },
    detail: {
      debrid: {
        service: "realdebrid",
        service_label: "Real-Debrid",
        account: "Main account",
        input: "magnet",
        status: "ready",
        percent: 100,
        remote_deleted: false,
        files: [
          { name: "Some.Show.S01E01.2160p.mkv", size: 3 * GB, done: false },
        ],
        files_done: 0,
      },
    },
    shows: [
      "The debrid download failed",
      "Real-Debrid",
      "Main account",
      "Magnet link",
    ],
    hidden: ["Uploaded", "Missing by server"],
  },
];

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

for (const k of KINDS) {
  test(`history details / ${k.id} shows the fields of its protocol`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 1000 });
    await mockApi(page);
    const row = base(k.id, k.name, k.kind, k.over);
    await page.route(/\/api\/v1\/history(\?|$)/, (route) =>
      route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          total: 1,
          limit: 50,
          offset: 0,
          jobs: [row],
          kinds: ["nzb", "http", "torrent", "remote", "debrid"],
        }),
      }),
    );
    await page.route(`**/api/v1/jobs/${k.id}**`, (route) => {
      const path = new URL(route.request().url()).pathname;
      const body = path.endsWith("/logs")
        ? { job_id: k.id, output_path: "", stages: [] }
        : { job: row, transitions: [], detail: settings(k.detail) };
      return route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify(body),
      });
    });
    await page.goto("/#/history");
    await page.getByRole("button", { name: k.name, exact: true }).click();
    const dlg = page.getByRole("dialog", { name: k.name });
    await expect(dlg).toBeVisible();
    for (const text of k.shows)
      await expect(dlg.getByText(text).first()).toBeVisible();
    for (const gone of k.hidden)
      await expect(dlg.getByText(gone)).toHaveCount(0);
    await expect(dlg.getByText(/NZB|par2/i)).toHaveCount(0);
    const dir = process.env.DESIGN_SHOTS;
    // The mocked event stream ends at once, so the screen says it reconnects: not part of the picture.
    await page.evaluate(() => {
      for (const el of document.querySelectorAll("[role=alert],[role=status]"))
        if (el.textContent?.includes("Reconnecting to Gonzo")) el.remove();
    });
    if (dir)
      await page.screenshot({
        path: `${dir}/history-${k.id}.png`,
        fullPage: true,
      });
    await audit(page);
  });
}
