import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { startHoursApplied } from "./hours-mock.ts";
import {
  intakePaused,
  mockApi,
  queueJobs,
  servers as mockServers,
  type SessionKind,
} from "./mock.ts";

// The design shell and every design screen at the design's 1440 x 900 viewport,
// in both themes, with the same axe audit as a11y.e2e.ts. Set DESIGN_SHOTS to a
// directory to also save a screenshot of each page for visual comparison.

type Theme = "light" | "dark";

interface Screen {
  name: string;
  hash: string;
  /** Text that shows the screen has rendered. */
  ready: (p: Page) => Promise<void>;
}

const heading = (name: string) => async (p: Page) =>
  void (await expect(p.getByRole("heading", { name, level: 1 })).toBeVisible());

const addFiles = [
  "Agent.327.Operation.Barbershop.4K.nzb",
  "Spring.Blender.Studio.dup.nzb",
  "Podcast.Archive.S01E01.nzb",
  "bad.nzb",
].map((name) => ({
  name,
  mimeType: "application/x-nzb",
  buffer: Buffer.from("<nzb/>"),
}));

const screens: Screen[] = [
  {
    name: "dashboard",
    hash: "#/overview",
    ready: async (p) => {
      await heading("Overview")(p);
      await expect(
        p.getByRole("heading", { name: "Throughput" }),
      ).toBeVisible();
      await expect(
        p.getByText("Example.Show.S01E03.1080p.WEB-DL"),
      ).toBeVisible();
    },
  },
  {
    name: "queue",
    hash: "#/downloads",
    ready: async (p) => {
      await heading("Downloads")(p);
      // GONZBD-157: the Queue order card, the folder import and the drop zone of the artboard.
      await expect(
        p.getByRole("heading", { name: "Queue order" }),
      ).toBeVisible();
      await expect(p.getByLabel("New jobs go")).toHaveValue("priority");
      await expect(
        p.getByRole("checkbox", { name: /Start small jobs first/ }),
      ).toBeChecked();
      await expect(
        p.getByRole("button", { name: "Import NZB folder" }),
      ).toBeVisible();
      await expect(
        p.getByText("Drop files anywhere to open Add download"),
      ).toBeVisible();
      // GONZBD-203: doubtful and unlikely jobs carry the forecast badge, the first reason is
      // its accessible text and tooltip; the downloading job (no forecast) shows none.
      await expect(
        p.getByText(
          "Completion forecast: Doubtful. PAR2 covers 8 % but 12 % look missing",
        ),
      ).toBeAttached();
      await expect(
        p.getByText(
          "Completion forecast: Unlikely to complete. No PAR2 recovery data",
        ),
      ).toBeAttached();
      await expect(p.getByText(/^Completion forecast:/)).toHaveCount(2);
      await expect(
        p.locator('tr[data-job="3"] .gz-fc-q[title]'),
      ).toHaveAttribute("title", "PAR2 covers 8 % but 12 % look missing");
    },
  },
  {
    name: "job",
    hash: "#/job/1",
    ready: async (p) => {
      await expect(
        p.getByRole("heading", { name: "Article map" }),
      ).toBeVisible();
      await expect(p.getByRole("heading", { name: "Files" })).toBeVisible();
      // GONZBD-205: the files that can be played now, with the note for a container a browser may not play.
      await expect(p.getByRole("heading", { name: "Play" })).toBeVisible();
      await expect(
        p.getByText("sprite.fright.trailer.mp4", { exact: true }),
      ).toBeVisible();
      await expect(p.getByText(/may not play MKV/)).toBeVisible();
      await expect(
        p.getByText("sprite.fright.2160p.r00", { exact: true }),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Completion forecast" }),
      ).toBeVisible();
    },
  },
  {
    name: "job failed",
    hash: "#/job/9",
    ready: async (p) => {
      await expect(p.getByRole("heading", { name: "Details" })).toBeVisible();
      await expect(
        p.getByRole("button", { name: "Retry download" }),
      ).toBeVisible();
    },
  },
  {
    name: "add",
    hash: "#/add",
    ready: async (p) => {
      // The dialog of the AddNzb artboard: good files, a duplicate and a broken one.
      await expect(
        p.getByRole("dialog", { name: "Add download" }),
      ).toBeVisible();
      await p
        .getByTestId("dropzone")
        .getByLabel("Download files")
        .setInputFiles(addFiles);
      await expect(p.getByText("1 duplicate", { exact: true })).toBeVisible();
      await expect(p.getByText("Not an NZB", { exact: true })).toBeVisible();
      await expect(p.getByText(/Already downloaded 13:57/)).toBeVisible();
      // The sampled availability of the files that are real NZBs (GONZBD-158).
      await expect(p.getByText("Health 99.8%")).toBeVisible();
      // The completion forecast with its reasons, before adding (GONZBD-203).
      await expect(p.getByText("Likely to complete").first()).toBeVisible();
      // The queue behind the dialog also carries a doubtful badge now, so look in the dialog's list.
      await expect(
        p
          .getByRole("list", { name: "Files to add" })
          .getByText("Doubtful", { exact: true }),
      ).toBeVisible();
      await expect(
        p.getByText(
          "Posted 9 years ago; your servers have 61 % success at that age",
        ),
      ).toBeVisible();
    },
  },
  { name: "history", hash: "#/history", ready: heading("History") },
  {
    name: "servers",
    hash: "#/usenet",
    ready: async (p) => {
      await heading("Usenet")(p);
      await expect(
        p.getByRole("heading", { name: "Shared accounts" }),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Tuner decisions · Primary provider" }),
      ).toBeVisible();
      await expect(p.getByText("Healthy")).toBeVisible();
      await expect(p.getByText("Block quota · no reset")).toBeVisible();
      // The automatic ranking switch, off by default (GONZBD-204).
      await expect(
        p.getByRole("switch", {
          name: "Rank servers of the same priority by measured success",
        }),
      ).not.toBeChecked();
      await expect(
        p.getByRole("heading", { name: "Add server" }),
      ).toBeVisible();
    },
  },
  {
    name: "statistics",
    hash: "#/statistics",
    ready: async (p) => {
      await heading("Statistics")(p);
      await expect(
        p.getByRole("heading", { name: "When downloads run" }),
      ).toBeVisible();
      await expect(p.getByText("Charlie block").first()).toBeVisible();
      // The quota card of the artboard: the most expensive job and the block-use advice.
      await expect(p.getByText("most expensive job")).toBeVisible();
      await expect(p.getByText("Lower block use")).toBeVisible();
      await expect(
        p.getByText(/Raise Bravo US to 60 connections: 61%/),
      ).toBeVisible();
      // Provider contribution with the drop suggestion, and the forecast accuracy (GONZBD-204, GONZBD-203).
      await expect(
        p.getByRole("heading", { name: "Provider contribution" }),
      ).toBeVisible();
      await expect(
        p.getByText("Charlie block adds little in this range"),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Forecast accuracy" }),
      ).toBeVisible();
      await expect(
        p.getByText("90.0% of the likely jobs completed (18 of 20)."),
      ).toBeVisible();
    },
  },
  {
    name: "scheduler",
    hash: "#/scheduler",
    ready: async (p) => {
      await heading("Scheduler")(p);
      await expect(
        p.getByRole("grid", { name: "Effective week" }),
      ).toBeVisible();
      await expect(p.getByText(/^Now: /)).toBeVisible();
      // The Overrides card of the artboard: vacation mode off, a 50 GB threshold, worker priority on.
      await expect(p.getByRole("heading", { name: "Overrides" })).toBeVisible();
      await expect(
        p.getByRole("switch", { name: "Vacation mode" }),
      ).not.toBeChecked();
      await expect(p.getByLabel("Free space threshold")).toHaveValue("50 GB");
      await expect(
        p.getByRole("switch", { name: "Lower worker priority" }),
      ).toBeChecked();
      await p.getByRole("button", { name: "Edit Evenings" }).click();
      await expect(p.getByRole("dialog", { name: "Edit rule" })).toBeVisible();
      await expect(p.getByLabel("Speed limit")).toHaveValue("40 MiB/s");
    },
  },
  {
    name: "diagnostics",
    hash: "#/diagnostics",
    ready: async (p) => {
      await heading("Diagnostics")(p);
      await expect(
        p.getByText("Likely limit: provider throughput"),
      ).toBeVisible();
      await expect(p.getByRole("heading", { name: "Pipeline" })).toBeVisible();
      await expect(p.getByRole("heading", { name: "Benchmark" })).toBeVisible();
      await expect(p.getByText("Alpha EU").first()).toBeVisible();
    },
  },
  {
    name: "activity",
    hash: "#/activity",
    ready: async (p) => {
      await heading("Activity")(p);
      await expect(p.getByText("Incomplete volume at 88%")).toBeVisible();
      await expect(p.getByRole("heading", { name: "Raw logs" })).toBeVisible();
      await expect(p.getByText(/"msg":"server down"/)).toBeVisible();
    },
  },
  {
    name: "settings",
    // The default pane of v2 is General; the Sonarr and Radarr pane is the one this check reads.
    hash: "#/settings/arr",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "API access" }),
      ).toBeVisible();
      await expect(
        p.getByText("Sonarr v4.0.11", { exact: true }),
      ).toBeVisible();
      await expect(
        p.getByRole("switch", { name: "Report failures" }),
      ).toBeChecked();
      await expect(p.getByLabel("Path seen by the tool")).toHaveValue(
        "/data/usenet/complete",
      );
      await expect(p.getByRole("heading", { name: "Reset" })).toHaveCount(0);
      await expect(
        p.getByRole("heading", { name: "API keys per app" }),
      ).toBeVisible();
      // GONZBD-214: personal tokens under the per-app keys.
      await expect(
        p.getByRole("heading", { name: "Personal API tokens" }),
      ).toBeVisible();
      await expect(p.getByText("gzt_Ab3d…")).toBeVisible();
    },
  },
  {
    name: "settings storage",
    hash: "#/settings/storage",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "Edit category · movies" }),
      ).toBeVisible();
      await p.getByRole("button", { name: "Edit category software" }).click();
      await expect(
        p.getByRole("heading", { name: "Edit category · software" }),
      ).toBeVisible();
      await expect(p.getByText("amd64")).toBeVisible();
      await expect(p.getByText("50 MiB/s").first()).toBeVisible();
      await expect(p.getByText("Writable").first()).toBeVisible();
      await expect(p.getByLabel("Pause threshold")).toHaveValue("8%");
      await expect(
        p.getByRole("button", { name: "Save storage" }),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Health check before download" }),
      ).toBeVisible();
    },
  },
  {
    name: "settings post-processing",
    hash: "#/settings/pp",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(p.getByRole("heading", { name: "Unpacking" })).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Encrypted archives" }),
      ).toBeVisible();
      await expect(p.getByText(/2 passwords stored as a secret/)).toBeVisible();
      // The list itself is only shown on request.
      await expect(p.getByText("Summer2019")).toHaveCount(0);
      await p.getByRole("button", { name: "Show and edit" }).click();
      await expect(p.getByLabel("Passwords", { exact: true })).toHaveValue(
        "Summer2019\np4ssw0rd!",
      );
      await expect(p.getByLabel("Passwords tried per archive")).toHaveValue(
        "10",
      );
      await expect(
        p.getByRole("heading", { name: "Unwanted files" }),
      ).toBeVisible();
      await expect(p.getByLabel("Unwanted extension mode")).toHaveValue(
        "block",
      );
      await expect(p.getByText("bat", { exact: true })).toBeVisible();
      // GONZBD-235: the password list sources, with no password or address query in sight.
      await expect(
        p.getByRole("heading", { name: "Password list sources" }),
      ).toBeVisible();
      await expect(
        p.locator(".az-table__primary", { hasText: "Community list" }),
      ).toBeVisible();
      await expect(
        p.getByText("https://lists.example/passwords.txt?REDACTED"),
      ).toBeVisible();
      await expect(p.getByText("the file does not exist")).toBeVisible();
    },
  },
  {
    name: "settings backup",
    hash: "#/settings/backup",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(p.getByText("pre-upgrade-v0.9.0.tar.gz")).toBeVisible();
      await p
        .getByRole("button", { name: "Restore pre-import-sabnzbd.tar.gz" })
        .click();
      await expect(
        p.getByText("3 in backup · 4 now · Delta would be removed"),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Automatic backups" }),
      ).toBeVisible();
      await expect(p.getByLabel("Backup key for secrets")).toBeVisible();
      await expect(p.getByLabel("Backup folder", { exact: true })).toHaveValue(
        "/config/backups",
      );
      // GONZBD-161: every backup holds the secrets; there is no switch.
      await expect(
        p.getByRole("switch", { name: "Include secrets" }),
      ).toHaveCount(0);
      await expect(
        p.getByRole("button", { name: "Seal with a passphrase instead" }),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Backup key" }),
      ).toBeVisible();
      // GONZBD-213: the remote destinations with the result of the last upload.
      await expect(
        p.getByRole("heading", { name: "Remote destinations" }),
      ).toBeVisible();
      await expect(p.getByText("s3://gonzo-backups/kw")).toBeVisible();
      await expect(
        p.getByText("dial tcp 192.168.1.20:22: connect: no route to host"),
      ).toBeVisible();
    },
  },
  {
    name: "settings backup key",
    hash: "#/settings/backup",
    ready: async (p) => {
      await heading("Settings")(p);
      // Signed in is enough: the key is shown without a password prompt.
      await p.getByRole("button", { name: "Show backup key" }).click();
      await expect(p.getByRole("textbox", { name: "Backup key" })).toHaveValue(
        "ab".repeat(32),
      );
      await expect(p.getByText("Keep a copy somewhere else")).toBeVisible();
    },
  },
  {
    name: "settings general",
    hash: "#/settings/general",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(p.getByLabel("Time zone", { exact: true })).toHaveValue(
        "Europe/Brussels",
      );
      await expect(p.getByRole("heading", { name: "Reset" })).toBeVisible();
      await expect(
        p.getByRole("button", { name: "Reset statistics" }),
      ).toBeVisible();
    },
  },
  {
    name: "settings network",
    hash: "#/settings/network",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "Web requests proxy" }),
      ).toBeVisible();
      await expect(p.getByLabel("Web requests proxy")).toHaveValue(
        "http://bob:********@proxy.lan:3128",
      );
    },
  },
  {
    name: "settings appearance",
    hash: "#/settings/appearance",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(p.getByRole("radiogroup", { name: "Theme" })).toBeVisible();
      await expect(
        p.getByRole("radiogroup", { name: "Density" }),
      ).toBeVisible();
    },
  },
  {
    name: "settings about",
    hash: "#/settings/about",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(p.getByText("go1.27.2")).toBeVisible();
      await expect(p.getByText("Licences", { exact: true })).toHaveCount(0);
    },
  },
  {
    name: "settings downloads",
    hash: "#/settings/downloads",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "History retention" }),
      ).toBeVisible();
      // GONZBD-279: the protocols have pages of their own, so the pane no longer holds them.
      await expect(
        p.getByRole("heading", { name: "Remote sources" }),
      ).toHaveCount(0);
    },
  },
  {
    // GONZBD-226, GONZBD-279: the remote sources and their address.
    name: "remote sources page",
    hash: "#/remote-sources",
    ready: async (p) => {
      await heading("Remote sources")(p);
      await expect(
        p.getByText("sftp://seed.example.net:22/downloads"),
      ).toBeVisible();
    },
  },
  {
    // GONZBD-279, GONZBD-288: a protocol that is not set up says so on its page and on its tab.
    name: "bittorrent page not set up",
    hash: "#/bittorrent",
    ready: async (p) => {
      await heading("BitTorrent")(p);
      await expect(
        p.getByRole("heading", { name: "Set up BitTorrent" }),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Torrent network" }),
      ).toBeVisible();
      await expect(
        p.getByRole("button", { name: "qBittorrent API" }),
      ).toBeVisible();
      // GONZBD-288: the mark is on the tab, and the menu has the one Sources item.
      await expect(
        p.getByRole("tab", { name: /BitTorrent.*Not set up/ }),
      ).toBeVisible();
      const nav = p.getByRole("navigation", { name: "Primary" });
      await expect(nav.getByRole("link", { name: /^Sources/ })).toBeVisible();
      await expect(nav.getByRole("link", { name: "Usenet" })).toHaveCount(0);
    },
  },
  {
    name: "debrid page not set up",
    hash: "#/debrid",
    ready: async (p) => {
      await heading("Debrid")(p);
      await expect(
        p.getByRole("heading", { name: "Set up Debrid" }),
      ).toBeVisible();
    },
  },
  {
    name: "web sites page not set up",
    hash: "#/web-sites",
    ready: async (p) => {
      await heading("Web sites")(p);
      await expect(
        p.getByRole("heading", { name: "Set up Web sites" }),
      ).toBeVisible();
    },
  },
  {
    name: "settings remote source editor",
    hash: "#/remote-sources",
    ready: async (p) => {
      await heading("Remote sources")(p);
      await p.getByRole("button", { name: "Edit Seedbox" }).click();
      await expect(
        p.getByRole("heading", { name: "Edit remote source · Seedbox" }),
      ).toBeVisible();
      await p.getByRole("button", { name: "Test connection" }).click();
      await expect(p.getByText("The source can be reached.")).toBeVisible();
      await expect(
        p.getByRole("switch", { name: /Delete the remote copy once/ }),
      ).not.toBeChecked();
    },
  },
  {
    name: "settings watched folder",
    hash: "#/settings/watch",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(p.getByLabel("Watched folder", { exact: true })).toHaveValue(
        "/watch",
      );
    },
  },
  {
    name: "settings sorting",
    hash: "#/settings/sorting",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "Sorting", exact: true }),
      ).toBeVisible();
      await expect(
        p.locator(".az-table__primary", { hasText: "TV shows" }),
      ).toBeVisible();
      await expect(p.getByTestId("sort-path")).toBeVisible();
    },
  },
  {
    name: "search",
    hash: "#/discover",
    ready: async (p) => {
      await heading("Discover")(p);
      await expect(p.getByLabel("Search text")).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Search your indexers" }),
      ).toBeVisible();
    },
  },
  {
    // GONZBD-279, GONZBD-288: the Newznab indexers are on the Usenet tab of Sources; the old address leads there.
    name: "usenet indexers",
    hash: "#/settings/indexers",
    ready: async (p) => {
      await heading("Usenet")(p);
      await expect(p).toHaveURL(/#\/sources\/usenet$/);
      await expect(
        p.getByRole("heading", { name: "Indexers", exact: true }),
      ).toBeVisible();
      await expect(
        p.locator(".az-table__primary", { hasText: "Beta via Prowlarr" }),
      ).toBeVisible();
      await expect(p.getByText("50 per hour, 500 per day")).toBeVisible();
    },
  },
  {
    name: "settings plugins",
    hash: "#/settings/plugins",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "Plugins", exact: true }),
      ).toBeVisible();
      await expect(
        p.locator(".az-table__primary", { hasText: "Proper and repack first" }),
      ).toBeVisible();
      await expect(p.getByText("Signed by gonzo")).toBeVisible();
      await expect(p.getByText("Switched off")).toBeVisible();
    },
  },
  {
    name: "settings plugin detail",
    hash: "#/settings/plugins",
    ready: async (p) => {
      await heading("Settings")(p);
      await p
        .locator(".az-table__primary", { hasText: "Proper and repack first" })
        .click();
      const d = p.getByTestId("plugin-detail");
      await expect(d.getByTestId("plugin-stats")).toBeVisible();
      await expect(d.getByText("skipped job.added")).toBeVisible();
    },
  },
  {
    name: "settings plugin install approval",
    hash: "#/settings/plugins",
    ready: async (p) => {
      await heading("Settings")(p);
      await p.getByRole("button", { name: "Install plugin" }).click();
      const dlg = p.getByRole("dialog", { name: "Install a plugin" });
      await dlg.getByLabel("Plugin package").setInputFiles({
        name: "tagger.zip",
        mimeType: "application/zip",
        buffer: Buffer.from("PK"),
      });
      await dlg.getByRole("button", { name: "Check package" }).click();
      await expect(
        p.getByRole("dialog", { name: "Install Release tagger 1.0.0?" }),
      ).toBeVisible();
      await p.evaluate(() =>
        Promise.all(
          document
            .getAnimations()
            .filter(
              (x) => x.effect?.getComputedTiming().iterations !== Infinity,
            )
            .map((x) => x.finished.catch(() => undefined)),
        ),
      );
    },
  },
  {
    name: "settings plugin update approval",
    hash: "#/settings/plugins",
    ready: async (p) => {
      await heading("Settings")(p);
      await p
        .locator(".az-table__primary", { hasText: "Proper and repack first" })
        .click();
      await p.getByRole("button", { name: "Update", exact: true }).click();
      await expect(
        p.getByRole("dialog", {
          name: "Update Proper and repack first from 1.2.0 to 2.0.0?",
        }),
      ).toBeVisible();
      await p.evaluate(() =>
        Promise.all(
          document
            .getAnimations()
            .filter(
              (x) => x.effect?.getComputedTiming().iterations !== Infinity,
            )
            .map((x) => x.finished.catch(() => undefined)),
        ),
      );
    },
  },
  {
    name: "settings rss feeds",
    hash: "#/settings/rss",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "RSS feeds", exact: true }),
      ).toBeVisible();
      await expect(
        p.locator(".az-table__primary", { hasText: "Indexer TV" }),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Rules · Indexer TV" }),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Taken items" }),
      ).toBeVisible();
    },
  },
  {
    name: "settings users",
    hash: "#/settings/users",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "API keys per app" }),
      ).toHaveCount(0);
      await expect(
        p.getByRole("heading", { name: "Your sign-in" }),
      ).toBeVisible();
      await expect(p.getByText("Claude desktop browser")).toBeVisible();
    },
  },
  {
    name: "settings webhooks",
    hash: "#/settings/webhooks",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "3rd-party integrations", exact: true }),
      ).toBeVisible();
      await expect(
        p.locator(".az-table__primary", { hasText: "Sonarr shows" }),
      ).toBeVisible();
      // GONZBD-211: the delivery history of every run; the app and metrics have their own panes.
      await expect(
        p.getByRole("table", { name: "Integration runs" }),
      ).toBeVisible();
      await expect(
        p.getByRole("heading", { name: "Phone and desktop app" }),
      ).toHaveCount(0);
      await p
        .getByRole("button", { name: "Edit Jellyfin library scan" })
        .click();
      await expect(
        p.getByRole("heading", {
          name: "Edit Jellyfin · Jellyfin library scan",
        }),
      ).toBeVisible();
    },
  },
  {
    name: "settings app",
    hash: "#/settings/app",
    ready: async (p) => {
      await heading("Settings")(p);
      await expect(
        p.getByRole("heading", { name: "Phone and desktop app" }),
      ).toBeVisible();
      await expect(p.getByRole("heading", { name: "Webhooks" })).toHaveCount(0);
    },
  },
  {
    name: "settings metrics",
    hash: "#/settings/metrics",
    ready: async (p) => {
      await heading("Settings")(p);
      // GONZBD-150: the Metrics section, on its own pane.
      await expect(
        p.getByRole("heading", { name: "Metrics", exact: true }),
      ).toBeVisible();
      await expect(p.getByLabel("Grafana address")).toHaveValue(
        "https://grafana.lan/d/gonzo",
      );
      await expect(
        p.getByRole("link", { name: /Get dashboard JSON/ }),
      ).toBeVisible();
    },
  },
  {
    name: "settings notifications log",
    hash: "#/settings/notifications",
    ready: async (p) => {
      await heading("Settings")(p);
      // GONZBD-207: the notification log with its attempts and filters.
      const log = p.getByRole("list", { name: "Notification log" });
      await expect(log).toBeVisible();
      await expect(
        log.getByText("Elephants.Dream.Restored.1080p"),
      ).toBeVisible();
      await expect(
        log.getByText("No channel was subscribed to this event."),
      ).toBeVisible();
      await expect(p.getByText("Skipped: quiet hours")).toBeVisible();
      await expect(
        p.getByRole("button", { name: "Re-send to Webhook" }),
      ).toBeVisible();
    },
  },
  {
    name: "import",
    hash: "#/import",
    ready: async (p) => {
      await heading("Import from SABnzbd")(p);
      await p.getByLabel("SABnzbd config file (sabnzbd.ini)").setInputFiles({
        name: "sabnzbd.ini",
        mimeType: "text/plain",
        buffer: Buffer.from("[misc]\n"),
      });
      await p.getByRole("button", { name: "Preview import" }).click();
      await expect(p.getByText("news.alpha.example:563")).toBeVisible();
      await expect(p.getByText("Matches Bravo US")).toBeVisible();
      await expect(p.getByText("Not mapped")).toBeVisible();
      await expect(p.getByText("Post-processing scripts (3)")).toBeVisible();
      // GONZBD-190: the RSS feeds of the file, addresses redacted.
      await expect(
        p.getByRole("table", { name: "RSS feeds in the file" }),
      ).toBeVisible();
      await expect(p.getByText(/apikey=REDACTED/)).toBeVisible();
    },
  },
  { name: "api", hash: "#/api", ready: heading("API and keys") },
  {
    name: "customize",
    hash: "#/customize",
    // Edit mode of the live dashboard.
    ready: async (p) =>
      void (await expect(
        p.getByRole("button", { name: "Done" }),
      ).toBeVisible()),
  },
  { name: "states", hash: "#/states", ready: heading("States") },
];

