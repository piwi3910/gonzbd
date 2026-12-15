// Builds the extension for Chrome/Edge and Firefox into dist/chrome and
// dist/firefox. Vite (already a dev tool of web/) bundles each entry to one
// classic script, so no chunks or module loading differ between the browsers.
// The extension has no runtime dependency.
//
//   EXT_VERSION=v0.10.0  version to stamp (default: package.json)
//   E2E=1                add the test server's origin to host_permissions

import { cp, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { build } from "vite";
import { buildManifest } from "./manifest.ts";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const dist = join(root, "dist");
const pkg = JSON.parse(await readFile(join(root, "package.json"), "utf8"));
const version = process.env.EXT_VERSION || pkg.version;
const e2e = process.env.E2E === "1";

await rm(dist, { recursive: true, force: true });

const entries = ["background", "content", "options"];
const chromeDir = join(dist, "chrome");
for (const name of entries) {
  await build({
    configFile: false,
    root,
    logLevel: "warn",
    build: {
      outDir: chromeDir,
      emptyOutDir: false,
      minify: false,
      sourcemap: false,
      target: "es2023",
      lib: {
        entry: join(root, "src", `${name}.ts`),
        formats: ["iife"],
        name: `gonzbd_${name}`,
        fileName: () => `${name}.js`,
      },
    },
  });
}

await cp(join(root, "static"), chromeDir, { recursive: true });
await cp(join(root, "_locales"), join(chromeDir, "_locales"), {
  recursive: true,
});
// The page scripts are classic scripts, not modules.
const html = join(chromeDir, "options.html");
await writeFile(
  html,
  (await readFile(html, "utf8")).replace(' type="module"', ""),
);

const firefoxDir = join(dist, "firefox");
await cp(chromeDir, firefoxDir, { recursive: true });
for (const [target, dir] of [
  ["chrome", chromeDir],
  ["firefox", firefoxDir],
]) {
  await mkdir(dir, { recursive: true });
  const manifest = buildManifest(target, { version, e2e });
  await writeFile(
    join(dir, "manifest.json"),
    JSON.stringify(manifest, null, 2) + "\n",
  );
}
console.log(`built ${version}${e2e ? " (e2e)" : ""} -> ${dist}`);
