import { createHash } from "node:crypto";
import { readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { defineConfig, type Plugin } from "vitest/config";
import react from "@vitejs/plugin-react";

/**
 * Stamps the service worker with the build: its cache is named after a hash of
 * the built files and it precaches them. public/sw.js carries "dev" and an
 * empty list so the source file is valid on its own.
 */
function serviceWorkerBuild(): Plugin {
  let outDir = "";
  return {
    name: "gonzbd-sw-build",
    apply: "build",
    configResolved(c) {
      outDir = join(c.root, c.build.outDir);
    },
    closeBundle() {
      const files: string[] = [];
      const walk = (dir: string) => {
        for (const n of readdirSync(dir).sort()) {
          const p = join(dir, n);
          if (statSync(p).isDirectory()) walk(p);
          else files.push(relative(outDir, p).split(sep).join("/"));
        }
      };
      walk(outDir);
      const shell = files.filter(
        (f) => f !== "sw.js" && f !== ".gitkeep" && !f.endsWith(".map"),
      );
      const hash = createHash("sha256");
      for (const f of shell)
        hash.update(f).update(readFileSync(join(outDir, f)));
      const build = hash.digest("hex").slice(0, 12);
      const sw = join(outDir, "sw.js");
      const src = readFileSync(sw, "utf8");
      const out = src
        .replace(
          'const BUILD = "dev";',
          `const BUILD = ${JSON.stringify(build)};`,
        )
        .replace(
          "const PRECACHE = [];",
          `const PRECACHE = ${JSON.stringify(["./", ...shell.filter((f) => f !== "index.html")])};`,
        );
      if (out === src) throw new Error("sw.js has no BUILD/PRECACHE to stamp");
      writeFileSync(sw, out);
    },
  };
}

// The policy internal/web/embed.go (CSP) sets on the app's pages, also on the dev and preview servers so
// the tests see the app as it is served.
const appPolicy = {
  "Content-Security-Policy": "frame-src 'self'; child-src 'self'",
};

// The build lands in the Go embed directory so `go build` ships the UI.
export default defineConfig({
  plugins: [react(), serviceWorkerBuild()],
  // Relative asset URLs keep the UI working when served below a path prefix.
  base: "./",
  build: { outDir: "../internal/web/dist", emptyOutDir: true },
  server: { proxy: { "/api": "http://localhost:8080" }, headers: appPolicy },
  preview: { headers: appPolicy },
  test: { environment: "jsdom", include: ["src/**/*.test.{ts,tsx}"] },
});