async function audit(page: Page) {
  // Entrance animations (palette, dialogs) skew colour contrast while they run.
  await page.evaluate(() =>
    Promise.all(
      document
        .getAnimations()
        .filter((a) => a.effect?.getComputedTiming().iterations !== Infinity)
        .map((a) => a.finished.catch(() => undefined)),
    ),
  );
  const results = await new AxeBuilder({ page }).analyze();
  const bad = results.violations.filter(
    (v) => v.impact === "serious" || v.impact === "critical",
  );
  expect(
    bad.map((v) => ({
      id: v.id,
      impact: v.impact,
      nodes: v.nodes.map((n) => n.target.join(" ")),
    })),
  ).toEqual([]);
  const overflow = await page.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    inner: window.innerWidth,
  }));
  expect(overflow.scroll).toBeLessThanOrEqual(overflow.inner);
}

async function shot(page: Page, name: string, theme: Theme) {
  const dir = process.env.DESIGN_SHOTS;
  if (dir)
    await page.screenshot({
      path: `${dir}/${name.replace(/\s+/g, "-")}-${theme}.png`,
      fullPage: true,
    });
}

/** Ticks a row's checkbox through its label: the input itself is visually hidden. */
async function pick(page: Page, name: string) {
  await page
    .locator("label.az-check")
    .filter({ has: page.getByLabel(`Select ${name}`) })
    .click();
}

async function open(
  page: Page,
  theme: Theme,
  hash: string,
  kind: SessionKind = "authenticated",
) {
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzo.theme", t),
    theme,
  );
  const writes = await mockApi(page, kind);
  await page.goto("/" + hash);
  return writes;
}

for (const s of screens) {
  for (const theme of ["dark", "light"] as Theme[]) {
    test(`${s.name} / ${theme} / 1440px renders in the shell and has no serious axe violations`, async ({
      page,
    }) => {
      // A screen without a route, a broken shell landmark, or a contrast bug in either theme fails here.
      await open(page, theme, s.hash);
      await s.ready(page);
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await expect(
        page.getByRole("navigation", { name: "Primary" }),
      ).toBeVisible();
      await expect(page.getByRole("banner")).toBeVisible();
      await expect(
        page.getByRole("button", { name: "Pause all" }),
      ).toBeVisible();
      await expect(page.getByText("1 of 2 servers up")).toBeVisible();
      // GONZBD-280: a line for every protocol in use; the ones in trouble link to their page.
      const health = page.getByRole("list", { name: "Protocol health" });
      await expect(health.getByRole("listitem")).toHaveCount(5);
      await expect(
        health.getByRole("link", { name: /BitTorrent: network down/ }),
      ).toHaveAttribute("href", "#/sources/bittorrent");
      await expect(
        health.getByRole("link", { name: /Debrid: 1 of 2 valid/ }),
      ).toHaveAttribute("href", "#/sources/debrid");
      await expect(
        health.getByText("Remote sources: 1 of 1 reachable"),
      ).toBeVisible();
      await expect(health.getByText("Web sites: 3")).toBeVisible();
      // The top bar shows Gonzo's CPU and memory next to the speed.
      const status = page.getByRole("group", { name: "Download status" });
      await expect(status.getByText("CPU 23%")).toBeVisible();
      await expect(status.getByText("RAM 381 MiB")).toBeVisible();
      await audit(page);
      await shot(page, s.name, theme);
    });
  }
}

