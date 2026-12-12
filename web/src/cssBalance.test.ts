/// <reference types="node" />
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";

// A stylesheet with an unclosed rule nests every later rule in the bundle under
// it (CSS nesting), so styles from other files silently stop applying.
function cssFiles(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name);
    if (statSync(p).isDirectory()) return cssFiles(p);
    return p.endsWith(".css") ? [p] : [];
  });
}

function depthAtEnd(css: string): number {
  const text = css
    .replace(/\/\*[\s\S]*?\*\//g, "")
    .replace(/"[^"]*"|'[^']*'/g, "");
  let depth = 0;
  for (const ch of text) {
    if (ch === "{") depth++;
    if (ch === "}") depth--;
    if (depth < 0) return depth;
  }
  return depth;
}

describe("stylesheets", () => {
  const root = join(process.cwd(), "src") + "/";
  for (const file of cssFiles(root)) {
    it(`${file.slice(root.length)} closes every rule it opens`, () => {
      expect(depthAtEnd(readFileSync(file, "utf8"))).toBe(0);
    });
  }
});
