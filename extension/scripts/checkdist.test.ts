import {
  cpSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { execFileSync } from "node:child_process";
import { afterAll, beforeAll, describe, expect, it } from "vitest";
import { checkDist } from "./checkdist.ts";

// Built once: the checks run on the real output of scripts/build.mjs, then on copies of it with
// one thing broken each.
const root = join(import.meta.dirname, "..");
let tmp = "";

beforeAll(() => {
  execFileSync("node", ["scripts/build.mjs"], { cwd: root, stdio: "ignore" });
  tmp = mkdtempSync(join(tmpdir(), "checkdist-"));
}, 120_000);
afterAll(() => rmSync(tmp, { recursive: true, force: true }));

function broken(
  browser: "chrome" | "firefox",
  name: string,
  edit: (dir: string) => void,
) {
  const dir = join(tmp, `${browser}-${name}`);
  cpSync(join(root, "dist", browser), dir, { recursive: true });
  edit(dir);
  return checkDist(dir, browser);
}

function editManifest(dir: string, f: (m: Record<string, unknown>) => void) {
  const p = join(dir, "manifest.json");
  const m = JSON.parse(readFileSync(p, "utf8"));
  f(m);
  writeFileSync(p, JSON.stringify(m));
}

describe("checkDist", () => {
  // Fails if: the check rejects the extension as it is built.
  it("passes both builds", () => {
    expect(checkDist(join(root, "dist", "chrome"), "chrome")).toEqual([]);
    expect(checkDist(join(root, "dist", "firefox"), "firefox")).toEqual([]);
  });

  // Fails if: a missing file, a missing message, an unknown permission, an inline script, eval
  // or a Firefox build without a gecko id gets through.
  it.each([
    [
      "chrome",
      "missing icon",
      (d: string) => rmSync(join(d, "icons", "icon-48.png")),
      "icon 48",
    ],
    [
      "firefox",
      "missing message",
      (d: string) => {
        const p = join(d, "_locales", "nl", "messages.json");
        const m = JSON.parse(readFileSync(p, "utf8"));
        delete m.extName;
        writeFileSync(p, JSON.stringify(m));
      },
      "_locales/nl",
    ],
    [
      "chrome",
      "unknown permission",
      (d: string) =>
        editManifest(d, (m) => {
          (m.permissions as string[]).push("tabs");
        }),
      "tabs",
    ],
    [
      "firefox",
      "inline script",
      (d: string) => {
        const p = join(d, "options.html");
        writeFileSync(
          p,
          readFileSync(p, "utf8").replace(
            "</body>",
            "<script>alert(1)</script></body>",
          ),
        );
      },
      "inline script",
    ],
    [
      "chrome",
      "eval",
      (d: string) => writeFileSync(join(d, "options.js"), "eval('1')"),
      "eval",
    ],
    [
      "firefox",
      "no gecko id",
      (d: string) =>
        editManifest(d, (m) => {
          delete (m.browser_specific_settings as { gecko: { id?: string } })
            .gecko.id;
        }),
      "gecko.id",
    ],
    [
      "chrome",
      "manifest v2",
      (d: string) =>
        editManifest(d, (m) => {
          m.manifest_version = 2;
        }),
      "manifest_version",
    ],
  ] as const)("%s: rejects a build with %s", (browser, name, edit, want) => {
    const errs = broken(browser, name.replace(/ /g, "-"), edit);
    expect(errs.join("\n")).toContain(want);
  });
});