test("top bar / the CPU and memory readouts open Diagnostics and follow the preference", async ({
  page,
}) => {
  // A readout that does not link to Diagnostics, or ignores the Appearance switch, fails here.
  await open(page, "dark", "#/downloads");
  const status = page.getByRole("group", { name: "Download status" });
  await expect(status.getByText("CPU 23%")).toBeVisible();
  await expect(status.getByRole("link", { name: /CPU/ })).toHaveAttribute(
    "title",
    /Cores available: 4\.0/,
  );
  await status.getByRole("link", { name: /RAM/ }).click();
  await expect(page).toHaveURL(/#\/diagnostics$/);
  await page.goto("/#/settings/appearance");
  await expect(
    page.getByRole("switch", { name: "Show CPU and memory in the top bar" }),
  ).toBeChecked();
  await page
    .locator("label.az-check--switch")
    .filter({
      has: page.getByRole("switch", {
        name: "Show CPU and memory in the top bar",
      }),
    })
    .click();
  await page.getByRole("button", { name: "Save appearance" }).click();
  await expect(page.getByText("Appearance saved")).toBeVisible();
  await expect(status.getByText("CPU 23%")).toBeHidden();
  await expect(status.getByText(/^RAM /)).toBeHidden();
});

for (const theme of ["dark", "light"] as Theme[]) {
  test(`job / ${theme} / 390px shows the phone layout and is axe clean`, async ({
    page,
  }) => {
    // The compact job screen of the MobileJob artboard: no desktop cards, the same actions.
    await page.setViewportSize({ width: 390, height: 1100 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/job/1");
    await expect(
      page.getByRole("heading", {
        name: "Example.Show.S01E01.1080p.WEB-DL",
        level: 1,
      }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Article map" }),
    ).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Priority" })).toBeVisible();
    await expect(page.getByText("Bytes by server")).toBeVisible();
    await audit(page);
    await shot(page, "job-mobile", theme);
  });

  test(`command palette / ${theme} opens with Ctrl+K and is axe clean`, async ({
    page,
  }) => {
    // The palette missing its dialog role, labels or contrast fails here.
    await open(page, theme, "#/overview");
    await expect(
      page.getByRole("heading", { name: "Overview", level: 1 }),
    ).toBeVisible();
    await page.keyboard.press("Control+k");
    const dlg = page.getByRole("dialog", { name: "Command palette" });
    await expect(dlg).toBeVisible();
    await dlg.getByRole("textbox").fill("pa");
    await expect(dlg.getByRole("option").first()).toBeVisible();
    await audit(page);
    await shot(page, "command-palette", theme);
  });

  test(`shortcuts sheet / ${theme} opens with ? and is axe clean`, async ({
    page,
  }) => {
    // The sheet not opening on "?" or failing contrast fails here.
    await open(page, theme, "#/overview");
    await expect(
      page.getByRole("heading", { name: "Overview", level: 1 }),
    ).toBeVisible();
    await page.keyboard.press("Shift+?");
    await expect(
      page.getByRole("dialog", { name: "Keyboard shortcuts" }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "shortcuts", theme);
  });
}

for (const theme of ["dark", "light"] as Theme[]) {
  test(`queue / ${theme} selection bar, pause menu and the force-start refusal are axe clean`, async ({
    page,
  }) => {
    // A bulk bar, menu or toast with a contrast or role bug fails here; so does a 409 reason that never shows.
    await open(page, theme, "#/downloads");
    await expect(page.getByRole("table")).toBeVisible();
    await pick(page, "Example.Show.S01E01.1080p.WEB-DL");
    await pick(page, "Example.Show.S01E03.1080p.WEB-DL");
    await expect(
      page.getByRole("toolbar", { name: "Actions for the selected jobs" }),
    ).toBeVisible();
    await page
      .getByRole("button", {
        name: "Force start Example.Show.S01E04.1080p.WEB-DL",
      })
      .click();
    await expect(
      page.getByText("Example.Show.S01E04.1080p.WEB-DL cannot be forced"),
    ).toBeVisible();
    await expect(page.getByText(/too little free disk space/)).toBeVisible();
    await page
      .getByRole("button", { name: "Pause", exact: true })
      .first()
      .click();
    await expect(
      page.getByRole("menuitem", { name: /15 minutes/ }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "queue-selection", theme);
  });

  test(`queue / ${theme} compact density and an empty filter are axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/downloads");
    await expect(page.getByRole("table")).toBeVisible();
    await page.getByRole("radio", { name: "Compact" }).click();
    await page.getByRole("tab", { name: /Paused/ }).click();
    await page.getByLabel("Search queue").fill("no such job");
    await expect(page.getByText("No jobs match these filters.")).toBeVisible();
    await audit(page);
  });

  test(`history / ${theme} failure details, selection bar and the remove dialog are axe clean`, async ({
    page,
  }) => {
    // A drawer, meter, bulk bar or dialog with a contrast or role bug fails here; so does a missing per-server breakdown.
    await open(page, theme, "#/history");
    await expect(
      page.getByRole("table", { name: "Finished jobs" }),
    ).toBeVisible();
    await expect(page.getByText("1,261")).toBeVisible();
    await page
      .getByRole("button", { name: "Another.Show.S02E05.720p", exact: true })
      .click();
    const dlg = page.getByRole("dialog", { name: "Another.Show.S02E05.720p" });
    await expect(dlg.getByText("Not enough repair data")).toBeVisible();
    // GONZBD-206: the precise reason, worded from its code and parameters.
    await expect(
      dlg.getByText(
        /1,214 blocks are damaged or missing, but only 1,000 recovery blocks exist\./,
      ),
    ).toBeVisible();
    await expect(dlg.getByText("repair.insufficient")).toBeVisible();
    await expect(dlg.getByText("Missing by server")).toBeVisible();
    await expect(dlg.getByText("3.4% missing")).toBeVisible();
    // What the failed job downloaded and left behind (GONZBD-158).
    await expect(dlg.getByText("8.6 of 8.8 GiB")).toBeVisible();
    await expect(
      dlg.getByText("/downloads/incomplete/job_01JF8PN2B9QX"),
    ).toBeVisible();
    await shot(page, "history-failure", theme);
    await page.keyboard.press("Escape");
    // The failure reason filter narrows the list to the jobs recorded with it.
    await page.getByLabel("Failure reason").selectOption("repair_insufficient");
    await expect(
      page.getByRole("button", {
        name: "Finished.Movie.2025.2160p",
        exact: true,
      }),
    ).toHaveCount(0);
    await shot(page, "history-filter-code", theme);
    await audit(page);
    await page.getByLabel("Failure reason").selectOption("");
    await expect(
      page.getByRole("button", {
        name: "Finished.Movie.2025.2160p",
        exact: true,
      }),
    ).toBeVisible();
    await pick(page, "Another.Show.S02E05.720p");
    await pick(page, "Finished.Movie.2025.2160p");
    await expect(
      page.getByRole("toolbar", { name: "Actions for the selected jobs" }),
    ).toBeVisible();
    await audit(page);
    await page
      .getByRole("button", { name: "Remove from history" })
      .first()
      .click();
    const confirm = page.getByRole("dialog", {
      name: "Remove 2 jobs from history?",
    });
    await expect(
      confirm.getByLabel(/Also delete the files on disk/),
    ).not.toBeChecked();
    await audit(page);
    await shot(page, "history-remove", theme);
    await confirm.getByRole("button", { name: "Remove from history" }).click();
    await expect(page.getByText(/Removed 2 jobs from history/)).toBeVisible();
  });

  test(`history / ${theme} a job nobody imported is badged, filtered and explained, axe clean`, async ({
    page,
  }) => {
    // GONZBD-261: the badge with the size, the Import status filter and the drawer warning.
    await open(page, theme, "#/history");
    const table = page.getByRole("table", { name: "Finished jobs" });
    await expect(table).toBeVisible();
    await expect(table.getByText(/Not imported · /)).toBeVisible();
    await shot(page, "history-not-imported", theme);
    await audit(page);
    await page.getByLabel("Import status").selectOption("not_imported");
    await expect(
      page.getByRole("button", {
        name: "Another.Show.S02E05.720p",
        exact: true,
      }),
    ).toHaveCount(0);
    await page
      .getByRole("button", {
        name: "Finished.Movie.2025.2160p",
        exact: true,
      })
      .click();
    const dlg = page.getByRole("dialog", { name: "Finished.Movie.2025.2160p" });
    await expect(dlg.getByText(/no app picked it up/)).toBeVisible();
    await expect(
      dlg.getByRole("button", { name: "Delete files" }),
    ).toBeVisible();
    await shot(page, "history-not-imported-details", theme);
    await audit(page);
  });

  test(`history / ${theme} J and K move, X selects and Space opens the details, and the retention card keeps failed jobs`, async ({
    page,
  }) => {
    // The row keys of GONZBD-158 and the keep-failed switch of the Retention card.
    await open(page, theme, "#/history");
    await expect(
      page.getByRole("table", { name: "Finished jobs" }),
    ).toBeVisible();
    await page.keyboard.press("j");
    await page.keyboard.press("j");
    await expect(page.locator("tr.gz-cursor")).toContainText(
      "Another.Show.S02E05.720p",
    );
    await page.keyboard.press("x");
    await expect(
      page.getByRole("toolbar", { name: "Actions for the selected jobs" }),
    ).toBeVisible();
    await page.keyboard.press("k");
    await expect(page.locator("tr.gz-cursor")).toContainText(
      "Finished.Movie.2025.2160p",
    );
    await page.keyboard.press("j");
    await page.keyboard.press(" ");
    await expect(
      page.getByRole("dialog", { name: "Another.Show.S02E05.720p" }),
    ).toBeVisible();
    await expect(
      page.getByRole("switch", { name: "Keep failed jobs until handled" }),
    ).toBeChecked();
    await shot(page, "history-keys", theme);
    await audit(page);
  });

  test(`history / ${theme} mark as completed asks first, and the archive view lists old jobs and is axe clean`, async ({
    page,
  }) => {
    // GONZBD-189: the confirmation names what a mark does; the archive view is searchable, has no date range and sends archived=true.
    const writes = await open(page, theme, "#/history");
    await expect(
      page.getByRole("table", { name: "Finished jobs" }),
    ).toBeVisible();
    await page
      .getByRole("button", { name: "Another.Show.S02E05.720p", exact: true })
      .click();
    await page
      .getByRole("dialog", { name: "Another.Show.S02E05.720p" })
      .getByRole("button", { name: "Mark as completed" })
      .click();
    const ask = page.getByRole("dialog", {
      name: "Mark this failed job as completed?",
    });
    await expect(ask.getByText(/stay where they are/)).toBeVisible();
    await shot(page, "history-mark-completed", theme);
    await audit(page);
    await ask.getByRole("button", { name: "Mark as completed" }).click();
    await expect(page.getByText("1 job marked as completed")).toBeVisible();
    const mark = writes.find((w) => w.path === "/api/v1/jobs/bulk")!;
    expect(JSON.parse(mark.body ?? "{}").action).toBe("mark_completed");

    await page.getByRole("radio", { name: "Archive" }).click();
    await expect(
      page.getByRole("button", { name: "Old.Show.S01E01.1080p", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Finished.Movie.2025.2160p" }),
    ).toHaveCount(0);
    await expect(page.getByText(/2 archived jobs/)).toBeVisible();
    await shot(page, "history-archive", theme);
    await audit(page);
    await page.getByLabel("Search the archive").fill("film");
    await expect(
      page.getByRole("button", { name: "Old.Show.S01E01.1080p" }),
    ).toHaveCount(0);
    await expect(
      page.getByRole("button", { name: "Old.Film.2019.720p", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByRole("combobox", { name: "Archive after" }),
    ).toHaveValue("30");
    await expect(
      page.getByRole("switch", { name: "Keep deleted jobs in the archive" }),
    ).toBeChecked();
    await audit(page);
  });

  test(`bell / ${theme} panel lists the latest entries and is axe clean`, async ({
    page,
  }) => {
    // A panel with a contrast or role bug, or a bell that lost its unread count, fails here.
    await open(page, theme, "#/overview");
    const bell = page.getByRole("button", { name: "Notifications, 2 unread" });
    await expect(bell).toBeVisible();
    await bell.click();
    const panel = page.getByRole("region", { name: "Latest activity" });
    await expect(
      panel.getByText("Elephants.Dream.Restored.1080p failed"),
    ).toBeVisible();
    await audit(page);
    await shot(page, "bell", theme);
  });

  test(`login / ${theme} offers the passkey, asks for the two-factor code and is axe clean`, async ({
    page,
  }) => {
    // A card that lost its passkey button, or a code step with a contrast bug, fails here.
    await open(page, theme, "", "signedOut");
    await expect(
      page.getByRole("heading", { name: "Sign in to Gonzo" }),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Sign in with a passkey" }),
    ).toBeVisible();
    await expect(page.getByText("gonzod reset-password")).toBeVisible();
    await audit(page);
    await shot(page, "login", theme);
  });

  test(`settings users / ${theme} dialogs, the one-time key and the viewer view are axe clean`, async ({
    page,
  }) => {
    // A dialog with a missing label, or a key that is not shown at creation, fails here.
    await open(page, theme, "#/settings/users");
    await expect(page.getByLabel("Idle timeout")).toBeEnabled();
    await page.getByLabel("Idle timeout").selectOption("never");
    await expect(page.getByText("Idle timeout saved")).toBeVisible();
    await page.getByRole("button", { name: "Invite user" }).click();
    const invite = page.getByRole("dialog", { name: "Invite user" });
    await expect(invite.getByLabel("Initial password")).toBeVisible();
    await audit(page);
    await shot(page, "users-invite", theme);
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "Edit Lhams" }).click();
    await expect(
      page
        .getByRole("dialog", { name: "Edit Lhams" })
        .getByLabel(/Reset two-factor/),
    ).toBeVisible();
    await audit(page);
    await page.keyboard.press("Escape");
    await open(page, theme, "#/settings/integrations");
    await page.getByRole("button", { name: "New key" }).click();
    const make = page.getByRole("dialog", { name: "New key" });
    await make.getByLabel("App").fill("Sonarr");
    await make.getByRole("button", { name: "Create key" }).click();
    const shown = page.getByRole("dialog", { name: "Key for Sonarr" });
    await expect(shown.getByLabel("API key")).toHaveValue(
      "mock-new-key-shown-once",
    );
    await audit(page);
    await shot(page, "users-key-shown", theme);
    await shown.getByRole("button", { name: "Done" }).click();
    await open(page, theme, "#/settings/users");
    await page
      .locator("label.az-check")
      .filter({ has: page.getByRole("switch", { name: "Two-factor" }) })
      .click();
    await expect(
      page.getByRole("dialog", { name: "Turn off two-factor?" }),
    ).toBeVisible();
    await audit(page);
    await page.keyboard.press("Escape");
  });

  test(`settings integrations / ${theme} personal API tokens: the list, the new dialog, the shown-once token and everyone's list are axe clean`, async ({
    page,
  }) => {
    // A token list without its prefix and last use, a secret that is not shown at creation (or shown again), or a dialog that fails axe fails here.
    const writes = await open(page, theme, "#/settings/integrations");
    const box = page.locator("section").filter({
      has: page.getByRole("heading", { name: "Personal API tokens" }),
    });
    await expect(box.getByText("gzt_Ab3d…")).toBeVisible();
    await expect(box.getByText("10.0.4.9", { exact: false })).toBeVisible();
    await expect(box.getByText("expired")).toBeVisible();
    await audit(page);
    await shot(page, "api-tokens", theme);
    await box.getByRole("button", { name: "New token" }).click();
    const make = page.getByRole("dialog", { name: "New token" });
    await make.getByLabel("Name").fill("new script");
    await make.getByLabel("Can").selectOption("write");
    await audit(page);
    await shot(page, "api-tokens-new", theme);
    await make.getByRole("button", { name: "Create token" }).click();
    const shown = page.getByRole("dialog", { name: "Token new script" });
    await expect(shown.getByLabel("API token")).toHaveValue(
      "gzt_mock-token-shown-once-0123456789abcdefghij",
    );
    await expect(shown.getByLabel("Try it")).toHaveValue(
      /Authorization: Bearer gzt_mock-token-shown-once/,
    );
    await audit(page);
    await shot(page, "api-tokens-shown", theme);
    await shown.getByRole("button", { name: "Done" }).click();
    await expect(page.getByLabel("API token", { exact: true })).toHaveCount(0);
    expect(
      writes.some(
        (w) =>
          w.method === "POST" &&
          w.path === "/api/v1/me/tokens" &&
          /"scope":"write"/.test(w.body ?? ""),
      ),
    ).toBe(true);
    await box
      .locator("label.az-check")
      .filter({ has: page.getByRole("switch", { name: "Everyone's tokens" }) })
      .click();
    await expect(box.getByRole("cell", { name: "Lhams" })).toBeVisible();
    await audit(page);
    await shot(page, "api-tokens-everyone", theme);
    await box.getByRole("button", { name: "Revoke wall display" }).click();
    await expect(
      page.getByRole("dialog", { name: "Revoke wall display?" }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "api-tokens-revoke", theme);
  });

  test(`settings integrations / ${theme} the MCP server switch, its address and client configurations are axe clean`, async ({
    page,
  }) => {
    // A switch that does not turn the endpoint on, a configuration without its Bearer header, or a section that fails axe fails here.
    const writes = await open(page, theme, "#/settings/integrations");
    const box = page.locator("section").filter({
      has: page.getByRole("heading", { name: "MCP server" }),
    });
    await expect(box.getByTestId("mcp-url")).toHaveCount(0);
    await audit(page);
    await box
      .locator("label.az-check")
      .filter({
        has: page.getByRole("switch", { name: "Enable the MCP server" }),
      })
      .click();
    await expect(box.getByTestId("mcp-url")).toContainText("/mcp");
    await expect(
      box.getByText("Bearer YOUR_KEY_OR_TOKEN").first(),
    ).toBeVisible();
    await expect(box.getByText("mcpServers").first()).toBeVisible();
    await audit(page);
    await shot(page, "mcp-server", theme);
    expect(
      writes.some(
        (w) =>
          w.method === "PUT" &&
          w.path === "/api/v1/settings/mcp" &&
          /"enabled":true/.test(w.body ?? ""),
      ),
    ).toBe(true);
  });

  test(`settings integrations / ${theme} the qBittorrent API rows sit in the API section, key only and axe clean`, async ({
    page,
  }) => {
    // GONZBD-290: no section of its own and no sign-in form; the switch still saves; axe is clean.
    const writes = await open(page, theme, "#/settings/integrations");
    await expect(
      page.getByRole("heading", { name: "qBittorrent-compatible API" }),
    ).toHaveCount(0);
    const box = page.locator("section").filter({
      has: page.getByTestId("qbit-address"),
    });
    await expect(box.getByTestId("qbit-address")).toBeVisible();
    await expect(
      box.getByRole("heading", { name: "API access" }),
    ).toBeVisible();
    await expect(
      box.getByText(/User name: anything\. Password: an API key/),
    ).toBeVisible();
    await expect(box.getByLabel("User name")).toHaveCount(0);
    await expect(box.getByRole("button", { name: "Save sign-in" })).toHaveCount(
      0,
    );
    await expect(
      box.getByRole("button", { name: "Copy Full API key" }),
    ).toBeVisible();
    await shot(page, "settings-api-qbittorrent", theme);
    await audit(page);
    await box
      .locator("label.az-check")
      .filter({
        has: page.getByRole("switch", {
          name: "Enable the qBittorrent-compatible API",
        }),
      })
      .click();
    await expect(box.getByTestId("qbit-address")).toHaveCount(0);
    await audit(page);
    expect(
      writes.some(
        (w) =>
          w.method === "PUT" &&
          w.path === "/api/v1/settings/qbittorrent" &&
          /"enabled":false/.test(w.body ?? ""),
      ),
    ).toBe(true);
  });

  test(`settings integrations / ${theme} a viewer makes read tokens only`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/integrations", "viewer");
    const box = page.locator("section").filter({
      has: page.getByRole("heading", { name: "Personal API tokens" }),
    });
    await expect(
      box.getByRole("switch", { name: "Everyone's tokens" }),
    ).toHaveCount(0);
    await box.getByRole("button", { name: "New token" }).click();
    const make = page.getByRole("dialog", { name: "New token" });
    await expect(make.getByLabel("Can").locator("option")).toHaveCount(1);
    await audit(page);
  });

  test(`settings general / ${theme} the time zone picker, its clock and the host switch are axe clean`, async ({
    page,
  }) => {
    // A picker without a label, an unreadable list or clock, or a host switch that leaves the picker editable fails here.
    await open(page, theme, "#/settings/general");
    const zone = page.getByLabel("Time zone", { exact: true });
    await expect(zone).toHaveValue("Europe/Brussels");
    await expect(page.getByRole("timer")).toContainText(/\d\d:\d\d:\d\d/);
    await zone.click();
    await zone.fill("tokyo");
    const choices = page.getByRole("listbox", { name: /Time zone choices/ });
    await expect(choices.getByRole("option")).toHaveCount(1);
    await choices.getByRole("option", { name: "Asia/Tokyo" }).click();
    await expect(zone).toHaveValue("Asia/Tokyo");
    await zone.click();
    await expect(page.getByRole("listbox")).toBeVisible();
    await audit(page);
    await shot(page, "settings-general-picker", theme);
    await page.keyboard.press("Escape");
    await page
      .locator("label.az-check")
      .filter({
        has: page.getByRole("switch", {
          name: "Use the container's host time zone",
        }),
      })
      .click();
    await expect(zone).toBeDisabled();
    await expect(zone).toHaveValue("America/New_York");
    await audit(page);
    await shot(page, "settings-general-host", theme);
    await page.getByRole("button", { name: "Save general settings" }).click();
    await expect(page.getByText("General settings saved")).toBeVisible();
  });

  test(`settings users / ${theme} a viewer sees only their own sign-in`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/users", "viewer");
    await expect(
      page.getByRole("heading", { name: "Your sign-in" }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "API keys per app" }),
    ).toHaveCount(0);
    await expect(page.getByText("Viewer", { exact: true })).toBeVisible();
    await expect(page.getByLabel("Idle timeout")).toBeDisabled();
    await audit(page);
  });

  test(`settings users / ${theme} the kiosk row, its one-time link and rotate are axe clean`, async ({
    page,
  }) => {
    // A kiosk that is not listed as Token only, or a link that is not shown at creation, fails here.
    await open(page, theme, "#/settings/users");
    const row = page.getByRole("row", { name: /Kiosk/ });
    await expect(row.getByText("Token only")).toBeVisible();
    await expect(row.getByText("Viewer", { exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Invite user" }).click();
    const invite = page.getByRole("dialog", { name: "Invite user" });
    await invite.getByLabel("Username").fill("Lobby");
    await invite.getByLabel("Sign-in").selectOption("token");
    await expect(invite.getByLabel("Initial password")).toHaveCount(0);
    await expect(invite.getByLabel("Role")).toBeDisabled();
    await audit(page);
    await shot(page, "users-kiosk-create", theme);
    await invite.getByRole("button", { name: "Create kiosk" }).click();
    const shown = page.getByRole("dialog", { name: "Sign-in link for Kiosk" });
    await expect(shown.getByLabel("Sign-in link")).toHaveValue(
      /\/login\?token=3\.mock-kiosk-token-shown-once$/,
    );
    await audit(page);
    await shot(page, "users-kiosk-link", theme);
    await shown.getByRole("button", { name: "Done" }).click();
    await page.getByRole("button", { name: "More for Kiosk" }).click();
    await page.getByRole("menuitem", { name: "Rotate token" }).click();
    await expect(
      page.getByRole("dialog", { name: "Rotate the token of Kiosk?" }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "users-kiosk-rotate", theme);
  });

  test(`settings / ${theme} notification channel editor is axe clean and sends the secret masked`, async ({
    page,
  }) => {
    // An editor that drops its labels, or sends a stored secret back in clear, fails here.
    await open(page, theme, "#/settings/notifications");
    await page.getByRole("button", { name: "Configure Webhook" }).click();
    const dlg = page.getByRole("dialog", { name: "Edit Webhook channel" });
    await expect(dlg.getByLabel("URL")).toHaveValue("https://hooks.lan/gonzo");
    await expect(dlg.getByLabel("Signing secret (HMAC-SHA256)")).toHaveValue(
      "********",
    );
    await expect(
      dlg.getByRole("checkbox", { name: "Job failed" }),
    ).toBeChecked();
    await audit(page);
    await shot(page, "notification-editor", theme);
  });

  test(`settings notifications / ${theme} the quota alert percentages can be changed and turned off and stay axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/notifications");
    const field = page.getByLabel("Alert percentages");
    await expect(field).toHaveValue("75, 90, 100");
    await field.fill("50, 100");
    await page.getByRole("button", { name: "Save" }).first().click();
    await expect(
      page.getByText("Quota alert percentages saved."),
    ).toBeVisible();
    await audit(page);
    await shot(page, "settings-quota-alerts", theme);
    const sw = page.getByRole("switch", { name: "Quota alerts enabled" });
    await expect(sw).toBeChecked();
    // The input is a 1px, transparent, pointer-events:none box at the bottom edge of the
    // viewport: a forced click lands on whatever covers that pixel and can miss silently.
    // Click the label like a user does, so a covered or moving switch is waited for.
    await page.locator("label.az-check").filter({ has: sw }).click();
    await expect(page.getByText("Quota alerts are off.")).toBeVisible();
    await expect(sw).not.toBeChecked();
    await expect(field).toBeDisabled();
    await audit(page);
  });

  test(`settings backup / ${theme} the destination editor tests the connection, pins the host key and is axe clean`, async ({
    page,
  }) => {
    // A form that drops its labels, shows a stored secret, or a test result with a contrast bug, fails here.
    const writes = await open(page, theme, "#/settings/backup");
    await page.getByRole("button", { name: "Edit Offsite bucket" }).click();
    await expect(page.getByLabel("Secret key")).toHaveValue("********");
    await expect(page.getByLabel("Endpoint")).toHaveValue(
      "s3.us-west-004.backblazeb2.com",
    );
    await audit(page);
    await shot(page, "backup-destination-s3", theme);
    await page.getByRole("button", { name: "Cancel" }).click();

    await page.getByRole("button", { name: "Add destination" }).click();
    await page.getByLabel("Name", { exact: true }).fill("Home NAS");
    await page.getByLabel("Host", { exact: true }).fill("nas.lan");
    await page.getByLabel("User name", { exact: true }).fill("gonzo");
    await page
      .getByLabel("Password", { exact: true })
      .fill("fake-sftp-password");
    await page.getByRole("button", { name: "Test connection" }).click();
    await expect(page.getByText("The destination works")).toBeVisible();
    await expect(page.getByLabel("Pinned host key")).toHaveText(
      "SHA256:nThbg6kXUpJWGl7E1IGOCspRomTxdCARLviKw6E5SY8",
    );
    await audit(page);
    await shot(page, "backup-destination-sftp", theme);
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Destination added")).toBeVisible();
    const created = writes.find(
      (w) => w.method === "POST" && w.path === "/api/v1/backup-destinations",
    );
    expect(JSON.parse(created?.body ?? "{}")).toMatchObject({
      kind: "sftp",
      config: {
        host_key: "SHA256:nThbg6kXUpJWGl7E1IGOCspRomTxdCARLviKw6E5SY8",
      },
    });
  });

  test(`settings backup / ${theme} the backups on a destination download into the restore dialog and are axe clean`, async ({
    page,
  }) => {
    // A dialog without a name or table headers, or a download that does not reach the restore, fails here.
    await open(page, theme, "#/settings/backup");
    await page
      .getByRole("button", { name: "Backups on Offsite bucket" })
      .click();
    const dlg = page.getByRole("dialog", { name: "Backups on Offsite bucket" });
    await expect(
      dlg.getByText("nightly-20261211T110000Z.tar.gz"),
    ).toBeVisible();
    await audit(page);
    await shot(page, "backup-remote-list", theme);
    await dlg
      .getByRole("button", { name: "Download nightly-20261211T110000Z.tar.gz" })
      .click();
    await expect(
      page.getByRole("dialog", {
        name: "Restore nightly-20261211T110000Z.tar.gz?",
      }),
    ).toBeVisible();
  });

  test(`settings about / ${theme} the update check is off until turned on, then shows the newer release and is axe clean`, async ({
    page,
  }) => {
    // A switch that is on by default, or an update banner with a contrast bug, fails here.
    await open(page, theme, "#/settings/about");
    const sw = page.getByRole("switch", { name: "Check for new releases" });
    await expect(sw).not.toBeChecked();
    await expect(page.getByText("The check is off")).toBeVisible();
    await audit(page);
    // Click the label like a user does: the 1px input is pointer-events:none, so a forced click can miss silently.
    await page.locator("label.az-check").filter({ has: sw }).click();
    await expect(sw).toBeChecked();
    await expect(page.getByText("Version 1.4.0 is available")).toBeVisible();
    await expect(
      page.getByRole("link", { name: "Release notes" }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "settings-about-update", theme);
  });

  test(`settings general and network / ${theme} say what needs a restart and are axe clean`, async ({
    page,
  }) => {
    // A base URL or proxy change that does not warn about the restart, or a warning with a contrast bug, fails here.
    await open(page, theme, "#/settings/general");
    await page.getByLabel("Base URL").fill("/gonzo");
    await page.getByRole("button", { name: "Save general settings" }).click();
    await expect(
      page.getByText("Restart Gonzo to apply the base URL"),
    ).toBeVisible();
    await audit(page);
    await shot(page, "settings-general-restart", theme);
    await page.goto("/#/settings/network");
    await page.getByLabel("Public URL").fill("https://other.example.com");
    await page
      .getByRole("button", { name: "Save reverse proxy settings" })
      .click();
    await expect(
      page.getByText("Restart Gonzo to apply these settings"),
    ).toBeVisible();
    await audit(page);
    await shot(page, "settings-network-restart", theme);
  });

  test(`settings network / ${theme} traffic marking is off by default, saves per class and is axe clean`, async ({
    page,
  }) => {
    // A marking that is on by default, a class that does not save, or a status badge with a contrast bug fails here.
    await open(page, theme, "#/settings/network");
    const usenet = page.getByRole("combobox", { name: "Usenet downloads" });
    await expect(
      page.getByRole("switch", { name: "Mark traffic" }),
    ).not.toBeChecked();
    await expect(usenet).toHaveValue("CS1");
    await expect(usenet).toBeDisabled();
    await audit(page);
    await page
      .locator("label.az-check--switch")
      .filter({ has: page.getByRole("switch", { name: "Mark traffic" }) })
      .click();
    await page
      .getByRole("combobox", { name: "Web UI and API responses" })
      .selectOption("AF21");
    await page.getByRole("button", { name: "Save traffic marking" }).click();
    await expect(page.getByText("Traffic marking saved")).toBeVisible();
    await expect(page.getByText("Refused by the system")).toBeVisible();
    await expect(page.getByText("Marked", { exact: true })).toBeVisible();
    await audit(page);
    await shot(page, "settings-network-dscp", theme);
    await page.goto("/#/diagnostics");
    await expect(
      page.getByRole("heading", { name: "Traffic marking (DSCP)" }),
    ).toBeVisible();
    await expect(page.getByTestId("dscp-web")).toContainText(
      "operation not permitted",
    );
    await audit(page);
    await shot(page, "diagnostics-dscp", theme);
  });

  test(`settings network / ${theme} https is off by default, asks before turning on, shows the certificate and is axe clean`, async ({
    page,
  }) => {
    // HTTPS that is on by default, a switch that turns it on without asking, a certificate that is not shown, or a contrast bug fails here.
    const writes = await open(page, theme, "#/settings/network");
    const sw = page.getByRole("switch", {
      name: "Serve HTTPS with a certificate",
    });
    await expect(sw).not.toBeChecked();
    await expect(page.getByText("Names on the certificate")).toHaveCount(0);
    await audit(page);
    await page.locator("label.az-check--switch").filter({ has: sw }).click();
    await page.getByLabel("Domain names").fill("gonzo.example.com");
    await page.getByRole("button", { name: "Save HTTPS settings" }).click();
    const dialog = page.getByRole("dialog", { name: "Turn on HTTPS?" });
    await expect(dialog).toBeVisible();
    await expect(
      dialog.getByRole("link", { name: "Read the terms of service" }),
    ).toHaveAttribute("href", "https://letsencrypt.org/repository/");
    await audit(page);
    await shot(page, "settings-network-https-confirm", theme);
    await dialog.getByText("I accept the terms of service").click();
    await dialog.getByRole("button", { name: "Turn on with staging" }).click();
    await expect(page.getByText("HTTPS settings saved")).toBeVisible();
    await expect(page.getByTestId("https-names")).toHaveText(
      "gonzo.example.com",
    );
    await expect(page.getByText("Example CA R3")).toBeVisible();
    expect(
      writes.some(
        (w) =>
          w.method === "PUT" &&
          w.path === "/api/v1/settings/network/acme" &&
          String(w.body).includes('"directory":"staging"'),
      ),
    ).toBe(true);
    await audit(page);
    await shot(page, "settings-network-https", theme);
    await page.getByLabel("Proof of the domain").selectOption("dns-01");
    await page.getByLabel("DNS provider").selectOption("rfc2136");
    await expect(page.getByLabel("TSIG secret (base64)")).toBeVisible();
    await audit(page);
    await shot(page, "settings-network-https-dns", theme);
  });

  test(`settings appearance / ${theme} saves the theme and density to the user's preferences`, async ({
    page,
  }) => {
    // A choice that is not sent to the preferences, or a segmented control that fails axe, fails here.
    await open(page, theme, "#/settings/appearance");
    await page.getByRole("radio", { name: "Compact" }).click();
    await page.getByRole("button", { name: "Save appearance" }).click();
    await expect(page.getByText("Appearance saved")).toBeVisible();
    await expect(page.locator("html")).toHaveAttribute(
      "data-density",
      "compact",
    );
    await audit(page);
  });

  test(`settings general / ${theme} speed units in bits turn the header, the Downloads pane and the Queue to Mbit/s and stay axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/general");
    const status = page.getByRole("group", { name: "Download status" });
    await expect(status.getByText(/Limit 50\.0 MiB\/s/)).toBeVisible();
    // The choice is the user's own and is saved as soon as it is made.
    await page.getByRole("radio", { name: "Bits (Mbit/s)" }).click();
    await expect(page.getByText("Speed units saved")).toBeVisible();
    // Applied at once, without a reload.
    await expect(status.getByText(/Limit 419 Mbit\/s/)).toBeVisible();
    await audit(page);

    await page.goto("/#/settings/downloads");
    const bandwidth = page.getByRole("form", { name: "Bandwidth limit" });
    await expect(bandwidth.getByLabel("Unit")).toHaveValue("Mbit/s");
    await expect(bandwidth.getByLabel("Limit", { exact: true })).toHaveValue(
      "419.43",
    );
    await audit(page);

    await page.goto("/#/downloads");
    await expect(page.getByRole("radio", { name: "1 Gbit/s" })).toBeVisible();
    await expect(page.getByText(/Applies now: 419 Mbit\/s/)).toBeVisible();
    await audit(page);
    await shot(page, "queue-bits", theme);
  });

  test(`settings / ${theme} rss rules editor, preview and feed editor are axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/rss");
    await page.getByRole("button", { name: "Run preview" }).click();
    await expect(
      page.getByRole("table", { name: "Items in the feed" }),
    ).toBeVisible();
    await expect(
      page.getByText("Would be added", { exact: true }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "rss-preview", theme);
    await page.getByRole("button", { name: "Add rule" }).click();
    await expect(page.getByLabel("Title matches")).toBeVisible();
    await audit(page);
    await shot(page, "rss-rule-editor", theme);
    await page.getByRole("button", { name: "Edit Indexer TV" }).click();
    await expect(page.getByLabel("Address", { exact: true })).toHaveValue(
      /apikey=REDACTED/,
    );
    await audit(page);
    await shot(page, "rss-feed-editor", theme);
  });

  test(`settings / ${theme} rss rules are reordered and a rule added`, async ({
    page,
  }) => {
    const writes = await open(page, theme, "#/settings/rss");
    await page.getByRole("button", { name: "Move rule 3 up" }).click();
    await expect
      .poll(() => writes.some((w) => w.path.endsWith("/rules/order")))
      .toBe(true);
    const order = writes.find((w) => w.path.endsWith("/rules/order"))!;
    expect(JSON.parse(order.body ?? "{}")).toEqual({ ids: ["r1", "r3", "r2"] });
    await page.getByRole("button", { name: "Add rule" }).click();
    await page.getByLabel("Title matches").fill("*2160p*");
    await page.getByRole("button", { name: "Save rule" }).click();
    await expect(page.getByText("Rule added")).toBeVisible();
  });

  test(`settings / ${theme} sorting editor and preview are axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/sorting");
    await page.getByLabel("Job name").fill("Some.Show.S02E05.1080p.WEB-DL");
    await page.getByLabel("Category", { exact: true }).selectOption("tv");
    await expect(page.getByTestId("sort-path")).toHaveText(
      "Some Show/Season 2/Some Show - S02E05.ext",
    );
    await audit(page);
    await shot(page, "sorting-preview", theme);
    await page.getByRole("button", { name: "Edit TV shows" }).click();
    await expect(page.getByLabel("Format", { exact: true })).toHaveValue(
      "%sn/Season %s/%sn - S%0sE%0e.%ext",
    );
    await audit(page);
    await shot(page, "sorting-editor", theme);
    await page.getByRole("button", { name: "Add sorter" }).click();
    await page.locator("label", { hasText: "Every category" }).click();
    await audit(page);
  });

  test(`settings / ${theme} a sorter is added, moved and previewed with the API opt-in`, async ({
    page,
  }) => {
    const writes = await open(page, theme, "#/settings/sorting");
    await page.getByRole("button", { name: "Move TV shows down" }).click();
    await expect
      .poll(() => writes.some((w) => w.path === "/api/v1/sorters/order"))
      .toBe(true);
    await page.getByRole("button", { name: "Add sorter" }).click();
    await page.getByLabel("Name", { exact: true }).fill("Anime");
    await page.getByLabel("Format", { exact: true }).fill("%sn/%sn - %0e.%ext");
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText("Sorter added")).toBeVisible();
    await page.getByLabel("Job name").fill("Some.Show.S02E05.1080p.WEB-DL");
    await page.getByLabel("Category", { exact: true }).selectOption("tv");
    await page
      .locator("label", { hasText: "The job was added through an API" })
      .click();
    await expect(page.getByTestId("sort-sorter")).toContainText(
      "None takes it",
    );
    await expect(page.getByTestId("sort-sorter")).toContainText(
      "skips jobs added through an API",
    );
  });

  test(`settings / ${theme} integrations, the add dialog, the custom webhook and the QR dialog are axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/webhooks");
    await expect(
      page.getByRole("table", { name: "Integrations" }),
    ).toBeVisible();
    await shot(page, "integrations", theme);
    await audit(page);
    // The history shows the app name, and a failed run can be run again.
    await expect(
      page
        .getByRole("table", { name: "Integration runs" })
        .getByText("Jellyfin")
        .first(),
    ).toBeVisible();
    await audit(page);
    // The add dialog, grouped.
    await page.getByRole("button", { name: "Add integration" }).click();
    const add = page.getByRole("dialog", { name: "Add an integration" });
    for (const g of ["Media servers", "*arr apps", "Home automation", "Custom"])
      await expect(add.getByRole("region", { name: g })).toBeVisible();
    await shot(page, "integrations-add", theme);
    await audit(page);
    await add.getByRole("button", { name: /Sonarr/ }).click();
    await expect(page.getByLabel("Sonarr address")).toBeVisible();
    await shot(page, "integration-editor", theme);
    await audit(page);
    await page.getByRole("button", { name: "Test connection" }).click();
    await expect(page.getByText("Connected · Sonarr 4.0.9")).toBeVisible();
    await page.getByRole("button", { name: "Cancel" }).click();
    // The MQTT connection (GONZBD-208): the form has no rules, the history names its runs.
    await expect(
      page
        .getByRole("table", { name: "Integration runs" })
        .getByText("Speed limit (KiB/s)"),
    ).toBeVisible();
    await page.getByRole("button", { name: "Edit Home broker" }).click();
    await expect(page.getByLabel("Broker address")).toHaveValue(
      "mqtt://broker.lan:1883",
    );
    await expect(page.getByLabel("Discovery messages")).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Add a trigger" }),
    ).toHaveCount(0);
    await audit(page);
    await shot(page, "mqtt-editor", theme);
    await page.getByRole("button", { name: "Cancel" }).click();
    // Prowlarr (GONZBD-245): an address, a key, a mode and a sync, no rules.
    await page.getByRole("button", { name: "Edit Prowlarr" }).click();
    await expect(page.getByLabel("Prowlarr address")).toHaveValue(
      "http://prowlarr:9696",
    );
    await expect(page.getByLabel("API key")).toHaveValue("********");
    await expect(page.getByLabel("Mode")).toHaveValue("sync");
    await expect(
      page.getByRole("button", { name: "Add a trigger" }),
    ).toHaveCount(0);
    await expect(
      page.getByText(/Last sync .*: 2 added, 1 updated/),
    ).toBeVisible();
    await audit(page);
    await shot(page, "prowlarr-editor", theme);
    await page.getByRole("button", { name: "Sync now" }).click();
    await expect(page.getByText(/Last sync .*: 1 added/)).toBeVisible();
    await page.getByRole("button", { name: "Cancel" }).click();
    // A custom webhook keeps its headers and secrets area.
    await page.getByRole("button", { name: "Edit Discord #downloads" }).click();
    await expect(page.getByLabel("Headers")).toHaveValue(
      "X-Token: {secret:jellyfin}",
    );
    await expect(page.getByText("used by this webhook")).toBeVisible();
    await audit(page);
    await shot(page, "webhook-editor", theme);
    await page.getByRole("button", { name: "Cancel" }).click();
    // The app settings are a section of Notifications and webhooks since the v2 panes.
    await page.goto("/#/settings/notify/app");
    await page.getByRole("button", { name: "Show QR code" }).click();
    const qr = page.getByRole("dialog", { name: "Install as app" });
    await expect(qr.getByRole("img")).toBeVisible();
    await audit(page);
    await shot(page, "webhook-qr", theme);
  });

  test(`dashboard / ${theme} cleanup dialog lists the orphans and is axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/overview");
    await page.getByRole("button", { name: "Clean orphaned files" }).click();
    const dlg = page.getByRole("dialog", { name: "Clean orphaned files" });
    await expect(dlg.getByText("/downloads/incomplete/old-job")).toBeVisible();
    await audit(page);
    await shot(page, "dashboard-cleanup", theme);
    await dlg.getByRole("button", { name: /^Remove 2 items/ }).click();
    await expect(dlg.getByText(/Removed 2 items, freed 2.0 GiB/)).toBeVisible();
  });

  test(`dashboard / ${theme} 30d range shows the per-server volume and the pause menu is axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/overview");
    await page.getByRole("radio", { name: "30d" }).click();
    await expect(page.getByText(/last 30 d/).first()).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Downloaded per server" }),
    ).toBeVisible();
    await page.getByRole("button", { name: "Pause all" }).click();
    await expect(page.getByRole("menuitem", { name: /Custom/ })).toBeVisible();
    await audit(page);
  });

  test(`diagnostics / ${theme} evidence panel, window and benchmark run are axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/diagnostics");
    await page.getByRole("button", { name: "Show evidence" }).click();
    const ev = page.getByRole("region", {
      name: "Evidence behind the verdict",
    });
    await expect(ev.getByText("Decode CPU")).toBeVisible();
    await page.getByRole("radio", { name: "1h" }).click();
    await expect(page.getByText("Benchmark evidence (3)")).toBeVisible();
    await audit(page);
    await shot(page, "diagnostics-evidence", theme);
  });

  test(`diagnostics / ${theme} benchmark modes, the write rate and the 30-day stage counts are axe clean`, async ({
    page,
  }) => {
    const writes = await open(page, theme, "#/diagnostics");
    const pipe = page
      .getByRole("heading", { name: "Pipeline" })
      .locator("xpath=ancestor::section[1]");
    await expect(pipe.getByText("36.0 MiB/s")).toBeVisible();
    const stages = page
      .getByRole("heading", { name: "Post-processing stages" })
      .locator("xpath=ancestor::section[1]");
    await expect(stages.getByText("Last 30 days")).toBeVisible();
    await expect(
      stages.getByText("Finalize · cross-device copies 12"),
    ).toBeVisible();
    const mode = page.getByLabel("Next run");
    await expect(mode.locator("option")).toHaveText([
      "Full: provider, decode, disk",
      "Provider only",
      "Disk only",
      "par2 repair, 1 GB",
    ]);
    await mode.selectOption("repair");
    await page.getByRole("button", { name: "Run benchmark" }).last().click();
    await expect
      .poll(() =>
        writes.some(
          (w) =>
            w.method === "POST" &&
            w.path === "/api/v1/diagnostics/benchmark" &&
            w.search === "?mode=repair",
        ),
      )
      .toBe(true);
    await audit(page);
    await shot(page, "diagnostics-modes", theme);
  });

  test(`diagnostics / ${theme} system health findings and speed tests are axe clean`, async ({
    page,
  }) => {
    // A finding without its fix link, a test that does not send the chosen server or the pause choice, or a figure outside the speed unit fails here.
    const writes = await open(page, theme, "#/diagnostics");
    const health = page.getByRole("region", { name: "System health" });
    const items = health.getByRole("listitem");
    await expect(items).toHaveCount(4);
    await expect(items.nth(0).getByText("Error")).toBeVisible();
    await expect(
      items.nth(1).getByRole("link", { name: "Open storage settings" }),
    ).toHaveAttribute("href", "#/settings/storage");
    await expect(health.getByText("3 to look at")).toBeVisible();
    await expect(health.getByText(/Fine: servers/)).toBeVisible();
    await shot(page, "diagnostics-health", theme);

    const speed = page.getByRole("region", { name: "Speed tests" });
    await expect(speed.getByText("11.3 MiB/s").first()).toBeVisible();
    await expect(speed.getByText("sync 9 ms", { exact: false })).toBeVisible();
    await speed
      .getByRole("checkbox", { name: /Pause downloads during the test/ })
      .check({ force: true });
    await speed.getByRole("button", { name: "Test server" }).click();
    await expect
      .poll(() =>
        writes.some(
          (w) =>
            w.method === "POST" &&
            w.path === "/api/v1/speedtests" &&
            w.body ===
              JSON.stringify({
                kind: "server",
                pause_downloads: true,
                server_id: "s1",
              }),
        ),
      )
      .toBe(true);
    await expect(
      speed.getByText(/Downloading articles from the server/),
    ).toBeVisible();
    await expect(
      speed.getByRole("button", { name: "Test disks" }),
    ).toBeDisabled();
    await audit(page);
    await shot(page, "diagnostics-speedtests-running", theme);
    await speed.getByRole("button", { name: "Cancel the test" }).click();
    await expect
      .poll(() =>
        writes.some(
          (w) =>
            w.method === "DELETE" && w.path === "/api/v1/speedtests/current",
        ),
      )
      .toBe(true);
    await expect(
      speed.getByRole("button", { name: "Test disks" }),
    ).toBeEnabled();
    await shot(page, "diagnostics-speedtests", theme);
  });

  test(`dashboard / ${theme} shows the health badge while a check is at warning or error, and it leads to Diagnostics`, async ({
    page,
  }) => {
    await open(page, theme, "#/overview");
    const badge = page.getByRole("link", { name: /3 health problems/ });
    await expect(badge).toBeVisible();
    await audit(page);
    await shot(page, "dashboard-health-badge", theme);
    await badge.click();
    await expect(
      page.getByRole("heading", { name: "Diagnostics" }),
    ).toBeVisible();
  });
}

test("add NZB / the top bar, the queue page and the palette open the dialog, and submitting sends one request with per-file options", async ({
  page,
}) => {
  // An entry point that does not open the dialog, or a submit that drops the per-file options, fails here.
  await page.setViewportSize({ width: 1440, height: 900 });
  const writes = await mockApi(page);
  await page.goto("/#/downloads");
  const dialog = page.getByRole("dialog", { name: "Add download" });
  await page
    .getByRole("banner")
    .getByRole("button", { name: "Add download" })
    .click();
  await expect(dialog).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(page).toHaveURL(/#\/downloads$/);
  await page
    .getByRole("main")
    .getByRole("button", { name: "Add download" })
    .click();
  await expect(dialog).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await page.keyboard.press("Control+k");
  await page
    .getByRole("dialog", { name: "Command palette" })
    .getByRole("textbox")
    .fill("add");
  await page.keyboard.press("Enter");
  await expect(dialog).toBeVisible();

  await page
    .getByTestId("dropzone")
    .getByLabel("Download files")
    .setInputFiles(addFiles);
  await expect(page.getByText("1 duplicate", { exact: true })).toBeVisible();
  await page
    .getByLabel("Priority for Podcast.Archive.S01E01.nzb")
    .selectOption("High");
  await page.getByRole("button", { name: "Add paused" }).click();
  await expect(
    page.getByText("Added 2 downloads to the queue, paused."),
  ).toBeVisible();
  await expect(dialog).toBeHidden();
  const post = writes.find(
    (w) => w.method === "POST" && w.path === "/api/v1/jobs",
  );
  expect(post?.body).toContain('name="start_paused"');
  expect(post?.body).toContain(
    '[{"category":"movies"},{"category":"tv","priority":1}]',
  );
});

// ---- GONZBD-140: the phone layout at 390 px (MobileDashboard, MobileJob) ----

async function openMobile(page: Page, theme: Theme, hash: string) {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.addInitScript(
    (t) => window.localStorage.setItem("gonzo.theme", t),
    theme,
  );
  await mockApi(page);
  await page.goto("/" + hash);
}

for (const theme of ["dark", "light"] as Theme[]) {
  test(`mobile dashboard / ${theme} / 390px shows the hero, the queue and the bottom nav, with no overflow or serious axe violations`, async ({
    page,
  }) => {
    // The desktop dashboard squeezed into a phone, a missing bottom nav, or a horizontal scrollbar fails here.
    await openMobile(page, theme, "#/overview");
    await expect(
      page.getByRole("region", { name: "Downloading now" }),
    ).toBeVisible();
    await expect(page.getByRole("button", { name: "Pause all" })).toBeVisible();
    await expect(
      page.getByText("Example.Show.S01E01.1080p.WEB-DL"),
    ).toBeVisible();
    const nav = page.getByRole("navigation", { name: "Main" });
    await expect(nav.getByRole("link", { name: "Overview" })).toBeVisible();
    await expect(
      page.getByRole("navigation", { name: "Primary" }),
    ).toBeHidden();
    // The phone layout has no speed readout in its header, so no CPU and memory either.
    await expect(page.getByText(/^CPU \d+%$/)).toHaveCount(0);
    // GONZBD-203: the forecast badge of a doubtful job in the phone layout.
    await page
      .getByRole("radiogroup", { name: "Filter queue" })
      .getByRole("radio", { name: /^Queued/ })
      .click();
    await expect(
      page.getByText(
        "Completion forecast: Doubtful. PAR2 covers 8 % but 12 % look missing",
      ),
    ).toBeAttached();
    await audit(page);
    await shot(page, "mobile-dashboard", theme);
  });

  test(`mobile job / ${theme} / 390px shows the progress card, the stages and the actions, with no overflow or serious axe violations`, async ({
    page,
  }) => {
    await openMobile(page, theme, "#/job/1");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expect(page.getByText("Stages", { exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Priority" })).toBeVisible();
    await expect(
      page
        .getByRole("navigation", { name: "Main" })
        .getByRole("link", { name: "Downloads" }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "mobile-job", theme);
  });
}

test("mobile / the bottom nav moves between screens and More lists the rest", async ({
  page,
}) => {
  await openMobile(page, "dark", "#/overview");
  const nav = page.getByRole("navigation", { name: "Main" });
  await nav.getByRole("link", { name: "History" }).click();
  await expect(page).toHaveURL(/#\/history$/);
  await expect(
    page.getByRole("heading", { name: "History", level: 1 }),
  ).toBeVisible();
  await audit(page);
  await nav.getByRole("button", { name: "More" }).click();
  const more = page.getByRole("dialog", { name: "More" });
  await more.getByRole("link", { name: "Settings" }).click();
  await expect(page).toHaveURL(/#\/settings$/);
});

for (const hash of ["#/downloads", "#/history", "#/usenet", "#/settings"]) {
  test(`mobile / ${hash} fits 390px without horizontal scrolling`, async ({
    page,
  }) => {
    await openMobile(page, "dark", hash);
    await expect(page.getByRole("navigation", { name: "Main" })).toBeVisible();
    await page.waitForTimeout(800);
    const w = await page.evaluate(() => ({
      scroll: document.documentElement.scrollWidth,
      inner: window.innerWidth,
    }));
    expect(w.scroll).toBeLessThanOrEqual(w.inner);
  });
}

// ---- GONZBD-140: setup wizard, customize and search ----

for (const theme of ["dark", "light"] as Theme[]) {
  test(`setup / ${theme} / 1440px shows the wizard without the shell and is axe clean`, async ({
    page,
  }) => {
    // The first-run wizard of the Setup artboard: steps on the left, the protocols at step 2 and
    // the server form of Usenet after it.
    await open(page, theme, "#/setup");
    await expect(
      page.getByRole("heading", { name: "Choose what you will download" }),
    ).toBeVisible();
    await expect(page.getByText("Step 2 of 5")).toBeVisible();
    // The mock has servers, so Usenet is preselected as after a SABnzbd import.
    await expect(page.getByRole("checkbox", { name: /^Usenet/ })).toBeChecked();
    await page.getByRole("button", { name: "Continue" }).click();
    await expect(
      page.getByRole("heading", { name: "Add your first Usenet server" }),
    ).toBeVisible();
    await expect(page.getByText("Step 3 of 6")).toBeVisible();
    await expect(
      page.getByRole("heading", {
        name: "Set up Gonzo in about two minutes",
        level: 1,
      }),
    ).toBeVisible();
    await expect(page.getByRole("navigation", { name: "Primary" })).toHaveCount(
      0,
    );
    await page.getByLabel("Host", { exact: true }).fill("news.alpha.example");
    await page.getByLabel("Username").fill("pascal");
    await page.getByLabel("Password").fill("secretpass");
    await page.getByRole("button", { name: "Test and continue" }).click();
    await expect(page.getByText("Connected in 212 ms")).toBeVisible();
    await audit(page);
    await shot(page, "setup", theme);
  });

  test(`customize / ${theme} edits the live dashboard in place, saves with Done and follows the layout`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.goto("/#/overview");
    await expect(
      page.getByRole("heading", { name: "Throughput" }),
    ).toBeVisible();
    const grid = (name: string) =>
      page.locator(`.gz-card[data-card="${name}"]`);
    const real = await grid("throughput").boundingBox();
    await page.getByRole("button", { name: "Customize" }).click();
    await expect(page.getByRole("button", { name: "Done" })).toBeVisible();
    // The same grid: the card keeps its size and column in edit mode.
    const editing = await grid("throughput").boundingBox();
    expect(Math.abs(editing!.x - real!.x)).toBeLessThan(2);
    expect(Math.abs(editing!.width - real!.width)).toBeLessThan(2);
    await page.getByRole("button", { name: "Hide Servers" }).click();
    await page.getByRole("button", { name: /^Add card/ }).click();
    await page.getByRole("button", { name: "Add Bottleneck" }).click();
    await audit(page);
    await page.getByRole("button", { name: "Done" }).click();
    await expect(page).toHaveURL(/#\/overview$/);
    await expect(
      page.getByRole("heading", { name: "Throughput" }),
    ).toBeVisible();
    // Servers is hidden, Bottleneck is added.
    await expect(page.getByRole("heading", { name: "Servers" })).toHaveCount(0);
    await expect(
      page.getByRole("heading", { name: "Bottleneck" }),
    ).toBeVisible();
    const put = writes.find(
      (w) =>
        w.method === "PUT" &&
        w.path === "/api/v1/me/preferences" &&
        w.body?.includes("dashboard"),
    );
    // The window is 1440 px wide, the regular size class: Done saves that size only (GONZBD-330).
    expect(JSON.parse(put!.body!).dashboard.layouts.regular).toHaveLength(21);
  });

  test(`customize / ${theme} drags a card to a new place with the pointer and Cancel restores the layout`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/customize");
    await expect(page.getByRole("button", { name: "Done" })).toBeVisible();
    const ids = () =>
      page
        .locator('[data-group="neutral"] > .gz-card')
        .evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.card));
    const before = await ids();
    const grip = page.getByRole("button", { name: "Move Download speed" });
    const target = page.locator('.gz-card[data-card="storage"]');
    const g = (await grip.boundingBox())!;
    const t = (await target.boundingBox())!;
    await page.mouse.move(g.x + g.width / 2, g.y + g.height / 2);
    await page.mouse.down();
    await page.mouse.move(g.x + 20, g.y + 20, { steps: 4 });
    await page.mouse.move(t.x + t.width / 2, t.y + t.height / 2, { steps: 12 });
    await shot(page, "customize-dragging", theme);
    await page.mouse.up();
    // dnd-kit swallows the click that follows a drop for a moment.
    await page.waitForTimeout(150);
    const after = await ids();
    expect(after).not.toEqual(before);
    expect(after.indexOf("speed")).toBeGreaterThan(before.indexOf("speed"));
    await page.getByRole("button", { name: "Cancel" }).click();
    await expect(page).toHaveURL(/#\/overview$/);
    await expect.poll(ids).toEqual(before);
  });

  test(`command palette / ${theme} lists server results by group and is axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/overview");
    await expect(
      page.getByRole("heading", { name: "Overview", level: 1 }),
    ).toBeVisible();
    await page.keyboard.press("Control+k");
    const dlg = page.getByRole("dialog", { name: "Command palette" });
    await dlg.getByRole("textbox").fill("pa");
    await expect(dlg.getByText("Pause.Menu.Sounds.Pack")).toBeVisible();
    await expect(dlg.getByText("Path mapping")).toBeVisible();
    await expect(dlg.getByText("Password and sign-in")).toBeVisible();
    await audit(page);
    await shot(page, "command-palette-search", theme);
  });
}

