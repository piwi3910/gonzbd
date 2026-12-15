// Zips dist/chrome and dist/firefox into dist/chrome.zip and dist/firefox.zip
// (manifest.json at the top of the archive, as both stores want it). Entries
// are sorted and the zip keeps no extra file attributes, so the same sources
// give the same archive.

import { execFileSync } from "node:child_process";
import { readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const dist = join(dirname(fileURLToPath(import.meta.url)), "..", "dist");

function list(dir, prefix = "") {
  return readdirSync(dir, { withFileTypes: true })
    .sort((a, b) => (a.name < b.name ? -1 : 1))
    .flatMap((e) =>
      e.isDirectory()
        ? list(join(dir, e.name), `${prefix}${e.name}/`)
        : [`${prefix}${e.name}`],
    );
}

for (const target of ["chrome", "firefox"]) {
  const dir = join(dist, target);
  const out = join(dist, `${target}.zip`);
  execFileSync("zip", ["-X", "-q", out, "-@"], {
    cwd: dir,
    input: list(dir).join("\n") + "\n",
  });
  console.log(`packed ${out}`);
}
