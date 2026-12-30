import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { SHARE_CACHE, SHARE_KEY, SHARE_TTL_MS } from "../add/share.ts";

// GONZBD-240: the manifest declares the Web Share Target. The spec
// (https://wicg.github.io/web-share-target/): a share target that receives
// files must use method POST with enctype multipart/form-data, its action must
// lie within the manifest's scope, and a share target is only offered once the
// app is installed (MDN: "Your PWA can only act as a web share target if it
// has been installed").
const read = (p: string) => readFileSync(new URL(p, import.meta.url), "utf8");
const manifest = JSON.parse(read("../../public/manifest.webmanifest"));
const sw = read("../../public/sw.js");

describe("manifest share_target", () => {
  const st = manifest.share_target;

  it("posts multipart/form-data, which is what a share with files needs", () => {
    expect(st.method).toBe("POST");
    expect(st.enctype).toBe("multipart/form-data");
  });

  it("has an action inside the scope and relative, so it works under a base path", () => {
    expect(manifest.scope).toBe("./");
    expect(st.action).toBe("./share-target");
    expect(st.action.startsWith("/")).toBe(false);
  });

  it("takes title, text and url, and NZB and torrent files", () => {
    expect(st.params.title).toBe("title");
    expect(st.params.text).toBe("text");
    expect(st.params.url).toBe("url");
    const [files] = st.params.files;
    expect(files.name).toBe("files");
    expect(files.accept).toEqual(
      expect.arrayContaining([
        ".nzb",
        "application/x-nzb",
        ".torrent",
        "application/x-bittorrent",
      ]),
    );
  });
});

describe("service worker and page agree on the share cache", () => {
  it("uses the same action, cache name, key prefix and age limit", () => {
    expect(sw).toContain(`const SHARE_ACTION = "share-target"`);
    expect(sw).toContain(`const SHARE_CACHE = "${SHARE_CACHE}"`);
    expect(sw).toContain(`const SHARE_KEY = "${SHARE_KEY}"`);
    expect(sw).toContain(
      `const SHARE_TTL_MS = ${SHARE_TTL_MS / 60000} * 60 * 1000`,
    );
  });

  it("keeps shares out of the shell cache a release deletes", () => {
    expect(SHARE_CACHE.startsWith("gonzo-shell-")).toBe(false);
  });

  it("never sends a share anywhere: the share handler makes no fetch", () => {
    const start = sw.indexOf("async function stashShare");
    const end = sw.indexOf("// ---- Push notifications");
    expect(sw.slice(start, end)).not.toMatch(/\bfetch\(/);
  });
});

describe("manifest shortcuts", () => {
  // GONZBD-283: the add shortcut opens the dialog of every protocol, so it is not called for NZBs.
  it("names the add shortcut Add download", () => {
    const names = (manifest.shortcuts as { name: string; url: string }[]).map(
      (x) => x.name,
    );
    expect(names).toContain("Add download");
    expect(names.join(" ")).not.toMatch(/NZB/);
    const add = manifest.shortcuts.find(
      (x: { name: string }) => x.name === "Add download",
    );
    expect(add.url).toBe("./#/add");
  });

  // GONZBD-353: the shortcut of the app icon opens Downloads at its new address, not the one of the Queue.
  it("opens Downloads, History and Add download at their current addresses", () => {
    const shortcuts = manifest.shortcuts as { name: string; url: string }[];
    expect(shortcuts.map((x) => [x.name, x.url])).toEqual([
      ["Downloads", "./#/downloads"],
      ["History", "./#/history"],
      ["Add download", "./#/add"],
    ]);
    expect(JSON.stringify(manifest)).not.toMatch(/#\/(queue|dashboard|search)/);
  });
});