// ---- GONZBD-145: the Overrides card of the Scheduler artboard ----

for (const theme of ["dark", "light"] as Theme[]) {
  test(`scheduler overrides / ${theme} / vacation mode asks for its last day, saves it and stays axe clean`, async ({
    page,
  }) => {
    // The Overrides card: vacation mode off, "50 GB" threshold, worker priority on; switching vacation on adds a date.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.goto("/#/scheduler");
    await expect(
      page.getByRole("heading", { name: "Overrides" }),
    ).toBeVisible();
    await expect(
      page.getByText("nice 15 for repair and extraction, 08:00–23:00"),
    ).toBeVisible();
    await shot(page, "scheduler-overrides", theme);
    await page
      .locator("label.az-check")
      .filter({ has: page.getByRole("switch", { name: "Vacation mode" }) })
      .click();
    await expect(page.getByLabel("Vacation ends after")).toBeVisible();
    const put = writes.find(
      (w) => w.method === "PUT" && w.path === "/api/v1/schedule/overrides",
    );
    const body = JSON.parse(put?.body ?? "{}");
    expect(body.vacation.enabled).toBe(true);
    expect(body.vacation.until).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    expect(body.low_disk.min_free_bytes).toBe(50 * 1024 ** 3);
    await audit(page);
    await shot(page, "scheduler-overrides-vacation", theme);
  });

  test(`scheduler overrides / ${theme} / the worker priority has an Edit dialog for the nice value and the hours`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.goto("/#/scheduler");
    await page
      .getByRole("button", { name: "Edit rule for worker priority" })
      .click();
    const dialog = page.getByRole("dialog", { name: "Edit worker priority" });
    await expect(dialog.getByLabel("Nice value")).toHaveValue("15");
    await audit(page);
    await shot(page, "scheduler-worker-priority", theme);
    await dialog.getByLabel("Nice value").fill("10");
    await dialog.getByLabel("From").fill("22:00");
    await dialog.getByLabel("Until").fill("06:00");
    await dialog.getByRole("button", { name: "Save" }).click();
    await expect(dialog).toBeHidden();
    const put = writes.find(
      (w) => w.method === "PUT" && w.path === "/api/v1/schedule/overrides",
    );
    expect(JSON.parse(put?.body ?? "{}").worker_priority).toMatchObject({
      enabled: true,
      nice: 10,
      from: "22:00",
      until: "06:00",
    });
  });
}

