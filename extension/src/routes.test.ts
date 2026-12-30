import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";

// GONZBD-353: the web app's pages Dashboard, Queue and Search are Overview, Downloads and Discover.
// The extension sends links through the native API only and opens no page of the web app; this keeps
// it so, and keeps an old address (#/queue, #/dashboard, #/search) from being written into it.
const root = join(import.meta.dirname, "..");

function files(dir: string, out: string[] = []): string[] {
  for (const f of readdirSync(dir)) {
    const p = join(dir, f);
    if (f === "node_modules" || f === "dist") continue;
    if (statSync(p).isDirectory()) files(p, out);
    else if (/\.(ts|json|html|css|mjs)$/.test(f) && !f.endsWith(".test.ts"))
      out.push(p);
  }
  return out;
}

describe("the extension and the page names", () => {
  it("holds no address of a page of the web app under an old name", () => {
    const old = /#\/(queue|dashboard|search)\b/;
    const hits = ["src", "static", "_locales", "scripts"]
      .flatMap((d) => files(join(root, d)))
      .filter((f) => old.test(readFileSync(f, "utf8")));
    expect(hits).toEqual([]);
  });
});
