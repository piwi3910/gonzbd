import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";
import { describe, expect, it } from "vitest";

// A rate is selected in metrics/rates.ts and formatted by formatSpeed in format.ts. These checks fail when
// a component reads a raw rate field of the telemetry digest, or turns bytes into bits or rounds a rate
// itself, so a new figure cannot drift from the others.

const SRC = join(__dirname, "..");
const ALLOWED = [
  "metrics/rates.ts",
  "events/stream.ts",
  "format.ts",
  "settings/units.ts",
  "api/types.ts",
  "diagnostics/types.ts",
  "diagnostics/health.ts",
  "dashboard/hooks.ts",
  "servers/useServerExtras.ts",
];

function files(dir: string): string[] {
  return readdirSync(dir).flatMap((f) => {
    const p = join(dir, f);
    if (statSync(p).isDirectory()) return f === "i18n" ? [] : files(p);
    return /\.(ts|tsx)$/.test(f) && !/\.test\.|\/test\//.test(p) ? [p] : [];
  });
}
const sources = files(SRC)
  .map((p) => ({ path: relative(SRC, p), text: readFileSync(p, "utf8") }))
  .filter((f) => !ALLOWED.includes(f.path));

describe("rates are selected and formatted in one place", () => {
  it("reads no raw digest rate field outside the selectors (chart series excepted)", () => {
    const raw =
      /(?<!series\??\.)(?<!value\.)(?<!["'`])\b(decoded|network|write)_bytes_per_sec\b/; // a quoted name is a series column, not a digest read
    const bad = sources
      .filter((f) =>
        f.text.split("\n").some((l) => raw.test(l) && !/^\s*(\/\/|\*)/.test(l)),
      )
      .map((f) => f.path);
    expect(bad).toEqual([]);
  });

  it("converts and rounds no rate itself", () => {
    const own =
      /(per_sec|bps|[sS]peed|[rR]ate)[^\n;]*(\*\s*8\b|toFixed\()|(\*\s*8\b|toFixed\()[^\n;]*(per_sec|bps|[sS]peed\b)|["'`]\s*(Mbit|Gbit|Kbit)\b/;
    const bad = sources
      .filter((f) =>
        f.text.split("\n").some((l) => own.test(l) && !/^\s*(\/\/|\*)/.test(l)),
      )
      .map((f) => f.path);
    expect(bad).toEqual([]);
  });
});