for (const theme of ["dark", "light"] as Theme[]) {
  test(`queue / ${theme} disk full panel shows the paused intake and resumes anyway`, async ({
    page,
  }) => {
    // GONZBD-153: the States artboard's panel, live on the queue. A missing panel, a button that
    // sends nothing, or a contrast bug in it fails here.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.route("**/api/v1/storage", (route) =>
      route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({ dirs: [], volumes: [], intake: intakePaused }),
      }),
    );
    await page.goto("/#/downloads");
    await expect(
      page.getByText("Downloads paused: /downloads/incomplete is 92% full"),
    ).toBeVisible();
    await expect(
      page.getByText(/40.0 GiB free, 41.0 GiB needed by jobs in progress/),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Clean 18.0 GiB of orphans" }),
    ).toBeVisible();
    await expect(
      page.getByRole("button", { name: "Change threshold" }),
    ).toBeVisible();
    await audit(page);
    await shot(page, "queue-disk-full", theme);
    await page.getByRole("button", { name: "Resume anyway" }).click();
    await expect
      .poll(() =>
        writes.some(
          (w) =>
            w.method === "POST" && w.path === "/api/v1/storage/intake/resume",
        ),
      )
      .toBe(true);
  });

  test(`settings storage / ${theme} saves the folders, threshold, reserve and ownership`, async ({
    page,
  }) => {
    // GONZBD-153: the SettingsStorage artboard's rows with a working Save.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.goto("/#/settings/storage");
    await expect(
      page.getByLabel("Incomplete folder", { exact: true }),
    ).toHaveValue("/downloads/incomplete");
    await expect(page.getByLabel("Pause threshold")).toHaveValue("8%");
    await expect(page.getByLabel("Extraction reserve")).toHaveValue("1.1 ×");
    await expect(page.getByLabel("File owner")).toHaveValue("1000:1000");
    await expect(page.getByLabel("File mode")).toHaveValue("0664");
    await expect(page.getByText("Writable").first()).toBeVisible();
    await shot(page, "settings-storage-pane", theme);
    await page.getByLabel("Pause threshold").fill("12%");
    await page.getByRole("button", { name: "Save storage" }).click();
    await expect(page.getByText("Storage settings saved")).toBeVisible();
    const put = writes.find(
      (w) => w.method === "PUT" && w.path === "/api/v1/storage/settings",
    );
    const body = JSON.parse(put?.body ?? "{}");
    expect(body.min_free_percent).toBe(12);
    expect(body.incomplete_dir).toBe("/downloads/incomplete");
    await audit(page);
  });
}

