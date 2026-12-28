// GONZBD-284: the add flow, the queue's folder import and the watched folder speak about downloads,
// so adding a torrent never says "NZB". A string of these catalogues may say NZB only where the row
// it is about is an NZB, or where it names the kinds of file the dialog takes; each one is listed
// below with the reason, so a new mention has to be argued for here.
import { describe, expect, it } from "vitest";
import { add } from "./en/add.ts";
import { queue } from "./en/queue.ts";
import { settingsC } from "./en/settingsC.ts";

const NZB_OK: Record<string, string> = {
  // The row is an NZB, or an archive of NZBs.
  "add.dup.byHash": "the match of an NZB is by its content hash",
  "add.kind.nzb": "the kind of an NZB row",
  "add.kind.nzbUrl": "the kind of a link fetched as an NZB",
  "add.row.entries": "an archive of NZBs, one job each",
  "add.row.entriesIn.aria": "the NZBs of an archive",
  "add.badge.notNzb": "the check of an NZB row failed",
  "add.badge.valid": "the check of an NZB row passed (other rows say Ready)",
  "add.toast.added": "NZBs of an archive refused as duplicates",
  // The tab takes an NZB document and nothing else.
  "add.tabs.paste": "the Paste tab takes an NZB document",
  "add.paste.document": "the Paste tab takes an NZB document",
  "add.paste.add": "the Paste tab takes an NZB document",
  // NZB options and the difference between an NZB link and a web file.
  "add.url.webHint": "tells an NZB link from a web file",
  "add.row.webFile.hint": "the web file switch: not read as an NZB",
  "add.url.hint":
    "an NZB link is matched by name only: it is fetched when added",
  "add.form.password.placeholder": "an NZB can carry its own password",
  // They name the kinds a drop, a share or a drop panel takes.
  "add.dropzone.title": "names the kinds the drop zone takes",
  "add.share.unsupported": "names the kinds a share takes",
  "add.share.empty": "names the kinds a share takes",
  "queue.queue.drop.description": "names the kinds a drop takes",
  // The folder import only takes NZB files (intake.isNZBName), so its rows are NZBs.
  "queue.importFolder.description":
    "the import takes NZB files only, and says so",
  "queue.importFolder.notice": "the import adds NZBs only",
  "queue.importFolder.noticeFailed": "the import adds NZBs only",
  "queue.importFolder.result": "the import adds NZBs only",
  "queue.importFolder.resultFailed": "the import adds NZBs only",
  "queue.queue.importFolder": "the import takes NZB files only",
  // The watched folder only takes NZB files (intake.isNZBName), and says so.
  "settings.watchSection.description":
    "the folder takes NZB files only, and says so",
  "settings.watchSection.sub.hint": "an example file of the folder",
  // Rows and rules that are about NZBs.
  "queue.queueTable.dup.sameNzb": "the original is the same NZB",
  "queue.state.fetching_nzb": "the state of an NZB link being fetched",
  "settings.unpackingPolicy.unw.description":
    "checked against the files of an NZB",
  "settings.unpackingPolicy.dup.description":
    "one of the ways a download is the same",
  "settings.keys.nzb.label": "the API key scope that is named the NZB key",
  "settings.keys.nzb.aria": "the API key scope that is named the NZB key",
  "settings.unpackingPolicy.dup.when.hint": "the SABnzbd API adds NZBs",
};

const catalogue: Record<string, string> = { ...add, ...queue, ...settingsC };
const mentions = Object.entries(catalogue)
  .filter(([, v]) => /nzb/i.test(v))
  .map(([k]) => k);

describe("the add flow, the folder import and the watched folder", () => {
  it("say NZB only where the row is an NZB", () => {
    const unexplained = mentions.filter((k) => !(k in NZB_OK));
    expect(
      unexplained,
      "these strings say NZB without a reason in NZB_OK: say download, or add the reason",
    ).toEqual([]);
  });

  it("keep no reason for a string that no longer says NZB", () => {
    const stale = Object.keys(NZB_OK).filter((k) => !mentions.includes(k));
    expect(stale).toEqual([]);
  });

  it("count and name what was added as downloads", () => {
    const counted = [
      add["add.dialog.addCount"],
      add["add.dialog.couldNotAdd"],
      add["add.advanced.renameMany"],
      add["add.dialog.descriptionEmpty"],
      add["add.dropzone.files.aria"],
      add["add.links.unsupportedHint"],
    ];
    for (const text of counted) expect(text).not.toMatch(/nzb/i);
    expect(add["add.dialog.addCount"]).toContain("download");
  });
});