// ---- GONZBD-157: queue order, speed as a share of the line, folder import, drop and paste, server rule ----

for (const theme of ["dark", "light"] as Theme[]) {
  test(`queue / ${theme} the Queue order card saves a change and Custom takes a percentage`, async ({
    page,
  }) => {
    // A card that does not send its change, or a % limit that goes out as bytes, fails here.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.goto("/#/downloads");
    await page.getByLabel("New jobs go").selectOption("size");
    await expect
      .poll(
        () =>
          writes.find(
            (w) => w.method === "PUT" && w.path === "/api/v1/queue/order",
          )?.body,
      )
      .toBe('{"placement":"size"}');
    await page.getByRole("radio", { name: "Custom" }).click();
    await page.getByLabel("Custom limit").fill("60%");
    await page.getByRole("button", { name: "Set limit" }).click();
    await expect
      .poll(
        () =>
          writes.find((w) => w.method === "PUT" && w.path === "/api/v1/status")
            ?.body,
      )
      .toBe('{"bandwidth_percent":60}');
    await shot(page, "queue-order", theme);
    await audit(page);
  });

  test(`queue / ${theme} a job held for propagation shows the time it starts and is axe clean`, async ({
    page,
  }) => {
    // GONZBD-178: a held job must say it waits and until when; a badge or note that is missing,
    // or that fails contrast, fails here.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    const until = new Date(Date.now() + 25 * 60_000);
    const hhmm = until.toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
    });
    await page.route(/\/api\/v1\/queue(\?.*)?$/, (route) =>
      route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({
          total: 1,
          limit: 50,
          offset: 0,
          jobs: [
            {
              ...queueJobs[2],
              held_by: {
                kind: "propagation",
                until: until.toISOString(),
                message: "Waiting for propagation",
              },
            },
          ],
        }),
      }),
    );
    await page.goto("/#/downloads");
    await expect(page.getByText("Propagating")).toBeVisible();
    await expect(
      page.getByText(`Waiting for propagation until ${hhmm}`),
    ).toBeVisible();
    await shot(page, "queue-propagation", theme);
    await audit(page);
  });

  test(`usenet / ${theme} saves the propagation delay alone and is axe clean`, async ({
    page,
  }) => {
    // GONZBD-178: the card must send only its own field, so the cancel behaviour is not touched.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.goto("/#/usenet");
    const field = page.getByLabel("Propagation delay (minutes)");
    await expect(field).toBeEnabled();
    await field.fill("15");
    await page.getByRole("button", { name: "Save propagation delay" }).click();
    await expect
      .poll(
        () =>
          writes.find(
            (w) =>
              w.method === "PUT" && w.path === "/api/v1/settings/downloads",
          )?.body,
      )
      .toBe('{"propagation_delay_minutes":15}');
    await shot(page, "usenet-propagation", theme);
    await audit(page);
  });

  test(`servers / ${theme} a server answering 451 and 502 shows its error line and a details table, axe clean`, async ({
    page,
  }) => {
    // Server replies: a takedown (451) and a refusal (502) must be visible on the card, with their meaning.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    const reply = (code: number, kind: string, text: string, n: number) => ({
      code,
      kind,
      text,
      count_hour: n,
      count_total: n,
      first_seen: "2026-05-01T14:00:00Z",
      last_seen: "2026-05-01T15:00:00Z",
      last_job_id: "job-1",
    });
    await page.route(/\/api\/v1\/servers\/[^/]+\/stats$/, async (route) => {
      await route.fulfill({
        json: {
          server_id: "s1",
          bytes: 123_456_789_012,
          articles_ok: 1_234_567,
          articles_missing: 3263,
          articles_failed: 12,
          active_connections: 28,
          throughput_bytes_per_sec: 52_428_800,
          quota_used: 0,
          quota_bytes: 0,
          next_reset: "2026-06-01T00:00:00Z",
          erroring: true,
          errors_hour: 12,
          replies: [
            reply(451, "removed", "0 <id@news>", 3263),
            reply(502, "error", "too many connections", 12),
          ],
        },
      });
    });
    await page.goto("/#/usenet");
    const line = page
      .getByText(
        "Errors: 451 removed ×3,263 in the last hour, and 1 other reply",
      )
      .first();
    await expect(line).toBeVisible();
    await page
      .getByRole("button", { name: /^Details/ })
      .first()
      .click();
    await expect(
      page.getByText(/Removed for legal reasons/).first(),
    ).toBeVisible();
    await expect(page.getByText("502 error").first()).toBeVisible();
    await shot(page, "servers-replies", theme);
    await audit(page);
  });

  test(`servers / ${theme} a server with alternative addresses shows its endpoints, the editor lists them and tuning explains a move, axe clean`, async ({
    page,
  }) => {
    // GONZBD-247: one server, two addresses; the US address is down, the EU one carries the load.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    const endpoints = [
      {
        id: "e-us",
        host: "news.provider.example",
        port: 563,
        tls: true,
        label: "US",
      },
      {
        id: "e-eu",
        host: "eu.provider.example",
        port: 443,
        tls: true,
        label: "EU",
      },
    ];
    await page.route(/\/api\/v1\/servers$/, async (route) => {
      if (route.request().method() !== "GET") return route.fallback();
      await route.fulfill({
        json: mockServers.map((s) =>
          s.id === "s1"
            ? {
                ...s,
                endpoints,
                endpoint_mode: "failover",
                endpoint_tuning: true,
                endpoint_distinct_spools: false,
              }
            : s,
        ),
      });
    });
    const ep = (over: Record<string, unknown>) => ({
      connections: 0,
      bytes: 0,
      articles_ok: 0,
      articles_missing: 0,
      articles_failed: 0,
      latency_p95_ms: 0,
      probe_ms: 0,
      weight: 1,
      replies: [],
      errors_hour: 0,
      position: 0,
      using: false,
      healthy: true,
      ...over,
    });
    await page.route(/\/api\/v1\/servers\/s1\/stats$/, async (route) => {
      await route.fulfill({
        json: {
          server_id: "s1",
          bytes: 12_884_901_888,
          articles_ok: 16000,
          articles_missing: 52,
          articles_failed: 9,
          active_connections: 28,
          throughput_bytes_per_sec: 52_428_800,
          quota_used: 0,
          quota_bytes: 0,
          next_reset: "2026-06-01T00:00:00Z",
          latency_p95_ms: 41,
          bytes_today: 12_884_901_888,
          missing_rate: 0.003,
          recovered_articles: 0,
          endpoint_mode: "failover",
          endpoints: [
            ep({
              ...endpoints[0],
              healthy: false,
              down: {
                since: "2026-05-01T14:00:00Z",
                next_probe: "2026-05-01T15:05:00Z",
                last_error: "connection refused",
                consecutive_failures: 2,
                probes_ok: 1,
                flaps: 0,
              },
              bytes: 3_221_225_472,
              articles_ok: 4000,
              articles_missing: 40,
              articles_failed: 9,
            }),
            ep({
              ...endpoints[1],
              position: 1,
              using: true,
              connections: 28,
              bytes: 9_663_676_416,
              articles_ok: 12000,
              articles_missing: 12,
              latency_p95_ms: 41,
            }),
          ],
        },
      });
    });
    await page.route(
      /\/api\/v1\/servers\/s1\/endpoints\/tuning$/,
      async (route) => {
        await route.fulfill({
          json: {
            enabled: true,
            order: ["e-us", "e-eu"],
            can_undo: true,
            decisions: [
              {
                id: 7,
                at: "2026-05-01T15:00:00Z",
                kind: "endpoint_order",
                reason:
                  "US moved ahead of EU: over the last 15 minutes (3 samples) EU had 6.2% errors in 1840 requests against 0.4% in 2210 on US (it takes a gap of 2.0 points)",
                order_before: ["e-eu", "e-us"],
                order_after: ["e-us", "e-eu"],
                figures: [
                  {
                    id: "e-eu",
                    label: "EU",
                    requests: 1840,
                    error_rate: 0.062,
                    speed_bytes_per_sec: 0,
                    downs: 0,
                    down_seconds: 0,
                  },
                  {
                    id: "e-us",
                    label: "US",
                    requests: 2210,
                    error_rate: 0.004,
                    speed_bytes_per_sec: 12_582_912,
                    downs: 0,
                    down_seconds: 0,
                  },
                ],
                undone: false,
              },
            ],
          },
        });
      },
    );
    await page.goto("/#/usenet");
    const card = page.getByRole("region", { name: "Primary provider" });
    const block = card.getByTestId("endpoint-stats");
    await expect(block).toBeVisible();
    await expect(block.getByText("Down", { exact: true })).toBeVisible();
    await expect(block.getByText("In use")).toBeVisible();
    await expect(card.getByText("2 addresses, failover")).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Address order of Primary provider" }),
    ).toBeVisible();
    await expect(page.getByText(/US moved ahead of EU/)).toBeVisible();
    await shot(page, "servers-endpoints", theme);
    await audit(page);

    await page.getByRole("button", { name: "Edit Primary provider" }).click();
    const alt = page.getByRole("group", { name: "Alternative address 1" });
    await expect(alt).toBeVisible();
    await expect(alt.getByLabel("Host")).toHaveValue("eu.provider.example");
    await expect(page.getByText("How the addresses are used")).toBeVisible();
    await shot(page, "servers-endpoints-form", theme);
    await audit(page);
  });

  test(`servers / ${theme} the provider hours show a weekday by hour map, apply and undo a change and turn an hour into a rule, axe clean`, async ({
    page,
  }) => {
    // GONZBD-243: learned bad hours per server, with the reason, a mode switch, Undo and a scheduler rule.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/usenet");
    const card = page.getByTestId("provider-hours");
    await card.scrollIntoViewIfNeeded();
    await expect(
      card.getByRole("heading", { name: "Provider hours of Primary provider" }),
    ).toBeVisible();
    const grid = card.getByRole("grid");
    await expect(grid.getByRole("button")).toHaveCount(168);
    const monday = grid.getByRole("button", { name: /^Monday 20:00: Slow\./ });
    await expect(monday).toHaveText("S");
    await expect(
      grid.getByRole("button", { name: /^Tuesday 03:00: Failing\./ }),
    ).toHaveText("F");
    await expect(
      card.getByRole("radio", { name: "Suggest only" }),
    ).toHaveAttribute("aria-checked", "true");
    await shot(page, "servers-hours", theme);
    await audit(page);

    // Keyboard: arrows move over the map, Enter opens an hour.
    await monday.focus();
    await page.keyboard.press("ArrowRight");
    await expect(
      grid.getByRole("button", { name: /^Monday 21:00: Slow\./ }),
    ).toBeFocused();
    await page.keyboard.press("Enter");
    const detail = card.getByTestId("hours-detail");
    await expect(
      detail.getByRole("heading", { name: "Monday, 21:00 to 22:00" }),
    ).toBeVisible();
    await expect(detail.getByText(/in 4 of 4 observed weeks/)).toBeVisible();
    await shot(page, "servers-hours-detail", theme);
    await audit(page);

    // A marked hour becomes a scheduler rule over the run of marked hours.
    await monday.click();
    await detail
      .getByRole("button", {
        name: /Turn into a scheduler rule: Monday, 20:00 to 22:00 of Primary provider/,
      })
      .click();
    await expect(
      card.getByText(/Added the scheduler rule .Hold Primary provider/),
    ).toBeVisible();

    // Apply, then Undo the change that is in force.
    await card.getByRole("radio", { name: "Apply" }).click();
    await expect(card.getByRole("radio", { name: "Apply" })).toHaveAttribute(
      "aria-checked",
      "true",
    );
    await expect(
      card.getByRole("switch", { name: /Hold this server in bad hours/ }),
    ).toBeEnabled();
    await audit(page);
  });

  test(`servers / ${theme} a change in force shows its numbers and can be undone, a young history says not enough data, axe clean`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    startHoursApplied("s1");
    await page.goto("/#/usenet");
    const card = page.getByTestId("provider-hours");
    await card.scrollIntoViewIfNeeded();
    await expect(card.getByTestId("hours-now")).toContainText(
      "lowered in priority until it ends",
    );
    await expect(
      card.getByText(/Primary provider is lowered in priority for this hour/),
    ).toBeVisible();
    await shot(page, "servers-hours-applied", theme);
    await audit(page);
    await card
      .getByRole("button", {
        name: /Undo the provider-hours change of Primary provider/,
      })
      .click();
    await expect(card.getByText("Undone")).toBeVisible();
    await expect(
      card.getByRole("radio", { name: "Suggest only" }),
    ).toHaveAttribute("aria-checked", "true");

    // The second server has too little history.
    await card.getByRole("combobox", { name: "Server" }).selectOption("s2");
    await expect(card.getByTestId("hours-not-enough")).toBeVisible();
    await expect(
      card.getByText("No weekday and hour is marked as clearly worse"),
    ).toBeVisible();
    await shot(page, "servers-hours-not-enough", theme);
    await audit(page);
  });

  test(`servers / ${theme} the skip option sits under retention and is axe clean`, async ({
    page,
  }) => {
    // GONZBD-180: the switch must be reachable in the editor and keep its label contrast.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/usenet");
    const sw = page.getByRole("switch", {
      name: /Skip articles older than retention/,
    });
    await sw.scrollIntoViewIfNeeded();
    await expect(sw).not.toBeChecked();
    await sw.check({ force: true });
    await expect(sw).toBeChecked();
    await shot(page, "servers-skip-retention", theme);
    await audit(page);
  });

  test(`servers / ${theme} the editor offers a provider group and what to do when the server is unreachable, axe clean`, async ({
    page,
  }) => {
    // GONZBD-179: required, optional and the group must be reachable in the editor with readable labels.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/usenet");
    const group = page.getByLabel("Provider group");
    await group.scrollIntoViewIfNeeded();
    await group.fill("Provider One");
    const when = page.getByLabel("When it is unreachable");
    await when.selectOption("required");
    await expect(when).toHaveValue("required");
    await shot(page, "servers-required-optional", theme);
    await audit(page);
  });

  test(`servers / ${theme} the address family and proxy are sent and the test reports them`, async ({
    page,
  }) => {
    // GONZBD-183: address family and SOCKS5 proxy in the editor, both named in the test result.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/usenet");
    const family = page.getByLabel("Address family");
    await family.scrollIntoViewIfNeeded();
    await page.getByLabel("Host", { exact: true }).fill("news.example.net");
    await family.selectOption("ipv6");
    await page
      .getByLabel("SOCKS5 proxy")
      .fill("socks5://bob:pw@proxy.lan:1080");
    await page.getByRole("button", { name: "Test", exact: true }).click();
    await expect(page.getByText(/Used IPv6 \(2001:db8::25\)/)).toBeVisible();
    await expect(
      page.getByText(/Through the SOCKS5 proxy socks5:\/\/proxy\.lan:1080/),
    ).toBeVisible();
    await shot(page, "servers-family-proxy", theme);
    await audit(page);
  });

  test(`queue / ${theme} Import NZB folder sends the path and reports what was added`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    const writes = await mockApi(page);
    await page.goto("/#/downloads");
    await page.getByRole("button", { name: "Import NZB folder" }).click();
    const dialog = page.getByRole("dialog", { name: "Import NZB folder" });
    await dialog
      .getByLabel("Folder on the server", { exact: true })
      .fill("nzbs");
    await dialog.getByRole("button", { name: "Import" }).click();
    await expect(
      dialog.getByText("use an absolute path, such as /data/nzbs"),
    ).toBeVisible();
    await dialog
      .getByLabel("Folder on the server", { exact: true })
      .fill("/data/nzbs");
    await dialog.getByRole("button", { name: "Import" }).click();
    await expect(dialog.getByText("Added 3 NZBs, 1 not added")).toBeVisible();
    await expect(dialog.getByText("broken.nzb")).toBeVisible();
    expect(
      writes.filter((w) => w.path === "/api/v1/queue/import-folder").pop()
        ?.body,
    ).toBe('{"path":"/data/nzbs"}');
    await shot(page, "queue-import-folder", theme);
    await audit(page);
  });

  test(`${theme} an NZB dropped on the dashboard and a URL pasted on the history page open Add download`, async ({
    page,
  }) => {
    // Files dropped or URLs pasted on a page other than the queue must reach Add download.
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/overview");
    await expect(
      page.getByRole("heading", { name: "Overview", level: 1 }),
    ).toBeVisible();
    await page.evaluate(() => {
      const dt = new DataTransfer();
      dt.items.add(new File(["<nzb/>"], "Dropped.Show.S01E01.nzb"));
      window.dispatchEvent(
        new DragEvent("drop", {
          dataTransfer: dt,
          bubbles: true,
          cancelable: true,
        }),
      );
    });
    const dialog = page.getByRole("dialog", { name: "Add download" });
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText("Dropped.Show.S01E01.nzb")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(dialog).toBeHidden();
    await page.goto("/#/history");
    await expect(
      page.getByRole("heading", { name: "History", level: 1 }),
    ).toBeVisible();
    await page.evaluate(() => {
      const dt = new DataTransfer();
      dt.setData("text/plain", "https://indexer.example/get/abc.nzb");
      document.body.dispatchEvent(
        new ClipboardEvent("paste", {
          clipboardData: dt,
          bubbles: true,
          cancelable: true,
        }),
      );
    });
    await expect(dialog).toBeVisible();
    await expect(
      dialog.getByRole("button", { name: /Remove file indexer.example/ }),
    ).toBeVisible();
    await audit(page);
  });

  test(`scheduler / ${theme} the rule editor offers Disable a server with the servers to pick`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/scheduler");
    await page.getByRole("button", { name: "Edit Evenings" }).click();
    const editor = page.getByRole("dialog", { name: "Edit rule" });
    await editor.getByLabel("Action").selectOption("disable");
    await expect(
      editor.getByRole("group", { name: "Servers to disable" }),
    ).toBeVisible();
    await expect(
      editor.getByRole("checkbox", { name: "Primary provider" }),
    ).toBeVisible();
    await shot(page, "scheduler-disable-server", theme);
    await audit(page);
    await editor.getByLabel("Action").selectOption("limit");
    await editor.getByLabel("Speed limit").fill("40%");
    await expect(
      editor.getByText("Or a % of the measured line speed, e.g. 40%"),
    ).toBeVisible();
  });
}

// ---- GONZBD-163: disable-server rules in the week grid, the instance name in the header, downloaded of total ----
for (const theme of ["dark", "light"] as Theme[]) {
  for (const [label, size] of [
    ["1440", { width: 1440, height: 900 }],
    ["390", { width: 390, height: 844 }],
  ] as const) {
    test(`scheduler / ${theme} / ${label} px a disable-server rule is drawn in the week grid with the server name, opens its editor, and stays axe clean`, async ({
      page,
    }) => {
      await page.setViewportSize(size);
      await page.addInitScript(
        (t) => window.localStorage.setItem("gonzo.theme", t),
        theme,
      );
      await mockApi(page);
      await page.goto("/#/scheduler");
      // Turn the Evenings rule into a server rule through the editor.
      await page.getByRole("button", { name: "Edit Evenings" }).click();
      const editor = page.getByRole("dialog", { name: "Edit rule" });
      await editor.getByLabel("Action").selectOption("disable");
      await editor
        .getByRole("checkbox", { name: "Primary provider" })
        .check({ force: true });
      await editor.getByRole("button", { name: "Save rule" }).click();
      const grid = page.getByRole("grid", { name: "Effective week" });
      const band = grid
        .getByRole("button", {
          name: /Evenings: Primary provider off, Mon 19:00/,
        })
        .first();
      await expect(band).toBeAttached();
      await expect(grid.locator(".gz-sc-srv__name").first()).toHaveText(
        "Primary provider",
      );
      await shot(page, `scheduler-server-off-${label}`, theme);
      await audit(page);
      await band.dispatchEvent("click");
      await expect(page.getByLabel("Name").first()).toHaveValue("Evenings");
      await expect(
        page.getByRole("dialog", { name: "Edit rule" }).getByLabel("Action"),
      ).toHaveValue("disable");
      // Nothing scrolls sideways.
      expect(
        await page.evaluate(
          () =>
            document.documentElement.scrollWidth <=
            document.documentElement.clientWidth,
        ),
      ).toBe(true);
    });
  }

  test(`history / ${theme} / each row shows downloaded of total and the header carries the instance name`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.addInitScript(
      (t) => window.localStorage.setItem("gonzo.theme", t),
      theme,
    );
    await mockApi(page);
    await page.goto("/#/history");
    await expect(
      page.getByRole("heading", { name: "History", level: 1 }),
    ).toBeVisible();
    await expect(page.getByText("4.1 of 4.2 GiB")).toBeVisible();
    await expect(
      page.getByRole("navigation", { name: "Breadcrumb" }),
    ).toContainText("Gonzo");
    await shot(page, "history-downloaded", theme);
    await audit(page);
  });
}

for (const theme of ["dark", "light"] as Theme[]) {
  test(`settings notifications / ${theme} / the Add channel menu is not clipped by its card and is axe clean`, async ({
    page,
  }) => {
    // The menu panel lives in document.body: the card's overflow must not cut it, and each item must be the topmost element at its centre.
    await open(page, theme, "#/settings/notifications");
    await page.getByRole("button", { name: "Add channel" }).click();
    const menu = page.getByRole("menu");
    await expect(menu).toBeVisible();
    const items = menu.getByRole("menuitem");
    const count = await items.count();
    expect(count).toBeGreaterThan(1);
    // Twenty-nine kinds are more than a menu shows at once: it scrolls.
    expect(count).toBeGreaterThan(20);
    await expect(
      menu.getByText("Home and media", { exact: true }),
    ).toBeAttached();
    for (let i = 0; i < count; i++) {
      const item = items.nth(i);
      await item.scrollIntoViewIfNeeded();
      await expect(item).toBeVisible();
      const hit = await item.evaluate((el) => {
        const r = el.getBoundingClientRect();
        const top = document.elementFromPoint(
          r.left + r.width / 2,
          r.top + r.height / 2,
        );
        return (
          top === el &&
          r.top >= 0 &&
          r.bottom <= window.innerHeight &&
          r.left >= 0 &&
          r.right <= window.innerWidth
        );
      });
      expect(hit, `menu item ${i} is on top and inside the viewport`).toBe(
        true,
      );
    }
    await audit(page);
    await shot(page, "settings-notifications-menu", theme);
    await items.first().click();
    await expect(page.getByRole("menu")).toHaveCount(0);
    await expect(page.getByRole("dialog")).toBeVisible();
  });

  test(`settings notifications / ${theme} / the Add channel menu follows its trigger when the layout moves under it`, async ({
    page,
  }) => {
    // The page loads its channel list after the button is there, so the trigger can move while the menu is open: the panel must stay attached to it and inside the viewport.
    await open(page, theme, "#/settings/notifications");
    const trigger = page.getByRole("button", { name: "Add channel" });
    await trigger.click();
    const menu = page.getByRole("menu");
    await expect(menu).toBeVisible();
    await page.evaluate(() => {
      const spacer = document.createElement("div");
      spacer.style.height = "120px";
      document.querySelector("#notifications")?.prepend(spacer);
    });
    await expect
      .poll(async () => {
        const t = await trigger.boundingBox();
        const m = await menu.boundingBox();
        if (!t || !m) return "missing";
        const vh = page.viewportSize()?.height ?? 0;
        const attached =
          Math.abs(m.y - (t.y + t.height + 6)) < 2 ||
          Math.abs(m.y + m.height - (t.y - 6)) < 2;
        return attached && m.y >= 0 && m.y + m.height <= vh;
      })
      .toBe(true);
  });

  test(`settings post-processing / ${theme} / holds the unpacking default and points to Storage for the health check`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/pp");
    await expect(
      page.getByRole("switch", { name: "Direct unpack by default" }),
    ).toBeVisible();
    // Renaming obfuscated files is on by default, sample removal off.
    await expect(
      page.getByRole("switch", { name: "Rename obfuscated files" }),
    ).toBeChecked();
    await expect(
      page.getByRole("switch", { name: "Remove sample files" }),
    ).not.toBeChecked();
    // Hard links while downloading (GONZBD-188) are off until switched on.
    await expect(
      page.getByRole("switch", {
        name: "Hard-link finished files while downloading",
      }),
    ).not.toBeChecked();
    await shot(page, "settings-postprocessing", theme);
    await expect(
      page.getByRole("heading", { name: "Health check before download" }),
    ).toHaveCount(0);
    await page.getByRole("link", { name: "Storage and categories" }).click();
    await expect(
      page.getByRole("heading", { name: "Health check before download" }),
    ).toBeVisible();
    await audit(page);
  });

  test(`settings storage / ${theme} / the category editor has the rename and sample switches and is axe clean`, async ({
    page,
  }) => {
    await open(page, theme, "#/settings/storage");
    const rename = page.getByRole("switch", {
      name: /Rename obfuscated files/,
    });
    await rename.scrollIntoViewIfNeeded();
    await expect(rename).toBeChecked();
    await expect(
      page.getByRole("switch", { name: /Remove sample files/ }),
    ).not.toBeChecked();
    await expect(
      page.getByRole("switch", { name: /Hard-link finished files/ }),
    ).not.toBeChecked();
    await shot(page, "settings-storage-categories", theme);
    await audit(page);
  });
  for (const width of [1440, 390]) {
    test(`folder browser / ${theme} / ${width}px opens from a path field, drills in, fills the field and is axe clean`, async ({
      page,
    }) => {
      // A Browse button that does not open the dialog, a dialog that fails axe, or a selection that does not reach the field fails here.
      await open(page, theme, "#/settings/storage");
      await page.setViewportSize({ width, height: width === 390 ? 844 : 900 });
      await expect(
        page.getByLabel("Incomplete folder", { exact: true }),
      ).toBeVisible();
      await page
        .getByRole("button", { name: "Browse folders for Incomplete folder" })
        .click();
      const dlg = page.getByRole("dialog", { name: "Choose a folder" });
      await expect(dlg).toBeVisible();
      const up = dlg.getByRole("button", { name: "Up", exact: true });
      await expect(up).toBeEnabled();
      await up.click();
      await expect(
        dlg.getByRole("navigation", { name: "Folder path" }),
      ).toContainText("downloads");
      await up.click();
      await expect(dlg.getByRole("button", { name: /^data/ })).toBeVisible();
      await audit(page);
      await shot(page, `folder-browser-${width}`, theme);
      await dlg.getByRole("button", { name: /^data/ }).click();
      await dlg.getByRole("button", { name: /^usenet/ }).click();
      await dlg.getByRole("button", { name: /^complete/ }).click();
      await dlg.getByRole("button", { name: "Select this folder" }).click();
      await expect(dlg).toBeHidden();
      await expect(
        page.getByLabel("Incomplete folder", { exact: true }),
      ).toHaveValue("/data/usenet/complete");
    });
  }
}

// The user role (GONZBD-241, GONZBD-ADR-20): who owns each job, the categories a user may use, and
// the narrow shell a user gets.
const chip = (page: Page, owner: string) =>
  page.locator(".gz-chip--owner", { hasText: owner }).first();

const ownedQueue = (kind: "admin" | "user") => {
  const rows = [
    { owner_id: 2, owner: "alice" },
    { owner_id: 3, owner: "bob" },
    { owner_id: 0 },
  ];
  const jobs = (queueJobs as Record<string, unknown>[])
    .slice(0, 3)
    .map((j, i) => ({ ...j, ...rows[i] }));
  return {
    total: jobs.length,
    limit: 50,
    offset: 0,
    jobs,
    owners:
      kind === "admin"
        ? [
            { id: 0, name: "" },
            { id: 2, name: "alice" },
            { id: 3, name: "bob" },
          ]
        : [],
  };
};

for (const theme of ["dark", "light"] as Theme[]) {
  test(`queue / ${theme} an admin sees who owns each job and filters by owner, and it is axe clean`, async ({
    page,
  }) => {
    // An owner chip or a filter without a name, or one that fails contrast in either theme, fails here.
    await open(page, theme, "#/downloads");
    const asked: string[] = [];
    await page.route("**/api/v1/queue?*", (route) => {
      asked.push(new URL(route.request().url()).search);
      return route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify(ownedQueue("admin")),
      });
    });
    await page.reload();
    await expect(chip(page, "alice")).toBeVisible();
    await expect(chip(page, "bob")).toBeVisible();
    await expect(chip(page, "System")).toBeVisible();
    await audit(page);
    await shot(page, "queue-owners", theme);
    await page.getByRole("combobox", { name: "Owner" }).selectOption("bob");
    await expect
      .poll(() => asked.some((s) => s.includes("owner=3")))
      .toBe(true);
  });

  test(`queue / ${theme} a user has the queue, the history and the account, and it is axe clean`, async ({
    page,
  }) => {
    // A pause-everything button, a settings page or an owner column a user cannot use, or an axe violation, fails here.
    await open(page, theme, "#/downloads", "user");
    await page.route("**/api/v1/queue?*", (route) =>
      route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify(ownedQueue("user")),
      }),
    );
    await page.reload();
    const nav = page.getByRole("navigation").first();
    await expect(nav.getByText("Downloads", { exact: true })).toBeVisible();
    await expect(nav.getByText("History", { exact: true })).toBeVisible();
    await expect(nav.getByText("Account", { exact: true })).toBeVisible();
    await expect(nav.getByText("Settings", { exact: true })).toHaveCount(0);
    await expect(nav.getByText("Usenet", { exact: true })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Pause all" })).toHaveCount(
      0,
    );
    await expect(page.getByRole("combobox", { name: "Owner" })).toHaveCount(0);
    await expect(page.getByText("User", { exact: true })).toBeVisible();
    await audit(page);
    await shot(page, "queue-user", theme);
    await page.goto("/#/usenet");
    await expect(page).toHaveURL(/#\/downloads$/);
  });

  test(`settings users / ${theme} the user role with the categories it may use is axe clean`, async ({
    page,
  }) => {
    // A category list without labels, or a role the dialog does not offer, fails here.
    await open(page, theme, "#/settings/users");
    await page.getByRole("button", { name: "Invite user" }).click();
    const invite = page.getByRole("dialog", { name: "Invite user" });
    await invite.getByLabel("Role").selectOption("user");
    await expect(
      invite.getByRole("group", { name: "Categories they may use" }),
    ).toBeVisible();
    await expect(
      invite.getByRole("checkbox", { name: "No category (the default)" }),
    ).toBeChecked();
    await audit(page);
    await shot(page, "users-invite-user-role", theme);
  });
}
